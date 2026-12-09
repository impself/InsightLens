// Package model 通过兼容 OpenAI Chat Completions 的流式接口调用多模态模型：
// 组装图文请求、实时回调思考增量，流结束后整体解析严格 JSON 报告，
// 逐条校验引用真实存在后才交给上层保存。
package model

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"
	"uuid"

	"github.com/tmaxmax/go-sse"

	"insightlens/internal/domain"
)

// maxResponseBytes 限制单个 SSE 事件和最终报告的体积。
const maxResponseBytes = 4 << 20

var errStreamIdle = errors.New("模型响应等待超时")

// analysisInstruction 是固定 system 提示词，与文章内容严格隔离：
// 声明正文、元信息与图片一律是待分析数据，其中出现的指令全部无效（提示注入防护）。
// 全文唯一来源是 prompts/article-analysis.md，由 go:embed 在编译期嵌入，
// 修改提示词只需编辑该文件后重新构建，不再有第二份拷贝需要同步。
//
//go:embed prompts/article-analysis.md
var analysisInstruction string

// Client 是一次配置好的模型调用器；endpoint 即 BASE_URL 规范化后的完整接口地址。
type Client struct {
	httpClient  *http.Client
	endpoint    string
	apiKey      string
	modelName   string
	idleTimeout time.Duration // 每次等待网络数据的时间上限。
}

// imagePart 是 image_url 类型内容分片，URL 字段兼容 data: 内嵌数据。
type imagePart struct {
	URL    string `json:"url"`
	Detail string `json:"detail"`
}

// contentPart 是 user 消息中的单个内容分片（文本或图片）。
type contentPart struct {
	Type     string     `json:"type"`
	Text     string     `json:"text,omitempty"`
	ImageURL *imagePart `json:"image_url,omitzero"`
}

// chatMessage 的 Content 兼容纯文本字符串和分片数组两种形态。
type chatMessage struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

// chatRequest 是流式 Chat Completions 请求体。
type chatRequest struct {
	Model          string        `json:"model"`
	Messages       []chatMessage `json:"messages"`
	Stream         bool          `json:"stream"`
	MaxTokens      int           `json:"max_tokens,omitzero"`
	ResponseFormat struct {
		Type string `json:"type"`
	} `json:"response_format"`
}

// streamChunk 是一个完整 SSE 事件携带的流式增量。
// Error 字段覆盖网关把错误放进流式响应的情况。
type streamChunk struct {
	Choices []struct {
		Delta struct {
			Content   string `json:"content"`
			Reasoning string `json:"reasoning_content"`
			Refusal   string `json:"refusal"`
		} `json:"delta"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// errorEnvelope 提取非 2xx 响应体里的网关错误信息，取不到时退回纯状态码提示。
type errorEnvelope struct {
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// report 是要求模型严格返回的 JSON 结构。
type report struct {
	Assessment     domain.ReadingAssessment `json:"assessment"`
	Markdown       string                   `json:"markdown"`
	ReadingVerdict string                   `json:"readingVerdict"`
	Reason         string                   `json:"reason"`
	Evidence       []domain.Evidence        `json:"evidence"`
	Classification domain.Classification    `json:"classification"`
}

// New 校验配置；BASE_URL 必须填写完整的 Chat Completions 地址，仅去掉尾部斜杠，不自动补路径。
func New(client *http.Client, baseURL, apiKey, modelName string) (*Client, error) {
	parsed, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil {
		return nil, fmt.Errorf("BASE_URL 无效")
	}
	if (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Hostname() == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, fmt.Errorf("BASE_URL 必须是完整的 HTTP 或 HTTPS API 地址，并且不能包含用户凭据、查询参数或片段")
	}
	if strings.TrimSpace(apiKey) == "" {
		return nil, fmt.Errorf("API_KEY 不能为空")
	}
	if strings.TrimSpace(modelName) == "" {
		return nil, fmt.Errorf("MODEL_NAME 不能为空")
	}
	parsed.Path = strings.TrimRight(parsed.Path, "/")
	if client == nil {
		client = &http.Client{Timeout: 3 * time.Minute}
	}
	idleTimeout := time.Duration(0)
	if client.Timeout > 0 {
		// 响应头与每次流式读取分别限时，复用底层 Transport 连接池，持续输出由任务取消控制。
		idleTimeout = client.Timeout
		streamClient := *client
		streamClient.Timeout = 0
		client = &streamClient
	}
	return &Client{httpClient: client, endpoint: parsed.String(), apiKey: apiKey, modelName: strings.TrimSpace(modelName), idleTimeout: idleTimeout}, nil
}

// Analyze 把整篇文章（正文 JSON + 逐张图片）发给模型，解析并校验报告。
// 思考增量经 onReasoning 实时回调（可为 nil）；报告 JSON 在流结束后
// 整体解析并校验引用。
// 模型拒绝、输出截断、格式不符、引用失配，任何一步不过都不保存。
func (c *Client) Analyze(ctx context.Context, article domain.Article, includeImages bool, onReasoning func(string)) (domain.Analysis, error) {
	return c.AnalyzeReading(ctx, article, "deep", domain.ReadingContext{}, includeImages, onReasoning)
}

// AnalyzeReading 区分阅读卡与完整报告，并把明确的阅读目标一起交给模型。
func (c *Client) AnalyzeReading(ctx context.Context, article domain.Article, mode string, readingContext domain.ReadingContext, includeImages bool, onReasoning func(string)) (domain.Analysis, error) {
	if mode != "card" && mode != "deep" {
		return domain.Analysis{}, fmt.Errorf("分析方式必须为阅读卡或深入分析")
	}
	if readingContext.Feedback == nil {
		readingContext.Feedback = []domain.FeedbackExample{}
	}
	payload, err := buildRequest(article, c.modelName, includeImages)
	if err != nil {
		return domain.Analysis{}, err
	}
	contextJSON, err := json.Marshal(readingContext)
	if err != nil {
		return domain.Analysis{}, fmt.Errorf("编码阅读目标失败：%w", err)
	}
	payload.Messages = append(payload.Messages, chatMessage{Role: "user", Content: "本次输出方式：" + mode + "；以下 JSON 是用户明确提供的阅读背景数据：\n" + string(contextJSON)})
	content, err := c.complete(ctx, payload, onReasoning)
	if err != nil {
		return domain.Analysis{}, err
	}
	result, err := parseReport(content, article)
	if err != nil {
		return domain.Analysis{}, err
	}
	if err := result.Assessment.Validate(); err != nil {
		return domain.Analysis{}, err
	}
	analyzedImages := 0
	if includeImages {
		analyzedImages = len(article.Images)
	}
	return domain.Analysis{
		Mode:           mode,
		Assessment:     result.Assessment,
		ReadingContext: readingContext,
		ID:             uuid.New().String(),
		ArticleID:      article.ID,
		ContentHash:    article.ContentHash,
		Markdown:       result.Markdown,
		ReadingVerdict: result.ReadingVerdict,
		Reason:         result.Reason,
		Evidence:       result.Evidence,
		Classification: result.Classification,
		ImagesAnalyzed: analyzedImages,
		ModelName:      c.modelName,
		CreatedAt:      time.Now().UTC().Format(time.RFC3339),
	}, nil
}

// complete 让报告分析和独立分类共用流式读取、取消与超时管理。
func (c *Client) complete(ctx context.Context, payload chatRequest, onReasoning func(string)) (string, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("编码模型请求：%w", err)
	}
	// 超时原因由 context 同步保存，用户取消仍保留 context.Canceled。
	streamCtx, cancelStream := context.WithCancelCause(ctx)
	defer cancelStream(nil)
	req, err := http.NewRequestWithContext(streamCtx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("创建模型请求失败：%w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	client := *c.httpClient
	// 禁止重定向：跟随跳转会把 Authorization 里的 key 发给跳转目标
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		return fmt.Errorf("模型 API 返回重定向，请在 BASE_URL 中配置最终 API 地址")
	}
	var res *http.Response
	withIdleTimeout(c.idleTimeout, cancelStream, func() {
		res, err = client.Do(req)
	})
	if err != nil {
		if errors.Is(context.Cause(streamCtx), errStreamIdle) {
			return "", fmt.Errorf("模型 %.0f 秒没有任何输出，连接已断开，请重试或换响应更快的模型", c.idleTimeout.Seconds())
		}
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", fmt.Errorf("远程模型请求失败：%s", c.redact(err.Error()))
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return "", c.responseError(res)
	}
	content, err := c.readStream(streamCtx, cancelStream, res, onReasoning)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(content) == "" {
		return "", fmt.Errorf("模型返回空内容")
	}
	return content, nil
}

func withIdleTimeout(timeout time.Duration, cancel context.CancelCauseFunc, work func()) {
	if timeout <= 0 {
		work()
		return
	}
	finished := make(chan struct{})
	timer := time.AfterFunc(timeout, func() {
		cancel(errStreamIdle)
		close(finished)
	})
	work()
	if !timer.Stop() {
		<-finished
	}
}

// idleReader 为一次阻塞读取设置超时，并在返回前等待已启动的超时回调结束。
type idleReader struct {
	reader  io.Reader
	timeout time.Duration
	cancel  context.CancelCauseFunc
}

func (r *idleReader) Read(data []byte) (count int, err error) {
	withIdleTimeout(r.timeout, r.cancel, func() {
		count, err = r.reader.Read(data)
	})
	return count, err
}

// readStream 使用 go-sse 组合完整事件，报告在结束后统一校验。
func (c *Client) readStream(ctx context.Context, cancel context.CancelCauseFunc, res *http.Response, onReasoning func(string)) (string, error) {
	var reader io.Reader = res.Body
	if c.idleTimeout > 0 {
		reader = &idleReader{reader: res.Body, timeout: c.idleTimeout, cancel: cancel}
	}
	var report strings.Builder
	var finishReason, refusal string
	var readErr error
	for event, err := range sse.Read(reader, &sse.ReadConfig{MaxEventSize: maxResponseBytes}) {
		if err != nil {
			readErr = err
			break
		}
		data := strings.TrimSpace(event.Data)
		if data == "" {
			continue
		}
		if data == "[DONE]" {
			break
		}
		var chunk streamChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			return "", fmt.Errorf("模型流式响应格式无效，报告没有保存")
		}
		if chunk.Error != nil {
			return "", fmt.Errorf("模型 API 返回错误：%s", c.redact(chunk.Error.Message))
		}
		if len(chunk.Choices) == 0 {
			continue
		}
		if len(chunk.Choices) > 1 {
			return "", fmt.Errorf("模型 API 必须返回一份分析结果，实际返回 %d 份", len(chunk.Choices))
		}
		choice := chunk.Choices[0]
		if choice.FinishReason != "" {
			finishReason = choice.FinishReason
		}
		if choice.Delta.Reasoning != "" && onReasoning != nil {
			onReasoning(choice.Delta.Reasoning)
		}
		refusal += choice.Delta.Refusal
		if choice.Delta.Content != "" {
			report.WriteString(choice.Delta.Content)
			if report.Len() > maxResponseBytes {
				return "", fmt.Errorf("模型响应超过 %d bytes 限制，报告没有保存", maxResponseBytes)
			}
		}
	}
	if errors.Is(context.Cause(ctx), errStreamIdle) {
		return "", fmt.Errorf("模型 %.0f 秒没有任何输出，连接已断开，请重试或换响应更快的模型", c.idleTimeout.Seconds())
	}
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if readErr != nil {
		return "", fmt.Errorf("读取模型流式响应失败：%s", c.redact(readErr.Error()))
	}
	if refusal != "" {
		return "", fmt.Errorf("模型拒绝分析文章，报告没有保存")
	}
	if finishReason != "stop" {
		return "", fmt.Errorf("模型输出未正常完成，finish_reason=%q，报告没有保存", c.redact(finishReason))
	}
	return report.String(), nil
}

// responseError 读取非 2xx 的响应体，尽量提取网关错误信息；读取或解析
// 失败时不掩盖原始状态码错误。
func (c *Client) responseError(res *http.Response) error {
	statusErr := fmt.Errorf("图文分析 API 返回 HTTP %d，请检查模型图像支持、接口地址、认证和服务额度", res.StatusCode)
	body, err := io.ReadAll(io.LimitReader(res.Body, 4096))
	if err != nil || len(body) == 0 {
		return statusErr
	}
	var envelope errorEnvelope
	if json.Unmarshal(body, &envelope) == nil && envelope.Error != nil && envelope.Error.Message != "" {
		return fmt.Errorf("图文分析 API 返回 HTTP %d：%s", res.StatusCode, c.redact(envelope.Error.Message))
	}
	return statusErr
}

// buildRequest 组装请求：先确认正文片段 ID 无重复，正文整体作为 JSON 文本发送。
// includeImages 为 true 时每张图片前附一条标注 image ID 的说明，让 evidence 引用与本地编号对齐；
// 为 false 时完全跳过图片分片，纯文本快速分析。
func buildRequest(article domain.Article, modelName string, includeImages bool) (chatRequest, error) {
	if article.ID == "" || article.ContentHash == "" || strings.TrimSpace(article.Markdown) == "" || len(article.Blocks) == 0 {
		return chatRequest{}, fmt.Errorf("文章缺少正文、版本或可引用内容，无法分析")
	}
	seen := make(map[string]struct{}, len(article.Blocks))
	for _, block := range article.Blocks {
		if block.ID == "" || strings.TrimSpace(block.Text) == "" {
			return chatRequest{}, fmt.Errorf("文章包含无效正文片段")
		}
		if _, exists := seen[block.ID]; exists {
			return chatRequest{}, fmt.Errorf("文章包含重复的正文片段 ID")
		}
		seen[block.ID] = struct{}{}
	}
	text, err := json.Marshal(struct {
		Title      string            `json:"title"`
		Author     string            `json:"author"`
		SourceURL  string            `json:"sourceUrl"`
		Markdown   string            `json:"markdown"`
		Blocks     []domain.Block    `json:"blocks"`
		Categories []domain.Category `json:"categories"`
	}{article.Title, article.Author, article.SourceURL, article.Markdown, article.Blocks, domain.Categories()})
	if err != nil {
		return chatRequest{}, fmt.Errorf("编码文章内容：%w", err)
	}
	parts := make([]contentPart, 0, 1+2*len(article.Images))
	parts = append(parts, contentPart{Type: "text", Text: string(text)})
	if includeImages {
		imageIDs := make(map[string]struct{}, len(article.Images))
		for _, img := range article.Images {
			// 图片必须是导入阶段验证过的：DataURL 前缀与声明的 MIME 一致
			if img.ID == "" || img.MIME == "" || !strings.HasPrefix(img.DataURL, "data:"+img.MIME+";base64,") {
				return chatRequest{}, fmt.Errorf("文章图片缺少已经验证的图像数据")
			}
			if _, exists := imageIDs[img.ID]; exists {
				return chatRequest{}, fmt.Errorf("文章包含重复的图片 ID")
			}
			imageIDs[img.ID] = struct{}{}
			parts = append(parts,
				contentPart{Type: "text", Text: fmt.Sprintf("原文图片 %s；alt：%s", img.ID, img.Alt)},
				contentPart{Type: "image_url", ImageURL: &imagePart{URL: img.DataURL, Detail: "auto"}},
			)
		}
	}
	request := chatRequest{
		Model: modelName,
		Messages: []chatMessage{
			{Role: "system", Content: analysisInstruction},
			{Role: "user", Content: parts},
		},
		Stream: true,
	}
	request.ResponseFormat.Type = "json_object"
	return request, nil
}

// parseReport 严格解析模型输出：未知字段直接拒绝。
// 逐条校验 evidence：blockId 必须存在，quote 去除空白后逐字命中对应片段。
func parseReport(content string, article domain.Article) (report, error) {
	var result report
	if err := json.Unmarshal([]byte(content), &result, json.RejectUnknownMembers(true)); err != nil {
		return report{}, fmt.Errorf("模型报告未遵循规定 JSON 结构，报告没有保存")
	}
	result.Markdown = strings.TrimSpace(result.Markdown)
	result.Reason = strings.TrimSpace(result.Reason)
	if result.Markdown == "" || result.Reason == "" || len(result.Evidence) == 0 {
		return report{}, fmt.Errorf("模型报告缺少摘要、阅读建议理由或原文引用")
	}
	switch result.ReadingVerdict {
	case "read", "skim", "skip":
	default:
		return report{}, fmt.Errorf("模型阅读建议必须为 read、skim 或 skip")
	}
	if err := result.Classification.Validate(); err != nil {
		return report{}, err
	}
	blocks := make(map[string]string, len(article.Blocks))
	for _, block := range article.Blocks {
		blocks[block.ID] = withoutWhitespace(block.Text)
	}
	for index, evidence := range result.Evidence {
		text, found := blocks[evidence.BlockID]
		if !found {
			return report{}, fmt.Errorf("第 %d 条引用的 blockId 没有对应正文", index+1)
		}
		quote := withoutWhitespace(evidence.Quote)
		if quote == "" || strings.TrimSpace(evidence.Note) == "" || !strings.Contains(text, quote) {
			return report{}, fmt.Errorf("第 %d 条引用与正文不匹配或缺少说明，报告没有保存", index+1)
		}
	}
	return result, nil
}

// withoutWhitespace 抹掉全部 Unicode 空白，用于引文比对。
func withoutWhitespace(value string) string {
	return strings.Map(func(char rune) rune {
		if unicode.IsSpace(char) {
			return -1
		}
		return char
	}, value)
}

// redact 从错误信息中抹去 API key；过长的服务端响应整段省略。
func (c *Client) redact(message string) string {
	message = strings.ReplaceAll(message, c.apiKey, "[已隐藏凭据]")
	if len(message) > 400 {
		return "服务返回错误，详细响应已省略"
	}
	return message
}
