---
name: InsightLens
description: 墨壳纸页——一本可以检索的精装书：深墨书壳之内是暖纸内页，判定以朱砂印章落定，交互沿靛青墨行走。
colors:
  # 墨壳（书壳侧栏）
  shell: "#1b1f2a"
  shell-raised: "#242a3a"
  shell-sunken: "#141822"
  shell-line: "#323a4d"
  shell-hover: "#2a3040"
  shell-focus-bg: "#10141d"
  shell-ink: "#e2dcce"
  shell-ink-bright: "#f0ead9"
  shell-muted: "#9a937f"
  shell-faint: "#6f6a58"
  # 鎏金（壳上包边、品牌、选中与收藏标记）
  gilt: "#c09a58"
  gilt-bright: "#d8b878"
  gilt-deep: "#8a6c38"
  gilt-edge-end: "#55431f"
  # 暖纸三层
  page: "#f1efe8"
  paper: "#fbfaf7"
  paper-tint: "#f4f1e8"
  paper-tint-2: "#ece8dc"
  paper-bright: "#ffffff"
  paper-warm: "#fdfcf9"
  line: "#dcd7c8"
  line-soft: "#e7e3d6"
  line-input: "#d6d0c0"
  # 墨字三级
  ink: "#2d2e28"
  ink-strong: "#232420"
  muted: "#62604f"
  muted-2: "#6f6c5e"
  faint: "#a29d8c"
  # 靛青（全部交互）
  indigo: "#2f4f86"
  indigo-deep: "#25406f"
  indigo-ink: "#35558e"
  indigo-tint: "#e9ecf3"
  indigo-tint-deep: "#dde2ee"
  indigo-border: "#8fa0c4"
  # 朱砂（印章判定与品牌）
  seal: "#a93b32"
  seal-deep: "#8c352c"
  seal-ink: "#8a3a31"
  seal-tint: "#f3e4de"
  seal-paper: "#f6efe3"
  stamp-ink-deep: "#f4c3b5"
  # 青瓷（略读与就绪）
  celadon: "#4c6e60"
  celadon-tint: "#e3ebe5"
  stamp-bg-skim: "#3b4f46"
  stamp-ink-skim: "#b4cfc1"
  # 赭（危险/错误，与朱砂色相分家）
  danger: "#a04a1a"
  danger-deep: "#7d3a13"
  danger-tint: "#f8ece1"
  danger-line: "#ead2bd"
  # 派生墨阶（阅读层）
  prose: "#36372f"
  prose-mute: "#76776e"
  code-ink: "#474841"
  link-underline: "#b9b4a5"
  # 浏览器表面与杂项
  selection: "#e6d9ba"
  on-ink: "#ffffff"
  focus: "#2f4f86"
  warn-text: "#96766c"
  disabled-bg: "#d4cfc2"
  disabled-ink: "#f9f7f1"
  reason-ink: "#52534a"
typography:
  display:
    fontFamily: "Georgia, Source Han Serif SC, Noto Serif SC, SimSun, serif"
    fontSize: "28px"
    fontWeight: 600
    lineHeight: 1.6
    letterSpacing: "-0.3px"
  headline:
    fontFamily: "Georgia, Source Han Serif SC, Noto Serif SC, SimSun, serif"
    fontSize: "17px"
    fontWeight: 600
    lineHeight: 1.65
  reading-body:
    fontFamily: "Georgia, Source Han Serif SC, Noto Serif SC, SimSun, serif"
    fontSize: "16px"
    fontWeight: 400
    lineHeight: 1.95
  body:
    fontFamily: "Segoe UI, Microsoft YaHei UI, PingFang SC, sans-serif"
    fontSize: "13px"
    fontWeight: 400
    lineHeight: 1.75
  label:
    fontFamily: "Segoe UI, Microsoft YaHei UI, PingFang SC, sans-serif"
    fontSize: "11px"
    fontWeight: 600
    lineHeight: 1.4
    letterSpacing: "0.8px"
  mono:
    fontFamily: "Cascadia Code, Cascadia Mono, Consolas, ui-monospace, monospace"
    fontSize: "13px"
    fontWeight: 400
rounded:
  xs: "3px"
  s: "4px"
  m: "6px"
  l: "9px"
spacing:
  gap-1: "4px"
  gap-2: "8px"
  gap-3: "12px"
  gap-4: "16px"
  gap-5: "20px"
  gap-6: "24px"
  gap-7: "32px"
  gap-8: "40px"
components:
  button-primary:
    backgroundColor: "{colors.indigo}"
    textColor: "{colors.on-ink}"
    rounded: "5px"
    padding: "0 16px"
    height: "38px"
  button-primary-hover:
    backgroundColor: "{colors.indigo-deep}"
    textColor: "{colors.on-ink}"
  button-secondary:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.indigo-deep}"
    rounded: "5px"
    padding: "9px 13px"
  stamp-deep:
    backgroundColor: "{colors.seal}"
    textColor: "{colors.seal-paper}"
    rounded: "5px"
    size: "46px"
  paper-stamp-deep:
    backgroundColor: "{colors.seal-tint}"
    textColor: "{colors.seal-ink}"
    rounded: "{rounded.xs}"
    padding: "3px 7px"
  card:
    backgroundColor: "{colors.paper}"
    rounded: "{rounded.l}"
    padding: "18px 20px"
  input:
    backgroundColor: "{colors.paper-bright}"
    textColor: "{colors.ink}"
    rounded: "5px"
    padding: "10px 12px"
  nav-item-selected:
    backgroundColor: "{colors.shell-hover}"
    textColor: "{colors.shell-ink-bright}"
    rounded: "{rounded.m}"
    padding: "9px 12px"
---

<!-- impeccable:design-schema 1 -->

# Design System: InsightLens（墨壳纸页）

## Overview

**Creative North Star: "一本可以检索的精装书"（墨壳纸页）**

InsightLens 阅读馆的视觉世界是一本打开的精装书：应用左侧是一道深墨书壳（墨靛近黑 #1b1f2a，右缘一条 2px 鎏金包边渐变线，像书壳与内页的交界），壳内是暖纸白三层内页（纸面 #f1efe8 / 纸卡 #fbfaf7 / 浅底 #f4f1e8）。阅读判定不以文字而下以印章落定——朱砂方章专属「精读」，青瓷线印承「略读」，素墨线印为「跳过」；打开文章或分析完成时，判定章以 240ms 的按压回弹动画「落章」定影。文字用墨色三级（ink / muted / faint），配一条为阅读层专调的油墨梯度。被明确拒绝的类别默认：中性灰工作台加一枚蓝色主按钮的通用阅读管理器。

密度是「工作台包裹书房」：壳与页签是紧凑的黑体系 UI（13px 基准），正文阅读层是宽松的衬线排文（16px / 行高 1.95 / 上限 76ch），两种字号节奏在同一书页上共存。控件语言统一为：细纸边线（1px --line）、轻投影（仅两枚阴影令牌）、小圆角（3–9px）、数字一律等宽（tabular-nums，书目计数与时间不跳动）。

本文件记录 2026-11-07 完成评审（verdict: ship）的 core-reading-loop 界面（阅读馆首页 + 文章阅读页 + 共享书壳/任务/助手面板）与其享令牌；资料检索、阅读笔记、个人画像、专题工作台四页本轮只做了令牌联动、未重排（`frontend/src/styles/pages.css`），其重排轮次将扩展本文件而非另起体系。全部颜色定义于 `frontend/src/styles/tokens.css`，其余样式层零十六进制/白色字面量（评审已核）。应用不发布任何位图资产，图标全部为 lucide-react 矢量线稿，因此无位图来源记录章节。

**Key Characteristics:**
- 壳纸二分：深墨书壳（含鎏金包边）与暖纸内页是仅有的两种「材质」，壳上文字有独立的暖白/暖灰墨阶。
- 印章判定语汇：精读朱砂实印、略读青瓷线印、跳过素墨线印，全应用统一，带落章动画。
- 靛青独走交互：链接、焦点、主操作、选中、进行中全部是同一支靛青墨。
- 衬线阅读层 + 黑体 UI 壳层的字号双节奏（16px/1.95 对照 13px 工作界面）。
- 固定 px 字号刻度（10px 地板），不随视口流式缩放；数字等宽。

## Colors

 palette 的性格是「文房器物」：墨、纸、朱砂、青瓷、鎏金、靛青墨水——每种颜色都有专属职责，没有一种可以互换。

### Primary
- **靛青墨水**（#2f4f86）：全部交互的唯一载体——主按钮、文字链接、焦点环（--focus 同值）、选中态、筛选 chips、进行中指示、证据回翻 hover。深一档 #25406f 承 hover，浅底 #e9ecf3 承选中与气泡，正文链接墨 #35558e，输入聚焦边线 #8fa0c4。

### Secondary
- **朱砂**（#a93b32）：印章与判定，专属「精读」与品牌标（壳上 38px 方章）。纸上文字用对比达标的 #8a3a31，浅底 #f3e4de，壳上亮色章底 #8c352c。不作错误色。
- **青瓷**（#4c6e60）：略读线印与「就绪」状态点（顶栏 model-status、任务完成图标）。浅底 #e3ebe5。
- **鎏金**（#c09a58）：书壳的包边线、品牌字、壳上选中标记与收藏星标。只在壳上与选中/收藏标记出现，从不承交互、从不上内容正文。

### Tertiary
- **赭**（#a04a1a）：危险与错误——错误条、删除确认、任务失败。色相偏橙棕，与朱砂印章明确分家（这是评审修复项之一）；深 #7d3a13、浅底 #f8ece1、边线 #ead2bd。

### Neutral
- **墨靛书壳**（#1b1f2a）：侧栏底色，冷蓝墨近黑。悬浮层 #242a3a、凹陷搜索底 #141822、分隔线 #323a4d、选中底 #2a3040、聚焦底 #10141d。
- **壳上墨阶**（#e2dcce / #9a937f / #6f6a58）：壳上主文字（暖白）、次要文字、装饰文字（不承载必读信息）。选中标题提亮 #f0ead9。
- **暖纸三层**（#f1efe8 / #fbfaf7 / #f4f1e8）：纸面（内容区底）、纸卡（卡片、顶栏）、浅底（引用、代码块、输入底）；悬浮底 #ece8dc，输入底 #ffffff，页脚底 #fdfcf9。
- **纸上边线**（#dcd7c8 / #e7e3d6 / #d6d0c0）：标准边线、浅边线、输入边线。纸层的分离全靠 1px 细线，没有粗边框。
- **墨字三级**（#2d2e28 / #62604f / #6f6c5e）：纸上主文字、次要文字（≥4.5:1，评审修复项）、辅助文字；#a29d8c 仅装饰与禁用。
- **阅读油墨梯度**（#36372f 起的 --prose 族）：markdown 排文专用的正文/h1–h6/strong/表头/原文片段墨阶，与 UI 墨阶分开维护。
- **杂项**：选区暖金 #e6d9ba、饱和墨面上的白字 #ffffff、配置警示 #96766c、禁用对 #d4cfc2/#f9f7f1、思考流 #52534a。

### Named Rules
**The 靛青独走 Rule.** 一切可交互的东西——链接、焦点、主按钮、选中、hover——只有靛青一种颜色。审核测试：全仓 `:hover` 的颜色变化必须解析为 indigo 族（或壳上的 gilt/shell 族）；任何其他色相变成可点击即是违例。
**The 朱砂专属 Rule.** 朱砂只出现在印章判定（精读）与品牌标上。错误一律用赭 #a04a1a，两者色相必须保持分家。
**The 鎏金守边 Rule.** 鎏金属于书壳：包边、品牌、壳上选中标记、收藏星标。它从不给正文、按钮或链接上色，也从不承交互。

## Typography

**Display Font:** Georgia + 思源宋体 Source Han Serif SC（回退 Noto Serif SC / SimSun）
**Body Font（UI 壳层）:** Segoe UI + Microsoft YaHei UI + PingFang SC（黑体系）
**Body Font（阅读层）:** Georgia + 思源宋体（衬线，书卷气的核心）
**Mono Font:** Cascadia Code → Cascadia Mono → Consolas

**Character:** 拉丁字形与老式数字由 Georgia 负责，CJK 由随包内置的思源宋体负责；工作界面保持黑体系的冷静，只在「书名」与「正文」处切到宋体系，形成编辑部式的对比。

字体来源：思源宋体 SC Regular(400) 与 SemiBold(600) 以 .otf 随包内置（`frontend/public/fonts/`，OFL 许可文件在侧），本地桌面应用不依赖任何在线字体服务。应用无位图资产，无光栅来源需记录。

### Hierarchy
- **Display**（600，28px，行高 1.6，字距 -0.3px）：文章页大标题；首页馆名用 27px。思源宋体。
- **Headline**（600，17px，行高 1.65）：书目行的衬线书名，与 UI 标题拉开材质差。
- **Title**（600，14px/--text-md，行高 1.5）：区块标题（导入条、书目区、任务区）。黑体系。
- **Reading Body**（400，16px/行高 1.95，上限 76ch 居中）：阅读卡与原文的衬线正文；用户可调 14/16/19px。
- **Body**（400，13px/--text-base，行高约 1.75–1.9）：工作界面正文。层级间的字号差最小 1px，全靠字重与墨阶区分。
- **Label**（600，11px/--text-xs 或 10px/--text-2xs，字距 0.8–2px）：眉题、计数、元信息。10px 是全应用字号地板（评审修复项），仅用于不承载必读信息的辅助标注。
- **Mono**（400，代码块 0.86em，行高 1.9）：代码块、思考流、快捷键 kbd。

### Named Rules
**The 双节奏 Rule.** 工作界面用黑体系、13px 基准；只有书名与正文阅读层进入宋体系。不要把宋体带进按钮、页签或壳上文字，也不要把黑体留给正文段落。
**The 固定刻度 Rule.** 字号是固定 px 刻度（10/11/12/13/14/16/19/23/27px），工作界面不随视口流式缩放；需要更大正文时用阅读尺寸开关（14/16/19px）而非 rem 缩放。

## Layout

应用是三列可变网格：`.app-shell` 基础为 `264px 壳 + minmax(0,1fr) 内容`；助手面板打开时增列 `360px`；专注阅读时壳与顶栏隐藏、内容上限放宽到 1120px。内容区 `.workspace` 宽度上限 1064px 居中，内边距 30px 40px。

- **书壳**（左 264px）：品牌朱砂章 + 鎏金字、新建按钮、导航（选中项带 2px 鎏金内嵌左标）、搜索（凹陷底）、历史书目列表（两行截断的衬线标题 + 等宽时间）、底部设置与存储行。
- **首页**：导入条（纸卡 + 白底 URL 输入胶囊）→ 馆藏索引条（一条纸带分四段，段间 1px 浅线分隔、计数右对齐，不是四张卡片）→ 书房入口行（三列目录式条目）→ 书目列表（一条一条过的目录卡片，行底 1px 浅线）。
- **文章页**：页首（衬线大标题 28px）→ 印章判定块（46px 章立于浅底行）→ 页签工具栏（阅读卡/原文对页，active 页签 2px 靛青底线）→ 正文（76ch 衬线）→ 证据校勘注（编号老式数字，可回翻原文）。
- **断点**：1600px（间距放宽）、1150px（壳收窄 236px、内边距收紧）、820px（壳转 off-canvas 抽屉 + 遮罩，助手面板转浮层）、680px（书房行转单列，切列与竖线清除必须同断点）、540px（两列索引、收紧到 20px 边距、图标按钮收起文字）。
- **间距节奏**：--gap-1..8（4/8/12/16/20/24/32/40px），小步紧、大步松；无 8pt 硬约束，卡片内边距常用 16–20px，区块间 24px。

## Elevation & Depth

阴影只有两枚令牌，深度主要靠纸层色阶与细线传达，不靠投影。

### Shadow Vocabulary
- **shadow-card**（`0 1px 2px rgba(42,36,21,0.05), 0 3px 12px rgba(42,36,21,0.05)`）：纸卡静置时的轻叠影，模拟纸张叠放。所有卡片用它。
- **shadow-pop**（`0 12px 40px rgba(20,24,34,0.18)`）：脱离纸面的浮层——划词提问条、设置对话框、浮层态助手面板。此外只有 sticky 页签下缘一条 3px 微影。深色 rgba 基调（暖墨 42,36,21 / 冷墨 20,24,34）与所在表面对应。

### Named Rules
**The 纸叠 Rule.** 静置的表面不加影，靠三层纸色（page/paper/paper-tint）分层；只有「纸卡」与「浮层」两种高度，禁止新增第三枚阴影。

## Shapes

圆角刻度 3/4/5/6/9px：小章与 chips 3px，图标按钮 4px，按钮/输入 5px，壳上条目 6px，纸卡 9px。没有大圆角，没有胶囊。印章是特殊的形：46px 方章（书目/列表里缩为小章），双描边 box-shadow 模拟印泥边框，正文竖排（writing-mode: vertical-rl），静止时带 2° 歪斜定影。边线语言全是 1px 细纸边线（--line/--line-soft），选中态用 2px 靛青底线（页签/索引段）或 2px 鎏金内嵌左标（壳上）。

## Components

各组件的共同性格：细纸边、小圆角、极轻影、靛青交互、等宽数字。

### Buttons
- **Shape:** 5px 圆角
- **Primary:** 靛青底 #2f4f86 + 白字 #ffffff（--on-ink），min-height 38px，padding 0 16px，字重 550，11px。禁用不透明化，换用禁用对 #d4cfc2/#f9f7f1（评审修复项：保持可读）。
- **Hover / Focus:** hover 深一档 #25406f；active 下压 1px（translateY(1px)）；焦点环 2px 靛青 + 4px offset（focus-visible）；过渡 0.16s ease。
- **Secondary:** 纸卡底 + 靛青深字 + 1px 输入边线；hover 转靛青浅底 #e9ecf3。
- **Text button:** 无底无框的靛青文字按钮；icon-text-button 平时 muted 灰、hover 转靛青。
- **Shell 上:** 新建按钮是壳悬浮层底 #242a3a + 鎏金亮字；壳上 icon-button 焦点环换鎏金色。

### Chips
- **Style:** 3px 圆角小章。分类章：靛青浅底 + 靛青深字；标签章：纸上浅底 + muted 字，hover/selected 转靛青浅底。
- **State:** selected 用 1px 靛青浅深边内嵌线区分。

### Cards / Containers
- **Corner Style:** 9px（radius-l）
- **Background:** 纸卡 #fbfaf7，坐于纸面 #f1efe8 之上
- **Shadow Strategy:** shadow-card（见 Elevation）
- **Border:** 1px #dcd7c8
- **Internal Padding:** 18–20px（收紧断点降到 15px）

### Inputs / Fields
- **Style:** 1px 输入边线 #d6d0c0 + 白底 #ffffff，5–6px 圆角；壳上搜索框例外：凹陷底 #141822 + 壳边线。
- **Focus:** 容器 focus-within 换靛青系边线（纸上 #8fa0c4 或 #2f4f86）+ 3px 极淡靛青晕；原生 focus-visible 走全局 2px 靛青环。
- **Error / Disabled:** 错误走错误条（赭浅底 + 赭深字 + 赭边线），不染输入框本身；禁用换禁用对。

### Navigation
- **壳上导航**：透明底 muted 字，hover/选中转壳悬浮层；选中项 2px 鎏金内嵌左标 + 标题提亮，右侧计数等宽。820px 以下壳整体 off-canvas。
- **页签（文章页）**：透明底、muted 字、2px 透明底线；active 靛青字 + 靛青底线 + 600 字重。
- **馆藏索引条**：目录页式——一条纸带分四段，1px 浅线分隔，计数右对齐等宽；active 段靛青底线 + 靛青计数。

### 判定印章（Signature Component）
全应用统一的「章」语言，三种配方：精读 = 朱砂实印（朱红底 + 纸色字 + 双描边印泥）；略读 = 青瓷线印；跳过 = 素墨线印。大章（46px，竖排两字，-2° 歪斜）立在文章页判定块；同一配方缩为小章（3px 圆角、横排）用在壳上历史条目与纸面书目行；无判定时为素墨线印「待分析」。落章动画 `stamp-in`：240ms，cubic-bezier(0.2, 1.4, 0.35, 1)，从 1.5 倍缩放 + 9° 旋入，压到 0.97 回弹后以 2° 歪斜定影；`prefers-reduced-motion` 下全部动画归零。

### 证据校勘注（Signature Component）
分析结论的原文依据列表：等宽编号用衬线老式数字（oldstyle-nums），引文墨为蓝灰 #5c6d8c；条目 hover 转靛青浅底，点击回翻原文并高亮对应段（靛青浅底 + #a9b6d4 边线 + 加深正文墨）。这是「结论必须可溯源」产品原则的视觉形态。

## Do's and Don'ts

### Do:
- **Do** 把新颜色写进 `frontend/src/styles/tokens.css` 并用 var() 引用；其余样式层保持零十六进制/白色字面量（评审已核为零，维持它）。
- **Do** 让壳上元素只用壳族令牌（shell-*、gilt、stamp 亮色配方），纸上元素只用纸族令牌；两套墨阶不混用。
- **Do** 给所有计数、时间、编号加 `font-variant-numeric: tabular-nums`；证据编号用 oldstyle-nums。
- **Do** 保持字号 ≥10px 地板；10px（--text-2xs）只用于不承载必读信息的辅助标注。
- **Do** 交互态一律转靛青族；新增交互组件 hover/focus 必须解析为 indigo 族。
- **Do** 尊重 `prefers-reduced-motion: reduce`（全局已兜底归零，新动画也要能归零）。
- **Do** 图标用 lucide-react 矢量线稿，颜色跟文字墨阶走（muted/faint，hover 转靛青）。

### Don't:
- **Don't** 用鎏金做链接、按钮或正文强调——它是壳的包边与选中/收藏标记，不是强调色。
- **Don't** 用朱砂标错误，或把错误/危险并入朱砂——赭 #a04a1a 与朱砂的色相分家是评审确认的修复项。
- **Don't** 新增阴影令牌或大圆角（>9px）/胶囊形——纸层分离靠 1px 线与三层纸色。
- **Don't** 在工作界面用流式字号（clamp/vw）或 rem 全局缩放——字号是固定 px 刻度。
- **Don't** 把宋体系带进按钮、页签、壳上文字等 UI 壳层；正文与书名之外保持黑体系。
- **Don't** 在纸面上使用纯白 #ffffff 作大面积底色——白只作输入底（--paper-bright）与饱和墨面上的文字（--on-ink）。
