import { useState } from "react";
import { Plus, X } from "lucide-react";

export function TagEditor({ value, onChange, maximum, disabled = false, label = "标签" }: { value: string[]; onChange: (tags: string[]) => void; maximum: number; disabled?: boolean; label?: string }) {
  const [input, setInput] = useState("");
  const [error, setError] = useState("");
  function add() {
    const tag = input.trim();
    if (!tag) return;
    if (value.length >= maximum || [...tag].length > 40 || /[\r\n\0]/u.test(tag) || value.some((item) => item.toLocaleLowerCase() === tag.toLocaleLowerCase())) {
      setError(`最多 ${maximum} 个标签，每个最多 40 个字符，标签不能重复。`);
      return;
    }
    onChange([...value, tag]);
    setInput("");
    setError("");
  }
  return <div className="tag-editor">
    <span className="field-label">{label}<small>{value.length} / {maximum}</small></span>
    <div className="editable-tags">{value.map((tag) => <span key={tag}>{tag}<button type="button" disabled={disabled} aria-label={`移除标签 ${tag}`} onClick={() => { onChange(value.filter((item) => item !== tag)); setError(""); }}><X size={12} /></button></span>)}</div>
    <div className="tag-editor-input"><input aria-label={`添加${label}`} data-testid="tag-editor-input" value={input} maxLength={40} placeholder="输入后按 Enter 添加" disabled={disabled} onChange={(event) => setInput(event.target.value)} onKeyDown={(event) => {
      if (event.key === "Enter" && !event.nativeEvent.isComposing) { event.preventDefault(); add(); }
    }} /><button className="icon-button" aria-label={`确认添加${label}`} type="button" disabled={disabled || !input.trim()} onClick={add}><Plus size={15} /></button></div>
    {error && <p className="error-message" role="alert">{error}</p>}
  </div>;
}
