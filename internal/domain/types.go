// Package domain 定义贯穿全项目的业务数据结构。
// 这些类型既在 Go 模块之间流转，也通过 mygo 与前端交换：
// json 标签就是前后端接口契约，改动需同步 frontend/src/library.ts。
package domain

// Block 是正文中可被分析报告引用的最小片段。
// ID（block_0001 起）供报告 evidence 定位，前端据此高亮原文位置。
type Block struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
	Text string `json:"text"`
}

// Image 是随文章一起入库的一张图片。
// DataURL 为内嵌 base64 数据，分析与展示都不再访问网络。
type Image struct {
	ID      string `json:"id"`
	URL     string `json:"url"`
	Alt     string `json:"alt"`
	MIME    string `json:"mime"`
	DataURL string `json:"dataUrl"`
}

// Article 是一篇已保存的公众号文章。
type Article struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Author      string  `json:"author"`
	SourceURL   string  `json:"sourceUrl"`
	PublishedAt string  `json:"publishedAt"`
	Markdown    string  `json:"markdown"`
	Blocks      []Block `json:"blocks"`
	Images      []Image `json:"images"`
	ContentHash string  `json:"contentHash"` // 标题/作者/Markdown/图片的 SHA-256 指纹，重复导入幂等去重
	CreatedAt   string  `json:"createdAt"`
}

// Evidence 是报告中一条指向正文 Block 的引用依据。
// Quote 保存前会校验：去除空白后必须逐字存在于对应 Block。
type Evidence struct {
	BlockID string `json:"blockId"`
	Quote   string `json:"quote"`
	Note    string `json:"note"`
}

// Analysis 是模型对某一版本文章的一次分析报告。
// ReadingVerdict 只允许 read / skim / skip，入库受 SQLite CHECK 约束。
type Analysis struct {
	ID             string     `json:"id"`
	ArticleID      string     `json:"articleId"`
	ContentHash    string     `json:"contentHash"`
	Markdown       string     `json:"markdown"`
	ReadingVerdict string     `json:"readingVerdict"`
	Reason         string     `json:"reason"`
	Evidence       []Evidence `json:"evidence"`
	ImagesAnalyzed int        `json:"imagesAnalyzed"`
	ModelName      string     `json:"modelName"`
	CreatedAt      string     `json:"createdAt"`
}

// Entry 是文章及其全部历史分析，分析按时间倒序（最新在前）。
type Entry struct {
	Article  Article    `json:"article"`
	Analyses []Analysis `json:"analyses"`
}

// HistoryItem 是侧栏列表的摘要行；ReadingVerdict/Reason 取最近一次分析。
type HistoryItem struct {
	ID             string `json:"id"`
	Title          string `json:"title"`
	Author         string `json:"author"`
	SourceURL      string `json:"sourceUrl"`
	CreatedAt      string `json:"createdAt"`
	ReadingVerdict string `json:"readingVerdict"`
	Reason         string `json:"reason"`
	ImageCount     int    `json:"imageCount"`
	AnalysisCount  int    `json:"analysisCount"`
}

// Configuration 是回传给前端的配置状态，刻意不包含 API key。
type Configuration struct {
	Ready      bool     `json:"ready"`
	Missing    []string `json:"missing"`
	BaseURL    string   `json:"baseUrl"`
	ModelName  string   `json:"modelName"`
	DataDir    string   `json:"dataDir"`
	MaxImages  int      `json:"maxImages"`
	AppVersion string   `json:"appVersion"`
}

// Progress 是任务进度事件，经 analysis:progress 推送到前端。
type Progress struct {
	Stage     string `json:"stage"`
	Message   string `json:"message"`
	ArticleID string `json:"articleId"`
}
