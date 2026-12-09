import { useEffect, useRef, useState } from "react";
import Markdown from "react-markdown";
import remarkGfm from "remark-gfm";
import { ArrowUpRight, Check, Copy, Download, Pin, Save, Trash2, X } from "lucide-react";
import { errorMessage, Library } from "./library";
import type { PracticeRun, ReadingNote } from "./library";
import { TagEditor } from "./TagEditor";
import { PracticePanel } from "./PracticePanel";

export const noteKindLabels = { note: "心得", question: "疑问", action: "实践任务" };

export function NoteMarkdown({ content }: { content: string }) {
  return <div className="markdown-content"><Markdown skipHtml remarkPlugins={[remarkGfm]} components={{ img: () => null, a: ({ children }) => <span>{children}</span>, table: ({ children }) => <div className="table-scroll"><table>{children}</table></div> }}>{content}</Markdown></div>;
}

interface NoteEditorProps {
  note: ReadingNote;
  onSaved: (note: ReadingNote) => void;
  onDeleted: () => void;
  onClose: () => void;
  onSource: (articleID: string, blockID?: string) => void;
  onDirty?: (dirty: boolean) => void;
  draftCache: Map<string, ReadingNote>;
  practiceDraftCache: Map<string, PracticeRun>;
  topicID?: string;
  onChanged: () => void;
}

export function NoteEditor({ note, onSaved, onDeleted, onClose, onSource, onDirty, draftCache, practiceDraftCache, topicID, onChanged }: NoteEditorProps) {
  const cacheKey = note.id || `new:${note.articleId}`;
  const restored = useRef(draftCache.has(cacheKey));
  const [draft, setDraft] = useState(() => draftCache.get(cacheKey) ?? note);
  const [preview, setPreview] = useState(false);
  const [working, setWorking] = useState(false);
  const [confirmDelete, setConfirmDelete] = useState(false);
  const [confirmClose, setConfirmClose] = useState(false);
  const [confirmReload, setConfirmReload] = useState(false);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");
  const [hasRuns, setHasRuns] = useState(false);
  const titleRef = useRef<HTMLInputElement>(null);
  const dirty = JSON.stringify(draft) !== JSON.stringify(note) || (!note.id && Boolean(draft.title.trim() || draft.markdown.trim()));
  let saveState = "新笔记尚未保存";
  if (note.id) saveState = dirty ? "有未保存的修改" : "内容已保存";
  useEffect(() => { onDirty?.(dirty); }, [dirty, onDirty]);
  useEffect(() => { titleRef.current?.focus(); }, []);

  function changeDraft(next: ReadingNote) {
    draftCache.set(cacheKey, next);
    setDraft(next);
  }

  function discardAndClose() {
    draftCache.delete(cacheKey);
    onClose();
  }

  async function save() {
    setWorking(true);
    setError("");
    setMessage("");
    try {
      const saved = topicID ? await Library.saveTopicNote(topicID, draft) : await Library.saveReadingNote(draft);
      draftCache.delete(cacheKey);
      restored.current = false;
      setDraft(saved);
      onSaved(saved);
      setMessage("笔记已保存");
    } catch (error) { setError(errorMessage(error)); }
    finally { setWorking(false); }
  }

  async function remove() {
    setWorking(true);
    setError("");
    try { await Library.deleteReadingNote(note.id, note.revision); draftCache.delete(cacheKey); onDeleted(); }
    catch (error) { setError(errorMessage(error)); }
    finally { setWorking(false); }
  }

  async function reload() {
    setWorking(true);
    setError("");
    try {
      const current = await Library.readingNote(note.id);
      draftCache.delete(cacheKey);
      restored.current = false;
      setDraft(current);
      onSaved(current);
      setConfirmReload(false);
      setMessage("已重新读取保存的内容");
    } catch (error) { setError(errorMessage(error)); }
    finally { setWorking(false); }
  }

  async function exportNote(copy: boolean) {
    setWorking(true);
    setError("");
    try {
      if (copy) { await Library.copyReadingNote(note.id); setMessage("Markdown 已复制"); }
      else { const path = await Library.exportReadingNote(note.id); setMessage(`已导出：${path}`); }
    } catch (error) { setError(errorMessage(error)); }
    finally { setWorking(false); }
  }

  return <section className="note-editor" data-testid="note-editor" data-note-id={note.id}>
    <header><div><h2>{note.id ? `编辑${noteKindLabels[draft.kind]}` : `新建${noteKindLabels[draft.kind]}`}</h2></div><button className="icon-button" aria-label="关闭笔记编辑" disabled={working} onClick={() => dirty ? setConfirmClose(true) : discardAndClose()}><X size={17} /></button></header>
    {restored.current && <p className="note-draft-restored" role="status">已恢复未保存的草稿</p>}
    <button className="note-article-link" data-testid="note-source-article" onClick={() => onSource(draft.articleId, draft.source?.selection?.blockId)}><span>{draft.articleTitle}</span><ArrowUpRight size={14} /></button>
    {draft.source?.selection && <details className="note-source-quote" open><summary>原文摘录</summary><blockquote>{draft.source.selection.quote}</blockquote></details>}
    {draft.source?.turnId && <details className="note-source-quote"><summary>问答来源{draft.source.answerExcerpt && " · 节选"}</summary><p>{draft.source.question}</p><NoteMarkdown content={draft.source.answer ?? ""} /></details>}
    {!note.id && draft.source && <button className="text-button" onClick={() => changeDraft({ ...draft, source: undefined })}>移除来源摘录</button>}
    <form onSubmit={(event) => { event.preventDefault(); void save(); }}>
      <label>笔记标题<input ref={titleRef} data-testid="note-title" value={draft.title} maxLength={100} disabled={working} placeholder="为这条记录起一个方便查找的标题" onChange={(event) => changeDraft({ ...draft, title: event.target.value })} /></label>
      <div className="note-options"><label>记录类型<select data-testid="note-kind" value={draft.kind} disabled={working || hasRuns} onChange={(event) => {
        const kind = event.target.value;
        if (kind === "note" || kind === "question" || kind === "action") changeDraft({ ...draft, kind, completed: kind === "note" ? false : draft.completed });
      }}><option value="note">心得</option><option value="question">疑问</option><option value="action">实践任务</option></select></label><button className={`text-button ${draft.pinned ? "active" : ""}`} type="button" data-testid="note-pin" aria-pressed={draft.pinned} disabled={working} onClick={() => changeDraft({ ...draft, pinned: !draft.pinned })}><Pin size={13} />置顶</button>{draft.kind !== "note" && <label className="note-completed"><input type="checkbox" data-testid="note-completed" checked={draft.completed} disabled={working} onChange={(event) => changeDraft({ ...draft, completed: event.target.checked })} />已完成</label>}</div>
      <TagEditor label="笔记标签" maximum={8} value={draft.tags} disabled={working} onChange={(tags) => changeDraft({ ...draft, tags })} />
      <div className="note-content-heading"><label htmlFor="note-markdown">笔记正文 · Markdown</label><button type="button" className="text-button" data-testid="note-preview-toggle" aria-pressed={preview} onClick={() => setPreview(!preview)}>{preview ? "继续编辑" : "预览"}</button></div>
      {preview ? <div className="note-preview" data-testid="note-preview"><NoteMarkdown content={draft.markdown || "尚未填写笔记正文。"} /></div> : <textarea id="note-markdown" data-testid="note-markdown" rows={10} maxLength={20000} value={draft.markdown} disabled={working} onChange={(event) => changeDraft({ ...draft, markdown: event.target.value })} placeholder="记录自己的理解、待确认的问题，或准备尝试的步骤。" />}
      <div className="note-save-actions"><span>{saveState}</span><button className="primary-button" data-testid="save-reading-note" disabled={working || !draft.title.trim() || !draft.markdown.trim()}><Save size={14} />{working ? "正在处理" : "保存笔记"}</button></div>
    </form>
    {hasRuns && <p className="practice-description">此记录已保存实践验证，记录类型保留为实践任务。</p>}
    {draft.kind === "action" && (note.id ? <PracticePanel note={note} disabled={working || dirty} draftCache={practiceDraftCache} onChanged={onChanged} onHasRuns={setHasRuns} /> : <p className="practice-description">保存实践任务后，可以新增验证记录。</p>)}
    {note.id && <div className="note-secondary-actions"><button className="text-button" data-testid="copy-reading-note" disabled={working || dirty} onClick={() => void exportNote(true)}><Copy size={13} />复制 Markdown</button><button className="text-button" data-testid="export-reading-note" disabled={working || dirty} onClick={() => void exportNote(false)}><Download size={13} />导出 Markdown</button><button className="icon-button" data-testid="delete-reading-note" aria-label="删除阅读笔记" disabled={working} onClick={() => setConfirmDelete(true)}><Trash2 size={14} /></button></div>}
    {confirmDelete && <div className="note-confirm" role="alert"><p>删除这条笔记、来源摘录及其验证记录？</p><button className="text-button" disabled={working} onClick={() => setConfirmDelete(false)}>保留笔记</button><button className="danger-button" data-testid="confirm-delete-note" disabled={working} onClick={() => void remove()}>确认删除</button></div>}
    {confirmClose && <div className="note-confirm" role="alert"><p>这条笔记有未保存的修改。</p><button className="text-button" onClick={() => setConfirmClose(false)}>继续编辑</button><button className="danger-button" data-testid="discard-note-changes" onClick={discardAndClose}>放弃修改并关闭</button></div>}
    {confirmReload && <div className="note-confirm" role="alert"><p>重新读取将替换编辑区中尚未保存的修改。</p><button className="text-button" disabled={working} onClick={() => setConfirmReload(false)}>继续编辑</button><button className="secondary-button" data-testid="confirm-reload-note" disabled={working} onClick={() => void reload()}>确认重新读取</button></div>}
    {error && <div className="error-message" role="alert" data-testid="note-error"><span>{error}</span>{note.id && <button className="text-button" data-testid="reload-reading-note" disabled={working} onClick={() => setConfirmReload(true)}>重新读取已保存内容</button>}</div>}
    {message && <p className="note-message" role="status" data-testid="note-message"><Check size={13} />{message}</p>}
  </section>;
}
