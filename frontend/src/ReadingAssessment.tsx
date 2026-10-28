import type { Analysis } from "./library";

const labels = { quality: "文章质量", relevance: "与当前目标的关系", gain: "可以获得的方法", readingPath: "重点阅读位置", limitations: "应用条件与限制" } as const;

export function ReadingAssessment({ analysis }: { analysis: Analysis }) {
  if (!analysis.assessment?.quality) return null;
  return <section className="reading-assessment" data-testid="reading-assessment" aria-label="阅读评价">
    <dl>{Object.entries(labels).map(([key, label]) => <div key={key}><dt>{label}</dt><dd>{analysis.assessment[key as keyof typeof labels]}</dd></div>)}</dl>
    <details className="analysis-reading-context"><summary>生成时的阅读目标与反馈</summary><p>{analysis.readingContext.preferences.project || "未设置项目"}</p><p>{analysis.readingContext.preferences.goal || "未设置阅读目标"}</p><p>{analysis.readingContext.preferences.focus || "未设置关注方法"}</p><p>用户确认的已有知识：{analysis.readingContext.preferences.knowledge || "未提供"}</p><p>参考了 {analysis.readingContext.feedback.length} 条明确反馈。收藏和浏览记录不会被视为已经掌握。</p></details>
  </section>;
}
