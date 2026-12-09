package library

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"insightlens/internal/domain"
	"insightlens/internal/model"
)

func (l *Library) TopicReport(ctx context.Context, id string) (domain.TopicReport, error) {
	return l.store.TopicReport(ctx, id)
}

func (l *Library) TopicReports(ctx context.Context, topicID string) ([]domain.TopicReportItem, error) {
	return l.store.TopicReports(ctx, topicID)
}

func (l *Library) StartTopicQuestion(ctx context.Context, taskID, topicID, question string) (domain.Task, error) {
	question = strings.TrimSpace(question)
	if question == "" || utf8.RuneCountInString(question) > 2000 || strings.ContainsRune(question, 0) {
		return domain.Task{}, fmt.Errorf("专题问题需要包含一至两千个字符")
	}
	return l.startTopicAnalysis(ctx, taskID, topicID, "", question)
}

func (l *Library) StartNovelty(ctx context.Context, taskID, topicID, articleID string) (domain.Task, error) {
	if articleID == "" {
		return domain.Task{}, fmt.Errorf("请选择需要判断新增价值的文章")
	}
	return l.startTopicAnalysis(ctx, taskID, topicID, articleID, "这篇文章对当前学习目标有哪些新增阅读价值？")
}

func (l *Library) startTopicAnalysis(ctx context.Context, taskID, topicID, articleID, question string) (domain.Task, error) {
	settings, err := l.loadModelSettings()
	if err != nil {
		return domain.Task{}, err
	}
	if topicID == "" {
		return domain.Task{}, fmt.Errorf("请选择专题")
	}
	kind := "topic_qa"
	if articleID != "" {
		kind = "novelty"
	}
	return l.tasks.start(ctx, domain.Task{ID: taskID, Kind: kind, TopicID: topicID, ArticleID: articleID, Title: question}, func(taskCtx context.Context, id string) error {
		release, err := l.tasks.acquire(taskCtx, id, kind)
		if err != nil {
			return err
		}
		defer release()
		report, passages, history, err := l.prepareTopicAnalysis(taskCtx, topicID, articleID, question)
		if err != nil {
			return err
		}
		client, err := newModelClient(settings)
		if err != nil {
			return err
		}
		batcher := newStreamBatcher(id, articleID, l.stream)
		defer batcher.Close()
		l.tasks.stage(id, "analyzing", "正在结合专题目标与选定原文分析")
		report, err = client.TopicAnalysis(taskCtx, report, passages, history, settings.ChatMaxOutputTokens, batcher.Add)
		if err != nil {
			return err
		}
		report.ID, report.ModelName, report.CreatedAt = id, settings.ModelName, time.Now().UTC().Format(time.RFC3339Nano)
		batcher.Flush()
		batcher.Close()
		l.tasks.stage(id, "saving", "正在保存专题分析与资料范围")
		if err := l.store.SaveTopicReport(taskCtx, report); err != nil {
			return err
		}
		l.tasks.update(id, func(task *domain.Task) { task.ResultID = id })
		return nil
	})
}

func (l *Library) prepareTopicAnalysis(ctx context.Context, topicID, articleID, question string) (domain.TopicReport, []domain.SourcePassage, []domain.TopicReport, error) {
	report := domain.TopicReport{TopicID: topicID, ArticleID: articleID, Question: question, Kind: "qa", Priors: []domain.NoveltyPrior{}, Notes: []domain.TopicNoteContext{}}
	workspace, err := l.store.TopicWorkspace(ctx, topicID)
	if err != nil {
		return report, nil, nil, err
	}
	if workspace.Archived {
		return report, nil, nil, fmt.Errorf("请恢复专题后提交分析请求")
	}
	report.Topic = workspace.Topic
	preferences, err := l.store.ReadingPreferences(ctx)
	if err != nil {
		return report, nil, nil, err
	}
	preferences.Project, preferences.Goal = workspace.Title, workspace.Goal
	report.ReadingContext = domain.ReadingContext{Preferences: preferences, Feedback: []domain.FeedbackExample{}}
	ids := workspace.ArticleIDs
	termsText := []string{question, workspace.Goal}
	if articleID != "" {
		if !slices.Contains(ids, articleID) {
			return report, nil, nil, fmt.Errorf("目标文章需要属于当前专题")
		}
		report.Kind = "novelty"
		report.Priors, err = l.store.NoveltyCandidates(ctx, topicID, articleID)
		if err != nil {
			return report, nil, nil, err
		}
		report.EligiblePriors = len(report.Priors)
		ids = []string{articleID}
		for _, prior := range report.Priors {
			ids = append(ids, prior.ArticleID)
		}
	} else {
		report.Notes, err = l.store.TopicContextNotes(ctx, topicID)
		if err != nil {
			return report, nil, nil, err
		}
	}
	passages, err := l.store.ArticlePassages(ctx, ids)
	if err != nil {
		return report, nil, nil, err
	}
	if articleID != "" {
		targetSnippets := 0
		for _, passage := range passages {
			if passage.ArticleID == articleID {
				if targetSnippets == 0 {
					termsText = append(termsText, passage.Title)
				}
				if targetSnippets < 6 {
					runes := []rune(passage.Text)
					termsText = append(termsText, string(runes[:min(len(runes), 120)]))
					targetSnippets++
				}
			}
		}
	}
	terms, err := expandSearchTerms(termsText)
	if err != nil {
		return report, nil, nil, err
	}
	report, passages, err = model.PrepareTopicContext(report, passages, terms)
	if err != nil {
		return report, nil, nil, err
	}
	history := []domain.TopicReport{}
	if report.Kind == "qa" {
		previous, err := l.store.RecentTopicQuestions(ctx, topicID, report.Topic.Revision)
		if err != nil {
			return report, nil, nil, err
		}
		for _, item := range previous {
			if topicHistoryCurrent(item, report) {
				history = append(history, item)
			}
		}
	}
	return report, passages, history, nil
}

func topicHistoryCurrent(previous, current domain.TopicReport) bool {
	for _, source := range previous.Materials {
		if !slices.ContainsFunc(current.Materials, func(item domain.TopicMaterial) bool {
			return item.ArticleID == source.ArticleID && item.ContentHash == source.ContentHash
		}) {
			return false
		}
	}
	for _, source := range previous.Notes {
		if !slices.ContainsFunc(current.Notes, func(item domain.TopicNoteContext) bool {
			return item.ID == source.ID && item.Revision == source.Revision
		}) {
			return false
		}
	}
	return true
}
