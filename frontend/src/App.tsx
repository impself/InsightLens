import { useEffect, useRef, useState } from "react";
import type { FormEvent } from "react";
import {
  ArrowDownToLine,
  ArrowLeft,
  ArrowUpRight,
  BookOpen,
  Bookmark,
  BookmarkCheck,
  BrainCircuit,
  Check,
  ChevronDown,
  ChevronRight,
  Copy,
  FileText,
  FilePenLine,
  FolderOpen,
  Image,
  House,
  Link,
  LoaderCircle,
  Maximize2,
  Minimize2,
  MessageCircle,
  Plus,
  Quote,
  RefreshCw,
  Search,
  Settings2,
  ShieldCheck,
  Sparkles,
  Trash2,
  UserRound,
  X,
} from "lucide-react";
import Markdown, { defaultUrlTransform } from "react-markdown";
import remarkGfm from "remark-gfm";
import { errorMessage, Library } from "./library";
import type { Analysis, Article, Category, ChatSelection, ChatTurn, Configuration, Entry, HistoryItem, PracticeRun, ReadingNote, ReadingPreferences } from "./library";
import { SelectionAction } from "./SelectionAction";
import { NotesWorkspace } from "./NotesWorkspace";
import type { NoteSeed } from "./NotesWorkspace";
import { ReaderProfile } from "./ReaderProfile";
import { ArticleNotesPane } from "./ArticleNotesPane";
import { TopicsPage } from "./TopicsPage";
import { TaskList } from "./TaskList";
import { LibraryHome } from "./LibraryHome";
import { taskFinished, useTasks } from "./useTasks";
import { collectionItems, collectionLabels, createArticleFilters } from "./articleFilters";
import type { LibraryCollection } from "./articleFilters";
import { ReadingSettings } from "./ReadingSettings";
import { ReadingFeedback } from "./ReadingFeedback";
import { ReadingAssessment } from "./ReadingAssessment";
import { ResearchWorkspace } from "./ResearchWorkspace";
import { ArticleAssistant } from "./ArticleAssistant";
import { MultiArticleAssistant } from "./MultiArticleAssistant";

type ReaderTab = "analysis" | "original";
type WorkspaceView = "home" | "reader" | "import" | "research" | "notes" | "profile" | "topics";
const workspaceLabels: Record<WorkspaceView, string> = { home: "首页", reader: "文章阅读", import: "导入文章", research: "资料检索与比较", notes: "阅读笔记", profile: "个人画像", topics: "专题工作台" };

const libraryCollections: LibraryCollection[] = ["all", "favorites", "unanalyzed", "unclassified"];
const collectionIcons = { all: House, favorites: Bookmark, unanalyzed: Sparkles, unclassified: FileText };

const dateFormatter = new Intl.DateTimeFormat("zh-CN", { month: "2-digit", day: "2-digit" });

/** 解析 RFC3339 时间并格式化为 MM-DD，解析失败时原样返回 */
function formatDate(value: string) {
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? value : dateFormatter.format(date);
}

/** 取最新一次分析（后端保证 analyses 按时间倒序） */
function newestAnalysis(entry: Entry | null): Analysis | null {
  if (!entry?.analyses?.length) return null;
  return entry.analyses[0];
}

/** read / skim / skip → 精读 / 略读 / 跳过 */
function verdictLabel(verdict: string): string {
  const labels: Record<string, string> = {
    read: "精读",
    skim: "略读",
    skip: "跳过",
  };
  return labels[verdict] ?? verdict;
}

/** verdict 对应的样式类名 */
function verdictClass(verdict: string): string {
  const label = verdictLabel(verdict);
  return label === "精读" ? "deep" : label === "略读" ? "skim" : "skip";
}

/**
 * 渲染 Markdown 正文或分析报告。
 * insightlens-image:<id> 占位符映射回内嵌图片；#blockId 链接渲染成引用跳转按钮；
 * 未保存的图片显示占位提示，外部链接一律新窗口打开。
 */
function ArticleMarkdown({
  content,
  article,
  onReference,
}: {
  content: string;
  article: Article;
  onReference: (blockId: string) => void;
}) {
  const images = new Map((article.images ?? []).map((image) => [image.id, image]));

  return (
    <div className="markdown-content">
      <Markdown
        remarkPlugins={[remarkGfm]}
        skipHtml
        urlTransform={(url) => {
          if (url.startsWith("insightlens-image:")) {
            return images.get(url.slice("insightlens-image:".length))?.dataUrl ?? "";
          }
          return defaultUrlTransform(url);
        }}
        components={{
          a: ({ href, children }) => {
            if (href?.startsWith("#")) {
              return (
                <button className="inline-reference" onClick={() => onReference(decodeURIComponent(href.slice(1)))}>
                  <Quote size={12} aria-hidden="true" />{children}
                </button>
              );
            }
            return <a href={href} target="_blank" rel="noreferrer">{children}<ArrowUpRight size={12} aria-hidden="true" /></a>;
          },
          img: ({ src, alt }) => src && article.images?.some((image) => image.dataUrl === src)
            ? <img src={src} alt={alt ?? "文章图片"} loading="lazy" />
            : <span className="image-unavailable">图片未保存在本地</span>,
          table: ({ children }) => <div className="table-scroll"><table>{children}</table></div>,
        }}
      >
        {content}
      </Markdown>
    </div>
  );
}

/** 设置入口与配置窗口；原生 dialog 负责键盘焦点与 Escape 关闭。 */
function ModelConfiguration({
  configuration,
  onRefresh,
  refreshing,
  error,
  preferences,
  onPreferencesSaved,
}: {
  configuration: Configuration | null;
  onRefresh: () => void;
  refreshing: boolean;
  error: string;
  preferences: ReadingPreferences;
  onPreferencesSaved: (preferences: ReadingPreferences) => void;
}) {
  const dialogRef = useRef<HTMLDialogElement>(null);

  return (
    <>
      <button className="settings-button" data-testid="open-settings" aria-haspopup="dialog" aria-controls="settings-dialog" onClick={() => dialogRef.current?.showModal()}>
        <Settings2 size={17} aria-hidden="true" />设置
      </button>
      <dialog ref={dialogRef} id="settings-dialog" className="settings-dialog" data-testid="settings-dialog" aria-labelledby="settings-heading" aria-describedby="settings-description">
        <header className="settings-header">
          <div><h2 id="settings-heading">设置</h2><p id="settings-description">阅读目标、模型与存储</p></div>
          <button className="icon-button" data-testid="close-settings" aria-label="关闭设置" onClick={() => dialogRef.current?.close()}><X size={18} aria-hidden="true" /></button>
        </header>
        <div className="configuration-body">
          <div className="configuration-row"><span>模型</span><strong>{configuration?.modelName || "尚未设置"}</strong></div>
          <div className="configuration-row"><span>服务地址</span><code>{configuration?.baseUrl || "尚未设置"}</code></div>
          <div className="configuration-row"><span>图片分析上限</span><strong>{configuration ? `${configuration.maxImages} 张 / 篇` : "读取中"}</strong></div>
          <div className="configuration-row"><span>同时执行上限</span><strong>{configuration ? `导入 ${configuration.maxConcurrentImports} 篇 / 分析 ${configuration.maxConcurrentAnalyses} 篇` : "读取中"}</strong></div>
          <div className="configuration-row"><span>助手输入容量</span><strong>{configuration ? `${configuration.chatContextCharacters.toLocaleString()} 个字符` : "读取中"}</strong></div>
          <div className="configuration-row"><span>助手输出上限</span><strong>{configuration ? `${configuration.chatMaxOutputTokens.toLocaleString()} token` : "读取中"}</strong></div>
          <div className="configuration-row"><span>本地资料目录</span><code>{configuration?.dataDir || "读取中"}</code></div>
          {configuration && !configuration.ready && <p className="configuration-help">请在 .env 中填写：<code>{configuration.missing.join("、")}</code></p>}
          {error && <p className="error-message" role="alert" data-testid="configuration-error">{error}</p>}
          <button className="text-button" onClick={onRefresh} disabled={refreshing} data-testid="refresh-configuration">
            <RefreshCw size={13} className={refreshing ? "spinning" : ""} aria-hidden="true" />重新读取配置
          </button>
        </div>
        <ReadingSettings preferences={preferences} onSaved={onPreferencesSaved} />
      </dialog>
    </>
  );
}

export default function App() {
  const [configuration, setConfiguration] = useState<Configuration | null>(null);
  const [history, setHistory] = useState<HistoryItem[]>([]);
  const [categories, setCategories] = useState<Category[]>([]);
  const [query, setQuery] = useState("");
  const [entry, setEntry] = useState<Entry | null>(null);
  const [selectedAnalysisID, setSelectedAnalysisID] = useState("");
  const [workspaceView, setWorkspaceView] = useState<WorkspaceView>("home");
  const [articleFilters, setArticleFilters] = useState(createArticleFilters);
  const [readerFocused, setReaderFocused] = useState(false);
  const [assistantOpen, setAssistantOpen] = useState(false);
  const [notesOpen, setNotesOpen] = useState(false);
  const [multiAgentOpen, setMultiAgentOpen] = useState(false);
  const notesToggleRef = useRef<HTMLButtonElement>(null);
  const noteDraftCache = useRef(new Map<string, ReadingNote>());
  const practiceDraftCache = useRef(new Map<string, PracticeRun>());
  const [topicID, setTopicID] = useState("");
  const [topicReportID, setTopicReportID] = useState("");
  const [noteSeed, setNoteSeed] = useState<{ articleID: string; seed: NoteSeed }>();
  const [notebookNoteID, setNotebookNoteID] = useState("");
  const [personalRevision, setPersonalRevision] = useState(0);
  const [profileInsightID, setProfileInsightID] = useState("");
  const [assistantSelection, setAssistantSelection] = useState<{ articleID: string; selection: ChatSelection }>();
  const assistantToggleRef = useRef<HTMLButtonElement>(null);
  const [readingSize, setReadingSize] = useState("standard");
  const [readingPreferences, setReadingPreferences] = useState<ReadingPreferences>({ project: "", goal: "", focus: "", knowledge: "" });
  const [selectedArticleIDs, setSelectedArticleIDs] = useState<string[]>([]);
  const [researchTaskID, setResearchTaskID] = useState("");
  const [researchReportID, setResearchReportID] = useState("");
  const readerOrigin = useRef<"home" | "research" | "notes" | "profile" | "topics">("home");
  const synchronizedResults = useRef(new Set<string>());
  const [url, setURL] = useState("");
  // 是否连同图片一起交给模型分析；默认关闭，纯文本分析更快
  const [includeImages, setIncludeImages] = useState(false);
  const [tab, setTab] = useState<ReaderTab>("analysis");
  const [appError, setAppError] = useState("");
  const [actionError, setActionError] = useState("");
  const [configurationError, setConfigurationError] = useState("");
  const [loading, setLoading] = useState(true);
  const [opening, setOpening] = useState(false);
  const [deleting, setDeleting] = useState(false);
  const [favoriting, setFavoriting] = useState(false);
  const [categorizing, setCategorizing] = useState(false);
  const [refreshing, setRefreshing] = useState(false);
  const [copied, setCopied] = useState(false);
  const [deleteConfirm, setDeleteConfirm] = useState(false);
  const [selectedBlock, setSelectedBlock] = useState<string | null>(null);
  const [mobileHistory, setMobileHistory] = useState(false);
  const inputRef = useRef<HTMLInputElement>(null);
  const librarySearchRef = useRef<HTMLInputElement>(null);
  const requestLibrarySearch = useRef(false);
  const requestImportFocus = useRef(false);
  const libraryScroll = useRef(0);
  const reasoningRef = useRef<HTMLDivElement>(null);
  const followReasoning = useRef(true);
  const copyTimer = useRef<ReturnType<typeof setTimeout> | null>(null);
  const selection = useRef({ articleID: "", taskID: "" });
  const viewVersion = useRef(0);
  const entryRequest = useRef(0);
  const historyRequest = useRef(0);
  const mounted = useRef(true);
  const synchronizedTasks = useRef(new Set<string>());
  const background = useTasks(setAppError);
  const analysis = entry?.analyses.find((item) => item.id === selectedAnalysisID) ?? newestAnalysis(entry);
  const articleTasks = background.tasks.filter((task) => task.kind !== "chat" && !task.topicId && task.articleId && task.articleId === entry?.article.id);
  const chatBusy = background.tasks.some((task) => task.kind === "chat" && task.articleId === entry?.article.id && !taskFinished(task));
  const relevantTasks = workspaceView === "research" ? background.tasks.filter((task) => task.id === researchTaskID) : articleTasks;
  const currentTask = relevantTasks.find((task) => !taskFinished(task)) ?? relevantTasks.at(-1);
  const busy = currentTask !== undefined && !taskFinished(currentTask);
  const reasoning = busy ? currentTask.reasoning : "";
  const interactionLocked = opening || deleting || loading || favoriting || categorizing;
  const activeArticleIDs = new Set(background.tasks.filter((task) => task.kind !== "chat" && !task.topicId && !taskFinished(task)).map((task) => task.articleId));
  const categoryLabels = new Map(categories.map((category) => [category.id, category.label]));
  const visibleHistory = history.filter((item) => `${item.title} ${item.author} ${item.reason} ${categoryLabels.get(item.classification.category) ?? ""} ${item.classification.tags.join(" ")}`.toLocaleLowerCase().includes(query.toLocaleLowerCase()));
  const ImportHeading = workspaceView === "import" ? "h1" : "h2";
  const showImport = workspaceView === "home" || workspaceView === "import";
  const completedResearch = background.tasks.filter((task) => task.resultId && taskFinished(task)).map((task) => task.id).join(":");

  useEffect(() => {
    for (const task of background.tasks) {
      if (task.stage !== "completed" || !task.resultId || synchronizedResults.current.has(task.id)) continue;
      synchronizedResults.current.add(task.id);
      if (task.id === researchTaskID) setResearchReportID(task.resultId);
    }
  }, [background.tasks, researchTaskID]);

  // 切换阅读页面后保留筛选条件，快捷键在页面完成渲染后聚焦搜索。
  useEffect(() => {
    const frame = requestAnimationFrame(() => {
      if (workspaceView === "home") {
        if (requestLibrarySearch.current) librarySearchRef.current?.focus();
        else window.scrollTo(0, libraryScroll.current);
        requestLibrarySearch.current = false;
      }
      if (workspaceView === "import" && requestImportFocus.current) {
        inputRef.current?.focus();
        requestImportFocus.current = false;
      }
    });
    return () => cancelAnimationFrame(frame);
  }, [workspaceView]);

  useEffect(() => {
    function handleKeyDown(event: KeyboardEvent) {
      if (document.querySelector("dialog[open]")) return;
      if (event.key === "Escape") {
        if (notesOpen) {
          event.preventDefault();
          closeNotes();
          return;
        }
        if (assistantOpen) {
          event.preventDefault();
          closeAssistant();
          return;
        }
        if (multiAgentOpen) {
          event.preventDefault();
          setMultiAgentOpen(false);
          return;
        }
        setReaderFocused(false);
      }
      if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === "k") {
        event.preventDefault();
        if (interactionLocked) return;
        if (workspaceView === "home") librarySearchRef.current?.focus();
        else {
          requestLibrarySearch.current = true;
          goHome();
        }
      }
    }
    window.addEventListener("keydown", handleKeyDown);
    return () => window.removeEventListener("keydown", handleKeyDown);
  }, [interactionLocked, workspaceView, assistantOpen, notesOpen]);

  // 启动时读取资料；后台任务由 useTasks 独立订阅。
  useEffect(() => {
    mounted.current = true;
    if (!Library.isAvailable()) {
      setAppError("请通过 InsightLens 桌面应用打开阅读馆，当前页面尚未连接本地服务。");
      setLoading(false);
      return;
    }
    let active = true;
    async function load() {
      try {
        const historyVersion = ++historyRequest.current;
        const [settings, items, options, preferences] = await Promise.all([Library.configuration(), Library.list(""), Library.categories(), Library.readingPreferences()]);
        if (!active) return;
        setConfiguration(settings);
        setCategories(options);
        setReadingPreferences(preferences);
        if (historyVersion === historyRequest.current) setHistory(items ?? []);
      } catch (error) {
        if (active) setAppError(errorMessage(error));
      } finally {
        if (active) setLoading(false);
      }
    }
    void load();
    return () => {
      active = false;
      mounted.current = false;
      if (copyTimer.current) clearTimeout(copyTimer.current);
    };
  }, []);

  // 原文保存或任务结束时更新资料；结果只有在仍选中对应文章时才更新阅读区域。
  useEffect(() => {
    if (opening || favoriting || categorizing) return;
    for (const task of background.tasks) {
      if (!task.articleId || task.kind === "chat" || task.topicId) continue;
      const revision = `${task.id}:${taskFinished(task) ? task.stage : "saved"}`;
      if (synchronizedTasks.current.has(revision)) continue;
      synchronizedTasks.current.add(revision);
      void (async () => {
        await refreshHistory();
        if (selection.current.taskID !== task.id && selection.current.articleID !== task.articleId) return;
        const view = viewVersion.current;
        const request = ++entryRequest.current;
        const saved = await Library.get(task.articleId);
        if (!mounted.current || view !== viewVersion.current || request !== entryRequest.current) return;
        const requested = selection.current.taskID === task.id;
        if (!requested && selection.current.articleID !== task.articleId) return;
        const changedArticle = selection.current.articleID !== saved.article.id;
        selection.current.articleID = saved.article.id;
        setEntry(saved);
        setWorkspaceView("reader");
        if (requested && task.stage === "completed" && saved.analyses?.length) { setTab("analysis"); setSelectedAnalysisID(""); }
        else if (requested && changedArticle) setTab("original");
      })().catch((error: unknown) => {
        if (mounted.current) setAppError(errorMessage(error));
      });
    }
  }, [background.tasks, opening, favoriting, categorizing]);

  useEffect(() => {
    followReasoning.current = true;
  }, [currentTask?.id]);

  // 用户在底部时跟随增量，向上阅读期间保留当前位置。
  useEffect(() => {
    const element = reasoningRef.current;
    if (element && followReasoning.current) element.scrollTop = element.scrollHeight;
  }, [reasoning, currentTask?.id]);

  // 切到原文页签时滚动到被引用片段，尊重系统「减少动效」设置
  useEffect(() => {
    if (tab !== "original" || !selectedBlock) return;
    const frame = requestAnimationFrame(() => {
      const behavior = matchMedia("(prefers-reduced-motion: reduce)").matches ? "instant" : "smooth";
      document.getElementById(`source-${selectedBlock}`)?.scrollIntoView({ behavior, block: "center" });
    });
    return () => cancelAnimationFrame(frame);
  }, [tab, selectedBlock]);

  async function refreshHistory() {
    const request = ++historyRequest.current;
    const items = await Library.list("");
    if (mounted.current && request === historyRequest.current) setHistory(items ?? []);
  }

  async function refreshConfiguration() {
    setRefreshing(true);
    setConfigurationError("");
    try {
      const settings = await Library.configuration();
      setConfiguration(settings);
    } catch (error) {
      setConfigurationError(errorMessage(error));
    } finally {
      setRefreshing(false);
    }
  }

  /** 提交后台导入任务（支持一次粘贴单条或多条空格/换行分隔的链接）；其余任务继续运行。 */
  function importArticle(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!url.trim() || interactionLocked) return;
    const urls = url.trim().split(/[\s,，;；]+/).map((item) => item.trim()).filter(Boolean);
    if (urls.length === 0) return;
    setActionError("");
    setDeleteConfirm(false);
    setSelectedBlock(null);
    viewVersion.current++;
    if (urls.length === 1) {
      selection.current = { articleID: "", taskID: background.submitImport(urls[0], includeImages) };
      setEntry(null);
      setWorkspaceView("import");
    } else {
      for (const itemURL of urls) {
        background.submitImport(itemURL, includeImages);
      }
      selection.current = { articleID: "", taskID: "" };
    }
    setURL("");
    setMobileHistory(false);
    setQuery("");
    setCopied(false);
  }

  /** 当前文章拥有独立分析任务，其他文章可以继续导入和阅读。 */
  function analyzeArticle() {
    if (!entry || interactionLocked || busy) return;
    setActionError("");
    selection.current.taskID = background.submitAnalysis(entry.article, includeImages);
  }

  /** 打开历史文章：有分析先看分析页，否则停留在原文 */
  async function openEntry(id: string, blockID?: string) {
    if (interactionLocked) return;
    if (workspaceView === "home") libraryScroll.current = window.scrollY;
    if (workspaceView !== "reader") readerOrigin.current = workspaceView === "research" || workspaceView === "notes" || workspaceView === "profile" || workspaceView === "topics" ? workspaceView : "home";
    setReaderFocused(false);
    const view = ++viewVersion.current;
    const request = ++entryRequest.current;
    selection.current = { articleID: id, taskID: "" };
    setOpening(true);
    setActionError("");
    setCopied(false);
    setSelectedBlock(null);
    setDeleteConfirm(false);
    try {
      const saved = await Library.get(id);
      if (view !== viewVersion.current || request !== entryRequest.current) return;
      setEntry(saved);
      setWorkspaceView("reader");
      setSelectedAnalysisID("");
      setTab(blockID || !saved.analyses?.length ? "original" : "analysis");
      setSelectedBlock(blockID ?? null);
      setMobileHistory(false);
    } catch (error) {
      setActionError(errorMessage(error));
    } finally {
      setOpening(false);
    }
  }

  async function cancelTask(taskID: string) {
    try {
      await background.cancel(taskID);
    } catch (error) {
      setActionError(errorMessage(error));
    }
  }

  async function setFavorite(id: string, favorited: boolean) {
    if (interactionLocked) return;
    setFavoriting(true);
    setActionError("");
    // 收藏保存完成前，已经发出的文章读取结果不再更新当前文章。
    entryRequest.current++;
    try {
      await Library.setFavorite(id, favorited);
      if (selection.current.articleID === id) {
        const request = ++entryRequest.current;
        const saved = await Library.get(id);
        if (mounted.current && request === entryRequest.current && selection.current.articleID === id) setEntry(saved);
      }
      await refreshHistory();
    } catch (error) {
      setActionError(errorMessage(error));
    } finally {
      setFavoriting(false);
    }
  }

  function classifyArticles(ids: string[]) {
    if (interactionLocked) return;
    setActionError("");
    for (const id of ids) {
      const item = history.find((article) => article.id === id);
      if (item && !activeArticleIDs.has(id)) background.submitClassification(item);
    }
  }

  async function setCategory(id: string, category: string) {
    if (interactionLocked || activeArticleIDs.has(id)) return;
    setCategorizing(true);
    setActionError("");
    entryRequest.current++;
    try {
      await Library.setCategory(id, category);
      if (selection.current.articleID === id) {
        const request = ++entryRequest.current;
        const saved = await Library.get(id);
        if (mounted.current && request === entryRequest.current && selection.current.articleID === id) setEntry(saved);
      }
      await refreshHistory();
    } catch (error) {
      setActionError(errorMessage(error));
    } finally {
      setCategorizing(false);
    }
  }

  async function copyMarkdown() {
    if (!entry || !analysis) return;
    try {
      await Library.copyAnalysisMarkdown(entry.article.id, analysis.id);
      setCopied(true);
      if (copyTimer.current) clearTimeout(copyTimer.current);
      // 「已复制」状态短暂停留后自动复位
      copyTimer.current = setTimeout(() => setCopied(false), 2200);
    } catch (error) {
      setActionError(errorMessage(error));
    }
  }

  async function openSource() {
    if (!entry) return;
    try {
      await Library.openSource(entry.article.id);
    } catch (error) {
      setActionError(errorMessage(error));
    }
  }

  async function deleteEntry() {
    if (!entry || interactionLocked || busy || chatBusy) return;
    setDeleting(true);
    try {
      await Library.delete(entry.article.id);
      setSelectedArticleIDs((ids) => ids.filter((id) => id !== entry.article.id));
      setEntry(null);
      setWorkspaceView("home");
      selection.current = { articleID: "", taskID: "" };
      viewVersion.current++;
      setDeleteConfirm(false);
      await refreshHistory();
    } catch (error) {
      setActionError(errorMessage(error));
    } finally {
      setDeleting(false);
    }
  }

  function newArticle() {
    if (interactionLocked) return;
    viewVersion.current++;
    selection.current = { articleID: "", taskID: "" };
    setEntry(null);
    setWorkspaceView("import");
    setActionError("");
    setCopied(false);
    setDeleteConfirm(false);
    setURL("");
    setMobileHistory(false);
    setReaderFocused(false);
    requestImportFocus.current = true;
    inputRef.current?.focus();
  }

  function goHome() {
    if (interactionLocked) return;
    viewVersion.current++;
    entryRequest.current++;
    selection.current = { articleID: "", taskID: "" };
    setEntry(null);
    setWorkspaceView("home");
    setActionError("");
    setCopied(false);
    setSelectedBlock(null);
    setDeleteConfirm(false);
    setMobileHistory(false);
    setReaderFocused(false);
  }

  function openCollection(collection: LibraryCollection) {
    if (interactionLocked) return;
    libraryScroll.current = 0;
    goHome();
    setArticleFilters((current) => ({ ...current, collection }));
  }

  function openResearch(id = "") {
    if (interactionLocked) return;
    goHome();
    setWorkspaceView("research");
    if (id) { setResearchReportID(id); setResearchTaskID(""); }
    window.scrollTo(0, 0);
  }

  function startResearch(question: string, ids: string[]) {
    setResearchReportID("");
    const id = background.submitResearch(question, ids);
    setResearchTaskID(id);
    return id;
  }

  function openMultiAgent(quickPrompt?: string) {
    setMultiAgentOpen(true);
    if (quickPrompt && configuration?.ready) {
      const validSelected = selectedArticleIDs.filter((id) => history.some((item) => item.id === id));
      if (validSelected.length >= 2) {
        startResearch(quickPrompt, validSelected.slice(0, 12));
      }
    }
  }

  function batchGenerateCards(ids: string[]) {
    if (interactionLocked) return;
    setActionError("");
    for (const id of ids) {
      const item = history.find((article) => article.id === id);
      if (item && !activeArticleIDs.has(id)) {
        background.submitReadingCard({
          id: item.id,
          title: item.title,
          author: item.author,
          sourceUrl: item.sourceUrl,
          publishedAt: "",
          markdown: "",
          blocks: [],
          images: [],
          contentHash: "",
          createdAt: item.createdAt,
        }, includeImages);
      }
    }
  }

  function newResearch() {
    setResearchReportID("");
    setResearchTaskID("");
    openResearch();
  }

  function returnFromReader() {
    if (readerOrigin.current === "research") openResearch();
    else if (readerOrigin.current === "notes") openNotebook(notebookNoteID);
    else if (readerOrigin.current === "profile") openPersonalProfile(profileInsightID);
    else if (readerOrigin.current === "topics") openTopics(topicID, topicReportID);
    else goHome();
  }

  function openNotebook(noteID = "") {
    if (interactionLocked) return;
    goHome();
    setNotebookNoteID(noteID);
    setWorkspaceView("notes");
    window.scrollTo(0, 0);
  }

  function openPersonalProfile(insightID = "") {
    if (interactionLocked) return;
    goHome();
    setProfileInsightID(insightID);
    setWorkspaceView("profile");
    window.scrollTo(0, 0);
  }

  function openTaskResult(id: string) {
    const task = background.tasks.find((task) => task.id === id);
    if (task?.kind === "profile") openPersonalProfile(task.resultId);
    else if (task?.topicId) openTopics(task.topicId, task.resultId);
    else openResearch(id);
  }

  function openTopics(id = "", reportID = "") {
    if (interactionLocked) return;
    goHome();
    setTopicID(id); setTopicReportID(reportID);
    setWorkspaceView("topics");
    window.scrollTo(0, 0);
  }

  function showNotes(seed?: Omit<NoteSeed, "id">) {
    if (!entry) return;
    if (seed) setNoteSeed({ articleID: entry.article.id, seed: { ...seed, id: crypto.randomUUID() } });
    setAssistantOpen(false);
    setNotesOpen(true);
  }

  function closeNotes() {
    setNotesOpen(false);
    requestAnimationFrame(() => notesToggleRef.current?.focus());
  }

  function personalChanged() { setPersonalRevision((revision) => revision + 1); }

  async function pasteArticleURL() {
    try {
      setURL(await Library.clipboardURL());
      setActionError("");
      inputRef.current?.focus();
    } catch (error) {
      setActionError(errorMessage(error));
    }
  }

  function generateReadingCard() {
    if (!entry || interactionLocked || busy) return;
    setActionError("");
    selection.current.taskID = background.submitReadingCard(entry.article, includeImages);
  }

  function closeAssistant() {
    setAssistantOpen(false);
    requestAnimationFrame(() => assistantToggleRef.current?.focus());
  }

  /** 点击报告引用：切到原文页签并高亮对应片段 */
  function viewReference(blockId: string) {
    selection.current.taskID = "";
    if (tab === "original" && selectedBlock === blockId) {
      const behavior = matchMedia("(prefers-reduced-motion: reduce)").matches ? "instant" : "smooth";
      document.getElementById(`source-${blockId}`)?.scrollIntoView({ behavior, block: "center" });
    }
    setSelectedBlock(blockId);
    setTab("original");
  }

  function selectTab(value: ReaderTab) {
    selection.current.taskID = "";
    setTab(value);
  }

  const rightPanelVisible = workspaceView === "reader" ? (assistantOpen || notesOpen) : multiAgentOpen;

  return (
    <div className={`app-shell ${mobileHistory ? "history-visible" : ""} ${readerFocused && workspaceView === "reader" ? "reader-focused" : ""} ${rightPanelVisible ? "assistant-visible" : ""}`}>
      <aside className="sidebar" aria-label="阅读历史">
        <div className="brand"><span className="brand-mark"><BookOpen size={20} strokeWidth={1.7} /></span><div><strong>InsightLens</strong><span>个人智能阅读馆</span></div></div>
        <nav className="library-navigation" aria-label="阅读馆导航">
          {libraryCollections.map((collection) => {
            const Icon = collectionIcons[collection];
            const selected = workspaceView === "home" && articleFilters.collection === collection;
            return <button key={collection} className={`home-navigation ${selected ? "selected" : ""}`} data-testid={collection === "all" ? "home-navigation" : `navigate-${collection}`} onClick={() => openCollection(collection)} disabled={interactionLocked} aria-current={selected ? "page" : undefined}><Icon size={17} aria-hidden="true" />{collection === "all" ? "我的阅读馆" : collectionLabels[collection]}<span>{collectionItems(history, collection).length}</span></button>;
          })}
          <button className={`home-navigation ${workspaceView === "research" ? "selected" : ""}`} data-testid="research-navigation" onClick={() => openResearch()} disabled={interactionLocked}><Search size={17} />资料检索与比较</button>
          <button className={`home-navigation ${workspaceView === "notes" ? "selected" : ""}`} data-testid="notes-navigation" onClick={() => openNotebook()} disabled={interactionLocked}><FilePenLine size={17} />阅读笔记</button>
          <button className={`home-navigation ${workspaceView === "profile" ? "selected" : ""}`} data-testid="profile-navigation" onClick={() => openPersonalProfile()} disabled={interactionLocked}><UserRound size={17} />个人画像</button>
          <button className={`home-navigation ${workspaceView === "topics" ? "selected" : ""}`} data-testid="topics-navigation" onClick={() => openTopics()} disabled={interactionLocked}><FolderOpen size={17} />专题工作台</button>
        </nav>
        <button className="new-article-button" onClick={newArticle} disabled={interactionLocked}><Plus size={17} />导入文章<span>＋</span></button>
        <div className="history-heading"><span>阅读历史</span><span className="history-count">{history.length}</span></div>
        <label className="history-search"><Search size={15} aria-hidden="true" /><input data-testid="history-search" aria-label="搜索阅读历史" value={query} onChange={(event) => setQuery(event.target.value)} placeholder="搜索标题、作者或标签" />{query && <button aria-label="清除搜索" onClick={() => setQuery("")}><X size={13} /></button>}</label>
        <nav className="history-list" aria-label="已保存文章">
          {loading ? <p className="sidebar-empty"><LoaderCircle size={16} className="spinning" />正在读取本地资料</p> : visibleHistory.length ? visibleHistory.map((item) => (
            <button key={item.id} data-testid="article-item" className={`history-item ${entry?.article.id === item.id ? "selected" : ""}`} aria-current={entry?.article.id === item.id ? "page" : undefined} onClick={() => void openEntry(item.id)} disabled={interactionLocked}>
              <div className="history-item-top"><span>{item.author || "公众号文章"}</span><time>{formatDate(item.createdAt)}</time></div>
              <strong>{item.title}</strong>
              <div className="history-item-bottom">{item.readingVerdict ? <span className={`stamp ${verdictClass(item.readingVerdict)}`}>{verdictLabel(item.readingVerdict)}</span> : <span className="pending-label">等待分析</span>}<span>{item.imageCount} 张图片</span>{item.favorited && <span className="history-favorite" title="已收藏"><BookmarkCheck size={12} aria-label="已收藏" /></span>}<ChevronRight size={12} /></div>
            </button>
          )) : <div className="sidebar-empty" data-testid="empty-history"><FileText size={22} strokeWidth={1.4} /><p>{query ? "没有找到相关历史" : "还没有阅读记录"}</p><span>{query ? "试试文章标题或作者名称" : "导入的文章会保存在这里"}</span></div>}
        </nav>
        <div className="sidebar-footer">
          <ModelConfiguration configuration={configuration} refreshing={refreshing} error={configurationError} onRefresh={() => void refreshConfiguration()} preferences={readingPreferences} onPreferencesSaved={setReadingPreferences} />
          <div className="sidebar-storage"><span><ShieldCheck size={14} />资料保存在本机</span><span>{configuration?.appVersion || "0.1.0"}</span></div>
        </div>
      </aside>

      <main className="main-panel">
        <header className="topbar">
          <div className="topbar-location"><button className="history-toggle icon-button" onClick={() => setMobileHistory(!mobileHistory)} aria-label="显示阅读历史"><BookOpen size={17} /></button><button className="home-breadcrumb" data-testid="library-home-link" onClick={goHome} disabled={interactionLocked} aria-label="返回我的阅读馆">我的阅读馆</button><ChevronRight size={13} /><strong>{workspaceLabels[workspaceView]}</strong></div>
          <div className="topbar-right">
            {workspaceView !== "reader" && (
              <button
                type="button"
                className={`topbar-agent-toggle ${multiAgentOpen ? "active" : ""}`}
                data-testid="toggle-multi-agent"
                aria-expanded={multiAgentOpen}
                aria-controls="multi-article-assistant"
                onClick={() => setMultiAgentOpen((current) => !current)}
              >
                <Sparkles size={13} />
                <span>多文与专题 Agent{selectedArticleIDs.length > 0 ? ` (${selectedArticleIDs.length})` : ""}</span>
              </button>
            )}
            <span className={`model-status ${configuration?.ready ? "ready" : ""}`} data-testid="model-status"><i />{configuration?.ready ? configuration.modelName : loading ? "正在读取配置" : "AI 尚未配置"}</span>
          </div>
        </header>
        <div className="workspace">
          {(showImport || background.tasks.length > 0 || reasoning) && <section className={`import-section ${showImport ? "" : "reader-tasks"}`} aria-label={showImport ? "导入文章" : "后台处理"}>
            {showImport && <div className="import-entry">
            <div className="section-title"><ImportHeading id="import-heading">导入微信公众号文章</ImportHeading><span className="source-type"><Link size={13} />支持单篇或多条链接批量导入</span></div>
            <form className="import-form" onSubmit={(event) => void importArticle(event)}>
              <label className="url-input"><Link size={18} aria-hidden="true" /><input ref={inputRef} data-testid="article-url" aria-label="微信公众号文章链接" value={url} onChange={(event) => setURL(event.target.value)} placeholder="粘贴微信公众号文章链接（多条链接可用空格分格批量导入）" disabled={interactionLocked} autoComplete="off" spellCheck={false} /></label>
              <button className="primary-button" data-testid="import-article" type="submit" disabled={!url.trim() || interactionLocked}><ArrowDownToLine size={16} />{configuration?.ready ? "生成阅读卡" : "导入文章"}</button>
            </form>
            <div className="import-helper"><button type="button" className="text-button" data-testid="paste-article-url" onClick={() => void pasteArticleURL()} disabled={interactionLocked}><Copy size={13} />粘贴剪贴板链接</button><label className="image-toggle"><input type="checkbox" checked={includeImages} onChange={(event) => setIncludeImages(event.target.checked)} data-testid="include-images" /><span>同时分析图片</span></label></div>
            {readingPreferences.goal && <p className="current-reading-goal">{readingPreferences.goal}</p>}
            </div>}
            <TaskList tasks={background.tasks} onOpen={(id) => void openEntry(id)} onResult={openTaskResult} onCancel={(id) => void cancelTask(id)} onDismiss={background.dismiss} />
            {busy && reasoning && (
              <div className="reasoning-panel" data-testid="reasoning-panel" data-task-id={currentTask.id} role="status" aria-label="模型思考过程">
                <div className="reasoning-heading"><BrainCircuit size={13} aria-hidden="true" /><span>AI 思考过程</span><em>实时</em></div>
                <div
                  className="reasoning-stream"
                  ref={reasoningRef}
                  onScroll={(event) => {
                    const element = event.currentTarget;
                    followReasoning.current = element.scrollHeight - element.scrollTop - element.clientHeight <= 24;
                  }}
                >{reasoning}</div>
              </div>
            )}
          </section>}

          {appError && <div className="error-message" role="alert" data-testid="app-error">{appError}</div>}
          {actionError && <div className="error-message" role="alert"><span>{actionError}</span><button className="icon-button" aria-label="关闭操作错误" onClick={() => setActionError("")}><X size={14} /></button></div>}

          {workspaceView === "research" && <ResearchWorkspace
            history={history}
            selectedIDs={selectedArticleIDs.filter((id) => history.some((item) => item.id === id))}
            reportID={researchReportID}
            completedTasks={completedResearch}
            available={configuration?.ready ?? false}
            busy={busy}
            onStart={startResearch}
            onSelectReport={(id) => { setResearchReportID(id); setResearchTaskID(""); }}
            onOpenReference={(id, block) => void openEntry(id, block)}
            onBack={goHome}
          />}
          {workspaceView === "notes" && <NotesWorkspace history={history} initialNoteID={notebookNoteID} draftCache={noteDraftCache.current} practiceDraftCache={practiceDraftCache.current} onSelectNote={setNotebookNoteID} onSource={(id, block) => void openEntry(id, block)} onChanged={personalChanged} onBack={goHome} />}
          {workspaceView === "topics" && <TopicsPage key={topicID || "all-topics"} history={history} selectedID={topicID} initialReportID={topicReportID} revision={personalRevision} tasks={background.tasks} available={configuration?.ready ?? false} draftCache={noteDraftCache.current} practiceDraftCache={practiceDraftCache.current} onSelected={(id) => { setTopicID(id); setTopicReportID(""); }} onReportSelected={setTopicReportID} onSource={(id, block) => void openEntry(id, block)} onChanged={personalChanged} onQuestion={background.submitTopicQuestion} onNovelty={background.submitNovelty} onCancel={background.cancel} onBack={goHome} />}
          {workspaceView === "profile" && <ReaderProfile categories={categories} revision={personalRevision} tasks={background.tasks} available={configuration?.ready ?? false} initialInsightID={profileInsightID} onGenerate={() => { background.submitReaderInsight(); }} onCancel={background.cancel} onPreferencesSaved={(preferences) => { setReadingPreferences(preferences); personalChanged(); }} onOpenArticle={(id) => void openEntry(id)} onOpenNote={openNotebook} onTopic={(category) => { openCollection(category ? "all" : "unclassified"); setArticleFilters((current) => ({ ...current, category })); }} onBack={goHome} />}
          {workspaceView === "home" && <LibraryHome
            history={history}
            categories={categories}
            loading={loading}
            disabled={interactionLocked}
            classificationAvailable={configuration?.ready ?? false}
            activeArticleIDs={activeArticleIDs}
            onClassify={classifyArticles}
            onOpen={(id) => void openEntry(id)}
            onFavorite={(id, favorited) => void setFavorite(id, favorited)}
            onImport={newArticle}
            filters={articleFilters}
            onFiltersChange={setArticleFilters}
            searchRef={librarySearchRef}
            selectedIDs={selectedArticleIDs}
            onSelectionChange={setSelectedArticleIDs}
            onResearch={newResearch}
            onOpenAgent={openMultiAgent}
            onBatchCard={batchGenerateCards}
            personalRevision={personalRevision}
            onOpenNotes={() => openNotebook()}
            onOpenProfile={() => openPersonalProfile()}
            onOpenTopics={() => openTopics()}
          />}
          {(workspaceView === "reader" || workspaceView === "import") && (entry ? (
            <article className="reader" aria-busy={opening} data-reading-size={readingSize}>
              <header className="article-header">
                <h1 data-testid="article-title">{entry.article.title}</h1>
                <div className="article-metadata"><span><FileText size={13} />已保存 {formatDate(entry.article.createdAt)}</span><i /><span>{entry.article.author || "作者未提供"}</span>{entry.article.publishedAt && <><i /> <span>{entry.article.publishedAt}</span></>}<i /><span><Image size={13} />{entry.article.images?.length ?? 0} 张图片</span><button className="text-button" data-testid="open-source" onClick={() => void openSource()}>打开原网页<ArrowUpRight size={13} /></button></div>
                <div className="article-classification">
                  <label>主题<select data-testid="article-category" aria-label="文章主题分类" value={entry.classification.category} disabled={interactionLocked || busy} onChange={(event) => void setCategory(entry.article.id, event.target.value)}><option value="" disabled>未分类</option>{categories.map((category) => <option key={category.id} value={category.id}>{category.label}</option>)}</select></label>
                  {entry.classification.tags.map((tag) => <span className="article-tag" key={tag}>#{tag}</span>)}
                  <button className="text-button" data-testid="classify-current-article" disabled={interactionLocked || busy || !configuration?.ready} onClick={() => classifyArticles([entry.article.id])}><Sparkles size={13} />{entry.classification.category ? "重新智能分类" : "智能分类"}</button>
                  {!analysis && <ReadingFeedback key={entry.article.id} articleID={entry.article.id} feedback={entry.feedback} onSaved={(feedback) => setEntry((current) => current?.article.id === entry.article.id ? { ...current, feedback } : current)} />}
                </div>
              </header>

              {analysis && <section className="reading-verdict" aria-label="阅读建议"><div className={`verdict-symbol ${verdictClass(analysis.readingVerdict)}`} aria-hidden="true">{verdictLabel(analysis.readingVerdict)}</div><div><div className="verdict-title"><span>阅读建议</span><strong>{verdictLabel(analysis.readingVerdict)}</strong><ReadingFeedback key={entry.article.id} articleID={entry.article.id} feedback={entry.feedback} onSaved={(feedback) => setEntry((current) => current?.article.id === entry.article.id ? { ...current, feedback } : current)} /></div><p>{analysis.reason}</p></div></section>}

              <div className="reader-chrome">
              <div className="reader-toolbar">
                <div className="reader-tabs" role="tablist" aria-label="阅读内容">
                  <button role="tab" data-testid="tab-analysis" aria-selected={tab === "analysis"} className={tab === "analysis" ? "active" : ""} onClick={() => selectTab("analysis")}><Sparkles size={15} />{analysis?.mode === "card" ? "阅读卡" : "内容分析"}</button>
                  <button role="tab" data-testid="tab-original" aria-selected={tab === "original"} className={tab === "original" ? "active" : ""} onClick={() => selectTab("original")}><FileText size={15} />原文</button>
                </div>
                <div className="reader-actions">
                  <button className={`icon-text-button favorite-button ${entry.favorited ? "is-favorited" : ""}`} data-testid="favorite-article" aria-label={entry.favorited ? "取消收藏" : "收藏文章"} aria-pressed={entry.favorited} title={entry.favorited ? "取消收藏" : "收藏文章"} onClick={() => void setFavorite(entry.article.id, !entry.favorited)} disabled={interactionLocked}>{entry.favorited ? <BookmarkCheck size={15} /> : <Bookmark size={15} />}<span>{favoriting ? "正在保存" : entry.favorited ? "已收藏" : "收藏文章"}</span></button>
                  <button className="icon-text-button" data-testid="copy-markdown" onClick={() => void copyMarkdown()} disabled={!analysis || interactionLocked} aria-label="复制分析 Markdown" title="复制分析 Markdown">{copied ? <Check size={14} /> : <Copy size={14} />}<span>{copied ? "已复制" : "复制 Markdown"}</span></button>
                  <button className="icon-text-button" data-testid="generate-reading-card" onClick={generateReadingCard} disabled={interactionLocked || busy} aria-label="生成阅读卡"><Sparkles size={14} />阅读卡</button>
                  <button className="icon-text-button" data-testid="analyze-article" onClick={() => void analyzeArticle()} disabled={interactionLocked || busy} aria-label="深入分析"><RefreshCw size={14} />深入分析</button>
                  <button className="icon-button delete-button" data-testid="delete-article" onClick={() => setDeleteConfirm(!deleteConfirm)} disabled={interactionLocked || busy || chatBusy} aria-label="删除文章"><Trash2 size={15} /></button>
                </div>
              </div>
              <div className="reading-controls">
                <button className="text-button" data-testid="return-to-library" onClick={returnFromReader} disabled={interactionLocked}><ArrowLeft size={14} />{{ home: "返回文章列表", research: "返回资料检索", notes: "返回阅读笔记", profile: "返回个人画像", topics: "返回学习专题" }[readerOrigin.current]}</button>
                <div className="reading-preferences">
                  <button ref={assistantToggleRef} className="text-button" data-testid="toggle-article-assistant" aria-expanded={assistantOpen} aria-controls="article-assistant" onClick={() => { setNotesOpen(false); setAssistantOpen(!assistantOpen); }}><MessageCircle size={14} />阅读助手</button>
                  <button ref={notesToggleRef} className="text-button" data-testid="toggle-article-notes" aria-expanded={notesOpen} aria-controls="article-notes" onClick={() => { setAssistantOpen(false); setNotesOpen(!notesOpen); }}><FilePenLine size={14} />文章笔记</button>
                  {entry.analyses.length > 1 && <label>报告<select data-testid="analysis-history" aria-label="选择历史报告" value={analysis?.id ?? ""} onChange={(event) => setSelectedAnalysisID(event.target.value)}>{entry.analyses.map((item) => <option key={item.id} value={item.id}>{item.mode === "card" ? "阅读卡" : "深入分析"} · {new Date(item.createdAt).toLocaleString("zh-CN")}</option>)}</select></label>}
                  {entry.article.images.length > 0 && <label className="image-toggle"><input type="checkbox" checked={includeImages} onChange={(event) => setIncludeImages(event.target.checked)} disabled={busy} data-testid="include-images-reader" />分析图片</label>}
                  <label>字号<select aria-label="正文字号" data-testid="reading-size" value={readingSize} onChange={(event) => setReadingSize(event.target.value)}><option value="small">较小</option><option value="standard">标准</option><option value="large">较大</option></select></label>
                  <button className="text-button" data-testid="reader-focus" aria-pressed={readerFocused} onClick={() => { setReaderFocused(!readerFocused); setMobileHistory(false); }}>{readerFocused ? <Minimize2 size={14} /> : <Maximize2 size={14} />}{readerFocused ? "退出专注" : "专注阅读"}</button>
                </div>
              </div>
              </div>

              {deleteConfirm && <div className="delete-confirm" role="alert"><span>删除这篇文章及其分析、笔记、验证记录、对话和关联记忆？</span><div><button className="text-button" onClick={() => setDeleteConfirm(false)} disabled={deleting}>保留文章</button><button className="danger-button" data-testid="confirm-delete" onClick={() => void deleteEntry()} disabled={interactionLocked}>{deleting ? "正在删除" : "确认删除"}</button></div></div>}

              {tab === "analysis" && analysis && <ReadingAssessment analysis={analysis} />}

              {tab === "analysis" ? analysis ? <div className="analysis-body" role="tabpanel" aria-label="内容分析"><div className="analysis-context"><span><Sparkles size={13} />{analysis.modelName}</span>{entry.article.images?.length > 0 && <span>含 {analysis.imagesAnalyzed} / {entry.article.images.length} 张图片</span>}<span>{formatDate(analysis.createdAt)}</span></div><ArticleMarkdown content={analysis.markdown} article={entry.article} onReference={viewReference} />{analysis.evidence?.length > 0 && <section className="evidence-section"><div className="evidence-heading"><Quote size={16} /><h3>原文依据</h3><span>{analysis.evidence.length} 处</span></div><div className="evidence-list">{analysis.evidence.map((evidence, index) => <button key={`${evidence.blockId}-${index}`} className="evidence-item" onClick={() => viewReference(evidence.blockId)}><span className="evidence-index">{String(index + 1).padStart(2, "0")}</span><div><blockquote>{evidence.quote}</blockquote><p>{evidence.note}</p></div><ArrowUpRight size={15} /></button>)}</div></section>}</div> : <div className="analysis-empty" role="tabpanel" aria-label="内容分析"><Sparkles size={27} strokeWidth={1.4} /><h3>尚未生成分析</h3><p>可以先生成简短阅读卡快速判断价值，或直接生成完整分析报告。</p>{configuration && !configuration.ready && <p className="missing-fields">需先在设置中配置：<code>{configuration.missing.join("、")}</code></p>}<button className="secondary-button" onClick={() => void analyzeArticle()} disabled={busy}><Sparkles size={14} />分析文章</button></div> : <div className="original-body" role="tabpanel" aria-label="原文" data-testid="article-content"><ArticleMarkdown content={entry.article.markdown} article={entry.article} onReference={viewReference} />{entry.article.blocks?.length > 0 && <details className="source-fragments" open={selectedBlock !== null}><summary><Quote size={14} />原文段落索引<span>{entry.article.blocks.length} 段</span><ChevronDown size={14} /></summary><div>{entry.article.blocks.map((block, index) => <section id={`source-${block.id}`} key={block.id} className={`source-block ${selectedBlock === block.id ? "highlighted" : ""}`}><span>{String(index + 1).padStart(2, "0")}</span><p>{block.text}</p></section>)}</div></details>}</div>}
              {tab === "original" && <SelectionAction key={entry.article.id} article={entry.article} onSelect={(selection) => { setAssistantSelection({ articleID: entry.article.id, selection }); setNotesOpen(false); setAssistantOpen(true); }} onNote={(selection) => showNotes({ selection })} />}
            </article>
          ) : <section className="welcome-empty" aria-label="开始阅读"><div className="reading-page-symbol"><BookOpen size={39} strokeWidth={1.2} /><span /></div><h2>从一篇好文章开始</h2><p>粘贴公众号文章链接，快速获取「精读 / 略读 / 跳过」建议与原文依据。</p><button className="text-button empty-start" onClick={() => inputRef.current?.focus()}>粘贴文章链接<ArrowUpRight size={14} /></button></section>)}
        </div>
        {mobileHistory && <button className="history-overlay" onClick={() => setMobileHistory(false)} aria-label="关闭阅读历史"><ArrowLeft size={18} /></button>}
      </main>
      {workspaceView === "reader" && entry && <ArticleAssistant
        key={`assistant:${entry.article.id}`}
        article={entry.article}
        analysisID={tab === "analysis" ? analysis?.id ?? "" : ""}
        open={assistantOpen}
        available={configuration?.ready ?? false}
        tasks={background.tasks}
        selection={assistantSelection?.articleID === entry.article.id ? assistantSelection.selection : undefined}
        onSelectionChange={(selection) => setAssistantSelection(selection ? { articleID: entry.article.id, selection } : undefined)}
        onSend={(question, selection) => background.submitChat(entry.article, tab === "analysis" ? analysis?.id ?? "" : "", question, selection)}
        onSaveNote={(turn: ChatTurn) => showNotes({ turn })}
        onOpenNotes={() => showNotes()}
        onCancel={background.cancel}
        onDismiss={background.dismiss}
        onReference={viewReference}
        onClose={closeAssistant}
      />}
      {workspaceView === "reader" && entry && <ArticleNotesPane
        key={`notes:${entry.article.id}`}
        article={entry.article}
        open={notesOpen}
        history={history}
        seed={noteSeed?.articleID === entry.article.id ? noteSeed.seed : undefined}
        draftCache={noteDraftCache.current}
        practiceDraftCache={practiceDraftCache.current}
        onSeedConsumed={() => setNoteSeed(undefined)}
        onChanged={personalChanged}
        onSource={(id, block) => { if (id === entry.article.id) { if (block) viewReference(block); else selectTab("original"); } else void openEntry(id, block); }}
        onAssistant={() => { setNotesOpen(false); setAssistantOpen(true); }}
        onClose={closeNotes}
      />}
      {workspaceView !== "reader" && <MultiArticleAssistant
        open={multiAgentOpen}
        available={configuration?.ready ?? false}
        history={history}
        selectedIDs={selectedArticleIDs.filter((id) => history.some((item) => item.id === id))}
        onSelectionChange={setSelectedArticleIDs}
        activeTopicID={workspaceView === "topics" ? topicID : undefined}
        tasks={background.tasks}
        revision={personalRevision}
        onStartResearch={startResearch}
        onStartTopicQuestion={background.submitTopicQuestion}
        onCancel={background.cancel}
        onOpenReference={(id, block) => void openEntry(id, block)}
        onOpenTopic={(id) => openTopics(id)}
        onTopicChanged={personalChanged}
        onClose={() => setMultiAgentOpen(false)}
      />}
    </div>
  );
}
