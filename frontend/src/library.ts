import { call, isMyGo, on } from "mygo-runtime";

// 本文件接口与 Go 侧 internal/domain/types.go 的 JSON 标签一一对应，两侧需同步修改。

export interface Block {
  id: string;
  kind: string;
  text: string;
}

export interface ArticleImage {
  id: string;
  url: string;
  alt: string;
  mime: string;
  dataUrl: string;
}

export interface Article {
  id: string;
  title: string;
  author: string;
  sourceUrl: string;
  publishedAt: string;
  markdown: string;
  blocks: Block[];
  images: ArticleImage[];
  contentHash: string;
  createdAt: string;
}

export interface Evidence {
  blockId: string;
  quote: string;
  note: string;
}

export interface Analysis {
  id: string;
  articleId: string;
  contentHash: string;
  markdown: string;
  readingVerdict: string;
  reason: string;
  evidence: Evidence[];
  imagesAnalyzed: number;
  modelName: string;
  createdAt: string;
}

export interface Entry {
  article: Article;
  analyses: Analysis[];
}

export interface HistoryItem {
  id: string;
  title: string;
  author: string;
  sourceUrl: string;
  createdAt: string;
  readingVerdict: string;
  reason: string;
  imageCount: number;
  analysisCount: number;
}

export interface Configuration {
  ready: boolean;
  missing: string[];
  baseUrl: string;
  modelName: string;
  dataDir: string;
  maxImages: number;
  appVersion: string;
}

export interface Progress {
  stage: "fetching" | "images" | "analyzing" | "saving" | "idle";
  message: string;
  articleId: string;
}

/** Go 桌面端 mygo.Bind(Library) 的桥接封装，方法名与 Go 方法一致。 */
export const Library = {
  configuration: () => call<Configuration>("Library.Configuration"),
  list: (query: string) => call<HistoryItem[]>("Library.List", query),
  get: (id: string) => call<Entry>("Library.Get", id),
  import: (sourceURL: string) => call<Entry>("Library.Import", sourceURL),
  analyze: (articleID: string, includeImages: boolean) => call<Entry>("Library.Analyze", articleID, includeImages),
  delete: (id: string) => call<void>("Library.Delete", id),
  cancel: () => call<void>("Library.Cancel"),
  openSource: (articleID: string) => call<void>("Library.OpenSource", articleID),
  copyMarkdown: (articleID: string) => call<void>("Library.CopyMarkdown", articleID),
  onProgress: (callback: (progress: Progress) => void) => on("analysis:progress", callback),
  isAvailable: isMyGo,
};
