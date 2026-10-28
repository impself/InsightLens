import { useEffect, useState } from "react";
import { Library } from "./library";
import type { ReadingFeedback as Feedback } from "./library";

export function ReadingFeedback({ articleID, feedback, onSaved }: { articleID: string; feedback: Feedback; onSaved: (feedback: Feedback) => void }) {
  const [value, setValue] = useState(feedback.value);
  const [note, setNote] = useState(feedback.note);
  const [saving, setSaving] = useState(false);
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");
  useEffect(() => { setValue(feedback.value); setNote(feedback.note); }, [articleID, feedback.value, feedback.note]);

  async function save() {
    setSaving(true);
    setError("");
    setMessage("");
    try {
      await Library.setReadingFeedback(articleID, { value, note });
      onSaved({ value, note });
      setMessage("反馈已保存，新的分析会参考你的说明");
    } catch (error) {
      setError(error instanceof Error ? error.message : String(error));
    } finally {
      setSaving(false);
    }
  }

  return <details className="reading-feedback" data-testid="reading-feedback">
    <summary>记录阅读反馈<span>{feedback.value ? "已有反馈" : "尚未记录"}</span></summary>
    <form onSubmit={(event) => { event.preventDefault(); void save(); }}>
      <p>明确记录实际收益或判断问题，帮助以后的文章分析理解你的需要。</p>
      <label>我的判断<select data-testid="reading-feedback-value" value={value} onChange={(event) => setValue(event.target.value)}><option value="">未选择</option><option value="useful">对我有用</option><option value="not_useful">当前没有帮助</option><option value="misjudged">分析判断不准确</option><option value="mastered">内容已经掌握</option></select></label>
      <label>具体说明<textarea data-testid="reading-feedback-note" rows={2} maxLength={1000} value={note} onChange={(event) => setNote(event.target.value)} placeholder="哪些方法有用，或分析忽略了什么" /></label>
      <button className="secondary-button" data-testid="save-reading-feedback" disabled={saving} type="submit">{saving ? "正在保存" : "保存反馈"}</button>
      {message && <p role="status" data-testid="reading-feedback-saved">{message}</p>}
      {error && <p role="alert" className="error-message">{error}</p>}
    </form>
  </details>;
}
