# 验证说明

更新日期：2026-10-26。

## 验证原则

使用真实业务代码、真实 SQLite、真实 Windows MyGo 窗口和真实公众号文章。模型分析使用用户配置的真实远程 API。没有模型配置时，验证明确的缺项错误，不生成替代报告。

桌面界面通过 WebView2 的调试接口读取 DOM 并执行操作，不使用截图或视觉判断。

## 当前验证状态

| 项目 | 状态 |
|---|---|
| 前端 TypeScript 检查与生产构建 | 已通过 |
| Go 测试与静态检查 | 已通过；真实公网与模型测试需要显式配置 |
| Windows 程序构建与启动 | 已通过，交付文件 `build/InsightLens.exe` 的真实 MyGo WebView2 页面可调用 Go |
| 真实公众号正文导入 | 已通过一篇公开技术文章，3539 个 Markdown 字符、73 个引用片段；该文正文图片数量为零 |
| 真实公众号图片导入 | 尚未完成真实下载验证；另一篇文章有 118 个图片元素，已验证超限报错 |
| 关闭重启后的本地数据保存 | 已通过交付程序的标题、正文长度和正文 SHA-256 一致性检查，以及真实 SQLite 重新打开测试 |
| 真实远程图文分析 | 等待用户填写 `.env` |

Windows 验收使用 `build/InsightLens.exe`，通过实际 DOM 操作完成。报告保存在 `.work/final-desktop/initial.json`、`restart.json` 和 `close.json`。正文可见内容为 3182 个字符，重启后的 SHA-256 为 `620c7da22a45950a4b44cd7cfdc1e5b618620459674c021ea5a464ee7da83f13`，与导入时一致。验收完成后，程序通过正常关闭窗口退出。

现有 GIF 解码会在判断动画帧数量之前分配图像数据，需要在后续经过 review 的修改中处理。当前不对图片导入和远程模型分析作出运行通过的声明。

## 常规检查

在项目根目录构建前端之后运行：

```powershell
go test ./...
go vet ./...
gofmt -d main.go internal cmd
Set-Location frontend
bun run typecheck
bun run build
```

## 真实业务验证

配置状态检查只输出服务地址、模型名称、配置缺项和数据目录，不输出 API key：

```powershell
go run ./cmd/verify --env .env
```

导入用户准备分析的真实文章：

```powershell
go run ./cmd/verify --env .env --url 'https://mp.weixin.qq.com/s/真实文章标识'
```

命令返回文章 ID、标题、正文规模和图片数量。配置远程图文模型后，使用返回的文章 ID：

```powershell
go run ./cmd/verify --env .env --analyze '文章ID'
```

## Windows 桌面验证

构建调试版本后，通过 `WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS` 设置独立调试端口，并通过 `DATA_DIR` 与 `WEBVIEW2_USER_DATA_FOLDER` 指定 `.work/` 中的独立目录。

`scripts/desktop-smoke.mjs` 连接正在运行的真实 WebView2，检查配置、非法链接、真实导入、原文展示和重启后的数据。具体参数可以查看该脚本的命令行参数定义。报告保存在 `.work/desktop-smoke/`。
