import type { Analysis } from "./library";

const labels = { quality: "内容质量", relevance: "目标相关度", gain: "核心收获", readingPath: "建议重点读", limitations: "局限与注意" } as const;

export function ReadingAssessment({ analysis }: { analysis: Analysis }) {
  if (!analysis.assessment?.quality) return null;
  const { project, goal, focus, knowledge } = analysis.readingContext.preferences;
  const hasContext = Boolean(project || goal || focus || knowledge || analysis.readingContext.feedback.length > 0);
  return <section className="reading-assessment" data-testid="reading-assessment" aria-label="阅读评价">
    <dl>{Object.entries(labels).map(([key, label]) => <div key={key}><dt>{label}</dt><dd>{analysis.assessment[key as keyof typeof labels]}</dd></div>)}</dl>
    {hasContext && <details className="analysis-reading-context"><summary>本次分析参考的阅读目标</summary>{project && <p>项目：{project}</p>}{goal && <p>目标：{goal}</p>}{focus && <p>重点：{focus}</p>}{knowledge && <p>已有基础：{knowledge}</p>}{analysis.readingContext.feedback.length > 0 && <p>结合了近期 {analysis.readingContext.feedback.length} 条阅读反馈。</p>}</details>}
  </section>;
}
