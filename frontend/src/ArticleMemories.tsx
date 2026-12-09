import { useEffect, useState } from "react";
import { BookMarked, Pencil, Trash2 } from "lucide-react";
import { errorMessage, Library } from "./library";
import type { Article, ChatMemory, ChatTurn } from "./library";

const memoryLabels = { note: "笔记", correction: "纠正回答", mastered: "已掌握" };

interface ArticleMemoriesProps {
  article: Article;
  turns: ChatTurn[];
  memories: ChatMemory[];
  sourceTurnID: string;
  busy: boolean;
  onEditing: (editing: boolean) => void;
  onChanged: (memories: ChatMemory[]) => void;
  onCloseEditor: () => void;
  onSource: (turnID: string) => void;
}

export function ArticleMemories({ article, turns, memories, sourceTurnID, busy, onEditing, onChanged, onCloseEditor, onSource }: ArticleMemoriesProps) {
  const [expanded, setExpanded] = useState(false);
  const [draft, setDraft] = useState<ChatMemory>();
  const [saving, setSaving] = useState(false);
  const [deleting, setDeleting] = useState("");
  const [error, setError] = useState("");
  const locked = busy || saving || deleting !== "";

  useEffect(() => {
    if (!sourceTurnID) return;
    setDraft({ id: "", articleId: article.id, contentHash: article.contentHash, sourceTurnId: sourceTurnID, kind: "note", text: "", createdAt: "", updatedAt: "" });
    setExpanded(true);
    setError("");
  }, [article.id, article.contentHash, sourceTurnID]);

  useEffect(() => {
    setDraft((current) => current && turns.some((turn) => turn.id === current.sourceTurnId) ? current : undefined);
  }, [turns]);

  function closeEditor() {
    setDraft(undefined);
    setError("");
    onCloseEditor();
  }

  async function save() {
    if (!draft || locked) return;
    setSaving(true);
    onEditing(true);
    setError("");
    try {
      const saved = await Library.saveChatMemory(draft);
      onChanged([...memories.filter((item) => item.id !== saved.id), saved].sort((a, b) => a.createdAt.localeCompare(b.createdAt)));
      closeEditor();
    } catch (error) {
      setError(errorMessage(error));
    } finally {
      setSaving(false);
      onEditing(false);
    }
  }

  async function remove(memoryID: string) {
    if (locked) return;
    setDeleting(memoryID);
    onEditing(true);
    setError("");
    try {
      await Library.deleteChatMemory(article.id, memoryID);
      onChanged(memories.filter((item) => item.id !== memoryID));
      if (draft?.id === memoryID) closeEditor();
    } catch (error) {
      setError(errorMessage(error));
    } finally {
      setDeleting("");
      onEditing(false);
    }
  }

  return <section className="assistant-memories" aria-label="文章记忆" data-testid="article-memories">
    <button className="text-button assistant-memory-toggle" data-testid="toggle-article-memories" aria-expanded={expanded} onClick={() => setExpanded(!expanded)}><BookMarked size={14} />文章重点记忆<span>{memories.length} / 12</span></button>
    {expanded && <div className="assistant-memory-content">
      {memories.length === 0 && !draft && <p className="assistant-memory-help">在回答下方点击「记为重点」，保存要点、纠偏或已掌握内容。</p>}
      {memories.map((memory) => <article key={memory.id} className="assistant-memory" data-testid="article-memory" data-memory-id={memory.id}>
        <div><strong>{memoryLabels[memory.kind]}</strong><span>{new Date(memory.updatedAt).toLocaleDateString("zh-CN")}</span></div>
        <p>{memory.text}</p>
        <div className="assistant-memory-actions"><button className="text-button" onClick={() => onSource(memory.sourceTurnId)}>定位问答</button><button className="icon-button" aria-label="编辑文章记忆" disabled={locked} onClick={() => { onCloseEditor(); setDraft(memory); setError(""); }}><Pencil size={13} /></button><button className="icon-button" aria-label="删除文章记忆" disabled={locked} onClick={() => void remove(memory.id)}><Trash2 size={13} /></button></div>
      </article>)}
      {draft && <form className="assistant-memory-form" data-testid="memory-editor" onSubmit={(event) => { event.preventDefault(); void save(); }}>
        <p className="assistant-memory-help">关联提问：{turns.find((turn) => turn.id === draft.sourceTurnId)?.question}</p>
        <label>类型<select data-testid="memory-kind" value={draft.kind} disabled={locked} onChange={(event) => {
          const kind = event.target.value;
          if (kind === "note" || kind === "correction" || kind === "mastered") setDraft({ ...draft, kind });
        }}><option value="note">笔记</option><option value="correction">纠正回答</option><option value="mastered">已掌握</option></select></label>
        <label>记忆内容<textarea data-testid="memory-text" rows={3} maxLength={600} value={draft.text} disabled={locked} onChange={(event) => setDraft({ ...draft, text: event.target.value })} placeholder="记录要点或纠正说明" autoFocus /></label>
        {draft.kind === "correction" && <p className="assistant-memory-help">后续追问将以此纠正为准，不再参考原回答。</p>}
        {draft.kind === "mastered" && <p className="assistant-memory-help">后续回答将跳过这部分基础解释。</p>}
        <div className="assistant-memory-actions"><button type="button" className="text-button" disabled={locked} onClick={closeEditor}>取消</button><button className="secondary-button" data-testid="save-article-memory" disabled={locked || !draft.text.trim()}>{saving ? "正在保存" : "保存"}</button></div>
      </form>}
      {error && <p className="error-message" role="alert">{error}</p>}
    </div>}
  </section>;
}
