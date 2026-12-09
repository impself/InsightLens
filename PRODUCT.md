# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

（WebView2 承载的 React/TypeScript 界面。桌面壳不改变设计语言，按 web 处理。）

## Users

单人使用：开发者本人。Windows 环境下通过公众号技术文章持续学习、边做项目边学习的工程师读者。无其他用户群体，不面向陌生用户设计。

## Product Purpose

InsightLens 是个人使用的公众号文章阅读与分析工具：粘贴微信文章链接 → 生成简短阅读卡与「精读／略读／跳过＋理由」建议 → 需要时手动触发深入分析得到完整 Markdown 报告 → 阅读助手问答、笔记、专题、实践验证形成长期积累。

成功的标准（用户确认，三者并重）：

1. **筛选省时间**——少花时间在低价值文章上，快速决定读不读、读哪里。
2. **知识沉淀成体系**——阅读目标、笔记、专题、实践验证形成长期知识积累，不只是单篇分析。
3. **读得更透**——阅读卡、深入分析、阅读助手帮助真正理解文章方法，不只存起来。

## Positioning

与稍后读工具、通用 AI 摘要产品的差异在于：

- 分析结合用户明确填写的阅读目标、当前项目背景与最近二十条阅读反馈，不是无上下文的通用摘要；
- 报告结论的引用逐条与保存正文校验，可点击定位原文位置；
- 画像、记忆、笔记、专题、实践验证、资料检索比较在本地形成闭环，分析结果反哺后续分析。

## Operating Context

- 文章来源：Windows 微信或浏览器复制 `mp.weixin.qq.com` 链接，粘贴导入（支持剪贴板读取按钮）。
- 模型服务：用户自有的 OpenAI Chat Completions 兼容流式接口，经 `.env` 配置；要求支持图片消息、`stream: true`、`response_format: {"type":"json_object"}`。
- 数据全部在本机（SQLite + 本地目录），关闭重启后继续可用；后台并发导入与分析，阅读不阻塞。
- 典型工作流：导入 → 阅读卡 →（深入分析）→ 助手问答/记忆 → 笔记 → 专题关联 → 实践任务验证 → 画像反馈进下次分析。
- 开发：Windows 10/11，Go 1.27.3+，Bun 1.3.6+，`scripts/build.ps1` / `scripts/start.ps1`，验证走 `go test ./...`、`go vet ./...`、`bun run typecheck`、`bun run build`。

## Capabilities and Constraints

已确认功能（详见 README「当前功能」）：单篇导入与正文/代码/表格/图片提取；阅读卡与深入分析两档；流式思考实时回传；主题与标签智能分类、组合筛选、收藏、阅读馆首页；阅读助手多轮问答（带引文提问、上下文容量控制、记忆保存）；个人画像；阅读笔记（Markdown、标签、置顶、导出）；专题工作台与专题助手；新增阅读价值比较；实践任务多次验证与明确确认通过；资料检索与比较；后台并发任务管理。

约束（仓库证据）：

- API key 仅 Go 读取，不进界面、不入文章数据库、不写日志；正文与图片仅发送到用户配置的远程 API。
- 引用校验：模型结论的原文引用须与保存正文匹配；默认不执行外部联网事实核查。
- 限额由 `.env` 控制：正文 8 万字符、每篇 20 图、单图 5 MB、总图 25 MB、导入/分析并发各 2（可调 1–16）。
- 图片仅静态 JPEG/PNG/GIF/WebP，无法处理的格式导入时跳过。
- MyGo 固定 `v0.6.4`；Go 负责业务与数据，SQLite 由 Go 统一访问。
- 公众号页面可能出现访问验证/删文/结构变化，应用显示具体错误，不把验证页当文章分析。

用户明确表示：除仓库已记载事实外，无额外硬约束。

## Evidence on Hand

- 产品文档：`docs/requirements.md`（需求与验收范围）、`docs/development.md`、`docs/verification.md`（真机验证记录）、`docs/reading-workflows.md`、`docs/article-assistant.md`、`docs/personal-reading.md`、`docs/topics-practice.md`、`docs/frontend-design.md`。
- 提示词资产：`internal/model/prompts/`（article-analysis、article-chat、article-novelty、reader-profile 等，构建时嵌入）。
- 无外部证言、客户案例、基准数据；未来工作不得虚构此类内容。

## Product Principles

1. **筛选先于精读**：阅读卡先回答「读不读、读哪里」，深入分析由用户明确触发。
2. **结论必须可溯源**：AI 结论带原文依据，引用逐条校验，默认不联网核查。
3. **沉淀反哺分析**：目标、反馈、记忆、笔记、专题、实践验证进入后续分析上下文，形成闭环。
4. **本地数据自主**：内容与积累留在本机，密钥不入界面，模型服务由用户自有配置决定。
5. **单人工具最优**：为持有者工作流优化，不承担多用户、开通引导等公开产品负担。
