package gallery

import (
	"fmt"
	"strings"
)

func markdownIsEnglish(locale string) bool {
	return strings.HasPrefix(strings.ToLower(locale), "en")
}

var (
	markdownFindDocZh = buildMarkdownFindDocumentZh()
	markdownFindDocEn = buildMarkdownFindDocumentEn()
)

func markdownFindDocument(locale string) string {
	if markdownIsEnglish(locale) {
		return markdownFindDocEn
	}
	return markdownFindDocZh
}

func buildMarkdownFindDocumentZh() string {
	var b strings.Builder
	b.WriteString("# 上下文压缩指南\n\n[查看发布前检查](#发布前检查) · [阅读策略](https://example.test/guide)\n\n长文阅读时先保留目标与关键决定，再组织可恢复的工作记录。\n\n")
	for i := 1; i <= 18; i++ {
		fmt.Fprintf(&b, "## 阅读阶段 %d\n\n保存原始资料与当前结论，确认下一步需要的证据。文字、表格与代码应保留各自的阅读节奏。\n\n", i)
		switch i {
		case 2:
			b.WriteString("压**缩**保留关键决定，不能丢掉未决问题。\n\n")
		case 5:
			b.WriteString("- [压缩](https://example.test/policy)记录后，继续核对原文。\n\n")
		case 8:
			b.WriteString("| 策略 | 结果 |\n| --- | --- |\n| 压缩 | 保留恢复线索 |\n\n")
		case 11:
			b.WriteString("```go\n// 压缩前保存原始来源。\nconst keepOriginal = true\n```\n\n")
		case 14:
			b.WriteString("软换行中的压\n缩会自然拼合为完整中文词，文内查找可直接命中。\n\n")
		case 17:
			b.WriteString("## 发布前检查\n\n压缩完成后验证引用与原始资料一致。\n\n")
		}
	}
	return b.String()
}

func buildMarkdownFindDocumentEn() string {
	var b strings.Builder
	b.WriteString("# Context Compaction Guide\n\n[Jump to pre-release checklist](#pre-release-checklist) · [Reading policy](https://example.test/guide)\n\nWhen reading long compaction records, preserve goals and key decisions first, then organize recoverable working notes.\n\n")
	for i := 1; i <= 18; i++ {
		fmt.Fprintf(&b, "## Reading Stage %d\n\nKeep the original material alongside current conclusions, and confirm what evidence the next step requires. Prose, tables, and code should each keep their own reading rhythm.\n\n", i)
		switch i {
		case 2:
			b.WriteString("Structured co**mpaction** preserves key decisions and never drops open questions.\n\n")
		case 5:
			b.WriteString("- After recording [compaction](https://example.test/policy), keep checking against the source.\n\n")
		case 8:
			b.WriteString("| Policy | Outcome |\n| --- | --- |\n| Keep compaction | Keeps recovery cues intact |\n\n")
		case 11:
			b.WriteString("```go\n// Save the original source before compaction.\nconst keepOriginal = true\n```\n\n")
		case 14:
			b.WriteString("A soft line break inside comp\naction renders with a space in prose. The complete compaction keyword still matches.\n\n")
		case 17:
			b.WriteString("## Pre-release checklist\n\nAfter compaction finishes, verify citations match the original material.\n\n")
		}
	}
	return b.String()
}

func markdownFocusRailHeading(locale, target string) string {
	if markdownIsEnglish(locale) {
		if target == "code" {
			return "Core Tracking Implementation"
		}
		return "Layout Rhythm Reference"
	}
	if target == "code" {
		return "核心追踪实现"
	}
	return "布局节奏对照表"
}

func markdownFocusRailDocument(locale string) string {
	if markdownIsEnglish(locale) {
		return markdownFocusRailDocEn
	}
	return markdownFocusRailDocZh
}

const markdownFocusRailDocZh = `# 长文阅读的空间锚定

一行克制的左缘细线，让读者在不被打扰的前提下，随时知道视线正停留在哪一块内容。

在技术文档和长篇回复里，标题、短段、长说明、引用块、数据表与多行代码块往往交替出现。传统的整块高亮底色或粗重边框容易喧宾夺主，而留白边缘的动态细线只在视线切换时平滑滑移并伸缩高度，把空间秩序安安静静地交还给文字本身。

## 为什么选择按块追踪

- **短标题与短段落**：竖线迅速收束到紧凑高度，精准框住当前句段。
- **多条要点列表**：竖线自然展开，完整覆盖整个列表容器的起止范围。
- **交界防抖机制**：当阅读锚线短暂落在段间距里时，保持当前聚焦块稳定，不来回跳闪。
- **首末块稳锁**：滚动到顶部时稳锁第一块，滚动到底部时稳锁最后一块，即使文末只有短短一行。

> 好的阅读辅助应当像纸页边缘的一道铅笔竖痕：需要确认位置时一眼可见，沉浸阅读时几乎感觉不到它的存在。

## 布局节奏对照表

| 内容块类型 | 典型高度 | 竖线行为 | 视觉特征 |
| :--- | :--- | :--- | :--- |
| 章节标题 | 紧凑（单行） | 快速收束 | 轻巧落位，不压字 |
| 长说明段落 | 中等（多行） | 随行高展开 | 与正文保持舒适呼吸感 |
| 数据对照表 | 较高（多行） | 完整包覆表高 | 清晰区分表格边界 |
| 多行代码块 | 较高（10+ 行） | 舒展至全块高度 | 不干扰代码选择与复制 |

## 核心追踪实现

下面的 Go 代码块展示了如何在单次布局测量后，结合视口锚线和指数平滑，让竖线的纵坐标与高度同步收敛并在静止后彻底停帧：

` + "```go\n" + `package reader

import "math"

// FocusSpan holds the content-space top and bottom of an active reading block.
type FocusSpan struct {
	Top    float64
	Bottom float64
}

// Advance moves the indicator smoothly toward target and reports whether
// another animation frame is still needed.
func Advance(cur *FocusSpan, target FocusSpan, dtSeconds float64, reduced bool) bool {
	if reduced || dtSeconds <= 0 || dtSeconds >= 1 {
		*cur = target
		return false
	}
	alpha := -math.Expm1(-18 * dtSeconds)
	cur.Top += (target.Top - cur.Top) * alpha
	cur.Bottom += (target.Bottom - cur.Bottom) * alpha
	if math.Abs(target.Top-cur.Top) < 0.25 && math.Abs(target.Bottom-cur.Bottom) < 0.25 {
		*cur = target
		return false
	}
	return true
}
` + "```\n\n" + `## 交互与兼容边界

1. 零值默认关闭：未显式启用时，既有阅读器的边距、排版和自定义块钩子保持完全不变。
2. 连续选区无损：跨段落、表格与代码块的原生拖选、复制以及标题跳转全部照常工作。
3. 减弱动效收敛：开启减弱动效、暂停或隐藏窗口时立即落位，静止后零额外重绘。

## 结语

滚到此处时，左缘竖线会稳稳收束在这一行简短结语的左侧。
`

const markdownFocusRailDocEn = `# Spatial Anchoring for Long-Form Reading

A quiet hairline in the leading margin lets readers confirm which block holds their place without interrupting the flow of text.

In technical documents and long replies, headings, brief paragraphs, detailed explanations, quotes, data tables, and multi-line code blocks alternate constantly. Heavy tinted backgrounds or thick outlines compete with the prose, whereas a restrained margin rail glides and resizes only as the reading position shifts, returning visual priority to the text itself.

## Why Track by Block

- **Short headings and paragraphs**: The rail tightens quickly to frame the active single-line or compact passage.
- **Multi-item lists**: The rail expands smoothly to cover the full vertical span of the list container.
- **Boundary hysteresis**: When the reading anchor briefly crosses vertical spacing between blocks, the active block stays steady without flickering.
- **First and last block lock**: Scrolling to the top locks firmly onto the first block, and reaching the bottom locks onto the final block even when it is a single line.

> Good reading assistance should feel like a light pencil mark in the margin: effortless to spot when checking your place, and quiet enough to vanish while reading.

## Layout Rhythm Reference

| Block Type | Typical Height | Rail Behavior | Visual Character |
| :--- | :--- | :--- | :--- |
| Section heading | Compact (single line) | Snaps tight | Crisp alignment without crowding text |
| Long prose block | Medium (multi-line) | Expands with lines | Preserves comfortable breathing room |
| Data table | Tall (multi-row) | Spans full table height | Clearly frames table boundaries |
| Multi-line code block | Tall (10+ lines) | Stretches across block | Never interferes with selection or copy |

## Core Tracking Implementation

The Go snippet below shows how viewport anchoring and exponential smoothing converge both top and bottom edges after layout measurement and settle with zero idle frames:

` + "```go\n" + `package reader

import "math"

// FocusSpan holds the content-space top and bottom of an active reading block.
type FocusSpan struct {
	Top    float64
	Bottom float64
}

// Advance moves the indicator smoothly toward target and reports whether
// another animation frame is still needed.
func Advance(cur *FocusSpan, target FocusSpan, dtSeconds float64, reduced bool) bool {
	if reduced || dtSeconds <= 0 || dtSeconds >= 1 {
		*cur = target
		return false
	}
	alpha := -math.Expm1(-18 * dtSeconds)
	cur.Top += (target.Top - cur.Top) * alpha
	cur.Bottom += (target.Bottom - cur.Bottom) * alpha
	if math.Abs(target.Top-cur.Top) < 0.25 && math.Abs(target.Bottom-cur.Bottom) < 0.25 {
		*cur = target
		return false
	}
	return true
}
` + "```\n\n" + `## Interaction and Compatibility Boundaries

1. Opt-in by default: Leaving focus rail disabled keeps existing reader margins, typography, and custom block hooks untouched.
2. Intact native selection: Continuous drag selection, clipboard copy, and heading jumps across paragraphs, tables, and code blocks continue working normally.
3. Reduced-motion convergence: Enabling reduced motion, pausing, or hiding the window snaps immediately with zero background repaints once settled.

## Closing Note

Scrolling here locks the leading rail cleanly beside this single-line closing note.
`

type focusRailThreadContent struct {
	User1, User2 string
	Tools        [5]string
	Replies      [5]string
}

var focusRailThreadZh = focusRailThreadContent{
	User1: "最近高峰期商品详情接口的 P99 延迟偶尔会突然飙高，帮我查一下缓存回源和连接池配置，先给一个最小改动方案并跑一下压测。",
	User2: "压测数据降得很明显。另外把几种常见回源策略的取舍列个对照表，再附一段最小接入代码，方便团队评审时直接参考。",
	Tools: [5]string{
		"已读取 6 个文件、检索 14 处调用点 · 12s",
		"已运行 3 条命令、更新 4 个文件",
		"已运行 1 条命令 · go test -bench=BenchmarkCacheLookup ./cache",
		"已核对 3 份接口说明与基准数据",
		"已运行 2 条命令 · 整理变更清单",
	},
	Replies: [5]string{
		"已经定位到高峰期查询延迟抬升的根因：缓存失效瞬间，同一批热点键没有做单飞合并，导致并发请求同时穿透到下游数据库。",
		"已完成两处调整：\n\n- 为热点键的回源路径增加请求合并，避免瞬时重复击穿。\n- 将只读查询的连接等待上限与主写入路径分离，防止慢查询拖垮写入队列。\n\n接下来准备补充回归用例并核对并发表现。",
		"并发基准与回归用例已全部通过，峰值尾延迟从 420ms 回落到 38ms 以内。",
		"### 两种缓存回源策略对比\n\n在长会话里，工具调用行只反映过程记录，而真正需要回看的是每一段面向读者的分析与结论：\n\n| 策略 | 峰值穿透次数 | 额外内存 | 适用场景 |\n| :--- | :---: | :---: | :--- |\n| 直接回源 | 高 | 无 | 低并发配置项 |\n| 单飞合并 | 每次 1 次 | 极低 | 热点读接口与详情页 |\n| 后台预刷新 | 接近 0 | 中等 | 固定周期榜单与汇总 |\n\n```go\n// Only wrap visible prose segments with sc.Track; leave tool rows untracked.\nmarkdown.FocusRail(c, &rail, markdown.FocusRailOptions{\n    Height: 520, Enabled: true,\n}, func(sc *markdown.FocusRailScope) {\n    renderToolSummary(c, \"已读取 6 个文件 · 12s\")\n    sc.Track(c, \"reply-1\", func() {\n        markdown.Reader(c, &replyState, replyText, opts)\n    })\n})\n```\n\n> 上下滚动时，左缘竖线会自动跳过中间的灰色工具行，只在每一段真正的文字回复之间平滑滑移并伸缩高度。",
		"以上改动已整理为独立补丁并验证通过，可以直接按这份配置上线观察。",
	},
}

var focusRailThreadEn = focusRailThreadContent{
	User1: "P99 latency on the product detail endpoint has been spiking during peak traffic. Please inspect the cache reload path and connection pool config, suggest a minimal fix, and run a benchmark.",
	User2: "That latency drop is huge. Could you also put together a comparison table of common cache-reload strategies and include a minimal integration snippet for the team review?",
	Tools: [5]string{
		"Read 6 files and searched 14 call sites · 12s",
		"Ran 3 commands and updated 4 files",
		"Ran 1 command · go test -bench=BenchmarkCacheLookup ./cache",
		"Checked 3 interface specs and benchmark summaries",
		"Ran 2 commands · prepared change summary",
	},
	Replies: [5]string{
		"Found the root cause behind the peak-traffic latency spikes: when hot keys expire, concurrent requests miss the cache at the same time without single-flight coalescing and stampede the downstream database.",
		"Applied two focused changes:\n\n- Added single-flight request coalescing on the hot-key reload path to prevent concurrent cache stampedes.\n- Isolated read-only query connection wait limits from the primary write pool so slow reads cannot stall writes.\n\nNext, I will add regression tests and verify concurrent throughput.",
		"Both the concurrency benchmark and regression suite passed. Peak tail latency dropped from 420ms to under 38ms.",
		"### Cache Reload Strategy Comparison\n\nIn long threads, tool-call rows record intermediate steps while the prose replies carry the decisions worth revisiting:\n\n| Strategy | Peak Origin Hits | Extra Memory | Best Fit |\n| :--- | :---: | :---: | :--- |\n| Direct reload | High | None | Low-concurrency config lookups |\n| Single-flight coalesce | 1 per miss | Very low | Hot read endpoints and detail views |\n| Background refresh | Near 0 | Moderate | Scheduled leaderboards and summaries |\n\n```go\n// Only wrap visible prose segments with sc.Track; leave tool rows untracked.\nmarkdown.FocusRail(c, &rail, markdown.FocusRailOptions{\n    Height: 520, Enabled: true,\n}, func(sc *markdown.FocusRailScope) {\n    renderToolSummary(c, \"Read 6 files · 12s\")\n    sc.Track(c, \"reply-1\", func() {\n        markdown.Reader(c, &replyState, replyText, opts)\n    })\n})\n```\n\n> While scrolling, the leading focus rail skips muted tool rows and smoothly glides and resizes between actual prose replies.",
		"The changes are packaged as a self-contained patch and verified. This configuration is ready to roll out and monitor.",
	},
}

func focusRailThreadFor(locale string) *focusRailThreadContent {
	if markdownIsEnglish(locale) {
		return &focusRailThreadEn
	}
	return &focusRailThreadZh
}

const (
	markdownBasic        = "# 阅读有自己的节奏\n\n在工作台里读一份说明，也值得有清楚的层次与舒服的留白。**重要的结论**靠字重表达，链接与代码各有自己的位置。\n\n## 先看结论\n\n保留原始内容，复用原生阅读与选择，再把它接入真实文档。\n\n### 下一步\n\n从一个完整组件开始，让它能被多个产品使用。\n"
	markdownInline       = "# 行内表达\n\n**结论。**后文紧邻中文；**“强调”**保持语义。*斜体*、~~删除~~与 `inline_code()` 各有用途。\n\n转义的 \\*星号\\* 和代码里的 `**literal**` 不变成强调。English with **中文🙂** stays selectable.\n\n## 标记与换行\n\n<mark>需要记住的一句</mark>，<kbd>Ctrl</kbd> + <kbd>C</kbd>，H<sub>2</sub>O 与 x<sup>2</sup>。\n\n一段文字中的软换行\n继续同一段；两个空格后  \n明确换行。\n"
	markdownLists        = "## 从计划到完成\n\n1. 明确目标\n   - 理解来源与边界\n   - 保留原文\n2. 完成组件\n   1. 实际交互\n   2. 状态与验证\n3. 交给使用它的人\n\n## 只读任务列表\n\n- [x] 完成阅读基础\n- [x] 接入共享代码主题\n- [ ] 由宿主确认真实任务完成\n\n勾选是文档已有内容，不会在这里执行任务或修改原文。\n"
	markdownQuotes       = "> 一段引用需要留出空间，\n> 让它与正文形成清楚、安静的关系。\n\n> [!NOTE]\n> 阅读状态属于当前文档与窗口。\n\n> [!TIP]\n> 选中正文后可以直接复制。\n\n> [!IMPORTANT]\n> 原文导出与渲染后的文本复制各有自己的用途。\n\n> [!WARNING]\n> 这是一份本地示例，不代表服务执行结果。\n\n> [!CAUTION]\n> 不要把未提供的内容当成空文件。\n"
	markdownTables       = "## 一张工作表\n\n| 组件 | 状态 | 接入方式 |\n| :--- | :---: | ---: |\n| 文件树 | 已有 | `FileTree` |\n| 代码编辑器 | 已有 | `CodeEditor` |\n| 差异对比 | 已有 | `DiffViewer` |\n| **阅读器** | 本地示例 | `MarkdownReader` |\n"
	markdownTablesNarrow = "## 长内容与窄窗口\n\n| 原始字段 | 说明 |\n| --- | --- |\n| original_document_version | 与当前窗口持有的文档版本一同传给宿主，避免迟到结果套用到另一个对象。 |\n| source | https://example.test/a/long/path/to/the/original/document?locale=zh-Hans&include=metadata |\n"
	markdownLinks        = "# 文档导航\n\n[跳到安装说明](#安装说明) · [查看参考](https://example.test/guide) · [相对路径](guide/setup.md)\n\n这一段包含一个脚注[^source]。链接右键菜单由宿主提供，点击只记录本地意图。\n\n## 使用方式\n\n保留这份文档的阅读状态，让导航到章节的请求跟随原文档。\n\n### 章节锚点\n\n点击页内锚点时，阅读器会将目标标题滚动到当前可见区域。目标章节离文档开头足够远时，跳转前后的位置变化一目了然。\n\n### 外部与相对链接\n\n外部链接与相对路径不会直接打开浏览器或读取本地文件，而是通过宿主回调上报原始目标，便于按当前文档上下文决定如何响应。\n\n### 右键菜单与脚注\n\n在链接上呼出右键菜单时，可以记录链接意图或复用原生编辑项；正文中的脚注引用与文末条目保持对应。\n\n## 安装说明\n\n这里只展示本地章节导航，不执行安装。\n\n实际接入时，由宿主持有文档内容与滚动状态，并在需要定位章节时把锚点交给阅读器处理。\n\n- 保持原始 Markdown 来源不变，由宿主决定是否允许打开外链。\n- 通过 `OnLink` 回调区分 `#` 锚点、相对路径与外部地址。\n- 目标章节位于视口之外时，点击页内锚点会直接定位到该节。\n\n如需在更长文档中结合目录与外部跳转按钮使用，可以参考长文档示例中的标题追踪方式。\n\n[^source]: 来源是当前示例，不包含网络读取。\n"
	markdownCode         = "## 声明语言的代码\n\n```go\npackage main\n\n// 保留原有缩进与内容。\nfunc greet(name string) string {\n\treturn \"hello, \" + name\n}\n```\n\n```typescript\nconst enabled: boolean = true;\nexport const label = `Hello ${enabled}`;\n```\n\n```json\n{\"enabled\": true, \"name\": \"中文🙂\"}\n```\n\n```python\ndef greet(name):\n    return f\"hello, {name}\"\n```\n\n```unknown-language\nunknown syntax stays plain: <keep> & source\n```\n"
	markdownLongCode     = "## 长行阅读\n\n```typescript\nexport const report = { title: \"中文与 English\", endpoint: \"https://example.test/reports/original-path?include=title,description,metadata,owner,permissions,history&locale=zh-Hans\", columns: [\"name\", \"duration\", \"status\", \"details\"] };\n```\n\n代码默认横向滚动。工具条可明确切换换行，原文保持不变。\n"

	markdownBasicEn        = "# Reading Has Its Own Rhythm\n\nEven inside a workbench, documentation deserves clear hierarchy and calm breathing room. **Key conclusions** stand out through weight, while links and code keep their own visual roles.\n\n## Start with the Conclusion\n\nPreserve the original Markdown, reuse native reading and selection, and wire it into real documents.\n\n### Next Step\n\nBegin with one complete component that multiple products can share.\n"
	markdownInlineEn       = "# Inline Expression\n\n**Conclusion.** Text follows punctuation cleanly; **\"Emphasis\"** preserves intent. *Italic*, ~~strikethrough~~, and `inline_code()` each have a clear role.\n\nEscaped \\*asterisks\\* and `**literal**` inside code never turn into emphasis. English with **中文🙂** stays selectable.\n\n## Highlights and Line Breaks\n\n<mark>A line worth remembering</mark>, <kbd>Ctrl</kbd> + <kbd>C</kbd>, H<sub>2</sub>O, and x<sup>2</sup>.\n\nA soft line break inside a paragraph\ncontinues the same paragraph; two trailing spaces  \nforce an explicit line break.\n"
	markdownListsEn        = "## From Plan to Delivery\n\n1. Clarify the goal\n   - Understand source material and boundaries\n   - Keep the original text intact\n2. Build the component\n   1. Real interaction\n   2. State and verification\n3. Hand off to consumers\n\n## Read-Only Task List\n\n- [x] Establish reading fundamentals\n- [x] Connect shared code themes\n- [ ] Let the host confirm real task completion\n\nCheckboxes reflect document content only; this reader does not execute tasks or mutate the source.\n"
	markdownQuotesEn       = "> A blockquote needs room around it\n> so it forms a clear, calm relationship with the surrounding prose.\n\n> [!NOTE]\n> Reading state belongs to the current document and window.\n\n> [!TIP]\n> Selected prose can be copied directly.\n\n> [!IMPORTANT]\n> Exporting raw source and copying rendered text serve distinct purposes.\n\n> [!WARNING]\n> This is a local example and does not represent live service output.\n\n> [!CAUTION]\n> Do not treat missing content as an empty file.\n"
	markdownTablesEn       = "## Component Worksheet\n\n| Component | Status | Integration |\n| :--- | :---: | ---: |\n| File tree | Ready | `FileTree` |\n| Code editor | Ready | `CodeEditor` |\n| Diff viewer | Ready | `DiffViewer` |\n| **Reader** | Local example | `MarkdownReader` |\n"
	markdownTablesNarrowEn = "## Long Content in Narrow Viewports\n\n| Source Field | Notes |\n| --- | --- |\n| original_document_version | Sent to the host alongside the document version held by the current window so late results never apply to another document. |\n| source | https://example.test/a/long/path/to/the/original/document?locale=zh-Hans&include=metadata |\n"
	markdownLinksEn        = "# Document Navigation\n\n[Jump to Setup Notes](#setup-notes) · [View Reference](https://example.test/guide) · [Relative Path](guide/setup.md)\n\nThis paragraph includes a footnote[^source]. Link context menus are supplied by the host, and clicking only records local intent.\n\n## How It Works\n\nKeep reading state attached to this document so section navigation follows the original source.\n\n### Section Anchors\n\nClicking an in-page anchor scrolls the target heading into the visible viewport. When the section sits far below the start of the document, the jump is immediately clear.\n\n### External and Relative Links\n\nExternal URLs and relative paths do not open a browser or read local files directly; instead they report the raw target through the host callback so each app decides how to respond.\n\n### Context Menu and Footnotes\n\nOpening a context menu on a link lets the host record link intent or reuse standard edit items, while inline footnote references stay paired with the entries at the end.\n\n## Setup Notes\n\nThis section demonstrates local anchor navigation only and performs no installation.\n\nIn a real integration, the host owns the document content and scroll state and hands anchor navigation to the reader when needed.\n\n- Keep the original Markdown intact and let the host decide whether external links may open.\n- Distinguish `#` anchors, relative paths, and external URLs through `OnLink`.\n- When a target heading is outside the viewport, clicking its anchor scrolls straight to that section.\n\nFor longer documents paired with a table of contents or external jump buttons, see the long-document example.\n\n[^source]: Content comes from this local example without network access.\n"
	markdownCodeEn         = "## Fenced Code Blocks\n\n```go\npackage main\n\n// Keep original indentation and content.\nfunc greet(name string) string {\n\treturn \"hello, \" + name\n}\n```\n\n```typescript\nconst enabled: boolean = true;\nexport const label = `Hello ${enabled}`;\n```\n\n```json\n{\"enabled\": true, \"name\": \"中文🙂\"}\n```\n\n```python\ndef greet(name):\n    return f\"hello, {name}\"\n```\n\n```unknown-language\nunknown syntax stays plain: <keep> & source\n```\n"
	markdownLongCodeEn     = "## Long-Line Reading\n\n```typescript\nexport const report = { title: \"中文与 English\", endpoint: \"https://example.test/reports/original-path?include=title,description,metadata,owner,permissions,history&locale=en\", columns: [\"name\", \"duration\", \"status\", \"details\"] };\n```\n\nCode scrolls horizontally by default. The toolbar explicitly toggles wrapping while keeping the source intact.\n"
	markdownSourceZh       = "# 原始文稿\r\n\r\n保留尾空格。  \r\n\t原有制表符\r\n\r\n```go\r\nvalue := 42\r\n```\r\n"
	markdownSourceEn       = "# Original Source\r\n\r\nPreserve trailing spaces.  \r\n\tOriginal tab character\r\n\r\n```go\r\nvalue := 42\r\n```\r\n"
	markdownFallbacksZh    = "## 图片与透明回退\n\n![未提供图像字节时显示的替代文字](https://example.test/image.png)\n\n## 原始HTML\n\n<div data-example=\"raw\">原始 HTML 块按文本展示。</div>\n\n## 公式与图表源码\n\n\\[E = mc^2\\]\n\n```mermaid\nflowchart LR\n  Read --> Understand\n```\n\n本示例未配置图片加载器、公式或图表服务。\n"
	markdownFallbacksEn    = "## Images and Transparent Fallbacks\n\n![Alternative text shown when image bytes are not provided](https://example.test/image.png)\n\n## Raw HTML\n\n<div data-example=\"raw\">Raw HTML blocks render transparently as plain text.</div>\n\n## Formula and Diagram Source\n\n\\[E = mc^2\\]\n\n```mermaid\nflowchart LR\n  Read --> Understand\n```\n\nThis example configures no image loader, math engine, or diagram service.\n"
)

var (
	markdownLongDocZh = buildMarkdownLongDocumentZh()
	markdownLongDocEn = buildMarkdownLongDocumentEn()
)

func buildMarkdownLongDocumentZh() string {
	var b strings.Builder
	b.WriteString("# 一份长文档\n\n[跳到第24节](#section-24)\n\n")
	for j := 1; j <= 30; j++ {
		fmt.Fprintf(&b, "## Section %d\n\n第%d节说明。原生Markdown缓存解析与文字布局，每帧仍构造文档块；更长历史应由宿主按章节或消息组织。\n\n", j, j)
	}
	return b.String()
}

func buildMarkdownLongDocumentEn() string {
	var b strings.Builder
	b.WriteString("# Long Document\n\n[Jump to Section 24](#section-24)\n\n")
	for j := 1; j <= 30; j++ {
		fmt.Fprintf(&b, "## Section %d\n\nNotes for Section %d. Native Markdown caches parsing and text layout while still building document blocks each frame; longer histories should be organized by section or message by the host.\n\n", j, j)
	}
	return b.String()
}

func markdownSampleFor(i int, locale string) string {
	if markdownIsEnglish(locale) {
		switch i {
		case 0:
			return markdownBasicEn
		case 1:
			return markdownInlineEn
		case 2:
			return markdownListsEn
		case 3:
			return markdownQuotesEn
		case 4:
			return markdownTablesEn
		case 5:
			return markdownLinksEn
		case 6, 8:
			return markdownCodeEn
		case 7:
			return markdownLongCodeEn
		case 9:
			return markdownSourceEn
		case 10:
			return markdownFallbacksEn
		case 11:
			return markdownLongDocEn
		default:
			return markdownBasicEn
		}
	}
	switch i {
	case 0:
		return markdownBasic
	case 1:
		return markdownInline
	case 2:
		return markdownLists
	case 3:
		return markdownQuotes
	case 4:
		return markdownTables
	case 5:
		return markdownLinks
	case 6, 8:
		return markdownCode
	case 7:
		return markdownLongCode
	case 9:
		return markdownSourceZh
	case 10:
		return markdownFallbacksZh
	case 11:
		return markdownLongDocZh
	default:
		return markdownBasic
	}
}

func markdownTablesNarrowFor(locale string) string {
	if markdownIsEnglish(locale) {
		return markdownTablesNarrowEn
	}
	return markdownTablesNarrow
}

type markdownPartialEntry struct{ ID, Open, Closed string }

var markdownPartial = []markdownPartialEntry{
	{"emphasis", "## 尚未写完\n\n这是一句 **尚未结束的强调", "## 尚未写完\n\n这是一句 **尚未结束的强调**，现在完成了。\n"},
	{"link", "正文中的 [参考说明](https://example.test/gu", "正文中的 [参考说明](https://example.test/guide) 已完成。\n"},
	{"code", "```go\nfunc greet() string {\n\treturn \"hello", "```go\nfunc greet() string {\n\treturn \"hello\"\n}\n```\n"},
	{"table", "| 组件 | 状态 |\n", "| 组件 | 状态 |\n| --- | --- |\n| 阅读器 | 本地示例 |\n"},
	{"math", "尚未结束的公式：\\(x_i + ", "尚未结束的公式：\\(x_i + y_i\\)。\n"},
}

var markdownPartialEn = []markdownPartialEntry{
	{"emphasis", "## Still Writing\n\nThis sentence has **unfinished emphasis", "## Still Writing\n\nThis sentence has **unfinished emphasis**, and now it is complete.\n"},
	{"link", "Reference link [Reading Guide](https://example.test/gu", "Reference link [Reading Guide](https://example.test/guide) is complete.\n"},
	{"code", "```go\nfunc greet() string {\n\treturn \"hello", "```go\nfunc greet() string {\n\treturn \"hello\"\n}\n```\n"},
	{"table", "| Component | Status |\n", "| Component | Status |\n| --- | --- |\n| Reader | Local example |\n"},
	{"math", "Unfinished formula: \\(x_i + ", "Unfinished formula: \\(x_i + y_i\\).\n"},
}

func markdownPartialFor(locale string) []markdownPartialEntry {
	if markdownIsEnglish(locale) {
		return markdownPartialEn
	}
	return markdownPartial
}

type markdownStreamFixture struct {
	Base    string
	Initial string
	Chunks  []string
}

var (
	markdownStreamChunksZh = []string{"先保留原文。", "再接上原生阅读与选择。\n\n", "### 一段代码\n\n", "```go\n", "func greet() string {\n", "\treturn \"hello\"\n", "}\n", "```\n\n", "- 已有内容继续可读\n", "- 新内容按原回复追加\n\n", "**现在，这份示例回复完成了。**\n"}
	markdownStreamChunksEn = []string{"Keep source first. ", "Add native selection.\n\n", "### Sample Code\n\n", "```go\n", "func greet() string {\n", "\treturn \"hello\"\n", "}\n", "```\n\n", "- Earlier lines stay readable\n", "- New chunks append cleanly\n\n", "**Sample reply complete.**\n"}
)

func markdownStreamFixtureFor(i int, locale string) markdownStreamFixture {
	if markdownIsEnglish(locale) {
		if i == 14 {
			base := "Select this English and 中文 text first, then start appending. The selection stays intact and Copy still reads the original range.\n\n"
			return markdownStreamFixture{Base: base, Initial: base, Chunks: markdownStreamChunksEn}
		}
		return markdownStreamFixture{
			Base:    "## Streaming Reply in Progress\n\n",
			Initial: "## Streaming Reply in Progress\n\nArrived content is readable and copyable right away.\n\n",
			Chunks:  markdownStreamChunksEn,
		}
	}
	if i == 14 {
		base := "先选中这段中文与 English，再开始追加。选区应保留，复制仍来自选中的原有文字。\n\n"
		return markdownStreamFixture{Base: base, Initial: base, Chunks: markdownStreamChunksZh}
	}
	return markdownStreamFixture{
		Base:    "## 一份正在形成的回复\n\n",
		Initial: "## 一份正在形成的回复\n\n已经到达的内容可以先读，也可以选择和复制。\n\n",
		Chunks:  markdownStreamChunksZh,
	}
}

func markdownStreamThreadMessages(locale string) (question, context string) {
	if markdownIsEnglish(locale) {
		return "**Question**\n\nHow do we compose a Workspace?",
			"**Context**\n\nFile tree, editor, and diff are ready."
	}
	return "**问题**\n\n如何把组件拼成一个 Workspace？",
		"**已有上下文**\n\n文件树、编辑器与差异对比已经准备好。"
}

func (d *markdownReaderDemo) syncLocale(i int, locale string) {
	if locale == "" || d.locale == locale {
		return
	}
	prevLocale := d.locale
	d.locale = locale
	cur := d.Source.Peek()
	switch {
	case i <= 11:
		if cur == markdownSampleFor(i, prevLocale) {
			d.Source.Set(markdownSampleFor(i, locale))
		}
	case i == 13:
		id := d.Choice.Peek()
		var prevEntry, nextEntry markdownPartialEntry
		for _, p := range markdownPartialFor(prevLocale) {
			if p.ID == id {
				prevEntry = p
				break
			}
		}
		for _, p := range markdownPartialFor(locale) {
			if p.ID == id {
				nextEntry = p
				break
			}
		}
		if nextEntry.ID != "" {
			d.StreamBase = nextEntry.Open
			switch cur {
			case prevEntry.Open:
				d.Source.Set(nextEntry.Open)
			case prevEntry.Closed:
				d.Source.Set(nextEntry.Closed)
			}
		}
	case i == 12 || i == 14 || i == 15:
		prev := markdownStreamFixtureFor(i, prevLocale)
		next := markdownStreamFixtureFor(i, locale)
		d.StreamBase = next.Base
		d.Chunks = next.Chunks
		switch {
		case cur == prev.Initial:
			d.Source.Set(next.Initial)
			if i == 15 {
				d.seenSourceLen = len(next.Initial)
			}
		case cur == prev.Base+strings.Join(prev.Chunks[:min(d.Chunk, len(prev.Chunks))], ""):
			rebuilt := next.Base + strings.Join(next.Chunks[:min(d.Chunk, len(next.Chunks))], "")
			d.Source.Set(rebuilt)
			if i == 15 && !d.hasNewBelow.Peek() {
				d.seenSourceLen = len(rebuilt)
			}
		}
	}
}
