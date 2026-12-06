package markdowneditor

import (
	"runtime"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

const toolbarHeight float32 = 38

func shortcutHint(macHint, otherHint string) string {
	if runtime.GOOS == "darwin" {
		return macHint
	}
	return otherHint
}

func renderToolbar(c *ui.Context, state *State, tok theme.Tokens, o Options, dirty bool) {
	isRich := state.Mode() == ModeRich
	richEditable := isRich && !o.ReadOnly
	canUndo := !o.ReadOnly && state.CanUndo()
	canRedo := !o.ReadOnly && state.CanRedo()

	var fmtState richtext.Formatting
	if isRich && state.doc != nil {
		fmtState = state.doc.Formatting()
	}
	state.fmtBold = isRich && fmtState.Bold == richtext.FormatOn
	state.fmtItalic = isRich && fmtState.Italic == richtext.FormatOn
	state.fmtStrike = isRich && fmtState.Strikethrough == richtext.FormatOn
	state.fmtCode = isRich && fmtState.Code == richtext.FormatOn
	state.fmtBullet = isRich && fmtState.Paragraph.List == richtext.Bullets
	state.fmtOrdered = isRich && fmtState.Paragraph.List == richtext.Numbers
	state.fmtTask = isRich && fmtState.Paragraph.List == richtext.Tasks
	state.fmtQuote = isRich && fmtState.Paragraph.Quote
	state.fmtCodeBlock = isRich && fmtState.Paragraph.CodeBlock

	headingLevel := 0
	if isRich && !fmtState.ParagraphsMixed {
		headingLevel = fmtState.Paragraph.Heading
	}
	headingLabel, headingIcon := headingSummary(c, headingLevel)

	runRich := func(fn func(doc *richtext.Document)) {
		if o.ReadOnly || state.Mode() != ModeRich || state.doc == nil {
			return
		}
		before := state.doc.Version()
		fn(state.doc)
		state.commitRichEdit(before, o.OnChange)
		state.richHandle.Focus(c)
	}

	selBody := headingLevel == 0 && !fmtState.ParagraphsMixed
	selH1 := headingLevel == 1
	selH2 := headingLevel == 2
	selH3 := headingLevel == 3

	codeShortcut := &menu.MenuShortcut{Hint: shortcutHint("⌘E", "Ctrl+Shift+E"), Modifiers: ui.Cmd, Key: ui.KeyE}
	if runtime.GOOS != "darwin" {
		codeShortcut.Modifiers = ui.Cmd | ui.Shift
	}

	linkVariant := toolbar.VariantQuiet
	if isRich && fmtState.Link != "" {
		linkVariant = toolbar.VariantSubtle
	}

	groups := []toolbar.Group{
		{
			ID:    "history",
			Label: i18n.Text(c, "markdownEditorGroupHistory", nil),
			Items: []toolbar.Item{
				{
					ID:       "undo",
					Label:    i18n.Text(c, "markdownEditorUndo", nil),
					Icon:     icons.Undo2(),
					Shortcut: &menu.MenuShortcut{Hint: shortcutHint("⌘Z", "Ctrl+Z"), Modifiers: ui.Cmd, Key: ui.KeyZ},
					Disabled: !canUndo,
					OnClick: func() {
						if o.ReadOnly || !state.CanUndo() {
							return
						}
						state.Undo()
						if o.OnChange != nil {
							o.OnChange(state.Markdown())
						}
					},
				},
				{
					ID:       "redo",
					Label:    i18n.Text(c, "markdownEditorRedo", nil),
					Icon:     icons.Redo2(),
					Shortcut: &menu.MenuShortcut{Hint: shortcutHint("⇧⌘Z", "Ctrl+Shift+Z"), Modifiers: ui.Cmd | ui.Shift, Key: ui.KeyZ},
					Disabled: !canRedo,
					OnClick: func() {
						if o.ReadOnly || !state.CanRedo() {
							return
						}
						state.Redo()
						if o.OnChange != nil {
							o.OnChange(state.Markdown())
						}
					},
				},
			},
		},
		{
			ID:    "heading",
			Label: i18n.Text(c, "markdownEditorGroupHeading", nil),
			Items: []toolbar.Item{
				{
					ID:        "heading-menu",
					Label:     headingLabel,
					Tooltip:   i18n.Text(c, "markdownEditorHeading", nil),
					Icon:      headingIcon,
					ShowLabel: headingLevel == 0,
					Disabled:  !richEditable,
					Children: []menu.MenuGroup{
						{
							ID: "heading-levels",
							Items: []menu.Entry{
								{
									ID:       "heading-0",
									Label:    i18n.Text(c, "markdownEditorBody", nil),
									Icon:     icons.Pilcrow(),
									Selected: &selBody,
									Shortcut: &menu.MenuShortcut{Hint: shortcutHint("⌥⌘0", "Ctrl+Alt+0"), Modifiers: ui.Cmd | ui.Alt, Key: ui.Key0},
								},
								{
									ID:       "heading-1",
									Label:    i18n.Text(c, "markdownEditorHeading1", nil),
									Icon:     icons.Heading1(),
									Selected: &selH1,
									Shortcut: &menu.MenuShortcut{Hint: shortcutHint("⌥⌘1", "Ctrl+Alt+1"), Modifiers: ui.Cmd | ui.Alt, Key: ui.Key1},
								},
								{
									ID:       "heading-2",
									Label:    i18n.Text(c, "markdownEditorHeading2", nil),
									Icon:     icons.Heading2(),
									Selected: &selH2,
									Shortcut: &menu.MenuShortcut{Hint: shortcutHint("⌥⌘2", "Ctrl+Alt+2"), Modifiers: ui.Cmd | ui.Alt, Key: ui.Key2},
								},
								{
									ID:       "heading-3",
									Label:    i18n.Text(c, "markdownEditorHeading3", nil),
									Icon:     icons.Heading3(),
									Selected: &selH3,
									Shortcut: &menu.MenuShortcut{Hint: shortcutHint("⌥⌘3", "Ctrl+Alt+3"), Modifiers: ui.Cmd | ui.Alt, Key: ui.Key3},
								},
							},
						},
					},
				},
			},
		},
		{
			ID:    "inline",
			Label: i18n.Text(c, "markdownEditorGroupInline", nil),
			Items: []toolbar.Item{
				{
					ID:       "bold",
					Label:    i18n.Text(c, "markdownEditorBold", nil),
					Icon:     icons.Bold(),
					Shortcut: &menu.MenuShortcut{Hint: shortcutHint("⌘B", "Ctrl+B"), Modifiers: ui.Cmd, Key: ui.KeyB},
					Checked:  &state.fmtBold,
					Disabled: !richEditable,
					OnClick:  func() { runRich(func(d *richtext.Document) { d.ToggleBold() }) },
				},
				{
					ID:       "italic",
					Label:    i18n.Text(c, "markdownEditorItalic", nil),
					Icon:     icons.Italic(),
					Shortcut: &menu.MenuShortcut{Hint: shortcutHint("⌘I", "Ctrl+I"), Modifiers: ui.Cmd, Key: ui.KeyI},
					Checked:  &state.fmtItalic,
					Disabled: !richEditable,
					OnClick:  func() { runRich(func(d *richtext.Document) { d.ToggleItalic() }) },
				},
				{
					ID:       "strike",
					Label:    i18n.Text(c, "markdownEditorStrikethrough", nil),
					Icon:     icons.Strikethrough(),
					Shortcut: &menu.MenuShortcut{Hint: shortcutHint("⇧⌘X", "Ctrl+Shift+X"), Modifiers: ui.Cmd | ui.Shift, Key: ui.KeyX},
					Checked:  &state.fmtStrike,
					Disabled: !richEditable,
					OnClick:  func() { runRich(func(d *richtext.Document) { d.ToggleStrikethrough() }) },
				},
				{
					ID:       "inline-code",
					Label:    i18n.Text(c, "markdownEditorInlineCode", nil),
					Icon:     icons.Code(),
					Shortcut: codeShortcut,
					Checked:  &state.fmtCode,
					Disabled: !richEditable,
					OnClick:  func() { runRich(func(d *richtext.Document) { d.ToggleCode() }) },
				},
				{
					ID:       "link",
					Label:    i18n.Text(c, "markdownEditorLink", nil),
					Icon:     icons.Link(),
					Variant:  linkVariant,
					Shortcut: &menu.MenuShortcut{Hint: shortcutHint("⌘K", "Ctrl+K"), Modifiers: ui.Cmd, Key: ui.KeyK},
					Disabled: !richEditable,
					OnClick: func() {
						if richEditable {
							state.openLinkPopover()
						}
					},
				},
			},
		},
		{
			ID:    "blocks",
			Label: i18n.Text(c, "markdownEditorGroupBlocks", nil),
			Items: []toolbar.Item{
				{
					ID:       "bullet-list",
					Label:    i18n.Text(c, "markdownEditorBulletList", nil),
					Icon:     icons.List(),
					Shortcut: &menu.MenuShortcut{Hint: shortcutHint("⇧⌘8", "Ctrl+Shift+8"), Modifiers: ui.Cmd | ui.Shift, Key: ui.Key8},
					Checked:  &state.fmtBullet,
					Disabled: !richEditable,
					OnClick:  func() { runRich(func(d *richtext.Document) { d.ToggleList(richtext.Bullets) }) },
				},
				{
					ID:       "ordered-list",
					Label:    i18n.Text(c, "markdownEditorOrderedList", nil),
					Icon:     icons.ListOrdered(),
					Shortcut: &menu.MenuShortcut{Hint: shortcutHint("⇧⌘7", "Ctrl+Shift+7"), Modifiers: ui.Cmd | ui.Shift, Key: ui.Key7},
					Checked:  &state.fmtOrdered,
					Disabled: !richEditable,
					OnClick:  func() { runRich(func(d *richtext.Document) { d.ToggleList(richtext.Numbers) }) },
				},
				{
					ID:       "task-list",
					Label:    i18n.Text(c, "markdownEditorTaskList", nil),
					Icon:     icons.ListTodo(),
					Shortcut: &menu.MenuShortcut{Hint: shortcutHint("⇧⌘L", "Ctrl+Shift+L"), Modifiers: ui.Cmd | ui.Shift, Key: ui.KeyL},
					Checked:  &state.fmtTask,
					Disabled: !richEditable,
					OnClick:  func() { runRich(func(d *richtext.Document) { d.ToggleList(richtext.Tasks) }) },
				},
				{
					ID:       "quote",
					Label:    i18n.Text(c, "markdownEditorQuote", nil),
					Icon:     icons.Quote(),
					Checked:  &state.fmtQuote,
					Disabled: !richEditable,
					OnClick:  func() { runRich(func(d *richtext.Document) { d.ToggleQuote() }) },
				},
				{
					ID:       "code-block",
					Label:    i18n.Text(c, "markdownEditorCodeBlock", nil),
					Icon:     icons.SquareCode(),
					Checked:  &state.fmtCodeBlock,
					Disabled: !richEditable,
					OnClick:  func() { runRich(func(d *richtext.Document) { d.ToggleCodeBlock() }) },
				},
			},
		},
	}

	bar := ui.Row(c.Key("toolbar")).FillWidth().MinWidth(0).Height(toolbarHeight).Shrink(0).
		Padding(0, theme.SpaceTight).Gap(theme.SpaceTight).AlignItems(ui.Center).
		BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(tok.Border.Hairline)
	if !o.Frameless && tok.Mode != theme.AppearanceBlack {
		bar.Background(tok.Surface.Subtle)
	}
	bar.Children(func() {
		ui.Box(c.Key("toolbar-slot")).Grow(1).MinWidth(0).Children(func() {
			toolbar.Toolbar(c.Key("fmt-toolbar"), &state.toolbarState, groups, toolbar.Options{
				Label:        i18n.Text(c, "markdownEditorToolbarLabel", nil),
				Size:         button.Small,
				ReduceMotion: o.ReduceMotion,
				OnAction: func(id string) {
					switch id {
					case "heading-0":
						runRich(func(d *richtext.Document) { d.SetHeading(0) })
					case "heading-1":
						runRich(func(d *richtext.Document) { d.SetHeading(1) })
					case "heading-2":
						runRich(func(d *richtext.Document) { d.SetHeading(2) })
					case "heading-3":
						runRich(func(d *richtext.Document) { d.SetHeading(3) })
					}
				},
			})
		})

		ui.Row(c.Key("toolbar-trailing")).Shrink(0).Gap(theme.SpaceInline).AlignItems(ui.Center).Children(func() {
			if o.Actions != nil {
				ui.Row(c.Key("toolbar-host-actions")).Shrink(0).Gap(theme.SpaceMicro).AlignItems(ui.Center).Children(func() {
					o.Actions(c)
				})
			}
			if o.OnSave != nil {
				saveLabel := i18n.Text(c, "markdownEditorSave", nil)
				saveVariant := button.Neutral
				canSave := !o.ReadOnly && dirty
				if canSave {
					saveVariant = button.Primary
				}
				c.Key("save")
				button.Button(c, saveLabel, button.Options{
					Icon: icons.Save(),
					Style: button.Style{
						Variant:      saveVariant,
						Size:         button.Compact,
						Disabled:     !canSave,
						ReduceMotion: o.ReduceMotion,
					},
				}).Tooltip(saveLabel + " (" + shortcutHint("⌘S", "Ctrl+S") + ")").OnClick(func() {
					if !o.ReadOnly && state.Dirty() {
						o.OnSave(state.Markdown())
					}
				})
			}

			state.modeSel = state.Mode()
			c.Key("mode-switch")
			segmented.Segmented(c, &state.modeSel, []segmented.SegmentOption{
				{ID: string(ModeRich), Label: i18n.Text(c, "markdownEditorModeRich", nil)},
				{ID: string(ModeSource), Label: i18n.Text(c, "markdownEditorModeSource", nil)},
			}, segmented.Options{
				Label:        i18n.Text(c, "markdownEditorModeLabel", nil),
				Size:         button.Compact,
				ReduceMotion: o.ReduceMotion,
				OnChange: func(id string) {
					next := normalizeMode(Mode(id))
					if next != state.Mode() {
						state.SetMode(next)
						if o.OnModeChange != nil {
							o.OnModeChange(next)
						}
					}
				},
			}).Shrink(0)
		})
	})
}

func headingSummary(c *ui.Context, level int) (string, *ui.SVG) {
	switch level {
	case 1:
		return i18n.Text(c, "markdownEditorHeading1Short", nil), icons.Heading1()
	case 2:
		return i18n.Text(c, "markdownEditorHeading2Short", nil), icons.Heading2()
	case 3:
		return i18n.Text(c, "markdownEditorHeading3Short", nil), icons.Heading3()
	default:
		return i18n.Text(c, "markdownEditorBody", nil), icons.Pilcrow()
	}
}
