package gallery

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	uimarkdown "github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

var markdownReaderIDs = []string{"markdown-reader-basic", "markdown-reader-inline", "markdown-reader-lists", "markdown-reader-quotes", "markdown-reader-tables", "markdown-reader-links", "markdown-reader-code", "markdown-reader-wrap", "markdown-reader-themes", "markdown-reader-source", "markdown-reader-fallbacks", "markdown-reader-document", "markdown-stream-reply", "markdown-stream-incomplete", "markdown-stream-selection", "markdown-stream-messages", "markdown-reader-find", "markdown-focus-rail"}

func markdownReaderIndex(id string) int { return slices.Index(markdownReaderIDs, id) }

type markdownReaderFamily struct{ Forms, Previews, Modules [18]*markdownReaderDemo }

func (f *markdownReaderFamily) form(i int, preview bool) *markdownReaderDemo {
	a := &f.Forms
	if preview {
		a = &f.Previews
	}
	if a[i] == nil {
		a[i] = newMarkdownReaderDemo(i)
	}
	return a[i]
}
func (f *markdownReaderFamily) module(i int) *markdownReaderDemo {
	if f.Modules[i] == nil {
		f.Modules[i] = newMarkdownReaderDemo(i)
	}
	return f.Modules[i]
}

type markdownReaderDemo struct {
	Reader                                                         uimarkdown.State
	Messages                                                       [2]uimarkdown.State
	ThreadRail                                                     uimarkdown.FocusRailState
	ThreadReplies                                                  [5]uimarkdown.State
	Handles                                                        [3]ui.Element
	Source, Style, Mode, Body, Choice, Reveal, Feedback, FocusMode *ui.Signal[string]
	Raw, FocusRail, ReduceMotion, Done, Running                    *ui.Signal[bool]
	jumpHeading                                                    *ui.Signal[string]
	StreamBase                                                     string
	Chunk                                                          int
	Chunks                                                         []string
	Due, PausedAt                                                  time.Time
	List                                                           *ui.ListElement[string, string]
	SourceScroll, StreamScroll                                     *ui.ScrollState
	railFrame                                                      ui.Element
	seenSourceLen                                                  int
	hasNewBelow                                                    *ui.Signal[bool]
	resumingFollow                                                 bool
	resumeTarget                                                   float32
	code                                                           exampleCodeCache
	surfaceTheme                                                   *ui.Theme
	surfaceParent                                                  ui.Theme
}

const markdownBasic = "# 阅读有自己的节奏\n\n在工作台里读一份说明，也值得有清楚的层次与舒服的留白。**重要的结论**靠字重表达，链接与代码各有自己的位置。\n\n## 先看结论\n\n保留原始内容，复用原生阅读与选择，再把它接入真实文档。\n\n### 下一步\n\n从一个完整组件开始，让它能被多个产品使用。\n"
const markdownInline = "# 行内表达\n\n**结论。**后文紧邻中文；**“强调”**保持语义。*斜体*、~~删除~~与 `inline_code()` 各有用途。\n\n转义的 \\*星号\\* 和代码里的 `**literal**` 不变成强调。English with **中文🙂** stays selectable.\n\n## 标记与换行\n\n<mark>需要记住的一句</mark>，<kbd>Ctrl</kbd> + <kbd>C</kbd>，H<sub>2</sub>O 与 x<sup>2</sup>。\n\n一段文字中的软换行\n继续同一段；两个空格后  \n明确换行。\n"
const markdownLists = "## 从计划到完成\n\n1. 明确目标\n   - 理解来源与边界\n   - 保留原文\n2. 完成组件\n   1. 实际交互\n   2. 状态与验证\n3. 交给使用它的人\n\n## 只读任务列表\n\n- [x] 完成阅读基础\n- [x] 接入共享代码主题\n- [ ] 由宿主确认真实任务完成\n\n勾选是文档已有内容，不会在这里执行任务或修改原文。\n"
const markdownQuotes = "> 一段引用需要留出空间，\n> 让它与正文形成清楚、安静的关系。\n\n> [!NOTE]\n> 阅读状态属于当前文档与窗口。\n\n> [!TIP]\n> 选中正文后可以直接复制。\n\n> [!IMPORTANT]\n> 原文导出与渲染后的文本复制各有自己的用途。\n\n> [!WARNING]\n> 这是一份本地示例，不代表服务执行结果。\n\n> [!CAUTION]\n> 不要把未提供的内容当成空文件。\n"
const markdownTables = "## 一张工作表\n\n| 组件 | 状态 | 接入方式 |\n| :--- | :---: | ---: |\n| 文件树 | 已有 | `FileTree` |\n| 代码编辑器 | 已有 | `CodeEditor` |\n| 差异对比 | 已有 | `DiffViewer` |\n| **阅读器** | 本地示例 | `MarkdownReader` |\n\n## 长内容与窄窗口\n\n| 原始字段 | 说明 |\n| --- | --- |\n| original_document_version | 与当前窗口持有的文档版本一同传给宿主，避免迟到结果套用到另一个对象。 |\n| source | https://example.test/a/long/path/to/the/original/document?locale=zh-Hans&include=metadata |\n"
const markdownLinks = "# 文档导航\n\n[跳到安装说明](#安装说明) · [查看参考](https://example.test/guide) · [相对路径](guide/setup.md)\n\n这一段包含一个脚注[^source]。链接右键菜单由宿主提供，点击只记录本地意图。\n\n## 使用方式\n\n保留这份文档的阅读状态，让导航到章节的请求跟随原文档。\n\n" + "说明文字。\n\n" + "## 安装说明\n\n这里只展示本地章节导航，不执行安装。\n\n[^source]: 来源是当前示例，不包含网络读取。\n"
const markdownCode = "## 声明语言的代码\n\n```go\npackage main\n\n// 保留原有缩进与内容。\nfunc greet(name string) string {\n\treturn \"hello, \" + name\n}\n```\n\n```typescript\nconst enabled: boolean = true;\nexport const label = `Hello ${enabled}`;\n```\n\n```json\n{\"enabled\": true, \"name\": \"中文🙂\"}\n```\n\n```python\ndef greet(name):\n    return f\"hello, {name}\"\n```\n\n```unknown-language\nunknown syntax stays plain: <keep> & source\n```\n"
const markdownLongCode = "## 长行阅读\n\n```typescript\nexport const report = { title: \"中文与 English\", endpoint: \"https://example.test/reports/original-path?include=title,description,metadata,owner,permissions,history&locale=zh-Hans\", columns: [\"name\", \"duration\", \"status\", \"details\"] };\n```\n\n代码默认横向滚动。工具条可明确切换换行，原文保持不变。\n"

var markdownPartial = []struct{ ID, Open, Closed string }{
	{"emphasis", "## 尚未写完\n\n这是一句 **尚未结束的强调", "## 尚未写完\n\n这是一句 **尚未结束的强调**，现在完成了。\n"},
	{"link", "正文中的 [参考说明](https://example.test/gu", "正文中的 [参考说明](https://example.test/guide) 已完成。\n"},
	{"code", "```go\nfunc greet() string {\n\treturn \"hello", "```go\nfunc greet() string {\n\treturn \"hello\"\n}\n```\n"},
	{"table", "| 组件 | 状态 |\n", "| 组件 | 状态 |\n| --- | --- |\n| 阅读器 | 本地示例 |\n"},
	{"math", "尚未结束的公式：\\(x_i + ", "尚未结束的公式：\\(x_i + y_i\\)。\n"},
}

func newMarkdownReaderDemo(i int) *markdownReaderDemo {
	d := &markdownReaderDemo{
		Style: ui.NewSignal("mila"), Mode: ui.NewSignal("auto"), Body: ui.NewSignal(strconv.Itoa(int(theme.TokensFor(nil).Typography.ReadingSize))),
		Choice: ui.NewSignal("emphasis"), Reveal: ui.NewSignal("word"), Feedback: ui.NewSignal(""), FocusMode: ui.NewSignal("conversation"),
		Raw: ui.NewSignal(false), FocusRail: ui.NewSignal(i == 17), ReduceMotion: ui.NewSignal(false),
		Done: ui.NewSignal(i < 12 || i > 15), Running: ui.NewSignal(false), jumpHeading: ui.NewSignal(""), hasNewBelow: ui.NewSignal(false),
		SourceScroll: ui.NewScrollState(), StreamScroll: ui.NewScrollState(),
	}
	source := markdownBasic
	samples := []string{markdownBasic, markdownInline, markdownLists, markdownQuotes, markdownTables, markdownLinks, markdownCode, markdownLongCode, markdownCode, "# 原始文稿\r\n\r\n保留尾空格。  \r\n\t原有制表符\r\n\r\n```go\r\nvalue := 42\r\n```\r\n", "## 图片与透明回退\n\n![未提供图像字节时显示的替代文字](https://example.test/image.png)\n\n## 原始HTML\n\n<div data-example=\"raw\">原始 HTML 块按文本展示。</div>\n\n## 公式与图表源码\n\n\\[E = mc^2\\]\n\n```mermaid\nflowchart LR\n  Read --> Understand\n```\n\n本示例未配置图片加载器、公式或图表服务。\n"}
	if i < len(samples) {
		source = samples[i]
	}
	if i == 11 {
		var b strings.Builder
		b.WriteString("# 一份长文档\n\n[跳到第24节](#section-24)\n\n")
		for j := 1; j <= 30; j++ {
			fmt.Fprintf(&b, "## Section %d\n\n第%d节说明。原生Markdown缓存解析与文字布局，每帧仍构造文档块；更长历史应由宿主按章节或消息组织。\n\n", j, j)
		}
		source = b.String()
	}
	if i == 16 {
		source = markdownFindDocument("zh-Hans")
	}
	if i == 17 {
		source = markdownFocusRailDocument("zh-Hans")
	}
	d.Reader.Native.OnLink = func(dest string) {
		if i == 11 && dest == "#section-24" {
			d.jumpHeading.Set("Section 24")
			return
		}
		if strings.HasPrefix(dest, "#") {
			d.Reader.ScrollToAnchor(dest)
			return
		}
		d.Feedback.Set(dest)
	}
	if i >= 12 && i <= 15 {
		d.Reader.Native.Reveal = &markdown.Reveal{Unit: markdown.AtOnce, Fade: -1}
		d.StreamBase = "## 一份正在形成的回复\n\n"
		source = "## 一份正在形成的回复\n\n已经到达的内容可以先读，也可以选择和复制。\n\n"
		d.Chunks = []string{"先保留原文。", "再接上原生阅读与选择。\n\n", "### 一段代码\n\n", "```go\n", "func greet() string {\n", "\treturn \"hello\"\n", "}\n", "```\n\n", "- 已有内容继续可读\n", "- 新内容按原回复追加\n\n", "**现在，这份示例回复完成了。**\n"}
		if i == 13 {
			d.StreamBase = markdownPartial[0].Open
			source = d.StreamBase
		}
		if i == 14 {
			d.StreamBase = "先选中这段中文与 English，再开始追加。选区应保留，复制仍来自选中的原有文字。\n\n"
			source = d.StreamBase
		}
		if i == 15 {
			d.seenSourceLen = len(source)
			d.Reader.Native.ShareSelection = true
			for j := range d.Messages {
				d.Messages[j].Native.ShareSelection = true
			}
		}
	}
	d.Source = ui.NewSignal(source)
	return d
}
func markdownCopy(locale, key string) string { return galleryText(locale, "markdownReader"+key) }
func markdownRevealUnit(id string) (markdown.RevealUnit, string) {
	switch id {
	case "character":
		return markdown.ByCharacter, "ByCharacter"
	case "line":
		return markdown.ByLine, "ByLine"
	case "once":
		return markdown.AtOnce, "AtOnce"
	default:
		return markdown.ByWord, "ByWord"
	}
}

func (d *markdownReaderDemo) start() {
	if d.Running.Peek() || len(d.Chunks) == 0 {
		return
	}
	unit, _ := markdownRevealUnit(d.Reveal.Peek())
	d.Reader.Native.Reveal = &markdown.Reveal{Unit: unit, CatchUp: 140 * time.Millisecond, Fade: 700 * time.Millisecond}
	d.Chunk, d.Due, d.PausedAt = 0, time.Time{}, time.Time{}
	d.resumingFollow, d.resumeTarget, d.seenSourceLen = false, 0, len(d.StreamBase)
	d.hasNewBelow.Set(false)
	d.Done.Set(false)
	d.Source.Set(d.StreamBase)
	if d.List != nil {
		d.List.ScrollToEnd()
	}
	d.Running.Set(true)
}

func (d *markdownReaderDemo) watchStream(active func() bool) {
	c := ui.Current()
	const interval = 110 * time.Millisecond
	ui.Watch(func() bool { return d.Running.Get() && active() }, func(run, _ bool) {
		if !run {
			return
		}
		if d.Due.IsZero() {
			d.Due = c.Now().Add(interval)
		} else if !d.PausedAt.IsZero() {
			d.Due = d.Due.Add(c.Now().Sub(d.PausedAt))
		}
		d.PausedAt = time.Time{}
		var cancel func()
		var appendChunk func()
		appendChunk = func() {
			if !d.Running.Peek() || !ui.Untrack(active) {
				return
			}
			d.Source.Set(d.Source.Peek() + d.Chunks[d.Chunk])
			d.Chunk++
			if d.Chunk == len(d.Chunks) {
				d.Done.Set(true)
				d.Running.Set(false)
				return
			}
			d.Due = c.Now().Add(interval)
			cancel = c.After(interval, appendChunk)
		}
		cancel = c.After(max(0, d.Due.Sub(c.Now())), appendChunk)
		ui.OnCleanup(func() {
			cancel()
			if d.Running.Peek() && d.PausedAt.IsZero() {
				d.PausedAt = c.Now()
			}
		})
	})
}

func (d *markdownReaderDemo) resolvedStyle(i int, globalStyle codeblock.CodeStyle) codeblock.CodeStyle {
	if i != 8 && i != 16 && globalStyle != codeblock.CodeStyleAuto {
		return globalStyle
	}
	return codeblock.CodeStyle(d.Style.Get())
}

func (d *markdownReaderDemo) resolvedBodySize() float32 {
	body, _ := strconv.ParseFloat(d.Body.Get(), 32)
	return float32(body)
}

func (d *markdownReaderDemo) bindReaderState(st *uimarkdown.State, i int, globalStyle codeblock.CodeStyle, trackFocusRail bool) {
	if i == 8 || i == 16 || globalStyle == codeblock.CodeStyleAuto {
		ui.Watch(d.Style.Get, func(next, _ string) {
			st.SetStyle(codeblock.CodeStyle(next))
		})
	}
	ui.Watch(d.Mode.Get, func(next, _ string) {
		st.SetColorMode(codeblock.CodeColorMode(next))
	})
	if trackFocusRail {
		ui.Watch(d.FocusRail.Get, func(next, _ bool) {
			st.SetFocusRail(next)
		})
	}
}

func (d *markdownReaderDemo) options(i int, active func() bool, globalStyle codeblock.CodeStyle, bodySize float32) uimarkdown.MarkdownReaderOptions {
	o := uimarkdown.MarkdownReaderOptions{
		Title: prop.Str("README.md"), Label: prop.Str("document"), Height: markdownReaderHeight(i),
		BodySize:  bodySize,
		Style:     ui.Untrack(func() codeblock.CodeStyle { return d.resolvedStyle(i, globalStyle) }),
		ColorMode: codeblock.CodeColorMode(d.Mode.Peek()),
		Controls:  true, CopySource: true, CopyCode: i == 6 || i == 7 || i == 8 || i == 17,
		Paused: func() bool { return !active() || d.Raw.Get() }, Find: i == 16, TrackHeadings: i == 11 || i == 17,
	}
	if i >= 12 && i <= 15 {
		o.Title = prop.Str("reply.md")
		o.Streaming = inverted(d.Done)
	}
	if i == 17 {
		o.FocusRail = d.FocusRail.Peek()
	}
	return o
}

// Short documents flow naturally. Long documents and replies keep a stable
// viewport so appending content does not move the demo controls out of reach.
func markdownReaderHeight(i int) float32 {
	switch i {
	case 4, 6, 8, 11, 16:
		return 340
	case 17:
		return 480
	case 9:
		return 220
	case 12, 14:
		return 300
	case 13:
		return 200
	default:
		return 0
	}
}

func renderMarkdownReader(i int, d *markdownReaderDemo, active bool) {
	renderMarkdownReaderWithStyle(i, d, active, codeblock.CodeStyleAuto)
}

func renderMarkdownReaderWithStyle(i int, d *markdownReaderDemo, active bool, globalStyle codeblock.CodeStyle) {
	mountMarkdownReader(i, d, func() bool { return active }, globalStyle)
}

func mountMarkdownReader(i int, d *markdownReaderDemo, active func() bool, globalStyle codeblock.CodeStyle) {
	c := ui.Current()
	ui.OnCleanup(func() { clear(d.Handles[:]); d.railFrame = ui.Element{} })
	parent := theme.TokensOf()
	surface := ui.NewMemo(func() *theme.Tokens {
		tok := parent.Get()
		face := tok.Native
		if face == nil {
			face = theme.Theme(tok.Mode != theme.AppearanceLight)
		}
		mode := d.Mode.Get()
		if mode != "light" && mode != "dark" {
			return tok
		}
		dark := mode == "dark"
		if d.surfaceTheme == nil || d.surfaceTheme.Dark != dark || d.surfaceParent != *face {
			d.surfaceParent = *face
			d.surfaceTheme = codeblock.ApplyFace(face, codeblock.CodeStyleMila, dark)
			d.surfaceTheme.Background = face.Background
			if face.Dark != dark {
				d.surfaceTheme.Background = theme.Theme(dark).Background
			}
		}
		return theme.TokensPtrFor(d.surfaceTheme)
	})
	frame := theme.WithTokens(surface, nil).Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(20), style.Radius(8))
	// The reader owns find visibility from its first layout. Only gate
	// background playback and rail motion on the outer viewport.
	running := active
	if i >= 12 && i <= 15 || i == 17 {
		visible := frame.InView(ui.InViewOptions{})
		running = func() bool { return active() && !c.WindowHidden().Get() && visible.Get() }
	}
	if i == 12 || i == 14 || i == 15 {
		d.watchStream(running)
	}
	frame.Children(func() { renderMarkdownReaderBody(i, d, running, globalStyle) })
}

func renderMarkdownReaderBody(i int, d *markdownReaderDemo, active func() bool, globalStyle codeblock.CodeStyle) {
	c := ui.Current()
	if i == 5 {
		locale := c.Locale()
		d.Reader.Native.LinkMenu = func(m *ui.Menu, dest string) {
			m.Item(markdownCopy(locale, "RecordLinkIntent")).OnClick(func() {
				d.Feedback.Set(dest)
			})
			m.Separator()
			m.EditItems()
		}
	}
	ui.DynamicOn(d.resolvedBodySize, func(bodySize float32) {
		o := d.options(i, active, globalStyle, bodySize)
		if i == 9 {
			ui.Column().Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
				label := func() string {
					if d.Raw.Get() {
						return markdownCopy(c.Locale(), "ViewRendered")
					}
					return markdownCopy(c.Locale(), "ViewSource")
				}
				button.Button(label, button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).Style(style.AlignSelf(style.Start)).KeepFocus().OnClick(toggleFlag(d.Raw))
				ui.Column().Key("rendered").Style(style.Width(style.Fill)).Hidden(d.Raw).Children(func() {
					d.bindReaderState(&d.Reader, i, globalStyle, false)
					uimarkdown.MarkdownReader(&d.Reader, d.Source, o).Ref(&d.Handles[0])
				})
				ui.Column().Key("raw").Style(style.Width(style.Fill)).Hidden(inverted(d.Raw)).Children(func() { uimarkdown.RawBlock(d.Source, d.SourceScroll, 260) })
			})
			return
		}
		if i == 15 {
			reduced := motion.Reduced()
			ui.Box().Key("stream-stage").Style(style.Width(style.Fill), style.Height(380), style.Overflow(style.Clip)).Children(func() {
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Selectable().Children(func() {
					d.List = ui.List(func() []string { return []string{"question", "context", "reply"} }, stringKey, func(id string, _ ui.ListRow) {
						ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(16, 0), style.PaddingEnd(14)).OnScroll(d.cancelStreamResume).Children(func() {
							local := o
							local.Height = 0
							local.HideHeader = true
							local.CopySource = false
							switch id {
							case "question":
								local.Streaming = nil
								d.bindReaderState(&d.Messages[0], i, globalStyle, false)
								uimarkdown.MarkdownReader(&d.Messages[0], "**问题**\n\n如何把组件拼成一个 Workspace？", local).Ref(&d.Handles[0])
							case "context":
								local.Streaming = nil
								d.bindReaderState(&d.Messages[1], i, globalStyle, false)
								uimarkdown.MarkdownReader(&d.Messages[1], "**已有上下文**\n\n文件树、编辑器与差异对比已经准备好。", local).Ref(&d.Handles[1])
							default:
								d.bindReaderState(&d.Reader, i, globalStyle, false)
								uimarkdown.MarkdownReader(&d.Reader, d.Source, local).Ref(&d.Handles[2])
							}
						})
					}).FollowEnd().Style(style.Grow(1), style.Width(style.Fill), style.MinWidth(0))
					ui.Watch(reduced.Get, func(off, _ bool) {
						if off {
							d.List.FollowAnimation(ui.Animation{})
						} else {
							d.List.FollowAnimation(ui.Smooth)
						}
					})
					d.List.TrackScroll(d.StreamScroll).ObserveInput(func(ev ui.InputEvent) {
						if ev.Kind == ui.InputPointerDown || ev.Kind == ui.InputKeyDown {
							d.resumingFollow = false
						}
					})
					ui.OnCleanup(func() { d.List = nil })
					readers.WatchSnapshot(func() streamPosition {
						return streamPosition{d.List.AtEnd(), d.StreamScroll.Scrolling(), d.StreamScroll.Y(), d.StreamScroll.MaxY(), len(d.Source.Get())}
					}, func(v, _ streamPosition) { d.syncStreamFollow(v.atEnd) })
				})
				ui.Show(func() bool { return d.hasNewBelow.Get() && !d.List.AtEnd() }, func() {
					label := i18n.Text("codeBlockLatest", nil)
					ui.Row().Key("follow-pill").Style(style.Position(style.Absolute), style.Left(0), style.Right(0), style.Bottom(12), style.Justify(style.Center)).PassThrough(true).Children(func() {
						button.Button(label, button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}, Content: func() {
							ui.Icon(icons.ArrowDown()).Style(style.Width(13), style.Height(13), paintutil.SecondaryText(theme.TokensOf()), style.NoShrink(true)).AccessHidden(true)
							ui.Text(label).Style(theme.TextRoleStyle(theme.TextCaption), style.FontWeight(500), style.SingleLine(true))
						}}).Style(style.Height(28), style.Gap(6), style.Padding(0, 12), theme.Style(func(t *theme.Tokens) style.Attr {
							return style.Of(t.FloatingStyle(), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(t.Border.Floating), style.Radius(theme.RadiusPill), style.Hover(style.Background(t.Surface.Hover), style.BorderColor(t.Border.Strong)), style.Pressed(style.Background(t.Surface.Pressed)))
						})).KeepFocus().OnClick(func() { d.jumpToLatest(reduced.Peek()) })
					})
				})
			})
			return
		}
		renderDocument := func() {
			source := d.Source.Get
			if i == 16 {
				source = func() string { return markdownFindDocument(c.Locale()) }
			}
			if i == 17 {
				source = func() string { return markdownFocusRailDocument(c.Locale()) }
			}
			d.bindReaderState(&d.Reader, i, globalStyle, i == 17)
			mountDoc := func() {
				uimarkdown.MarkdownReader(&d.Reader, source, o).Ref(&d.Handles[0])
			}
			if i == 17 {
				galleryWithReduced(d.ReduceMotion, mountDoc, style.Width(style.Fill), style.MinWidth(0))
			} else {
				mountDoc()
			}
			if o.TrackHeadings {
				d.watchHeading()
			}
		}
		if i == 17 {
			ui.Show(textEquals(d.FocusMode, "document"), renderDocument, func() { renderFocusRailConversation(d, active, globalStyle, bodySize) })
		} else {
			renderDocument()
		}
	})
}

// A link may arrive before layout. Resolve it once the reader has committed
// both the target heading and its scroll extent.
func (d *markdownReaderDemo) watchHeading() {
	ui.Watch(func() string {
		label := d.jumpHeading.Get()
		if label == "" || d.Reader.Scroll().MaxY() <= 0 {
			return ""
		}
		for _, h := range d.Reader.Headings() {
			if h.Label == label {
				return h.ID
			}
		}
		return ""
	}, func(id, _ string) {
		if id == "" {
			return
		}
		offset := float32(12)
		if d.jumpHeading.Peek() == "Section 24" {
			offset = 0
			if v := d.Reader.View(); v != nil {
				offset = max(0, v.Shown().Y-d.Reader.Scroll().Y())
			}
		}
		if d.Reader.ScrollToHeading(id, offset) {
			d.jumpHeading.Set("")
		}
	})
}

type streamPosition struct {
	atEnd, scrolling bool
	y, max           float32
	size             int
}

func (d *markdownReaderDemo) syncStreamFollow(atEnd bool) {
	if d.resumingFollow {
		switch {
		case atEnd:
			d.resumingFollow = false
		case !d.StreamScroll.Scrolling():
			target := min(d.resumeTarget, d.StreamScroll.MaxY())
			if d.StreamScroll.MaxY() > 0 && d.StreamScroll.Y() >= target-2 {
				d.List.ScrollToEnd()
				d.seenSourceLen = len(d.Source.Peek())
				d.hasNewBelow.Set(false)
			}
			d.resumingFollow = false
		case d.StreamScroll.MaxY() > d.resumeTarget:
			d.resumeTarget = d.StreamScroll.MaxY()
			d.StreamScroll.ScrollTo(0, d.resumeTarget, ui.Smooth)
		}
	}
	if atEnd || d.StreamScroll.MaxY() <= 0 {
		d.hasNewBelow.Set(false)
		d.seenSourceLen = len(d.Source.Peek())
	} else if !d.resumingFollow && len(d.Source.Peek()) > d.seenSourceLen {
		d.hasNewBelow.Set(true)
	}
}

func (d *markdownReaderDemo) jumpToLatest(reduced bool) {
	d.hasNewBelow.Set(false)
	if reduced || d.StreamScroll.MaxY() <= 0 {
		d.resumingFollow = false
		d.seenSourceLen = len(d.Source.Peek())
		d.List.ScrollToEnd()
		return
	}
	d.resumingFollow = true
	d.resumeTarget = d.StreamScroll.MaxY()
	d.StreamScroll.ScrollTo(0, d.resumeTarget, ui.Smooth)
}

func (d *markdownReaderDemo) cancelStreamResume(ev ui.ScrollEvent) bool {
	if d.resumingFollow && ev.DY < 0 && d.StreamScroll.Y() <= 0 && d.StreamScroll.Scrolling() {
		// A wheel at the upper limit cannot start a new glide to cancel the old one.
		d.StreamScroll.ScrollTo(d.StreamScroll.X(), d.StreamScroll.Y())
	}
	d.resumingFollow = false
	return false
}

type markdownReaderCodeKey struct {
	Index                                        int
	Style, Mode, Body, Choice, Reveal, FocusMode string
	Wrap, FocusRail, ReduceMotion                bool
}

func markdownReaderUsage(i int, d *markdownReaderDemo) string {
	key := markdownReaderCodeKey{i, d.Style.Get(), d.Mode.Get(), d.Body.Get(), d.Choice.Get(), d.Reveal.Get(), d.FocusMode.Get(), d.Reader.WrapCode(), d.FocusRail.Get(), d.ReduceMotion.Get()}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		if i == 17 && key.FocusMode != "document" {
			railInit := ""
			if !key.FocusRail {
				railInit = "rail.SetEnabled(false)\n"
			}
			body := fmt.Sprintf(`markdown.FocusRail(&rail, markdown.FocusRailOptions{
    Height: 520,
}, func(sc *markdown.FocusRailScope) {
    ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12)).Children(func() {
        renderToolSummary("Read 6 files · 12s")
        sc.Track("reply-1", func() {
            markdown.MarkdownReader(&replies[0], replySources[0], replyOpts)
        })
        renderToolSummary("Ran 3 commands and updated 4 files")
        sc.Track("reply-2", func() {
            markdown.MarkdownReader(&replies[1], replySources[1], replyOpts)
        })
    })
})`)
			if key.ReduceMotion {
				body = "theme.WithReducedMotion(ui.NewSignal(true), func() {\n    " + strings.ReplaceAll(body, "\n", "\n    ") + "\n})"
			}
			return fmt.Sprintf(`// Outside View: retain one FocusRailState per conversation container and one
// markdown.State per reply. Do not copy either state after first use.
var rail markdown.FocusRailState
%svar replies [2]markdown.State

// In View: wrap only prose replies with sc.Track; untracked rows (such as tool
// summaries) remain visible in flow and are skipped by the margin rail.
replyOpts := markdown.MarkdownReaderOptions{
    BodySize: %s, Style: %s, ColorMode: %s,
    HideHeader: true, CopyCode: true,
    Paused: prop.Flag(!active),
}
%s`, railInit, key.Body, codeStyleConstant(codeblock.CodeStyle(key.Style)), codeColorConstant(codeblock.CodeColorMode(key.Mode)), body)
		}
		source := "source"
		if i == 13 {
			source = "receivedPrefix"
		}
		intro := fmt.Sprintf(`// Outside View: one retained state per original object/window/mounted view.
reader := markdown.State{}
reader.Native.WrapCode = %t
// Native callbacks remain host-owned. Nil LoadImage performs no media fetch.
reader.Native.OnLink = openOriginalDocumentLink
`, key.Wrap)
		extra := ""
		switch i {
		case 5:
			extra = `reader.Native.OnLink = func(dest string) {
    if strings.HasPrefix(dest, "#") {
        reader.ScrollToAnchor(dest)
        return
    }
    openOriginalDocumentLink(dest)
}
`
		case 9:
			return `// Retain both modes and their independent scroll owners outside View.
reader := markdown.State{}
sourceScroll := ui.NewScrollState()
showSource := ui.NewSignal(false)
// In View:
label := func() string {
    if showSource.Get() { return "View rendered" }
    return "View source"
}
button.Button(label, button.Options{
    Style: button.Style{Variant: button.Quiet, Size: button.Small},
}).KeepFocus().OnClick(func() { showSource.Set(!showSource.Peek()) })
ui.Column().Key("rendered").Hidden(showSource).Children(func() {
    markdown.MarkdownReader(&reader, originalSource, markdown.MarkdownReaderOptions{
        Title:prop.Str("README.md"), Height:220, BodySize:16,
        Controls:true, Paused:showSource.Get, CopySource:true,
    })
})
ui.Column().Key("source").Hidden(func() bool { return !showSource.Get() }).Children(func() {
    markdown.RawBlock(originalSource, sourceScroll, 260)
})
// Original-source export preserves CRLF/tabs/spaces. Native rendered selection
// is independent and clears when hidden; returning requires selecting again.`
		case 10:
			extra = `// Without LoadImage, images remain their alt descriptions.
// Without Math/Code["mermaid"], formula and diagram sources remain readable.
// Add only explicitly host-authorized loaders/renderers on reader.Native.
`
		case 11:
			return fmt.Sprintf(`// Retain the reader and the navigation request outside View.
reader := markdown.State{}
reader.Native.WrapCode = %t
section24Requested := ui.NewSignal(false)
reader.Native.OnLink = func(dest string) {
    if dest == "#section-24" {
        section24Requested.Set(true)
        return
    }
    if strings.HasPrefix(dest, "#") {
        reader.ScrollToAnchor(dest)
        return
    }
    openOriginalDocumentLink(dest)
}

// In View:
ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
    markdown.MarkdownReader(&reader, source, markdown.MarkdownReaderOptions{
        Title:prop.Str("README.md"), Height:%g, Controls:true, CopySource:true, TrackHeadings:true,
        BodySize:%s, Style:%s, ColorMode:%s, Paused:prop.Flag(!active),
    })
    ui.Watch(func() string {
        if !section24Requested.Get() || reader.Scroll().MaxY() <= 0 { return "" }
        for _, heading := range reader.Headings() {
            if heading.Label == "Section 24" { return heading.ID }
        }
        return ""
    }, func(id, _ string) {
        if id == "" || reader.View() == nil { return }
        offset := max(0, reader.View().Shown().Y-reader.Scroll().Y())
        if reader.ScrollToHeading(id, offset) { section24Requested.Set(false) }
    })
    button.Button("Go to section 24", button.Options{}).KeepFocus().OnClick(func() {
        section24Requested.Set(true)
    })
})`, key.Wrap, markdownReaderHeight(i), key.Body, codeStyleConstant(codeblock.CodeStyle(key.Style)), codeColorConstant(codeblock.CodeColorMode(key.Mode)))
		case 15:
			return `// Outside View: retain one state per message.
var readers [3]markdown.State
for i := range readers { readers[i].Native.ShareSelection = true }
// Each message has Source and Done signals.
// In View: the shared selection belongs to this visible message group.
ui.Column().Style(style.Height(380)).Selectable().Children(func() {
    ids := []string{messages[0].ID, messages[1].ID, messages[2].ID}
    ui.List(ids, func(id string) string { return id }, func(id string, _ ui.ListRow) {
        i := slices.Index(ids, id)
        m := &messages[i]
        ui.Column().Style(style.Width(style.Fill), style.Padding(16, 0)).Children(func() {
            markdown.MarkdownReader(&readers[i], m.Source, markdown.MarkdownReaderOptions{
                BodySize:16, Streaming:func() bool { return !m.Done.Get() }, Paused:prop.Flag(!active), HideHeader:true,
            })
        })
    }).FollowEnd().FollowAnimation(ui.Smooth).Style(style.Grow(1))
})
// Native following stops while the user reads above the end.
// Ctrl+C copies rendered selections, not exact original Markdown.`
		}
		if i == 12 {
			_, unit := markdownRevealUnit(key.Reveal)
			extra += fmt.Sprintf("// Import github.com/egoist/mygo/ui/markdown as nativemd.\nreader.Native.Reveal = &nativemd.Reveal{Unit:nativemd.%s, CatchUp:140*time.Millisecond, Fade:700*time.Millisecond}\n", unit)
		}
		if i == 13 {
			for _, p := range markdownPartial {
				if p.ID == key.Choice {
					extra += fmt.Sprintf("receivedPrefix := ui.NewSignal(%q)\n// On receipt of the complete source, set receivedPrefix and message.Done together.\n", p.Open)
					break
				}
			}
		}
		streaming := "Streaming:prop.False"
		title := "README.md"
		if i >= 12 && i <= 15 {
			title = "reply.md"
			streaming = "Streaming:func() bool { return !message.Done.Get() }"
			extra += `// Append source on the original window and retain the reader through completion.
// message.Done records host completion. Revealed tracks visual delivery.
`
		}
		call := fmt.Sprintf(`markdown.MarkdownReader(&reader, %s, markdown.MarkdownReaderOptions{
    Title:prop.Str(%q), Height:%g, Controls:true, CopySource:true, CopyCode:%t,
    BodySize:%s, Style:%s, ColorMode:%s,
    %s, Paused:prop.Flag(!active),
})`, source, title, markdownReaderHeight(i), i == 6 || i == 7 || i == 8 || i == 17, key.Body, codeStyleConstant(codeblock.CodeStyle(key.Style)), codeColorConstant(codeblock.CodeColorMode(key.Mode)), streaming)
		if i == 16 {
			call = strings.Replace(call, "Controls:true,", "Find:true, Controls:true,", 1)
		}
		if i == 17 {
			call = strings.Replace(call, "Controls:true,", fmt.Sprintf("FocusRail:%t, TrackHeadings:true, Controls:true,", key.FocusRail), 1)
			if key.ReduceMotion {
				call = "theme.WithReducedMotion(ui.NewSignal(true), func() {\n    " + strings.ReplaceAll(call, "\n", "\n    ") + "\n})"
			}
		}
		out := intro + extra + "// In View; original source is never formatted or rewritten:\n" + call
		if i >= 12 && i <= 15 {
			out += "\nui.Show(func() bool { return message.Done.Get() && reader.Revealed() }, showDeliveredMetadata)\n// Do not equate parser/reveal completion with saved or executed business work."
		}
		return out
	})
}
func (s *State) markdownReaderSections(i int) documentDetail {
	module := s.Browser.ModuleStageOnly
	var d *markdownReaderDemo
	if module {
		d = s.MarkdownReaders.module(i)
	} else {
		d = s.MarkdownReaders.form(i, false)
	}
	maxLane := float32(760)
	if i == 15 {
		maxLane = 380
	}
	var settings func()
	if i == 8 || i == 11 || i >= 12 {
		settings = func() {
			c := ui.Current()
			switch i {
			case 8, 16:
				label := func(key string) picker.SelectOptions {
					return picker.SelectOptions{Label: func() string { return markdownCopy(c.Locale(), key) }}
				}
				modes := func() []picker.SelectOption {
					locale := c.Locale()
					return []picker.SelectOption{
						{ID: "auto", Label: markdownCopy(locale, "ModeAuto")},
						{ID: "light", Label: markdownCopy(locale, "ModeLight")},
						{ID: "dark", Label: markdownCopy(locale, "ModeDark")},
					}
				}
				picker.Select(d.Style, codeBlockStyles, label("CodeTheme")).Style(style.Width(220))
				picker.Select(d.Mode, modes, label("CodeAppearance")).Style(style.Width(220))
				picker.Select(d.Body, []picker.SelectOption{{ID: "14", Label: "14"}, {ID: "16", Label: "16"}}, label("BodySize")).Style(style.Width(220))
			case 11:
				button.Button(markdownCopy(c.Locale(), "LastSection"), button.Options{}).Style(style.AlignSelf(style.Start)).KeepFocus().OnClick(setText(d.jumpHeading, "Section 24"))
			case 13:
				choices := []picker.SelectOption{}
				for _, p := range markdownPartial {
					choices = append(choices, picker.SelectOption{ID: p.ID, Label: markdownCopy(c.Locale(), "Partial"+p.ID)})
				}
				picker.Select(d.Choice, choices, picker.SelectOptions{Label: prop.Str(markdownCopy(c.Locale(), "PartialInput"))}).Style(style.Width(220)).OnChange(func() {
					for _, p := range markdownPartial {
						if p.ID == d.Choice.Peek() {
							d.Source.Set(p.Open)
							d.Done.Set(false)
						}
					}
				})
				button.Button(markdownCopy(c.Locale(), "CompleteSyntax"), button.Options{}).Style(style.AlignSelf(style.Start)).KeepFocus().OnClick(func() {
					for _, p := range markdownPartial {
						if p.ID == d.Choice.Peek() {
							d.Source.Set(p.Closed)
							d.Done.Set(true)
						}
					}
				})
			case 17:
				locale := c.Locale()
				modes := []picker.SelectOption{
					{ID: "conversation", Label: markdownCopy(locale, "FocusModeConversation")},
					{ID: "document", Label: markdownCopy(locale, "FocusModeDocument")},
				}
				picker.Select(d.FocusMode, modes, picker.SelectOptions{Label: prop.Str(markdownCopy(locale, "FocusMode"))}).Style(style.Width(220))
				galleryWithReduced(d.ReduceMotion, func() {
					toggle.Switch(d.FocusRail, toggle.SwitchOptions{Label: prop.Str(markdownCopy(locale, "FocusRail"))})
					toggle.Switch(d.ReduceMotion, toggle.SwitchOptions{Label: prop.Str(markdownCopy(locale, "ReduceMotion"))})
				})
				reduced := motion.Reduced()
				ui.Show(textEquals(d.FocusMode, "document"), func() {
					ui.Row().Key("focus-jumps").Style(style.Gap(8), style.Wrap(true)).Children(func() {
						tableHeading := markdownFocusRailHeading(locale, "table")
						codeHeading := markdownFocusRailHeading(locale, "code")
						button.Button(markdownCopy(locale, "JumpTable"), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).KeepFocus().OnClick(func() { d.jumpHeading.Set(tableHeading) })
						button.Button(markdownCopy(locale, "JumpCode"), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).KeepFocus().OnClick(func() { d.jumpHeading.Set(codeHeading) })
						button.Button(markdownCopy(locale, "JumpEnd"), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).KeepFocus().OnClick(func() {
							jumpMarkdownScroll(d.Reader.Scroll(), math.MaxFloat32, d.ReduceMotion.Peek() || reduced.Peek() || c.Instant())
						})
					})
				}, func() {
					ui.Row().Key("focus-jumps").Style(style.Gap(8), style.Wrap(true)).Children(func() {
						button.Button(markdownCopy(locale, "JumpTop"), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).KeepFocus().OnClick(func() {
							jumpMarkdownScroll(d.ThreadRail.Scroll(), 0, d.ReduceMotion.Peek() || reduced.Peek() || c.Instant())
						})
						button.Button(markdownCopy(locale, "JumpEnd"), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).KeepFocus().OnClick(func() {
							jumpMarkdownScroll(d.ThreadRail.Scroll(), math.MaxFloat32, d.ReduceMotion.Peek() || reduced.Peek() || c.Instant())
						})
					})
				})
			default:
				if i == 12 {
					opts := []picker.SelectOption{{ID: "word", Label: markdownCopy(c.Locale(), "ByWord")}, {ID: "character", Label: markdownCopy(c.Locale(), "ByCharacter")}, {ID: "line", Label: markdownCopy(c.Locale(), "ByLine")}, {ID: "once", Label: markdownCopy(c.Locale(), "AtOnce")}}
					picker.Select(d.Reveal, opts, picker.SelectOptions{Label: prop.Str(markdownCopy(c.Locale(), "Reveal"))}).Style(style.Width(220))
				}
				button.Button(markdownCopy(c.Locale(), "Start"), button.Options{Style: button.Style{Variant: button.Neutral}}).Style(style.AlignSelf(style.Start)).KeepFocus().Disabled(d.Running).OnClick(func() {
					d.start()
				})
			}
		}
	}
	var feedback func()
	if i == 5 || i == 9 || i == 10 || i == 11 || (i >= 12 && i <= 15) || i == 17 {
		feedback = func() {
			c := ui.Current()
			key := "SourceHint"
			switch i {
			case 5:
				key = "LinkHint"
			case 10:
				key = "FallbackHint"
			case 11:
				key = "LongHint"
			case 17:
				key = "FocusRailHint"
			default:
				if i >= 12 && i <= 15 {
					key = "StreamHint"
				}
			}
			ui.Text(markdownCopy(c.Locale(), key)).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted), style.LineHeight(1.6))
			if i == 5 {
				ui.Text(d.Feedback).Hidden(textEquals(d.Feedback, "")).Style(theme.TextRoleStyle(theme.TextCaption)).Selectable()
			}
			if i >= 12 && i <= 15 {
				ui.Text(func() string {
					key := "Waiting"
					if d.Running.Get() {
						key = "Receiving"
					}
					if d.Done.Get() {
						key = "BytesDone"
						if d.Reader.Revealed() {
							key = "VisibleDone"
						}
					}
					return markdownCopy(c.Locale(), key)
				}).Style(theme.TextRoleStyle(theme.TextCaption)).Role(ui.RoleStatus)
			}
		}
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: markdownCopy(s.locale, "Usage"),
			Preview: func(width float32) {
				available := width - 2
				if !module {
					available -= 2 * documentExampleInset
				}
				ui.Column().Style(style.Width(min(maxLane, max(float32(0), available))), style.MinWidth(0), style.AlignSelf(style.Center)).Children(func() { renderMarkdownReaderWithStyle(i, d, true, s.mountedCodeStyle(d.Style, i != 8 && i != 16)) })
			},
			Settings: settings,
			Feedback: feedback,
		}},
		BuildCode: func() string { return markdownReaderUsage(i, d) },
	}
}
func markdownReaderPage(i int) int {
	if i == 16 {
		return 613
	}
	if i == 17 {
		return 801
	}
	return 356 + i
}

func markdownReaderCatalogEntry(i int) CatalogEntry {
	id := markdownReaderIDs[i]
	page := markdownReaderPage(i)
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: page, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "专业组件", NavigationModule: "Markdown 阅读器", Category: "阅读与媒体", Topic: "markdown-reader", Guide: "markdown", sourceFile: "markdown_reader.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame, render: func(s *State, size demoSize) {
		s.renderDocumentDetail(s.markdownReaderSections(i), size.ContentWidth)
	}, sections: func(s *State) documentDetail { return s.markdownReaderSections(i) }}
}

func jumpMarkdownScroll(scroll *ui.ScrollState, y float32, reduced bool) {
	if reduced {
		scroll.ScrollTo(0, y)
		return
	}
	scroll.ScrollTo(0, y, ui.Smooth)
}

func renderFocusRailConversation(d *markdownReaderDemo, active func() bool, globalStyle codeblock.CodeStyle, bodySize float32) {
	c := ui.Current()
	thread := focusRailThreadFor(c.Locale())
	opts := d.options(17, active, globalStyle, bodySize)
	opts.Height = 0
	opts.HideHeader = true
	opts.Controls = false
	opts.CopySource = false
	opts.FocusRail = false
	opts.TrackHeadings = false
	opts.Label = nil
	opts.Title = nil
	muted := theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Muted })
	toolRow := func(key, text string) {
		ui.Row().Key(key).Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(4, 0), style.Gap(6), style.Align(style.Center)).Children(func() {
			ui.Icon(icons.Wrench()).Style(style.Width(13), style.Height(13), style.TextColor(muted), style.NoShrink(true)).AccessHidden(true)
			ui.Text(text).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(muted), style.SingleLine(true), style.Ellipsis("…"))
		})
	}
	userBubble := func(key, text string, bind *ui.Element) {
		ui.Row().Key(key).Style(style.Width(style.Fill), style.MinWidth(0), style.Justify(style.End), style.Padding(4, 0)).Children(func() {
			card := ui.Column().Style(style.MaxWidth(540), theme.Style(func(tok *theme.Tokens) style.Attr {
				return style.Of(style.Background(tok.Surface.Inset), style.BorderWidth(1), style.BorderColor(tok.Border.Subtle), style.Radius(tok.Radius.Card))
			}), style.Padding(10, 14))
			if bind != nil {
				card.Ref(bind)
			}
			card.Children(func() {
				ui.Text(text).Style(paintutil.BodySize(theme.TokensOf()), style.LineHeight(1.6), paintutil.PrimaryText(theme.TokensOf())).Selectable()
			})
		})
	}

	d.ThreadRail.SetEnabled(d.FocusRail.Peek())
	ui.Watch(d.FocusRail.Get, func(next, _ bool) {
		d.ThreadRail.SetEnabled(next)
	})
	for idx := range d.ThreadReplies {
		d.bindReaderState(&d.ThreadReplies[idx], 17, globalStyle, false)
	}
	galleryWithReduced(d.ReduceMotion, func() {
		uimarkdown.FocusRail(&d.ThreadRail, uimarkdown.FocusRailOptions{
			Height: 520,
		}, func(sc *uimarkdown.FocusRailScope) {
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12), style.Padding(4, 0, 12, 0), style.PaddingEnd(18)).Children(func() {
				userBubble("user-1", thread.User1, &d.Handles[1])
				toolRow("tool-1", thread.Tools[0])
				sc.Track("ai-1", func() {
					uimarkdown.MarkdownReader(&d.ThreadReplies[0], thread.Replies[0], opts)
				})
				toolRow("tool-2", thread.Tools[1])
				sc.Track("ai-2", func() {
					uimarkdown.MarkdownReader(&d.ThreadReplies[1], thread.Replies[1], opts)
				})
				toolRow("tool-3", thread.Tools[2])
				sc.Track("ai-3", func() {
					uimarkdown.MarkdownReader(&d.ThreadReplies[2], thread.Replies[2], opts)
				})
				userBubble("user-2", thread.User2, &d.Handles[2])
				toolRow("tool-4", thread.Tools[3])
				sc.Track("ai-4", func() {
					uimarkdown.MarkdownReader(&d.ThreadReplies[3], thread.Replies[3], opts)
				})
				toolRow("tool-5", thread.Tools[4])
				sc.Track("ai-5", func() {
					uimarkdown.MarkdownReader(&d.ThreadReplies[4], thread.Replies[4], opts)
				})
			})
		}).Ref(&d.railFrame)
	}, style.Width(style.Fill), style.MinWidth(0))
}
