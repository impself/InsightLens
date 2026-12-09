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
	Mode           string            `json:"mode"`
	Assessment     ReadingAssessment `json:"assessment"`
	ReadingContext ReadingContext    `json:"readingContext"`
	ID             string            `json:"id"`
	ArticleID      string            `json:"articleId"`
	ContentHash    string            `json:"contentHash"`
	Markdown       string            `json:"markdown"`
	ReadingVerdict string            `json:"readingVerdict"`
	Reason         string            `json:"reason"`
	Evidence       []Evidence        `json:"evidence"`
	Classification Classification    `json:"classification"`
	ImagesAnalyzed int               `json:"imagesAnalyzed"`
	ModelName      string            `json:"modelName"`
	CreatedAt      string            `json:"createdAt"`
}

// Entry 是文章及其全部历史分析，分析按时间倒序（最新在前）。
type Entry struct {
	Feedback       ReadingFeedback `json:"feedback"`
	Article        Article         `json:"article"`
	Analyses       []Analysis      `json:"analyses"`
	Favorited      bool            `json:"favorited"`
	Classification Classification  `json:"classification"`
}

// HistoryItem 是侧栏列表的摘要行；ReadingVerdict/Reason 取最近一次分析。
type HistoryItem struct {
	ID             string         `json:"id"`
	Title          string         `json:"title"`
	Author         string         `json:"author"`
	SourceURL      string         `json:"sourceUrl"`
	CreatedAt      string         `json:"createdAt"`
	ReadingVerdict string         `json:"readingVerdict"`
	Reason         string         `json:"reason"`
	ImageCount     int            `json:"imageCount"`
	AnalysisCount  int            `json:"analysisCount"`
	Favorited      bool           `json:"favorited"`
	FavoritedAt    string         `json:"favoritedAt"`
	Classification Classification `json:"classification"`
}

// Configuration 是回传给前端的配置状态，刻意不包含 API key。
type Configuration struct {
	Ready                 bool     `json:"ready"`
	Missing               []string `json:"missing"`
	BaseURL               string   `json:"baseUrl"`
	ModelName             string   `json:"modelName"`
	DataDir               string   `json:"dataDir"`
	MaxImages             int      `json:"maxImages"`
	MaxConcurrentImports  int      `json:"maxConcurrentImports"`
	MaxConcurrentAnalyses int      `json:"maxConcurrentAnalyses"`
	ChatContextCharacters int      `json:"chatContextCharacters"`
	ChatMaxOutputTokens   int      `json:"chatMaxOutputTokens"`
	AppVersion            string   `json:"appVersion"`
}

// Task 是后台任务的当前状态；Seq 用于识别较早的状态通知。
type Task struct {
	TopicID   string `json:"topicId,omitempty"`
	ResultID  string `json:"resultId"`
	ID        string `json:"id"`
	Kind      string `json:"kind"`
	SourceURL string `json:"sourceUrl"`
	Title     string `json:"title"`
	Stage     string `json:"stage"`
	Message   string `json:"message"`
	ArticleID string `json:"articleId"`
	Error     string `json:"error"`
	Seq       int    `json:"seq"`
}

// StreamEvent 是分析过程的流式增量（当前为模型思考片段），经 analysis:stream 推送到前端。
// TaskID 区分并发任务，Seq 在一次任务内递增。
type StreamEvent struct {
	TaskID    string `json:"taskId"`
	Seq       int    `json:"seq"`
	ArticleID string `json:"articleId"`
	Kind      string `json:"kind"` // reasoning：模型思考增量
	Delta     string `json:"delta"`
}
