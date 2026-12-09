import { useEffect, useState } from "react";
import { CheckCheck, Plus, Save, Trash2 } from "lucide-react";
import { errorMessage, Library } from "./library";
import type { PracticeRun, ReadingNote } from "./library";

const statusLabels = { draft: "草稿", running: "进行中", verified: "验证通过", failed: "未通过" };
const fields = [
  { key: "environment", label: "运行环境", limit: 2000, placeholder: "系统、工具版本、项目版本与必要配置" },
  { key: "steps", label: "操作步骤", limit: 8000, placeholder: "记录实际执行的命令和步骤" },
  { key: "expected", label: "预期结果", limit: 4000, placeholder: "什么结果能够说明本次验证达到目标" },
  { key: "actual", label: "实际结果", limit: 8000, placeholder: "记录观察到的运行结果与错误" },
  { key: "evidence", label: "验证证据", limit: 12000, placeholder: "终端输出、文件路径或其他可以复查的证据；请勿填写密钥" },
  { key: "conclusion", label: "验证结论", limit: 4000, placeholder: "说明结果、适用条件与尚未解决的问题" },
] as const;

function newRun(note: ReadingNote): PracticeRun {
  return { id: "", noteId: note.id, noteTitle: note.title, articleId: note.articleId, contentHash: note.contentHash, title: "", status: "draft", environment: "", steps: "", expected: "", actual: "", evidence: "", conclusion: "", confirmed: false, verifiedAt: "", revision: 0, createdAt: "", updatedAt: "" };
}

export function PracticePanel({ note, disabled, draftCache, onChanged, onHasRuns }: {
  note: ReadingNote;
  disabled: boolean;
  draftCache: Map<string, PracticeRun>;
  onChanged: () => void;
  onHasRuns: (hasRuns: boolean) => void;
}) {
  const [runs, setRuns] = useState<PracticeRun[]>([]);
  const [draft, setDraft] = useState<PracticeRun>(() => [...draftCache.values()].find((run) => run.noteId === note.id) ?? newRun(note));
  const [working, setWorking] = useState(false);
  const [loaded, setLoaded] = useState(false);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");
  const [confirmDelete, setConfirmDelete] = useState(false);
  const saved = runs.find((run) => run.id === draft.id);
  const dirty = saved ? JSON.stringify(saved) !== JSON.stringify(draft) : Boolean(draft.title || fields.some(({ key }) => draft[key]));
  const blocked = disabled || working || !loaded;
  let saveState = "填写本次验证记录";
  if (dirty) saveState = "有未保存的修改";
  else if (draft.id) saveState = "验证内容已保存";

  useEffect(() => {
    let active = true;
    void Library.practiceRuns(note.id).then((items) => {
      if (!active) return;
      setRuns(items);
      onHasRuns(items.length > 0);
      setLoaded(true);
      if (![...draftCache.values()].some((run) => run.noteId === note.id) && items[0]) setDraft(items[0]);
    }).catch((error: unknown) => { if (active) setError(errorMessage(error)); });
    return () => { active = false; };
  }, [note.id]);

  function change(changes: Partial<PracticeRun>) {
    const next = { ...draft, confirmed: false, ...changes };
    draftCache.set(next.id || `new:${note.id}`, next);
    setDraft(next);
    setMessage("");
  }

  function select(run: PracticeRun) {
    setDraft(draftCache.get(run.id || `new:${note.id}`) ?? run);
    setError(""); setMessage(""); setConfirmDelete(false);
  }

  async function save() {
    setWorking(true); setError(""); setMessage("");
    try {
      const result = await Library.savePracticeRun(draft);
      draftCache.delete(draft.id || `new:${note.id}`);
      const items = await Library.practiceRuns(note.id);
      setRuns(items); setDraft(result); onHasRuns(items.length > 0); onChanged();
      setMessage("验证记录已保存");
    } catch (error) { setError(errorMessage(error)); }
    finally { setWorking(false); }
  }

  async function reload() {
    setWorking(true); setError("");
    try {
      const items = await Library.practiceRuns(note.id);
      const current = items.find((run) => run.id === draft.id);
      if (!current) throw new Error("这条验证记录已删除，请选择其他记录或新增记录");
      draftCache.delete(draft.id); setRuns(items); setDraft(current); onHasRuns(items.length > 0); setMessage("已重新读取保存内容");
    } catch (error) { setError(errorMessage(error)); }
    finally { setWorking(false); }
  }

  async function remove() {
    setWorking(true); setError("");
    try {
      await Library.deletePracticeRun(draft.id, draft.revision);
      draftCache.delete(draft.id);
      const items = await Library.practiceRuns(note.id);
      setRuns(items); setDraft(items[0] ?? newRun(note)); setConfirmDelete(false); onHasRuns(items.length > 0); onChanged();
    } catch (error) { setError(errorMessage(error)); }
    finally { setWorking(false); }
  }

  return <section className="practice-panel" data-testid="practice-panel" aria-label="实践验证记录">
    <header><div><h3><CheckCheck size={17} />实践验证</h3></div><button className="text-button" data-testid="new-practice-run" disabled={blocked} onClick={() => select(newRun(note))}><Plus size={14} />新增记录</button></header>
    <p className="practice-description">记录实操过程与结果；标记“验证通过”需填写完整证据并勾选确认。</p>
    {disabled && <p className="note-draft-restored" role="status">请先保存上方的笔记修改，再编辑验证记录。</p>}
    {runs.length > 0 && <label className="practice-history">验证历史<select data-testid="practice-history" value={draft.id} disabled={blocked} onChange={(event) => { const run = runs.find((item) => item.id === event.target.value); if (run) select(run); }}><option value="">新的验证记录</option>{runs.map((run) => <option key={run.id} value={run.id}>{statusLabels[run.status]} · {run.title} · {new Date(run.updatedAt).toLocaleString("zh-CN")}</option>)}</select></label>}
    <form onSubmit={(event) => { event.preventDefault(); void save(); }}>
      <label>验证标题<input data-testid="practice-title" value={draft.title} maxLength={100} disabled={blocked} required onChange={(event) => change({ title: event.target.value })} placeholder="本次准备验证什么" /></label>
      <label>验证状态<select data-testid="practice-status" value={draft.status} disabled={blocked} onChange={(event) => { const status = event.target.value; if (status === "draft" || status === "running" || status === "verified" || status === "failed") change({ status }); }}>{Object.entries(statusLabels).map(([value, label]) => <option key={value} value={value}>{label}</option>)}</select></label>
      {fields.map(({ key, label, limit, placeholder }) => <label key={key}>{label}<textarea data-testid={`practice-${key}`} rows={key === "steps" || key === "evidence" ? 4 : 3} value={draft[key]} maxLength={limit} disabled={blocked} required={draft.status === "verified" || (draft.status === "failed" && (key === "actual" || key === "conclusion"))} onChange={(event) => change({ [key]: event.target.value })} placeholder={placeholder} /></label>)}
      {draft.status === "verified" && <label className="practice-confirm"><input type="checkbox" data-testid="practice-confirmed" checked={draft.confirmed} required disabled={blocked} onChange={(event) => change({ confirmed: event.target.checked })} /><span>我已核对实际结果与证据，确认本次验证通过。</span></label>}
      <div className="note-save-actions"><span>{saveState}</span><button className="primary-button" data-testid="save-practice-run" disabled={blocked || !draft.title.trim()}><Save size={14} />保存验证</button></div>
    </form>
    {draft.verifiedAt && <p className="practice-confirmed-time" data-testid="practice-verified-at">验证通过时间：{new Date(draft.verifiedAt).toLocaleString("zh-CN")}</p>}
    {draft.id && <div className="note-secondary-actions"><button className="text-button" disabled={blocked} onClick={() => { if (!dirty || window.confirm("重新读取将替换这条验证记录的未保存修改。继续读取？")) void reload(); }}>重新读取保存内容</button><button className="icon-button" data-testid="delete-practice-run" aria-label="删除验证记录" disabled={blocked} onClick={() => setConfirmDelete(true)}><Trash2 size={14} /></button></div>}
    {confirmDelete && <div className="note-confirm" role="alert"><p>删除本次验证记录？</p><button className="text-button" onClick={() => setConfirmDelete(false)}>保留记录</button><button className="danger-button" data-testid="confirm-delete-practice" disabled={blocked} onClick={() => void remove()}>确认删除</button></div>}
    {error && <p className="error-message" role="alert" data-testid="practice-error">{error}</p>}
    {message && <p className="note-message" role="status" data-testid="practice-message">{message}</p>}
  </section>;
}
