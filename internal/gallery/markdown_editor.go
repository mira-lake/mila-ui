package gallery

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var markdownEditorIDs = []string{
	"markdown-editor-rich",
	"markdown-editor-frameless",
}

const markdownEditorBasePage = 826

type markdownEditorCodeKey struct {
	Index       int
	Sample      string
	ReadOnly    bool
	HideToolbar bool
	HideStatus  bool
	FullWidth   bool
}

type markdownEditorDemo struct {
	Index                                        int
	Editor                                       markdowneditor.State
	Sample                                       *ui.Signal[string]
	sampleLocale                                 string
	ReadOnly, HideToolbar, HideStatus, FullWidth *ui.Signal[bool]
	SaveCount, PopoutCount                       *ui.Signal[int]
	code                                         exampleCodeCache
}

type markdownEditorFamily struct {
	Forms, Modules, Previews [2]*markdownEditorDemo
}

func (f *markdownEditorFamily) form(index int, preview bool) *markdownEditorDemo {
	group := &f.Forms
	if preview {
		group = &f.Previews
	}
	if group[index] == nil {
		group[index] = newMarkdownEditorDemo(index)
	}
	return group[index]
}

func (f *markdownEditorFamily) module(index int) *markdownEditorDemo {
	if f.Modules[index] == nil {
		f.Modules[index] = newMarkdownEditorDemo(index)
	}
	return f.Modules[index]
}

func (f *markdownEditorFamily) close() {
	for _, group := range [][2]*markdownEditorDemo{f.Forms, f.Modules, f.Previews} {
		for _, d := range group {
			if d != nil {
				d.Editor.Close()
			}
		}
	}
}

func newMarkdownEditorDemo(index int) *markdownEditorDemo {
	d := &markdownEditorDemo{
		Index:  index,
		Sample: ui.NewSignal("notes"), sampleLocale: "zh-Hans",
		ReadOnly: ui.NewSignal(false), HideToolbar: ui.NewSignal(false), HideStatus: ui.NewSignal(index == 1), FullWidth: ui.NewSignal(false),
		SaveCount: ui.NewSignal(0), PopoutCount: ui.NewSignal(0),
	}
	// A lazy gallery owner may be created while a page is mounting.
	return ui.Untrack(func() *markdownEditorDemo {
		d.Editor.SetMarkdown(markdownEditorSample(d.sampleLocale, index, d.Sample.Peek()))
		return d
	})
}

func (d *markdownEditorDemo) loadSample(locale, sample string) {
	d.Editor.Close()
	if d.Sample.Peek() != sample {
		d.Sample.Set(sample)
	}
	d.sampleLocale = locale
	d.Editor.SetMarkdown(markdownEditorSample(locale, d.Index, sample))
}

func (d *markdownEditorDemo) syncLocale(locale string) {
	if d.sampleLocale != locale && !ui.Untrack(d.Editor.Dirty) && !ui.Untrack(d.Editor.CanUndo) {
		d.loadSample(locale, d.Sample.Peek())
	}
}

func mdEditorCopy(locale, key string) string {
	return galleryText(locale, "mdEditor"+key)
}

func markdownEditorSample(locale string, index int, sample string) string {
	en := strings.HasPrefix(strings.ToLower(locale), "en")
	if index == 1 {
		if en {
			return "## Inspector Notes\n\nEmbed directly inside a panel or drawer without double borders. Use `/` to insert a block or switch to **Source** for raw Markdown.\n\n- Keep key decisions concise\n- Verify contrast across Light, Dark, and OLED\n"
		}
		return "## 侧栏说明\n\n可直接嵌入现有面板或抽屉，避免双重边框。输入 `/` 可快速插入块级元素，也可随时切至**源码**模式。\n\n- 保持关键决策简明可读\n- 在浅色、深色与 OLED 模式下复核对比度\n"
	}
	switch sample {
	case "doc":
		if en {
			return "---\ntitle: Release Architecture\nowner: platform-ui\nstatus: draft\n---\n\n# Release Architecture\n\nEdit prose in **Rich** mode; leading YAML frontmatter and fenced code languages stay intact when serializing back to Markdown.\n\n```go\npackage main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"round-trip preserved\")\n}\n```\n\nConfiguration manifest:\n\n```json\n{\n  \"channel\": \"stable\",\n  \"checks\": [\"vet\", \"locales\", \"architecture\"]\n}\n```\n"
		}
		return "---\ntitle: 发布架构说明\nowner: platform-ui\nstatus: draft\n---\n\n# 发布架构说明\n\n在**富文本**模式下修改正文时，开头的 YAML 头信息与每个代码块的语言标签都会按段落 ID 精确保留。\n\n```go\npackage main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"round-trip preserved\")\n}\n```\n\n配置清单示例：\n\n```json\n{\n  \"channel\": \"stable\",\n  \"checks\": [\"vet\", \"locales\", \"architecture\"]\n}\n```\n"
	case "table":
		if en {
			return "# Guardrail Sample\n\nBefore editing, `Markdown()` returns the original bytes verbatim. Tables and standalone HTML blocks display a calm notice pointing to **Source** mode.\n\n| Check | Scope | Outcome |\n| --- | --- | --- |\n| Frontmatter | YAML header | Preserved |\n| Code fences | Info strings | Preserved |\n| Pipe tables | GFM rows | Source mode |\n\n<details>\n<summary>Additional notes</summary>\n\nStandalone HTML blocks remain untouched until edited.\n\n</details>\n"
		}
		return "# 护栏示例\n\n在未发生编辑前，`Markdown()` 原样返回原始字节。包含表格或独立 HTML 块时，顶部会给出克制的提示并支持一键切至**源码**模式。\n\n| 检查项 | 范围 | 策略 |\n| --- | --- | --- |\n| YAML 头 | 文档开头 | 原样保留 |\n| 代码块 | 语言标签 | 按段落保留 |\n| 管道表格 | GFM 行列 | 建议源码编辑 |\n\n<details>\n<summary>补充说明</summary>\n\n独立 HTML 块在未修改前不会被改写。\n\n</details>\n"
	default:
		if en {
			return "# Weekly Notes\n\nWrite naturally with **bold**, *italic*, ~~strikethrough~~, `inline code`, and [links](https://example.test/docs). Press `/` on a line to open the block menu or `Ctrl+K` / `Cmd+K` to edit a link.\n\n## Checklist\n\n- [x] Verify semantic tokens across Light, Dark, and OLED\n- [ ] Review slash-command keyboard navigation\n- [ ] Save changes with `Cmd+S` / `Ctrl+S`\n\n> Keep toolbar chrome quiet so reading and writing stay the primary focus.\n"
		}
		return "# 每周工作笔记\n\n支持 **粗体**、*斜体*、~~删除线~~、`行内代码` 与 [链接](https://example.test/docs)。输入 `/` 可唤起块级插入菜单，按 `Cmd+K` / `Ctrl+K` 可插入或编辑链接。\n\n## 待办清单\n\n- [x] 复核浅色、深色与 OLED 语义 Token 对比度\n- [ ] 测试 `/` 命令菜单的键盘筛选与回车应用\n- [ ] 使用 `Cmd+S` / `Ctrl+S` 触发保存意图\n\n> 保持工具栏克制轻量，让阅读与写作始终处于视觉中心。\n"
	}
}

func (s *State) renderMarkdownEditorStage(d *markdownEditorDemo, preview bool) {
	c := ui.Current()
	locale := c.Locale()
	tok := theme.TokensOf()
	ui.Watch(c.Locale, func(locale, _ string) { d.syncLocale(locale) })
	if s.window != nil {
		ui.Watch(func() codeblock.CodeStyle { return s.liveSettings().CodeStyle }, func(st, _ codeblock.CodeStyle) {
			d.Editor.SetCodeStyle(st)
		})
	}
	ui.OnCleanup(d.Editor.Close)

	if preview {
		wrap := ui.Box().Style(style.Width(style.Fill), style.MinWidth(0)).Disabled(true).DimDisabled(false)
		wrap.Children(func() {
			galleryWithReduced(true, func() {
				markdowneditor.MarkdownEditor(&d.Editor, markdowneditor.Options{
					Height:      132,
					BodySize:    12,
					ReadOnly:    prop.True,
					Frameless:   d.Index == 1,
					HideToolbar: d.Index == 1,
					HideStatus:  true,
					CodeStyle:   s.effectiveCodeStyle(),
				})
			}, style.Width(style.Fill), style.MinWidth(0))
		})
		return
	}

	if d.Index == 1 {
		frame := ui.Column().Key("md-editor-inspector-host").Style(style.Width(style.Fill), style.MinWidth(0), style.Overflow(style.Clip), theme.Style(func(t *theme.Tokens) style.Attr { return t.PanelStyle() }))
		frame.Children(func() {
			ui.Row().Key("inspector-header").Style(style.Width(style.Fill), style.Height(36), style.Padding(0, theme.SpaceControl), style.Align(style.Center), style.Gap(theme.SpaceTight), style.BorderColor(func() style.Color { return tok.Get().Border.Hairline }), style.BorderWidth(0, 0, theme.BorderWidthBase, 0)).Children(func() {
				ui.Icon(icons.FilePenLine()).Style(style.Width(theme.IconSmall), style.Height(theme.IconSmall), paintutil.MutedText(tok)).AccessHidden(true)
				ui.Text(mdEditorCopy(locale, "InspectorTitle")).Style(paintutil.CaptionSize(tok), style.FontWeight(600), paintutil.PrimaryText(tok))
				ui.Box().Style(style.Grow(1))
				ui.Text("notes.md").Style(style.Dynamic(func() style.Attr { return style.Font(tok.Get().Typography.MonoFont) }), paintutil.MicroSize(tok), paintutil.MutedText(tok))
			})
			ui.DynamicOn(func() uint8 {
				var bits uint8
				if d.FullWidth.Get() {
					bits |= 1
				}
				if d.HideStatus.Get() {
					bits |= 2
				}
				return bits
			}, func(bits uint8) {
				maxW := float32(720)
				if bits&1 != 0 {
					maxW = -1
				}
				markdowneditor.MarkdownEditor(&d.Editor, markdowneditor.Options{
					Label:       prop.Str(mdEditorCopy(locale, "FramelessLabel")),
					Placeholder: prop.Str(mdEditorCopy(locale, "Placeholder")),
					Height:      340,
					MaxWidth:    maxW,
					Frameless:   true,
					HideStatus:  bits&2 != 0,
					CodeStyle:   s.effectiveCodeStyle(),
					Actions: func() {
						tip := mdEditorCopy(locale, "PopoutAction")
						button.IconButton(tip, icons.ArrowUpRight(), button.Style{
							Variant: button.Quiet,
							Size:    button.Compact,
						}).OnClick(func() {
							d.PopoutCount.Update(func(n int) int { return n + 1 })
						})
					},
				})
			})
		})
		return
	}

	ui.DynamicOn(d.HideToolbar.Get, func(hideToolbar bool) {
		markdowneditor.MarkdownEditor(&d.Editor, markdowneditor.Options{
			Label:       prop.Str(mdEditorCopy(locale, "RichLabel")),
			Placeholder: prop.Str(mdEditorCopy(locale, "Placeholder")),
			Height:      460,
			ReadOnly:    d.ReadOnly.Get,
			HideToolbar: hideToolbar,
			CodeStyle:   s.effectiveCodeStyle(),
			OnSave: func(_ string) {
				d.Editor.MarkSaved()
				d.SaveCount.Update(func(n int) int { return n + 1 })
			},
		})
	})
}

func renderMarkdownEditorSettings(d *markdownEditorDemo) {
	c := ui.Current()
	locale := c.Locale()
	tok := theme.TokensOf()
	ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceGroup), style.Align(style.Center)).Children(func() {
		if d.Index == 0 {
			segmented.Segmented(d.Sample, []segmented.SegmentOption{
				{ID: "notes", Label: mdEditorCopy(locale, "SampleNotes")},
				{ID: "doc", Label: mdEditorCopy(locale, "SampleDoc")},
				{ID: "table", Label: mdEditorCopy(locale, "SampleTable")},
			}, segmented.Options{
				Label: prop.Str(mdEditorCopy(locale, "SampleLabel")),
				Size:  button.Small,
				OnChange: func(id string) {
					d.loadSample(locale, id)
				},
			})
			checkbox.Checkbox(d.ReadOnly, checkbox.Options{Label: prop.Str(mdEditorCopy(locale, "ReadOnly"))})
			checkbox.Checkbox(d.HideToolbar, checkbox.Options{Label: prop.Str(mdEditorCopy(locale, "HideToolbar"))})
			ui.Text(func() string {
				return galleryText(locale, "mdEditorSavedReceipt", map[string]any{"count": d.SaveCount.Get()})
			}).Hidden(func() bool { return d.SaveCount.Get() == 0 }).Style(paintutil.CaptionSize(tok), style.FontFeatures("tnum"), style.TextColor(func() style.Color { return tok.Get().Status.Success.Text }))
			return
		}
		checkbox.Checkbox(d.HideStatus, checkbox.Options{Label: prop.Str(mdEditorCopy(locale, "HideStatus"))})
		checkbox.Checkbox(d.FullWidth, checkbox.Options{Label: prop.Str(mdEditorCopy(locale, "FullWidth"))})
		ui.Text(func() string {
			return galleryText(locale, "mdEditorPopoutReceipt", map[string]any{"count": d.PopoutCount.Get()})
		}).Hidden(func() bool { return d.PopoutCount.Get() == 0 }).Style(paintutil.CaptionSize(tok), style.FontFeatures("tnum"), paintutil.SecondaryText(tok))
	})
}

func (d *markdownEditorDemo) source() string {
	key := markdownEditorCodeKey{
		Index:       d.Index,
		Sample:      d.Sample.Get(),
		ReadOnly:    d.ReadOnly.Get(),
		HideToolbar: d.HideToolbar.Get(),
		HideStatus:  d.HideStatus.Get(),
		FullWidth:   d.FullWidth.Get(),
	}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		var b strings.Builder
		if d.Index == 1 {
			b.WriteString("// Retain markdowneditor.State on your window model and call Close() on retirement.\n")
			b.WriteString("markdowneditor.MarkdownEditor(&model.Editor, markdowneditor.Options{\n")
			b.WriteString("    Label:      prop.Str(\"Inspector notes\"),\n")
			b.WriteString("    Height:     340,\n")
			if d.FullWidth.Get() {
				b.WriteString("    MaxWidth:   -1,\n")
			}
			b.WriteString("    Frameless:  true,\n")
			if d.HideStatus.Get() {
				b.WriteString("    HideStatus: true,\n")
			}
			b.WriteString("    Actions: func() {\n")
			b.WriteString("        button.IconButton(\"Open in window\", icons.ArrowUpRight(), button.Style{\n")
			b.WriteString("            Variant: button.Quiet,\n")
			b.WriteString("            Size:    button.Compact,\n")
			b.WriteString("        }).OnClick(openFullEditor)\n")
			b.WriteString("    },\n")
			b.WriteString("})")
			return b.String()
		}
		b.WriteString("// Retain markdowneditor.State on your window model; initialize with SetMarkdown(raw)\n")
		b.WriteString("// outside rendering and call Close() when retiring the document.\n")
		b.WriteString("markdowneditor.MarkdownEditor(&model.Editor, markdowneditor.Options{\n")
		b.WriteString("    Label:       prop.Str(\"Markdown editor\"),\n")
		b.WriteString("    Placeholder: prop.Str(\"Type / to insert a block...\"),\n")
		b.WriteString("    Height:      460,\n")
		if d.ReadOnly.Get() {
			b.WriteString("    ReadOnly:    prop.True,\n")
		}
		if d.HideToolbar.Get() {
			b.WriteString("    HideToolbar: true,\n")
		}
		b.WriteString("    OnSave: func(md string) {\n")
		b.WriteString("        saveDocument(md)\n")
		b.WriteString("        model.Editor.MarkSaved()\n")
		b.WriteString("    },\n")
		b.WriteString("})")
		return b.String()
	})
}

func (s *State) markdownEditorSections(index int) documentDetail {
	var d *markdownEditorDemo
	if s.Browser.ModuleStageOnly {
		d = s.MarkdownEditors.module(index)
	} else {
		d = s.MarkdownEditors.form(index, false)
	}
	stageTitleKey := "UsageRich"
	if index == 1 {
		stageTitleKey = "UsageFrameless"
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: mdEditorCopy(s.locale, stageTitleKey),
			Preview: func(_ float32) {
				s.renderMarkdownEditorStage(d, false)
			},
			Settings: func() {
				renderMarkdownEditorSettings(d)
			},
		}},
		BuildCode: d.source,
	}
}

func markdownEditorCatalogEntry(index int) CatalogEntry {
	nameKey := "catalog_markdown_editor_rich_name"
	purposeKey := "catalog_markdown_editor_rich_purpose"
	if index == 1 {
		nameKey = "catalog_markdown_editor_frameless_name"
		purposeKey = "catalog_markdown_editor_frameless_purpose"
	}
	name := galleryText("zh-Hans", nameKey)
	return CatalogEntry{
		Index:            markdownEditorBasePage + index,
		ID:               markdownEditorIDs[index],
		Name:             name,
		ShortName:        name,
		Purpose:          galleryText("zh-Hans", purposeKey),
		NavigationGroup:  "阅读与开发",
		NavigationModule: "Markdown 编辑器",
		Category:         "阅读与开发",
		Topic:            "markdown-editor",
		Guide:            "markdown-editor",
		sourceFile:       "markdown_editor.go",
		Measure:          MeasureWide,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) documentDetail { return s.markdownEditorSections(index) },
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.markdownEditorSections(index), d.ContentWidth)
		},
	}
}
