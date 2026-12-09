import { useEffect, useState } from "react";
import { Check, Save } from "lucide-react";
import { errorMessage, Library } from "./library";
import type { ReadingPreferences } from "./library";
import { readingPreferenceFields } from "./ReadingSettings";
import { TagEditor } from "./TagEditor";

function preferenceKey(preferences: ReadingPreferences): string {
  return JSON.stringify([preferences.displayName ?? "", preferences.background ?? "", preferences.interests ?? [], preferences.depth ?? "", preferences.project, preferences.goal, preferences.focus, preferences.knowledge]);
}

export function ProfileEditor({ preferences, suggestions, onSaved }: { preferences: ReadingPreferences; suggestions?: { id: number; names: string[] }; onSaved: (preferences: ReadingPreferences) => void }) {
  const [draft, setDraft] = useState(preferences);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");
  const dirty = preferenceKey(draft) !== preferenceKey(preferences);
  const preferencesKey = preferenceKey(preferences);
  useEffect(() => { setDraft(preferences); }, [preferencesKey]);
  useEffect(() => {
    if (!suggestions) return;
    setDraft((current) => {
      const interests = [...(current.interests ?? [])];
      for (const name of suggestions.names) if (!interests.some((value) => value.toLocaleLowerCase() === name.toLocaleLowerCase())) interests.push(name);
      return { ...current, interests };
    });
    setMessage("已填写所选兴趣标签，请检查并保存画像");
  }, [suggestions]);

  async function save() {
    setSaving(true);
    setError("");
    setMessage("");
    try { await Library.saveReadingPreferences(draft); onSaved(draft); setMessage("画像已保存，新的文章分析和阅读问答会使用当前信息"); }
    catch (error) { setError(errorMessage(error)); }
    finally { setSaving(false); }
  }

  return <form className="profile-editor" data-testid="profile-editor" onSubmit={(event) => { event.preventDefault(); void save(); }}>
    <div className="profile-section-heading"><div><h2>我的背景与阅读目标</h2></div><span>{dirty ? "有未保存的修改" : "已同步"}</span></div>
    <div className="profile-basic-fields"><label>称呼<input data-testid="profile-name" value={draft.displayName ?? ""} maxLength={60} disabled={saving} onChange={(event) => setDraft({ ...draft, displayName: event.target.value })} placeholder="如何称呼你（选填）" /></label><label>讲解偏好<select data-testid="profile-depth" value={draft.depth ?? ""} disabled={saving} onChange={(event) => { const depth = event.target.value; if (depth === "" || depth === "beginner" || depth === "practical" || depth === "advanced") setDraft({ ...draft, depth }); }}><option value="">按问题自动调整</option><option value="beginner">从基础概念讲起</option><option value="practical">侧重实操与实现</option><option value="advanced">深入原理与架构取舍</option></select></label></div>
    <label>技术背景<textarea data-testid="profile-background" rows={2} maxLength={1500} value={draft.background ?? ""} disabled={saving} onChange={(event) => setDraft({ ...draft, background: event.target.value })} placeholder="熟悉的语言、技术栈与正在攻克的方向" /></label>
    <TagEditor label="关注主题" value={draft.interests ?? []} maximum={12} disabled={saving} onChange={(interests) => setDraft({ ...draft, interests })} />
    <div className="profile-goal-fields">{readingPreferenceFields.map((field) => <label key={field.key}>{field.label}<textarea data-testid={`profile-${field.key}`} rows={2} maxLength={1500} value={draft[field.key]} placeholder={field.placeholder} disabled={saving} onChange={(event) => setDraft({ ...draft, [field.key]: event.target.value })} /></label>)}</div>
    <div className="profile-save-actions"><button className="primary-button" data-testid="save-reader-profile" disabled={saving || (draft.interests?.length ?? 0) > 12}><Save size={14} />{saving ? "正在保存" : "保存画像"}</button>{(draft.interests?.length ?? 0) > 12 && <span className="error-message">关注主题最多 12 个。</span>}</div>
    {error && <p className="error-message" role="alert">{error}</p>}{message && <p className="profile-save-message" role="status" data-testid="profile-saved"><Check size={13} />{message}</p>}
  </form>;
}
