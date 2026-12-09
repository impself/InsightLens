# 开发说明

更新日期：2026-11-02。

## 修改与 review

每批修改只处理一个明确功能，限制涉及文件的范围，并同步更新相关文档和验证结果。完成该批验证后交给用户 review，用户完成 review 之前不推进下一批。

用户修改过的文件需要重新读取，以当前文件内容继续工作。

## 组件职责

| 路径 | 职责 |
|---|---|
| `main.go` | 嵌入前端、创建 MyGo 窗口、绑定服务、接入剪贴板与系统浏览器 |
| `frontend/` | React 界面、Markdown 显示、文章历史、任务与错误状态 |
| `internal/domain/` | 文章、图片、分析、引用及界面数据类型 |
| `internal/config/` | 读取环境变量与 `.env`，检查配置与数量限制 |
| `internal/article/` | 公众号获取、DOM 提取、Markdown 转换、图片下载与验证 |
| `internal/model/` | 远程图文请求、SSE 事件读取、超时管理、报告结构验证、原文引用匹配 |
| `internal/storage/` | SQLite 保存、版本检查、历史查询与删除 |
| `internal/library/` | 后台任务、导入与分析并发控制、取消及业务操作 |
| `cmd/verify/` | 使用真实业务代码验证配置、文章导入与远程分析 |
| `scripts/` | Windows 构建、启动和真实桌面 DOM 验证 |

## 数据过程

界面通过 `mygo-runtime` 调用 `Library`。前端调用类型由项目手工维护；构建过程不生成或重写源代码。

桌面通过 `Library.StartImport(taskID, sourceURL, includeImages)` 提交后台任务。任务获取并保存文章；模型配置齐全时生成阅读卡。已有文章通过 `Library.StartReadingCard` 更新阅读卡，通过 `Library.StartAnalysis` 生成完整报告。方法立即返回任务状态，工作由 Go 后台继续执行。`Library.Import` 与 `Library.Analyze` 保留同步返回文章的方式，供命令行验证使用，并复用同一个任务管理与业务过程。

模型响应必须具有规定的 JSON 字段，阅读建议只接受 `read`、`skim`、`skip`。对应界面文字为精读、略读、跳过。

文章分析提示词保存在 `internal/model/prompts/article-analysis.md`，由 `go:embed` 在编译期嵌入 `client.go` 的 `analysisInstruction` 变量，作为 `system` 消息发送。修改后需要重新构建。输出使用 `markdown`、`readingVerdict`、`reason`、`evidence`、`classification`、`assessment` 六个顶层字段。`AnalyzeReading` 检查阅读评价内容，并随结果保存 `mode` 和 `readingContext`；旧报告继续按原有结构读取。

报告先给出阅读建议，再说明核心摘要、实现机制与方法、证据与局限、阅读与尝试建议。提示词区分实现教程、原理设计和研究文章的评价依据，要求解释首次出现的重要术语，并根据实际图片输入决定图像分析范围。主题和文章类型保存在报告正文中；输出继续由 `parseReport` 执行结构与引文检查。

模型通过 SSE 持续发送事件；SSE 是服务端通过同一个 HTTP 响应逐次发送文本的格式。`internal/model` 使用 `github.com/tmaxmax/go-sse v0.11.0` 读取完整事件，同一事件中的多行 `data` 合并后再解析 JSON。`reasoning_content` 交给界面展示，`content` 合并为最终报告并在结束后校验。

报告中的每项引用需要具有真实的 `blockId`。`quote` 与对应原文匹配时允许忽略 Unicode 空白，其他字符保持一致。该检查确认引用的存在性；语义支持关系与外部事实真实性需要另行评估。

文章 `contentHash` 标记内容版本。保存分析时，数据库检查报告引用版本与文章是否一致。内容相同的重复导入返回已有文章，重新分析保存独立报告。

## 图片处理

图片经过地址检查、下载、大小限制、图像格式和尺寸验证。原始图像内容编码为 data URL，保存在文章数据中，并作为图文消息发送给远程服务。

原文 Markdown 使用 `insightlens-image:<id>` 引用已保存图片。界面将其解析为文章中对应的本地 data URL。Markdown 原始 HTML 不直接执行。

## 本地保存

SQLite 文件名为 `insightlens.db`。数据库启用外键、WAL 和同步写入；文章与分析分别保存。分析引用记录跟随其文章版本，删除文章同时删除对应分析。

文章图片与正文一起保存在文章 JSON 中。默认数据目录为系统用户应用数据目录下的 `InsightLens`，可以通过 `DATA_DIR` 指定。配置变更数据目录之后需要重新启动。

## 阅读馆首页与收藏

`favorites` 表使用 `article_id` 作为主键并关联 `articles`，保存收藏时间。收藏独立于文章内容 JSON 和模型报告，修改收藏不会改变 `contentHash`。删除文章通过外键同时删除收藏关联。

`Library.SetFavorite(articleID, favorited)` 在事务中检查文章存在后设置收藏状态，重复设置保持相同结果。`Entry.favorited` 返回文章状态，`HistoryItem.favorited` 与 `favoritedAt` 支持首页和历史列表。完成保存后写入应用日志。

`frontend/src/LibraryHome.tsx` 提供全部文章、我的收藏、待分析、未分类四个文章范围及对应数量，收藏来源按需展开。所有范围使用同一个文章列表，支持最近导入、最早导入与标题排序，列表提供直接收藏操作。

`App.tsx` 使用 `home`、`reader`、`import` 区分页面；返回首页时清除当前文章与任务选择，并递增页面编号，使已经发出的文章请求无法改变首页。筛选与排序状态由 `App.tsx` 持有，打开文章时记录列表滚动位置，返回列表时恢复。任务订阅继续工作，完成任务后仍会更新历史列表。

收藏操作完成后重新读取当前文章和历史列表；保存期间暂缓任务引起的文章更新。统计只根据已有文章、分析报告和收藏记录计算。

## 文章分类与检索

主题选项由 `internal/domain/classification.go` 的 `Categories` 提供，界面通过 `Library.Categories` 读取，模型输入包含同一组选项。主题包括人工智能、软件开发、系统架构、数据与数据库、网络与安全、开发与运维、技术产品与行业、其他主题。每篇文章只有一个主要主题，模型同时提供 1 至 5 个关键词标签。

完整报告中的 `classification` 包含 `category` 和 `tags`。`parseReport` 检查主题、标签数量、字符长度及重复项，再进行原文引用检查。`SaveAnalysis` 在同一事务中保存报告与分类，无效结果整体返回错误。

`article_classifications` 表以 `article_id` 为主键，保存主题、标签 JSON 与手动选择标记，关联文章并级联删除。数据库版本为 7，启动时创建缺少的表，已有文章和报告继续保留。`Entry.classification` 与 `HistoryItem.classification` 返回当前分类，空主题表示尚未分类。

`Library.StartClassification` 使用已有正文单独生成分类，提示词保存在 `internal/model/prompts/article-classification.md`。任务类型为 `classify`，与报告分析共用模型并发上限，支持排队、取消和重复文章检查。保存时核对文章版本，原文、收藏和历史报告继续保留。

`Library.SetCategory` 支持手动修改主题并保留现有标签。手动选择后，普通报告分析继续保留当前分类；明确执行重新智能分类时，用新的模型结果替换主题和标签。存在运行或等待中的文章任务时，手动修改返回明确错误。

`frontend/src/articleFilters.ts` 定义文章范围、筛选数据与排序逻辑。待分析依据 `analysisCount === 0` 判断，未分类依据空主题判断；结果数量显示当前条件的匹配数与范围内的文章总数。

`frontend/src/ArticleBrowser.tsx` 支持关键词、主题、阅读建议与具体标签组合查找。关键词包含标题、作者、阅读建议理由、主题名称和标签；点击标签后按完整标签名称匹配，不区分英文字母大小写。已选条件可以分别移除，清除筛选保留当前范围与排序。未分类文章可以单独或批量提交分类，已有任务使用同一后台列表展示。

## 阅读操作

阅读页面隐藏导入表单，已有后台任务与当前文章思考文本继续展示。`reader-chrome` 使用 `position: sticky`，使阅读页签、收藏、分析、返回列表、字号与专注阅读操作在滚动时保持可用。

`readingSize` 控制正文的 14、16、19 像素字号，代码字号随正文比例调整。`readerFocused` 隐藏侧栏与顶部导航，工具栏和 Escape 均可退出专注阅读。`Ctrl+K` 返回首页并聚焦搜索输入框，设置窗口打开期间由窗口处理键盘操作。这些界面状态保存在当前应用内存中。

界面组织与开源项目参考记录在 [前端设计](frontend-design.md)。

## 配置与凭据

阅读目标、反馈、正文检索和多篇比较的接口、存储结构、边界与 review 路径记录在 [阅读功能开发说明](reading-workflows.md)。

阅读页面的问答、对话保存、上下文范围与取消机制记录在 [文章阅读助手](article-assistant.md)。

Go 使用 `godotenv` 读取 `.env`，同名进程环境变量优先。API key 不进入前端数据结构，不写入 SQLite，不包含在日志和 HTTP 错误响应展示中。

配置状态允许缺少模型设置，因此应用能够打开并阅读已有数据。开始分析时检查必要配置；缺少设置时直接返回明确错误。

## 并发、取消与错误

`tasks.go` 管理每次任务的状态、取消函数、结束通知和后台 goroutine。导入与模型分析使用独立容量，默认各两个；超过容量时等待，等待过程支持取消。`MAX_CONCURRENT_IMPORTS` 与 `MAX_CONCURRENT_ANALYSES` 在应用启动时确定。SQLite 保持单连接处理保存操作，网络请求可以并行。

提交时由界面生成 `taskID`，服务端检查编号是否重复。每次任务通过 `context.WithoutCancel` 脱离提交调用的生命周期，并拥有独立取消函数。`Library.Cancel(taskID)` 只取消指定任务；关窗调用 `CancelAll`，服务释放时调用 `Close` 等待全部任务退出，再关闭存储。任务状态保存在当前进程中，应用重启后读取已保存文章与报告。

`analysis:progress` 事件传递完整 `Task` 状态，`Library.Tasks` 提供状态快照。`Seq` 随任务状态递增，前端忽略较早的状态。文章保存完成后才开始模型请求；失败的分析结果不会写入分析历史。同一篇文章的分析任务在排队和运行期间均受到重复检查，仍被任务使用的文章不能删除。

`analysis:stream` 事件携带 `taskId`、`articleId` 和当前任务内的递增序号。`streamBatcher` 使用独立计时器每 120 毫秒发送剩余内容，缓冲达到 4096 bytes 时立即发送。互斥锁保护内容、序号和发送顺序。每个任务负责停止并等待发送流程结束；成功时在保存阶段之前发送剩余内容，其他退出路径也会关闭计时器。

模型请求分别限制响应头等待时间和每次阻塞读取时间。空闲超时通过 `context.WithCancelCause` 记录取消原因，读取结束前等待已经启动的超时回调完成。用户取消保持 `context.Canceled`，分析总时长由任务取消控制。

`frontend/src/useTasks.ts` 按任务分别接收状态与思考文本，`TaskList.tsx` 显示导入、分析、分类的任务种类、进度及取消操作。任务区域支持展开和收起；用户尚未手动调整时，存在进行中或失败任务会展开，其余状态收起。阅读区域只显示当前文章的思考文本。后台状态变化后重新读取文章与历史，使用阅读选择和请求序号检查，保证结果归属于对应文章，并保留用户的阅读选择。

思考面板仅在距离底部不超过 24 px 时跟随输出。向上阅读期间保留当前位置，返回底部后恢复跟随；切换任务时重新启用跟随。思考文本保存在当前界面内存中，任务结束时清除，不保存到 SQLite。

## 设置入口

`frontend/src/App.tsx` 中的 `ModelConfiguration` 提供侧栏底部的「设置」按钮，使用原生 `dialog` 展示模型与存储信息。配置通过 `Library.Configuration` 读取；重新读取失败时，错误显示在设置窗口内。窗口支持关闭按钮和 Escape，关闭后恢复入口焦点，当前文章、阅读页签和导入内容继续保留。

## 阅读助手的上下文与记忆

`Library.StartChat(taskID, request)` 接收文章编号和内容版本、当前报告编号、问题与可选原文引文。服务读取该文章的已完成问答、确认记忆与当前阅读设置，使用现有 GSE 分词后交给 `model.Chat`。`chat_context.go` 按字符容量选择输入，`chat_retrieval.go` 负责历史相关性、连续摘录和原文优先顺序，`chat.go` 发送模型请求并复用原文引用校验。

记忆保存于 `article_chat_memories`，关联当前文章版本和来源问答。`SaveChatMemory` 在事务内核对来源、数量、类型与内容；已有记录编辑时保留来源和创建时间。活动问答期间，服务使用任务互斥锁保护记忆修改与清空操作的顺序。新问答保存容量统计、使用的历史编号、明确反馈与记忆快照。

`SelectionAction.tsx` 将原文选中文字对应回连续原文；`ArticleMemories.tsx` 提供确认、编辑与删除；`ChatContextDetails.tsx` 展示本次使用范围与来源跳转。用户流程、限制与字段说明见 `docs/article-assistant.md`。

## 个人画像与阅读笔记

个人画像、阅读状态和独立笔记的接口、存储、模型输入与界面说明见 `docs/personal-reading.md`。笔记修改检查 `revision`，画像兴趣建议需要用户保存确认后使用。`profile` 任务与其他模型任务共用并发容量和取消机制。

## 专题与实践验证

专题设置与资料关联使用 `reading_topics`、`topic_articles` 和 `topic_notes`。同一篇文章和笔记可以关联多个专题，笔记关联操作同时添加来源文章。`TopicWorkspace` 提供计数与关联编号；`NoteQuery.topicId` 限定笔记查询范围。

`StartTopicQuestion` 和 `StartNovelty` 提交 `topic_qa`、`novelty` 任务，共用现有并发容量和流式处理。任务携带 `TopicID`，同一专题的模型请求保持顺序；活动请求期间保护专题设置和成员范围。`model.PrepareTopicContext` 选择原文，`model.TopicAnalysis` 发送请求并校验返回，`topic_reports` 保存资料范围与结果。模型请求仅从服务器读取的专题成员构建，保存时检查版本。

`practice_runs` 保存每次实践尝试，关联 action 笔记并检查 `revision`。确认通过要求完整记录、证据与明确确认；个人画像和专题按具有通过记录的任务去重计数。任务完成状态独立保存。详细字段、输入容量、阅读价值类型与交互规则见 [专题与实践验证](topics-practice.md)。

## 应用日志

`internal/logging` 使用 Go 标准库 `log/slog` 的文本格式，通过 `io.MultiWriter` 将同一条记录写入 `DATA_DIR/application.log` 和标准错误输出。文件采用追加方式打开，文件输出优先；目录或文件无法打开时终止启动。桌面入口与命令行验证入口均在打开存储前配置日志，服务关闭并等待后台任务结束后才关闭日志文件。标准库 `log` 的输出也经过相同处理。

任务管理器只记录阶段或阶段说明的变化，记录包含 `task_id`、`kind`、`stage`、`article_id` 和 `duration_ms`，失败记录使用 `ERROR` 级别并附带错误原因。任务状态的读取与修改受互斥锁保护，日志写入在释放互斥锁之后执行。文章与模型正文、思考增量和 API key 不作为日志输出。

Windows GUI 程序由 `scripts/start.ps1` 创建标准错误管道，使用 UTF-8 读取日志并持续输出到当前 PowerShell，直到应用退出。`-Background` 使用后台启动方式，日志继续保存到同一个文件。直接运行 exe 时仍然保存文件日志。

## 开发与构建

Go 代码遵循 Go 1.27 的语言与标准库能力，新 JSON 使用 `encoding/json/v2`，UUID 使用标准库。源代码修改通过文件编辑工具完成。检查格式使用 `gofmt -d`，修改由文件编辑工具完成。

前端先执行 `bun run build`，将生成文件保存在被忽略的 `frontend/dist/`。Go 使用 `embed.FS` 和 `mygo.SetFrontend` 嵌入构建产物，直接通过 `go build` 生成 Windows 程序。

构建输出和测试中间文件分别保存在被忽略的 `build/` 与 `.work/` 中。
