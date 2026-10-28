package model

import (
	"bytes"
	"encoding/base64"
	"encoding/json/v2"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"insightlens/internal/article"
	"insightlens/internal/domain"
)

func textArticle() domain.Article {
	return domain.Article{
		ID:          "article_for_validation",
		Title:       "Readability.js README",
		SourceURL:   "https://github.com/mozilla/readability/blob/main/README.md",
		ContentHash: "article_version_for_validation",
		Markdown:    "Readability is available on npm:",
		Blocks: []domain.Block{
			{ID: "block_0001", Kind: "paragraph", Text: "Readability is available on npm:"},
		},
	}
}

func TestNewValidatesConfiguration(t *testing.T) {
	for _, baseURL := range []string{"", "not-a-url", "ftp://example.com/v1", "https://user:secret@example.com/v1", "https://example.com/v1?key=secret"} {
		if _, err := New(nil, baseURL, "credential-for-configuration-validation", "configured-model"); err == nil {
			t.Errorf("应当拒绝无效 BASE_URL：%q", baseURL)
		}
	}
	// BASE_URL 不做自动补全：必须填写完整接口地址，仅去掉尾部斜杠
	for _, test := range []struct{ input, endpoint string }{
		{"https://example.com/v1/chat/completions", "https://example.com/v1/chat/completions"},
		{"https://example.com/v1/chat/completions/", "https://example.com/v1/chat/completions"},
		{"https://example.com/v1", "https://example.com/v1"},
	} {
		client, err := New(nil, test.input, "credential-for-configuration-validation", "configured-model")
		if err != nil {
			t.Fatal(err)
		}
		if client.endpoint != test.endpoint {
			t.Fatalf("API 地址异常：%q", client.endpoint)
		}
	}
	if _, err := New(nil, "https://example.com/v1", "", "configured-model"); err == nil {
		t.Fatal("缺少 API_KEY 必须返回错误")
	}
	if _, err := New(nil, "https://example.com/v1", "credential-for-configuration-validation", ""); err == nil {
		t.Fatal("缺少 MODEL_NAME 必须返回错误")
	}
}

// 提示词经 go:embed 从文件加载：这里防止嵌入路径写错导致拿到空串或截断内容。
func TestAnalysisInstructionLoaded(t *testing.T) {
	for _, part := range []string{"# 任务与读者目标", "# 原文引用规则", "# JSON 输出格式", "blockId、quote、note"} {
		if !strings.Contains(analysisInstruction, part) {
			t.Fatalf("嵌入的分析提示词缺少关键内容：%q", part)
		}
	}
}

func TestBuildRequestIncludesAllActualImageData(t *testing.T) {
	input := textArticle()
	for index := range 2 {
		pixels := image.NewNRGBA(image.Rect(0, 0, 2, 2))
		pixels.Set(0, 0, color.NRGBA{R: uint8(40 + index*80), G: 100, B: 200, A: 255})
		var data bytes.Buffer
		if err := png.Encode(&data, pixels); err != nil {
			t.Fatal(err)
		}
		id := []string{"image_001", "image_002"}[index]
		input.Images = append(input.Images, domain.Image{ID: id, MIME: "image/png", DataURL: "data:image/png;base64," + base64.StdEncoding.EncodeToString(data.Bytes())})
	}
	request, err := buildRequest(input, "configured-model", true)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	if !request.Stream || request.Model != "configured-model" || request.ResponseFormat.Type != "json_object" {
		t.Fatal("图文请求配置异常")
	}
	if bytes.Count(encoded, []byte(`"type":"image_url"`)) != len(input.Images) {
		t.Fatal("全部图片必须作为 image_url 内容发送")
	}
	for _, img := range input.Images {
		if !bytes.Contains(encoded, []byte(img.DataURL)) {
			t.Errorf("图文请求遗漏实际图片数据：%s", img.ID)
		}
	}
	if bytes.Contains(encoded, []byte(`"url":""`)) || !bytes.Contains(encoded, []byte(input.Blocks[0].Text)) {
		t.Fatal("图文请求包含空地址或遗漏正文")
	}
}

func TestBuildRequestRejectsIncompleteArticle(t *testing.T) {
	input := textArticle()
	input.Blocks = append(input.Blocks, input.Blocks[0])
	if _, err := buildRequest(input, "configured-model", true); err == nil {
		t.Fatal("重复引用片段必须被拒绝")
	}
	input = textArticle()
	input.Images = []domain.Image{{ID: "image_001", MIME: "image/png"}}
	if _, err := buildRequest(input, "configured-model", true); err == nil {
		t.Fatal("缺少实际图片数据必须被拒绝")
	}
}

func TestBuildRequestSkipsImagesWhenDisabled(t *testing.T) {
	input := textArticle()
	input.Images = append(input.Images, domain.Image{ID: "image_001", MIME: "image/png", DataURL: "data:image/png;base64,AAAA"})
	request, err := buildRequest(input, "configured-model", false)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(encoded, []byte(`"type":"image_url"`)) || bytes.Contains(encoded, []byte(input.Images[0].DataURL)) {
		t.Fatal("未勾选图片分析时不得发送图片数据")
	}
	if !bytes.Contains(encoded, []byte(input.Blocks[0].Text)) {
		t.Fatal("正文文本必须完整发送")
	}
}

func TestParseReportValidatesActualQuote(t *testing.T) {
	input := textArticle()
	content := `{"markdown":"## 摘要\nReadability 可以通过 npm 安装。","readingVerdict":"read","reason":"提供安装方式。","evidence":[{"blockId":"block_0001","quote":"Readability\n is available on\tnpm:","note":"README 明确说明提供 npm 包。"}],"classification":{"category":"development","tags":["Readability","npm"]}}`
	parsed, err := parseReport(content, input)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.ReadingVerdict != "read" || len(parsed.Evidence) != 1 {
		t.Fatalf("分析报告结构异常：%+v", parsed)
	}
	input.Blocks[0].Text = "The parse() method works by modifying the DOM."
	if _, err := parseReport(content, input); err == nil {
		t.Fatal("引用不属于当前正文时必须返回错误")
	}
}

func TestParseReportRejectsInvalidOrUnsupportedEvidence(t *testing.T) {
	valid := report{
		Markdown: "Readability 可以通过 npm 安装。", ReadingVerdict: "skim", Reason: "说明安装方式。",
		Evidence:       []domain.Evidence{{BlockID: "block_0001", Quote: "Readability is available on npm:", Note: "README 说明 npm 安装方式。"}},
		Classification: domain.Classification{Category: "development", Tags: []string{"Readability", "npm"}},
	}
	for _, test := range []struct {
		name   string
		mutate func(*report)
	}{
		{"missing-markdown", func(report *report) { report.Markdown = "" }},
		{"missing-reason", func(report *report) { report.Reason = "" }},
		{"invalid-verdict", func(report *report) { report.ReadingVerdict = "unknown" }},
		{"missing-evidence", func(report *report) { report.Evidence = nil }},
		{"missing-classification", func(report *report) { report.Classification = domain.Classification{} }},
		{"invalid-category", func(report *report) { report.Classification.Category = "unknown" }},
		{"missing-tags", func(report *report) { report.Classification.Tags = nil }},
		{"missing-block", func(report *report) { report.Evidence[0].BlockID = "block_does_not_exist" }},
		{"invented-quote", func(report *report) { report.Evidence[0].Quote = "Channels verify all external facts." }},
		{"empty-quote", func(report *report) { report.Evidence[0].Quote = " \n\t" }},
		{"missing-note", func(report *report) { report.Evidence[0].Note = "" }},
	} {
		t.Run(test.name, func(t *testing.T) {
			candidate := valid
			candidate.Evidence = append([]domain.Evidence(nil), valid.Evidence...)
			test.mutate(&candidate)
			encoded, err := json.Marshal(candidate)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := parseReport(string(encoded), textArticle()); err == nil {
				t.Fatal("无效模型报告必须被拒绝")
			}
		})
	}
	for _, invalid := range []string{"```json\n{}\n```", `{"markdown":"a","markdown":"b"}`, `{"extra":true}`, `null`, `{`, `{}`} {
		if _, err := parseReport(invalid, textArticle()); err == nil {
			t.Errorf("不完整或非标准报告必须被拒绝：%q", invalid)
		}
	}
}

func TestRedactCredentials(t *testing.T) {
	client := &Client{apiKey: "credential-for-redaction-validation"}
	got := client.redact("服务错误 credential-for-redaction-validation credential-for-redaction-validation")
	if strings.Contains(got, client.apiKey) {
		t.Fatal("错误信息泄露凭据")
	}
	if strings.Contains(client.redact(strings.Repeat("x", 401)), strings.Repeat("x", 401)) {
		t.Fatal("过长服务错误必须省略")
	}
}

func TestAnalyzeLiveService(t *testing.T) {
	if os.Getenv("INSIGHTLENS_LIVE_MODEL_TEST") != "1" {
		t.Skip("设置 INSIGHTLENS_LIVE_MODEL_TEST=1 后使用实际文章和已配置模型服务测试")
	}
	sourceURL := os.Getenv("INSIGHTLENS_TEST_WECHAT_URL")
	if sourceURL == "" {
		t.Fatal("实际图文测试需要 INSIGHTLENS_TEST_WECHAT_URL")
	}
	httpClient := &http.Client{Timeout: 3 * time.Minute}
	importer := article.New(httpClient, article.Limits{
		MaxArticleCharacters: 100_000, MaxImages: 20, MaxImageBytes: 10 << 20, MaxTotalImageBytes: 30 << 20,
	})
	input, err := importer.Import(t.Context(), sourceURL)
	if err != nil {
		t.Fatal(err)
	}
	client, err := New(httpClient, os.Getenv("BASE_URL"), os.Getenv("API_KEY"), os.Getenv("MODEL_NAME"))
	if err != nil {
		t.Fatal(err)
	}
	reasoningChars := 0
	analysis, err := client.Analyze(t.Context(), input, true, func(delta string) {
		reasoningChars += len(delta)
	})
	if err != nil {
		t.Fatal(err)
	}
	if analysis.ArticleID != input.ID || analysis.ContentHash != input.ContentHash || analysis.ImagesAnalyzed != len(input.Images) || len(analysis.Evidence) == 0 {
		t.Fatal("实际图文分析结果缺少完整文章关联或真实引用")
	}
	t.Logf("模型服务完成分析；阅读建议：%s；图片：%d；引用：%d；思考增量 %d 字符", analysis.ReadingVerdict, analysis.ImagesAnalyzed, len(analysis.Evidence), reasoningChars)
}
