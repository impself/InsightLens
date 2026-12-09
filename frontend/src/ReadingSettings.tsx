import { useEffect, useState } from "react";
import { errorMessage, Library } from "./library";
import type { ReadingPreferences } from "./library";

export const readingPreferenceFields = [
  { key: "project", label: "当前项目", placeholder: "正在开发或学习什么" },
  { key: "goal", label: "希望解决的问题", placeholder: "例如：理解 Go 后台任务的并发与取消" },
  { key: "focus", label: "关注的方法", placeholder: "例如：实现步骤、运行条件、测试证据" },
  { key: "knowledge", label: "已经掌握的内容", placeholder: "只填写你已经确认掌握的知识，可随时修改" },
] as const;

export function ReadingSettings({ preferences, onSaved }: { preferences: ReadingPreferences; onSaved: (preferences: ReadingPreferences) => void }) {
  const [draft, setDraft] = useState(preferences);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [saved, setSaved] = useState(false);
  useEffect(() => setDraft(preferences), [preferences]);

  async function save() {
    setSaving(true);
    setError("");
    setSaved(false);
    try {
      await Library.saveReadingPreferences(draft);
      onSaved(draft);
      setSaved(true);
    } catch (error) {
      setError(errorMessage(error));
    } finally {
      setSaving(false);
    }
  }

  return <form className="reading-settings" onSubmit={(event) => { event.preventDefault(); void save(); }}>
    <h3>阅读目标与已有知识</h3>
    <p>填写后，AI 会结合你的项目与目标来评估文章价值。</p>
    {readingPreferenceFields.map((field) => <label key={field.key}>{field.label}<textarea data-testid={`reading-${field.key}`} maxLength={1500} rows={2} value={draft[field.key]} placeholder={field.placeholder} disabled={saving} onChange={(event) => { setDraft({ ...draft, [field.key]: event.target.value }); setSaved(false); }} /></label>)}
    {error && <p className="error-message" role="alert">{error}</p>}
    <div className="reading-settings-actions"><button className="secondary-button" data-testid="save-reading-preferences" disabled={saving} type="submit">{saving ? "正在保存" : "保存阅读设置"}</button>{saved && <span role="status" data-testid="reading-preferences-saved">已保存</span>}</div>
  </form>;
}
