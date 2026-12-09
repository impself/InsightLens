import type { RefObject } from "react";
import { ArrowUpRight, Bookmark, BookmarkCheck, CheckSquare, Search, SlidersHorizontal, Sparkles, X } from "lucide-react";
import type { Category, HistoryItem } from "./library";
import { collectionItems, collectionLabels, createArticleFilters, filterArticles, verdictLabels } from "./articleFilters";
import type { ArticleFilters } from "./articleFilters";

interface ArticleBrowserProps {
  history: HistoryItem[];
  categories: Category[];
  loading: boolean;
  disabled: boolean;
  classificationAvailable: boolean;
  activeArticleIDs: Set<string>;
  onOpen: (id: string) => void;
  onClassify: (ids: string[]) => void;
  onFavorite: (id: string, favorited: boolean) => void;
  onImport: () => void;
  filters: ArticleFilters;
  onFiltersChange: (filters: ArticleFilters) => void;
  searchRef: RefObject<HTMLInputElement | null>;
  selectedIDs: string[];
  onSelectionChange: (ids: string[]) => void;
  onResearch: () => void;
  onOpenAgent: (quickPrompt?: string) => void;
  onBatchCard: (ids: string[]) => void;
}

const dateFormatter = new Intl.DateTimeFormat("zh-CN", { month: "2-digit", day: "2-digit" });

/** read/skim/skip → 印章类名：精读=朱砂、略读=青瓷、跳过=素墨 */
function stampClass(verdict: string): string {
  const classes: Record<string, string> = { read: "deep", skim: "skim", skip: "skip" };
  return classes[verdict] ?? "";
}

export function ArticleBrowser({ history, categories, loading, disabled, classificationAvailable, activeArticleIDs, onOpen, onClassify, onFavorite, onImport, filters, onFiltersChange, searchRef, selectedIDs, onSelectionChange, onResearch, onOpenAgent, onBatchCard }: ArticleBrowserProps) {
  const labels = new Map(categories.map((item) => [item.id, item.label]));
  const scope = collectionItems(history, filters.collection);
  const visible = filterArticles(history, categories, filters);
  const missing = visible.filter((item) => !item.classification.category);
  const eligible = missing.filter((item) => !activeArticleIDs.has(item.id));
  const selectableVisible = visible.slice(0, 12).map((item) => item.id);
  const allVisibleSelected = selectableVisible.length > 0 && selectableVisible.every((id) => selectedIDs.includes(id));
  const selectedUnanalyzed = history.filter((item) => selectedIDs.includes(item.id) && item.analysisCount === 0 && !activeArticleIDs.has(item.id));
  const activeFilters = [
    { key: "query", label: filters.query.trim(), value: "" },
    { key: "category", label: labels.get(filters.category) ?? "", value: "all" },
    { key: "tag", label: filters.tag ? `#${filters.tag}` : "", value: "" },
    { key: "verdict", label: verdictLabels[filters.verdict] ?? "", value: "all" },
  ];
  const hasFilters = activeFilters.some((filter) => filter.label);

  function clearFilters() {
    onFiltersChange({ ...createArticleFilters(), collection: filters.collection, sort: filters.sort });
  }

  function toggleSelectVisible() {
    if (allVisibleSelected) {
      onSelectionChange(selectedIDs.filter((id) => !selectableVisible.includes(id)));
    } else {
      const merged = Array.from(new Set([...selectedIDs, ...selectableVisible])).slice(0, 12);
      onSelectionChange(merged);
    }
  }

  return (
    <section className="article-browser" aria-labelledby="article-browser-heading" data-testid="article-browser">
      <div className="browser-toolbar">
        <label className="browser-search"><Search size={17} aria-hidden="true" /><input ref={searchRef} data-testid="browser-search" aria-label="搜索全部文章" placeholder="搜索标题、作者、主题或标签" value={filters.query} onChange={(event) => onFiltersChange({ ...filters, query: event.target.value })} />{filters.query ? <button className="icon-button" aria-label="清除文章搜索" onClick={() => onFiltersChange({ ...filters, query: "" })}><X size={14} /></button> : <kbd>Ctrl K</kbd>}</label>
        <label className="browser-sort">排序<select aria-label="文章排序" data-testid="article-sort" value={filters.sort} onChange={(event) => {
          const value = event.target.value;
          if (value === "newest" || value === "oldest" || value === "title") onFiltersChange({ ...filters, sort: value });
        }}><option value="newest">最近导入</option><option value="oldest">最早导入</option><option value="title">标题名称</option></select></label>
      </div>
      <div className="research-entry">
        <div className="research-entry-links">
          <button className="text-button" data-testid="open-multi-agent" onClick={() => onOpenAgent()} disabled={disabled}><Sparkles size={14} />侧边多文与专题 Agent</button>
          <button className="text-button" data-testid="open-research" onClick={onResearch} disabled={disabled}><Search size={14} />跨文章检索页</button>
        </div>
        <span>勾选多篇文章（或按主题筛选后一键勾选），可在右侧唤出 Agent 综合分析</span>
      </div>
      {selectedIDs.length > 0 && (
        <div className="comparison-selection" data-testid="comparison-selection">
          <span>已勾选 <strong>{selectedIDs.length}</strong> / 12 篇</span>
          <button className="primary-button" data-testid="agent-analyze-selected" disabled={disabled} onClick={() => onOpenAgent()}>
            <Sparkles size={14} />侧边 Agent 分析
          </button>
          {selectedIDs.length >= 2 && (
            <button
              className="secondary-button"
              data-testid="quick-synthesize-selected"
              disabled={disabled || !classificationAvailable}
              onClick={() => onOpenAgent("请综合提炼这些文章的核心技术方案、共同规律与关键实现步骤。")}
            >
              一键提炼核心方法
            </button>
          )}
          <button className="secondary-button" data-testid="compare-selected" disabled={disabled || selectedIDs.length < 2 || !classificationAvailable} onClick={onResearch}>
            对比异同页
          </button>
          {selectedUnanalyzed.length > 0 && (
            <button className="secondary-button" disabled={disabled || !classificationAvailable} onClick={() => onBatchCard(selectedUnanalyzed.map((item) => item.id))}>
              批量生成阅读卡 ({selectedUnanalyzed.length})
            </button>
          )}
          <button className="text-button" onClick={() => onSelectionChange([])}>清除选择</button>
        </div>
      )}
      <div className="browser-filters">
        <span><SlidersHorizontal size={14} aria-hidden="true" />筛选</span>
        <label>主题<select aria-label="筛选文章主题" data-testid="category-filter" value={filters.category} onChange={(event) => onFiltersChange({ ...filters, category: event.target.value })}><option value="all">全部主题</option>{categories.map((category) => <option key={category.id} value={category.id}>{category.label}</option>)}</select></label>
        <label>阅读建议<select aria-label="筛选阅读建议" data-testid="verdict-filter" value={filters.verdict} onChange={(event) => {
          const value = event.target.value;
          if (value === "all" || value === "read" || value === "skim" || value === "skip") onFiltersChange({ ...filters, verdict: value });
        }}><option value="all">全部建议</option>{Object.entries(verdictLabels).map(([value, label]) => <option key={value} value={value}>{label}</option>)}</select></label>
        {hasFilters && <button className="text-button" data-testid="clear-filters" onClick={clearFilters}>清除筛选</button>}
      </div>
      {hasFilters && <div className="active-filters" aria-label="已选筛选条件">{activeFilters.filter((filter) => filter.label).map((filter) => <button key={filter.key} aria-label={`移除筛选：${filter.label}`} onClick={() => onFiltersChange({ ...filters, [filter.key]: filter.value })}>{filter.label}<X size={12} aria-hidden="true" /></button>)}</div>}
      <div className="browser-results-heading">
        <h3 id="article-browser-heading">{collectionLabels[filters.collection]}<span data-testid="browser-result-count" aria-live="polite">{visible.length} / {scope.length} 篇</span></h3>
        <div className="browser-heading-actions">
          {visible.length >= 2 && (
            <button className="text-button" type="button" onClick={toggleSelectVisible} disabled={disabled}>
              <CheckSquare size={13} />{allVisibleSelected ? "取消全选" : `勾选当前列表 (${selectableVisible.length} 篇)`}
            </button>
          )}
          {missing.length > 0 && <button className="text-button" data-testid="classify-missing" disabled={disabled || !classificationAvailable || eligible.length === 0} onClick={() => onClassify(eligible.map((item) => item.id))}><Sparkles size={13} />{eligible.length ? `补充分类 · ${eligible.length} 篇` : "正在处理分类"}</button>}
        </div>
      </div>
      {loading && <p className="home-empty" role="status">正在读取文章</p>}
      {!loading && visible.length > 0 && (
        <ul className="browser-articles" data-testid="browser-articles">
          {visible.map((item) => (
            <li key={item.id} data-testid="browse-article" data-article-id={item.id}>
              <div className="browser-title-row">
                <button className="browser-open" onClick={() => onOpen(item.id)} disabled={disabled}>
                  <strong>{item.title}</strong><ArrowUpRight size={14} aria-hidden="true" />
                </button>
                <div className="browser-article-side">
                  {activeArticleIDs.has(item.id) && <span className="article-working">处理中</span>}
                  <span className={`stamp paper-stamp ${stampClass(item.readingVerdict)}`}>{verdictLabels[item.readingVerdict] ?? "待分析"}</span>
                  <button className={`icon-button browser-favorite ${item.favorited ? "is-favorited" : ""}`} data-testid="browse-favorite" aria-label={`${item.favorited ? "取消收藏" : "收藏文章"}：${item.title}`} aria-pressed={item.favorited} onClick={() => onFavorite(item.id, !item.favorited)} disabled={disabled}>{item.favorited ? <BookmarkCheck size={16} /> : <Bookmark size={16} />}</button>
                </div>
              </div>
              {item.reason && <p className="browser-article-reason">{item.reason}</p>}
              <div className="browser-article-meta">
                <label className="compare-checkbox"><input type="checkbox" data-testid="select-comparison" aria-label={`选择比较：${item.title}`} checked={selectedIDs.includes(item.id)} disabled={disabled || (!selectedIDs.includes(item.id) && selectedIDs.length >= 12)} onChange={(event) => onSelectionChange(event.target.checked ? [...selectedIDs, item.id] : selectedIDs.filter((id) => id !== item.id))} />勾选分析</label>
                <span>{item.author || "公众号文章"}</span>
                <time dateTime={item.createdAt}>{dateFormatter.format(new Date(item.createdAt))}</time>
                <span className="article-category-label">{labels.get(item.classification.category) || "未分类"}</span>
                {item.classification.tags.map((tag) => (
                  <button className={`article-tag ${filters.tag === tag ? "selected" : ""}`} key={tag} aria-label={`筛选标签：${tag}`} aria-pressed={filters.tag === tag} onClick={() => onFiltersChange({ ...filters, tag: filters.tag === tag ? "" : tag })}>#{tag}</button>
                ))}
                {!item.classification.category && (
                  <button className="text-button" data-testid="classify-article" disabled={disabled || !classificationAvailable || activeArticleIDs.has(item.id)} onClick={() => onClassify([item.id])}>
                    {activeArticleIDs.has(item.id) ? "正在处理" : "智能分类"}
                  </button>
                )}
              </div>
            </li>
          ))}
        </ul>
      )}
      {!loading && visible.length === 0 && (
        <div className="home-empty" data-testid="empty-browser">
          <Search size={26} strokeWidth={1.4} aria-hidden="true" />
          <p>{hasFilters ? "没有找到匹配的文章" : `${collectionLabels[filters.collection]}暂无内容`}</p>
          <span>{hasFilters ? "试试移除某个条件，或清除筛选重新查找。" : "可以导入文章，或切换到全部文章继续浏览。"}</span>
          {hasFilters && <button className="secondary-button" onClick={clearFilters}>清除筛选</button>}
          {!hasFilters && history.length > 0 && filters.collection !== "all" && <button className="text-button" onClick={() => onFiltersChange({ ...createArticleFilters(), sort: filters.sort })}>查看全部文章<ArrowUpRight size={13} /></button>}
          {history.length === 0 && <button className="primary-button" onClick={onImport} disabled={disabled}>导入一篇文章</button>}
        </div>
      )}
    </section>
  );
}
