package library

import (
	"context"
	"fmt"
	"time"

	"insightlens/internal/domain"
)

func (l *Library) ReaderProfile(ctx context.Context) (domain.ReaderProfile, error) {
	return l.store.ReaderProfile(ctx)
}

func (l *Library) ReaderInsight(ctx context.Context, id string) (domain.ReaderInsight, error) {
	return l.store.ReaderInsight(ctx, id)
}

func (l *Library) ReaderInsights(ctx context.Context) ([]domain.ReaderInsightItem, error) {
	return l.store.ReaderInsights(ctx)
}

func (l *Library) StartReaderInsight(ctx context.Context, taskID string) (domain.Task, error) {
	settings, err := l.loadModelSettings()
	if err != nil {
		return domain.Task{}, err
	}
	return l.tasks.start(ctx, domain.Task{ID: taskID, Kind: "profile", Title: "个人阅读画像"}, func(taskCtx context.Context, id string) error {
		release, err := l.tasks.acquire(taskCtx, id, "profile")
		if err != nil {
			return err
		}
		defer release()
		profile, err := l.store.ReaderProfile(taskCtx)
		if err != nil {
			return err
		}
		if profile.Statistics.Articles == 0 {
			return fmt.Errorf("导入文章并记录阅读信息后，可以生成画像建议")
		}
		client, err := newModelClient(settings)
		if err != nil {
			return err
		}
		batcher := newStreamBatcher(id, "", l.stream)
		defer batcher.Close()
		l.tasks.stage(id, "analyzing", "正在结合阅读目标、笔记与资料分布生成建议")
		insight, err := client.ReaderInsight(taskCtx, profile, batcher.Add)
		if err != nil {
			return err
		}
		insight.ID, insight.ModelName, insight.CreatedAt = id, settings.ModelName, time.Now().UTC().Format(time.RFC3339Nano)
		batcher.Flush()
		batcher.Close()
		l.tasks.stage(id, "saving", "正在保存画像建议与使用的记录")
		if err := l.store.SaveReaderInsight(taskCtx, insight); err != nil {
			return err
		}
		l.tasks.update(id, func(task *domain.Task) { task.ResultID = id })
		return nil
	})
}
