package library

import (
	"context"
	"errors"
	"testing"

	"insightlens/internal/domain"
)

func TestTopicTaskScopeAndCancellation(t *testing.T) {
	manager := newTaskManager(1, 2, func(domain.Task) {})
	t.Cleanup(manager.close)
	work := func(ctx context.Context, id string) error {
		release, err := manager.acquire(ctx, id, "topic_qa")
		if err != nil {
			return err
		}
		defer release()
		<-ctx.Done()
		return ctx.Err()
	}
	first, err := manager.start(t.Context(), domain.Task{Kind: "topic_qa", TopicID: "first"}, work)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := manager.start(t.Context(), domain.Task{Kind: "novelty", TopicID: "first", ArticleID: "article"}, work); err == nil {
		t.Fatal("同一专题的问答与新增价值请求需要保持顺序")
	}
	second, err := manager.start(t.Context(), domain.Task{Kind: "novelty", TopicID: "second", ArticleID: "article"}, work)
	if err != nil {
		t.Fatal(err)
	}
	service := Library{tasks: manager}
	manager.mutex.Lock()
	activeErr := service.ensureTopicIdle("first")
	unusedErr := service.ensureTopicIdle("third")
	manager.mutex.Unlock()
	if activeErr == nil || unusedErr != nil {
		t.Fatal("专题修改保护应限定到活动请求的专题")
	}
	manager.cancel(first.ID)
	if _, err := manager.wait(t.Context(), first.ID); !errors.Is(err, context.Canceled) {
		t.Fatalf("专题取消应保留 context.Canceled：%v", err)
	}
	manager.mutex.Lock()
	idleErr := service.ensureTopicIdle("first")
	otherActive := !taskFinished(manager.tasks[second.ID].state)
	manager.mutex.Unlock()
	if idleErr != nil || !otherActive {
		t.Fatal("取消一个专题后，应允许编辑并保留另一个专题请求")
	}
}

func TestTopicHistoryRequiresCurrentMaterialsAndNotes(t *testing.T) {
	current := domain.TopicReport{Materials: []domain.TopicMaterial{{ArticleID: "go.mod", ContentHash: "current"}}, Notes: []domain.TopicNoteContext{{ID: "reading", Revision: 2}}}
	if !topicHistoryCurrent(current, current) {
		t.Fatal("当前资料应允许读取对应历史")
	}
	previous := current
	previous.Materials = []domain.TopicMaterial{{ArticleID: "go.mod", ContentHash: "previous"}}
	if topicHistoryCurrent(previous, current) {
		t.Fatal("旧文章版本的回答不能进入当前上下文")
	}
	previous = current
	previous.Notes = []domain.TopicNoteContext{{ID: "reading", Revision: 1}}
	if topicHistoryCurrent(previous, current) {
		t.Fatal("已更改笔记对应的回答不能进入当前上下文")
	}
	previous = current
	previous.Materials = []domain.TopicMaterial{{ArticleID: "other-topic", ContentHash: "current"}}
	if topicHistoryCurrent(previous, current) {
		t.Fatal("当前资料范围以外的历史不能进入上下文")
	}
}
