// 渲染取证专用 mock：为 Playwright 截图提供稳定的假数据，不参与构建产物。
// 数据结构与 src/library.ts 的接口一一对应，内容为虚构样例。

const now = new Date();
function daysAgo(days: number): string {
  const date = new Date(now.getTime() - days * 86400000);
  return date.toISOString();
}

export const configuration = {
  ready: true,
  missing: [],
  baseUrl: "https://api.example.com/v1/chat/completions",
  modelName: "glm-4.7-flash",
  dataDir: "C:\\Users\\reader\\AppData\\Roaming\\InsightLens",
  maxImages: 20,
  maxConcurrentImports: 2,
  maxConcurrentAnalyses: 2,
  chatContextCharacters: 24000,
  chatMaxOutputTokens: 16384,
  appVersion: "0.4.0",
};

export const categories = [
  { id: "frontend", label: "前端工程" },
  { id: "backend", label: "后端架构" },
  { id: "database", label: "数据库" },
  { id: "ai", label: "AI 工程" },
  { id: "efficiency", label: "工程效能" },
];

export const preferences = {
  displayName: "老韩",
  background: "后端工程师，边做项目边学习，主要写 Go 和一点 React",
  interests: ["Go", "性能优化", "前端工程化"],
  depth: "practical",
  project: "InsightLens 阅读馆",
  goal: "把公众号技术文章按价值分流，沉淀可复用的工程方法",
  focus: "Go 性能、并发模型、前端工程化",
  knowledge: "熟悉 React，了解 Go 基础与常见调优手段",
};

export const history = [
  {
    id: "a1", title: "把 P99 从 800ms 压到 90ms：一次 Go 网关的调优实录", author: "字节技术团队", sourceUrl: "https://mp.weixin.qq.com/s/example1",
    createdAt: daysAgo(1), readingVerdict: "read",
    reason: "与当前网关改造目标直接相关：pprof 定位、连接池参数与 GC 调整都有可复现步骤，证据充分。",
    imageCount: 6, analysisCount: 2, favorited: true, favoritedAt: daysAgo(1),
    classification: { category: "backend", tags: ["Go", "性能优化", "P99"] },
  },
  {
    id: "a2", title: "SQLite 在我们生产环境的五年：一次保守选择的复盘", author: "偶数技术", sourceUrl: "https://mp.weixin.qq.com/s/example2",
    createdAt: daysAgo(2), readingVerdict: "skim",
    reason: "单机嵌入式存储的经验可以参考，但当前项目没有替换 SQLite 的计划，重点看运维边界一节即可。",
    imageCount: 3, analysisCount: 1, favorited: false, favoritedAt: "",
    classification: { category: "database", tags: ["SQLite", "运维"] },
  },
  {
    id: "a3", title: "React 19 编译器到底做了什么：从 memo 到自动记忆化", author: "前端早读课", sourceUrl: "https://mp.weixin.qq.com/s/example3",
    createdAt: daysAgo(3), readingVerdict: "read",
    reason: "直接对应阅读馆前端的升级计划，编译器行为、失效条件与迁移注意点讲得清楚，值得精读。",
    imageCount: 9, analysisCount: 1, favorited: false, favoritedAt: "",
    classification: { category: "frontend", tags: ["React", "编译器"] },
  },
  {
    id: "a4", title: "我们删掉了 80% 的 Kubernetes YAML：平台工程的减法", author: "云原生周刊", sourceUrl: "https://mp.weixin.qq.com/s/example4",
    createdAt: daysAgo(5), readingVerdict: "skip",
    reason: "叙事为主，缺少可执行的迁移步骤；当前没有 K8s 平台化需求，需要时再回来找引用。",
    imageCount: 2, analysisCount: 1, favorited: false, favoritedAt: "",
    classification: { category: "efficiency", tags: ["Kubernetes", "平台工程"] },
  },
  {
    id: "a5", title: "线上事故复盘：一次连接池耗尽引发的连锁雪崩", author: "美团技术团队", sourceUrl: "https://mp.weixin.qq.com/s/example5",
    createdAt: daysAgo(8), readingVerdict: "read",
    reason: "完整的故障时间线与熔断取舍，正好补充当前项目对超时与重试边界的思考，建议精读第二、四节。",
    imageCount: 4, analysisCount: 1, favorited: true, favoritedAt: daysAgo(7),
    classification: { category: "backend", tags: ["事故复盘", "连接池", "熔断"] },
  },
  {
    id: "a6", title: "向量数据库选型实录：从需求清单到压测数据", author: "AI 工程师笔记", sourceUrl: "https://mp.weixin.qq.com/s/example6",
    createdAt: daysAgo(12), readingVerdict: "skim",
    reason: "压测方法可以参考，但选型结论依赖其业务规模；等检索功能真正动工时再细看数据部分。",
    imageCount: 11, analysisCount: 1, favorited: false, favoritedAt: "",
    classification: { category: "ai", tags: ["向量数据库", "选型"] },
  },
  {
    id: "a7", title: "别再抄架构图了：图不等于架构", author: "软件真相", sourceUrl: "https://mp.weixin.qq.com/s/example7",
    createdAt: daysAgo(15), readingVerdict: "",
    reason: "",
    imageCount: 5, analysisCount: 0, favorited: false, favoritedAt: "",
    classification: { category: "", tags: [] },
  },
  {
    id: "a8", title: "TypeScript 7 原生编译器上手：快在哪里", author: "前端早读课", sourceUrl: "https://mp.weixin.qq.com/s/example8",
    createdAt: daysAgo(19), readingVerdict: "skim",
    reason: "迁移成本与收益的量化数据有用，API 细节等正式迁移时再查官方文档。",
    imageCount: 1, analysisCount: 1, favorited: false, favoritedAt: "",
    classification: { category: "", tags: ["TypeScript", "构建工具"] },
  },
];

const originalMarkdown = `排队过多、GC 抖动、连接池配置失当，往往在流量上涨时一起出现。这篇文章记录我们在网关改造中把 P99 从 800ms 压到 90ms 的完整过程：如何用数据定位主因，以及每个改动的量化收益。

## 先建立可对比的基线

调优最忌讳没有基线。我们先用压测工具固化了三条曲线：P50 / P99 / 错误率，采样间隔 10 秒，持续 30 分钟。所有后续改动都回到同一套基线验证，避免「感觉变快了」这种结论。

## 第一步：pprof 找出真正的热点

上线前抓了 30 秒的 CPU profile，结果和猜的完全不一样。耗时大头不在业务逻辑，而在序列化：

\`\`\`go
// 改造前：每个请求两次完整序列化
func handle(w http.ResponseWriter, r *http.Request) {
    payload := buildPayload(r)
    raw, _ := json.Marshal(payload)
    cache.Set(key, raw)
    // ...又从缓存读回、反序列化、再序列化返回
}
\`\`\`

把缓存层改成存对象指针、仅出口处序列化一次后，CPU 占用下降 18%，P99 从 800ms 降到 610ms。

## 第二步：连接池参数是隐形天花板

数据库连接池默认配置在小流量下毫无问题，QPS 上到 4000 之后等待连接的队列开始堆积。调整后的参数：

| 参数 | 默认值 | 调整后 | P99 变化 |
|---|---|---|---|
| MaxOpenConns | 25 | 64 | -95ms |
| MaxIdleConns | 2 | 64 | -112ms |
| ConnMaxLifetime | 无限 | 15min | -38ms |

> 连接池不是越大越好。我们压到 128 时，数据库端的行锁等待反而把 P99 抬回去了。64 是这台机器的甜点，不是通用结论。

## 第三步：把 GC 的抖动摊平

GOGC 默认 100，堆在 2× 之间震荡，每次标记都会造成几毫秒的停顿堆积。改用 GOMEMLIMIT=4GiB + GOGC=200 后，GC 频率下降约 40%，P99 再降 90ms。

![压测期间的延迟曲线](insightlens-image:img1)

## 结果与仍然存在的问题

三步做完，P99 稳定在 90ms 附近，机器数量没有增加。仍然没解决的是长尾里的慢查询：少量未走索引的请求单独贡献了 P99.9。这是下一个循环的事。

调优的本质不是技巧堆砌，而是让每个改动都带着数字进出。`;

const articleBlocks = [
  { id: "b1", kind: "paragraph", text: "排队过多、GC 抖动、连接池配置失当，往往在流量上涨时一起出现。这篇文章记录我们在网关改造中把 P99 从 800ms 压到 90ms 的完整过程：如何用数据定位主因，以及每个改动的量化收益。" },
  { id: "b2", kind: "paragraph", text: "调优最忌讳没有基线。我们先用压测工具固化了三条曲线：P50 / P99 / 错误率，采样间隔 10 秒，持续 30 分钟。所有后续改动都回到同一套基线验证，避免「感觉变快了」这种结论。" },
  { id: "b3", kind: "code", text: "func handle(w http.ResponseWriter, r *http.Request) {\n    payload := buildPayload(r)\n    raw, _ := json.Marshal(payload)\n    cache.Set(key, raw)\n}" },
  { id: "b4", kind: "paragraph", text: "把缓存层改成存对象指针、仅出口处序列化一次后，CPU 占用下降 18%，P99 从 800ms 降到 610ms。" },
  { id: "b5", kind: "table", text: "MaxOpenConns 25→64：-95ms；MaxIdleConns 2→64：-112ms；ConnMaxLifetime 无限→15min：-38ms" },
  { id: "b6", kind: "quote", text: "连接池不是越大越好。我们压到 128 时，数据库端的行锁等待反而把 P99 抬回去了。64 是这台机器的甜点，不是通用结论。" },
  { id: "b7", kind: "paragraph", text: "改用 GOMEMLIMIT=4GiB + GOGC=200 后，GC 频率下降约 40%，P99 再降 90ms。" },
  { id: "b8", kind: "paragraph", text: "三步做完，P99 稳定在 90ms 附近，机器数量没有增加。仍然没解决的是长尾里的慢查询：少量未走索引的请求单独贡献了 P99.9。这是下一个循环的事。" },
  { id: "b9", kind: "paragraph", text: "调优的本质不是技巧堆砌，而是让每个改动都带着数字进出。" },
];

const cardAnalysis = {
  mode: "card",
  assessment: {
    quality: "实测数据完整，三处改动均有对照基线；结论谨慎，未夸大通用性。",
    relevance: "与「把公众号技术文章按价值分流」的目标高度相关：pprof 定位与连接池参数可直接用于当前网关改造。",
    gain: "可得方法：基线固化流程、连接池压测找甜点、GOMEMLIMIT 与 GOGC 的配合。",
    readingPath: "精读「第一步」与「第二步」；第三步 GC 段落了解参数含义即可。",
    limitations: "数据来自单一机型与业务形态，参数不可直接照搬；未覆盖 HTTP/2 连接复用场景。",
  },
  readingContext: { preferences, feedback: [] },
  id: "an-card-1", articleId: "a1", contentHash: "hash-a1",
  markdown: `## 文章质量\n实测数据完整，三处改动均有对照基线，结论谨慎，未夸大通用性。\n\n## 与你的目标\n与当前网关改造目标直接相关：pprof 定位、连接池参数与 GC 调整都有可复现步骤。\n\n## 可以获得\n基线固化流程、连接池压测找甜点、GOMEMLIMIT 与 GOGC 的配合方式。\n\n## 重点阅读\n「第一步」的 profile 对比与「第二步」的参数表。\n\n## 限制\n单一机型与业务形态，参数不可直接照搬。`,
  readingVerdict: "read",
  reason: "与当前网关改造目标直接相关：pprof 定位、连接池参数与 GC 调整都有可复现步骤，证据充分。",
  evidence: [
    { blockId: "b2", quote: "所有后续改动都回到同一套基线验证，避免「感觉变快了」这种结论。", note: "基线方法：改动必须带数字进出。" },
    { blockId: "b5", quote: "MaxOpenConns 25→64：-95ms；MaxIdleConns 2→64：-112ms", note: "连接池参数的量化收益表。" },
    { blockId: "b6", quote: "连接池不是越大越好。我们压到 128 时，数据库端的行锁等待反而把 P99 抬回去了。", note: "参数甜点依赖机型，不可照搬。" },
  ],
  classification: { category: "backend", tags: ["Go", "性能优化", "P99"] },
  imagesAnalyzed: 0, modelName: "glm-4.7-flash", createdAt: daysAgo(1),
};

const deepAnalysis = {
  mode: "report",
  assessment: cardAnalysis.assessment,
  readingContext: { preferences, feedback: [] },
  id: "an-deep-1", articleId: "a1", contentHash: "hash-a1",
  markdown: `## 主题与定位\n一篇 Go 网关性能调优实录，核心方法：先固化基线，再用 profile 定位主因，逐项改动并量化收益。\n\n## 方法拆解\n文章的调优循环分三步：\n\n1. **基线**：P50 / P99 / 错误率三条曲线，30 分钟采样；\n2. **定位**：CPU profile 显示热点在重复序列化而非业务逻辑；\n3. **逐项验证**：序列化合并（-190ms）、连接池参数（-112ms 起）、GC 参数（-90ms）。\n\n每一步都回到同一基线对比，这是全文最值得复用的纪律。\n\n## 适用条件\n需要可压测的入口、可观测的指标面板；对无法复现流量的内部系统，第一步成本会明显上升。\n\n## 证据与局限\n三处改动都有对照数据，但样本只有一台机型与一种业务形态。作者自己也指出长尾慢查询未解决（P99.9 由未走索引的请求贡献）。\n\n## 下一步尝试\n在 InsightLens 的模型请求路径上套用同一循环：先固化「分析一篇 8 万字文章」的基线，再看序列化与连接复用的热点。`,
  readingVerdict: "read",
  reason: "与当前网关改造目标直接相关：pprof 定位、连接池参数与 GC 调整都有可复现步骤，证据充分。",
  evidence: [
    { blockId: "b1", quote: "这篇文章记录我们在网关改造中把 P99 从 800ms 压到 90ms 的完整过程", note: "文章主旨句。" },
    { blockId: "b2", quote: "所有后续改动都回到同一套基线验证", note: "方法核心：基线纪律。" },
    { blockId: "b4", quote: "把缓存层改成存对象指针、仅出口处序列化一次后，CPU 占用下降 18%", note: "第一处改动的量化收益。" },
    { blockId: "b6", quote: "64 是这台机器的甜点，不是通用结论", note: "作者明确限定结论边界。" },
    { blockId: "b7", quote: "改用 GOMEMLIMIT=4GiB + GOGC=200 后，GC 频率下降约 40%", note: "第三处改动的量化收益。" },
    { blockId: "b8", quote: "仍然没解决的是长尾里的慢查询：少量未走索引的请求单独贡献了 P99.9", note: "未解决项，避免误以为全部完成。" },
  ],
  classification: { category: "backend", tags: ["Go", "性能优化", "P99"] },
  imagesAnalyzed: 0, modelName: "glm-4.7-flash", createdAt: daysAgo(1),
};

const entries: Record<string, unknown> = {
  a1: {
    article: {
      id: "a1", title: "把 P99 从 800ms 压到 90ms：一次 Go 网关的调优实录", author: "字节技术团队",
      sourceUrl: "https://mp.weixin.qq.com/s/example1", publishedAt: "2026-10-30", markdown: originalMarkdown,
      blocks: articleBlocks,
      images: [{
        id: "img1", url: "https://mmbiz.qpic.cn/example.png", alt: "压测期间的延迟曲线", mime: "image/svg+xml",
        dataUrl: "data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHdpZHRoPSI2NDAiIGhlaWdodD0iMzIwIj48cmVjdCB3aWR0aD0iNjQwIiBoZWlnaHQ9IjMyMCIgZmlsbD0iI2Y1ZjJlYSIvPjxwb2x5bGluZSBwb2ludHM9IjIwLDI4MCAxNjAsMjcwIDI4MCwyNTAgMzYwLDIxMCA0NDAsMTYwIDUyMCwxMjAgNjIwLDkwIiBmaWxsPSJub25lIiBzdHJva2U9IiMzMTU0OGYiIHN0cm9rZS13aWR0aD0iMyIvPjx0ZXh0IHg9IjMyIiB5PSI0MCIgZm9udC1zaXplPSIxNCIgZmlsbD0iIzZlNmE1ZSI+UFE5IOaVsOaNruW9lSAo6KeE5YiZKTwvdGV4dD48L3N2Zz4=",
      }],
      contentHash: "hash-a1", createdAt: daysAgo(1),
    },
    analyses: [deepAnalysis, cardAnalysis],
    favorited: true,
    classification: { category: "backend", tags: ["Go", "性能优化", "P99"] },
    feedback: { value: "useful", note: "基线纪律这条直接用在了网关改造上。" },
  },
};

for (const item of history.slice(1)) {
  entries[item.id] = {
    article: {
      id: item.id, title: item.title, author: item.author, sourceUrl: item.sourceUrl,
      publishedAt: "", markdown: `# ${item.title}\n\n（mock 简化正文）${item.reason || "尚未生成阅读卡。"}`, blocks: [],
      images: [], contentHash: `hash-${item.id}`, createdAt: item.createdAt,
    },
    analyses: [], favorited: item.favorited,
    classification: item.classification, feedback: { value: "", note: "" },
  };
}

export const readerProfile = {
  preferences,
  statistics: { articles: 8, favorites: 2, analyzed: 7, reading: 1, read: 3, revisit: 1, notes: 6, openQuestions: 2, openActions: 3, masteredRecords: 1, verifiedPractices: 2 },
  topics: [
    { category: "backend", articles: 3, favorites: 2, read: 2 },
    { category: "frontend", articles: 2, favorites: 0, read: 1 },
    { category: "database", articles: 1, favorites: 0, read: 0 },
  ],
  tags: [
    { name: "Go", articles: 3, favorites: 2, notes: 2 },
    { name: "性能优化", articles: 2, favorites: 2, notes: 1 },
    { name: "React", articles: 2, favorites: 0, notes: 1 },
  ],
  recentNotes: [
    { id: "n1", articleId: "a1", articleTitle: "把 P99 从 800ms 压到 90ms", title: "把基线纪律搬到 InsightLens", kind: "action", completed: false, updatedAt: daysAgo(1) },
    { id: "n2", articleId: "a5", articleTitle: "线上事故复盘", title: "连接池上限与熔断的取舍", kind: "note", completed: true, updatedAt: daysAgo(6) },
  ],
  feedback: [{ articleId: "a1", articleTitle: "把 P99 从 800ms 压到 90ms", feedback: { value: "useful", note: "基线纪律直接可用。" } }],
  review: [{ id: "a2", title: "SQLite 在我们生产环境的五年", status: "revisit", updatedAt: daysAgo(2) }],
  createdAt: daysAgo(60),
};

function taskStub(kind: string, articleId = "", title = ""): Record<string, unknown> {
  return { id: "mock-task", kind, sourceUrl: "", articleId, title, stage: "completed", message: "", error: "", seq: 1, resultId: "" };
}

// 方法名与 Go 侧 mygo.Bind 暴露的一致；未覆盖的方法返回 null，由调用方按需补充。
function route(method: string, args: unknown[]): unknown {
  switch (method) {
    case "Desktop.ClipboardURL": return "https://mp.weixin.qq.com/s/clipboard-demo";
    case "Library.Configuration": return configuration;
    case "Library.Categories": return categories;
    case "Library.List": return (globalThis as Record<string, unknown>).__MOCK_EMPTY_LIST__ ? [] : history;
    case "Library.Get": return entries[String(args[0])] ?? null;
    case "Library.ReadingPreferences": return preferences;
    case "Library.SaveReadingPreferences": return null;
    case "Library.ReaderProfile": return readerProfile;
    case "Library.ChatHistory": return [];
    case "Library.ChatMemories": return [];
    case "Library.NoteTags": return [];
    case "Library.PracticeRuns": return [];
    case "Library.ReadingNotes": return { items: [], total: 0, hasMore: false };
    case "Library.Tasks": return [];
    case "Library.ReadingState": return { articleId: String(args[0]), status: "read", updatedAt: daysAgo(1) };
    case "Library.SetReadingState": return { articleId: String(args[0]), status: String(args[1]), updatedAt: daysAgo(0) };
    case "Library.StartImport": return taskStub("import", "", String(args[1]));
    case "Library.StartAnalysis": return taskStub("analyze", String(args[1]));
    case "Library.StartReadingCard": return taskStub("card", String(args[1]));
    case "Library.StartClassification": return taskStub("classify", String(args[1]));
    default: return null;
  }
}

export function installMock(): void {
  const runtime = {
    call: (method: string, ...args: unknown[]) => Promise.resolve(route(method, args)),
    on: () => () => {},
    once: () => () => {},
    channel: () => () => {},
  };
  (globalThis as unknown as Record<string, unknown>).mygo = runtime;
}
