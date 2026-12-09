// Package library 是面向前端的门面服务：组合 config/article/model/storage，
// 通过 mygo 暴露导入、分析、删除等桌面操作。
// 导入和分析由后台任务管理，进度与思考文本按任务分别推送。
package library

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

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
	stream   func(domain.StreamEvent) // 思考流增量回调；失败只记日志不拖垮任务
	openURL  func(string) error       // main 注入：系统浏览器
	copyText func(string) error       // main 注入：系统剪贴板
	tasks    *taskManager
}

// New 装配 Library；stream、openURL 与 copyText 由 main 注入能力。
func New(store *storage.Store, envPath, dataDir string, progress func(domain.Task), stream func(domain.StreamEvent), openURL, copyText func(string) error, imports, analyses int) *Library {
	return &Library{store: store, envPath: envPath, dataDir: dataDir, stream: stream, openURL: openURL, copyText: copyText, tasks: newTaskManager(imports, analyses, progress)}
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
		MaxConcurrentImports: cap(l.tasks.imports), MaxConcurrentAnalyses: cap(l.tasks.analyses),
		ChatContextCharacters: settings.ChatContextCharacters, ChatMaxOutputTokens: settings.ChatMaxOutputTokens,
		AppVersion: "0.1.0",
	}, nil
}

func (l *Library) List(ctx context.Context, query string) ([]domain.HistoryItem, error) {
	return l.store.List(ctx, query)
}

func (l *Library) Get(ctx context.Context, id string) (domain.Entry, error) {
	return l.store.Get(ctx, id)
}

// SetFavorite 设置文章收藏状态，分析期间同样可以使用。
func (l *Library) SetFavorite(ctx context.Context, articleID string, favorited bool) error {
	if strings.TrimSpace(articleID) == "" {
		return fmt.Errorf("文章编号不能为空")
	}
	if err := l.store.SetFavorite(ctx, articleID, favorited); err != nil {
		return err
	}
	slog.Info("文章收藏状态已更新", "article_id", articleID, "favorited", favorited)
	return nil
}

// Import 供命令行同步导入文章；桌面使用 StartImport 提交后台任务。
func (l *Library) Import(ctx context.Context, sourceURL string) (domain.Entry, error) {
	task, err := l.startImport(ctx, "", sourceURL, false, false)
	if err != nil {
		return domain.Entry{}, err
	}
	return l.waitEntry(ctx, task.ID)
}

// StartImport 提交导入任务；模型配置齐全时，导入完成后生成阅读卡。
func (l *Library) StartImport(ctx context.Context, taskID, sourceURL string, includeImages bool) (domain.Task, error) {
	return l.startImport(ctx, taskID, sourceURL, includeImages, true)
}

func (l *Library) startImport(ctx context.Context, taskID, sourceURL string, includeImages, analyze bool) (domain.Task, error) {
	settings, err := config.Load(l.envPath)
	if err != nil {
		return domain.Task{}, err
	}
	sourceURL = strings.TrimSpace(sourceURL)
	if sourceURL == "" {
		return domain.Task{}, fmt.Errorf("请输入微信公众号文章链接")
	}
	return l.tasks.start(ctx, domain.Task{ID: taskID, Kind: "import", SourceURL: sourceURL}, func(taskCtx context.Context, taskID string) error {
		entry, err := l.importArticle(taskCtx, taskID, sourceURL, settings)
		if err != nil {
			return err
		}
		if !analyze || len(settings.Missing()) > 0 {
			return nil
		}
		return l.analyzeArticle(taskCtx, taskID, entry, includeImages, settings, "card")
	})
}

func (l *Library) importArticle(ctx context.Context, taskID, sourceURL string, settings config.Config) (domain.Entry, error) {
	release, err := l.tasks.acquire(ctx, taskID, "import")
	if err != nil {
		return domain.Entry{}, err
	}
	defer release()
	l.tasks.stage(taskID, "fetching", "正在获取公众号正文与图片")
	importer := article.New(&http.Client{Timeout: settings.RequestTimeout}, article.Limits{
		MaxArticleCharacters: settings.MaxArticleCharacters,
		MaxImages:            settings.MaxImages, MaxImageBytes: settings.MaxImageBytes,
		MaxTotalImageBytes: settings.MaxTotalImageBytes,
	})
	imported, err := importer.Import(ctx, sourceURL)
	if err != nil {
		return domain.Entry{}, err
	}
	l.tasks.stage(taskID, "saving", "正在保存文章与图片")
	id, err := l.store.SaveArticle(ctx, imported)
	if err != nil {
		return domain.Entry{}, err
	}
	entry, err := l.store.Get(ctx, id)
	if err != nil {
		return domain.Entry{}, err
	}
	l.tasks.update(taskID, func(task *domain.Task) {
		task.ArticleID, task.Title = entry.Article.ID, entry.Article.Title
		task.Stage, task.Message = "imported", "文章原文已保存"
	})
	return entry, nil
}

// Analyze 供命令行同步分析，后台任务和桌面使用同一个执行过程。
func (l *Library) Analyze(ctx context.Context, articleID string, includeImages bool) (domain.Entry, error) {
	task, err := l.StartAnalysis(ctx, "", articleID, includeImages)
	if err != nil {
		return domain.Entry{}, err
	}
	return l.waitEntry(ctx, task.ID)
}

// StartAnalysis 提交已保存文章的后台分析任务。
func (l *Library) StartAnalysis(ctx context.Context, taskID, articleID string, includeImages bool) (domain.Task, error) {
	return l.startReading(ctx, taskID, articleID, includeImages, "deep")
}

func (l *Library) StartReadingCard(ctx context.Context, taskID, articleID string, includeImages bool) (domain.Task, error) {
	return l.startReading(ctx, taskID, articleID, includeImages, "card")
}

func (l *Library) loadModelSettings() (config.Config, error) {
	settings, err := config.Load(l.envPath)
	if err != nil {
		return config.Config{}, err
	}
	if missing := settings.Missing(); len(missing) > 0 {
		return config.Config{}, fmt.Errorf("请在 .env 中配置 %s，然后重新读取配置", strings.Join(missing, "、"))
	}
	return settings, nil
}

func newModelClient(settings config.Config) (*model.Client, error) {
	return model.New(&http.Client{Timeout: settings.RequestTimeout}, settings.BaseURL, settings.APIKey, settings.ModelName)
}

func (l *Library) startReading(ctx context.Context, taskID, articleID string, includeImages bool, mode string) (domain.Task, error) {
	settings, err := l.loadModelSettings()
	if err != nil {
		return domain.Task{}, err
	}
	if strings.TrimSpace(articleID) == "" {
		return domain.Task{}, fmt.Errorf("文章编号不能为空")
	}
	kind := "analyze"
	if mode == "card" {
		kind = "card"
	}
	return l.tasks.start(ctx, domain.Task{ID: taskID, Kind: kind, ArticleID: articleID}, func(taskCtx context.Context, taskID string) error {
		entry, err := l.store.Get(taskCtx, articleID)
		if err != nil {
			return err
		}
		l.tasks.update(taskID, func(task *domain.Task) {
			task.Title, task.SourceURL = entry.Article.Title, entry.Article.SourceURL
		})
		return l.analyzeArticle(taskCtx, taskID, entry, includeImages, settings, mode)
	})
}

func (l *Library) analyzeArticle(ctx context.Context, taskID string, entry domain.Entry, includeImages bool, settings config.Config, mode string) error {
	if err := l.tasks.claimArticle(taskID, entry.Article.ID); err != nil {
		return err
	}
	release, err := l.tasks.acquire(ctx, taskID, "analyze")
	if err != nil {
		return err
	}
	defer release()
	client, err := newModelClient(settings)
	if err != nil {
		return err
	}
	stageMessage := "正在分析正文"
	if includeImages {
		stageMessage = fmt.Sprintf("正在分析正文与 %d 张图片", len(entry.Article.Images))
	}
	batcher := newStreamBatcher(taskID, entry.Article.ID, l.stream)
	defer batcher.Close()
	readingContext, err := l.store.ReadingContext(ctx)
	if err != nil {
		return err
	}
	if mode == "card" {
		stageMessage = "正在生成简短阅读卡"
	}
	l.tasks.stage(taskID, "analyzing", stageMessage)
	analysis, err := client.AnalyzeReading(ctx, entry.Article, mode, readingContext, includeImages, batcher.Add)
	if err != nil {
		return err
	}
	// 保存报告前结束发送流程，保证思考增量先于阶段变化到达界面。
	batcher.Flush()
	batcher.Close()
	l.tasks.stage(taskID, "saving", "正在保存分析报告")
	return l.store.SaveAnalysis(ctx, analysis)
}

func (l *Library) waitEntry(ctx context.Context, taskID string) (domain.Entry, error) {
	task, err := l.tasks.wait(ctx, taskID)
	if err != nil {
		return domain.Entry{}, err
	}
	return l.store.Get(ctx, task.ArticleID)
}

func (l *Library) Tasks() []domain.Task { return l.tasks.list() }

// Delete 保护当前仍有任务使用的文章，其他文章可以正常删除。
func (l *Library) Delete(ctx context.Context, articleID string) error {
	l.tasks.mutex.Lock()
	defer l.tasks.mutex.Unlock()
	for _, task := range l.tasks.tasks {
		if task.state.ArticleID == articleID && !taskFinished(task.state) {
			return fmt.Errorf("这篇文章仍有任务，请等待完成或取消后删除")
		}
	}
	return l.store.Delete(ctx, articleID)
}

// Cancel 只取消指定任务，其他任务继续运行。
func (l *Library) Cancel(taskID string) { l.tasks.cancel(taskID) }

func (l *Library) CancelAll() { l.tasks.cancelAll() }

// Close 停止接收任务，并等待全部任务结束后释放服务。
func (l *Library) Close() { l.tasks.close() }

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
