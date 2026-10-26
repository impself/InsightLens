# InsightLens

InsightLens 是个人使用的 Windows 公众号阅读工具。输入一篇微信公众号文章链接，通过远程图文模型生成 Markdown 摘要，以及「精读／略读／跳过＋理由」的阅读建议。阅读价值主要根据文章中的技术实现、具体方法、运行条件和验证依据判断。

## 当前功能

- 导入单篇 `https://mp.weixin.qq.com/` 文章，提取正文、代码、表格和图片。
- 可勾选是否连同图片一起交给支持图片输入的远程模型分析；不勾选时仅分析正文，速度更快。
- 在应用内阅读 Markdown 报告，查看阅读建议和原文引用。
- 本地保存文章及历史分析，支持标题搜索、重新分析、删除和复制 Markdown。
- 通过 `.env` 配置已有 API 服务；界面显示配置缺项，隐藏 API key。

模型通过非流式、兼容 OpenAI Chat Completions 的 HTTP 接口调用，要求支持图片消息和 `response_format: {"type":"json_object"}`。默认不执行外部联网事实核查。模型生成的结论属于对所提供文章的分析；原文引用匹配说明引文存在于保存的正文中。

## 开发环境

- Windows 10 或 Windows 11。
- Go 1.27.3 或更高版本。
- Bun 1.3.6 或更高版本。
- Microsoft Edge WebView2 Runtime。

MyGo 固定为 `v0.6.4`，Go 负责业务与数据，React 和 TypeScript 负责界面，SQLite 数据库由 Go 统一访问。

## 配置远程模型

将 `.env.example` 复制为项目根目录中的 `.env`，填写自己的服务配置：

```dotenv
BASE_URL=https://your-api.example.com/v1/chat/completions
API_KEY=填写已有服务的密钥
MODEL_NAME=填写支持图片输入的模型名称
```

`BASE_URL` 填写完整的模型接口地址，程序原样使用、不做路径补全。OpenAI 兼容服务通常形如 `.../v1/chat/completions`，自建服务可以是任意路径，只要请求与响应遵循 Chat Completions 结构。操作系统中的同名环境变量优先于 `.env`。

`.env` 已被 Git 忽略。API key 仅由 Go 读取，不发送到界面，不保存到文章数据库。正文与图片会发送到你配置的远程 API。

可选配置见 `.env.example`：

| 配置 | 默认值 | 用途 |
|---|---|---|
| `DATA_DIR` | Windows 用户应用数据目录中的 `InsightLens` | 文章、图片、报告和日志的位置 |
| `REQUEST_TIMEOUT_SECONDS` | 180 | 每次网络请求超时秒数 |
| `MAX_ARTICLE_CHARACTERS` | 80000 | 正文和转换后 Markdown 的字符上限 |
| `MAX_IMAGES` | 20 | 每篇文章的图片数量上限 |
| `MAX_IMAGE_BYTES` | 5242880 | 每张图片的文件大小上限 |
| `MAX_TOTAL_IMAGE_BYTES` | 26214400 | 每篇文章全部图片的文件大小上限 |

图片下载失败或内容超限时，程序返回明确错误，不保存不完整分析。格式无法处理的图片（如 GIF 动画）在导入时自动跳过，正文显示占位提示，不影响文字分析。图文分析只接受静态 JPEG、PNG、GIF 和 WebP。

## 构建与运行

在项目根目录打开 PowerShell：

```powershell
go mod download
Set-Location frontend
bun install --frozen-lockfile
Set-Location ..
.\scripts\build.ps1
.\scripts\start.ps1
```

Windows 程序生成在 `build/InsightLens.exe`。启动脚本读取项目根目录的 `.env`。也可以明确指定配置文件：

```powershell
.\build\InsightLens.exe --env .env
```

程序启动后，可以在「模型与存储」中查看配置状态。修改 `.env` 后点击「重新读取配置」。变更 `DATA_DIR` 需要重新启动应用。

## 使用过程

1. 从 Windows 微信或浏览器复制文章链接，粘贴到应用。
2. 点击分析，等待文章和图片获取完成。
3. 查看 Markdown 摘要、阅读建议及具体理由。
4. 根据需要查看原文和引用位置，或者重新分析。

原文在分析请求之前保存。模型请求失败时，文章仍保留在历史记录中；修正服务配置后可以重新分析。关闭并重新打开应用，可以继续阅读已保存的内容。

公众号页面可能出现访问验证、文章删除或正文结构变化。应用会显示具体获取错误，不把验证页面作为文章分析。

## 验证

```powershell
go test ./...
go vet ./...
Set-Location frontend
bun run typecheck
bun run build
```

真实文章导入和真实模型请求的验证方式，以及当前验证结果，记录在 [验证说明](docs/verification.md)。

## 项目文档

- [需求与验收范围](docs/requirements.md)
- [开发说明](docs/development.md)
- [验证说明](docs/verification.md)
