import { useState } from "react";
import { ArrowUpRight, Bookmark, BookmarkCheck, FileText, Search, X } from "lucide-react";
import type { HistoryItem } from "./library";

interface LibraryHomeProps {
  history: HistoryItem[];
  loading: boolean;
  disabled: boolean;
  onOpen: (id: string) => void;
  onFavorite: (id: string, favorited: boolean) => void;
  onImport: () => void;
}

export function LibraryHome({ history, loading, disabled, onOpen, onFavorite, onImport }: LibraryHomeProps) {
  const [query, setQuery] = useState("");
  const favorites = history.filter((item) => item.favorited)
    .sort((left, right) => new Date(right.favoritedAt).getTime() - new Date(left.favoritedAt).getTime());
  const visibleFavorites = favorites.filter((item) => `${item.title} ${item.author}`.toLocaleLowerCase().includes(query.trim().toLocaleLowerCase()));
  const analyzed = history.filter((item) => item.analysisCount > 0).length;
  const sources = new Map<string, number>();
  for (const item of favorites) {
    const name = item.author || "作者未提供";
    sources.set(name, (sources.get(name) ?? 0) + 1);
  }
  const favoriteSources = [...sources].sort((left, right) => right[1] - left[1] || left[0].localeCompare(right[0], "zh-CN")).slice(0, 5);

  return (
    <section className="library-home" aria-labelledby="library-home-heading" aria-busy={loading} data-testid="library-home">
      <header className="home-heading">
        <div><span className="section-caption">收藏与阅读记录</span><h2 id="library-home-heading">我的阅读馆</h2><p>把想反复阅读的文章，放在随时能找到的位置。</p></div>
        <Bookmark size={29} strokeWidth={1.2} aria-hidden="true" />
      </header>
      <dl className="home-statistics" aria-label="阅读概况">
        <div><dt>已导入文章</dt><dd data-testid="stat-total">{loading ? "—" : history.length}<span>篇</span></dd></div>
        <div><dt>已有分析报告</dt><dd data-testid="stat-analyzed">{loading ? "—" : analyzed}<span>篇</span></dd></div>
        <div><dt>我的收藏</dt><dd data-testid="stat-favorites">{loading ? "—" : favorites.length}<span>篇</span></dd></div>
      </dl>
      <div className="home-columns">
        <section className="home-favorites" aria-labelledby="favorites-heading">
          <div className="home-section-heading"><h3 id="favorites-heading"><Bookmark size={16} />我的收藏夹</h3><span>最近收藏在前</span></div>
          {favorites.length > 0 && <label className="favorites-search"><Search size={15} aria-hidden="true" /><input aria-label="搜索收藏文章" placeholder="搜索收藏的标题或作者" value={query} onChange={(event) => setQuery(event.target.value)} />{query && <button aria-label="清除收藏搜索" onClick={() => setQuery("")}><X size={13} /></button>}</label>}
          {loading ? <p className="home-empty" role="status">正在读取收藏文章</p> : visibleFavorites.length > 0 ? (
            <ul className="favorite-list" data-testid="favorite-list">
              {visibleFavorites.map((item) => (
                <li key={item.id} className="favorite-item" data-testid="favorite-item" data-article-id={item.id}>
                  <button className="favorite-open" onClick={() => onOpen(item.id)} disabled={disabled}>
                    <span>{item.author || "公众号文章"}</span><strong>{item.title}</strong><span>{item.readingVerdict === "read" ? "建议精读" : item.readingVerdict === "skim" ? "建议略读" : item.readingVerdict === "skip" ? "建议跳过" : "等待分析"}<ArrowUpRight size={13} aria-hidden="true" /></span>
                  </button>
                  <button className="favorite-remove icon-button" data-testid="remove-favorite" aria-label={`取消收藏：${item.title}`} title="取消收藏" onClick={() => onFavorite(item.id, false)} disabled={disabled}><BookmarkCheck size={17} /></button>
                </li>
              ))}
            </ul>
          ) : <div className="home-empty" data-testid="empty-favorites"><Bookmark size={25} strokeWidth={1.3} aria-hidden="true" /><p>{favorites.length ? "没有找到匹配的收藏" : "还没有收藏文章"}</p><span>{favorites.length ? "可以尝试其他标题或作者名称。" : "打开一篇文章，点击「收藏文章」，就会显示在这里。"}</span>{favorites.length === 0 && history.length > 0 && <button className="text-button" onClick={() => onOpen(history[0].id)} disabled={disabled}>打开最近文章<ArrowUpRight size={13} /></button>}{favorites.length === 0 && history.length === 0 && <button className="text-button" onClick={onImport} disabled={disabled}>导入一篇文章<ArrowUpRight size={13} /></button>}</div>}
        </section>
        <aside className="home-overview" aria-label="收藏来源与最近导入">
          <section className="home-sources" aria-labelledby="favorite-sources-heading">
            <div className="home-section-heading"><h3 id="favorite-sources-heading">收藏来源</h3></div>
            <p className="home-section-help">根据收藏文章的作者统计，展示数量最多的五个来源。</p>
            {favoriteSources.length > 0 ? <ul className="favorite-sources">{favoriteSources.map(([name, count]) => <li key={name}><span>{name}</span><strong>{count}<span> 篇</span></strong></li>)}</ul> : <p className="home-subtle-empty">收藏文章后，可以在这里查看常收藏的来源。</p>}
          </section>
          <section className="home-recent" aria-labelledby="recent-articles-heading">
            <div className="home-section-heading"><h3 id="recent-articles-heading"><FileText size={15} />最近导入</h3></div>
            {history.length > 0 ? <ul className="recent-articles">{history.slice(0, 4).map((item) => <li key={item.id}><button onClick={() => onOpen(item.id)} disabled={disabled}><strong>{item.title}</strong><span>{item.author || "公众号文章"}<ArrowUpRight size={12} aria-hidden="true" /></span></button></li>)}</ul> : <p className="home-subtle-empty">导入的文章会显示在这里。</p>}
          </section>
        </aside>
      </div>
    </section>
  );
}
