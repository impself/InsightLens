import type { RefObject } from "react";
import { useEffect, useState } from "react";
import { ArrowUpRight, Bookmark, Check, ChevronDown, FilePenLine, FolderOpen, UserRound } from "lucide-react";
import { errorMessage, Library } from "./library";
import type { ReaderProfile } from "./library";
import type { Category, HistoryItem } from "./library";
import { ArticleBrowser } from "./ArticleBrowser";
import { collectionItems, collectionLabels } from "./articleFilters";
import type { ArticleFilters, LibraryCollection } from "./articleFilters";

interface LibraryHomeProps {
  history: HistoryItem[];
  categories: Category[];
  loading: boolean;
  disabled: boolean;
  onOpen: (id: string) => void;
  onFavorite: (id: string, favorited: boolean) => void;
  onImport: () => void;
  classificationAvailable: boolean;
  activeArticleIDs: Set<string>;
  onClassify: (ids: string[]) => void;
  filters: ArticleFilters;
  onFiltersChange: (filters: ArticleFilters) => void;
  searchRef: RefObject<HTMLInputElement | null>;
  selectedIDs: string[];
  onSelectionChange: (ids: string[]) => void;
  onResearch: () => void;
  onOpenAgent: (quickPrompt?: string) => void;
  onBatchCard: (ids: string[]) => void;
  personalRevision: number;
  onOpenNotes: () => void;
  onOpenProfile: () => void;
  onOpenTopics: () => void;
}

const collections: LibraryCollection[] = ["all", "favorites", "unanalyzed", "unclassified"];
const statisticIDs = { all: "stat-total", favorites: "stat-favorites", unanalyzed: "stat-unanalyzed", unclassified: "stat-unclassified" };

export function LibraryHome(props: LibraryHomeProps) {
  const { history, loading, filters, onFiltersChange } = props;
  const [profile, setProfile] = useState<ReaderProfile>();
  const [profileError, setProfileError] = useState("");
  const historyRevision = history.map((item) => `${item.id}:${item.analysisCount}:${item.favorited}:${item.classification.category}`).join(":");
  useEffect(() => {
    let active = true;
    void Library.readerProfile().then((profile) => { if (active) { setProfile(profile); setProfileError(""); } }).catch((error: unknown) => { if (active) setProfileError(errorMessage(error)); });
    return () => { active = false; };
  }, [historyRevision, props.personalRevision]);
  const analyzed = history.filter((item) => item.analysisCount > 0).length;
  const sources = new Map<string, number>();
  for (const item of history.filter((item) => item.favorited)) {
    const name = item.author || "作者未提供";
    sources.set(name, (sources.get(name) ?? 0) + 1);
  }
  const favoriteSources = [...sources].sort((left, right) => right[1] - left[1] || left[0].localeCompare(right[0], "zh-CN")).slice(0, 5);

  return (
    <section className="library-home" aria-labelledby="library-home-heading" aria-busy={loading} data-testid="library-home">
      <header className="home-heading">
        <div><h1 id="library-home-heading">我的阅读馆</h1></div>
        <span className="library-analysis-count"><Check size={14} aria-hidden="true" />已分析 <strong data-testid="stat-analyzed">{loading ? "—" : analyzed}<span>篇</span></strong></span>
      </header>
      <nav className="collection-tabs" aria-label="文章范围">
        {collections.map((collection) => (
          <button key={collection} data-testid="library-collection" data-collection={collection} aria-pressed={filters.collection === collection} onClick={() => onFiltersChange({ ...filters, collection })}>
            <span>{collectionLabels[collection]}</span><strong data-testid={statisticIDs[collection]}>{loading ? "—" : collectionItems(history, collection).length}<span>篇</span></strong>
          </button>
        ))}
      </nav>
      <div className="home-personal-links">
        <button data-testid="home-notes-link" onClick={props.onOpenNotes}><span className="home-personal-icon"><FilePenLine size={18} /></span><div><strong>阅读笔记<span>{profile?.statistics.notes ?? "—"} 条</span></strong><p>{profile && (profile.statistics.openQuestions + profile.statistics.openActions) > 0 ? `${profile.statistics.openQuestions + profile.statistics.openActions} 项疑问或实践待处理` : "心得、疑问与实践任务"}</p></div><ArrowUpRight size={16} /></button>
        <button data-testid="home-profile-link" onClick={props.onOpenProfile}><span className="home-personal-icon"><UserRound size={18} /></span><div><strong>个人画像<span>{profile?.statistics.revisit ?? "—"} 篇待回顾</span></strong><p>{profile?.preferences.goal || "阅读目标与知识分布"}</p></div><ArrowUpRight size={16} /></button>
        <button data-testid="home-topics-link" onClick={props.onOpenTopics}><span className="home-personal-icon"><FolderOpen size={18} /></span><div><strong>专题工作台</strong><p>按主题聚合文章、对比新知与记录实操</p></div><ArrowUpRight size={16} /></button>
      </div>
      {profileError && <p className="error-message" role="alert">{profileError}</p>}
      <ArticleBrowser {...props} />
      {favoriteSources.length > 0 && <details className="collection-sources">
        <summary><span><Bookmark size={14} aria-hidden="true" />常读收藏来源</span><ChevronDown size={14} aria-hidden="true" /></summary>
        <ul className="favorite-sources">{favoriteSources.map(([name, count]) => <li key={name}><span>{name}</span><strong>{count} 篇</strong></li>)}</ul>
      </details>}
    </section>
  );
}
