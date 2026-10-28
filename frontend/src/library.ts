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

export interface Category {
  id: string;
  label: string;
}

export interface Classification {
  category: string;
  tags: string[];
}

export interface Analysis {
  mode: string;
  assessment: ReadingAssessment;
  readingContext: ReadingContext;
  id: string;
  articleId: string;
  contentHash: string;
  markdown: string;
  readingVerdict: string;
  reason: string;
  evidence: Evidence[];
  classification: Classification;
  imagesAnalyzed: number;
  modelName: string;
  createdAt: string;
}

export interface Entry {
  feedback: ReadingFeedback;
  article: Article;
  analyses: Analysis[];
  favorited: boolean;
  classification: Classification;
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
  favorited: boolean;
  favoritedAt: string;
  classification: Classification;
}

export interface Configuration {
  ready: boolean;
  missing: string[];
  baseUrl: string;
  modelName: string;
  dataDir: string;
  maxImages: number;
  maxConcurrentImports: number;
  maxConcurrentAnalyses: number;
  appVersion: string;
}

export interface Task {
  resultId?: string;
  id: string;
  kind: "import" | "analyze" | "classify" | "card" | "research" | "compare" | "chat";
  sourceUrl: string;
  title: string;
  stage: "submitting" | "queued" | "fetching" | "imported" | "analyzing" | "saving" | "completed" | "failed" | "canceled";
  message: string;
  articleId: string;
  error: string;
  seq: number;
}

export interface StreamEvent {
  taskId: string;
  seq: number;
  articleId: string;
  kind: "reasoning";
  delta: string;
}

export interface ReadingPreferences {
  project: string;
  goal: string;
  focus: string;
  knowledge: string;
}

export interface ReadingFeedback {
  value: string;
  note: string;
}

export interface ReadingContext {
  preferences: ReadingPreferences;
  feedback: { title: string; feedback: ReadingFeedback }[];
}

export interface ReadingAssessment {
  quality: string;
  relevance: string;
  gain: string;
  readingPath: string;
  limitations: string;
}

export interface SourcePassage {
  articleId: string;
  contentHash: string;
  title: string;
  sourceUrl: string;
  blockId: string;
  text: string;
}

export interface SourceReference extends SourcePassage {
  quote: string;
  note: string;
}

export interface SourceSearch {
  passages: SourcePassage[];
  total: number;
}

export interface ResearchItem {
  id: string;
  kind: string;
  question: string;
  createdAt: string;
}

export interface ResearchReport extends ResearchItem {
  readingContext: ReadingContext;
  markdown: string;
  references: SourceReference[];
  keywords: string[];
  sourceCount: number;
  totalMatches: number;
  modelName: string;
}

export interface ChatTurn {
  id: string;
  articleId: string;
  contentHash: string;
  analysisId: string;
  contextTurnIds: string[];
  question: string;
  markdown: string;
  references: SourceReference[];
  readingContext: ReadingContext;
  modelName: string;
  createdAt: string;
}

/** Go 桌面端 mygo.Bind(Library) 的桥接封装，方法名与 Go 方法一致。 */
export const Library = {
  clipboardURL: () => call<string>("Desktop.ClipboardURL"),
  configuration: () => call<Configuration>("Library.Configuration"),
  categories: () => call<Category[]>("Library.Categories"),
  list: (query: string) => call<HistoryItem[]>("Library.List", query),
  get: (id: string) => call<Entry>("Library.Get", id),
  setFavorite: (id: string, favorited: boolean) => call<void>("Library.SetFavorite", id, favorited),
  setCategory: (id: string, category: string) => call<void>("Library.SetCategory", id, category),
  startImport: (taskID: string, sourceURL: string, includeImages: boolean) => call<Task>("Library.StartImport", taskID, sourceURL, includeImages),
  startAnalysis: (taskID: string, articleID: string, includeImages: boolean) => call<Task>("Library.StartAnalysis", taskID, articleID, includeImages),
  startReadingCard: (taskID: string, articleID: string, includeImages: boolean) => call<Task>("Library.StartReadingCard", taskID, articleID, includeImages),
  readingPreferences: () => call<ReadingPreferences>("Library.ReadingPreferences"),
  saveReadingPreferences: (preferences: ReadingPreferences) => call<void>("Library.SaveReadingPreferences", preferences),
  setReadingFeedback: (articleID: string, feedback: ReadingFeedback) => call<void>("Library.SetReadingFeedback", articleID, feedback),
  searchSources: (query: string) => call<SourceSearch>("Library.SearchSources", query),
  startResearch: (taskID: string, question: string, articleIDs: string[]) => call<Task>("Library.StartResearch", taskID, question, articleIDs),
  research: (id: string) => call<ResearchReport>("Library.Research", id),
  researchHistory: () => call<ResearchItem[]>("Library.ResearchHistory"),
  chatHistory: (articleID: string) => call<ChatTurn[]>("Library.ChatHistory", articleID),
  startChat: (taskID: string, articleID: string, analysisID: string, question: string) => call<Task>("Library.StartChat", taskID, articleID, analysisID, question),
  clearChat: (articleID: string) => call<void>("Library.ClearChat", articleID),
  startClassification: (taskID: string, articleID: string) => call<Task>("Library.StartClassification", taskID, articleID),
  tasks: () => call<Task[]>("Library.Tasks"),
  delete: (id: string) => call<void>("Library.Delete", id),
  cancel: (taskID: string) => call<void>("Library.Cancel", taskID),
  openSource: (articleID: string) => call<void>("Library.OpenSource", articleID),
  copyMarkdown: (articleID: string) => call<void>("Library.CopyMarkdown", articleID),
  copyAnalysisMarkdown: (articleID: string, analysisID: string) => call<void>("Library.CopyAnalysisMarkdown", articleID, analysisID),
  onProgress: (callback: (task: Task) => void) => on("analysis:progress", callback),
  onStream: (callback: (event: StreamEvent) => void) => on("analysis:stream", callback),
  isAvailable: isMyGo,
};
