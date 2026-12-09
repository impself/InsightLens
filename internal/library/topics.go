package library

import (
	"context"
	"fmt"
	"log/slog"

	"insightlens/internal/domain"
)

func (l *Library) Topics(ctx context.Context) ([]domain.TopicItem, error) {
	return l.store.Topics(ctx)
}

func (l *Library) TopicWorkspace(ctx context.Context, id string) (domain.TopicWorkspace, error) {
	return l.store.TopicWorkspace(ctx, id)
}

// 调用方持有任务互斥锁，资料更改与专题分析提交保持明确顺序。
func (l *Library) ensureTopicIdle(id string) error {
	for _, task := range l.tasks.tasks {
		if id != "" && task.state.TopicID == id && !taskFinished(task.state) {
			return fmt.Errorf("请等待当前专题分析完成，或停止请求后更改专题资料")
		}
	}
	return nil
}

func (l *Library) SaveTopic(ctx context.Context, topic domain.Topic) (domain.Topic, error) {
	l.tasks.mutex.Lock()
	defer l.tasks.mutex.Unlock()
	if err := l.ensureTopicIdle(topic.ID); err != nil {
		return domain.Topic{}, err
	}
	saved, err := l.store.SaveTopic(ctx, topic)
	if err == nil {
		slog.Info("专题已保存", "topic_id", saved.ID, "revision", saved.Revision)
	}
	return saved, err
}

func (l *Library) SetTopicArticles(ctx context.Context, id string, revision int, ids []string) (domain.Topic, error) {
	l.tasks.mutex.Lock()
	defer l.tasks.mutex.Unlock()
	if err := l.ensureTopicIdle(id); err != nil {
		return domain.Topic{}, err
	}
	return l.store.SetTopicArticles(ctx, id, revision, ids)
}

func (l *Library) SetTopicNotes(ctx context.Context, id string, revision int, ids []string) (domain.Topic, error) {
	l.tasks.mutex.Lock()
	defer l.tasks.mutex.Unlock()
	if err := l.ensureTopicIdle(id); err != nil {
		return domain.Topic{}, err
	}
	return l.store.SetTopicNotes(ctx, id, revision, ids)
}

func (l *Library) SaveTopicNote(ctx context.Context, id string, note domain.ReadingNote) (domain.ReadingNote, error) {
	l.tasks.mutex.Lock()
	defer l.tasks.mutex.Unlock()
	if err := l.ensureTopicIdle(id); err != nil {
		return domain.ReadingNote{}, err
	}
	return l.store.SaveTopicNote(ctx, id, note)
}

func (l *Library) TopicNoteTags(ctx context.Context, id string) ([]domain.NoteTag, error) {
	return l.store.TopicNoteTags(ctx, id)
}

func (l *Library) DeleteTopic(ctx context.Context, id string, revision int) error {
	l.tasks.mutex.Lock()
	defer l.tasks.mutex.Unlock()
	if err := l.ensureTopicIdle(id); err != nil {
		return err
	}
	return l.store.DeleteTopic(ctx, id, revision)
}
