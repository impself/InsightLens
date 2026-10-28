package library

import (
	"context"
	"fmt"
	"log/slog"

	"insightlens/internal/domain"
)

func (l *Library) CopyAnalysisMarkdown(ctx context.Context, articleID, analysisID string) error {
	entry, err := l.store.Get(ctx, articleID)
	if err != nil {
		return err
	}
	for _, analysis := range entry.Analyses {
		if analysis.ID == analysisID {
			return l.copyText(analysis.Markdown)
		}
	}
	return fmt.Errorf("没有找到所选分析报告")
}

func (l *Library) ReadingPreferences(ctx context.Context) (domain.ReadingPreferences, error) {
	return l.store.ReadingPreferences(ctx)
}

func (l *Library) SaveReadingPreferences(ctx context.Context, preferences domain.ReadingPreferences) error {
	if err := l.store.SaveReadingPreferences(ctx, preferences); err != nil {
		return err
	}
	slog.Info("阅读设置已保存")
	return nil
}

func (l *Library) SetReadingFeedback(ctx context.Context, articleID string, feedback domain.ReadingFeedback) error {
	if err := l.store.SaveFeedback(ctx, articleID, feedback); err != nil {
		return err
	}
	slog.Info("阅读反馈已保存", "article_id", articleID, "value", feedback.Value)
	return nil
}
