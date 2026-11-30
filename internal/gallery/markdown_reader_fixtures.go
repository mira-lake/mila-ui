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
			b.WriteString("软换行中的压\n缩按照原生正文中的空格呈现。完整的压缩关键词仍可定位。\n\n")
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
		"### 两种缓存回源策略对比\n\n在长会话里，工具调用行只反映过程记录，而真正需要回看的是每一段面向读者的分析与结论：\n\n| 策略 | 峰值穿透次数 | 额外内存 | 适用场景 |\n| :--- | :---: | :---: | :--- |\n| 直接回源 | 高 | 无 | 低并发配置项 |\n| 单飞合并 | 每次 1 次 | 极低 | 热点读接口与详情页 |\n| 后台预刷新 | 接近 0 | 中等 | 固定周期榜单与汇总 |\n\n```go\n// Only wrap visible prose segments with sc.Track; leave tool rows untracked.\nmarkdown.FocusRail(c, &rail, markdown.FocusRailOptions{\n    Height: 520, Enabled: true,\n}, func(sc *markdown.FocusRailScope) {\n    renderToolSummary(c, \"已读取 6 个文件 · 12s\")\n    sc.Track(c, \"reply-1\", func() {\n        markdown.MarkdownReader(c, &replyState, replyText, opts)\n    })\n})\n```\n\n> 上下滚动时，左缘竖线会自动跳过中间的灰色工具行，只在每一段真正的文字回复之间平滑滑移并伸缩高度。",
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
		"### Cache Reload Strategy Comparison\n\nIn long threads, tool-call rows record intermediate steps while the prose replies carry the decisions worth revisiting:\n\n| Strategy | Peak Origin Hits | Extra Memory | Best Fit |\n| :--- | :---: | :---: | :--- |\n| Direct reload | High | None | Low-concurrency config lookups |\n| Single-flight coalesce | 1 per miss | Very low | Hot read endpoints and detail views |\n| Background refresh | Near 0 | Moderate | Scheduled leaderboards and summaries |\n\n```go\n// Only wrap visible prose segments with sc.Track; leave tool rows untracked.\nmarkdown.FocusRail(c, &rail, markdown.FocusRailOptions{\n    Height: 520, Enabled: true,\n}, func(sc *markdown.FocusRailScope) {\n    renderToolSummary(c, \"Read 6 files · 12s\")\n    sc.Track(c, \"reply-1\", func() {\n        markdown.MarkdownReader(c, &replyState, replyText, opts)\n    })\n})\n```\n\n> While scrolling, the leading focus rail skips muted tool rows and smoothly glides and resizes between actual prose replies.",
		"The changes are packaged as a self-contained patch and verified. This configuration is ready to roll out and monitor.",
	},
}

func focusRailThreadFor(locale string) *focusRailThreadContent {
	if markdownIsEnglish(locale) {
		return &focusRailThreadEn
	}
	return &focusRailThreadZh
}
