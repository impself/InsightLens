import { useEffect, useRef, useState } from "react";
import { Search, X } from "lucide-react";
import { errorMessage, Library } from "./library";
import type { HistoryItem, NotePage, TopicWorkspace } from "./library";

export function TopicMembers({ workspace, history, kind, onSaved, onClose }: {
  workspace: TopicWorkspace;
  history: HistoryItem[];
  kind: "article" | "note";
  onSaved: () => void;
  onClose: () => void;
}) {
  const dialog = useRef<HTMLDialogElement>(null);
  const [selected, setSelected] = useState(new Set(kind === "article" ? workspace.articleIds : workspace.noteIds));
  const [query, setQuery] = useState("");
  const [page, setPage] = useState<NotePage>({ items: [], total: 0, hasMore: false });
  const [offset, setOffset] = useState(0);
  const [loading, setLoading] = useState(false);
  const [working, setWorking] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => { dialog.current?.showModal(); }, []);
  useEffect(() => {
    if (kind !== "note") return;
    let active = true;
    setLoading(true);
    const timer = window.setTimeout(() => {
      void Library.readingNotes({ query, articleId: "", kind: "", status: "", tag: "", pinnedOnly: false, offset }).then((found) => {
        if (active) { setPage((previous) => ({ ...found, items: offset ? [...previous.items, ...found.items] : found.items })); setError(""); }
      }).catch((error: unknown) => { if (active) setError(errorMessage(error)); }).finally(() => { if (active) setLoading(false); });
    }, 180);
    return () => { active = false; window.clearTimeout(timer); };
  }, [query, offset, kind]);

  function toggle(id: string, checked: boolean) {
    setSelected((previous) => { const next = new Set(previous); if (checked) next.add(id); else next.delete(id); return next; });
  }

  async function save() {
    setWorking(true); setError("");
    try {
      if (kind === "article") await Library.setTopicArticles(workspace.id, workspace.revision, [...selected]);
      else await Library.setTopicNotes(workspace.id, workspace.revision, [...selected]);
      onSaved();
    } catch (error) { setError(errorMessage(error)); }
    finally { setWorking(false); }
  }

  const items = kind === "article" ? history.filter((item) => `${item.title} ${item.author} ${item.classification.tags.join(" ")}`.toLocaleLowerCase().includes(query.toLocaleLowerCase())).map((item) => ({ id: item.id, title: item.title, description: item.author || "作者未提供" })) : page.items.map((item) => ({ id: item.id, title: item.title, description: item.articleTitle }));
  return <dialog ref={dialog} className="topic-members-dialog" data-testid="topic-members-dialog" aria-labelledby="topic-members-heading" onCancel={(event) => { event.preventDefault(); if (!working) onClose(); }}>
    <header><div><h2 id="topic-members-heading">关联{kind === "article" ? "文章" : "笔记"} · {workspace.title}</h2></div><button className="icon-button" aria-label="关闭资料选择" disabled={working} onClick={onClose}><X size={18} /></button></header>
    <p>{kind === "article" ? "勾选要纳入此专题的文章（取消关联不会删除原文）。" : "勾选要纳入此专题的笔记（将自动关联其来源文章）。"}</p>
    <label className="notes-search"><Search size={14} /><input aria-label="搜索可关联资料" data-testid="topic-member-search" value={query} maxLength={200} disabled={working} onChange={(event) => { setQuery(event.target.value); setOffset(0); }} placeholder="搜索标题、标签或来源" /></label>
    <div className="topic-member-options" aria-busy={loading}>{items.map((item) => <label key={item.id}><input type="checkbox" data-testid="topic-member-option" data-member-id={item.id} checked={selected.has(item.id)} disabled={working} onChange={(event) => toggle(item.id, event.target.checked)} /><span><strong>{item.title}</strong><small>{item.description}</small></span></label>)}{items.length === 0 && <p>{loading ? "正在查询资料" : "暂无匹配资料"}</p>}{kind === "note" && page.hasMore && <button className="text-button" disabled={loading || working} onClick={() => setOffset(page.items.length)}>加载更多笔记</button>}</div>
    {error && <p className="error-message" role="alert">{error}</p>}
    <footer><span>已选择 {selected.size} 条资料</span><button className="secondary-button" disabled={working} onClick={onClose}>取消</button><button className="primary-button" data-testid="save-topic-members" disabled={working || selected.size > 2000} onClick={() => void save()}>{working ? "正在保存" : "保存资料选择"}</button></footer>
  </dialog>;
}
