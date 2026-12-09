package markdowneditor

import (
	"math"
	"runtime"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/seamdivider"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

const (
	toolbarHeight          float32 = 36
	compactModeToggleWidth float32 = 420
	floatingFormatMaxW     float32 = 340
	floatingFormatMinW     float32 = 120
	floatingFormatChromeW  float32 = 32
)

func shortcutHint(macHint, otherHint string) string {
	if runtime.GOOS == "darwin" {
		return macHint
	}
	return otherHint
}

func triggerUndo(state *State, o Options) {
	if o.ReadOnly || !state.CanUndo() {
		return
	}
	state.Undo()
	if state.Mode() == ModeRich {
		state.validateOpenSlash(o.ReadOnly)
	}
	if o.OnChange != nil {
		o.OnChange(state.Markdown())
	}
}

func triggerRedo(state *State, o Options) {
	if o.ReadOnly || !state.CanRedo() {
		return
	}
	state.Redo()
	if state.Mode() == ModeRich {
		state.validateOpenSlash(o.ReadOnly)
	}
	if o.OnChange != nil {
		o.OnChange(state.Markdown())
	}
}

func resolveToolbarWidth(c *ui.Context, state *State) float32 {
	if b := state.toolbarHandle.Bounds(c); b.W > 0 && !math.IsInf(float64(b.W), 0) {
		return b.W
	}
	return state.lastToolbarW
}

func renderToolbar(c *ui.Context, state *State, tok theme.Tokens, o Options, dirty bool) {
	isRich := state.Mode() == ModeRich
	fmtVisible := isRich && state.formattingOpen
	restoreToggleFocus := state.wasFormattingOpen && !fmtVisible && isRich && state.fmtToolbarHandle.FocusWithin(c)
	state.wasFormattingOpen = fmtVisible

	barGap := theme.SpaceTight
	borderCol := tok.Border.Hairline
	if o.Leading != nil {
		barGap = theme.SpaceMicro
		borderCol = seamdivider.SeamColor(tok)
	}

	bar := ui.Row(c.Key("toolbar")).FillWidth().MinWidth(0).Height(toolbarHeight).Shrink(0).
		Padding(0, theme.SpaceTight).Gap(barGap).AlignItems(ui.Center).
		BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(borderCol).
		Bind(&state.toolbarHandle)
	if !o.Frameless && tok.Mode != theme.AppearanceBlack {
		bar.Background(tok.Surface.Subtle)
	}
	services := c.Services()
	bar.Draw(func(_ *ui.Painter, r ui.Rect) {
		if r.W > 0 && math.Abs(float64(r.W-state.lastToolbarW)) > 0.5 {
			state.lastToolbarW = r.W
			services.Invalidate()
		}
	})

	barW := resolveToolbarWidth(c, state)
	compactMode := o.CompactModeToggle || (o.Leading != nil && barW > 0 && barW < compactModeToggleWidth)

	bar.Children(func() {
		ui.Row(c.Key("toolbar-slot")).Grow(1).MinWidth(0).Gap(theme.SpaceMicro).AlignItems(ui.Center).Children(func() {
			if o.Leading != nil {
				o.Leading()
			} else {
				renderEditControls(c, state, o, isRich, fmtVisible, false, restoreToggleFocus)
			}
			renderFrontmatterTrigger(c, state, o)
			if o.LeadingActions != nil {
				o.LeadingActions()
			}
		})

		trailingGap := theme.SpaceInline
		if o.Leading != nil {
			trailingGap = theme.SpaceHairline
		}
		ui.Row(c.Key("toolbar-trailing")).Shrink(0).Gap(trailingGap).AlignItems(ui.Center).Children(func() {
			if o.Leading != nil {
				renderEditControls(c, state, o, isRich, fmtVisible, true, restoreToggleFocus)
				c.Key("toolbar-edit-divider")
				divider.Divider(c, divider.Options{
					Orientation: ui.Vertical,
					Hairline:    true,
					Length:      16,
					Decorative:  true,
				}).Margin(0, theme.SpaceHairline)
			}
			if o.Actions != nil {
				ui.Row(c.Key("toolbar-host-actions")).Shrink(0).Gap(theme.SpaceMicro).AlignItems(ui.Center).Children(func() {
					o.Actions()
				})
			}
			if o.OnSave != nil && !o.AutoSave && (!o.HideSaveWhenClean || dirty) {
				saveLabel := i18n.Text(c, "markdownEditorSave", nil)
				saveTip := saveLabel + " (" + shortcutHint("⌘S", "Ctrl+S") + ")"
				saveVariant := button.Quiet
				canSave := !o.ReadOnly && dirty
				if canSave {
					saveVariant = button.Primary
				}
				c.Key("save")
				button.IconButton(c, saveLabel, icons.Save(), button.Style{
					Variant:      saveVariant,
					Size:         button.Compact,
					Disabled:     !canSave,
					ReduceMotion: o.ReduceMotion,
				}).KeepFocus().Tooltip(saveTip).Description(saveTip).
					KeyShortcuts(ui.Cmd, ui.KeyS).
					OnClick(func() {
						if !o.ReadOnly && state.Dirty() {
							o.OnSave(state.Markdown())
						}
					})
			}

			renderModeSwitch(c, state, o, compactMode)

			if o.TrailingActions != nil {
				ui.Row(c.Key("toolbar-trailing-actions")).Shrink(0).Gap(theme.SpaceHairline).AlignItems(ui.Center).Children(func() {
					o.TrailingActions()
				})
			}
		})
	})
}

func renderEditControls(c *ui.Context, state *State, o Options, isRich, fmtVisible, iconOnlyFormat, restoreToggleFocus bool) {
	canUndo := !o.ReadOnly && state.CanUndo()
	canRedo := !o.ReadOnly && state.CanRedo()

	undoLabel := i18n.Text(c, "markdownEditorUndo", nil)
	undoTip := undoLabel + " (" + shortcutHint("⌘Z", "Ctrl+Z") + ")"
	c.Key("undo")
	button.IconButton(c, undoLabel, icons.Undo2(), button.Style{
		Variant:      button.Quiet,
		Size:         button.Compact,
		Disabled:     !canUndo,
		ReduceMotion: o.ReduceMotion,
	}).KeepFocus().Tooltip(undoTip).Description(undoTip).
		KeyShortcuts(ui.Cmd, ui.KeyZ).
		OnClick(func() {
			triggerUndo(state, o)
		})

	redoLabel := i18n.Text(c, "markdownEditorRedo", nil)
	redoTip := redoLabel + " (" + shortcutHint("⇧⌘Z", "Ctrl+Shift+Z") + ")"
	c.Key("redo")
	button.IconButton(c, redoLabel, icons.Redo2(), button.Style{
		Variant:      button.Quiet,
		Size:         button.Compact,
		Disabled:     !canRedo,
		ReduceMotion: o.ReduceMotion,
	}).KeepFocus().Tooltip(redoTip).Description(redoTip).
		KeyShortcuts(ui.Cmd|ui.Shift, ui.KeyZ).
		OnClick(func() {
			triggerRedo(state, o)
		})

	formatLabel := i18n.Text(c, "markdownEditorFormatToggle", nil)
	formatTip := i18n.Text(c, "markdownEditorFormatToggleTip", nil)
	fmtStyle := button.Style{
		Variant:      button.Quiet,
		Size:         button.Compact,
		Selected:     fmtVisible,
		Disabled:     !isRich,
		ReduceMotion: o.ReduceMotion,
	}
	c.Key("format-toggle")
	var toggleBtn ui.Element
	if iconOnlyFormat {
		toggleBtn = button.IconButton(c, formatLabel, icons.Type(), fmtStyle)
	} else {
		toggleBtn = button.Button(c, formatLabel, button.Options{
			Icon:  icons.Type(),
			Style: fmtStyle,
		})
	}
	toggleBtn.KeepFocus().Tooltip(formatTip).
		Expanded(fmtVisible).
		Bind(&state.formatToggleHandle).
		OnClick(func() {
			if state.Mode() == ModeRich {
				state.SetFormattingOpen(!state.formattingOpen)
			}
		})

	if restoreToggleFocus {
		state.formatToggleHandle.Focus(c)
	}
}

func renderFrontmatterTrigger(c *ui.Context, state *State, o Options) {
	fm := state.Frontmatter()
	if fm == "" {
		return
	}
	lines := state.Info().FrontmatterLines
	trimmed := strings.TrimSpace(fm)
	if lines <= 0 && trimmed != "" {
		lines = strings.Count(trimmed, "\n") + 1
	}
	pillLabel := i18n.Text(c, "markdownEditorFrontmatterPill", map[string]any{"count": lines})
	hintLabel := i18n.Text(c, "markdownEditorFrontmatterClickHint", nil)

	c.Key("frontmatter-trigger")
	sz := button.Compact.Height()
	btn := button.Button(c, pillLabel, button.Options{
		Style: button.Style{
			Variant:      button.Quiet,
			Size:         button.Compact,
			ReduceMotion: o.ReduceMotion,
		},
		Content: func() {
			ui.Icon(c, icons.Braces()).Size(theme.IconSmall, theme.IconSmall).AccessHidden(true)
		},
	}).Size(sz, sz).Padding(0).KeepFocus().Shrink(0).OnClick(func() {
		if state.Mode() != ModeSource {
			state.SetMode(ModeSource)
			if o.OnModeChange != nil {
				o.OnModeChange(ModeSource)
			}
		}
	})

	hovercard.HoverCard(c, btn, hovercard.Options{
		Placement:    hovercard.BottomStart,
		Width:        280,
		MaxHeight:    240,
		Interactive:  false,
		ReduceMotion: o.ReduceMotion,
	}, func() {
		ctok := theme.TokensOf(c)
		previewBg := ctok.Surface.Inset
		if ctok.Mode == theme.AppearanceBlack {
			previewBg = ctok.Surface.Canvas
		}
		ui.Column(c.Key("frontmatter-card")).FillWidth().MinWidth(0).Gap(theme.SpaceTight).Children(func() {
			ui.Row(c.Key("frontmatter-card-header")).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
				ui.Icon(c, icons.Braces()).Size(theme.IconSmall, theme.IconSmall).
					TextColor(ctok.Text.Muted).Shrink(0).AccessHidden(true)
				ui.Text(c, pillLabel).FontSize(ctok.Typography.Caption).FontWeight(600).
					TextColor(ctok.Text.Primary).SingleLine().Ellipsis("…").MinWidth(0)
			})
			ui.Box(c.Key("frontmatter-card-body")).FillWidth().MinWidth(0).
				Padding(theme.SpaceTight).Background(previewBg).
				Border(theme.BorderWidthBase, ctok.Border.Hairline).
				Radius(ctok.Radius.Control).Children(func() {
				ui.Text(c, trimmed).Font(ctok.Typography.MonoFont).
					FontSize(ctok.Typography.Micro).TextColor(ctok.Text.Secondary)
			})
			ui.Text(c, hintLabel).FontSize(ctok.Typography.Micro).
				TextColor(ctok.Text.Muted).SingleLine()
		})
	})
}

func renderModeSwitch(c *ui.Context, state *State, o Options, compact bool) {
	if compact {
		isSource := state.Mode() == ModeSource
		icon := icons.CodeXml()
		label := i18n.Text(c, "markdownEditorSwitchToSource", nil)
		nextMode := ModeSource
		if isSource {
			icon = icons.BookOpen()
			label = i18n.Text(c, "markdownEditorSwitchToRich", nil)
			nextMode = ModeRich
		}
		c.Key("mode-switch")
		button.IconButton(c, label, icon, button.Style{
			Variant:      button.Quiet,
			Size:         button.Compact,
			Selected:     isSource,
			ReduceMotion: o.ReduceMotion,
		}).KeepFocus().Shrink(0).Tooltip(label).OnClick(func() {
			if nextMode != state.Mode() {
				state.SetMode(nextMode)
				if o.OnModeChange != nil {
					o.OnModeChange(nextMode)
				}
			}
		})
		return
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
}

func renderFloatingFormatBar(c *ui.Context, state *State, tok theme.Tokens, hostW float32, o Options) {
	richEditable := !o.ReadOnly
	runRich := func(fn func(doc *richtext.Document)) {
		if o.ReadOnly || state.Mode() != ModeRich || state.doc == nil {
			return
		}
		before := state.doc.Version()
		fn(state.doc)
		state.commitRichEdit(before, o.OnChange)
		if !state.richHandle.Focused(c) {
			state.richHandle.Focus(c)
		}
	}
	groups := buildFormattingGroups(c, state, true, richEditable, runRich)

	tbW := min(floatingFormatMaxW, max(floatingFormatMinW, hostW-2*theme.SpaceControl-floatingFormatChromeW))

	pill := ui.Row(c.Key("fmt-floating-pill")).
		Absolute().Top(theme.SpaceTight).End(theme.SpaceControl).ZIndex(2).
		Padding(theme.SpaceHairline, theme.SpaceMicro).Gap(theme.SpaceHairline).
		AlignItems(ui.Center).KeepFocus().Role(ui.RoleToolbar).
		Bind(&state.fmtToolbarHandle)
	tok.ApplyFloating(pill)
	pill.OnShortcut(0, ui.KeyEscape, func() {
		state.SetFormattingOpen(false)
		if o.HideToolbar {
			state.richHandle.Focus(c)
		} else {
			state.formatToggleHandle.Focus(c)
		}
	})

	pill.Children(func() {
		ui.Box(c.Key("fmt-toolbar-slot")).Width(tbW).Shrink(0).MinWidth(0).Children(func() {
			toolbar.Toolbar(c.Key("fmt-toolbar"), &state.toolbarState, groups, toolbar.Options{
				Label:        i18n.Text(c, "markdownEditorToolbarLabel", nil),
				Size:         button.Compact,
				Width:        tbW,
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

		c.Key("fmt-close-divider")
		divider.Divider(c, divider.Options{
			Orientation: ui.Vertical,
			Hairline:    true,
			Length:      14,
			Decorative:  true,
		})

		closeLabel := i18n.Text(c, "markdownEditorCloseFormatBar", nil)
		c.Key("fmt-close")
		button.IconButton(c, closeLabel, icons.X(), button.Style{
			Variant:      button.Quiet,
			Size:         button.Compact,
			ReduceMotion: o.ReduceMotion,
		}).KeepFocus().Tooltip(closeLabel).OnClick(func() {
			wasInToolbar := state.fmtToolbarHandle.FocusWithin(c)
			state.SetFormattingOpen(false)
			if wasInToolbar {
				if o.HideToolbar {
					state.richHandle.Focus(c)
				} else {
					state.formatToggleHandle.Focus(c)
				}
			}
		})
	})
}

func buildFormattingGroups(c *ui.Context, state *State, isRich, richEditable bool, runRich func(func(*richtext.Document))) []toolbar.Group {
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

	return []toolbar.Group{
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
