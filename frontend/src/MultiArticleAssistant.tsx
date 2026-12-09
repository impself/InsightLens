import { useEffect, useRef, useState } from "react";
import type { KeyboardEvent } from "react";
import Markdown from "react-markdown";
import remarkGfm from "remark-gfm";
import { ArrowUpRight, FolderPlus, LoaderCircle, MessageCircle, Quote, Send, Sparkles, Square, X } from "lucide-react";
import { errorMessage, Library } from "./library";
import type { HistoryItem, ResearchItem, ResearchReport, SourceReference, TopicItem, TopicReport, TopicReportItem } from "./library";
import type { ClientTask } from "./useTasks";
import { taskFinished } from "./useTasks";

export type MultiAgentScope = "selected" | "topic" | "all";

interface MultiArticleAssistantProps {
  open: boolean;
  available: boolean;
  history: HistoryItem[];
  selectedIDs: string[];
  onSelectionChange: (ids: string[]) => void;
  activeTopicID?: string;
  tasks: ClientTask[];
  revision: number;
  onStartResearch: (question: string, ids: string[]) => string;
  onStartTopicQuestion: (topicID: string, question: string) => string;
  onCancel: (taskID: string) => Promise<void>;
  onOpenReference: (articleID: string, blockID?: string) => void;
  onOpenTopic: (topicID: string) => void;
  onTopicChanged: () => void;
  onClose: () => void;
}

const quickPrompts = [
  { label: "综合提炼核心方法", prompt: "请综合提炼这些文章的核心技术方案、共同规律与关键实现步骤。" },
  { label: "对比方案异同与优劣", prompt: "请对比这些文章在技术思路、运行条件、适用场景与局限性上的异同。" },
  { label: "整理落地实践清单", prompt: "请把这些文章的方法整理成一份可落地的实践操作步骤、验证指标与避坑清单。" },
  { label: "总结共同结论与分歧", prompt: "请总结这些文章达成的共同结论、各自独有的补充内容以及存在分歧的地方。" },
];

export function MultiArticleAssistant({
  open,
  available,
  history,
  selectedIDs,
  onSelectionChange,
  activeTopicID,
  tasks,
  revision,
  onStartResearch,
  onStartTopicQuestion,
  onCancel,
  onOpenReference,
  onOpenTopic,
  onTopicChanged,
  onClose,
}: MultiArticleAssistantProps) {
  const [scope, setScope] = useState<MultiAgentScope>(activeTopicID ? "topic" : selectedIDs.length > 0 ? "selected" : "all");
  const [topics, setTopics] = useState<TopicItem[]>([]);
  const [topicID, setTopicID] = useState(activeTopicID || "");
  const [question, setQuestion] = useState("");
  const [creatingTopic, setCreatingTopic] = useState(false);
  const [newTopicTitle, setNewTopicTitle] = useState("");
  const [newTopicGoal, setNewTopicGoal] = useState("");
  const [savingTopic, setSavingTopic] = useState(false);
  const [topicMessage, setTopicMessage] = useState("");
  const [error, setError] = useState("");

  const [researchHistory, setResearchHistory] = useState<ResearchItem[]>([]);
  const [selectedResearchID, setSelectedResearchID] = useState("");
  const [researchReport, setResearchReport] = useState<ResearchReport | null>(null);

  const [topicHistory, setTopicHistory] = useState<TopicReportItem[]>([]);
  const [selectedTopicReportID, setSelectedTopicReportID] = useState("");
  const [topicReport, setTopicReport] = useState<TopicReport | null>(null);

  const seenTasks = useRef(new Set(tasks.filter(taskFinished).map((task) => task.id)));
  const selectedArticles = history.filter((item) => selectedIDs.includes(item.id));
  const currentTopic = topics.find((item) => item.id === topicID);

  useEffect(() => {
    if (activeTopicID) {
      setScope("topic");
      setTopicID(activeTopicID);
    } else if (selectedIDs.length > 0 && scope === "all") {
      setScope("selected");
    }
  }, [activeTopicID, selectedIDs.length]);

  useEffect(() => {
    if (!open) return;
    let active = true;
    void Library.topics().then((items) => {
      if (!active) return;
      const activeTopics = items.filter((item) => !item.archived);
      setTopics(activeTopics);
      if (!topicID && activeTopics[0]) setTopicID(activeTopics[0].id);
    }).catch((err: unknown) => {
      if (active) setError(errorMessage(err));
    });
    void Library.researchHistory().then((items) => {
      if (!active) return;
      setResearchHistory(items);
      if (!selectedResearchID && items[0]) setSelectedResearchID(items[0].id);
    }).catch((err: unknown) => {
      if (active) setError(errorMessage(err));
    });
    return () => { active = false; };
  }, [open, revision]);

  useEffect(() => {
    if (!open || !topicID) {
      setTopicHistory([]);
      setTopicReport(null);
      return;
    }
    let active = true;
    void Library.topicReports(topicID).then((items) => {
      if (!active) return;
      const qaItems = items.filter((item) => item.kind === "qa");
      setTopicHistory(qaItems);
      if (qaItems[0]) setSelectedTopicReportID(qaItems[0].id);
      else {
        setSelectedTopicReportID("");
        setTopicReport(null);
      }
    }).catch((err: unknown) => {
      if (active) setError(errorMessage(err));
    });
    return () => { active = false; };
  }, [open, topicID, revision]);

  useEffect(() => {
    if (!open || !selectedResearchID) {
      setResearchReport(null);
      return;
    }
    let active = true;
    void Library.research(selectedResearchID).then((report) => {
      if (active) setResearchReport(report);
    }).catch((err: unknown) => {
      if (active) setError(errorMessage(err));
    });
    return () => { active = false; };
  }, [open, selectedResearchID]);

  useEffect(() => {
    if (!open || !selectedTopicReportID) {
      setTopicReport(null);
      return;
    }
    let active = true;
    void Library.topicReport(selectedTopicReportID).then((report) => {
      if (active && report.topicId === topicID) setTopicReport(report);
    }).catch((err: unknown) => {
      if (active) setError(errorMessage(err));
    });
    return () => { active = false; };
  }, [open, selectedTopicReportID, topicID]);

  useEffect(() => {
    for (const task of tasks) {
      if (!taskFinished(task) || seenTasks.current.has(task.id)) continue;
      seenTasks.current.add(task.id);
      if (task.stage === "completed" && (task.kind === "compare" || task.kind === "research")) {
        const resultID = task.resultId || task.id;
        void Library.researchHistory().then((items) => {
          setResearchHistory(items);
          setSelectedResearchID(resultID);
        });
      }
      if (task.stage === "completed" && task.kind === "topic_qa" && task.topicId === topicID) {
        const resultID = task.resultId || task.id;
        void Library.topicReports(topicID).then((items) => {
          setTopicHistory(items.filter((item) => item.kind === "qa"));
          setSelectedTopicReportID(resultID);
        });
      }
    }
  }, [tasks, topicID]);

  const activeTask = tasks.find((task) => {
    if (taskFinished(task)) return false;
    if (scope === "topic") return task.kind === "topic_qa" && task.topicId === topicID;
    return task.kind === "compare" || task.kind === "research";
  });

  function canSubmit(text: string): boolean {
    if (!available || Boolean(activeTask) || !text.trim()) return false;
    if (scope === "selected") return selectedArticles.length >= 2 && selectedArticles.length <= 12;
    if (scope === "topic") return Boolean(topicID) && (currentTopic?.articles ?? 0) > 0;
    return history.length > 0;
  }

  function submitQuestion(rawQuestion?: string) {
    const text = (rawQuestion ?? question).trim();
    if (!canSubmit(text)) return;
    setError("");
    setTopicMessage("");
    if (scope === "topic") {
      onStartTopicQuestion(topicID, text);
    } else if (scope === "selected") {
      onStartResearch(text, selectedArticles.map((item) => item.id));
    } else {
      onStartResearch(text, []);
    }
    if (!rawQuestion) setQuestion("");
  }

  function handleKeyDown(event: KeyboardEvent<HTMLTextAreaElement>) {
    if ((event.ctrlKey || event.metaKey) && event.key === "Enter") {
      event.preventDefault();
      submitQuestion();
    }
  }

  async function createTopicFromSelected() {
    const title = newTopicTitle.trim();
    if (!title || selectedArticles.length === 0) return;
    setSavingTopic(true);
    setError("");
    setTopicMessage("");
    try {
      const goal = newTopicGoal.trim() || `围绕「${title}」综合理解关联文章的核心技术方法与实践路径`;
      const created = await Library.saveTopic({
        id: "",
        title,
        goal,
        description: "",
        archived: false,
        revision: 0,
        createdAt: "",
        updatedAt: "",
      });
      await Library.setTopicArticles(created.id, created.revision, selectedArticles.map((item) => item.id));
      const updatedTopics = await Library.topics();
      setTopics(updatedTopics.filter((item) => !item.archived));
      setTopicID(created.id);
      setScope("topic");
      setCreatingTopic(false);
      setNewTopicTitle("");
      setNewTopicGoal("");
      setTopicMessage(`已将 ${selectedArticles.length} 篇文章存为专题「${created.title}」`);
      onTopicChanged();
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setSavingTopic(false);
    }
  }

  async function appendSelectedToTopic() {
    if (!topicID || selectedArticles.length === 0) return;
    setSavingTopic(true);
    setError("");
    setTopicMessage("");
    try {
      const workspace = await Library.topicWorkspace(topicID);
      const merged = Array.from(new Set([...workspace.articleIds, ...selectedArticles.map((item) => item.id)]));
      await Library.setTopicArticles(topicID, workspace.revision, merged);
      const updatedTopics = await Library.topics();
      setTopics(updatedTopics.filter((item) => !item.archived));
      setTopicMessage(`已将勾选文章并入专题「${workspace.title}」（共 ${merged.length} 篇）`);
      onTopicChanged();
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setSavingTopic(false);
    }
  }

  function renderReferences(references: SourceReference[]) {
    if (references.length === 0) return null;
    return (
      <details className="assistant-references" open>
        <summary><Quote size={12} />原文依据 · {references.length} 处</summary>
        {references.map((reference, index) => (
          <button key={`${reference.articleId}:${reference.blockId}:${index}`} type="button" onClick={() => onOpenReference(reference.articleId, reference.blockId)}>
            <strong>依据 {index + 1} · {reference.title}</strong>
            <blockquote>{reference.quote}</blockquote>
            <span>{reference.note}</span>
          </button>
        ))}
      </details>
    );
  }

  const showingTopic = scope === "topic";
  const currentMarkdown = showingTopic ? topicReport?.markdown : researchReport?.markdown;
  const currentTitle = showingTopic ? topicReport?.question : researchReport?.question;
  const currentMeta = showingTopic
    ? topicReport && `${topicReport.modelName} · 参考 ${topicReport.materials.length} 篇文章 / ${topicReport.sourceBlocks} 处段落`
    : researchReport && `${researchReport.modelName} · ${researchReport.kind === "compare" ? "多文对比" : "全馆检索"} · 基于 ${researchReport.sourceCount} 处段落`;
  const currentReferences = (showingTopic ? topicReport?.references : researchReport?.references) ?? [];

  return (
    <aside
      id="multi-article-assistant"
      className="article-assistant multi-article-assistant"
      data-testid="multi-article-assistant"
      aria-label="多文与专题 Agent"
      hidden={!open}
    >
      <header className="assistant-header">
        <div><Sparkles size={16} /><h2>多文与专题 Agent</h2></div>
        <button className="icon-button" aria-label="关闭多文与专题 Agent" onClick={onClose}><X size={15} /></button>
      </header>

      <div className="multi-agent-scope-bar" role="tablist" aria-label="分析范围">
        <button type="button" role="tab" aria-selected={scope === "selected"} className={scope === "selected" ? "active" : ""} onClick={() => setScope("selected")}>
          已勾选 ({selectedArticles.length})
        </button>
        <button type="button" role="tab" aria-selected={scope === "topic"} className={scope === "topic" ? "active" : ""} onClick={() => setScope("topic")}>
          按专题 ({topics.length})
        </button>
        <button type="button" role="tab" aria-selected={scope === "all"} className={scope === "all" ? "active" : ""} onClick={() => setScope("all")}>
          全馆检索
        </button>
      </div>

      <div className="assistant-context multi-agent-context">
        {scope === "selected" && (
          <>
            <div className="multi-agent-context-head">
              <strong>已勾选 {selectedArticles.length} / 12 篇文章</strong>
              {selectedArticles.length > 0 && (
                <div className="multi-agent-context-actions">
                  <button type="button" className="text-button" onClick={() => setCreatingTopic((value) => !value)}>
                    <FolderPlus size={12} />存为专题
                  </button>
                  <button type="button" className="text-button" onClick={() => onSelectionChange([])}>清空</button>
                </div>
              )}
            </div>
            {selectedArticles.length < 2 ? (
              <p>在左侧文章列表中勾选 2–12 篇文章，即可一键综合提炼、对比异同或连续追问。</p>
            ) : (
              <div className="multi-agent-chips">
                {selectedArticles.map((article) => (
                  <span key={article.id} className="multi-agent-chip">
                    <button type="button" className="multi-agent-chip-title" onClick={() => onOpenReference(article.id)} title={article.title}>{article.title}</button>
                    <button type="button" aria-label={`移除勾选：${article.title}`} onClick={() => onSelectionChange(selectedIDs.filter((id) => id !== article.id))}><X size={11} /></button>
                  </span>
                ))}
              </div>
            )}
            {creatingTopic && selectedArticles.length > 0 && (
              <div className="multi-agent-create-topic">
                <input
                  type="text"
                  value={newTopicTitle}
                  onChange={(event) => setNewTopicTitle(event.target.value)}
                  placeholder="输入新专题名称，例如：Agent 架构实战"
                  maxLength={80}
                />
                <input
                  type="text"
                  value={newTopicGoal}
                  onChange={(event) => setNewTopicGoal(event.target.value)}
                  placeholder="核心研究问题（选填，留空自动生成）"
                  maxLength={300}
                />
                <div>
                  <button type="button" className="secondary-button" disabled={!newTopicTitle.trim() || savingTopic} onClick={() => void createTopicFromSelected()}>
                    {savingTopic ? "正在创建…" : `创建并关联 ${selectedArticles.length} 篇`}
                  </button>
                  <button type="button" className="text-button" onClick={() => setCreatingTopic(false)}>取消</button>
                </div>
              </div>
            )}
          </>
        )}

        {scope === "topic" && (
          <>
            {topics.length === 0 ? (
              <p>还没有专题。可以先在文章列表勾选几篇文章，切换到「已勾选」点击「存为专题」。</p>
            ) : (
              <div className="multi-agent-topic-picker">
                <select aria-label="选择要分析的专题" value={topicID} onChange={(event) => setTopicID(event.target.value)}>
                  {topics.map((topic) => (
                    <option key={topic.id} value={topic.id}>{topic.title}（{topic.articles} 篇文章）</option>
                  ))}
                </select>
                {currentTopic && (
                  <div className="multi-agent-topic-meta">
                    <span>共 {currentTopic.articles} 篇文章 · {currentTopic.notes} 条笔记</span>
                    <button type="button" className="text-button" onClick={() => onOpenTopic(currentTopic.id)}>进入专题页<ArrowUpRight size={12} /></button>
                  </div>
                )}
                {selectedArticles.length > 0 && topicID && (
                  <button type="button" className="text-button multi-agent-merge-btn" disabled={savingTopic} onClick={() => void appendSelectedToTopic()}>
                    <FolderPlus size={12} />将当前勾选的 {selectedArticles.length} 篇文章并入此专题
                  </button>
                )}
              </div>
            )}
          </>
        )}

        {scope === "all" && (
          <p>自动从全馆 {history.length} 篇已保存文章中检索匹配段落并综合回答。</p>
        )}

        {topicMessage && <p className="multi-agent-notice" role="status">{topicMessage}</p>}
      </div>

      <div className="assistant-messages">
        <div className="multi-agent-quick-prompts">
          <span>一键分析指令</span>
          <div>
            {quickPrompts.map((item) => (
              <button
                key={item.label}
                type="button"
                className="multi-agent-prompt-pill"
                disabled={!canSubmit(item.prompt)}
                onClick={() => submitQuestion(item.prompt)}
              >
                <Sparkles size={11} />{item.label}
              </button>
            ))}
          </div>
        </div>

        {activeTask && (
          <div className="assistant-turn">
            <div className="assistant-question"><span>正在分析</span><p>{activeTask.title}</p></div>
            <div className="assistant-working" role="status"><LoaderCircle size={15} className="spinning" /><span>{activeTask.message}</span></div>
            {activeTask.reasoning && (
              <details className="assistant-reasoning" open>
                <summary>思考过程</summary>
                <pre>{activeTask.reasoning}</pre>
              </details>
            )}
          </div>
        )}

        {showingTopic && topicHistory.length > 1 && (
          <label className="multi-agent-history-select">
            历史专题问答
            <select value={selectedTopicReportID} onChange={(event) => setSelectedTopicReportID(event.target.value)}>
              {topicHistory.map((item) => (
                <option key={item.id} value={item.id}>{new Date(item.createdAt).toLocaleDateString("zh-CN")} · {item.question}</option>
              ))}
            </select>
          </label>
        )}

        {!showingTopic && researchHistory.length > 0 && (
          <label className="multi-agent-history-select">
            历史多文分析
            <select value={selectedResearchID} onChange={(event) => setSelectedResearchID(event.target.value)}>
              {researchHistory.map((item) => (
                <option key={item.id} value={item.id}>{item.kind === "compare" ? "多文对比" : "全馆检索"} · {item.question}</option>
              ))}
            </select>
          </label>
        )}

        {currentMarkdown ? (
          <article className="assistant-turn">
            <div className="assistant-question">
              <span>{showingTopic ? "专题分析问题" : "多文分析问题"}</span>
              <p>{currentTitle}</p>
            </div>
            <div className="assistant-answer">
              {currentMeta && <span className="assistant-turn-meta">{currentMeta}</span>}
              <div className="markdown-content">
                <Markdown skipHtml remarkPlugins={[remarkGfm]} components={{ img: () => null, table: ({ children }) => <div className="table-scroll"><table>{children}</table></div> }}>
                  {currentMarkdown}
                </Markdown>
              </div>
              {renderReferences(currentReferences)}
            </div>
          </article>
        ) : !activeTask && (
          <div className="assistant-empty">
            <MessageCircle size={22} strokeWidth={1.4} />
            <p>{scope === "selected" ? "勾选文章后点击上方「一键分析指令」" : scope === "topic" ? "选择专题后点击「一键分析指令」或输入问题" : "输入你想跨文章查找的问题"}</p>
            <span>Agent 会综合多篇文章的原文片段给出结论，并附上可点击跳转的原文依据。</span>
          </div>
        )}

        {error && <div className="error-message" role="alert"><span>{error}</span></div>}
      </div>

      <form className="assistant-composer" onSubmit={(event) => { event.preventDefault(); submitQuestion(); }}>
        <textarea
          aria-label="多文分析问题"
          data-testid="multi-agent-input"
          rows={3}
          maxLength={2000}
          value={question}
          disabled={!available || Boolean(activeTask)}
          onChange={(event) => setQuestion(event.target.value)}
          onKeyDown={handleKeyDown}
          placeholder={
            scope === "selected"
              ? selectedArticles.length >= 2
                ? `向已勾选的 ${selectedArticles.length} 篇文章提问…`
                : "请先在左侧列表勾选至少 2 篇文章…"
              : scope === "topic"
                ? `向专题「${currentTopic?.title || ""}」内的所有文章提问…`
                : "向全馆已保存的所有文章提问…"
          }
        />
        <div className="assistant-composer-actions">
          <span>Ctrl+Enter 发送</span>
          {activeTask ? (
            <button type="button" className="secondary-button" disabled={activeTask.canceling || activeTask.stage === "submitting"} onClick={() => void onCancel(activeTask.id)}>
              <Square size={13} />停止
            </button>
          ) : (
            <button type="submit" className="primary-button" data-testid="multi-agent-send" disabled={!canSubmit(question)}>
              <Send size={14} />发送分析
            </button>
          )}
        </div>
        {!available && <p className="assistant-configuration-help">请先在左下角「设置」中配置 AI 模型。</p>}
      </form>
    </aside>
  );
}
