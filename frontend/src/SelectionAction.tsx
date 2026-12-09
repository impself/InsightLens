import { useEffect, useRef, useState } from "react";
import { FilePenLine, MessageCircle } from "lucide-react";
import type { Article, ChatSelection } from "./library";

// 显示文字的空白可能来自 Markdown 排版，返回对应原文中的连续字符。
function findSourceQuote(text: string, selected: string): string | undefined {
  const characters: string[] = [];
  const offsets: number[] = [];
  let offset = 0;
  for (const character of text) {
    if (!/\s/u.test(character)) {
      characters.push(character);
      offsets.push(offset);
    }
    offset += character.length;
  }
  const normalized = characters.join("");
  const query = selected.replace(/\s/gu, "");
  const index = normalized.indexOf(query);
  if (index < 0 || !query) return undefined;
  // offsets 按 Unicode 字符保存，匹配位置需要转换为相同计数。
  const start = [...normalized.slice(0, index)].length;
  const end = start + [...query].length - 1;
  return text.slice(offsets[start], offsets[end] + characters[end].length);
}

export function SelectionAction({ article, onSelect, onNote }: { article: Article; onSelect: (selection: ChatSelection) => void; onNote: (selection: ChatSelection) => void }) {
  const anchor = useRef<HTMLDivElement>(null);
  const [selected, setSelected] = useState<{ matches: ChatSelection[]; left: number; top: number; error: string }>();
  const [blockID, setBlockID] = useState("");
  const lastQuery = useRef<{ text: string; source: string; matches: ChatSelection[] } | undefined>(undefined);

  useEffect(() => {
    lastQuery.current = undefined;
    function currentPosition(selection: Selection): { left: number; top: number } {
      const rectangle = selection.getRangeAt(0).getBoundingClientRect();
      return {
        left: Math.max(12, Math.min(rectangle.left, window.innerWidth - 352)),
        top: Math.max(12, Math.min(rectangle.bottom + 8, window.innerHeight - 110)),
      };
    }

    function update() {
      const selection = window.getSelection();
      const parent = anchor.current?.parentElement?.querySelector(".original-body");
      if (selection?.isCollapsed && anchor.current?.contains(document.activeElement)) return;
      if (!selection || selection.isCollapsed || !parent?.contains(selection.anchorNode) || !parent.contains(selection.focusNode)) {
        lastQuery.current = undefined;
        setSelected((current) => current ? undefined : current);
        return;
      }
      const text = selection.toString().trim();
      if (!text) {
        lastQuery.current = undefined;
        setSelected((current) => current ? undefined : current);
        return;
      }
      const source = selection.anchorNode?.parentElement?.closest<HTMLElement>(".source-block")?.id.slice("source-".length) ?? "";
      let matches = lastQuery.current?.text === text && lastQuery.current.source === source ? lastQuery.current.matches : undefined;
      if (!matches) {
        matches = article.blocks.flatMap((block) => {
          if (source && block.id !== source) return [];
          const quote = findSourceQuote(block.text, text);
          return quote && [...quote].length <= 2000 ? [{ blockId: block.id, quote }] : [];
        });
        lastQuery.current = { text, source, matches };
        setBlockID((current) => matches!.some((item) => item.blockId === current) ? current : matches![0]?.blockId ?? "");
      }
      const { left, top } = currentPosition(selection);
      setSelected({ matches, left, top, error: matches.length ? "" : "请选择同一原文片段内不超过 2000 个字符的文字。" });
    }
    document.addEventListener("selectionchange", update);
    window.addEventListener("scroll", update, true);
    window.addEventListener("resize", update);
    return () => {
      document.removeEventListener("selectionchange", update);
      window.removeEventListener("scroll", update, true);
      window.removeEventListener("resize", update);
    };
  }, [article]);

  return <div ref={anchor}>
    {selected && <div className="selection-action" data-testid="selection-action" style={{ left: selected.left, top: selected.top }} onKeyDown={(event) => { if (event.key === "Escape") { event.preventDefault(); event.stopPropagation(); setSelected(undefined); window.getSelection()?.removeAllRanges(); } }} onPointerDown={(event) => { if (event.target instanceof HTMLButtonElement || (event.target instanceof Element && event.target.closest("button"))) event.preventDefault(); }}>
      {selected.error ? <span role="status">{selected.error}</span> : <>
        {selected.matches.length > 1 && <label>原文位置<select aria-label="选择引文所属片段" value={blockID} onChange={(event) => setBlockID(event.target.value)}>{selected.matches.map((item) => <option key={item.blockId} value={item.blockId}>{item.blockId}</option>)}</select></label>}
        <button className="primary-button" data-testid="ask-selected-text" onClick={() => {
          const match = selected.matches.find((item) => item.blockId === blockID);
          if (!match) return;
          onSelect(match);
          window.getSelection()?.removeAllRanges();
          setSelected(undefined);
        }}><MessageCircle size={14} />围绕选中文字提问</button>
        <button className="secondary-button" data-testid="note-selected-text" onClick={() => {
          const match = selected.matches.find((item) => item.blockId === blockID);
          if (!match) return;
          onNote(match);
          window.getSelection()?.removeAllRanges();
          setSelected(undefined);
        }}><FilePenLine size={14} />记录摘录</button>
      </>}
    </div>}
  </div>;
}
