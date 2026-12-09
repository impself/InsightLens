import type { ChatSelection, ChatTurn } from "./library";

export function ChatQuote({ selection, onReference }: { selection: ChatSelection; onReference: (blockID: string) => void }) {
  return <button className="assistant-quote" onClick={() => onReference(selection.blockId)}>
    <span>提问时选中的原文</span><blockquote>{selection.quote}</blockquote>
  </button>;
}

export function ChatContextDetails({ turn, turns, onTurn }: { turn: ChatTurn; turns: ChatTurn[]; onTurn: (turnID: string) => void }) {
  const context = turn.context;
  if (!context) return null;
  return <details className="assistant-context-details" data-testid="assistant-context-details">
    <summary>参考范围 · {context.sourceBlocks} / {context.totalBlocks} 处原文{context.recalledTurnIds.length > 0 ? ` · 关联 ${context.recalledTurnIds.length} 轮历史问答` : ""}</summary>
    <p>上下文 {context.inputCharacters.toLocaleString()} / {context.inputLimit.toLocaleString()} 字{context.analysisUsed ? "（含当前报告）" : ""}。</p>
    {turn.contextTurnIds.map((id) => <button className="text-button" key={id} onClick={() => onTurn(id)}>
      {context.recalledTurnIds.includes(id) ? "早期问答：" : "近期问答："}{turns.find((item) => item.id === id)?.question ?? id}
    </button>)}
    {turn.memories?.map((memory) => <p key={memory.id} className="assistant-memory-snapshot">已用记忆：{memory.text}</p>)}
  </details>;
}
