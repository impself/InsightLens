import { useEffect, useRef, useState } from "react";
import { ArrowLeft, ArrowUpRight, Bookmark, BookOpenCheck, FilePenLine, RefreshCw, Sparkles, Square, UserRound } from "lucide-react";
import { errorMessage, Library } from "./library";
import type { Category, ReaderInsight, ReaderInsightItem, ReaderProfile as Profile, ReadingPreferences } from "./library";
import type { ClientTask } from "./useTasks";
import { taskFinished } from "./useTasks";
import { ProfileEditor } from "./ProfileEditor";
import { NoteMarkdown, noteKindLabels } from "./NoteEditor";

interface ReaderProfileProps {
  categories: Category[];
  revision: number;
  tasks: ClientTask[];
  available: boolean;
  initialInsightID: string;
  onGenerate: () => void;
  onCancel: (id: string) => Promise<void>;
  onPreferencesSaved: (preferences: ReadingPreferences) => void;
  onOpenArticle: (id: string) => void;
  onOpenNote: (id: string) => void;
  onTopic: (category: string) => void;
  onBack: () => void;
}

export function ReaderProfile({ categories, revision, tasks, available, initialInsightID, onGenerate, onCancel, onPreferencesSaved, onOpenArticle, onOpenNote, onTopic, onBack }: ReaderProfileProps) {
  const [profile, setProfile] = useState<Profile>();
  const [insights, setInsights] = useState<ReaderInsightItem[]>([]);
  const [selectedID, setSelectedID] = useState(initialInsightID);
  const [insight, setInsight] = useState<ReaderInsight>();
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [suggestions, setSuggestions] = useState<{ id: number; names: string[] }>();
  const [selectedInterests, setSelectedInterests] = useState<string[]>([]);
  const [refresh, setRefresh] = useState(0);
  const reasoningRef = useRef<HTMLPreElement>(null);
  const followReasoning = useRef(true);
  const profileTasks = tasks.filter((task) => task.kind === "profile");
  const current = profileTasks.find((task) => !taskFinished(task)) ?? profileTasks.at(-1);
  const busy = !!current && !taskFinished(current);
  const completed = profileTasks.filter((task) => task.stage === "completed").map((task) => task.id).join(":");
  const categoryName = (id: string) => categories.find((category) => category.id === id)?.label ?? "尚未分类";

  useEffect(() => {
    let active = true;
    setLoading(true);
    void Promise.all([Library.readerProfile(), Library.readerInsights()]).then(([profile, insights]) => {
      if (!active) return;
      setProfile(profile);
      setInsights(insights);
      setSelectedID((current) => current || insights[0]?.id || "");
      setError("");
    }).catch((error: unknown) => { if (active) setError(errorMessage(error)); }).finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, [revision, refresh, completed]);

  const seenCompleted = useRef(completed);
  useEffect(() => {
    if (seenCompleted.current === completed) return;
    seenCompleted.current = completed;
    const latest = profileTasks.filter((task) => task.stage === "completed").at(-1);
    if (latest?.resultId) setSelectedID(latest.resultId);
  }, [completed]);

  useEffect(() => { if (initialInsightID) setSelectedID(initialInsightID); }, [initialInsightID]);
  useEffect(() => {
    let active = true;
    setInsight(undefined);
    setSelectedInterests([]);
    if (selectedID) void Library.readerInsight(selectedID).then((insight) => { if (active) setInsight(insight); }).catch((error: unknown) => { if (active) setError(errorMessage(error)); });
    return () => { active = false; };
  }, [selectedID]);
  useEffect(() => {
    const element = reasoningRef.current;
    if (element && followReasoning.current) element.scrollTop = element.scrollHeight;
  }, [current?.reasoning]);

  function sourceLabel(kind: string, id: string): string {
    if (!insight) return "";
    if (kind === "topic") return categoryName(id);
    if (kind === "tag") {
      const tag = insight.profile.tags.find((item) => item.name === id);
      const sources = tag?.sources?.map((source) => source.articleTitle).join("、");
      return sources ? `标签 ${id} · 来源：${sources}` : `资料标签：${id}`;
    }
    if (kind === "note") return insight.profile.recentNotes.find((note) => note.id === id)?.title ?? "来源笔记";
    return insight.profile.feedback.find((item) => item.articleId === id)?.articleTitle ?? "阅读反馈";
  }

  return <section className="reader-profile-page" data-testid="reader-profile" aria-busy={loading}>
    <header className="personal-page-heading"><div><h1><UserRound size={26} strokeWidth={1.5} />{profile?.preferences.displayName ? `${profile.preferences.displayName}的阅读画像` : "个人阅读画像"}</h1></div><div><button className="text-button" onClick={() => setRefresh((value) => value + 1)}><RefreshCw size={13} />刷新记录</button><button className="text-button" onClick={onBack}><ArrowLeft size={14} />返回阅读馆</button></div></header>
    {error && <p className="error-message" role="alert" data-testid="profile-error">{error}</p>}
    {!profile && loading && <p role="status">正在读取个人阅读记录</p>}
    {profile && <>
      <div className="profile-statistics" data-testid="profile-statistics"><div><Bookmark size={18} /><strong data-testid="profile-articles">{profile.statistics.articles}</strong><span>导入文章 · 收藏 {profile.statistics.favorites}</span></div><div><BookOpenCheck size={18} /><strong data-testid="profile-read">{profile.statistics.read}</strong><span>已读完 · 阅读中 {profile.statistics.reading}</span></div><div><FilePenLine size={18} /><strong data-testid="profile-notes">{profile.statistics.notes}</strong><span>阅读笔记 · 已掌握 {profile.statistics.masteredRecords}</span></div><div><RefreshCw size={18} /><strong data-testid="profile-revisit">{profile.statistics.revisit}</strong><span>待回顾 · 疑问 {profile.statistics.openQuestions} · 实践 {profile.statistics.openActions}</span></div></div>
      <p className="profile-help" data-testid="profile-verified-practices">已验证通过的实践任务：{profile.statistics.verifiedPractices ?? 0} 项</p>
      <ProfileEditor preferences={profile.preferences} suggestions={suggestions} onSaved={(preferences) => { setProfile({ ...profile, preferences }); onPreferencesSaved(preferences); }} />
      <div className="profile-analysis-grid"><section className="profile-card"><div className="profile-section-heading"><div><h2>主题与阅读分布</h2></div></div>{profile.topics.length ? <div className="profile-topics">{profile.topics.map((topic) => <button key={topic.category} data-testid="profile-topic" onClick={() => onTopic(topic.category)}><span>{categoryName(topic.category)}</span><div><i style={{ width: `${Math.max(3, topic.articles / Math.max(1, profile.statistics.articles) * 100)}%` }} /></div><small>{topic.articles} 篇 · 收藏 {topic.favorites} · 已读完 {topic.read}</small><ArrowUpRight size={13} /></button>)}</div> : <p className="profile-help">导入并分类文章后，这里会显示主题分布。</p>}<div className="profile-topic-tags">{profile.tags.map((tag) => <span key={tag.name} title={`文章 ${tag.articles} 篇，收藏 ${tag.favorites} 篇，笔记 ${tag.notes} 条`}>{tag.name}<small>{tag.articles + tag.notes}</small></span>)}</div></section>
      <section className="profile-card"><div className="profile-section-heading"><div><h2>继续阅读</h2></div></div>{profile.review.length > 0 ? profile.review.map((article) => <button className="profile-record-link" key={article.id} onClick={() => onOpenArticle(article.id)}><span>{article.status === "revisit" ? "待回顾" : "阅读中"}</span><strong>{article.title}</strong><ArrowUpRight size={14} /></button>) : <p className="profile-help">在文章笔记中将阅读状态设为「阅读中」或「待回顾」，即可从这里快速继续。</p>}<h3>最近记录</h3>{profile.recentNotes.length > 0 ? profile.recentNotes.map((note) => <button className="profile-record-link" key={note.id} onClick={() => onOpenNote(note.id)}><span>{noteKindLabels[note.kind]}{note.completed ? " · 已完成" : ""}</span><strong>{note.title}</strong><ArrowUpRight size={14} /></button>) : <p className="profile-help">暂无近期笔记。</p>}</section></div>
      <section className="profile-card profile-ai" data-testid="profile-ai"><div className="profile-section-heading"><div><h2><Sparkles size={17} />AI 阅读建议</h2></div><button className="secondary-button" data-testid="generate-reader-insight" disabled={busy || !available || profile.statistics.articles === 0} onClick={() => { followReasoning.current = true; onGenerate(); }}><Sparkles size={14} />生成画像建议</button></div>
        <p className="profile-help">根据你的阅读分布、近期笔记与反馈生成阶段性阅读建议。</p>
        {busy && <div className="profile-generation"><span role="status">{current.message}</span><button className="text-button" data-testid="cancel-reader-insight" disabled={current.canceling || current.stage === "submitting"} onClick={() => { void onCancel(current.id).catch((error: unknown) => setError(errorMessage(error))); }}><Square size={12} />停止生成</button>{current.reasoning && <details><summary>思考过程</summary><pre ref={reasoningRef} onScroll={(event) => { const element = event.currentTarget; followReasoning.current = element.scrollHeight - element.scrollTop - element.clientHeight <= 24; }}>{current.reasoning}</pre></details>}</div>}
        {current?.stage === "failed" && <p className="error-message" role="alert">{current.error}</p>}
        {current?.stage === "canceled" && <p className="profile-help" role="status">已停止生成</p>}
        {insights.length > 0 && <label className="profile-insight-history">历史建议<select aria-label="选择画像建议历史" data-testid="profile-insight-history" value={selectedID} onChange={(event) => setSelectedID(event.target.value)}>{insights.map((item) => <option key={item.id} value={item.id}>{new Date(item.createdAt).toLocaleString("zh-CN")} · {item.modelName}</option>)}</select></label>}
        {insight && <div className="profile-insight" data-testid="profile-insight"><span className="profile-insight-meta">{insight.modelName} · {new Date(insight.createdAt).toLocaleString("zh-CN")} · 基于 {insight.profile.statistics.articles} 篇文章、{insight.profile.statistics.notes} 条笔记</span><NoteMarkdown content={insight.markdown} />{insight.interests.length > 0 && <div className="profile-interest-suggestions"><h3>推荐加入画像的关注主题</h3>{insight.interests.map((interest) => <label key={interest.name}><input type="checkbox" data-testid="profile-interest-checkbox" checked={selectedInterests.includes(interest.name)} onChange={(event) => setSelectedInterests((current) => event.target.checked ? [...current, interest.name] : current.filter((name) => name !== interest.name))} /><span><strong>{interest.name}</strong><span>{interest.reason}</span><small>依据：{sourceLabel(interest.sourceKind, interest.sourceId)}</small></span></label>)}<button className="secondary-button" data-testid="adopt-profile-interests" disabled={selectedInterests.length === 0} onClick={() => { setSuggestions({ id: Date.now(), names: selectedInterests }); document.querySelector('[data-testid="profile-editor"]')?.scrollIntoView({ block: "start", behavior: "auto" }); }}>填入关注主题</button></div>}</div>}
        {!insight && !busy && <p className="profile-help">点击右上角「生成画像建议」，获取基于当前阅读积累的复盘与主题推荐。</p>}
      </section>
    </>}
  </section>;
}
