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
  Image,
  House,
  Link,
  LoaderCircle,
  Plus,
  Quote,
  RefreshCw,
  Search,
  Settings2,
  ShieldCheck,
  Sparkles,
  Trash2,
  X,
} from "lucide-react";
import Markdown, { defaultUrlTransform } from "react-markdown";
import remarkGfm from "remark-gfm";
import { Library } from "./library";
import type { Analysis, Article, Configuration, Entry, HistoryItem } from "./library";
import { TaskList } from "./TaskList";
import { LibraryHome } from "./LibraryHome";
import { taskFinished, useTasks } from "./useTasks";

type ReaderTab = "analysis" | "original";
type WorkspaceView = "home" | "reader" | "import";

const dateFormatter = new Intl.DateTimeFormat("zh-CN", { month: "2-digit", day: "2-digit" });

/** 解析 RFC3339 时间并格式化为 MM-DD，解析失败时原样返回 */
function formatDate(value: string) {
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? value : dateFormatter.format(date);
}

/** 把后端抛出的错误统一转成可展示文本 */
function errorMessage(error: unknown): string {
  return error instanceof Error ? error.message : String(error);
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

/** 「模型与存储」折叠面板：展示配置状态（不含密钥）并支持重新读取 */
function ModelConfiguration({
  configuration,
  onRefresh,
  refreshing,
}: {
  configuration: Configuration | null;
  onRefresh: () => void;
  refreshing: boolean;
}) {
  return (
    <details className="configuration-panel">
      <summary>
        <span><Settings2 size={15} aria-hidden="true" /> 模型与存储</span>
        <ChevronDown size={14} aria-hidden="true" />
      </summary>
      <div className="configuration-body">
        <div className="configuration-row"><span>模型</span><strong>{configuration?.modelName || "尚未设置"}</strong></div>
        <div className="configuration-row"><span>服务地址</span><code>{configuration?.baseUrl || "尚未设置"}</code></div>
        <div className="configuration-row"><span>图片分析上限</span><strong>{configuration ? `${configuration.maxImages} 张 / 篇` : "读取中"}</strong></div>
        <div className="configuration-row"><span>同时执行上限</span><strong>{configuration ? `导入 ${configuration.maxConcurrentImports} 篇 / 分析 ${configuration.maxConcurrentAnalyses} 篇` : "读取中"}</strong></div>
        <div className="configuration-row"><span>本地资料目录</span><code>{configuration?.dataDir || "读取中"}</code></div>
        {configuration && !configuration.ready && <p className="configuration-help">请在 .env 中填写：<code>{configuration.missing.join("、")}</code></p>}
        <button className="text-button" onClick={onRefresh} disabled={refreshing} data-testid="refresh-configuration">
          <RefreshCw size={13} className={refreshing ? "spinning" : ""} aria-hidden="true" />重新读取配置
        </button>
      </div>
    </details>
  );
}

export default function App() {
  const [configuration, setConfiguration] = useState<Configuration | null>(null);
  const [history, setHistory] = useState<HistoryItem[]>([]);
  const [query, setQuery] = useState("");
  const [entry, setEntry] = useState<Entry | null>(null);
  const [workspaceView, setWorkspaceView] = useState<WorkspaceView>("home");
  const [url, setURL] = useState("");
  // 是否连同图片一起交给模型分析；默认关闭，纯文本分析更快
  const [includeImages, setIncludeImages] = useState(false);
  const [tab, setTab] = useState<ReaderTab>("analysis");
  const [appError, setAppError] = useState("");
  const [actionError, setActionError] = useState("");
  const [loading, setLoading] = useState(true);
  const [opening, setOpening] = useState(false);
  const [deleting, setDeleting] = useState(false);
  const [favoriting, setFavoriting] = useState(false);
  const [refreshing, setRefreshing] = useState(false);
  const [copied, setCopied] = useState(false);
  const [deleteConfirm, setDeleteConfirm] = useState(false);
  const [selectedBlock, setSelectedBlock] = useState<string | null>(null);
  const [mobileHistory, setMobileHistory] = useState(false);
  const inputRef = useRef<HTMLInputElement>(null);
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
  const analysis = newestAnalysis(entry);
  const articleTasks = background.tasks.filter((task) => task.articleId && task.articleId === entry?.article.id);
  const currentTask = articleTasks.find((task) => !taskFinished(task)) ?? articleTasks.at(-1);
  const busy = currentTask !== undefined && !taskFinished(currentTask);
  const reasoning = busy ? currentTask.reasoning : "";
  const interactionLocked = opening || deleting || loading || favoriting;
  const visibleHistory = history.filter((item) => `${item.title} ${item.author} ${item.reason}`.toLocaleLowerCase().includes(query.toLocaleLowerCase()));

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
        const [settings, items] = await Promise.all([Library.configuration(), Library.list("")]);
        if (!active) return;
        setConfiguration(settings);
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
    if (opening || favoriting) return;
    for (const task of background.tasks) {
      if (!task.articleId) continue;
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
        if (requested && task.stage === "completed" && saved.analyses?.length) setTab("analysis");
        else if (requested && changedArticle) setTab("original");
      })().catch((error: unknown) => {
        if (mounted.current) setAppError(errorMessage(error));
      });
    }
  }, [background.tasks, opening, favoriting]);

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
    setActionError("");
    try {
      const settings = await Library.configuration();
      setConfiguration(settings);
    } catch (error) {
      setActionError(errorMessage(error));
    } finally {
      setRefreshing(false);
    }
  }

  /** 提交后台导入任务；其余任务继续运行。 */
  function importArticle(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!url.trim() || interactionLocked) return;
    setActionError("");
    setDeleteConfirm(false);
    setSelectedBlock(null);
    viewVersion.current++;
    selection.current = { articleID: "", taskID: background.submitImport(url.trim(), includeImages) };
    setEntry(null);
    setWorkspaceView("import");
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
  async function openEntry(id: string) {
    if (interactionLocked) return;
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
      setTab(saved.analyses?.length ? "analysis" : "original");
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

  async function copyMarkdown() {
    if (!entry || !analysis) return;
    try {
      await Library.copyMarkdown(entry.article.id);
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
    if (!entry || interactionLocked || busy) return;
    setDeleting(true);
    try {
      await Library.delete(entry.article.id);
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
  }

  /** 点击报告引用：切到原文页签并高亮对应片段 */
  function viewReference(blockId: string) {
    selection.current.taskID = "";
    setSelectedBlock(blockId);
    setTab("original");
  }

  function selectTab(value: ReaderTab) {
    selection.current.taskID = "";
    setTab(value);
  }

  return (
    <div className={`app-shell ${mobileHistory ? "history-visible" : ""}`}>
      <aside className="sidebar" aria-label="阅读历史">
        <div className="brand"><span className="brand-mark"><BookOpen size={20} strokeWidth={1.7} /></span><div><strong>InsightLens</strong><span>个人智能阅读馆</span></div></div>
        <button className={`home-navigation ${workspaceView === "home" ? "selected" : ""}`} data-testid="home-navigation" onClick={goHome} disabled={interactionLocked} aria-current={workspaceView === "home" ? "page" : undefined}><House size={17} />我的阅读馆<Bookmark size={13} /><span>{history.filter((item) => item.favorited).length}</span></button>
        <button className="new-article-button" onClick={newArticle} disabled={interactionLocked}><Plus size={17} />导入文章<span>＋</span></button>
        <div className="history-heading"><span>阅读历史</span><span className="history-count">{history.length}</span></div>
        <label className="history-search"><Search size={15} aria-hidden="true" /><input data-testid="history-search" aria-label="搜索阅读历史" value={query} onChange={(event) => setQuery(event.target.value)} placeholder="搜索标题、作者、分析理由" />{query && <button aria-label="清除搜索" onClick={() => setQuery("")}><X size={13} /></button>}</label>
        <nav className="history-list" aria-label="已保存文章">
          {loading ? <p className="sidebar-empty"><LoaderCircle size={16} className="spinning" />正在读取本地资料</p> : visibleHistory.length ? visibleHistory.map((item) => (
            <button key={item.id} data-testid="article-item" className={`history-item ${entry?.article.id === item.id ? "selected" : ""}`} aria-current={entry?.article.id === item.id ? "page" : undefined} onClick={() => void openEntry(item.id)} disabled={interactionLocked}>
              <div className="history-item-top"><span>{item.author || "公众号文章"}</span><time>{formatDate(item.createdAt)}</time></div>
              <strong>{item.title}</strong>
              <div className="history-item-bottom">{item.readingVerdict ? <span className={`verdict-label ${verdictClass(item.readingVerdict)}`}>{verdictLabel(item.readingVerdict)}</span> : <span className="pending-label">等待分析</span>}<span>{item.imageCount} 张图片</span>{item.favorited && <span className="history-favorite" title="已收藏"><BookmarkCheck size={12} aria-label="已收藏" /></span>}<ChevronRight size={12} /></div>
            </button>
          )) : <div className="sidebar-empty" data-testid="empty-history"><FileText size={22} strokeWidth={1.4} /><p>{query ? "没有找到相关历史" : "还没有阅读记录"}</p><span>{query ? "试试文章标题或作者名称" : "导入的文章会保存在这里"}</span></div>}
        </nav>
        <div className="sidebar-footer"><span><ShieldCheck size={14} />资料保存在本机</span><span>{configuration?.appVersion || "0.1.0"}</span></div>
      </aside>

      <main className="main-panel">
        <header className="topbar"><div className="topbar-location"><button className="history-toggle icon-button" onClick={() => setMobileHistory(!mobileHistory)} aria-label="显示阅读历史"><BookOpen size={17} /></button><button className="home-breadcrumb" data-testid="library-home-link" onClick={goHome} disabled={interactionLocked} aria-label="返回我的阅读馆">我的阅读馆</button><ChevronRight size={13} /><strong>{workspaceView === "home" ? "首页" : workspaceView === "reader" ? "文章阅读" : "导入文章"}</strong></div><span className={`model-status ${configuration?.ready ? "ready" : ""}`} data-testid="model-status"><i />{configuration?.ready ? configuration.modelName : loading ? "正在读取配置" : "AI 尚未配置"}</span></header>
        <div className="workspace">
          <section className="import-section" aria-labelledby="import-heading">
            <div className="section-title"><div><span className="section-caption">收集 · 理解 · 判断</span><h1 id="import-heading">值得读的内容，认真留下。</h1></div><span className="source-type"><Link size={13} />微信公众号</span></div>
            <form className="import-form" onSubmit={(event) => void importArticle(event)}>
              <label className="url-input"><Link size={18} aria-hidden="true" /><input ref={inputRef} data-testid="article-url" aria-label="微信公众号文章链接" value={url} onChange={(event) => setURL(event.target.value)} placeholder="粘贴微信公众号文章链接" disabled={interactionLocked} autoComplete="off" spellCheck={false} /></label>
              <button className="primary-button" data-testid="import-article" type="submit" disabled={!url.trim() || interactionLocked}><ArrowDownToLine size={16} />{configuration?.ready ? "导入并分析" : "导入文章"}</button>
            </form>
            <div className="import-helper"><label className="image-toggle"><input type="checkbox" checked={includeImages} onChange={(event) => setIncludeImages(event.target.checked)} data-testid="include-images" /><span>分析图片（更慢）</span></label><span>保存正文与图片，分析技术方法与阅读价值</span><span>远程 API 默认不进行联网核查</span></div>
            <TaskList tasks={background.tasks} onOpen={(id) => void openEntry(id)} onCancel={(id) => void cancelTask(id)} onDismiss={background.dismiss} />
            {busy && reasoning && (
              <div className="reasoning-panel" data-testid="reasoning-panel" data-task-id={currentTask.id} role="status" aria-label="模型思考过程">
                <div className="reasoning-heading"><BrainCircuit size={13} aria-hidden="true" /><span>模型思考过程</span><em>实时 · 不保存</em></div>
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
          </section>

          {appError && <div className="error-message" role="alert" data-testid="app-error">{appError}</div>}
          {actionError && <div className="error-message" role="alert"><span>{actionError}</span><button className="icon-button" aria-label="关闭操作错误" onClick={() => setActionError("")}><X size={14} /></button></div>}

          {workspaceView === "home" ? <LibraryHome history={history} loading={loading} disabled={interactionLocked} onOpen={(id) => void openEntry(id)} onFavorite={(id, favorited) => void setFavorite(id, favorited)} onImport={newArticle} /> : entry ? (
            <article className="reader" aria-busy={opening}>
              <header className="article-header">
                <div className="article-eyebrow"><span><FileText size={14} />已保存到本地</span><span>{formatDate(entry.article.createdAt)}</span></div>
                <h2 data-testid="article-title">{entry.article.title}</h2>
                <div className="article-metadata"><span>{entry.article.author || "作者未提供"}</span>{entry.article.publishedAt && <><i /> <span>{entry.article.publishedAt}</span></>}<i /><span><Image size={13} />{entry.article.images?.length ?? 0} 张图片</span><button className="text-button" data-testid="open-source" onClick={() => void openSource()}>打开原网页<ArrowUpRight size={13} /></button></div>
              </header>

              {analysis && <section className="reading-verdict" aria-label="阅读建议"><div className={`verdict-symbol ${verdictClass(analysis.readingVerdict)}`}><BookOpen size={18} /></div><div><div className="verdict-title"><span>阅读建议</span><strong>{verdictLabel(analysis.readingVerdict)}</strong></div><p>{analysis.reason}</p></div><span className="verdict-source">基于文章内容</span></section>}


              <div className="reader-toolbar">
                <div className="reader-tabs" role="tablist" aria-label="阅读内容">
                  <button role="tab" data-testid="tab-analysis" aria-selected={tab === "analysis"} className={tab === "analysis" ? "active" : ""} onClick={() => selectTab("analysis")}><Sparkles size={15} />内容分析</button>
                  <button role="tab" data-testid="tab-original" aria-selected={tab === "original"} className={tab === "original" ? "active" : ""} onClick={() => selectTab("original")}><FileText size={15} />原文</button>
                </div>
                <div className="reader-actions">
                  <button className={`icon-text-button favorite-button ${entry.favorited ? "is-favorited" : ""}`} data-testid="favorite-article" aria-label={entry.favorited ? "取消收藏" : "收藏文章"} aria-pressed={entry.favorited} title={entry.favorited ? "取消收藏" : "收藏文章"} onClick={() => void setFavorite(entry.article.id, !entry.favorited)} disabled={interactionLocked}>{entry.favorited ? <BookmarkCheck size={15} /> : <Bookmark size={15} />}<span>{favoriting ? "正在保存" : entry.favorited ? "已收藏" : "收藏文章"}</span></button>
                  <button className="icon-text-button" data-testid="copy-markdown" onClick={() => void copyMarkdown()} disabled={!analysis || interactionLocked} aria-label="复制分析 Markdown" title="复制分析 Markdown">{copied ? <Check size={14} /> : <Copy size={14} />}<span>{copied ? "已复制" : "复制 Markdown"}</span></button>
                  <button className="icon-text-button" data-testid="analyze-article" onClick={() => void analyzeArticle()} disabled={interactionLocked || busy} aria-label={analysis ? "重新分析" : "分析文章"}><RefreshCw size={14} />{analysis ? "重新分析" : "分析文章"}</button>
                  <button className="icon-button delete-button" data-testid="delete-article" onClick={() => setDeleteConfirm(!deleteConfirm)} disabled={interactionLocked || busy} aria-label="删除文章"><Trash2 size={15} /></button>
                </div>
              </div>

              {deleteConfirm && <div className="delete-confirm" role="alert"><span>删除这篇文章及其全部分析记录？</span><div><button className="text-button" onClick={() => setDeleteConfirm(false)} disabled={deleting}>保留文章</button><button className="danger-button" data-testid="confirm-delete" onClick={() => void deleteEntry()} disabled={interactionLocked}>{deleting ? "正在删除" : "确认删除"}</button></div></div>}

              {tab === "analysis" ? analysis ? <div className="analysis-body" role="tabpanel" aria-label="内容分析"><div className="analysis-context"><span><Sparkles size={13} />{analysis.modelName}</span><span>已分析 {analysis.imagesAnalyzed} / {entry.article.images?.length ?? 0} 张图片</span><span>{formatDate(analysis.createdAt)}</span></div><ArticleMarkdown content={analysis.markdown} article={entry.article} onReference={viewReference} />{analysis.evidence?.length > 0 && <section className="evidence-section"><div className="evidence-heading"><Quote size={16} /><h3>原文依据</h3><span>{analysis.evidence.length} 处引用</span></div><p className="evidence-help">引用用于查看文章中的依据；外部事实未经联网核查。</p><div className="evidence-list">{analysis.evidence.map((evidence, index) => <button key={`${evidence.blockId}-${index}`} className="evidence-item" onClick={() => viewReference(evidence.blockId)}><span className="evidence-index">{String(index + 1).padStart(2, "0")}</span><div><blockquote>{evidence.quote}</blockquote><p>{evidence.note}</p></div><ArrowUpRight size={15} /></button>)}</div></section>}</div> : <div className="analysis-empty" role="tabpanel" aria-label="内容分析"><Sparkles size={27} strokeWidth={1.4} /><h3>原文已保存，等待内容分析</h3><p>分析将说明文章解决的问题、采用的方法，以及值得阅读的原因。</p>{configuration && !configuration.ready && <p className="missing-fields">缺少配置：<code>{configuration.missing.join("、")}</code></p>}<button className="secondary-button" onClick={() => void analyzeArticle()} disabled={busy}><Sparkles size={14} />分析文章</button></div> : <div className="original-body" role="tabpanel" aria-label="原文" data-testid="article-content"><ArticleMarkdown content={entry.article.markdown} article={entry.article} onReference={viewReference} />{entry.article.blocks?.length > 0 && <details className="source-fragments" open={selectedBlock !== null}><summary><Quote size={14} />原文引用位置<span>{entry.article.blocks.length} 个片段</span><ChevronDown size={14} /></summary><div>{entry.article.blocks.map((block, index) => <section id={`source-${block.id}`} key={block.id} className={`source-block ${selectedBlock === block.id ? "highlighted" : ""}`}><span>{String(index + 1).padStart(2, "0")}</span><p>{block.text}</p></section>)}</div></details>}</div>}
              <footer className="reader-footer"><span>正文与图片保存在本机</span><span>{entry.analyses?.length ?? 0} 次分析记录</span></footer>
            </article>
          ) : <section className="welcome-empty" aria-label="开始阅读"><div className="reading-page-symbol"><BookOpen size={39} strokeWidth={1.2} /><span /></div><span className="empty-eyebrow">给阅读留一点判断的空间</span><h2>从一篇好文章开始</h2><p>粘贴文章链接，保存完整内容。<br />看清它解决什么问题、方法是否有用，再决定如何阅读。</p><div className="empty-capabilities"><span><FileText size={15} />原文与图片</span><span><Sparkles size={15} />阅读建议</span><span><Quote size={15} />原文依据</span></div><button className="text-button empty-start" onClick={() => inputRef.current?.focus()}>粘贴文章链接<ArrowUpRight size={14} /></button></section>}

          <ModelConfiguration configuration={configuration} refreshing={refreshing} onRefresh={() => void refreshConfiguration()} />
          <footer className="workspace-footer"><span>InsightLens</span><span>本地收藏 · 远程 AI 分析</span></footer>
        </div>
        {mobileHistory && <button className="history-overlay" onClick={() => setMobileHistory(false)} aria-label="关闭阅读历史"><ArrowLeft size={18} /></button>}
      </main>
    </div>
  );
}
