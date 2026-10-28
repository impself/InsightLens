import { useEffect, useRef, useState } from "react";
import Markdown from "react-markdown";
import remarkGfm from "remark-gfm";
import { BrainCircuit, MessageCircle, Send, Square, Trash2, X } from "lucide-react";
import { Library } from "./library";
import type { Article, ChatTurn } from "./library";
import { taskFinished } from "./useTasks";
import type { ClientTask } from "./useTasks";

interface ArticleAssistantProps {
  article: Article;
  analysisID: string;
  open: boolean;
  available: boolean;
  tasks: ClientTask[];
  onSend: (question: string) => void;
  onCancel: (id: string) => Promise<void>;
  onDismiss: (id: string) => void;
  onReference: (blockID: string) => void;
  onClose: () => void;
}

export function ArticleAssistant({ article, analysisID, open, available, tasks, onSend, onCancel, onDismiss, onReference, onClose }: ArticleAssistantProps) {
  const [turns, setTurns] = useState<ChatTurn[]>([]);
  const [draft, setDraft] = useState("");
  const [loading, setLoading] = useState(true);
  const [clearing, setClearing] = useState(false);
  const [confirmClear, setConfirmClear] = useState(false);
  const [error, setError] = useState("");
  const inputRef = useRef<HTMLTextAreaElement>(null);
  const messagesRef = useRef<HTMLDivElement>(null);
  const reasoningRef = useRef<HTMLPreElement>(null);
  const followMessages = useRef(true);
  const followReasoning = useRef(true);
  const historyRequest = useRef(0);
  const articleTasks = tasks.filter((task) => task.kind === "chat" && task.articleId === article.id);
  const current = articleTasks.find((task) => !taskFinished(task)) ?? articleTasks.at(-1);
  const busy = current !== undefined && !taskFinished(current);
  const finishedRevision = articleTasks.filter(taskFinished).map((task) => `${task.id}:${task.stage}`).join(":");
  const pending = current && !turns.some((turn) => turn.id === current.id);

  useEffect(() => {
    let active = true;
    const request = ++historyRequest.current;
    setError("");
    void Library.chatHistory(article.id).then((history) => {
      if (active && request === historyRequest.current) setTurns(history);
    }).catch((error: unknown) => {
      if (active && request === historyRequest.current) setError(error instanceof Error ? error.message : String(error));
    }).finally(() => { if (active && request === historyRequest.current) setLoading(false); });
    return () => { active = false; };
  }, [article.id, finishedRevision]);

  useEffect(() => {
    if (open) inputRef.current?.focus();
  }, [open]);

  useEffect(() => {
    const messages = messagesRef.current;
    if (open && messages && followMessages.current) messages.scrollTop = messages.scrollHeight;
    const reasoning = reasoningRef.current;
    if (reasoning && followReasoning.current) reasoning.scrollTop = reasoning.scrollHeight;
  }, [open, turns, current?.reasoning, current?.stage]);

  function send() {
    const question = draft.trim();
    if (!question || busy || clearing || loading || !available) return;
    setError("");
    setConfirmClear(false);
    followMessages.current = true;
    followReasoning.current = true;
    onSend(question);
    setDraft("");
  }

  async function cancel() {
    if (!current || !busy) return;
    try { await onCancel(current.id); }
    catch (error) { setError(error instanceof Error ? error.message : String(error)); }
  }

  async function clear() {
    historyRequest.current++;
    setClearing(true);
    setError("");
    try {
      await Library.clearChat(article.id);
      setTurns([]);
      setConfirmClear(false);
      articleTasks.filter(taskFinished).forEach((task) => onDismiss(task.id));
    } catch (error) {
      setError(error instanceof Error ? error.message : String(error));
    } finally {
      setClearing(false);
    }
  }

  return <aside className="article-assistant" id="article-assistant" aria-labelledby="article-assistant-heading" data-testid="article-assistant" data-article-id={article.id} hidden={!open}>
    <header className="assistant-header"><div><MessageCircle size={17} aria-hidden="true" /><h2 id="article-assistant-heading">阅读助手</h2></div><button className="icon-button" data-testid="close-article-assistant" aria-label="关闭阅读助手" onClick={onClose}><X size={18} /></button></header>
    <div className="assistant-context"><strong title={article.title} data-testid="assistant-article-title">{article.title}</strong><p>{analysisID ? "使用当前正文与所选报告" : "使用当前文章正文"} · 最近六轮对话</p><span>使用文字内容 · 对话保存在本机 · 默认不联网核查</span></div>
    <div className="assistant-messages" ref={messagesRef} role="log" aria-label="文章阅读对话" aria-live="polite" data-testid="assistant-messages" onScroll={(event) => {
      const element = event.currentTarget;
      followMessages.current = element.scrollHeight - element.scrollTop - element.clientHeight <= 32;
    }}>
      {loading && <p role="status">正在读取文章对话</p>}
      {!loading && turns.length === 0 && !pending && <div className="assistant-empty"><MessageCircle size={25} strokeWidth={1.5} /><p>阅读中遇到疑问，可以在这里提问。</p><span>例如：这个方法的输入与输出是什么？它有哪些运行条件？</span></div>}
      {turns.map((turn) => <section className="assistant-turn" key={turn.id} data-testid="assistant-turn" data-turn-id={turn.id}>
        <div className="assistant-question"><span>我的提问</span><p>{turn.question}</p></div>
        <div className="assistant-answer"><span>AI 助手</span><div className="markdown-content"><Markdown skipHtml remarkPlugins={[remarkGfm]} components={{ img: () => null, a: ({ children }) => <span>{children}</span>, table: ({ children }) => <div className="table-scroll"><table>{children}</table></div> }}>{turn.markdown}</Markdown></div>
          {turn.references.length > 0 && <details className="assistant-references"><summary>原文依据 · {turn.references.length} 处</summary>{turn.references.map((reference, index) => <button data-testid="assistant-source" key={`${reference.articleId}:${reference.blockId}:${index}`} onClick={() => onReference(reference.blockId)}><strong>依据 {index + 1} · 查看原文</strong><blockquote>{reference.quote}</blockquote><span>{reference.note}</span></button>)}</details>}
          <span className="assistant-turn-meta">{turn.modelName} · {turn.analysisId ? "结合所选报告" : "依据当前正文"} · 参考 {turn.contextTurnIds.length} 轮对话</span>
        </div>
      </section>)}
      {pending && <section className="assistant-turn" data-testid="assistant-pending">
        <div className="assistant-question"><span>我的提问</span><p>{current.title}</p></div>
        {busy && <div className="assistant-working" role="status"><BrainCircuit size={15} className="spinning" />{current.message}</div>}
        {busy && current.reasoning && <details className="assistant-reasoning"><summary>模型思考过程</summary><pre ref={reasoningRef} data-testid="assistant-reasoning" onScroll={(event) => {
          const element = event.currentTarget;
          followReasoning.current = element.scrollHeight - element.scrollTop - element.clientHeight <= 24;
        }}>{current.reasoning}</pre></details>}
        {current.stage === "failed" && <div className="assistant-task-error"><p className="error-message" role="alert">{current.error}</p><button className="text-button" onClick={() => { setDraft(current.title); inputRef.current?.focus(); }}>重新填写这个问题</button></div>}
        {current.stage === "canceled" && <p className="assistant-stopped" role="status">已停止生成，这个问题没有保存回答。</p>}
        {current.stage === "completed" && <p role="status">正在读取已保存的回答</p>}
      </section>}
      {error && <p className="error-message" role="alert" data-testid="assistant-error">{error}</p>}
    </div>
    {confirmClear && <div className="assistant-clear-confirm" role="alert"><p>清空这篇文章保存的全部对话？</p><button className="text-button" onClick={() => setConfirmClear(false)} disabled={clearing}>保留对话</button><button className="danger-button" data-testid="confirm-clear-chat" onClick={() => void clear()} disabled={clearing}>确认清空</button></div>}
    <form className="assistant-composer" onSubmit={(event) => { event.preventDefault(); send(); }}>
      <label htmlFor="assistant-question">向当前文章提问</label><textarea id="assistant-question" ref={inputRef} data-testid="assistant-question" value={draft} onChange={(event) => setDraft(event.target.value)} maxLength={2000} rows={3} placeholder="描述你想理解的概念、方法或疑问" disabled={clearing} onKeyDown={(event) => {
        if ((event.ctrlKey || event.metaKey) && event.key === "Enter" && !event.nativeEvent.isComposing) { event.preventDefault(); send(); }
      }} />
      <div className="assistant-composer-actions"><button className="icon-button" data-testid="clear-article-chat" aria-label="清空当前文章对话" disabled={busy || clearing || loading || turns.length === 0} type="button" onClick={() => setConfirmClear(true)}><Trash2 size={15} /></button><span>Ctrl Enter 发送</span>{busy ? <button className="secondary-button" data-testid="stop-assistant" type="button" onClick={() => void cancel()} disabled={current.canceling || current.stage === "submitting"}><Square size={13} />停止生成</button> : <button className="primary-button" data-testid="send-assistant" type="submit" disabled={!draft.trim() || clearing || loading || !available}><Send size={14} />发送</button>}</div>
      {!available && <p className="assistant-configuration-help">请在设置中完成远程模型配置后提问。</p>}
    </form>
  </aside>;
}
