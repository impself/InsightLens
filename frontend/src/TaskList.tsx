import { Check, LoaderCircle, X } from "lucide-react";
import { taskFinished } from "./useTasks";
import type { ClientTask } from "./useTasks";

export function TaskList({ tasks, onOpen, onCancel, onDismiss }: {
  tasks: ClientTask[];
  onOpen: (articleID: string) => void;
  onCancel: (taskID: string) => void;
  onDismiss: (taskID: string) => void;
}) {
  if (!tasks.length) return null;
  const active = tasks.filter((task) => !taskFinished(task)).length;
  return (
    <section className="task-list" aria-label="后台任务" data-testid="task-list">
      <div className="task-list-heading"><strong>后台任务</strong><span>{active} 项进行中</span></div>
      {tasks.map((task) => (
        <div className={`task-item task-${task.stage}`} key={task.id} data-testid="task-item" data-task-id={task.id} data-article-id={task.articleId} data-stage={task.stage}>
          <div className="task-item-icon">{taskFinished(task) ? task.stage === "completed" ? <Check size={15} /> : <X size={15} /> : <LoaderCircle size={15} className="spinning" />}</div>
          <div className="task-item-body">
            <strong>{task.title || task.sourceUrl}</strong>
            <span>{task.canceling ? "正在取消任务…" : task.message}</span>
            {task.error && <p role="alert" data-testid={task.articleId ? "analysis-error" : "import-error"}>{task.error}</p>}
          </div>
          <div className="task-item-actions">
            {task.articleId && <button className="text-button" data-testid="open-task-article" onClick={() => onOpen(task.articleId)}>查看文章</button>}
            {taskFinished(task)
              ? <button className="icon-button" aria-label="移除任务提示" onClick={() => onDismiss(task.id)}><X size={14} /></button>
              : <button className="text-button" data-testid="cancel-task" disabled={task.canceling || task.stage === "submitting"} onClick={() => onCancel(task.id)}>取消</button>}
          </div>
        </div>
      ))}
    </section>
  );
}
