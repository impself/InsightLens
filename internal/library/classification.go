package library

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"insightlens/internal/config"
	"insightlens/internal/domain"
	"insightlens/internal/model"
)

func (l *Library) Categories() []domain.Category { return domain.Categories() }

// StartClassification 为已保存文章补充主题和标签，与报告分析共用并发上限。
func (l *Library) StartClassification(ctx context.Context, taskID, articleID string) (domain.Task, error) {
	if strings.TrimSpace(articleID) == "" {
		return domain.Task{}, fmt.Errorf("文章编号不能为空")
	}
	settings, err := config.Load(l.envPath)
	if err != nil {
		return domain.Task{}, err
	}
	if missing := settings.Missing(); len(missing) > 0 {
		return domain.Task{}, fmt.Errorf("请在 .env 中配置 %s，然后重新读取配置", strings.Join(missing, "、"))
	}
	return l.tasks.start(ctx, domain.Task{ID: taskID, Kind: "classify", ArticleID: articleID}, func(taskCtx context.Context, taskID string) error {
		entry, err := l.store.Get(taskCtx, articleID)
		if err != nil {
			return err
		}
		l.tasks.update(taskID, func(task *domain.Task) {
			task.Title, task.SourceURL = entry.Article.Title, entry.Article.SourceURL
		})
		release, err := l.tasks.acquire(taskCtx, taskID, "classify")
		if err != nil {
			return err
		}
		defer release()
		client, err := model.New(&http.Client{Timeout: settings.RequestTimeout}, settings.BaseURL, settings.APIKey, settings.ModelName)
		if err != nil {
			return err
		}
		batcher := newStreamBatcher(taskID, articleID, l.stream)
		defer batcher.Close()
		l.tasks.stage(taskID, "analyzing", "正在生成文章分类与标签")
		classification, err := client.Classify(taskCtx, entry.Article, batcher.Add)
		if err != nil {
			return err
		}
		batcher.Flush()
		batcher.Close()
		l.tasks.stage(taskID, "saving", "正在保存文章分类与标签")
		return l.store.SaveClassification(taskCtx, articleID, entry.Article.ContentHash, classification)
	})
}

// SetCategory 修改主题时保留标签，并保护正在使用文章的任务。
func (l *Library) SetCategory(ctx context.Context, articleID, category string) error {
	l.tasks.mutex.Lock()
	defer l.tasks.mutex.Unlock()
	for _, task := range l.tasks.tasks {
		if task.state.Kind != "chat" && task.state.ArticleID == articleID && !taskFinished(task.state) {
			return fmt.Errorf("这篇文章仍有任务，请等待完成或取消后修改分类")
		}
	}
	if err := l.store.SetCategory(ctx, articleID, category); err != nil {
		return err
	}
	slog.Info("文章主题已修改", "article_id", articleID, "category", category)
	return nil
}
