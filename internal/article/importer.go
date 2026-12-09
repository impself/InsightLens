// Package article 负责从 mp.weixin.qq.com 导入公众号文章：
// 规范化链接、限流抓取正文与图片、解码验证格式、转换 Markdown，
// 并抽取可引用的正文片段（Block）供分析报告锚定证据。
package article

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json/v2"
	"fmt"
	"image"
	"image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"

	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/base"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/commonmark"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/table"
	"github.com/PuerkitoBio/goquery"
	_ "golang.org/x/image/webp"
	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"

	"insightlens/internal/domain"
)

// maxHTMLBytes 是单次读取的文章 HTML 体积上限，防止异常页面拖垮内存。
const maxHTMLBytes = 32 << 20

// Limits 汇总导入阶段的大小与数量约束（来自 .env）。
// 设计取向：超限即失败、不做截断，保证不保存不完整内容。
type Limits struct {
	MaxArticleCharacters int
	MaxImages            int
	MaxImageBytes        int
	MaxTotalImageBytes   int
	MaxImagePixels       int
}

// Importer 完成单篇文章的抓取与解析，实例可复用。
type Importer struct {
	client *http.Client
	limits Limits
}

// New 创建 Importer。client 为空时回退到 60 秒超时；
// MaxImagePixels 未设置时默认 2500 万像素（防图片炸弹）。
func New(client *http.Client, limits Limits) *Importer {
	if client == nil {
		client = &http.Client{Timeout: 60 * time.Second}
	}
	if limits.MaxImagePixels == 0 {
		limits.MaxImagePixels = 25_000_000
	}
	return &Importer{client: client, limits: limits}
}

// Import 下载 sourceURL 指向的文章 HTML 并交给 Parse。
// 重定向逐跳复检，只跟随仍然合法的公众号地址。
func (i *Importer) Import(ctx context.Context, sourceURL string) (domain.Article, error) {
	if err := i.validateLimits(); err != nil {
		return domain.Article{}, err
	}
	canonical, err := canonicalSourceURL(sourceURL)
	if err != nil {
		return domain.Article{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, canonical, nil)
	if err != nil {
		return domain.Article{}, fmt.Errorf("创建文章请求：%w", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 InsightLens/0.1")
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	client := *i.client
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return fmt.Errorf("文章请求重定向超过 10 次")
		}
		if _, err := canonicalSourceURL(req.URL.String()); err != nil {
			return fmt.Errorf("文章重定向地址无效：%w", err)
		}
		if i.client.CheckRedirect != nil {
			return i.client.CheckRedirect(req, via)
		}
		return nil
	}
	res, err := client.Do(req)
	if err != nil {
		return domain.Article{}, fmt.Errorf("获取微信公众号文章：%w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return domain.Article{}, fmt.Errorf("获取微信公众号文章失败，HTTP %d", res.StatusCode)
	}
	raw, err := readLimited(res.Body, maxHTMLBytes, "文章 HTML")
	if err != nil {
		return domain.Article{}, err
	}
	decoded, err := charset.NewReader(bytes.NewReader(raw), res.Header.Get("Content-Type"))
	if err != nil {
		return domain.Article{}, fmt.Errorf("读取文章文字编码：%w", err)
	}
	utf8HTML, err := readLimited(decoded, maxHTMLBytes, "文章 HTML")
	if err != nil {
		return domain.Article{}, err
	}
	return i.Parse(ctx, canonical, string(utf8HTML))
}

// Parse 解析已下载的 HTML（测试与离线数据也走这里）。
// 正文缺失、超限、为空等任何校验不过都会报错，不产出半成品文章。
func (i *Importer) Parse(ctx context.Context, sourceURL, htmlSource string) (domain.Article, error) {
	if err := i.validateLimits(); err != nil {
		return domain.Article{}, err
	}
	canonical, err := canonicalSourceURL(sourceURL)
	if err != nil {
		return domain.Article{}, err
	}
	if len(htmlSource) > maxHTMLBytes {
		return domain.Article{}, fmt.Errorf("文章 HTML 超过 %d bytes 限制", maxHTMLBytes)
	}
	if !utf8.ValidString(htmlSource) {
		return domain.Article{}, fmt.Errorf("文章 HTML 必须采用 UTF-8 编码")
	}
	if err := ctx.Err(); err != nil {
		return domain.Article{}, err
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlSource))
	if err != nil {
		return domain.Article{}, fmt.Errorf("解析文章 HTML：%w", err)
	}
	// 微信正文固定挂在 #js_content 下；找不到说明是验证页或页面结构变了
	body := doc.Find("#js_content").First().Clone()
	if body.Length() == 0 {
		return domain.Article{}, fmt.Errorf("页面没有微信公众号正文 #js_content，请确认文章可以访问并且页面已完整加载")
	}
	// 先剔除脚本、样式、广告等噪声节点，再统计正文与转换
	body.Find("script,style,noscript,iframe,.js_ad_link,.weapp_display_element,[data-type='ad']").Remove()
	if utf8.RuneCountInString(body.Text()) > i.limits.MaxArticleCharacters {
		return domain.Article{}, fmt.Errorf("文章正文超过 %d 字符限制", i.limits.MaxArticleCharacters)
	}
	images, err := i.importImages(ctx, body, canonical)
	if err != nil {
		return domain.Article{}, err
	}
	conv := converter.NewConverter(
		converter.WithPlugins(
			base.NewBasePlugin(),
			commonmark.NewCommonmarkPlugin(),
			table.NewTablePlugin(table.WithHeaderPromotion(true), table.WithNewlineBehavior(table.NewlineBehaviorPreserve)),
		),
	)
	contentHTML, err := body.Html()
	if err != nil {
		return domain.Article{}, fmt.Errorf("读取正文结构：%w", err)
	}
	markdown, err := conv.ConvertString(contentHTML, converter.WithDomain(canonical))
	if err != nil {
		return domain.Article{}, fmt.Errorf("将文章转换为 Markdown：%w", err)
	}
	markdown = strings.TrimSpace(markdown)
	if markdown == "" {
		return domain.Article{}, fmt.Errorf("文章正文为空")
	}
	if utf8.RuneCountInString(markdown) > i.limits.MaxArticleCharacters {
		return domain.Article{}, fmt.Errorf("文章 Markdown 超过 %d 字符限制，正文未被截断", i.limits.MaxArticleCharacters)
	}
	blocks := extractBlocks(body.Nodes[0])
	if len(blocks) == 0 {
		return domain.Article{}, fmt.Errorf("正文没有可以引用的内容片段")
	}
	title := cmp.Or(firstText(doc, "#activity-name", ".rich_media_title"), metaValue(doc, "og:title"), strings.TrimSpace(doc.Find("title").Text()))
	if title == "" {
		return domain.Article{}, fmt.Errorf("页面没有文章标题")
	}
	article := domain.Article{
		ID:          uuid.New().String(),
		Title:       title,
		Author:      firstText(doc, "#js_author_name", "#js_name", ".rich_media_meta_nickname"),
		SourceURL:   canonical,
		PublishedAt: firstText(doc, "#publish_time", "#js_publish_time"),
		Markdown:    markdown,
		Blocks:      blocks,
		Images:      images,
		CreatedAt:   time.Now().UTC().Format(time.RFC3339),
	}
	// ContentHash 覆盖标题、作者、Markdown 与图片；重复导入同一版本只存一份
	version, err := json.Marshal(struct {
		Title    string         `json:"title"`
		Author   string         `json:"author"`
		Markdown string         `json:"markdown"`
		Images   []domain.Image `json:"images"`
	}{article.Title, article.Author, article.Markdown, article.Images})
	if err != nil {
		return domain.Article{}, fmt.Errorf("计算文章版本：%w", err)
	}
	hash := sha256.Sum256(version)
	article.ContentHash = hex.EncodeToString(hash[:])
	return article, nil
}

// validateLimits 保证所有限制为正数——零值多半来自上游漏配。
func (i *Importer) validateLimits() error {
	if i.limits.MaxArticleCharacters <= 0 || i.limits.MaxImages <= 0 || i.limits.MaxImageBytes <= 0 || i.limits.MaxTotalImageBytes <= 0 || i.limits.MaxImagePixels <= 0 {
		return fmt.Errorf("正文和图片限制必须大于零")
	}
	return nil
}

// CanonicalURL 只接受 https://mp.weixin.qq.com/ 的完整文章地址，
// 去掉 fragment 后返回规范化 URL；这是唯一的合法导入来源。
func CanonicalURL(sourceURL string) (string, error) {
	return canonicalSourceURL(sourceURL)
}

func canonicalSourceURL(sourceURL string) (string, error) {
	parsed, err := url.Parse(strings.TrimSpace(sourceURL))
	if err != nil {
		return "", fmt.Errorf("文章链接无效：%w", err)
	}
	if !strings.EqualFold(parsed.Scheme, "https") || !strings.EqualFold(parsed.Host, "mp.weixin.qq.com") || parsed.User != nil || parsed.Path == "" || parsed.Path == "/" {
		return "", fmt.Errorf("请输入完整的 https://mp.weixin.qq.com/ 微信公众号文章链接")
	}
	parsed.Scheme = "https"
	parsed.Host = "mp.weixin.qq.com"
	parsed.Fragment = ""
	return parsed.String(), nil
}

// importImages 逐张下载正文图片并替换为本地引用。
// 下载或超限失败终止整个导入；格式校验失败（动图、不支持格式、损坏）只跳过该图，
// 被跳过的图片保留原链接，前端显示「图片未保存在本地」占位。
// 成功的 img 的 src 改写成 insightlens-image:<id> 占位符，
// 前端渲染时再映射回内嵌 DataURL。
func (i *Importer) importImages(ctx context.Context, body *goquery.Selection, sourceURL string) ([]domain.Image, error) {
	selections := body.Find("img")
	if selections.Length() > i.limits.MaxImages {
		return nil, fmt.Errorf("文章包含 %d 张图片，超过 %d 张限制；全部图片均需要参与分析", selections.Length(), i.limits.MaxImages)
	}
	images := make([]domain.Image, 0, selections.Length())
	total := 0
	for index, selection := range selections.EachIter() {
		src := cmp.Or(strings.TrimSpace(selection.AttrOr("data-src", "")), strings.TrimSpace(selection.AttrOr("src", "")))
		if src == "" {
			return nil, fmt.Errorf("第 %d 张图片没有可下载地址", index+1)
		}
		absolute, err := imageURL(sourceURL, src)
		if err != nil {
			return nil, fmt.Errorf("第 %d 张图片地址无效：%w", index+1, err)
		}
		// 单张上限同时受剩余总量的约束
		limit := min(i.limits.MaxImageBytes, i.limits.MaxTotalImageBytes-total)
		if limit <= 0 {
			return nil, fmt.Errorf("图片总量超过 %d bytes 限制", i.limits.MaxTotalImageBytes)
		}
		data, err := i.downloadImage(ctx, absolute, sourceURL, limit)
		if err != nil {
			return nil, fmt.Errorf("第 %d 张图片获取失败：%w", index+1, err)
		}
		mimeType, err := decodeImage(data, i.limits.MaxImagePixels)
		if err != nil {
			// 格式无法参与图文分析（动图、不支持格式、损坏）：跳过该图、不阻断导入，
			// 这样纯文字分析不受影响。下载与超限失败仍然终止导入。
			continue
		}
		// 解码验证通过才计入总量，失败时不吞掉额度
		total += len(data)
		id := fmt.Sprintf("image_%03d", index+1)
		images = append(images, domain.Image{
			ID: id, URL: absolute, Alt: selection.AttrOr("alt", ""), MIME: mimeType,
			DataURL: "data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString(data),
		})
		selection.SetAttr("src", "insightlens-image:"+id)
		selection.SetAttr("data-insightlens-image-id", id)
		selection.RemoveAttr("data-src").RemoveAttr("srcset")
	}
	return images, nil
}

// imageURL 把图片地址解析为绝对地址并做 SSRF 防护：
// 仅允许无凭据、无显式端口的 HTTPS，域名限定微信图床
// （mp.weixin.qq.com、qpic.cn、qlogo.cn 及其子域）。
func imageURL(sourceURL, src string) (string, error) {
	baseURL, err := url.Parse(sourceURL)
	if err != nil {
		return "", err
	}
	ref, err := url.Parse(src)
	if err != nil {
		return "", err
	}
	resolved := baseURL.ResolveReference(ref)
	if resolved.Scheme != "https" || resolved.User != nil || resolved.Port() != "" {
		return "", fmt.Errorf("图片地址必须使用不包含用户凭据的 HTTPS 链接")
	}
	host := strings.ToLower(resolved.Hostname())
	if host != "mp.weixin.qq.com" && host != "qpic.cn" && !strings.HasSuffix(host, ".qpic.cn") && host != "qlogo.cn" && !strings.HasSuffix(host, ".qlogo.cn") {
		return "", fmt.Errorf("图片域名 %q 不属于微信图片服务，无法直接获取", host)
	}
	resolved.Fragment = ""
	return resolved.String(), nil
}

// downloadImage 携带文章 Referer 下载单张图片。
// 读取量按剩余额度封顶；重定向逐跳复检域名，防止图床跳到任意外部地址。
func (i *Importer) downloadImage(ctx context.Context, imageURLString, sourceURL string, limit int) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, imageURLString, nil)
	if err != nil {
		return nil, fmt.Errorf("创建图片请求：%w", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 InsightLens/0.1")
	req.Header.Set("Referer", sourceURL)
	client := *i.client
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return fmt.Errorf("图片请求重定向超过 10 次")
		}
		if _, err := imageURL(sourceURL, req.URL.String()); err != nil {
			return err
		}
		if i.client.CheckRedirect != nil {
			return i.client.CheckRedirect(req, via)
		}
		return nil
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("图片服务返回 HTTP %d", res.StatusCode)
	}
	return readLimited(res.Body, limit, "图片")
}

// decodeImage 先读图片头验证尺寸（防图片炸弹），再完整解码确认数据可用。
// GIF 必须是单帧静态图：当前图文接口无法分析动画，动图明确报错。
// 返回规范化后的 MIME 类型。
func decodeImage(data []byte, maxPixels int) (string, error) {
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("无法读取图片格式：%w", err)
	}
	if config.Width <= 0 || config.Height <= 0 || int64(config.Width)*int64(config.Height) > int64(maxPixels) {
		return "", fmt.Errorf("图片尺寸 %d×%d 超过 %d pixels 限制", config.Width, config.Height, maxPixels)
	}
	if format == "gif" {
		if err := validateSingleFrameGIF(data, maxPixels); err != nil {
			return "", err
		}
	} else if _, _, err := image.Decode(bytes.NewReader(data)); err != nil {
		return "", fmt.Errorf("无法完整解码图片：%w", err)
	}
	switch format {
	case "jpeg":
		return "image/jpeg", nil
	case "png":
		return "image/png", nil
	case "gif":
		return "image/gif", nil
	case "webp":
		return "image/webp", nil
	default:
		return "", fmt.Errorf("图文接口不支持 %q 图片格式", format)
	}
}

// validateSingleFrameGIF 先通过 GIF 块头统计帧数与单帧尺寸，确认只有单帧且尺寸合法后再做 LZW 像素解码，
// 避免多帧动图在检查帧数前分配大量图像帧内存。
func validateSingleFrameGIF(data []byte, maxPixels int) error {
	if len(data) < 13 {
		return fmt.Errorf("无法解码 GIF 图片：%w", io.ErrUnexpectedEOF)
	}
	pos := 13
	if data[10]&0x80 != 0 {
		pos += 3 * (1 << ((data[10] & 0x07) + 1))
	}
	skipSubBlocks := func() error {
		for {
			if pos >= len(data) {
				return fmt.Errorf("无法解码 GIF 图片：%w", io.ErrUnexpectedEOF)
			}
			size := int(data[pos])
			pos++
			if size == 0 {
				return nil
			}
			if pos+size > len(data) {
				return fmt.Errorf("无法解码 GIF 图片：%w", io.ErrUnexpectedEOF)
			}
			pos += size
		}
	}
	frames := 0
	for {
		if pos >= len(data) {
			return fmt.Errorf("无法解码 GIF 图片：%w", io.ErrUnexpectedEOF)
		}
		block := data[pos]
		pos++
		switch block {
		case 0x21:
			if pos >= len(data) {
				return fmt.Errorf("无法解码 GIF 图片：%w", io.ErrUnexpectedEOF)
			}
			pos++
			if err := skipSubBlocks(); err != nil {
				return err
			}
		case 0x2C:
			if pos+9 > len(data) {
				return fmt.Errorf("无法解码 GIF 图片：%w", io.ErrUnexpectedEOF)
			}
			width := int(data[pos+4]) | int(data[pos+5])<<8
			height := int(data[pos+6]) | int(data[pos+7])<<8
			fields := data[pos+8]
			pos += 9
			if width <= 0 || height <= 0 || int64(width)*int64(height) > int64(maxPixels) {
				return fmt.Errorf("图片尺寸 %d×%d 超过 %d pixels 限制", width, height, maxPixels)
			}
			if fields&0x80 != 0 {
				pos += 3 * (1 << ((fields & 0x07) + 1))
			}
			if pos >= len(data) {
				return fmt.Errorf("无法解码 GIF 图片：%w", io.ErrUnexpectedEOF)
			}
			pos++
			if err := skipSubBlocks(); err != nil {
				return err
			}
			frames++
		case 0x3B:
			if frames != 1 {
				return fmt.Errorf("GIF 包含 %d 个动画帧，当前图文接口分析要求静态图片", frames)
			}
			if _, err := gif.Decode(bytes.NewReader(data)); err != nil {
				return fmt.Errorf("无法解码 GIF 图片：%w", err)
			}
			return nil
		default:
			return fmt.Errorf("无法解码 GIF 图片：无效块标识 0x%02x", block)
		}
	}
}

// readLimited 最多读取 limit+1 字节：多读到的那 1 字节是超限信号，
// 此时直接报错而不是返回被截断的数据。
func readLimited(reader io.Reader, limit int, label string) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(reader, int64(limit)+1))
	if err != nil {
		return nil, fmt.Errorf("读取%s：%w", label, err)
	}
	if len(data) > limit {
		return nil, fmt.Errorf("%s超过 %d bytes 限制，内容未被截断", label, limit)
	}
	return data, nil
}

// firstText 依次尝试选择器，返回第一个非空文本。
func firstText(doc *goquery.Document, selectors ...string) string {
	for _, selector := range selectors {
		if value := strings.TrimSpace(doc.Find(selector).First().Text()); value != "" {
			return value
		}
	}
	return ""
}

// metaValue 读取 <meta property="..."> 的 content。
func metaValue(doc *goquery.Document, property string) string {
	return strings.TrimSpace(doc.Find("meta[property='"+property+"']").First().AttrOr("content", ""))
}

// extractBlocks 深度优先遍历正文，抽取标题、代码块、表格、段落与图片片段。
// Block 从 block_0001 起编号；模型报告的 evidence 只能引用这些 ID，
// 保存前会校验引文确实存在于对应片段。
func extractBlocks(root *html.Node) []domain.Block {
	blocks := make([]domain.Block, 0)
	add := func(kind, text string) {
		text = strings.TrimSpace(text)
		if text != "" {
			blocks = append(blocks, domain.Block{ID: fmt.Sprintf("block_%04d", len(blocks)+1), Kind: kind, Text: text})
		}
	}
	var walk func(*html.Node)
	var imageBlocks func(*html.Node)
	imageBlocks = func(node *html.Node) {
		if node.Type == html.ElementNode && node.Data == "img" {
			add("image", "图片 "+nodeAttr(node, "data-insightlens-image-id")+" "+nodeAttr(node, "alt"))
			return
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			imageBlocks(child)
		}
	}
	walk = func(node *html.Node) {
		if node.Type == html.TextNode {
			add("paragraph", node.Data)
			return
		}
		if node.Type != html.ElementNode && node.Type != html.DocumentNode {
			return
		}
		kind := ""
		switch node.Data {
		case "h1", "h2", "h3", "h4", "h5", "h6":
			kind = "heading"
		case "pre":
			kind = "code"
		case "table":
			kind = "table"
		case "p", "li", "blockquote":
			kind = "paragraph"
		case "img":
			imageBlocks(node)
			return
		}
		if kind != "" {
			add(kind, nodeText(node))
			imageBlocks(node)
			return
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	for child := root.FirstChild; child != nil; child = child.NextSibling {
		walk(child)
	}
	return blocks
}

func nodeAttr(node *html.Node, key string) string {
	for _, attr := range node.Attr {
		if attr.Key == key {
			return attr.Val
		}
	}
	return ""
}

func nodeText(node *html.Node) string {
	var text strings.Builder
	var collect func(*html.Node)
	collect = func(current *html.Node) {
		if current.Type == html.TextNode {
			text.WriteString(current.Data)
		}
		for child := current.FirstChild; child != nil; child = child.NextSibling {
			collect(child)
		}
	}
	collect(node)
	return text.String()
}
