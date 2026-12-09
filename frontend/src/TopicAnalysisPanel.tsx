import { useEffect, useRef, useState } from "react";
import { ArrowUpRight, MessageCircle, Sparkles } from "lucide-react";
import { errorMessage, Library } from "./library";
import type { HistoryItem, SourceReference, TopicReport, TopicReportItem, TopicWorkspace } from "./library";
import type { ClientTask } from "./useTasks";
import { taskFinished } from "./useTasks";
import { NoteMarkdown } from "./NoteEditor";

const findingLabels = { addition: "新增内容", overlap: "重复内容", difference: "做法与观点差异", uncertain: "需要验证" };

function References({ items, onSource }: { items: SourceReference[]; onSource: (id: string, block?: string) => void }) {
  return <div className="topic-references">{items.map((reference, index) => <article key={`${reference.articleId}:${reference.blockId}:${index}`}><button className="text-button" onClick={() => onSource(reference.articleId, reference.blockId)}>{reference.title}<ArrowUpRight size={12} /></button><blockquote>{reference.quote}</blockquote><p>{reference.note}</p></article>)}</div>;
}

export function TopicAnalysisPanel({ workspace, history, kind, tasks, available, initialReportID, onReportSelected, onQuestion, onNovelty, onCancel, onSource }: {
  workspace: TopicWorkspace;
  history: HistoryItem[];
  kind: "qa" | "novelty";
  tasks: ClientTask[];
  available: boolean;
  initialReportID: string;
  onReportSelected: (id: string) => void;
  onQuestion: (topicID: string, question: string) => string;
  onNovelty: (topicID: string, articleID: string) => string;
  onCancel: (id: string) => Promise<void>;
  onSource: (id: string, block?: string) => void;
}) {
  const [question, setQuestion] = useState("");
  const [targetID, setTargetID] = useState("");
  const [items, setItems] = useState<TopicReportItem[]>([]);
  const [selectedID, setSelectedID] = useState(initialReportID);
  const [report, setReport] = useState<TopicReport>();
  const [error, setError] = useState("");
  const [revision, setRevision] = useState(0);
  const seen = useRef(new Set(tasks.filter(taskFinished).map((task) => task.id)));
  const activeTask = tasks.find((task) => task.topicId === workspace.id && !taskFinished(task));

  useEffect(() => { setSelectedID(initialReportID); }, [initialReportID]);

  useEffect(() => {
    for (const task of tasks) {
      if (task.topicId !== workspace.id || !taskFinished(task) || seen.current.has(task.id)) continue;
      seen.current.add(task.id);
      setRevision((value) => value + 1);
      if (task.stage === "completed" && task.resultId && ((kind === "qa" && task.kind === "topic_qa") || (kind === "novelty" && task.kind === "novelty"))) { setSelectedID(task.resultId); onReportSelected(task.resultId); }
    }
  }, [tasks, workspace.id, kind]);
  useEffect(() => {
    let active = true;
    void Library.topicReports(workspace.id).then((found) => {
      if (!active) return;
      const matches = found.filter((item) => item.kind === kind);
      setItems(matches);
      if (!initialReportID && !selectedID && matches[0]) { setSelectedID(matches[0].id); onReportSelected(matches[0].id); }
    }).catch((error: unknown) => { if (active) setError(errorMessage(error)); });
    return () => { active = false; };
  }, [workspace.id, kind, revision]);
  useEffect(() => {
    if (!selectedID) { setReport(undefined); return; }
    let active = true;
    setReport(undefined);
    void Library.topicReport(selectedID).then((found) => {
      if (!active) return;
      if (found.topicId !== workspace.id || found.kind !== kind) { setSelectedID(""); return; }
      setReport(found); setError("");
    }).catch((error: unknown) => { if (active) setError(errorMessage(error)); });
    return () => { active = false; };
  }, [selectedID, workspace.id, kind]);

  function submit() {
    setError("");
    if (kind === "qa") onQuestion(workspace.id, question.trim());
    else onNovelty(workspace.id, targetID);
  }

  return <section className="topic-analysis-panel" data-testid={`topic-${kind}`}>
    <div className="topic-analysis-intro"><h2>{kind === "qa" ? "专题问答" : "新增阅读价值"}</h2><p>{kind === "qa" ? "结合此专题内的文章与关联笔记回答问题，并附上原文依据。" : "与专题内已读完的文章对比，找出本文的新增内容、重复部分与观点差异。"}</p></div>
    <form className="topic-question-form" onSubmit={(event) => { event.preventDefault(); submit(); }}>
      {kind === "qa" ? <label>你的问题<textarea data-testid="topic-question" rows={3} maxLength={2000} value={question} disabled={Boolean(activeTask) || workspace.archived} onChange={(event) => setQuestion(event.target.value)} placeholder="例如：这些文章中的并发任务如何取消？实现时需要检查哪些结果？" /></label> : <label>待判断的文章<select data-testid="novelty-target" value={targetID} disabled={Boolean(activeTask) || workspace.archived} onChange={(event) => setTargetID(event.target.value)}><option value="">选择此专题中的文章</option>{history.map((article) => <option value={article.id} key={article.id}>{article.title}</option>)}</select></label>}
      <div className="topic-question-actions"><span>{workspace.archived ? "恢复专题后可提交分析" : `${workspace.articles} 篇关联文章 · ${workspace.notes} 条关联笔记`}</span><button className="primary-button" data-testid={kind === "qa" ? "submit-topic-question" : "submit-novelty"} disabled={!available || Boolean(activeTask) || workspace.archived || (kind === "qa" ? !question.trim() : !targetID)}>{kind === "qa" ? <MessageCircle size={14} /> : <Sparkles size={14} />}{kind === "qa" ? "发送问题" : "判断新增价值"}</button></div>
    </form>
    {activeTask && <div className="topic-active-task" data-testid="topic-active-task"><span>{activeTask.message}</span><button className="text-button" disabled={activeTask.canceling || activeTask.stage === "submitting"} onClick={() => void onCancel(activeTask.id).catch((error: unknown) => setError(errorMessage(error)))}>停止分析</button>{activeTask.reasoning && <details><summary>思考过程</summary><pre>{activeTask.reasoning}</pre></details>}</div>}
    <div className="topic-report-history"><label>历史记录<select data-testid="topic-report-history" value={selectedID} onChange={(event) => { setSelectedID(event.target.value); onReportSelected(event.target.value); }}><option value="">选择历史记录</option>{items.map((item) => <option key={item.id} value={item.id}>{new Date(item.createdAt).toLocaleString("zh-CN")} · {item.question}</option>)}</select></label></div>
    {report && <article className="topic-report" data-testid="topic-report" data-report-id={report.id}><header><span>{report.modelName} · {new Date(report.createdAt).toLocaleString("zh-CN")}</span><h3>{report.kind === "qa" ? report.question : report.materials.find((item) => item.articleId === report.articleId)?.title}</h3></header>
      <details className="topic-report-scope" data-testid="topic-report-scope"><summary>参考范围 · {report.materials.length} 篇文章 · {report.sourceBlocks} 处原文</summary><p>学习目标：{report.topic.goal}</p>{report.materials.map((material) => <button className="text-button" key={material.articleId} onClick={() => onSource(material.articleId)}>{material.title}<ArrowUpRight size={12} /></button>)}{report.kind === "novelty" && <><p>已对照专题内 {report.priors.length} 篇已读文章（共 {report.eligiblePriors} 篇可选）：</p>{report.priors.map((prior) => <p key={prior.articleId}><strong>{prior.title}</strong> · {prior.basis}</p>)}</>}{report.notes.length > 0 && <details><summary>参考的个人笔记（{report.notes.length} 条）</summary>{report.notes.map((note) => <div key={note.id}><strong>{note.title}</strong><p>{note.markdown}</p></div>)}</details>}</details>
      <NoteMarkdown content={report.markdown} />
      {report.findings.map((finding, index) => <section className="novelty-finding" data-testid="novelty-finding" data-kind={finding.kind} key={index}><span>{findingLabels[finding.kind]}</span><h4>{finding.title}</h4><p>{finding.explanation}</p><div className="novelty-evidence-pair"><div><h5>本文依据</h5><References items={finding.targetReferences} onSource={onSource} /></div><div><h5>已读文章依据</h5>{finding.priorReferences.length ? <References items={finding.priorReferences} onSource={onSource} /> : <p>无直接对应的旧文段落</p>}</div></div></section>)}
      {report.kind === "qa" && report.references.length > 0 && <details className="topic-source-details" open><summary>原文依据 · {report.references.length} 处</summary><References items={report.references} onSource={onSource} /></details>}
    </article>}
    {!report && !selectedID && <p className="topic-empty">{kind === "qa" ? "输入具体问题，结合专题文章与笔记获取解答。" : "先将已读完的文章标记为「已读完」，即可作为同专题新文章的对照基准。"}</p>}
    {error && <p className="error-message" role="alert">{error}</p>}
  </section>;
}
