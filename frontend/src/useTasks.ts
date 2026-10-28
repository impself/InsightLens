import { useCallback, useEffect, useRef, useState } from "react";
import { Library } from "./library";
import type { Article, Task } from "./library";

export interface ClientTask extends Task {
  reasoning: string;
  streamSeq: number;
  canceling: boolean;
}

export function taskFinished(task: Task): boolean {
  return task.stage === "completed" || task.stage === "failed" || task.stage === "canceled";
}

// 服务端保存任务状态；思考文本仅保留在当前界面，按 taskId 分别接收。
export function useTasks(onError: (message: string) => void) {
  const [tasks, setTasks] = useState<Record<string, ClientTask>>({});
  const dismissed = useRef(new Set<string>());
  const applyTask = useCallback((task: Task) => {
    setTasks((current) => {
      const previous = current[task.id];
      if (dismissed.current.has(task.id) || (previous && previous.seq >= task.seq)) return current;
      return {
        ...current,
        [task.id]: {
          ...task,
          title: task.title || previous?.title || "",
          sourceUrl: task.sourceUrl || previous?.sourceUrl || "",
          reasoning: taskFinished(task) ? "" : previous?.reasoning ?? "",
          streamSeq: previous?.streamSeq ?? 0,
          canceling: taskFinished(task) ? false : previous?.canceling ?? false,
        },
      };
    });
  }, []);

  useEffect(() => {
    if (!Library.isAvailable()) return;
    let active = true;
    const unsubscribeProgress = Library.onProgress((task) => {
      if (active) applyTask(task);
    });
    const unsubscribeStream = Library.onStream((event) => {
      if (!active || event.kind !== "reasoning") return;
      setTasks((current) => {
        const task = current[event.taskId];
        if (!task || taskFinished(task) || event.seq <= task.streamSeq) return current;
        return { ...current, [task.id]: { ...task, reasoning: task.reasoning + event.delta, streamSeq: event.seq } };
      });
    });
    void Library.tasks().then((items) => {
      if (active) items.forEach(applyTask);
    }).catch((error: unknown) => {
      if (active) onError(error instanceof Error ? error.message : String(error));
    });
    return () => {
      active = false;
      unsubscribeProgress();
      unsubscribeStream();
    };
  }, [applyTask, onError]);

  function submit(task: Omit<Task, "id" | "stage" | "message" | "error" | "seq">, start: (id: string) => Promise<Task>): string {
    const id = crypto.randomUUID();
    applyTask({ ...task, id, stage: "submitting", message: "正在提交任务", error: "", seq: 0 });
    void start(id).then(applyTask).catch((error: unknown) => {
      applyTask({ ...task, id, stage: "failed", message: "任务提交失败", error: error instanceof Error ? error.message : String(error), seq: 1 });
    });
    return id;
  }

  function submitImport(sourceURL: string, includeImages: boolean): string {
    return submit({ kind: "import", sourceUrl: sourceURL, articleId: "", title: "" }, (id) => Library.startImport(id, sourceURL, includeImages));
  }

  function submitAnalysis(article: Article, includeImages: boolean): string {
    return submit({ kind: "analyze", sourceUrl: article.sourceUrl, articleId: article.id, title: article.title }, (id) => Library.startAnalysis(id, article.id, includeImages));
  }

  function submitReadingCard(article: Article, includeImages: boolean): string {
    return submit({ kind: "card", sourceUrl: article.sourceUrl, articleId: article.id, title: article.title }, (id) => Library.startReadingCard(id, article.id, includeImages));
  }

  function submitResearch(question: string, articleIDs: string[]): string {
    return submit({ kind: articleIDs.length ? "compare" : "research", sourceUrl: "", articleId: "", title: question }, (id) => Library.startResearch(id, question, articleIDs));
  }

  function submitChat(article: Article, analysisID: string, question: string): string {
    return submit({ kind: "chat", sourceUrl: article.sourceUrl, articleId: article.id, title: question }, (id) => Library.startChat(id, article.id, analysisID, question));
  }

  function submitClassification(article: Pick<Article, "id" | "title" | "sourceUrl">): string {
    return submit({ kind: "classify", sourceUrl: article.sourceUrl, articleId: article.id, title: article.title }, (id) => Library.startClassification(id, article.id));
  }

  async function cancel(id: string) {
    setTasks((current) => current[id] ? { ...current, [id]: { ...current[id], canceling: true } } : current);
    try {
      await Library.cancel(id);
    } catch (error) {
      setTasks((current) => current[id] ? { ...current, [id]: { ...current[id], canceling: false } } : current);
      throw error;
    }
  }

  function dismiss(id: string) {
    dismissed.current.add(id);
    setTasks((current) => {
      const remaining = { ...current };
      delete remaining[id];
      return remaining;
    });
  }

  return { tasks: Object.values(tasks), submitImport, submitAnalysis, submitReadingCard, submitResearch, submitChat, submitClassification, cancel, dismiss };
}
