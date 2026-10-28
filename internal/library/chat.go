package library

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"insightlens/internal/config"
	"insightlens/internal/domain"
	"insightlens/internal/model"
)

func (l *Library) ChatHistory(ctx context.Context, articleID string) ([]domain.ChatTurn, error) {
	return l.store.ChatHistory(ctx, articleID)
}

// StartChat 与后台模型任务共用并发限制，当前阅读页不必等待请求结束。
func (l *Library) StartChat(ctx context.Context, taskID, articleID, analysisID, question string) (domain.Task, error) {
	question = strings.TrimSpace(question)
	if err := domain.ValidateChatQuestion(question); err != nil {
		return domain.Task{}, err
	}
	if strings.TrimSpace(articleID) == "" {
		return domain.Task{}, fmt.Errorf("请打开一篇文章后提问")
	}
	settings, err := config.Load(l.envPath)
	if err != nil {
		return domain.Task{}, err
	}
	if missing := settings.Missing(); len(missing) > 0 {
		return domain.Task{}, fmt.Errorf("请在 .env 中配置 %s，然后重新读取配置", strings.Join(missing, "、"))
	}
	return l.tasks.start(ctx, domain.Task{ID: taskID, Kind: "chat", ArticleID: articleID, Title: question}, func(taskCtx context.Context, id string) error {
		entry, err := l.store.Get(taskCtx, articleID)
		if err != nil {
			return err
		}
		var selectedAnalysis domain.Analysis
		if analysisID != "" {
			for _, analysis := range entry.Analyses {
				if analysis.ID == analysisID {
					selectedAnalysis = analysis
					break
				}
			}
			if selectedAnalysis.ID == "" {
				return fmt.Errorf("没有找到当前文章所选的分析报告")
			}
		}
		release, err := l.tasks.acquire(taskCtx, id, "chat")
		if err != nil {
			return err
		}
		defer release()
		history, err := l.store.ChatHistory(taskCtx, articleID)
		if err != nil {
			return err
		}
		readingContext, err := l.store.ReadingContext(taskCtx)
		if err != nil {
			return err
		}
		client, err := model.New(&http.Client{Timeout: settings.RequestTimeout}, settings.BaseURL, settings.APIKey, settings.ModelName)
		if err != nil {
			return err
		}
		batcher := newStreamBatcher(id, articleID, l.stream)
		defer batcher.Close()
		l.tasks.stage(id, "analyzing", "阅读助手正在结合当前文章回答")
		turn, err := client.Chat(taskCtx, entry.Article, selectedAnalysis, question, history, readingContext, batcher.Add)
		if err != nil {
			return err
		}
		turn.ID, turn.CreatedAt = id, time.Now().UTC().Format(time.RFC3339Nano)
		batcher.Flush()
		batcher.Close()
		l.tasks.stage(id, "saving", "正在保存阅读对话与原文依据")
		if err := l.store.SaveChatTurn(taskCtx, turn); err != nil {
			return err
		}
		l.tasks.update(id, func(task *domain.Task) { task.ResultID = id })
		return nil
	})
}

func (l *Library) ClearChat(ctx context.Context, articleID string) error {
	if strings.TrimSpace(articleID) == "" {
		return fmt.Errorf("文章编号不能为空")
	}
	l.tasks.mutex.Lock()
	defer l.tasks.mutex.Unlock()
	for _, task := range l.tasks.tasks {
		if task.state.Kind == "chat" && task.state.ArticleID == articleID && !taskFinished(task.state) {
			return fmt.Errorf("请停止当前阅读助手请求后清空对话")
		}
	}
	if err := l.store.ClearChat(ctx, articleID); err != nil {
		return err
	}
	slog.Info("文章阅读对话已清空", "article_id", articleID)
	return nil
}
