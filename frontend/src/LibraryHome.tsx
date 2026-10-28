import type { RefObject } from "react";
import { Bookmark, Check, ChevronDown } from "lucide-react";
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
}

const collections: LibraryCollection[] = ["all", "favorites", "unanalyzed", "unclassified"];
const statisticIDs = { all: "stat-total", favorites: "stat-favorites", unanalyzed: "stat-unanalyzed", unclassified: "stat-unclassified" };

export function LibraryHome(props: LibraryHomeProps) {
  const { history, loading, filters, onFiltersChange } = props;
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
        <div><span className="section-caption">个人阅读资料库</span><h1 id="library-home-heading">我的阅读馆</h1><p>查找收藏的内容，继续理解值得阅读的文章。</p></div>
        <span className="library-analysis-count"><Check size={14} aria-hidden="true" />已有分析 <strong data-testid="stat-analyzed">{loading ? "—" : analyzed}<span>篇</span></strong></span>
      </header>
      <nav className="collection-tabs" aria-label="文章范围">
        {collections.map((collection) => (
          <button key={collection} data-testid="library-collection" data-collection={collection} aria-pressed={filters.collection === collection} onClick={() => onFiltersChange({ ...filters, collection })}>
            <span>{collectionLabels[collection]}</span><strong data-testid={statisticIDs[collection]}>{loading ? "—" : collectionItems(history, collection).length}<span>篇</span></strong>
          </button>
        ))}
      </nav>
      <ArticleBrowser {...props} />
      <details className="collection-sources">
        <summary><span><Bookmark size={14} aria-hidden="true" />收藏来源</span><ChevronDown size={14} aria-hidden="true" /></summary>
        <p>按收藏文章的作者统计，显示数量最多的五个来源。</p>
        {favoriteSources.length > 0 ? <ul className="favorite-sources">{favoriteSources.map(([name, count]) => <li key={name}><span>{name}</span><strong>{count} 篇</strong></li>)}</ul> : <p>收藏文章后，可以在这里查看来源。</p>}
      </details>
    </section>
  );
}
