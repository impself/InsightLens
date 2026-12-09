import { useEffect, useRef, useState } from "react";
import { ArrowLeft, FilePenLine, Pin, Plus, Search } from "lucide-react";
import { errorMessage, Library } from "./library";
import type { Article, ChatSelection, ChatTurn, HistoryItem, NotePage, NoteQuery, NoteTag, PracticeRun, ReadingNote } from "./library";
import { NoteEditor, noteKindLabels } from "./NoteEditor";

export interface NoteSeed { id: string; selection?: ChatSelection; turn?: ChatTurn }

function newNote(article: Article, seed?: NoteSeed): ReadingNote {
  return { id: "", articleId: article.id, contentHash: article.contentHash, articleTitle: article.title, sourceUrl: article.sourceUrl, title: [...(seed?.turn?.question ?? "")].slice(0, 100).join(""), markdown: seed?.turn?.markdown ?? "", kind: "note", tags: [], completed: false, pinned: false, revision: 0, createdAt: "", updatedAt: "", source: seed ? { selection: seed.selection ?? seed.turn?.selection, turnId: seed.turn?.id, question: seed.turn?.question, answer: seed.turn?.markdown } : undefined };
}

interface NotesWorkspaceProps {
  article?: Article;
  history: HistoryItem[];
  initialNoteID?: string;
  seed?: NoteSeed;
  draftCache: Map<string, ReadingNote>;
  practiceDraftCache: Map<string, PracticeRun>;
  topicID?: string;
  refreshVersion?: number;
  onSource: (articleID: string, blockID?: string) => void;
  onChanged: () => void;
  onSelectNote?: (id: string) => void;
  onBack?: () => void;
  onSeedConsumed?: () => void;
}

export function NotesWorkspace({ article, history, initialNoteID = "", seed, draftCache, practiceDraftCache, topicID, refreshVersion = 0, onSource, onChanged, onSelectNote, onBack, onSeedConsumed }: NotesWorkspaceProps) {
  const [query, setQuery] = useState<NoteQuery>({ topicId: topicID, query: "", articleId: article?.id ?? "", kind: "", status: "", tag: "", pinnedOnly: false, offset: 0 });
  const [page, setPage] = useState<NotePage>({ items: [], total: 0, hasMore: false });
  const [tags, setTags] = useState<NoteTag[]>([]);
  const [selected, setSelected] = useState<ReadingNote>();
  const [createArticleID, setCreateArticleID] = useState(article?.id ?? "");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [revision, setRevision] = useState(0);
  const request = useRef(0);
  const editorRequest = useRef(0);
  const queryKey = JSON.stringify(query);

  useEffect(() => { setQuery((current) => current.offset ? { ...current, offset: 0 } : current); }, [refreshVersion]);

  useEffect(() => {
    const current = ++request.current;
    setLoading(true);
    const timer = window.setTimeout(() => {
      void Promise.all([Library.readingNotes(query), topicID ? Library.topicNoteTags(topicID) : Library.noteTags(query.articleId)]).then(([found, tags]) => {
        if (current !== request.current) return;
        setPage((previous) => ({ ...found, items: query.offset ? [...previous.items, ...found.items] : found.items }));
        setTags(tags);
        setError("");
      }).catch((error: unknown) => { if (current === request.current) setError(errorMessage(error)); }).finally(() => { if (current === request.current) setLoading(false); });
    }, 180);
    return () => { window.clearTimeout(timer); request.current++; };
  }, [queryKey, revision, refreshVersion]);

  useEffect(() => {
    if (!initialNoteID) return;
    const current = ++editorRequest.current;
    void Library.readingNote(initialNoteID).then((note) => { if (current === editorRequest.current) setSelected(note); }).catch((error: unknown) => { if (current === editorRequest.current) setError(errorMessage(error)); });
    return () => { editorRequest.current++; };
  }, [initialNoteID]);

  useEffect(() => {
    if (article && seed) { editorRequest.current++; setSelected(newNote(article, seed)); onSeedConsumed?.(); }
  }, [article?.id, seed?.id]);

  function reload() { setQuery((current) => ({ ...current, offset: 0 })); setRevision((value) => value + 1); onChanged(); }
  function changeQuery(changes: Partial<NoteQuery>) { setQuery((current) => ({ ...current, ...changes, offset: 0 })); }

  async function create() {
    if (!createArticleID) return;
    const current = ++editorRequest.current;
    setError("");
    try {
      const source = article ?? (await Library.get(createArticleID)).article;
      if (current === editorRequest.current) { setSelected(newNote(source)); onSelectNote?.(""); }
    } catch (error) { if (current === editorRequest.current) setError(errorMessage(error)); }
  }

  return <section className={`notes-workspace ${article ? "compact-notes" : ""}`} aria-label="阅读笔记" data-testid={article ? "article-notes-workspace" : "notes-workspace"}>
    {!article && <header className="personal-page-heading"><div><h1>{topicID ? "专题笔记与任务" : "阅读笔记"}</h1></div>{onBack && <button className="text-button" onClick={onBack}><ArrowLeft size={14} />返回阅读馆</button>}</header>}
    <div className="notes-create">{!article && <label>关联文章<select aria-label="新笔记关联文章" data-testid="note-create-article" value={createArticleID} onChange={(event) => setCreateArticleID(event.target.value)}><option value="">选择一篇文章</option>{history.map((item) => <option key={item.id} value={item.id}>{item.title}</option>)}</select></label>}<button className="secondary-button" data-testid="new-reading-note" disabled={!createArticleID} onClick={() => void create()}><Plus size={14} />记录笔记</button></div>
    <div className="notes-filters"><label className="notes-search"><Search size={14} /><input aria-label="搜索阅读笔记" data-testid="notes-search" placeholder="搜索标题、正文、标签或来源文章" value={query.query} maxLength={200} onChange={(event) => changeQuery({ query: event.target.value })} /></label><div>
      {!article && <select aria-label="筛选笔记来源文章" value={query.articleId} onChange={(event) => changeQuery({ articleId: event.target.value })}><option value="">全部文章</option>{history.map((item) => <option key={item.id} value={item.id}>{item.title}</option>)}</select>}
      <select aria-label="筛选笔记类型" data-testid="notes-kind-filter" value={query.kind} onChange={(event) => { const kind = event.target.value; if (kind === "" || kind === "note" || kind === "question" || kind === "action") changeQuery({ kind }); }}><option value="">全部类型</option><option value="note">心得</option><option value="question">疑问</option><option value="action">实践任务</option></select>
      <select aria-label="筛选笔记完成状态" data-testid="notes-status-filter" value={query.status} onChange={(event) => { const status = event.target.value; if (status === "" || status === "open" || status === "done") changeQuery({ status }); }}><option value="">全部状态</option><option value="open">待处理</option><option value="done">已完成</option></select>
      <select aria-label="筛选笔记标签" value={query.tag} onChange={(event) => changeQuery({ tag: event.target.value })}><option value="">全部标签</option>{tags.map((tag) => <option key={tag.name} value={tag.name}>{tag.name} · {tag.count}</option>)}</select><label className="notes-pinned-filter"><input type="checkbox" checked={query.pinnedOnly} onChange={(event) => changeQuery({ pinnedOnly: event.target.checked })} />只看置顶</label>
    </div></div>
    <div className="notebook-columns"><div className="notes-list" aria-busy={loading} data-testid="notes-list"><div className="notes-list-heading"><span>{loading ? "正在查询" : `${page.total} 条记录`}</span><button className="text-button" onClick={() => changeQuery({ query: "", kind: "", status: "", tag: "", pinnedOnly: false })}>清除筛选</button></div>
      {!loading && page.items.length === 0 && <div className="notes-empty"><FilePenLine size={25} /><p>暂无匹配的笔记</p><span>可在上方选择文章新建笔记，或在原文中划词摘录。</span></div>}
      {page.items.map((note) => <button key={note.id} className={`note-list-item ${selected?.id === note.id ? "selected" : ""}`} data-testid="reading-note-item" data-note-id={note.id} aria-pressed={selected?.id === note.id} onClick={() => { editorRequest.current++; setSelected(note); onSelectNote?.(note.id); }}><span className="note-list-meta">{noteKindLabels[note.kind]}{note.kind !== "note" && ` · ${note.completed ? "已完成" : "待处理"}`}{note.pinned && <Pin size={12} />}</span><strong>{note.title}</strong><p>{note.markdown.slice(0, 130)}</p><span className="note-list-source">{note.articleTitle}</span>{note.tags.length > 0 && <span className="note-list-tags">{note.tags.join(" · ")}</span>}<time>{new Date(note.updatedAt).toLocaleDateString("zh-CN")}</time></button>)}
      {page.hasMore && <button className="text-button" disabled={loading} data-testid="load-more-notes" onClick={() => setQuery((current) => ({ ...current, offset: page.items.length }))}>加载更多笔记</button>}
    </div>{selected ? <NoteEditor key={selected.id || `new:${selected.articleId}:${seed?.id ?? "plain"}`} note={selected} draftCache={draftCache} practiceDraftCache={practiceDraftCache} topicID={topicID} onChanged={onChanged} onSaved={(note) => { setSelected(note); onSelectNote?.(note.id); reload(); }} onDeleted={() => { setSelected(undefined); onSelectNote?.(""); reload(); }} onClose={() => { setSelected(undefined); onSelectNote?.(""); }} onSource={onSource} /> : !article && <div className="note-editor-empty"><FilePenLine size={31} strokeWidth={1.4} /><h2>选择或新建一条笔记</h2><p>在左侧列表点击一条笔记继续编辑，或在上方选择文章新建记录。</p></div>}</div>
    {error && <p className="error-message" role="alert" data-testid="notes-error">{error}</p>}
  </section>;
}
