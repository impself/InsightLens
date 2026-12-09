package article

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/PuerkitoBio/goquery"

	"insightlens/internal/domain"
)

func testLimits() Limits {
	return Limits{MaxArticleCharacters: 100_000, MaxImages: 20, MaxImageBytes: 10 << 20, MaxTotalImageBytes: 30 << 20}
}

func TestCanonicalSourceURL(t *testing.T) {
	got, err := canonicalSourceURL(" https://mp.weixin.qq.com/s/Article?x=1#wechat_redirect ")
	if err != nil {
		t.Fatal(err)
	}
	if got != "https://mp.weixin.qq.com/s/Article?x=1" {
		t.Fatalf("链接处理结果异常：%q", got)
	}
	for _, input := range []string{
		"http://mp.weixin.qq.com/s/Article",
		"https://example.com/s/Article",
		"https://mp.weixin.qq.com.example.com/s/Article",
		"https://user:password@mp.weixin.qq.com/s/Article",
		"https://mp.weixin.qq.com:8443/s/Article",
		"https://mp.weixin.qq.com/",
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := canonicalSourceURL(input); err == nil {
				t.Fatal("应当拒绝非公众号文章链接")
			}
		})
	}
}

func TestImageURL(t *testing.T) {
	got, err := imageURL("https://mp.weixin.qq.com/s/Article", "//mmbiz.qpic.cn/a.png#fragment")
	if err != nil || got != "https://mmbiz.qpic.cn/a.png" {
		t.Fatalf("图片地址处理结果异常：%q %v", got, err)
	}
	for _, value := range []string{"http://mmbiz.qpic.cn/a.png", "https://localhost/a.png", "https://mmbiz.qpic.cn.example.com/a.png", "https://user:password@mmbiz.qpic.cn/a.png", "data:image/png;base64,AA=="} {
		if _, err := imageURL("https://mp.weixin.qq.com/s/Article", value); err == nil {
			t.Errorf("图片地址应当被拒绝：%q", value)
		}
	}
}

func TestDecodeImageUsesActualPixels(t *testing.T) {
	input := image.NewNRGBA(image.Rect(0, 0, 4, 3))
	input.Set(1, 1, color.NRGBA{R: 200, G: 50, B: 20, A: 255})
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, input); err != nil {
		t.Fatal(err)
	}
	mimeType, err := decodeImage(encoded.Bytes(), 12)
	if err != nil || mimeType != "image/png" {
		t.Fatalf("PNG 验证失败：%q %v", mimeType, err)
	}
	if _, err := decodeImage(encoded.Bytes(), 11); err == nil {
		t.Fatal("超出像素限制的实际图片必须被拒绝")
	}
	if _, err := decodeImage(encoded.Bytes()[:24], 12); err == nil {
		t.Fatal("不完整图片必须被拒绝")
	}
	if _, err := decodeImage([]byte("Readability is available on npm:"), 12); err == nil {
		t.Fatal("下载内容没有图像数据时必须被拒绝")
	}
}

func TestDecodeImageRejectsAnimation(t *testing.T) {
	palette := color.Palette{color.Black, color.White}
	first := image.NewPaletted(image.Rect(0, 0, 2, 2), palette)
	var staticGIF bytes.Buffer
	if err := gif.Encode(&staticGIF, first, nil); err != nil {
		t.Fatal(err)
	}
	if mimeType, err := decodeImage(staticGIF.Bytes(), 4); err != nil || mimeType != "image/gif" {
		t.Fatalf("单帧静态 GIF 校验失败：%q %v", mimeType, err)
	}
	second := image.NewPaletted(image.Rect(0, 0, 2, 2), palette)
	second.SetColorIndex(1, 1, 1)
	var encoded bytes.Buffer
	if err := gif.EncodeAll(&encoded, &gif.GIF{Image: []*image.Paletted{first, second}, Delay: []int{10, 10}}); err != nil {
		t.Fatal(err)
	}
	if _, err := decodeImage(encoded.Bytes(), 4); err == nil || !strings.Contains(err.Error(), "2 个动画帧") {
		t.Fatalf("多帧动画必须返回明确帧数错误：%v", err)
	}
}

func TestReadLimited(t *testing.T) {
	if _, err := readLimited(strings.NewReader("12345"), 4, "正文"); err == nil {
		t.Fatal("超过读取限制必须返回错误")
	}
	data, err := readLimited(strings.NewReader("1234"), 4, "正文")
	if err != nil || string(data) != "1234" {
		t.Fatalf("读取限制边界异常：%q %v", data, err)
	}
}

func TestImportPublicArticle(t *testing.T) {
	sourceURL := os.Getenv("INSIGHTLENS_TEST_WECHAT_URL")
	if sourceURL == "" {
		t.Skip("设置 INSIGHTLENS_TEST_WECHAT_URL 后执行实际公众号与图片下载测试")
	}
	importer := New(&http.Client{Timeout: 90 * time.Second}, testLimits())
	input, err := importer.Import(t.Context(), sourceURL)
	if err != nil {
		t.Fatal(err)
	}
	verifyImportedArticle(t, input)
	second, err := importer.Import(t.Context(), sourceURL)
	if err != nil {
		t.Fatal(err)
	}
	if second.ContentHash != input.ContentHash || second.ID == input.ID {
		t.Fatal("相同正文应当保持版本标识并生成独立记录 ID")
	}
	if len(second.Blocks) != len(input.Blocks) {
		t.Fatal("相同文章的引用片段数量发生变化")
	}
	for index := range input.Blocks {
		if input.Blocks[index] != second.Blocks[index] {
			t.Fatal("相同正文的引用片段必须保持稳定")
		}
	}
	t.Logf("文章：%s；正文字符：%d；图片：%d；引用片段：%d", input.Title, len([]rune(input.Markdown)), len(input.Images), len(input.Blocks))
}

func TestDownloadPublicImage(t *testing.T) {
	sourceURL := os.Getenv("INSIGHTLENS_TEST_IMAGE_ARTICLE_URL")
	if sourceURL == "" {
		t.Skip("设置 INSIGHTLENS_TEST_IMAGE_ARTICLE_URL 后执行实际微信图片下载与解码测试")
	}
	client := &http.Client{Timeout: 90 * time.Second}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, sourceURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("真实文章返回 HTTP %d", res.StatusCode)
	}
	doc, err := goquery.NewDocumentFromReader(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	img := doc.Find("#js_content img").First()
	if img.Length() == 0 {
		t.Fatal("真实文章中没有图片")
	}
	src := img.AttrOr("data-src", img.AttrOr("src", ""))
	resolved, err := imageURL(sourceURL, src)
	if err != nil {
		t.Fatal(err)
	}
	importer := New(client, testLimits())
	data, err := importer.downloadImage(t.Context(), resolved, sourceURL, importer.limits.MaxImageBytes)
	if err != nil {
		t.Fatal(err)
	}
	mimeType, err := decodeImage(data, importer.limits.MaxImagePixels)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("真实微信图片下载并解码成功：%s；%d bytes；%s", resolved, len(data), mimeType)
}

func verifyImportedArticle(t *testing.T, input domain.Article) {
	t.Helper()
	if input.Title == "" || input.Markdown == "" || input.ContentHash == "" || len(input.Blocks) == 0 {
		t.Fatal("实际导入文章缺少必要内容")
	}
	for _, img := range input.Images {
		if !strings.HasPrefix(img.DataURL, "data:"+img.MIME+";base64,") || !strings.Contains(input.Markdown, "insightlens-image:"+img.ID) {
			t.Fatalf("实际图片没有完整记录及正文引用：%s", img.ID)
		}
	}
}
