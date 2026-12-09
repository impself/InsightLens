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
  chatContextCharacters: number;
  chatMaxOutputTokens: number;
  appVersion: string;
}

export interface Task {
  topicId?: string;
  resultId?: string;
  id: string;
  kind: "import" | "analyze" | "classify" | "card" | "research" | "compare" | "chat" | "profile" | "topic_qa" | "novelty";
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
  displayName?: string;
  background?: string;
  interests?: string[];
  depth?: "" | "beginner" | "practical" | "advanced";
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
  selection?: ChatSelection;
  context?: ChatContextUsage;
  memories?: ChatMemory[];
}

export interface ChatSelection {
  blockId: string;
  quote: string;
}

export interface ChatRequest {
  articleId: string;
  contentHash: string;
  analysisId: string;
  question: string;
  selection?: ChatSelection;
}

export interface ChatContextUsage {
  inputCharacters: number;
  inputLimit: number;
  outputTokens: number;
  sourceBlocks: number;
  totalBlocks: number;
  totalTurns: number;
  recalledTurnIds: string[];
  memoryIds: string[];
  analysisUsed: boolean;
}

export interface ChatMemory {
  id: string;
  articleId: string;
  contentHash: string;
  sourceTurnId: string;
  kind: "note" | "correction" | "mastered";
  text: string;
  createdAt: string;
  updatedAt: string;
}

export type NoteKind = "note" | "question" | "action";

export interface ReadingNote {
  id: string;
  articleId: string;
  contentHash: string;
  articleTitle: string;
  sourceUrl: string;
  title: string;
  markdown: string;
  tags: string[];
  kind: NoteKind;
  completed: boolean;
  pinned: boolean;
  source?: { selection?: ChatSelection; turnId?: string; question?: string; answer?: string; answerExcerpt?: boolean };
  revision: number;
  createdAt: string;
  updatedAt: string;
}

export interface NoteQuery {
  topicId?: string;
  query: string;
  articleId: string;
  kind: "" | NoteKind;
  status: "" | "open" | "done";
  tag: string;
  pinnedOnly: boolean;
  offset: number;
}

export interface NotePage { items: ReadingNote[]; total: number; hasMore: boolean }
export interface NoteTag { name: string; count: number }
export interface ReadingState { articleId: string; status: "unread" | "reading" | "read" | "revisit"; updatedAt: string }

export interface ReaderStatistics {
  articles: number;
  favorites: number;
  analyzed: number;
  reading: number;
  read: number;
  revisit: number;
  notes: number;
  openQuestions: number;
  openActions: number;
  masteredRecords: number;
  verifiedPractices: number;
}

export interface ReaderProfile {
  preferences: ReadingPreferences;
  statistics: ReaderStatistics;
  topics: { category: string; articles: number; favorites: number; read: number }[];
  tags: { name: string; articles: number; favorites: number; notes: number; sources?: { articleId: string; articleTitle: string; noteId?: string }[] }[];
  recentNotes: { id: string; articleId: string; articleTitle: string; title: string; kind: NoteKind; completed: boolean; updatedAt: string }[];
  feedback: { articleId: string; articleTitle: string; feedback: ReadingFeedback }[];
  review: { id: string; title: string; status: string; updatedAt: string }[];
  createdAt: string;
}

export interface ProfileInterest { name: string; reason: string; sourceKind: string; sourceId: string }
export interface ReaderInsight {
  id: string;
  markdown: string;
  interests: ProfileInterest[];
  profile: ReaderProfile;
  modelName: string;
  createdAt: string;
}
export interface ReaderInsightItem { id: string; modelName: string; createdAt: string }

export interface Topic {
  id: string;
  title: string;
  goal: string;
  description: string;
  archived: boolean;
  revision: number;
  createdAt: string;
  updatedAt: string;
}
export interface TopicItem extends Topic { articles: number; notes: number; questions: number; actions: number; verified: number }
export interface TopicWorkspace extends TopicItem { articleIds: string[]; noteIds: string[] }
export interface TopicMaterial { articleId: string; contentHash: string; title: string }
export interface NoveltyPrior extends TopicMaterial { basis: string }
export interface NoveltyFinding {
  kind: "addition" | "overlap" | "difference" | "uncertain";
  title: string;
  explanation: string;
  targetReferences: SourceReference[];
  priorReferences: SourceReference[];
}
export interface TopicReport {
  id: string;
  topicId: string;
  kind: "qa" | "novelty";
  articleId: string;
  question: string;
  markdown: string;
  references: SourceReference[];
  findings: NoveltyFinding[];
  topic: Topic;
  readingContext: ReadingContext;
  materials: TopicMaterial[];
  notes: { id: string; articleId: string; title: string; markdown: string; kind: NoteKind; completed: boolean; revision: number }[];
  priors: NoveltyPrior[];
  eligiblePriors: number;
  contextReportIds: string[];
  sourceBlocks: number;
  totalBlocks: number;
  modelName: string;
  createdAt: string;
}
export interface TopicReportItem { id: string; topicId: string; kind: "qa" | "novelty"; articleId: string; question: string; createdAt: string }
export interface PracticeRun {
  id: string;
  noteId: string;
  noteTitle: string;
  articleId: string;
  contentHash: string;
  title: string;
  status: "draft" | "running" | "verified" | "failed";
  environment: string;
  steps: string;
  expected: string;
  actual: string;
  evidence: string;
  conclusion: string;
  confirmed: boolean;
  verifiedAt: string;
  revision: number;
  createdAt: string;
  updatedAt: string;
}

/** 把后端或运行时抛出的错误统一转成可展示文本，避免 Error: 前缀。 */
export function errorMessage(error: unknown): string {
  return error instanceof Error ? error.message : String(error);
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
  startChat: (taskID: string, request: ChatRequest) => call<Task>("Library.StartChat", taskID, request),
  clearChat: (articleID: string) => call<void>("Library.ClearChat", articleID),
  chatMemories: (articleID: string) => call<ChatMemory[]>("Library.ChatMemories", articleID),
  saveChatMemory: (memory: ChatMemory) => call<ChatMemory>("Library.SaveChatMemory", memory),
  deleteChatMemory: (articleID: string, memoryID: string) => call<void>("Library.DeleteChatMemory", articleID, memoryID),
  readingNotes: (query: NoteQuery) => call<NotePage>("Library.ReadingNotes", query),
  readingNote: (id: string) => call<ReadingNote>("Library.ReadingNote", id),
  noteTags: (articleID: string) => call<NoteTag[]>("Library.NoteTags", articleID),
  saveReadingNote: (note: ReadingNote) => call<ReadingNote>("Library.SaveReadingNote", note),
  deleteReadingNote: (id: string, revision: number) => call<void>("Library.DeleteReadingNote", id, revision),
  copyReadingNote: (id: string) => call<void>("Library.CopyReadingNote", id),
  exportReadingNote: (id: string) => call<string>("Library.ExportReadingNote", id),
  readingState: (articleID: string) => call<ReadingState>("Library.ReadingState", articleID),
  setReadingState: (articleID: string, status: ReadingState["status"]) => call<ReadingState>("Library.SetReadingState", articleID, status),
  readerProfile: () => call<ReaderProfile>("Library.ReaderProfile"),
  readerInsights: () => call<ReaderInsightItem[]>("Library.ReaderInsights"),
  readerInsight: (id: string) => call<ReaderInsight>("Library.ReaderInsight", id),
  startReaderInsight: (taskID: string) => call<Task>("Library.StartReaderInsight", taskID),
  topics: () => call<TopicItem[]>("Library.Topics"),
  topicWorkspace: (id: string) => call<TopicWorkspace>("Library.TopicWorkspace", id),
  saveTopic: (topic: Topic) => call<Topic>("Library.SaveTopic", topic),
  deleteTopic: (id: string, revision: number) => call<void>("Library.DeleteTopic", id, revision),
  setTopicArticles: (id: string, revision: number, ids: string[]) => call<Topic>("Library.SetTopicArticles", id, revision, ids),
  setTopicNotes: (id: string, revision: number, ids: string[]) => call<Topic>("Library.SetTopicNotes", id, revision, ids),
  saveTopicNote: (id: string, note: ReadingNote) => call<ReadingNote>("Library.SaveTopicNote", id, note),
  topicNoteTags: (id: string) => call<NoteTag[]>("Library.TopicNoteTags", id),
  topicReports: (id: string) => call<TopicReportItem[]>("Library.TopicReports", id),
  topicReport: (id: string) => call<TopicReport>("Library.TopicReport", id),
  startTopicQuestion: (taskID: string, topicID: string, question: string) => call<Task>("Library.StartTopicQuestion", taskID, topicID, question),
  startNovelty: (taskID: string, topicID: string, articleID: string) => call<Task>("Library.StartNovelty", taskID, topicID, articleID),
  practiceRuns: (noteID: string) => call<PracticeRun[]>("Library.PracticeRuns", noteID),
  savePracticeRun: (run: PracticeRun) => call<PracticeRun>("Library.SavePracticeRun", run),
  deletePracticeRun: (id: string, revision: number) => call<void>("Library.DeletePracticeRun", id, revision),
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
