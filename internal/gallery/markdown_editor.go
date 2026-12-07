package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var markdownEditorIDs = []string{
	"markdown-editor-rich",
	"markdown-editor-frameless",
}

const markdownEditorBasePage = 826

func markdownEditorIndex(id string) int { return slices.Index(markdownEditorIDs, id) }

type markdownEditorCodeKey struct {
	Index       int
	Sample      string
	ReadOnly    bool
	HideToolbar bool
	HideStatus  bool
	FullWidth   bool
}

type markdownEditorDemo struct {
	Index        int
	Editor       markdowneditor.State
	Sample       string
	sampleLocale string
	ReadOnly     bool
	HideToolbar  bool
	HideStatus   bool
	FullWidth    bool
	SaveCount    int
	PopoutCount  int
	code         exampleCodeCache[markdownEditorCodeKey]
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
		Index:      index,
		Sample:     "notes",
		HideStatus: index == 1,
	}
	d.loadSample("zh-Hans", d.Sample)
	return d
}

func (d *markdownEditorDemo) loadSample(locale, sample string) {
	d.Sample = sample
	d.sampleLocale = locale
	d.Editor.SetMarkdown(markdownEditorSample(locale, d.Index, sample))
}

func (d *markdownEditorDemo) syncLocale(locale string) {
	if d.sampleLocale != locale && !d.Editor.Dirty() && !d.Editor.CanUndo() {
		d.loadSample(locale, d.Sample)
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

func (s *State) renderMarkdownEditorStage(c *ui.Context, d *markdownEditorDemo, preview bool) {
	locale := c.Locale()
	tok := theme.TokensOf(c)
	d.syncLocale(locale)

	if preview {
		wrap := ui.Box(c).FillWidth().MinWidth(0).Disabled(true).DimDisabled(false)
		wrap.Children(func() {
			c.Key(fmt.Sprintf("md-editor-preview-%d", d.Index))
			markdowneditor.MarkdownEditor(c, &d.Editor, markdowneditor.Options{
				Height:       132,
				BodySize:     12,
				ReadOnly:     true,
				Frameless:    d.Index == 1,
				HideToolbar:  d.Index == 1,
				HideStatus:   true,
				ReduceMotion: true,
				CodeStyle:    s.effectiveCodeStyle(),
			})
		})
		return
	}

	if d.Index == 1 {
		maxW := float32(720)
		if d.FullWidth {
			maxW = -1
		}
		frame := tok.ApplyPanel(ui.Column(c.Key("md-editor-inspector-host")).FillWidth().MinWidth(0).Clip())
		frame.Children(func() {
			ui.Row(c.Key("inspector-header")).FillWidth().Height(36).Padding(0, theme.SpaceControl).
				AlignItems(ui.Center).Gap(theme.SpaceTight).
				BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(tok.Border.Hairline).Children(func() {
				ui.Icon(c, icons.FilePenLine()).Size(theme.IconSmall, theme.IconSmall).TextColor(tok.Text.Muted).AccessHidden(true)
				ui.Text(c, mdEditorCopy(locale, "InspectorTitle")).FontSize(tok.Typography.Caption).FontWeight(600).TextColor(tok.Text.Primary)
				ui.Box(c).Grow(1)
				ui.Text(c, "notes.md").Font(tok.Typography.MonoFont).FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted)
			})
			c.Key("md-editor-frameless")
			markdowneditor.MarkdownEditor(c, &d.Editor, markdowneditor.Options{
				Label:       mdEditorCopy(locale, "FramelessLabel"),
				Placeholder: mdEditorCopy(locale, "Placeholder"),
				Height:      340,
				MaxWidth:    maxW,
				Frameless:   true,
				HideStatus:  d.HideStatus,
				CodeStyle:   s.effectiveCodeStyle(),
				Actions: func(c *ui.Context) {
					tip := mdEditorCopy(locale, "PopoutAction")
					c.Key("popout")
					button.IconButton(c, tip, icons.ArrowUpRight(), button.Style{
						Variant: button.Quiet,
						Size:    button.Compact,
					}).OnClick(func() {
						d.PopoutCount++
					})
				},
			})
		})
		return
	}

	c.Key("md-editor-rich")
	markdowneditor.MarkdownEditor(c, &d.Editor, markdowneditor.Options{
		Label:       mdEditorCopy(locale, "RichLabel"),
		Placeholder: mdEditorCopy(locale, "Placeholder"),
		Height:      460,
		ReadOnly:    d.ReadOnly,
		HideToolbar: d.HideToolbar,
		CodeStyle:   s.effectiveCodeStyle(),
		OnSave: func(_ string) {
			d.Editor.MarkSaved()
			d.SaveCount++
		},
	})
}

func renderMarkdownEditorSettings(c *ui.Context, d *markdownEditorDemo) {
	locale := c.Locale()
	tok := theme.TokensOf(c)
	ui.Row(c).Wrap().Gap(theme.SpaceGroup).AlignItems(ui.Center).Children(func() {
		if d.Index == 0 {
			c.Key("md-editor-sample")
			segmented.Segmented(c, &d.Sample, []segmented.SegmentOption{
				{ID: "notes", Label: mdEditorCopy(locale, "SampleNotes")},
				{ID: "doc", Label: mdEditorCopy(locale, "SampleDoc")},
				{ID: "table", Label: mdEditorCopy(locale, "SampleTable")},
			}, segmented.Options{
				Label: mdEditorCopy(locale, "SampleLabel"),
				Size:  button.Small,
				OnChange: func(id string) {
					d.loadSample(locale, id)
				},
			})
			c.Key("md-editor-readonly")
			checkbox.Checkbox(c, &d.ReadOnly, checkbox.Options{Label: mdEditorCopy(locale, "ReadOnly")})
			c.Key("md-editor-hide-toolbar")
			checkbox.Checkbox(c, &d.HideToolbar, checkbox.Options{Label: mdEditorCopy(locale, "HideToolbar")})
			if d.SaveCount > 0 {
				ui.Text(c, galleryText(locale, "mdEditorSavedReceipt", map[string]any{"count": d.SaveCount})).
					FontSize(tok.Typography.Caption).FontFeatures("tnum").TextColor(tok.Status.Success.Text)
			}
			return
		}
		c.Key("md-editor-hide-status")
		checkbox.Checkbox(c, &d.HideStatus, checkbox.Options{Label: mdEditorCopy(locale, "HideStatus")})
		c.Key("md-editor-full-width")
		checkbox.Checkbox(c, &d.FullWidth, checkbox.Options{Label: mdEditorCopy(locale, "FullWidth")})
		if d.PopoutCount > 0 {
			ui.Text(c, galleryText(locale, "mdEditorPopoutReceipt", map[string]any{"count": d.PopoutCount})).
				FontSize(tok.Typography.Caption).FontFeatures("tnum").TextColor(tok.Text.Secondary)
		}
	})
}

func (d *markdownEditorDemo) source() string {
	key := markdownEditorCodeKey{
		Index:       d.Index,
		Sample:      d.Sample,
		ReadOnly:    d.ReadOnly,
		HideToolbar: d.HideToolbar,
		HideStatus:  d.HideStatus,
		FullWidth:   d.FullWidth,
	}
	return d.code.get(key, func() string {
		var b strings.Builder
		if d.Index == 1 {
			b.WriteString("// Retain markdowneditor.State on your window model and call Close() on retirement.\n")
			b.WriteString("c.Key(\"notes-inspector\")\n")
			b.WriteString("markdowneditor.MarkdownEditor(c, &model.Editor, markdowneditor.Options{\n")
			b.WriteString("    Label:      \"Inspector notes\",\n")
			b.WriteString("    Height:     340,\n")
			if d.FullWidth {
				b.WriteString("    MaxWidth:   -1,\n")
			}
			b.WriteString("    Frameless:  true,\n")
			if d.HideStatus {
				b.WriteString("    HideStatus: true,\n")
			}
			b.WriteString("    Actions: func(c *ui.Context) {\n")
			b.WriteString("        c.Key(\"popout\")\n")
			b.WriteString("        button.IconButton(c, \"Open in window\", icons.ArrowUpRight(), button.Style{\n")
			b.WriteString("            Variant: button.Quiet,\n")
			b.WriteString("            Size:    button.Compact,\n")
			b.WriteString("        }).OnClick(openFullEditor)\n")
			b.WriteString("    },\n")
			b.WriteString("})")
			return b.String()
		}
		b.WriteString("// Retain markdowneditor.State on your window model; initialize with SetMarkdown(raw)\n")
		b.WriteString("// outside rendering and call Close() when retiring the document.\n")
		b.WriteString("c.Key(\"doc-editor\")\n")
		b.WriteString("markdowneditor.MarkdownEditor(c, &model.Editor, markdowneditor.Options{\n")
		b.WriteString("    Label:       \"Markdown editor\",\n")
		b.WriteString("    Placeholder: \"Type / to insert a block...\",\n")
		b.WriteString("    Height:      460,\n")
		if d.ReadOnly {
			b.WriteString("    ReadOnly:    true,\n")
		}
		if d.HideToolbar {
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
	d := s.MarkdownEditors.form(index, false)
	if s.Browser.ModuleStageOnly {
		d = s.MarkdownEditors.module(index)
	}
	stageTitleKey := "UsageRich"
	if index == 1 {
		stageTitleKey = "UsageFrameless"
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: mdEditorCopy(s.locale, stageTitleKey),
			Preview: func(c *ui.Context, _ float32) {
				s.renderMarkdownEditorStage(c, d, false)
			},
			Settings: func(c *ui.Context) {
				renderMarkdownEditorSettings(c, d)
			},
		}},
		Code: d.source(),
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
		render: func(s *State, c *ui.Context, d demoSize) {
			s.renderDocumentDetail(c, s.markdownEditorSections(index), d.ContentWidth)
		},
	}
}
