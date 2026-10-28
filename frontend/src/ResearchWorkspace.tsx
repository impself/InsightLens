import { useEffect, useRef, useState } from "react";
import Markdown from "react-markdown";
import remarkGfm from "remark-gfm";
import { ArrowLeft, Quote, Search } from "lucide-react";
import { Library } from "./library";
import type { HistoryItem, ResearchItem, ResearchReport, SourcePassage, SourceSearch } from "./library";

interface ResearchWorkspaceProps {
  history: HistoryItem[];
  selectedIDs: string[];
  reportID: string;
  completedTasks: string;
  available: boolean;
  busy: boolean;
  onStart: (question: string, ids: string[]) => void;
  onSelectReport: (id: string) => void;
  onOpenReference: (articleID: string, blockID: string) => void;
  onBack: () => void;
}

export function ResearchWorkspace({ history, selectedIDs, reportID, completedTasks, available, busy, onStart, onSelectReport, onOpenReference, onBack }: ResearchWorkspaceProps) {
  const [question, setQuestion] = useState("");
  const [compare, setCompare] = useState(selectedIDs.length >= 2);
  const [local, setLocal] = useState<SourceSearch | null>(null);
  const [report, setReport] = useState<ResearchReport | null>(null);
  const [reports, setReports] = useState<ResearchItem[]>([]);
  const [searching, setSearching] = useState(false);
  const [error, setError] = useState("");
  const localRequest = useRef(0);
  const articleIDs = new Set(history.map((item) => item.id));
  const selected = history.filter((item) => selectedIDs.includes(item.id));

  useEffect(() => {
    let active = true;
    void Library.researchHistory().then((items) => { if (active) setReports(items); }).catch((error: unknown) => { if (active) setError(String(error)); });
    return () => { active = false; };
  }, [completedTasks]);

  useEffect(() => {
    let active = true;
    localRequest.current++;
    setSearching(false);
    setReport(null);
    setLocal(null);
    setError("");
    if (reportID) void Library.research(reportID).then((result) => {
      if (active) { setReport(result); setQuestion(result.question); }
    }).catch((error: unknown) => { if (active) setError(String(error)); });
    return () => { active = false; };
  }, [reportID]);

  useEffect(() => () => { localRequest.current++; }, []);

  async function search() {
    const request = ++localRequest.current;
    setSearching(true);
    setError("");
    try {
      const found = await Library.searchSources(question.trim());
      if (request === localRequest.current) setLocal(found);
    } catch (error) {
      if (request === localRequest.current) setError(error instanceof Error ? error.message : String(error));
    } finally {
      if (request === localRequest.current) setSearching(false);
    }
  }

  function start() {
    localRequest.current++;
    setSearching(false);
    setLocal(null);
    setError("");
    onStart(question.trim(), compare ? selected.map((item) => item.id) : []);
  }

  function selectReport(id: string) {
    localRequest.current++;
    setSearching(false);
    setLocal(null);
    onSelectReport(id);
  }

  function sourceButton(source: SourcePassage, text: string) {
    return <button className="text-button" data-testid="open-research-source" disabled={!articleIDs.has(source.articleId)} onClick={() => onOpenReference(source.articleId, source.blockId)}><Quote size={13} />{articleIDs.has(source.articleId) ? text : "原文已移除，引用快照继续保留"}</button>;
  }

  return <section className="research-workspace" data-testid="research-workspace">
    <header><button className="text-button" onClick={onBack}><ArrowLeft size={14} />返回文章列表</button><h1>查找资料与比较文章</h1><p>通过关键词查找完整正文，或让模型根据保存的原文回答问题。</p></header>
    <form className="research-form" onSubmit={(event) => { event.preventDefault(); start(); }}>
      <label>要解决的问题或正文关键词<textarea data-testid="research-question" rows={3} maxLength={2000} value={question} onChange={(event) => setQuestion(event.target.value)} placeholder="例如：哪些文章介绍了多个任务的验证方法？" /></label>
      <label className="research-scope">分析范围<select data-testid="research-scope" value={compare ? "compare" : "research"} onChange={(event) => setCompare(event.target.value === "compare")}><option value="research">从全部已保存正文检索</option><option value="compare" disabled={selected.length < 2}>比较已选择的 {selected.length} 篇文章</option></select></label>
      {compare && <ul className="research-selection">{selected.map((item) => <li key={item.id}>{item.title}</li>)}</ul>}
      <div className="research-form-actions"><button className="primary-button" type="submit" data-testid="start-research" disabled={!question.trim() || busy || !available || (compare && selected.length < 2)}><Search size={15} />{compare ? "比较选中文章" : "按问题查找"}</button><button className="secondary-button" type="button" data-testid="search-sources" onClick={() => void search()} disabled={!question.trim() || question.trim().length > 200 || searching}>仅查找正文关键词</button></div>
      <p className="research-help">关键词检索在本机执行；按问题查找会将问题交给模型生成关键词，再分析命中的原文。文章比较会发送所选文章的正文。默认不联网核查外部资料。</p>
    </form>
    {error && <p role="alert" className="error-message">{error}</p>}
    {searching && <p role="status">正在查询本机正文</p>}
    {busy && <p className="research-processing" role="status">正在处理资料，可查看上方任务进度，或继续阅读其他文章。</p>}
    {local && <section className="source-search-results" data-testid="source-search-results"><h2>正文匹配 · {local.total} 处</h2><p>每篇最多显示六处，合计最多六十处。</p>{local.passages.length === 0 && <p>没有找到匹配正文，可以更换具体关键词。</p>}{local.passages.map((source) => <article key={`${source.articleId}:${source.blockId}`}><h3>{source.title}</h3><blockquote>{source.text}</blockquote>{sourceButton(source, "打开对应原文")}</article>)}</section>}
    {!local && report && <article className="research-report" data-testid="research-report"><header><span>{report.kind === "compare" ? "文章比较" : "问题检索"}</span><h2>{report.question}</h2><p>{report.modelName} · {new Date(report.createdAt).toLocaleString("zh-CN")}</p><p>本次提供 {report.sourceCount} 处原文，正文匹配合计 {report.totalMatches} 处。{report.keywords.length > 0 && `关键词：${report.keywords.join("、")}`}</p></header><div className="markdown-content"><Markdown skipHtml remarkPlugins={[remarkGfm]} components={{ img: () => null, table: ({ children }) => <div className="table-scroll"><table>{children}</table></div> }}>{report.markdown}</Markdown></div><section className="research-references"><h3>原文依据 · {report.references.length} 处</h3>{report.references.map((reference, index) => <article key={`${reference.articleId}:${reference.blockId}:${index}`}><h4>依据 {index + 1} · {reference.title}</h4><blockquote>{reference.quote}</blockquote><p>{reference.note}</p>{sourceButton(reference, "查看原文位置")}</article>)}</section></article>}
    <details className="research-history" open><summary>已保存的问题与比较 · {reports.length} 项</summary>{reports.length === 0 && <p>生成结果后，会在这里保留原文依据与回答。</p>}<ul>{reports.map((item) => <li key={item.id}><button data-testid="research-history-item" aria-pressed={reportID === item.id} onClick={() => selectReport(item.id)}>{item.kind === "compare" ? "文章比较" : "问题检索"} · {item.question}</button><time>{new Date(item.createdAt).toLocaleDateString("zh-CN")}</time></li>)}</ul></details>
  </section>;
}
