import { useEffect, useRef, useState } from "react";
import { errorMessage, Library } from "./library";
import type { ReadingFeedback as Feedback } from "./library";

const feedbackLabels: Record<string, string> = {
  useful: "对我有用",
  not_useful: "帮助不大",
  misjudged: "判断不准",
  mastered: "已经掌握",
};

export function ReadingFeedback({ articleID, feedback, onSaved }: { articleID: string; feedback: Feedback; onSaved: (feedback: Feedback) => void }) {
  const [open, setOpen] = useState(false);
  const [value, setValue] = useState(feedback.value);
  const [note, setNote] = useState(feedback.note);
  const [saving, setSaving] = useState(false);
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");
  const containerRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    setValue(feedback.value);
    setNote(feedback.note);
    setOpen(false);
    setMessage("");
    setError("");
  }, [articleID, feedback.value, feedback.note]);

  useEffect(() => {
    if (!open) return;
    function handlePointerDown(event: MouseEvent) {
      if (containerRef.current && !containerRef.current.contains(event.target as Node)) {
        setOpen(false);
      }
    }
    function handleKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") setOpen(false);
    }
    document.addEventListener("mousedown", handlePointerDown);
    document.addEventListener("keydown", handleKeyDown);
    return () => {
      document.removeEventListener("mousedown", handlePointerDown);
      document.removeEventListener("keydown", handleKeyDown);
    };
  }, [open]);

  async function save(nextValue = value, nextNote = note) {
    setSaving(true);
    setError("");
    setMessage("");
    try {
      await Library.setReadingFeedback(articleID, { value: nextValue, note: nextNote });
      onSaved({ value: nextValue, note: nextNote });
      setMessage("已保存");
      setOpen(false);
    } catch (error) {
      setError(errorMessage(error));
    } finally {
      setSaving(false);
    }
  }

  return (
    <div ref={containerRef} className="reading-feedback" data-testid="reading-feedback">
      <button
        type="button"
        className={`reading-feedback-trigger ${feedback.value ? "has-value" : ""}`}
        aria-expanded={open}
        onClick={() => setOpen((current) => !current)}
      >
        {feedback.value ? `反馈：${feedbackLabels[feedback.value] || "已记录"}` : "反馈"}
      </button>
      {open && (
        <form className="reading-feedback-popover" onSubmit={(event) => { event.preventDefault(); void save(); }}>
          <select
            aria-label="判断反馈"
            data-testid="reading-feedback-value"
            value={value}
            onChange={(event) => setValue(event.target.value)}
          >
            <option value="">评价本次判断…</option>
            <option value="useful">对我有用</option>
            <option value="not_useful">帮助不大</option>
            <option value="misjudged">判断不准</option>
            <option value="mastered">已经掌握</option>
          </select>
          <input
            type="text"
            aria-label="补充说明"
            data-testid="reading-feedback-note"
            maxLength={1000}
            value={note}
            onChange={(event) => setNote(event.target.value)}
            placeholder="补充一句说明（选填）"
          />
          <button className="secondary-button" data-testid="save-reading-feedback" disabled={saving} type="submit">
            {saving ? "保存中" : "保存"}
          </button>
          {message && <span role="status" data-testid="reading-feedback-saved">{message}</span>}
          {error && <span role="alert" className="reading-feedback-error">{error}</span>}
        </form>
      )}
    </div>
  );
}
