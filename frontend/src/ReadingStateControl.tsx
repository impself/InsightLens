import { useEffect, useState } from "react";
import { errorMessage, Library } from "./library";
import type { ReadingState } from "./library";

export function ReadingStateControl({ articleID, onChanged }: { articleID: string; onChanged: () => void }) {
  const [state, setState] = useState<ReadingState>();
  const [working, setWorking] = useState(false);
  const [error, setError] = useState("");
  useEffect(() => {
    let active = true;
    void Library.readingState(articleID).then((state) => { if (active) setState(state); }).catch((error: unknown) => { if (active) setError(errorMessage(error)); });
    return () => { active = false; };
  }, [articleID]);

  async function save(status: string) {
    if (status !== "unread" && status !== "reading" && status !== "read" && status !== "revisit") return;
    setWorking(true);
    setError("");
    try { setState(await Library.setReadingState(articleID, status)); onChanged(); }
    catch (error) { setError(errorMessage(error)); }
    finally { setWorking(false); }
  }

  return <div className="reading-state-control"><label>我的阅读状态<select aria-label="我的阅读状态" data-testid="reading-state" value={state?.status ?? "unread"} disabled={!state || working} onChange={(event) => void save(event.target.value)}><option value="unread">未开始</option><option value="reading">阅读中</option><option value="read">已读完</option><option value="revisit">待回顾</option></select></label>{error && <p className="error-message" role="alert">{error}</p>}</div>;
}
