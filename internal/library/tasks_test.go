package library

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
	"uuid"

	"insightlens/internal/domain"
)

// 管道任务执行真实的阻塞读取，用于检查队列、取消与退出行为。
func startPipeTask(t *testing.T, manager *taskManager, kind, articleID string) (domain.Task, *io.PipeWriter) {
	t.Helper()
	reader, writer := io.Pipe()
	t.Cleanup(func() {
		if err := writer.Close(); err != nil {
			t.Error(err)
		}
	})
	task, err := manager.start(t.Context(), domain.Task{Kind: kind, ArticleID: articleID, SourceURL: articleID}, func(ctx context.Context, id string) error {
		defer func() {
			if err := reader.Close(); err != nil {
				t.Error(err)
			}
		}()
		release, err := manager.acquire(ctx, id, kind)
		if err != nil {
			return err
		}
		defer release()
		closed := make(chan struct{})
		stop := context.AfterFunc(ctx, func() {
			defer close(closed)
			if err := reader.CloseWithError(ctx.Err()); err != nil {
				t.Error(err)
			}
		})
		defer func() {
			if !stop() {
				<-closed
			}
		}()
		stage := "analyzing"
		if kind == "import" {
			stage = "fetching"
		}
		manager.stage(id, stage, "正在读取管道")
		_, err = io.Copy(io.Discard, reader)
		return err
	})
	if err != nil {
		if closeErr := reader.Close(); closeErr != nil {
			t.Error(closeErr)
		}
		t.Fatal(err)
	}
	return task, writer
}

func waitTaskStage(t *testing.T, events <-chan domain.Task, id, stage string) {
	t.Helper()
	timer := time.NewTimer(3 * time.Second)
	defer timer.Stop()
	for {
		select {
		case event := <-events:
			if event.ID == id && event.Stage == stage {
				return
			}
		case <-timer.C:
			t.Fatalf("任务 %s 未进入 %s", id, stage)
		}
	}
}

func waitManagedTask(t *testing.T, manager *taskManager, id string) (domain.Task, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	return manager.wait(ctx, id)
}

func TestChatAndAnalysisUseIndependentArticleOwnership(t *testing.T) {
	events := make(chan domain.Task, 128)
	manager := newTaskManager(1, 2, func(task domain.Task) { events <- task })
	t.Cleanup(manager.close)
	analysis, writer := startPipeTask(t, manager, "analyze", "reading-article")
	waitTaskStage(t, events, analysis.ID, "analyzing")
	chat, _ := startPipeTask(t, manager, "chat", "reading-article")
	waitTaskStage(t, events, chat.ID, "analyzing")
	if _, err := manager.start(t.Context(), domain.Task{Kind: "chat", ArticleID: "reading-article"}, func(ctx context.Context, _ string) error { <-ctx.Done(); return ctx.Err() }); err == nil {
		t.Fatal("同一文章需要保持对话顺序")
	}
	manager.cancel(chat.ID)
	if _, err := waitManagedTask(t, manager, chat.ID); !errors.Is(err, context.Canceled) {
		t.Fatalf("阅读助手请求未正确取消：%v", err)
	}
	if _, err := writer.Write([]byte("取消阅读助手后分析继续执行")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := waitManagedTask(t, manager, analysis.ID); err != nil {
		t.Fatal(err)
	}
}

func TestTaskQueuesAndCancellationAreIndependent(t *testing.T) {
	events := make(chan domain.Task, 64)
	manager := newTaskManager(1, 1, func(task domain.Task) { events <- task })
	t.Cleanup(manager.close)
	first, firstWriter := startPipeTask(t, manager, "analyze", "article_first")
	waitTaskStage(t, events, first.ID, "analyzing")
	second, _ := startPipeTask(t, manager, "analyze", "article_second")
	waitTaskStage(t, events, second.ID, "queued")
	imported, importWriter := startPipeTask(t, manager, "import", "article_import")
	waitTaskStage(t, events, imported.ID, "fetching")

	manager.cancel(second.ID)
	if state, err := waitManagedTask(t, manager, second.ID); !errors.Is(err, context.Canceled) || state.Stage != "canceled" {
		t.Fatalf("排队任务取消异常：%+v，%v", state, err)
	}
	if _, err := firstWriter.Write([]byte("独立任务仍在读取")); err != nil {
		t.Fatalf("取消其他任务影响了正在执行的任务：%v", err)
	}
	third, _ := startPipeTask(t, manager, "analyze", "article_third")
	waitTaskStage(t, events, third.ID, "queued")
	if err := importWriter.Close(); err != nil {
		t.Fatal(err)
	}
	if state, err := waitManagedTask(t, manager, imported.ID); err != nil || state.Stage != "completed" {
		t.Fatalf("独立导入任务未完成：%+v，%v", state, err)
	}
	if err := firstWriter.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := waitManagedTask(t, manager, first.ID); err != nil {
		t.Fatal(err)
	}
	waitTaskStage(t, events, third.ID, "analyzing")
	manager.cancel(third.ID)
	if _, err := waitManagedTask(t, manager, third.ID); !errors.Is(err, context.Canceled) {
		t.Fatalf("运行中任务未取消：%v", err)
	}
}

func TestTaskManagerRejectsDuplicatesAndWaitsOnClose(t *testing.T) {
	events := make(chan domain.Task, 64)
	manager := newTaskManager(1, 1, func(task domain.Task) { events <- task })
	t.Cleanup(manager.close)
	first, _ := startPipeTask(t, manager, "analyze", "article_first")
	waitTaskStage(t, events, first.ID, "analyzing")
	second, _ := startPipeTask(t, manager, "analyze", "article_second")
	waitTaskStage(t, events, second.ID, "queued")
	directory := filepath.Join("..", "..", ".work", "task-tests", uuid.New().String())
	if err := os.MkdirAll(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(directory, "execution.txt")
	writeMarker := func(ctx context.Context, id string) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		return os.WriteFile(marker, []byte(id), 0o600)
	}
	if _, err := manager.start(t.Context(), domain.Task{Kind: "analyze", ArticleID: "article_first"}, writeMarker); err == nil {
		t.Fatal("同一文章的并发分析必须被拒绝")
	}
	if _, err := manager.start(t.Context(), domain.Task{ID: first.ID, Kind: "analyze", ArticleID: "article_other"}, writeMarker); err == nil {
		t.Fatal("重复任务编号必须被拒绝")
	}
	manager.close()
	for _, state := range manager.list() {
		if state.Stage != "canceled" {
			t.Fatalf("关闭后仍有任务未取消：%+v", state)
		}
	}
	if _, err := manager.start(t.Context(), domain.Task{Kind: "analyze", ArticleID: "article_after_close"}, writeMarker); err == nil {
		t.Fatal("关闭后必须拒绝新任务")
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("被拒绝的任务产生了文件或检查失败：%v", err)
	}
}
