import { useState } from "react";
import { Check, ChevronDown, LoaderCircle, X } from "lucide-react";
import { taskFinished } from "./useTasks";
import type { ClientTask } from "./useTasks";

const taskLabels = { import: "导入文章", analyze: "深入分析", classify: "智能分类", card: "生成阅读卡", research: "问题检索", compare: "文章比较", chat: "阅读助手", profile: "阅读画像", topic_qa: "专题问答", novelty: "新增阅读价值" };

function resultLabel(task: ClientTask): string {
  if (task.kind === "profile") return "查看画像建议";
  if (task.topicId) return "查看专题分析";
  return "查看资料分析";
}

function TaskIcon({ task }: { task: ClientTask }) {
  if (!taskFinished(task)) return <LoaderCircle size={15} className="spinning" aria-hidden="true" />;
  if (task.stage === "completed") return <Check size={15} aria-hidden="true" />;
  return <X size={15} aria-hidden="true" />;
}

export function TaskList({ tasks, onOpen, onResult, onCancel, onDismiss }: {
  tasks: ClientTask[];
  onOpen: (articleID: string) => void;
  onResult: (id: string) => void;
  onCancel: (taskID: string) => void;
  onDismiss: (taskID: string) => void;
}) {
  const [expanded, setExpanded] = useState<boolean | null>(null);
  if (!tasks.length) return null;
  const active = tasks.filter((task) => !taskFinished(task)).length;
  const failed = tasks.filter((task) => task.stage === "failed").length;
  const open = expanded ?? (active > 0 || failed > 0);
  return (
    <section className="task-list" aria-label="后台任务" data-testid="task-list">
      <button className="task-list-heading" data-testid="toggle-tasks" aria-expanded={open} aria-controls="background-task-items" onClick={() => setExpanded(!open)}><strong>后台任务</strong><span>{active} 项进行中{failed > 0 && ` · ${failed} 项失败`} · 共 {tasks.length} 项<ChevronDown size={14} className={open ? "expanded" : ""} /></span></button>
      <div id="background-task-items" hidden={!open}>{tasks.map((task) => (
        <div className={`task-item task-${task.stage}`} key={task.id} data-testid="task-item" data-task-id={task.id} data-article-id={task.articleId} data-stage={task.stage}>
          <div className="task-item-icon"><TaskIcon task={task} /></div>
          <div className="task-item-body">
            <strong>{task.title || task.sourceUrl}</strong>
            <span>{taskLabels[task.kind]} · {task.canceling ? "正在取消任务…" : task.message}</span>
            {task.error && <p role="alert" data-testid={task.articleId ? "analysis-error" : "import-error"}>{task.error}</p>}
          </div>
          <div className="task-item-actions">
            {task.resultId && task.kind !== "chat" && <button className="text-button" data-testid="open-task-result" onClick={() => onResult(task.id)}>{resultLabel(task)}</button>}
            {task.articleId && <button className="text-button" data-testid="open-task-article" onClick={() => onOpen(task.articleId)}>查看文章</button>}
            {taskFinished(task)
              ? <button className="icon-button" aria-label="移除任务提示" onClick={() => onDismiss(task.id)}><X size={14} /></button>
              : <button className="text-button" data-testid="cancel-task" disabled={task.canceling || task.stage === "submitting"} onClick={() => onCancel(task.id)}>取消</button>}
          </div>
        </div>
      ))}</div>
    </section>
  );
}
