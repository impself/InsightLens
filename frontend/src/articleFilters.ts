import type { Category, HistoryItem } from "./library";

export type LibraryCollection = "all" | "favorites" | "unanalyzed" | "unclassified";
export type ArticleSort = "newest" | "oldest" | "title";
export type VerdictFilter = "all" | "read" | "skim" | "skip";

export interface ArticleFilters {
  collection: LibraryCollection;
  query: string;
  category: string;
  tag: string;
  verdict: VerdictFilter;
  sort: ArticleSort;
}

export const collectionLabels: Record<LibraryCollection, string> = {
  all: "全部文章",
  favorites: "我的收藏",
  unanalyzed: "待分析",
  unclassified: "未分类",
};

export const verdictLabels: Record<string, string> = { read: "精读", skim: "略读", skip: "跳过" };

export function createArticleFilters(): ArticleFilters {
  return { collection: "all", query: "", category: "all", tag: "", verdict: "all", sort: "newest" };
}

export function collectionItems(history: HistoryItem[], collection: LibraryCollection): HistoryItem[] {
  switch (collection) {
    case "favorites": return history.filter((item) => item.favorited);
    case "unanalyzed": return history.filter((item) => item.analysisCount === 0);
    case "unclassified": return history.filter((item) => !item.classification.category);
    case "all": return history;
  }
}

export function filterArticles(history: HistoryItem[], categories: Category[], filters: ArticleFilters): HistoryItem[] {
  const labels = new Map(categories.map((category) => [category.id, category.label]));
  const query = filters.query.trim().toLocaleLowerCase();
  const tag = filters.tag.toLocaleLowerCase();
  const items = collectionItems(history, filters.collection).filter((item) => {
    if (filters.category !== "all" && item.classification.category !== filters.category) return false;
    if (filters.verdict !== "all" && item.readingVerdict !== filters.verdict) return false;
    if (tag && !item.classification.tags.some((value) => value.toLocaleLowerCase() === tag)) return false;
    const text = `${item.title} ${item.author} ${item.reason} ${labels.get(item.classification.category) ?? ""} ${item.classification.tags.join(" ")}`;
    return text.toLocaleLowerCase().includes(query);
  });
  return items.sort((left, right) => {
    if (filters.sort === "title") return left.title.localeCompare(right.title, "zh-CN");
    const order = Date.parse(left.createdAt) - Date.parse(right.createdAt);
    return filters.sort === "oldest" ? order : -order;
  });
}
