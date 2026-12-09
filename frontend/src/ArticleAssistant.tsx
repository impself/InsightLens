import { useEffect, useRef, useState } from "react";
import Markdown from "react-markdown";
import remarkGfm from "remark-gfm";
import { BookMarked, BrainCircuit, MessageCircle, Send, Square, Trash2, X } from "lucide-react";
import { errorMessage, Library } from "./library";
import type { Article, ChatMemory, ChatSelection, ChatTurn } from "./library";
import { ArticleMemories } from "./ArticleMemories";
import { ChatContextDetails, ChatQuote } from "./ChatContextDetails";
import { taskFinished } from "./useTasks";
import type { ClientTask } from "./useTasks";

interface ArticleAssistantProps {
  article: Article;
  analysisID: string;
  open: boolean;
  available: boolean;
  tasks: ClientTask[];
  selection?: ChatSelection;
  onSelectionChange: (selection?: ChatSelection) => void;
  onSend: (question: string, selection?: ChatSelection) => void;
  onSaveNote: (turn: ChatTurn) => void;
  onOpenNotes: () => void;
  onCancel: (id: string) => Promise<void>;
  onDismiss: (id: string) => void;
  onReference: (blockID: string) => void;
  onClose: () => void;
}

export function ArticleAssistant({ article, analysisID, open, available, tasks, selection, onSelectionChange, onSend, onSaveNote, onOpenNotes, onCancel, onDismiss, onReference, onClose }: ArticleAssistantProps) {
  const [turns, setTurns] = useState<ChatTurn[]>([]);
  const [memories, setMemories] = useState<ChatMemory[]>([]);
  const [memorySource, setMemorySource] = useState("");
  const [savingMemory, setSavingMemory] = useState(false);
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
  const memoryRevision = useRef(0);
  const articleTasks = tasks.filter((task) => task.kind === "chat" && task.articleId === article.id);
  const current = articleTasks.find((task) => !taskFinished(task)) ?? articleTasks.at(-1);
  const busy = current !== undefined && !taskFinished(current);
  const finishedRevision = articleTasks.filter(taskFinished).map((task) => `${task.id}:${task.stage}`).join(":");
  const pending = current && !turns.some((turn) => turn.id === current.id);

  useEffect(() => {
    let active = true;
    const request = ++historyRequest.current;
    const readMemoryRevision = memoryRevision.current;
    setError("");
    void Promise.all([Library.chatHistory(article.id), Library.chatMemories(article.id)]).then(([history, savedMemories]) => {
      if (active && request === historyRequest.current) {
        setTurns(history);
        if (readMemoryRevision === memoryRevision.current) setMemories(savedMemories);
      }
    }).catch((error: unknown) => {
      if (active && request === historyRequest.current) setError(errorMessage(error));
    }).finally(() => { if (active && request === historyRequest.current) setLoading(false); });
    return () => { active = false; };
  }, [article.id, finishedRevision]);

  useEffect(() => {
    if (open) inputRef.current?.focus();
  }, [open]);

  useEffect(() => {
    if (!selection) return;
    setDraft((current) => current || "请解释这段内容。");
    inputRef.current?.focus();
  }, [selection]);

  useEffect(() => {
    const messages = messagesRef.current;
    if (open && messages && followMessages.current) messages.scrollTop = messages.scrollHeight;
    const reasoning = reasoningRef.current;
    if (reasoning && followReasoning.current) reasoning.scrollTop = reasoning.scrollHeight;
  }, [open, turns, current?.reasoning, current?.stage]);

  function send() {
    const question = draft.trim();
    if (!question || busy || clearing || savingMemory || loading || !available) return;
    setError("");
    setConfirmClear(false);
    followMessages.current = true;
    followReasoning.current = true;
    onSend(question, selection);
    onSelectionChange(undefined);
    setDraft("");
  }

  async function cancel() {
    if (!current || !busy) return;
    try { await onCancel(current.id); }
    catch (error) { setError(errorMessage(error)); }
  }

  async function clear() {
    historyRequest.current++;
    setClearing(true);
    setError("");
    try {
      await Library.clearChat(article.id);
      setTurns([]);
      setMemories([]);
      setMemorySource("");
      setConfirmClear(false);
      articleTasks.filter(taskFinished).forEach((task) => onDismiss(task.id));
    } catch (error) {
      setError(errorMessage(error));
    } finally {
      setClearing(false);
    }
  }

  function viewTurn(turnID: string) {
    const element = document.getElementById(`chat-turn-${turnID}`);
    element?.scrollIntoView({ block: "start", behavior: window.matchMedia("(prefers-reduced-motion: reduce)").matches ? "auto" : "smooth" });
    followMessages.current = false;
  }

  return <aside className="article-assistant" id="article-assistant" aria-labelledby="article-assistant-heading" data-testid="article-assistant" data-article-id={article.id} hidden={!open}>
    <header className="assistant-header"><div><MessageCircle size={17} aria-hidden="true" /><h2 id="article-assistant-heading">阅读助手</h2></div><button className="text-button" data-testid="assistant-open-notes" onClick={onOpenNotes}>文章笔记</button><button className="icon-button" data-testid="close-article-assistant" aria-label="关闭阅读助手" onClick={onClose}><X size={18} /></button></header>
    <div className="assistant-context"><strong title={article.title} data-testid="assistant-article-title">{article.title}</strong><span>{analysisID ? "基于原文与当前报告回答" : "基于当前文章原文回答"}</span></div>
    <ArticleMemories article={article} turns={turns} memories={memories} sourceTurnID={memorySource} busy={busy || clearing || loading} onEditing={setSavingMemory} onChanged={(next) => { memoryRevision.current++; setMemories(next); }} onCloseEditor={() => setMemorySource("")} onSource={viewTurn} />
    <div className="assistant-messages" ref={messagesRef} role="log" aria-label="文章阅读对话" aria-live="polite" data-testid="assistant-messages" onScroll={(event) => {
      const element = event.currentTarget;
      followMessages.current = element.scrollHeight - element.scrollTop - element.clientHeight <= 32;
    }}>
      {loading && <p role="status">正在读取对话</p>}
      {!loading && turns.length === 0 && !pending && <div className="assistant-empty"><MessageCircle size={25} strokeWidth={1.5} /><p>对文章有疑问？直接在这里提问。</p><span>也可在原文中划词后点击「围绕选中文字提问」</span></div>}
      {turns.map((turn) => <section className="assistant-turn" id={`chat-turn-${turn.id}`} key={turn.id} data-testid="assistant-turn" data-turn-id={turn.id}>
        <div className="assistant-question"><span>我的提问</span>{turn.selection && <ChatQuote selection={turn.selection} onReference={onReference} />}<p>{turn.question}</p></div>
        <div className="assistant-answer"><span>AI 助手</span><div className="markdown-content"><Markdown skipHtml remarkPlugins={[remarkGfm]} components={{ img: () => null, a: ({ children }) => <span>{children}</span>, table: ({ children }) => <div className="table-scroll"><table>{children}</table></div> }}>{turn.markdown}</Markdown></div>
          {turn.references.length > 0 && <details className="assistant-references"><summary>原文依据 · {turn.references.length} 处</summary>{turn.references.map((reference, index) => <button data-testid="assistant-source" key={`${reference.articleId}:${reference.blockId}:${index}`} onClick={() => onReference(reference.blockId)}><strong>依据 {index + 1} · 查看原文</strong><blockquote>{reference.quote}</blockquote><span>{reference.note}</span></button>)}</details>}
          <span className="assistant-turn-meta">{turn.modelName}{turn.contextTurnIds.length > 0 ? ` · 结合 ${turn.contextTurnIds.length} 轮历史对话` : ""}</span>
          {memories.filter((memory) => memory.kind === "correction" && memory.sourceTurnId === turn.id).map((memory) => <p className="assistant-turn-correction" key={memory.id}>已纠正：{memory.text}</p>)}
          <ChatContextDetails turn={turn} turns={turns} onTurn={viewTurn} />
          <button className="text-button assistant-save-memory" data-testid="remember-chat-turn" disabled={busy || clearing || savingMemory || loading} onClick={() => setMemorySource(turn.id)}><BookMarked size={13} />记为重点</button>
          <button className="text-button assistant-save-memory" data-testid="chat-to-note" disabled={clearing || loading} onClick={() => onSaveNote(turn)}>存为阅读笔记</button>
        </div>
      </section>)}
      {pending && <section className="assistant-turn" data-testid="assistant-pending">
        <div className="assistant-question"><span>我的提问</span>{current.selection && <blockquote className="assistant-pending-quote">{current.selection.quote}</blockquote>}<p>{current.title}</p></div>
        {busy && <div className="assistant-working" role="status"><BrainCircuit size={15} className="spinning" />{current.message}</div>}
        {busy && current.reasoning && <details className="assistant-reasoning"><summary>思考过程</summary><pre ref={reasoningRef} data-testid="assistant-reasoning" onScroll={(event) => {
          const element = event.currentTarget;
          followReasoning.current = element.scrollHeight - element.scrollTop - element.clientHeight <= 24;
        }}>{current.reasoning}</pre></details>}
        {current.stage === "failed" && <div className="assistant-task-error"><p className="error-message" role="alert">{current.error}</p><button className="text-button" onClick={() => { setDraft(current.title); onSelectionChange(current.selection); inputRef.current?.focus(); }}>重新编辑此问题</button></div>}
        {current.stage === "canceled" && <p className="assistant-stopped" role="status">已停止生成</p>}
        {current.stage === "completed" && <p role="status">正在加载回答</p>}
      </section>}
      {error && <p className="error-message" role="alert" data-testid="assistant-error">{error}</p>}
    </div>
    {confirmClear && <div className="assistant-clear-confirm" role="alert"><p>清空本文的全部对话与重点记忆？</p><button className="text-button" onClick={() => setConfirmClear(false)} disabled={clearing}>保留对话</button><button className="danger-button" data-testid="confirm-clear-chat" onClick={() => void clear()} disabled={clearing || savingMemory}>确认清空</button></div>}
    <form className="assistant-composer" onSubmit={(event) => { event.preventDefault(); send(); }}>
      {selection && <div className="assistant-selected-text" data-testid="assistant-selected-text"><div><span>引用原文提问</span><button className="icon-button" aria-label="移除提问引文" type="button" onClick={() => onSelectionChange(undefined)}><X size={13} /></button></div><blockquote>{selection.quote}</blockquote></div>}
      <textarea id="assistant-question" aria-label="向当前文章提问" ref={inputRef} data-testid="assistant-question" value={draft} onChange={(event) => setDraft(event.target.value)} maxLength={2000} rows={3} placeholder="输入你想理解的概念、方法或疑问…" disabled={clearing} onKeyDown={(event) => {
        if ((event.ctrlKey || event.metaKey) && event.key === "Enter" && !event.nativeEvent.isComposing) { event.preventDefault(); send(); }
      }} />
      <div className="assistant-composer-actions"><button className="icon-button" data-testid="clear-article-chat" aria-label="清空当前文章对话" disabled={busy || clearing || savingMemory || loading || turns.length === 0} type="button" onClick={() => setConfirmClear(true)}><Trash2 size={15} /></button><span>Ctrl + Enter 发送</span>{busy ? <button className="secondary-button" data-testid="stop-assistant" type="button" onClick={() => void cancel()} disabled={current.canceling || current.stage === "submitting"}><Square size={13} />停止</button> : <button className="primary-button" data-testid="send-assistant" type="submit" disabled={!draft.trim() || clearing || savingMemory || loading || !available}><Send size={14} />发送</button>}</div>
      {!available && <p className="assistant-configuration-help">请先在左下角设置中配置模型服务。</p>}
    </form>
  </aside>;
}
