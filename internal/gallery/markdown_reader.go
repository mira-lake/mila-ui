package gallery

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	uimarkdown "github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/picker"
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
	Reader                                      uimarkdown.State
	Messages                                    [2]uimarkdown.State
	ThreadRail                                  uimarkdown.FocusRailState
	ThreadReplies                               [5]uimarkdown.State
	Handles                                     [3]ui.Handle
	Source, StreamBase                          string
	Raw                                         bool
	FocusRail, ReduceMotion                     bool
	FocusMode                                   string
	section24Requested                          bool
	jumpHeading                                 string
	jumpEndRequested                            bool
	outerViewport                               *ui.Handle
	SourceScroll                                ui.ScrollState
	Style, Mode, Body, Choice, Reveal, Feedback string
	Done, Running, Revealed                     bool
	Chunk                                       int
	Chunks                                      []string
	Due, PausedAt                               time.Time
	List                                        ui.ListState
	StreamScroll                                ui.ScrollState
	seenSourceLen                               int
	hasNewBelow                                 bool
	resumingFollow                              bool
	resumeTarget                                float32
	code                                        exampleCodeCache[markdownReaderCodeKey]
	surfaceTheme                                *ui.Theme
	surfaceParent                               ui.Theme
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
	d := &markdownReaderDemo{Source: markdownBasic, Style: "mila", Mode: "auto", Body: strconv.Itoa(int(theme.FontReading)), Choice: "emphasis", Reveal: "word", Done: true}
	samples := []string{markdownBasic, markdownInline, markdownLists, markdownQuotes, markdownTables, markdownLinks, markdownCode, markdownLongCode, markdownCode, "# 原始文稿\r\n\r\n保留尾空格。  \r\n\t原有制表符\r\n\r\n```go\r\nvalue := 42\r\n```\r\n", "## 图片与透明回退\n\n![未提供图像字节时显示的替代文字](https://example.test/image.png)\n\n## 原始HTML\n\n<div data-example=\"raw\">原始 HTML 块按文本展示。</div>\n\n## 公式与图表源码\n\n\\[E = mc^2\\]\n\n```mermaid\nflowchart LR\n  Read --> Understand\n```\n\n本示例未配置图片加载器、公式或图表服务。\n"}
	if i < len(samples) {
		d.Source = samples[i]
	}
	if i == 11 {
		var b strings.Builder
		b.WriteString("# 一份长文档\n\n[跳到第24节](#section-24)\n\n")
		for j := 1; j <= 30; j++ {
			fmt.Fprintf(&b, "## Section %d\n\n第%d节说明。原生Markdown缓存解析与文字布局，每帧仍构造文档块；更长历史应由宿主按章节或消息组织。\n\n", j, j)
		}
		d.Source = b.String()
	}
	if i == 16 {
		d.Source = markdownFindDocument("zh-Hans")
	}
	if i == 17 {
		d.FocusRail = true
		d.FocusMode = "conversation"
		d.Source = markdownFocusRailDocument("zh-Hans")
	}
	d.Reader.Native.OnLink = func(dest string) {
		if i == 11 && dest == "#section-24" {
			d.section24Requested = true
			return
		}
		if strings.HasPrefix(dest, "#") {
			d.Reader.Native.Anchor = dest
			d.Reader.Native.AnchorVersion++
			return
		}
		d.Feedback = dest
	}
	if i >= 12 && i <= 15 {
		d.Done = false
		d.Reader.Native.Reveal = &markdown.Reveal{Unit: markdown.AtOnce, Fade: -1}
		d.StreamBase = "## 一份正在形成的回复\n\n"
		d.Source = "## 一份正在形成的回复\n\n已经到达的内容可以先读，也可以选择和复制。\n\n"
		d.Chunks = []string{"先保留原文。", " 再接上原生阅读与选择。\n\n", "### 一段代码\n\n", "```go\n", "func greet() string {\n", "\treturn \"hello\"\n", "}\n", "```\n\n", "- 已有内容继续可读\n", "- 新内容按原回复追加\n\n", "**现在，这份示例回复完成了。**\n"}
		if i == 13 {
			d.StreamBase = markdownPartial[0].Open
			d.Source = d.StreamBase
		}
		if i == 14 {
			d.StreamBase = "先选中这段中文与 English，再开始追加。选区应保留，复制仍来自选中的原有文字。\n\n"
			d.Source = d.StreamBase
		}
		if i == 15 {
			d.List.FollowEnd = true
			d.List.FollowAnimation = &ui.Smooth
			d.List.Key = func(i int) any { return []string{"question", "context", "reply"}[i] }
			d.seenSourceLen = len(d.Source)
			d.Reader.Native.ShareSelection = true
			for j := range d.Messages {
				d.Messages[j].Native.ShareSelection = true
			}
		}
	}
	return d
}
func markdownCopy(locale, key string) string { return galleryText(locale, "markdownReader"+key) }
func (d *markdownReaderDemo) start(now time.Time) {
	d.Running, d.Done, d.Chunk, d.Due, d.PausedAt = true, false, 0, now.Add(110*time.Millisecond), time.Time{}
	d.Source = d.StreamBase
	d.hasNewBelow, d.resumingFollow, d.resumeTarget = false, false, 0
	d.seenSourceLen = len(d.StreamBase)
	if d.List.FollowEnd {
		d.List.ScrollToEnd()
	}
	unit := markdown.ByWord
	switch d.Reveal {
	case "character":
		unit = markdown.ByCharacter
	case "line":
		unit = markdown.ByLine
	case "once":
		unit = markdown.AtOnce
	}
	d.Reader.Native.Reveal = &markdown.Reveal{Unit: unit, CatchUp: 140 * time.Millisecond, Fade: 700 * time.Millisecond}
}
func (d *markdownReaderDemo) advance(c *ui.Context, active bool) {
	if !d.Running {
		return
	}
	if !active || c.WindowHidden() {
		if d.PausedAt.IsZero() {
			d.PausedAt = c.Now()
		}
		return
	}
	if !d.PausedAt.IsZero() {
		d.Due = d.Due.Add(c.Now().Sub(d.PausedAt))
		d.PausedAt = time.Time{}
	}
	if c.Now().Before(d.Due) {
		c.After(d.Due.Sub(c.Now()))
		return
	}
	d.Source += d.Chunks[d.Chunk]
	d.Chunk++
	d.Due = c.Now().Add(110 * time.Millisecond)
	if d.Chunk == len(d.Chunks) {
		d.Running, d.Done = false, true
	} else {
		c.After(110 * time.Millisecond)
	}
}
func (d *markdownReaderDemo) options(c *ui.Context, i int, active bool) uimarkdown.MarkdownReaderOptions {
	body, _ := strconv.ParseFloat(d.Body, 32)
	return uimarkdown.MarkdownReaderOptions{Title: "README.md", Label: "document", Height: markdownReaderHeight(i), BodySize: float32(body), Style: codeblock.CodeStyle(d.Style), ColorMode: codeblock.CodeColorMode(d.Mode), Controls: true, CopySource: true, CopyCode: i == 6 || i == 7 || i == 8 || i == 17, Streaming: i >= 12 && !d.Done, Paused: !active, Find: i == 16, FocusRail: i == 17 && d.FocusRail, ReduceMotion: i == 17 && d.ReduceMotion}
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

func renderMarkdownReader(c *ui.Context, i int, d *markdownReaderDemo, active bool) {
	face := c.Theme()
	if d.Mode == "light" || d.Mode == "dark" {
		dark := d.Mode == "dark"
		if d.surfaceTheme == nil || d.surfaceTheme.Dark != dark || d.surfaceParent != *face {
			d.surfaceParent = *face
			d.surfaceTheme = codeblock.ApplyFace(face, codeblock.CodeStyleMila, dark)
			d.surfaceTheme.Background = face.Background
			if face.Dark != dark {
				d.surfaceTheme.Background = theme.Theme(dark).Background
			}
		}
		face = d.surfaceTheme
	}
	ui.Themed(c, face).FillWidth().MinWidth(0).Padding(20).Radius(8).Children(func() {
		renderMarkdownReaderBody(c, i, d, active)
	})
}

func renderMarkdownReaderBody(c *ui.Context, i int, d *markdownReaderDemo, active bool) {
	d.advance(c, active)
	if i == 16 {
		d.Source = markdownFindDocument(c.Locale())
	} else if i == 17 {
		d.Source = markdownFocusRailDocument(c.Locale())
	}
	if i == 5 {
		locale := c.Locale()
		d.Reader.Native.LinkMenu = func(m *ui.Menu, dest string) {
			if m.Item(markdownCopy(locale, "RecordLinkIntent")).Chosen() {
				d.Feedback = dest
			}
			m.Separator()
			m.EditItems()
		}
	}
	o := d.options(c, i, active)
	o.TrackHeadings = i == 11 || i == 17
	if i >= 12 && i <= 15 {
		o.Title = "reply.md"
	}
	if i == 9 {
		ui.Column(c).FillWidth().Gap(8).Children(func() {
			// A named reader/source composition; each mode owns its scroll.
			label := "ViewSource"
			if d.Raw {
				label = "ViewRendered"
			}
			button.Button(c, markdownCopy(c.Locale(), label), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).AlignSelf(ui.Start).KeepFocus().OnClick(func() { d.Raw = !d.Raw })
			ui.Column(c.Key("rendered")).FillWidth().Hidden(d.Raw).Children(func() {
				local := o
				local.Paused = local.Paused || d.Raw
				uimarkdown.MarkdownReader(c, &d.Reader, d.Source, local).Bind(&d.Handles[0])
			})
			ui.Column(c.Key("raw")).FillWidth().Hidden(!d.Raw).Children(func() { uimarkdown.RawBlock(c, d.Source, &d.SourceScroll, 260) })
		})
		return
	}
	if i == 15 {
		tok := theme.TokensFor(c.Theme())
		reduced := c.Preferences().ReduceMotion
		atEnd := d.List.AtEnd()
		d.syncStreamFollow(atEnd)
		ui.Box(c.Key("stream-stage")).FillWidth().Height(380).Clip().Children(func() {
			ui.Column(c).Fill().Selectable().Children(func() {
				ui.List(c, &d.List, 3, func(j int) {
					ui.Column(c).FillWidth().MinWidth(0).Padding(16, 0).PaddingEnd(14).Children(func() {
						local := o
						local.Height = 0
						local.HideHeader = true
						local.CopySource = false
						switch j {
						case 0:
							local.Streaming = false
							uimarkdown.MarkdownReader(c, &d.Messages[0], "**问题**\n\n如何把组件拼成一个工作区？", local).Bind(&d.Handles[0])
						case 1:
							local.Streaming = false
							uimarkdown.MarkdownReader(c, &d.Messages[1], "**已有上下文**\n\n文件树、编辑器与差异对比已经准备好。", local).Bind(&d.Handles[1])
						default:
							d.Revealed = markdown.Revealed(uimarkdown.MarkdownReader(c, &d.Reader, d.Source, local).Bind(&d.Handles[2]))
						}
					})
				}).TrackScroll(&d.StreamScroll).ObserveInput(d.cancelStreamResume).Grow(1).FillWidth().MinWidth(0)
			})
			if d.hasNewBelow && !atEnd {
				label := i18n.Text(c, "codeBlockLatest", nil)
				ui.Row(c.Key("follow-pill")).Absolute().Left(0).Right(0).Bottom(12).Justify(ui.Center).PassThrough().Children(func() {
					pill := ui.ButtonBase(c.Key("latest")).Row().AlignItems(ui.Center).Gap(6).Height(28).Padding(0, 12).KeepFocus().Cursor(ui.CursorPointer).
						TextColor(tok.Text.Primary).Label(label)
					tok.ApplyFloating(pill, nil).Radius(999)
					if pill.Pressed() {
						pill.Background(tok.Surface.Pressed)
					} else if pill.Hovered() {
						pill.Background(tok.Surface.Hover).BorderColor(tok.Border.Strong)
					}
					pill.OnClick(func() { d.jumpToLatest(reduced) })
					pill.Children(func() {
						ui.Icon(c, icons.ArrowDown()).Size(13, 13).TextColor(tok.Text.Secondary).Shrink(0).AccessHidden(true)
						ui.Text(c, label).FontSize(theme.FontCaption).FontWeight(500).SingleLine()
					})
				})
			}
		})
		return
	}
	if i == 17 && d.FocusMode != "document" {
		renderFocusRailConversation(c, d, active)
		return
	}
	d.Revealed = markdown.Revealed(uimarkdown.MarkdownReader(c, &d.Reader, d.Source, o).Bind(&d.Handles[0]))
	if d.section24Requested && d.scrollToSection24(c) {
		d.section24Requested = false
	}
	if d.jumpHeading != "" && d.scrollToHeadingLabel(c, d.jumpHeading) {
		d.jumpHeading = ""
	}
	if d.jumpEndRequested && d.Reader.Scroll.MaxY > 0 {
		d.jumpEndRequested = false
		if d.ReduceMotion || c.Preferences().ReduceMotion || c.Instant() {
			jumpScrollInstant(&d.Reader.Scroll, d.Reader.Scroll.MaxY)
		} else {
			d.Reader.Scroll.ScrollTo(0, d.Reader.Scroll.MaxY, ui.Smooth)
		}
	}
}

func (d *markdownReaderDemo) syncStreamFollow(atEnd bool) {
	if d.resumingFollow {
		switch {
		case atEnd:
			d.resumingFollow = false
		case !d.StreamScroll.Scrolling():
			target := min(d.resumeTarget, d.StreamScroll.MaxY)
			if d.StreamScroll.MaxY > 0 && d.StreamScroll.Y >= target-2 {
				d.List.ScrollToEnd()
				d.seenSourceLen = len(d.Source)
				d.hasNewBelow = false
			}
			d.resumingFollow = false
		case d.StreamScroll.MaxY > d.resumeTarget:
			d.resumeTarget = d.StreamScroll.MaxY
			d.StreamScroll.ScrollTo(0, d.resumeTarget, ui.Smooth)
		}
	}
	if atEnd || d.StreamScroll.MaxY <= 0 {
		d.hasNewBelow = false
		d.seenSourceLen = len(d.Source)
	} else if !d.resumingFollow && len(d.Source) > d.seenSourceLen {
		d.hasNewBelow = true
	}
}

func (d *markdownReaderDemo) jumpToLatest(reduced bool) {
	d.hasNewBelow = false
	if reduced || d.StreamScroll.MaxY <= 0 {
		d.resumingFollow = false
		d.seenSourceLen = len(d.Source)
		d.List.ScrollToEnd()
		return
	}
	d.resumingFollow = true
	d.resumeTarget = d.StreamScroll.MaxY
	d.StreamScroll.ScrollTo(0, d.resumeTarget, ui.Smooth)
}

func (d *markdownReaderDemo) cancelStreamResume(ev ui.InputEvent) {
	if ev.Kind == ui.InputScroll || ev.Kind == ui.InputPointerDown || ev.Kind == ui.InputKeyDown {
		if d.resumingFollow && ev.Kind == ui.InputScroll && ev.DY < 0 && d.StreamScroll.Y <= 0 && d.StreamScroll.Scrolling() {
			// When already at scroll top, upward wheel does not start a wheel
			// glide; stop the pending ScrollTo glide in place.
			d.StreamScroll.ScrollTo(d.StreamScroll.X, d.StreamScroll.Y, ui.Animation{})
		}
		d.resumingFollow = false
	}
}

func (d *markdownReaderDemo) scrollToSection24(c *ui.Context) bool {
	for _, heading := range d.Reader.Headings(c) {
		if heading.Label != "Section 24" {
			continue
		}
		// Align the heading to the visible top of the reader inside the page.
		var offset float32
		if d.outerViewport != nil {
			offset = max(0, d.outerViewport.Bounds(c).Y-d.Reader.Scroll.Bounds(c).Y)
		}
		return d.Reader.ScrollToHeading(c, heading.ID, offset)
	}
	return false
}

func (d *markdownReaderDemo) scrollToHeadingLabel(c *ui.Context, label string) bool {
	for _, heading := range d.Reader.Headings(c) {
		if heading.Label != label {
			continue
		}
		return d.Reader.ScrollToHeading(c, heading.ID, 12)
	}
	return false
}

type markdownReaderCodeKey struct {
	Index                             int
	Style, Mode, Body, Choice, Reveal string
	Wrap, FocusRail, ReduceMotion     bool
}

func markdownReaderUsage(i int, d *markdownReaderDemo) string {
	key := markdownReaderCodeKey{i, d.Style, d.Mode, d.Body, d.Choice, d.Reveal, d.Reader.Native.WrapCode, d.FocusRail, d.ReduceMotion}
	return d.code.get(key, func() string {
		source := "source"
		if i == 13 {
			source = "receivedPrefix"
		}
		intro := fmt.Sprintf(`// Outside View: one retained state per original object/window/mounted view.
reader := markdown.State{}
reader.Native.WrapCode = %t
// Native callbacks remain host-owned. Nil LoadImage performs no media fetch.
reader.Native.OnLink = openOriginalDocumentLink
`, d.Reader.Native.WrapCode)
		extra := ""
		switch i {
		case 5:
			extra = `reader.Native.OnLink = func(dest string) {
    if strings.HasPrefix(dest, "#") {
        reader.Native.Anchor = dest
        reader.Native.AnchorVersion++
        return
    }
    openOriginalDocumentLink(dest)
}
`
		case 9:
			return `// Retain both modes and their independent scroll owners outside View.
reader := markdown.State{}
var sourceScroll ui.ScrollState
showSource := false
// In View:
label := "View source"
if showSource { label = "View rendered" }
button.Button(c, label, button.Options{
    Style: button.Style{Variant: button.Quiet, Size: button.Small},
}).KeepFocus().OnClick(func() { showSource = !showSource })
ui.Column(c.Key("rendered")).Hidden(showSource).Children(func() {
    markdown.MarkdownReader(c, &reader, originalSource, markdown.MarkdownReaderOptions{
        Title:"README.md", Height:220, BodySize:16,
        Controls:true, Paused:showSource, CopySource:true,
    })
})
ui.Column(c.Key("source")).Hidden(!showSource).Children(func() {
    markdown.RawBlock(c, originalSource, &sourceScroll, 260)
})
// Original-source export preserves CRLF/tabs/spaces. Native rendered selection
// is independent and clears when hidden; returning requires selecting again.`
		case 10:
			extra = `// Without LoadImage, images remain their alt descriptions.
// Without Math/Code["mermaid"], formula and diagram sources remain readable.
// Add only explicitly host-authorized loaders/renderers on reader.Native.
`
		case 11:
			return fmt.Sprintf(`// Retain both scroll owners and the navigation request outside View.
reader := markdown.State{}
reader.Native.WrapCode = %t
var pageScroll ui.ScrollState
section24Requested := false
reader.Native.OnLink = func(dest string) {
    if dest == "#section-24" {
        section24Requested = true
        return
    }
    if strings.HasPrefix(dest, "#") {
        reader.Native.Anchor = dest
        reader.Native.AnchorVersion++
        return
    }
    openOriginalDocumentLink(dest)
}

// In View:
ui.Scroll(c).Fill().TrackScroll(&pageScroll).Children(func() {
    markdown.MarkdownReader(c.Key("original-document"), &reader, source, markdown.MarkdownReaderOptions{
        Title:"README.md", Height:%g, Controls:true, CopySource:true, TrackHeadings:true,
        BodySize:%s, Style:%s, ColorMode:%s, Paused:!active,
    })
    if section24Requested {
        // This document has one heading named "Section 24".
        for _, heading := range reader.Headings(c) {
            if heading.Label != "Section 24" {
                continue
            }
            offset := max(0, pageScroll.Bounds(c).Y-reader.Scroll.Bounds(c).Y)
            if reader.ScrollToHeading(c, heading.ID, offset) {
                section24Requested = false
            }
            break
        }
    }
    button.Button(c, "Go to section 24", button.Options{}).KeepFocus().OnClick(func() {
        section24Requested = true
    })
})`, d.Reader.Native.WrapCode, markdownReaderHeight(i), d.Body, codeStyleConstant(codeblock.CodeStyle(d.Style)), codeColorConstant(codeblock.CodeColorMode(d.Mode)))
		case 15:
			return `// Outside View: retain a state per message and the original list owner.
var readers [3]markdown.State
for i := range readers { readers[i].Native.ShareSelection = true }
list := ui.ListState{FollowEnd:true, FollowAnimation:&ui.Smooth}
list.Key = func(i int) any { return messages[i].ID }
// In View: the shared selection belongs to this visible message group.
ui.Column(c).Height(380).Selectable().Children(func() {
    ui.List(c, &list, len(messages), func(i int) {
        m := &messages[i]
        ui.Column(c).FillWidth().Padding(16, 0).Children(func() {
            markdown.MarkdownReader(c, &readers[i], m.Source, markdown.MarkdownReaderOptions{
                BodySize:16, Streaming:!m.Done, Paused:!active, HideHeader:true,
            })
        })
    }).Grow(1)
})
// Native following stops while the user reads above the end.
// Ctrl+C copies rendered selections, not exact original Markdown.`
		}
		streaming := "false"
		title := "README.md"
		if i >= 12 && i <= 15 {
			title = "reply.md"
			streaming = "!message.Done"
			extra += `// The host appends to the SAME message's source and dispatches on its window.
// Use the same key for Stream → completed View; no parser/state reset.
// message.Done is host completion. Native Revealed means visual delivery only.
`
		}
		out := intro + extra + fmt.Sprintf(`// In View; original source is never formatted or rewritten:
view := markdown.MarkdownReader(c.Key("original-document"), &reader, %s, markdown.MarkdownReaderOptions{
    Title:%q, Height:%g, Controls:true, CopySource:true, CopyCode:%t,
    BodySize:%s, Style:%s, ColorMode:%s,
    Streaming:%s, Paused:!active,
})
_ = view // Current-build native element, not persistent app state.`, source, title, markdownReaderHeight(i), i == 6 || i == 7 || i == 8, d.Body, codeStyleConstant(codeblock.CodeStyle(d.Style)), codeColorConstant(codeblock.CodeColorMode(d.Mode)), streaming)
		if i >= 12 && i <= 15 {
			out += "\nif message.Done && markdown.Revealed(view) { showDeliveredMetadata(c) }\n// Do not equate parser/reveal completion with saved or executed business work."
		}
		if i == 16 {
			out = strings.Replace(out, "Controls:true,", "Find:true, Controls:true,", 1)
		}
		if i == 17 {
			out = strings.Replace(out, "Controls:true,", fmt.Sprintf("FocusRail:%t, ReduceMotion:%t, TrackHeadings:true, Controls:true,", d.FocusRail, d.ReduceMotion), 1)
		}
		return out
	})
}
func (s *State) markdownReaderSections(i int) []documentSection {
	module := s.Browser.ModuleStageOnly
	var d *markdownReaderDemo
	if module {
		d = s.MarkdownReaders.module(i)
	} else {
		d = s.MarkdownReaders.form(i, false)
	}
	if i == 11 {
		d.outerViewport = &s.activeContentsState().Scroll.Handle
	}
	active := s.documentStageActive()
	return []documentSection{{ID: "usage", Title: markdownCopy(s.locale, "Usage"), Body: func(c *ui.Context, width float32) {
		available := width - 2
		if !module {
			available -= 2 * documentExampleInset
		}
		maxLane := float32(760)
		if i == 15 {
			maxLane = 380
		}
		o := documentExampleOptions{ID: "usage", Label: markdownCopy(c.Locale(), "Usage"), Code: markdownReaderUsage(i, d), Preview: func() {
			ui.Column(c).Width(min(maxLane, max(float32(0), available))).MinWidth(0).AlignSelf(ui.Center).Children(func() { renderMarkdownReader(c, i, d, active) })
		}}
		if i == 8 || i == 11 || i >= 12 {
			o.Settings = func() {
				switch i {
				case 8, 16:
					locale := c.Locale()
					picker.Select(c, &d.Style, codeBlockStyles, picker.SelectOptions{Label: markdownCopy(locale, "CodeTheme")}).Width(220)
					modes := []picker.SelectOption{
						{ID: "auto", Label: markdownCopy(locale, "ModeAuto")},
						{ID: "light", Label: markdownCopy(locale, "ModeLight")},
						{ID: "dark", Label: markdownCopy(locale, "ModeDark")},
					}
					picker.Select(c, &d.Mode, modes, picker.SelectOptions{Label: markdownCopy(locale, "CodeAppearance")}).Width(220)
					picker.Select(c, &d.Body, []picker.SelectOption{{ID: "14", Label: "14"}, {ID: "16", Label: "16"}}, picker.SelectOptions{Label: markdownCopy(locale, "BodySize")}).Width(220)
				case 11:
					button.Button(c, markdownCopy(c.Locale(), "LastSection"), button.Options{}).AlignSelf(ui.Start).KeepFocus().OnClick(func() { d.section24Requested = true })
				case 13:
					choices := []picker.SelectOption{}
					for _, p := range markdownPartial {
						choices = append(choices, picker.SelectOption{ID: p.ID, Label: markdownCopy(c.Locale(), "Partial"+p.ID)})
					}
					picker.Select(c, &d.Choice, choices, picker.SelectOptions{Label: markdownCopy(c.Locale(), "PartialInput")}).Width(220).OnChange(func() {
						for _, p := range markdownPartial {
							if p.ID == d.Choice {
								d.Source, d.Done = p.Open, false
							}
						}
					})
					button.Button(c, markdownCopy(c.Locale(), "CompleteSyntax"), button.Options{}).AlignSelf(ui.Start).KeepFocus().OnClick(func() {
						for _, p := range markdownPartial {
							if p.ID == d.Choice {
								d.Source, d.Done = p.Closed, true
							}
						}
					})
				case 17:
					locale := c.Locale()
					modes := []picker.SelectOption{
						{ID: "conversation", Label: markdownCopy(locale, "FocusModeConversation")},
						{ID: "document", Label: markdownCopy(locale, "FocusModeDocument")},
					}
					picker.Select(c.Key("focus-mode"), &d.FocusMode, modes, picker.SelectOptions{Label: markdownCopy(locale, "FocusMode")}).Width(220)
					toggle.Switch(c.Key("focus-rail"), &d.FocusRail, toggle.SwitchOptions{Label: markdownCopy(locale, "FocusRail"), ReduceMotion: d.ReduceMotion})
					toggle.Switch(c.Key("reduce-motion"), &d.ReduceMotion, toggle.SwitchOptions{Label: markdownCopy(locale, "ReduceMotion"), ReduceMotion: d.ReduceMotion})
					if d.FocusMode == "document" {
						ui.Row(c.Key("focus-jumps")).Gap(8).Wrap().Children(func() {
							tableHeading := markdownFocusRailHeading(locale, "table")
							codeHeading := markdownFocusRailHeading(locale, "code")
							button.Button(c.Key("jump-table"), markdownCopy(locale, "JumpTable"), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).KeepFocus().OnClick(func() { d.jumpHeading = tableHeading })
							button.Button(c.Key("jump-code"), markdownCopy(locale, "JumpCode"), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).KeepFocus().OnClick(func() { d.jumpHeading = codeHeading })
							button.Button(c.Key("jump-end"), markdownCopy(locale, "JumpEnd"), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).KeepFocus().OnClick(func() { d.jumpEndRequested = true })
						})
					} else {
						ui.Row(c.Key("focus-jumps")).Gap(8).Wrap().Children(func() {
							button.Button(c.Key("jump-top"), markdownCopy(locale, "JumpTop"), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).KeepFocus().OnClick(func() {
								if d.ReduceMotion || c.Preferences().ReduceMotion || c.Instant() {
									jumpScrollInstant(&d.ThreadRail.Scroll, 0)
								} else {
									d.ThreadRail.Scroll.ScrollTo(0, 0, ui.Smooth)
								}
							})
							button.Button(c.Key("jump-end"), markdownCopy(locale, "JumpEnd"), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).KeepFocus().OnClick(func() { d.jumpEndRequested = true })
						})
					}
				default:
					if i == 12 {
						opts := []picker.SelectOption{{ID: "word", Label: markdownCopy(c.Locale(), "ByWord")}, {ID: "character", Label: markdownCopy(c.Locale(), "ByCharacter")}, {ID: "line", Label: markdownCopy(c.Locale(), "ByLine")}, {ID: "once", Label: markdownCopy(c.Locale(), "AtOnce")}}
						picker.Select(c, &d.Reveal, opts, picker.SelectOptions{Label: markdownCopy(c.Locale(), "Reveal")}).Width(220)
					}
					now := c.Now()
					button.Button(c, markdownCopy(c.Locale(), "Start"), button.Options{Style: button.Style{Variant: button.Neutral}}).AlignSelf(ui.Start).KeepFocus().Disabled(d.Running).OnClick(func() { d.start(now) })
				}
			}
		}
		if i == 5 || i == 9 || i == 10 || i == 11 || (i >= 12 && i <= 15) || i == 17 {
			o.Feedback = func() {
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
				ui.Text(c, markdownCopy(c.Locale(), key)).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted).LineHeight(1.6)
				if i == 5 && d.Feedback != "" {
					ui.Text(c, d.Feedback).FontSize(theme.FontCaption).Selectable()
				}
				if i >= 12 && i <= 15 {
					key := "Waiting"
					if d.Running {
						key = "Receiving"
					}
					if d.Done {
						key = "BytesDone"
						if d.Revealed {
							key = "VisibleDone"
						}
					}
					ui.Text(c, markdownCopy(c.Locale(), key)).FontSize(theme.FontCaption).Role(ui.RoleStatus)
				}
			}
		}
		s.documentExample(c, o)
	}}, {ID: "contract", Title: markdownCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
		ui.Text(c, markdownCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
	}}}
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
	return CatalogEntry{Index: page, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "专业组件", NavigationModule: "Markdown 阅读器", Category: "阅读与媒体", Topic: "markdown-reader", sourceFile: "markdown_reader.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame, render: func(s *State, c *ui.Context, size demoSize) {
		for _, section := range s.markdownReaderSections(i) {
			section.Body(c, size.ContentWidth)
		}
	}, sections: func(s *State) []documentSection { return s.markdownReaderSections(i) }}
}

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

func jumpScrollInstant(scroll *ui.ScrollState, y float32) {
	*scroll = ui.ScrollState{Handle: scroll.Handle, X: 0, Y: y, MaxX: scroll.MaxX, MaxY: scroll.MaxY}
}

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

func renderFocusRailConversation(c *ui.Context, d *markdownReaderDemo, active bool) {
	tok := theme.TokensFor(c.Theme())
	thread := focusRailThreadFor(c.Locale())
	bodySize, _ := strconv.ParseFloat(d.Body, 32)
	if bodySize <= 0 {
		bodySize = float64(theme.FontReading)
	}
	replyOpts := func() uimarkdown.MarkdownReaderOptions {
		return uimarkdown.MarkdownReaderOptions{
			BodySize:     float32(bodySize),
			Style:        codeblock.CodeStyle(d.Style),
			ColorMode:    codeblock.CodeColorMode(d.Mode),
			HideHeader:   true,
			CopyCode:     true,
			Paused:       !active,
			ReduceMotion: d.ReduceMotion,
		}
	}
	toolRow := func(key, text string) {
		ui.Row(c.Key(key)).FillWidth().MinWidth(0).Padding(4, 0).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Icon(c, icons.Wrench()).Size(13, 13).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
			ui.Text(c, text).FontSize(theme.FontCaption).TextColor(tok.Text.Muted).SingleLine().Ellipsis("…")
		})
	}
	userBubble := func(key, text string, bind *ui.Handle) {
		ui.Row(c.Key(key)).FillWidth().MinWidth(0).Justify(ui.End).Padding(4, 0).Children(func() {
			card := ui.Column(c).MaxWidth(540).Background(tok.Surface.Inset).Border(1, tok.Border.Subtle).Radius(theme.RadiusCard).Padding(10, 14)
			if bind != nil {
				card.Bind(bind)
			}
			card.Children(func() {
				ui.Text(c, text).FontSize(theme.FontBody).LineHeight(1.6).TextColor(tok.Text.Primary).Selectable()
			})
		})
	}

	uimarkdown.FocusRail(c.Key("conversation-rail"), &d.ThreadRail, uimarkdown.FocusRailOptions{
		Height:       520,
		Enabled:      d.FocusRail,
		ReduceMotion: d.ReduceMotion,
	}, func(sc *uimarkdown.FocusRailScope) {
		ui.Column(c).FillWidth().MinWidth(0).Gap(12).Padding(4, 0, 12, 0).PaddingEnd(18).Children(func() {
			userBubble("user-1", thread.User1, &d.Handles[1])
			toolRow("tool-1", thread.Tools[0])
			sc.Track(c, "ai-1", func() {
				uimarkdown.MarkdownReader(c.Key("r0"), &d.ThreadReplies[0], thread.Replies[0], replyOpts())
			})
			toolRow("tool-2", thread.Tools[1])
			sc.Track(c, "ai-2", func() {
				uimarkdown.MarkdownReader(c.Key("r1"), &d.ThreadReplies[1], thread.Replies[1], replyOpts())
			})
			toolRow("tool-3", thread.Tools[2])
			sc.Track(c, "ai-3", func() {
				uimarkdown.MarkdownReader(c.Key("r2"), &d.ThreadReplies[2], thread.Replies[2], replyOpts())
			})
			userBubble("user-2", thread.User2, &d.Handles[2])
			toolRow("tool-4", thread.Tools[3])
			sc.Track(c, "ai-4", func() {
				uimarkdown.MarkdownReader(c.Key("r3"), &d.ThreadReplies[3], thread.Replies[3], replyOpts())
			})
			toolRow("tool-5", thread.Tools[4])
			sc.Track(c, "ai-5", func() {
				uimarkdown.MarkdownReader(c.Key("r4"), &d.ThreadReplies[4], thread.Replies[4], replyOpts())
			})
		})
	})

	if d.jumpEndRequested && d.ThreadRail.Scroll.MaxY > 0 {
		d.jumpEndRequested = false
		if d.ReduceMotion || c.Preferences().ReduceMotion || c.Instant() {
			jumpScrollInstant(&d.ThreadRail.Scroll, d.ThreadRail.Scroll.MaxY)
		} else {
			d.ThreadRail.Scroll.ScrollTo(0, d.ThreadRail.Scroll.MaxY, ui.Smooth)
		}
	}
}
