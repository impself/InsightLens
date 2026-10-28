package library

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"insightlens/internal/config"
	"insightlens/internal/domain"
	"insightlens/internal/model"
)

func (l *Library) SearchSources(ctx context.Context, query string) (domain.SourceSearch, error) {
	query = strings.TrimSpace(query)
	if query == "" || utf8.RuneCountInString(query) > 200 {
		return domain.SourceSearch{}, fmt.Errorf("正文关键词需要包含 1 至 200 个字符")
	}
	return l.store.SearchPassages(ctx, []string{query})
}

func (l *Library) ResearchHistory(ctx context.Context) ([]domain.ResearchItem, error) {
	return l.store.ResearchHistory(ctx)
}

func (l *Library) Research(ctx context.Context, id string) (domain.ResearchReport, error) {
	return l.store.Research(ctx, id)
}

// StartResearch 让问题检索和文章比较共用任务取消、流式输出与模型并发限制。
func (l *Library) StartResearch(ctx context.Context, taskID, question string, articleIDs []string) (domain.Task, error) {
	question = strings.TrimSpace(question)
	if question == "" || utf8.RuneCountInString(question) > 2000 {
		return domain.Task{}, fmt.Errorf("资料问题需要包含 1 至 2000 个字符")
	}
	kind := "research"
	if len(articleIDs) > 0 {
		if len(articleIDs) < 2 || len(articleIDs) > 5 {
			return domain.Task{}, fmt.Errorf("文章比较需要选择二至五篇文章")
		}
		seen := make(map[string]bool)
		for _, id := range articleIDs {
			if id == "" || seen[id] {
				return domain.Task{}, fmt.Errorf("比较文章编号不能为空或重复")
			}
			seen[id] = true
		}
		kind = "compare"
	}
	settings, err := config.Load(l.envPath)
	if err != nil {
		return domain.Task{}, err
	}
	if missing := settings.Missing(); len(missing) > 0 {
		return domain.Task{}, fmt.Errorf("请在 .env 中配置 %s，然后重新读取配置", strings.Join(missing, "、"))
	}
	return l.tasks.start(ctx, domain.Task{ID: taskID, Kind: kind, Title: question}, func(taskCtx context.Context, id string) error {
		release, err := l.tasks.acquire(taskCtx, id, kind)
		if err != nil {
			return err
		}
		defer release()
		client, err := model.New(&http.Client{Timeout: settings.RequestTimeout}, settings.BaseURL, settings.APIKey, settings.ModelName)
		if err != nil {
			return err
		}
		readingContext, err := l.store.ReadingContext(taskCtx)
		if err != nil {
			return err
		}
		batcher := newStreamBatcher(id, "", l.stream)
		defer batcher.Close()
		l.tasks.stage(id, "analyzing", "正在检索已保存的正文资料")
		report := domain.ResearchReport{References: []domain.SourceReference{}, Keywords: []string{}, ReadingContext: readingContext}
		var passages []domain.SourcePassage
		if kind == "compare" {
			passages, err = l.store.ArticlePassages(taskCtx, articleIDs)
			if err != nil {
				return err
			}
			report.TotalMatches = len(passages)
		} else {
			terms, err := client.SearchTerms(taskCtx, question, batcher.Add)
			if err != nil {
				return err
			}
			terms, err = expandSearchTerms(terms)
			if err != nil {
				return err
			}
			found, err := l.store.SearchPassages(taskCtx, terms)
			if err != nil {
				return err
			}
			passages, report.Keywords, report.TotalMatches = found.Passages, terms, found.Total
		}
		report.SourceCount = len(passages)
		if len(passages) == 0 {
			report.Markdown = "没有找到匹配的已保存正文。可以修改问题，或使用具体关键词检索；当前资料不足以回答这个问题。"
		} else {
			l.tasks.stage(id, "analyzing", "正在根据原文分析方法、条件与依据")
			generated, err := client.Research(taskCtx, kind, question, passages, readingContext, batcher.Add)
			if err != nil {
				return err
			}
			report.Markdown, report.References = generated.Markdown, generated.References
		}
		report.ID, report.Kind, report.Question = id, kind, question
		report.ModelName, report.CreatedAt = settings.ModelName, time.Now().UTC().Format(time.RFC3339Nano)
		batcher.Flush()
		batcher.Close()
		l.tasks.stage(id, "saving", "正在保存资料分析与原文依据")
		if err := l.store.SaveResearch(taskCtx, report); err != nil {
			return err
		}
		l.tasks.update(id, func(task *domain.Task) { task.ResultID = id })
		return nil
	})
}
