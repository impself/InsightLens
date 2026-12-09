import { FilePenLine, X } from "lucide-react";
import type { Article, HistoryItem, PracticeRun, ReadingNote } from "./library";
import { NotesWorkspace } from "./NotesWorkspace";
import type { NoteSeed } from "./NotesWorkspace";
import { ReadingStateControl } from "./ReadingStateControl";

interface ArticleNotesPaneProps {
  article: Article;
  open: boolean;
  history: HistoryItem[];
  seed?: NoteSeed;
  draftCache: Map<string, ReadingNote>;
  practiceDraftCache: Map<string, PracticeRun>;
  onChanged: () => void;
  onSeedConsumed: () => void;
  onSource: (articleID: string, blockID?: string) => void;
  onAssistant: () => void;
  onClose: () => void;
}

export function ArticleNotesPane({ article, open, history, seed, draftCache, practiceDraftCache, onChanged, onSeedConsumed, onSource, onAssistant, onClose }: ArticleNotesPaneProps) {
  return <aside className="article-assistant notes-assistant" id="article-notes" hidden={!open} data-testid="article-notes" aria-label="当前文章笔记">
    <header className="assistant-header">
      <div><FilePenLine size={17} /><h2>文章笔记</h2></div>
      <button className="text-button" onClick={onAssistant}>阅读助手</button>
      <button className="icon-button" data-testid="close-article-notes" aria-label="关闭文章笔记" onClick={onClose}><X size={18} /></button>
    </header>
    <div className="assistant-context"><strong>{article.title}</strong></div>
    <ReadingStateControl articleID={article.id} onChanged={onChanged} />
    <NotesWorkspace article={article} history={history} seed={seed} draftCache={draftCache} practiceDraftCache={practiceDraftCache} onSeedConsumed={onSeedConsumed} onChanged={onChanged} onSource={onSource} />
  </aside>;
}
