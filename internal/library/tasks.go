package library

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"
	"uuid"

	"insightlens/internal/domain"
)

const maxFinishedTasks = 64

type managedTask struct {
	state        domain.Task
	cancel       context.CancelFunc
	done         chan struct{}
	articleClaim string
	err          error
	startedAt    time.Time
}

// taskManager 持有后台任务，分别限制导入和分析，并负责关闭时等待任务退出。
type taskManager struct {
	mutex    sync.Mutex
	tasks    map[string]*managedTask
	order    []string
	imports  chan struct{}
	analyses chan struct{}
	workers  sync.WaitGroup
	closed   bool
	emit     func(domain.Task)
}

func newTaskManager(imports, analyses int, emit func(domain.Task)) *taskManager {
	if imports <= 0 || analyses <= 0 {
		panic("任务并发上限必须大于零")
	}
	return &taskManager{
		tasks: make(map[string]*managedTask), imports: make(chan struct{}, imports),
		analyses: make(chan struct{}, analyses), emit: emit,
	}
}

func taskFinished(task domain.Task) bool {
	return task.Stage == "completed" || task.Stage == "failed" || task.Stage == "canceled"
}

func (m *taskManager) start(ctx context.Context, state domain.Task, work func(context.Context, string) error) (domain.Task, error) {
	if err := ctx.Err(); err != nil {
		return domain.Task{}, err
	}
	m.mutex.Lock()
	defer m.mutex.Unlock()
	if m.closed {
		return domain.Task{}, fmt.Errorf("应用正在关闭，无法提交任务")
	}
	if state.ID == "" {
		state.ID = uuid.New().String()
	}
	if len(state.ID) > 128 || strings.TrimSpace(state.ID) != state.ID {
		return domain.Task{}, fmt.Errorf("任务编号无效")
	}
	if _, exists := m.tasks[state.ID]; exists {
		return domain.Task{}, fmt.Errorf("任务编号已经使用")
	}
	for _, existing := range m.tasks {
		if taskFinished(existing.state) {
			continue
		}
		if state.Kind == "profile" && existing.state.Kind == "profile" {
			return domain.Task{}, fmt.Errorf("已有个人画像分析正在处理")
		}
		if state.TopicID != "" && existing.state.TopicID == state.TopicID {
			return domain.Task{}, fmt.Errorf("这个专题已有分析请求，请等待完成或停止后继续")
		}
		if state.Kind == "import" && existing.state.Kind == "import" && existing.state.SourceURL == state.SourceURL {
			return domain.Task{}, fmt.Errorf("这篇文章已有导入任务")
		}
		if state.Kind == "chat" && existing.state.Kind == "chat" && existing.state.ArticleID == state.ArticleID {
			return domain.Task{}, fmt.Errorf("这篇文章已有阅读助手请求，请等待完成或停止后继续提问")
		}
		if state.Kind != "chat" && state.Kind != "novelty" && state.ArticleID != "" && existing.articleClaim == state.ArticleID {
			return domain.Task{}, fmt.Errorf("这篇文章已有分析或分类任务")
		}
	}
	// 提交调用返回后，任务由应用生命周期管理；Cancel 和 Close 负责取消。
	taskCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	state.Stage = "queued"
	state.Message = "等待执行"
	state.Seq = 1
	task := &managedTask{state: state, cancel: cancel, done: make(chan struct{}), articleClaim: state.ArticleID, startedAt: time.Now()}
	if state.Kind == "chat" || state.Kind == "novelty" {
		// 对话读取文章，可与内容分析同时进行；同一文章的对话保持顺序。
		task.articleClaim = ""
	}
	m.pruneFinishedLocked()
	m.tasks[state.ID] = task
	m.order = append(m.order, state.ID)
	m.workers.Go(func() {
		defer cancel()
		slog.Info("任务已提交", "task_id", state.ID, "kind", state.Kind, "stage", state.Stage, "article_id", state.ArticleID, "topic_id", state.TopicID)
		err := work(taskCtx, state.ID)
		m.update(state.ID, func(current *domain.Task) {
			task.err = err
			switch {
			case err == nil:
				current.Stage, current.Message = "completed", "任务已完成"
			case errors.Is(err, context.Canceled) || taskCtx.Err() != nil:
				current.Stage, current.Message = "canceled", "任务已取消"
			default:
				current.Stage, current.Message, current.Error = "failed", "任务失败", err.Error()
			}
		})
		close(task.done)
	})
	return state, nil
}

func (m *taskManager) update(id string, change func(*domain.Task)) {
	m.mutex.Lock()
	task := m.tasks[id]
	previousStage, previousMessage := task.state.Stage, task.state.Message
	change(&task.state)
	task.state.Seq++
	state := task.state
	elapsed := time.Since(task.startedAt)
	m.mutex.Unlock()
	// 只记录阶段变化，文章信息更新和思考增量保持各自的数据通道。
	if state.Stage != previousStage || state.Message != previousMessage {
		attributes := []any{"task_id", state.ID, "kind", state.Kind, "stage", state.Stage, "article_id", state.ArticleID, "topic_id", state.TopicID, "duration_ms", elapsed.Milliseconds()}
		if state.Error != "" {
			slog.Error(state.Message, append(attributes, "error", state.Error)...)
		} else {
			slog.Info(state.Message, attributes...)
		}
	}
	m.emit(state)
}

func (m *taskManager) stage(id, stage, message string) {
	m.update(id, func(task *domain.Task) {
		task.Stage, task.Message = stage, message
	})
}

func (m *taskManager) list() []domain.Task {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	states := make([]domain.Task, 0, len(m.tasks))
	for _, id := range m.order {
		states = append(states, m.tasks[id].state)
	}
	return states
}

func (m *taskManager) pruneFinishedLocked() {
	finished := 0
	for _, id := range m.order {
		if taskFinished(m.tasks[id].state) {
			finished++
		}
	}
	if finished <= maxFinishedTasks {
		return
	}
	toRemove := finished - maxFinishedTasks
	remaining := make([]string, 0, len(m.order)-toRemove)
	for _, id := range m.order {
		if toRemove > 0 && taskFinished(m.tasks[id].state) {
			delete(m.tasks, id)
			toRemove--
			continue
		}
		remaining = append(remaining, id)
	}
	m.order = remaining
}

// acquire 使用独立容量控制下载和模型请求；等待期间可以取消任务。
func (m *taskManager) acquire(ctx context.Context, id, kind string) (func(), error) {
	capacity := m.analyses
	message := "等待模型分析"
	if kind == "import" {
		capacity, message = m.imports, "等待导入文章"
	} else if kind == "classify" {
		message = "等待智能分类"
	}
	m.stage(id, "queued", message)
	select {
	case capacity <- struct{}{}:
		if err := ctx.Err(); err != nil {
			<-capacity
			return nil, err
		}
		return func() { <-capacity }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (m *taskManager) claimArticle(id, articleID string) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	for otherID, task := range m.tasks {
		if otherID != id && !taskFinished(task.state) && task.articleClaim == articleID {
			return fmt.Errorf("这篇文章已有分析或分类任务")
		}
	}
	m.tasks[id].articleClaim = articleID
	return nil
}

func (m *taskManager) cancel(id string) {
	m.mutex.Lock()
	task := m.tasks[id]
	m.mutex.Unlock()
	if task != nil {
		task.cancel()
	}
}

func (m *taskManager) cancelAll() {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	for _, task := range m.tasks {
		task.cancel()
	}
}

func (m *taskManager) close() {
	m.mutex.Lock()
	m.closed = true
	for _, task := range m.tasks {
		task.cancel()
	}
	m.mutex.Unlock()
	m.workers.Wait()
}

// wait 供同步命令行调用使用，保留调用方的取消语义。
func (m *taskManager) wait(ctx context.Context, id string) (domain.Task, error) {
	m.mutex.Lock()
	task := m.tasks[id]
	m.mutex.Unlock()
	select {
	case <-ctx.Done():
		task.cancel()
		return domain.Task{}, ctx.Err()
	case <-task.done:
		m.mutex.Lock()
		state := task.state
		err := task.err
		m.mutex.Unlock()
		if state.Stage == "canceled" {
			return state, context.Canceled
		}
		if state.Stage == "failed" {
			return state, err
		}
		return state, nil
	}
}
