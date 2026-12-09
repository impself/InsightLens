import { useEffect, useState } from "react";
import { Archive, ArrowLeft, ArrowUpRight, BookOpen, CheckCheck, FolderOpen, Pencil, Plus, Trash2 } from "lucide-react";
import { errorMessage, Library } from "./library";
import type { HistoryItem, PracticeRun, ReadingNote, Topic, TopicItem, TopicWorkspace } from "./library";
import type { ClientTask } from "./useTasks";
import { taskFinished } from "./useTasks";
import { NotesWorkspace } from "./NotesWorkspace";
import { TopicMembers } from "./TopicMembers";
import { TopicAnalysisPanel } from "./TopicAnalysisPanel";

const blankTopic: Topic = { id: "", title: "", goal: "", description: "", archived: false, revision: 0, createdAt: "", updatedAt: "" };
const tabs = { articles: "文章资料", notes: "笔记与任务", qa: "专题问答", novelty: "新增阅读价值" };
type TopicTab = keyof typeof tabs;

export function TopicsPage({ history, selectedID, initialReportID, revision, tasks, available, draftCache, practiceDraftCache, onSelected, onReportSelected, onSource, onChanged, onQuestion, onNovelty, onCancel, onBack }: {
  history: HistoryItem[];
  selectedID: string;
  initialReportID: string;
  revision: number;
  tasks: ClientTask[];
  available: boolean;
  draftCache: Map<string, ReadingNote>;
  practiceDraftCache: Map<string, PracticeRun>;
  onSelected: (id: string) => void;
  onReportSelected: (id: string) => void;
  onSource: (id: string, block?: string) => void;
  onChanged: () => void;
  onQuestion: (topicID: string, question: string) => string;
  onNovelty: (topicID: string, articleID: string) => string;
  onCancel: (id: string) => Promise<void>;
  onBack: () => void;
}) {
  const [topics, setTopics] = useState<TopicItem[]>([]);
  const [workspace, setWorkspace] = useState<TopicWorkspace>();
  const [tab, setTab] = useState<TopicTab>("articles");
  const [editing, setEditing] = useState<Topic>();
  const [members, setMembers] = useState<"article" | "note">();
  const [showArchived, setShowArchived] = useState(false);
  const [query, setQuery] = useState("");
  const [localRevision, setLocalRevision] = useState(0);
  const [working, setWorking] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");
  const [confirmDelete, setConfirmDelete] = useState(false);
  const [confirmDiscard, setConfirmDiscard] = useState(false);
  const active = tasks.some((task) => task.topicId === selectedID && !taskFinished(task));
  const sourceArticles = history.filter((article) => workspace?.articleIds.includes(article.id));

  useEffect(() => {
    let active = true;
    setLoading(true);
    void Promise.all([Library.topics(), selectedID ? Library.topicWorkspace(selectedID) : Promise.resolve(undefined)]).then(([items, found]) => {
      if (active) { setTopics(items); setWorkspace(found); setError(""); }
    }).catch((error: unknown) => { if (active) setError(errorMessage(error)); }).finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, [selectedID, revision, localRevision]);
  useEffect(() => {
    if (!initialReportID) return;
    let active = true;
    void Library.topicReport(initialReportID).then((report) => { if (active && report.topicId === selectedID) setTab(report.kind); }).catch((error: unknown) => { if (active) setError(errorMessage(error)); });
    return () => { active = false; };
  }, [initialReportID, selectedID]);

  function refresh() { setLocalRevision((value) => value + 1); onChanged(); }
  function select(id: string) { setWorkspace(undefined); setEditing(undefined); setTab("articles"); setMessage(""); setConfirmDelete(false); onSelected(id); }

  async function save(topic: Topic) {
    setWorking(true); setError("");
    try {
      const saved = await Library.saveTopic(topic);
      setEditing(undefined); setConfirmDiscard(false); onSelected(saved.id); refresh();
    } catch (error) { setError(errorMessage(error)); }
    finally { setWorking(false); }
  }

  async function remove() {
    if (!workspace) return;
    setWorking(true); setError("");
    try { await Library.deleteTopic(workspace.id, workspace.revision); select(""); refresh(); }
    catch (error) { setError(errorMessage(error)); }
    finally { setWorking(false); }
  }

  async function markRead(id: string) {
    setWorking(true); setError(""); setMessage("");
    try { await Library.setReadingState(id, "read"); setMessage("已标记读完，可作为同专题其他文章的对照资料"); onChanged(); }
    catch (error) { setError(errorMessage(error)); }
    finally { setWorking(false); }
  }

  const editingDirty = editing ? (editing.id && workspace ? (editing.title !== workspace.title || editing.goal !== workspace.goal || editing.description !== workspace.description) : Boolean(editing.title.trim() || editing.goal.trim() || editing.description.trim())) : false;

  return <section className="topics-page" data-testid="topics-page" aria-busy={loading}>
    <header className="personal-page-heading"><div><h1>专题工作台</h1></div><button className="text-button" onClick={onBack}><ArrowLeft size={14} />返回阅读馆</button></header>
    {editing && <section className="topic-edit-card" data-testid="topic-editor"><h2>{editing.id ? "编辑专题" : "创建专题"}</h2><form onSubmit={(event) => { event.preventDefault(); void save(editing); }}><label>专题名称<input autoFocus data-testid="topic-title" value={editing.title} maxLength={80} required disabled={working} onChange={(event) => setEditing({ ...editing, title: event.target.value })} placeholder="例如：Go 并发任务管理" /></label><label>学习目标<textarea data-testid="topic-goal" value={editing.goal} maxLength={2000} rows={3} required disabled={working} onChange={(event) => setEditing({ ...editing, goal: event.target.value })} placeholder="准备解决什么问题，或希望完成什么实践" /></label><label>补充说明（选填）<textarea data-testid="topic-description" value={editing.description} maxLength={4000} rows={3} disabled={working} onChange={(event) => setEditing({ ...editing, description: event.target.value })} placeholder="记录资料范围或项目背景" /></label><div className="topic-edit-actions"><button type="button" className="secondary-button" disabled={working} onClick={() => editingDirty ? setConfirmDiscard(true) : setEditing(undefined)}>取消编辑</button><button className="primary-button" data-testid="save-topic" disabled={working || !editing.title.trim() || !editing.goal.trim()}>保存专题</button></div></form>{confirmDiscard && <div className="note-confirm" role="alert"><p>放弃尚未保存的专题修改？</p><button className="text-button" onClick={() => setConfirmDiscard(false)}>继续编辑</button><button className="danger-button" onClick={() => { setEditing(undefined); setConfirmDiscard(false); }}>放弃修改</button></div>}</section>}
    {!editing && !selectedID && <>
      <div className="topic-list-tools"><label className="notes-search"><FolderOpen size={15} /><input data-testid="topics-search" aria-label="搜索专题" value={query} maxLength={200} onChange={(event) => setQuery(event.target.value)} placeholder="搜索名称、目标或说明" /></label><label className="notes-pinned-filter"><input type="checkbox" checked={showArchived} onChange={(event) => setShowArchived(event.target.checked)} />显示归档专题</label><button className="primary-button" data-testid="new-topic" onClick={() => setEditing({ ...blankTopic })}><Plus size={14} />创建专题</button></div>
      <div className="topic-grid">{topics.filter((topic) => (showArchived || !topic.archived) && `${topic.title} ${topic.goal} ${topic.description}`.toLocaleLowerCase().includes(query.toLocaleLowerCase())).map((topic) => <button className={`topic-card ${topic.archived ? "archived" : ""}`} key={topic.id} data-testid="topic-card" data-topic-id={topic.id} onClick={() => select(topic.id)}><span><FolderOpen size={20} />{topic.archived ? "已归档" : "学习专题"}<ArrowUpRight size={16} /></span><h2>{topic.title}</h2><p>{topic.goal}</p><div><span>{topic.articles} 篇文章</span><span>{topic.notes} 条笔记</span><span>{topic.questions} 条疑问</span></div><footer><span>{topic.actions} 项待实践</span><span><CheckCheck size={13} />{topic.verified} 项已验证</span></footer></button>)}</div>
      {!loading && topics.filter((topic) => showArchived || !topic.archived).length === 0 && <div className="topic-empty"><FolderOpen size={30} /><h2>还没有学习专题</h2><p>创建一个专题，把同主题的文章、笔记与实践任务聚在一起。</p></div>}
    </>}
    {!editing && selectedID && workspace && <>
      <section className="topic-detail-heading" data-testid="topic-detail" data-topic-id={workspace.id}><button className="text-button" data-testid="back-topics" onClick={() => select("")}><ArrowLeft size={13} />全部专题</button><div className="topic-detail-title"><div><h2>{workspace.title}</h2></div><div><button className="text-button" data-testid="edit-topic" disabled={working || active} onClick={() => setEditing(workspace)}><Pencil size={13} />编辑</button><button className="text-button" data-testid="archive-topic" disabled={working || active} onClick={() => void save({ ...workspace, archived: !workspace.archived })}><Archive size={13} />{workspace.archived ? "恢复专题" : "归档"}</button><button className="icon-button" data-testid="delete-topic" aria-label="删除专题" disabled={working || active} onClick={() => setConfirmDelete(true)}><Trash2 size={14} /></button></div></div><p className="topic-goal">{workspace.goal}</p>{workspace.description && <p className="topic-description">{workspace.description}</p>}<div className="topic-metrics"><span><strong>{workspace.articles}</strong> 篇文章</span><span><strong>{workspace.questions}</strong> 条待解决疑问</span><span><strong>{workspace.actions}</strong> 项待实践</span><span><strong>{workspace.verified}</strong> 项已验证任务</span></div></section>
      {confirmDelete && <div className="note-confirm" role="alert"><p>删除此专题及其分析记录？（文章、笔记与验证记录仍保留在阅读馆）</p><button className="text-button" onClick={() => setConfirmDelete(false)}>保留专题</button><button className="danger-button" data-testid="confirm-delete-topic" disabled={working || active} onClick={() => void remove()}>确认删除</button></div>}
      <nav className="topic-tabs" aria-label="专题内容">{Object.entries(tabs).map(([value, label]) => <button key={value} data-testid={`topic-tab-${value}`} aria-pressed={tab === value} onClick={() => { if (value === "articles" || value === "notes" || value === "qa" || value === "novelty") { setTab(value); onReportSelected(""); } }}>{label}</button>)}</nav>
      {tab === "articles" && <section className="topic-articles"><header><h3>文章资料 · {workspace.articles}</h3><button className="secondary-button" data-testid="manage-topic-articles" disabled={active || working || workspace.archived} onClick={() => setMembers("article")}><Plus size={14} />关联文章</button></header>{sourceArticles.map((article) => <article key={article.id} data-testid="topic-article" data-article-id={article.id}><BookOpen size={18} /><div><button className="topic-article-title" onClick={() => onSource(article.id)}>{article.title}<ArrowUpRight size={13} /></button><span>{article.author || "作者未提供"}{article.classification.tags.length > 0 ? ` · ${article.classification.tags.join(" · ")}` : ""}</span></div><button className="text-button" data-testid="topic-mark-read" disabled={working} onClick={() => void markRead(article.id)}>标记已读完</button></article>)}{sourceArticles.length === 0 && <p className="topic-empty">点击右上角「关联文章」，将阅读馆中的文章加入此专题。</p>}</section>}
      {tab === "notes" && <div className="topic-notes"><div className="topic-notes-toolbar"><p>此专题关联的心得、疑问与实践任务</p><button className="secondary-button" data-testid="manage-topic-notes" disabled={active || working || workspace.archived} onClick={() => setMembers("note")}><Plus size={14} />关联已有笔记</button></div><NotesWorkspace key={workspace.id} topicID={workspace.id} refreshVersion={revision + localRevision} history={sourceArticles} draftCache={draftCache} practiceDraftCache={practiceDraftCache} onSource={onSource} onChanged={refresh} /></div>}
      {(tab === "qa" || tab === "novelty") && <TopicAnalysisPanel key={`${workspace.id}:${tab}`} workspace={workspace} history={sourceArticles} kind={tab} tasks={tasks} available={available} initialReportID={initialReportID} onReportSelected={onReportSelected} onQuestion={onQuestion} onNovelty={onNovelty} onCancel={onCancel} onSource={onSource} />}
      {members && <TopicMembers workspace={workspace} history={history} kind={members} onClose={() => setMembers(undefined)} onSaved={() => { setMembers(undefined); refresh(); }} />}
    </>}
    {error && <p className="error-message" role="alert" data-testid="topics-error">{error}</p>}
    {message && <p className="note-message" role="status" data-testid="topics-message">{message}</p>}
  </section>;
}
