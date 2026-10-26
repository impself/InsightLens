// Package library 是面向前端的门面服务：组合 config/article/model/storage，
// 通过 mygo 暴露导入、分析、删除等桌面操作。
// 所有耗时操作共享一个任务槽——同一时间只跑一个任务，可取消，进度经回调推送。
package library

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"insightlens/internal/article"
	"insightlens/internal/config"
	"insightlens/internal/domain"
	"insightlens/internal/model"
	"insightlens/internal/storage"
)

// Library 组合存储、导入与模型调用，供 mygo.Bind 暴露给前端。
type Library struct {
	store    *storage.Store
	envPath  string // .env 路径；每次操作重新读取，配置改动即时生效
	dataDir  string
	progress func(domain.Progress) // 阶段变化时回调；finish 固定补发一次 idle
	openURL  func(string) error    // main 注入：系统浏览器
	copyText func(string) error    // main 注入：系统剪贴板
	mutex    sync.Mutex            // 保护 cancel/active 组成的单任务槽
	cancel   context.CancelFunc
	active   bool
}

// New 装配 Library；openURL 与 copyText 由 main 注入系统能力。
func New(store *storage.Store, envPath, dataDir string, progress func(domain.Progress), openURL, copyText func(string) error) *Library {
	return &Library{store: store, envPath: envPath, dataDir: dataDir, progress: progress, openURL: openURL, copyText: copyText}
}

// Configuration 重新读取 .env 并汇总状态；不回传 API key。
func (l *Library) Configuration() (domain.Configuration, error) {
	settings, err := config.Load(l.envPath)
	if err != nil {
		return domain.Configuration{}, err
	}
	missing := settings.Missing()
	return domain.Configuration{
		Ready: len(missing) == 0, Missing: missing, BaseURL: settings.BaseURL,
		ModelName: settings.ModelName, DataDir: l.dataDir, MaxImages: settings.MaxImages,
		AppVersion: "0.1.0",
	}, nil
}

func (l *Library) List(ctx context.Context, query string) ([]domain.HistoryItem, error) {
	return l.store.List(ctx, query)
}

func (l *Library) Get(ctx context.Context, id string) (domain.Entry, error) {
	return l.store.Get(ctx, id)
}

// Import 抓取并保存文章，不含模型调用——导入本身不要求配置齐全。
func (l *Library) Import(ctx context.Context, sourceURL string) (domain.Entry, error) {
	settings, err := config.Load(l.envPath)
	if err != nil {
		return domain.Entry{}, err
	}
	taskCtx, finish, err := l.begin(ctx)
	if err != nil {
		return domain.Entry{}, err
	}
	defer finish()
	l.emit("fetching", "正在获取公众号正文与图片", "")
	importer := article.New(&http.Client{Timeout: settings.RequestTimeout}, article.Limits{
		MaxArticleCharacters: settings.MaxArticleCharacters,
		MaxImages:            settings.MaxImages, MaxImageBytes: settings.MaxImageBytes,
		MaxTotalImageBytes: settings.MaxTotalImageBytes,
	})
	imported, err := importer.Import(taskCtx, strings.TrimSpace(sourceURL))
	if err != nil {
		return domain.Entry{}, err
	}
	l.emit("saving", "正在保存文章与图片", imported.ID)
	id, err := l.store.SaveArticle(taskCtx, imported)
	if err != nil {
		return domain.Entry{}, err
	}
	return l.store.Get(taskCtx, id)
}

// Analyze 调用远程模型分析已保存文章并落库；includeImages 控制是否附带图片。
// 配置缺失直接报错。模型请求失败时文章仍在本地，修正配置后可重新分析。
func (l *Library) Analyze(ctx context.Context, articleID string, includeImages bool) (domain.Entry, error) {
	settings, err := config.Load(l.envPath)
	if err != nil {
		return domain.Entry{}, err
	}
	if missing := settings.Missing(); len(missing) > 0 {
		return domain.Entry{}, fmt.Errorf("请在 .env 中配置 %s，然后重新读取配置", strings.Join(missing, "、"))
	}
	taskCtx, finish, err := l.begin(ctx)
	if err != nil {
		return domain.Entry{}, err
	}
	defer finish()
	entry, err := l.store.Get(taskCtx, articleID)
	if err != nil {
		return domain.Entry{}, err
	}
	client, err := model.New(&http.Client{Timeout: settings.RequestTimeout}, settings.BaseURL, settings.APIKey, settings.ModelName)
	if err != nil {
		return domain.Entry{}, err
	}
	stageMessage := "正在分析正文"
	if includeImages {
		stageMessage = fmt.Sprintf("正在分析正文与 %d 张图片", len(entry.Article.Images))
	}
	l.emit("analyzing", stageMessage, articleID)
	analysis, err := client.Analyze(taskCtx, entry.Article, includeImages)
	if err != nil {
		return domain.Entry{}, err
	}
	l.emit("saving", "正在检查引用并保存分析报告", articleID)
	if err := l.store.SaveAnalysis(taskCtx, analysis); err != nil {
		return domain.Entry{}, err
	}
	return l.store.Get(taskCtx, articleID)
}

// Delete 删除文章及级联的分析记录；任务进行中拒绝删除。
func (l *Library) Delete(ctx context.Context, articleID string) error {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	if l.active {
		return fmt.Errorf("请等待当前任务完成或取消任务后删除文章")
	}
	return l.store.Delete(ctx, articleID)
}

// Cancel 请求取消当前任务；进行中的网络请求随 context 一并中断。
func (l *Library) Cancel() {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	if l.cancel != nil {
		l.cancel()
	}
}

// OpenSource 用系统浏览器打开文章原文链接。
func (l *Library) OpenSource(ctx context.Context, articleID string) error {
	entry, err := l.store.Get(ctx, articleID)
	if err != nil {
		return err
	}
	return l.openURL(entry.Article.SourceURL)
}

// CopyMarkdown 复制最近一次分析的 Markdown 到剪贴板。
func (l *Library) CopyMarkdown(ctx context.Context, articleID string) error {
	entry, err := l.store.Get(ctx, articleID)
	if err != nil {
		return err
	}
	if len(entry.Analyses) == 0 {
		return fmt.Errorf("这篇文章还没有分析报告")
	}
	return l.copyText(entry.Analyses[0].Markdown)
}

// begin 占用任务槽并派生可取消的 taskCtx；返回的 finish 必须 defer 调用，
// 负责释放任务槽并通知前端回到 idle。
func (l *Library) begin(ctx context.Context) (context.Context, func(), error) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	if l.active {
		return nil, nil, fmt.Errorf("已有任务正在进行，请等待完成或取消任务")
	}
	taskCtx, cancel := context.WithCancel(ctx)
	l.cancel = cancel
	l.active = true
	finish := func() {
		cancel()
		l.emit("idle", "", "")
		l.mutex.Lock()
		l.cancel = nil
		l.active = false
		l.mutex.Unlock()
	}
	return taskCtx, finish, nil
}

// emit 推送一条进度事件到前端。
func (l *Library) emit(stage, message, articleID string) {
	l.progress(domain.Progress{Stage: stage, Message: message, ArticleID: articleID})
}
