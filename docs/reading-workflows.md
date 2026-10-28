# 阅读目标、资料检索与阅读卡

更新日期：2026-10-28。

## 阅读目标与明确反馈

设置中的 `ReadingPreferences` 包含 `project`、`goal`、`focus`、`knowledge`。每项最多 1500 个字符，允许清空；`knowledge` 由用户明确填写。文章反馈 `ReadingFeedback` 包含 `value` 与 `note`，说明最多 1000 个字符，选项为 `useful`、`not_useful`、`misjudged`、`mastered` 或空值。

`reading_preferences` 保存一份设置，`reading_feedback` 按文章保存明确反馈并关联删除。生成阅读卡、完整报告或资料分析时，读取当前设置与最近二十条非空反馈。反馈只包含文章标题、反馈选项与用户说明，用于解释需求；收藏记录不会被当成已经掌握。

`ReadingContext` 随每份新报告保存。修改设置不会改变已有报告。`assessment` 分别提供文章质量、目标关系、可获得的方法、阅读位置、限制，所有字段必须非空。界面可以查看生成时使用的背景。

## 阅读卡与完整报告

`StartImport` 保存文章后生成 `mode=card` 的阅读卡；`StartReadingCard` 为已有文章重新生成阅读卡。卡片提示词要求 150 至 300 个中文字符及一至三条引用，完整报告由 `StartAnalysis` 明确触发，标记为 `mode=deep`。

两种结果使用同一个远程服务与引用校验过程，保存在 `analyses` 中。历史报告通过选择器切换，复制操作使用所选报告编号。没有 `mode` 的既有报告按完整报告展示。阅读卡属于已有分析记录，已有分析数量与待分析范围均据此计算。

`Desktop.ClipboardURL` 在用户点击按钮后读取系统剪贴板，只接受完整 HTTPS 公众号链接；读取后填入输入框，由用户提交导入。

## 正文检索与问题回答

`Library.SearchSources` 在本机按完整关键词查询已保存的 `blocks`。SQL 使用 SQLite 的 JSON 查询与窗口函数，返回原文全文片段、文章编号、片段编号、内容版本和来源标题。每篇最多六处，合计最多六十处，按关键词命中数排序；`total` 为限制数量前的全部匹配片段数。每次关键词最多 200 个字符。

`StartResearch` 接受最多 2000 个字符的问题。未提供文章编号时，模型把问题转换为二至八个具体关键词，使用 [gse](https://github.com/go-ego/gse) `v1.1.0` 的搜索分词模式补充复合词中的技术名称和中文词语，去除重复项与停用词，最多保留六十四项。词典随程序嵌入，只初始化一次；互斥锁保护并行调用。构建脚本把分词依赖的许可文件复制到 `build/licenses/`。

程序用这些词语查询本机正文，再基于命中片段回答。界面显示本次实际关键词、提供片段数和总匹配数；回答不保证覆盖全部相关资料。无命中时直接保存明确的资料不足说明。

比较模式要求选择二至五篇不同文章，读取其全部正文片段，不读取图片。一次提供的正文合计最多 120000 个 Unicode 字符，超出时返回明确错误。比较结果要求每篇文章均提供依据。

`internal/model/prompts/library-research.md` 控制回答结构。模型返回 Markdown 和引用；程序使用文章编号与片段编号的组合查找引用，检查连续引文与对应原文匹配。标题、来源和内容版本由服务端从实际输入补充。保存结果前再次检查引用的文章版本。

`research_reports` 保存问题、比较结果、背景与引用快照。原文被删除后，历史结果及引用快照继续保留，界面停止提供对应的原文跳转。所有资料分析共用模型任务容量与取消管理；取消或输出校验失败时不保存报告。正文和报告内容不写入应用日志。

## Review 路径

| 功能 | 主要文件 |
|---|---|
| 输入边界与数据结构 | `internal/domain/reading.go`、`frontend/src/library.ts` |
| 阅读设置与反馈 | `internal/storage/reading.go`、`internal/library/reading.go`、`ReadingSettings.tsx`、`ReadingFeedback.tsx` |
| 阅读卡与评价 | `internal/model/client.go`、`prompts/article-analysis.md`、`ReadingAssessment.tsx` |
| 正文检索与保存 | `internal/storage/research.go` |
| 问题检索与多篇比较 | `internal/model/research.go`、`internal/library/research.go`、`ResearchWorkspace.tsx` |
| 导入、任务与阅读入口 | `main.go`、`App.tsx`、`ArticleBrowser.tsx`、`useTasks.ts`、`TaskList.tsx` |

## 验证

输入边界与存储测试使用真实项目文件和 SQLite。端到端操作使用真实 Windows MyGo 窗口、独立数据库副本、真实公众号链接和配置的远程 API；运行结果记录在 `docs/verification.md`。检查通过 DOM 与实际操作完成。
