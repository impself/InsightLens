package library

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"insightlens/internal/domain"
	"insightlens/internal/model"
)

func (l *Library) ChatHistory(ctx context.Context, articleID string) ([]domain.ChatTurn, error) {
	return l.store.ChatHistory(ctx, articleID)
}

// StartChat 与后台模型任务共用并发限制，当前阅读页不必等待请求结束。
func (l *Library) StartChat(ctx context.Context, taskID string, request domain.ChatRequest) (domain.Task, error) {
	request.Question = strings.TrimSpace(request.Question)
	if err := domain.ValidateChatQuestion(request.Question); err != nil {
		return domain.Task{}, err
	}
	if strings.TrimSpace(request.ArticleID) == "" || request.ContentHash == "" {
		return domain.Task{}, fmt.Errorf("请打开一篇文章后提问")
	}
	settings, err := l.loadModelSettings()
	if err != nil {
		return domain.Task{}, err
	}
	return l.tasks.start(ctx, domain.Task{ID: taskID, Kind: "chat", ArticleID: request.ArticleID, Title: request.Question}, func(taskCtx context.Context, id string) error {
		entry, err := l.store.Get(taskCtx, request.ArticleID)
		if err != nil {
			return err
		}
		var selectedAnalysis domain.Analysis
		if request.AnalysisID != "" {
			for _, analysis := range entry.Analyses {
				if analysis.ID == request.AnalysisID {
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
		history, err := l.store.ChatHistory(taskCtx, request.ArticleID)
		if err != nil {
			return err
		}
		memories, err := l.store.ChatMemories(taskCtx, request.ArticleID)
		if err != nil {
			return err
		}
		terms, err := expandSearchTerms([]string{request.Question, request.Selection.Quote})
		if err != nil {
			return err
		}
		followTerms := []string{}
		if len(history) > 0 {
			followTerms, err = expandSearchTerms([]string{history[len(history)-1].Question})
			if err != nil {
				return err
			}
		}
		readingContext, err := l.store.ReadingContext(taskCtx)
		if err != nil {
			return err
		}
		client, err := newModelClient(settings)
		if err != nil {
			return err
		}
		batcher := newStreamBatcher(id, request.ArticleID, l.stream)
		defer batcher.Close()
		l.tasks.stage(id, "analyzing", "阅读助手正在结合当前文章回答")
		turn, err := client.Chat(taskCtx, model.ChatInput{Article: entry.Article, Analysis: selectedAnalysis, Request: request, History: history, Memories: memories, ReadingContext: readingContext, Terms: terms, FollowTerms: followTerms, CharacterLimit: settings.ChatContextCharacters, MaxOutputTokens: settings.ChatMaxOutputTokens}, batcher.Add)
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
		slog.Info("阅读助手上下文已保存", "task_id", id, "article_id", request.ArticleID, "input_characters", turn.Context.InputCharacters, "source_blocks", turn.Context.SourceBlocks, "history_turns", len(turn.ContextTurnIDs), "recalled_turns", len(turn.Context.RecalledTurnIDs), "memories", len(turn.Context.MemoryIDs))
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
	if err := l.ensureChatIdle(articleID); err != nil {
		return err
	}
	if err := l.store.ClearChat(ctx, articleID); err != nil {
		return err
	}
	slog.Info("文章阅读对话与关联记忆已清空", "article_id", articleID)
	return nil
}

// 调用方持有任务互斥锁，保证记忆更改与新问答提交之间的顺序。
func (l *Library) ensureChatIdle(articleID string) error {
	for _, task := range l.tasks.tasks {
		if task.state.Kind == "chat" && task.state.ArticleID == articleID && !taskFinished(task.state) {
			return fmt.Errorf("请停止当前阅读助手请求后修改记忆或清空对话")
		}
	}
	return nil
}

func (l *Library) ChatMemories(ctx context.Context, articleID string) ([]domain.ChatMemory, error) {
	return l.store.ChatMemories(ctx, articleID)
}

func (l *Library) SaveChatMemory(ctx context.Context, memory domain.ChatMemory) (domain.ChatMemory, error) {
	if err := memory.Validate(); err != nil {
		return domain.ChatMemory{}, err
	}
	l.tasks.mutex.Lock()
	defer l.tasks.mutex.Unlock()
	if err := l.ensureChatIdle(memory.ArticleID); err != nil {
		return domain.ChatMemory{}, err
	}
	saved, err := l.store.SaveChatMemory(ctx, memory)
	if err != nil {
		return domain.ChatMemory{}, err
	}
	slog.Info("文章记忆已保存", "article_id", saved.ArticleID, "memory_id", saved.ID, "kind", saved.Kind)
	return saved, nil
}

func (l *Library) DeleteChatMemory(ctx context.Context, articleID, memoryID string) error {
	l.tasks.mutex.Lock()
	defer l.tasks.mutex.Unlock()
	if err := l.ensureChatIdle(articleID); err != nil {
		return err
	}
	if err := l.store.DeleteChatMemory(ctx, articleID, memoryID); err != nil {
		return err
	}
	slog.Info("文章记忆已删除", "article_id", articleID, "memory_id", memoryID)
	return nil
}
