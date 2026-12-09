package markdowneditor

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	defaultEditorHeight float32 = 420
	defaultReadingWidth float32 = 720
	statusBarHeight     float32 = 26
)

// MarkdownEditor builds a hybrid rich-text and raw-source Markdown editor bound
// to a caller-retained State. It panics when state is nil. Key the editor with
// c.Key(...) per document or window instance.
func MarkdownEditor(c *ui.Context, state *State, o Options) ui.Element {
	if state == nil {
		panic("markdowneditor: MarkdownEditor requires a non-nil *State")
	}
	state.ensureReady()
	if !state.formattingInited {
		state.formattingOpen = !o.HideToolbar && o.FormattingDefaultOpen
		state.formattingInited = true
	}
	tok := theme.TokensOf(c)

	height := o.Height
	if !(height > 0) || math.IsInf(float64(height), 1) {
		height = defaultEditorHeight
	}
	dirty := state.Dirty()

	root := ui.Column(c).FillWidth().MinWidth(0).Height(height).Clip()
	if !o.Frameless {
		tok.ApplyPanel(root)
	}
	mount.Bind(c, root, "markdowneditor-state", state, (*State).Close)

	if !o.ReadOnly && !state.linkOpen {
		undo := func() { triggerUndo(state, o) }
		redo := func() { triggerRedo(state, o) }
		root.OnShortcut(ui.Cmd, ui.KeyZ, undo).
			OnShortcut(ui.Cmd|ui.Shift, ui.KeyZ, redo)
		if ui.Ctrl != ui.Cmd {
			root.OnShortcut(ui.Ctrl, ui.KeyZ, undo).
				OnShortcut(ui.Ctrl|ui.Shift, ui.KeyZ, redo)
		}
	}

	if o.OnSave != nil {
		save := func() {
			if !o.ReadOnly && state.Dirty() {
				o.OnSave(state.Markdown())
			}
		}
		root.OnShortcut(ui.Cmd, ui.KeyS, save).OnShortcut(ui.Ctrl, ui.KeyS, save)
	}

	if state.formattingOpen && state.Mode() == ModeRich && !state.linkOpen && !state.slashOpen && !state.toolbarState.MoreOpen {
		root.OnShortcut(0, ui.KeyEscape, func() {
			wasInToolbar := state.fmtToolbarHandle.FocusWithin(c)
			state.SetFormattingOpen(false)
			if wasInToolbar && !o.HideToolbar {
				state.formatToggleHandle.Focus(c)
			} else {
				state.richHandle.Focus(c)
			}
		})
	}

	root.Children(func() {
		if !o.HideToolbar {
			renderToolbar(c, state, tok, o, dirty)
		} else {
			state.wasFormattingOpen = false
		}

		body := ui.Column(c.Key("body")).FillWidth().Grow(1).MinWidth(0).MinHeight(0).Clip()
		body.Children(func() {
			if state.Mode() == ModeSource {
				renderSourceBody(c, state, body, height, o)
			} else {
				renderRichBody(c, state, tok, o)
			}
		})

		if !o.HideStatus {
			renderStatusBar(c, state, tok, o, state.Dirty())
		}
	})
	return root
}

func renderRichBody(c *ui.Context, state *State, tok theme.Tokens, o Options) {
	info := state.Info()
	switchToSource := func() {
		if state.Mode() != ModeSource {
			state.SetMode(ModeSource)
			if o.OnModeChange != nil {
				o.OnModeChange(ModeSource)
			}
		}
	}

	if info.HasLossyBlocks() && !state.lossyNoticeDismissed {
		noticeText := i18n.Text(c, "markdownEditorLossyNotice", nil)
		notice := ui.Row(c.Key("lossy-notice")).FillWidth().MinWidth(0).Shrink(0).
			Padding(theme.SpaceMicro, theme.SpaceControl).Gap(theme.SpaceTight).AlignItems(ui.Center).
			BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(tok.Border.Hairline)
		if tok.Mode != theme.AppearanceBlack {
			notice.Background(tok.Status.Info.Surface)
		}
		notice.Children(func() {
			ui.Icon(c, icons.Info()).Size(theme.IconSmall, theme.IconSmall).
				TextColor(tok.Status.Info.Mark).Shrink(0).AccessHidden(true)
			ui.Text(c, noticeText).FontSize(tok.Typography.Caption).TextColor(tok.Status.Info.Text).
				Grow(1).MinWidth(0).SingleLine().Ellipsis("…").Clip().Tooltip(noticeText)
			c.Key("lossy-switch-source")
			button.Button(c, i18n.Text(c, "markdownEditorSwitchToSource", nil), button.Options{
				Style: button.Style{
					Variant:      button.Neutral,
					Size:         button.Compact,
					ReduceMotion: o.ReduceMotion,
				},
			}).OnClick(switchToSource)
			c.Key("lossy-dismiss")
			button.IconButton(c, i18n.Text(c, "markdownEditorDismissNotice", nil), icons.X(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				ReduceMotion: o.ReduceMotion,
			}).OnClick(func() {
				state.lossyNoticeDismissed = true
			})
		})
	}

	label := o.Label
	if label == "" {
		label = i18n.Text(c, "markdownEditorLabel", nil)
	}

	richTheme := buildRichTheme(tok)
	bodyFont := richBodyFont(tok, o.BodySize)

	// Refresh localized slash command labels only while the slash menu is open
	// so idle frames perform zero i18n lookups and OnKey sees live labels
	// without retaining Context across frames.
	if state.slashOpen {
		state.ensureSlashLabels(c)
	}

	editorOpts := richtext.EditorOptions{
		Label:       label,
		Placeholder: o.Placeholder,
		Font:        bodyFont,
		ReadOnly:    o.ReadOnly,
		Theme:       richTheme,
		OnLink:      o.OnLink,
		OnLinkCommand: func() {
			if !o.ReadOnly {
				state.openLinkPopover()
			}
		},
		OnKey: func(key ui.Key, mods ui.Modifiers) bool {
			if key == ui.KeyS && (mods == ui.Cmd || mods == ui.Ctrl) && o.OnSave != nil {
				if !o.ReadOnly && state.Dirty() {
					o.OnSave(state.Markdown())
				}
				return true
			}
			if key == ui.KeyEscape && mods == 0 && !state.slashOpen && !state.linkOpen && state.formattingOpen {
				state.SetFormattingOpen(false)
				return true
			}
			if !state.slashOpen || o.ReadOnly {
				return false
			}
			activeSlash := filterSlashCommands(state.slashLabels, state.slashQuery)
			switch key {
			case ui.KeyEscape:
				state.slashOpen = false
				state.slashDismissedAt = state.slashStart
				state.hasSlashDismiss = true
				return true
			case ui.KeyDown:
				if mods != 0 {
					state.slashOpen = false
					state.slashQuery = ""
					return false
				}
				if len(activeSlash) > 0 {
					state.slashIndex = (state.slashIndex + 1) % len(activeSlash)
				}
				return true
			case ui.KeyUp:
				if mods != 0 {
					state.slashOpen = false
					state.slashQuery = ""
					return false
				}
				if len(activeSlash) > 0 {
					state.slashIndex = (state.slashIndex - 1 + len(activeSlash)) % len(activeSlash)
				}
				return true
			case ui.KeyEnter, ui.KeyTab:
				if mods == 0 && len(activeSlash) > 0 {
					idx := max(0, min(state.slashIndex, len(activeSlash)-1))
					state.applySlashCommand(activeSlash[idx].cmd, o.OnChange)
					return true
				}
				state.slashOpen = false
				return false
			}
			return false
		},
		OnCommand: func(name string) bool {
			if name == "link" && !o.ReadOnly {
				state.openLinkPopover()
				return true
			}
			return false
		},
	}

	maxW := o.MaxWidth
	if maxW == 0 {
		maxW = defaultReadingWidth
	}

	padV, padH := theme.SpacePanel, theme.SpaceSection
	if o.Frameless {
		padV, padH = theme.SpaceControl, theme.SpaceGroup
	}

	richHost := ui.Row(c.Key("rich-host")).FillWidth().Grow(1).MinWidth(0).MinHeight(0).
		AlignItems(ui.Stretch).Justify(ui.Center).Clip().Bind(&state.richHostHandle)
	if !o.Frameless && tok.Mode == theme.AppearanceLight {
		richHost.Background(tok.Surface.Raised)
	}
	richHost.Draw(func(_ *ui.Painter, r ui.Rect) {
		if r.W > 0 && math.Abs(float64(r.W-state.lastRichHostW)) > 0.5 {
			state.lastRichHostW = r.W
			c.Invalidate()
		}
	})
	hostW := resolveRichHostWidth(c, state)
	richHost.Children(func() {
		col := ui.Column(c.Key("rich-column")).Grow(1).MinWidth(0).MinHeight(0).Padding(padV, padH).Clip()
		if maxW > 0 {
			col.MaxWidth(maxW)
		}
		col.Children(func() {
			canvas := ui.Column(c.Key("rich-canvas")).FillWidth().Grow(1).MinWidth(0).MinHeight(0).Clip()
			canvas.Children(func() {
				richEl := richtext.EditorBase(c.Key("rich-editor"), state.doc, editorOpts).
					FillWidth().Grow(1).MinWidth(0).MinHeight(0).FocusRing(false).Bind(&state.richHandle)
				if !o.ReadOnly {
					openLink := func() {
						state.openLinkPopover()
					}
					richEl.OnShortcut(ui.Cmd, ui.KeyK, openLink).OnShortcut(ui.Ctrl, ui.KeyK, openLink)
				}

				if richEl.Changed() {
					state.syncRichState()
					state.updateSlashFromCaret(o.ReadOnly)
					if o.OnChange != nil {
						o.OnChange(state.Markdown())
					}
				} else {
					state.validateOpenSlash(o.ReadOnly)
				}

				if state.wasLinkOpen && !state.linkOpen {
					state.richHandle.Focus(c)
				}
				state.wasLinkOpen = state.linkOpen

				if state.slashOpen {
					state.ensureSlashLabels(c)
				}
				renderOverlays(c, state, canvas, tok, state.slashLabels, o)
			})
		})

		if state.formattingOpen {
			renderFloatingFormatBar(c, state, tok, hostW, o)
		}
	})
}

func resolveRichHostWidth(c *ui.Context, state *State) float32 {
	if b := state.richHostHandle.Bounds(c); b.W > 0 && !math.IsInf(float64(b.W), 0) {
		return b.W
	}
	if state.lastRichHostW > 0 {
		return state.lastRichHostW
	}
	if b := state.toolbarHandle.Bounds(c); b.W > 0 && !math.IsInf(float64(b.W), 0) {
		return b.W
	}
	if state.lastToolbarW > 0 {
		return state.lastToolbarW
	}
	winW, _ := c.Size()
	return winW
}

func renderSourceBody(c *ui.Context, state *State, body ui.Element, outerHeight float32, o Options) {
	state.flushPendingDocInSource()
	if state.sourceState.Buffer == nil {
		state.loadSource(state.raw)
	}
	if state.sourceState.Buffer.Language() == nil {
		state.sourceState.Buffer.SetLanguage(editor.LanguageNamed("markdown"))
	}
	state.sourceState.ReadOnly = o.ReadOnly

	chromeH := float32(0)
	if !o.HideToolbar {
		chromeH += toolbarHeight
	}
	if !o.HideStatus {
		chromeH += statusBarHeight
	}
	availH := outerHeight - chromeH
	if !o.Frameless {
		availH -= 2 * theme.BorderWidthBase
	}
	if h := body.LayoutBounds().H; h > 0 {
		availH = h
	}
	editorH := max(float32(80), availH)

	label := o.Label
	if label == "" {
		label = i18n.Text(c, "markdownEditorSourceLabel", nil)
	}

	ui.Box(c.Key("source-host")).FillWidth().Grow(1).MinWidth(0).MinHeight(0).Clip().Children(func() {
		codeeditor.CodeEditor(c.Key("source-editor"), &state.sourceState, codeeditor.Options{
			Label:      label,
			Height:     editorH,
			HideHeader: true,
			HideStatus: true,
			Frameless:  true,
			Style:      o.CodeStyle,
			ColorMode:  o.ColorMode,
		}).Bind(&state.sourceHandle)
	})

	if ver := state.sourceState.Buffer.Version(); ver != state.lastSourceVersion {
		state.syncSourceState()
		if o.OnChange != nil {
			o.OnChange(state.Markdown())
		}
	}
}

func renderStatusBar(c *ui.Context, state *State, tok theme.Tokens, o Options, dirty bool) {
	modeLabel := i18n.Text(c, "markdownEditorModeRich", nil)
	if state.Mode() == ModeSource {
		modeLabel = i18n.Text(c, "markdownEditorModeSource", nil)
	}
	words, chars := state.WordCount(), state.CharCount()
	counts := i18n.Text(c, "markdownEditorCounts", map[string]any{
		"words": words,
		"chars": chars,
	})

	bar := ui.Row(c.Key("status-bar")).FillWidth().MinWidth(0).Height(statusBarHeight).Shrink(0).
		Padding(0, theme.SpaceControl).Gap(theme.SpaceTight).AlignItems(ui.Center).
		BorderWidth(theme.BorderWidthBase, 0, 0, 0).BorderColor(tok.Border.Hairline)
	if !o.Frameless && tok.Mode != theme.AppearanceBlack {
		bar.Background(tok.Surface.Subtle)
	}
	bar.Children(func() {
		ui.Text(c, modeLabel).FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted).SingleLine()
		if o.ReadOnly {
			ui.Text(c, "·").FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted).AccessHidden(true)
			ui.Text(c, i18n.Text(c, "markdownEditorReadOnly", nil)).FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted).SingleLine()
		} else if o.AutoSave {
			ui.Text(c, "·").FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted).AccessHidden(true)
			ui.Text(c.Key("autosave-indicator"), i18n.Text(c, "markdownEditorAutoSave", nil)).
				FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted).SingleLine()
		} else if dirty {
			ui.Row(c.Key("dirty-indicator")).Gap(theme.SpaceMicro).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(6, 6).Radius(theme.RadiusPill).Background(tok.Status.Warning.Mark).AccessHidden(true)
				ui.Text(c, i18n.Text(c, "markdownEditorUnsaved", nil)).FontSize(tok.Typography.Micro).TextColor(tok.Text.Secondary).SingleLine()
			})
		}
		ui.Box(c).Grow(1)
		ui.Text(c, counts).FontSize(tok.Typography.Micro).FontFeatures("tnum").TextColor(tok.Text.Muted).SingleLine()
	})
}
