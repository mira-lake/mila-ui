package filepanel

import (
	"sort"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/go-text/typesetting/segmenter"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/clipboard"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type filesRow2ActionsSnap struct {
	docPath        string
	locale         string
	isMarkdown     bool
	showDualToggle bool
	compactSwitch  bool
	readOnly       bool
	autoSaveActive bool
}

// A reload can replace the editor while a toolbar button keeps focus.
func (s *State) bindEditorAction(btn ui.Element, action func()) ui.Element {
	blocked := mount.GuardTargetRelease(btn, func() func() bool {
		root, load := s.rootGeneration, s.loadGen
		return func() bool { return root == s.rootGeneration && load == s.loadGen }
	})
	btn.OnClick(func() {
		if !blocked() && !s.save.unavailable() {
			action()
		}
	})
	return btn
}

func renderFilesRow2Header(
	state *State,
	prefs *Prefs,
	snapReader ui.Reader[*filesViewSnap],
	toolsReader ui.Reader[*editorTools],
	gate *overlay.AvailabilityGate,
	o Options,
) {
	c := ui.Current()
	tokens := theme.TokensOf()

	ui.Row().Key("doc-bar").Style(
		s.Width(s.Fill),
		s.Height(filesHeaderRowHeight),
		s.NoShrink(true),
		s.MinWidth(0),
		s.Padding(0, theme.SpaceTight),
		s.Gap(theme.SpaceMicro),
		s.Align(s.Center),
		panelchrome.SeamBorderColor(tokens),
		s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
	).Children(func() {
		leadingRow := ui.Row().Key("doc-leading").Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro))
		leadingSize := leadingRow.Size()
		leadingWidth := ui.NewMemo(func() float32 { return leadingSize.Get().Width })
		leadingRow.Children(func() {
			mount.KeyedString(func() string {
				snap := snapReader.Get()
				if snap.data.Document == nil {
					return ""
				}
				return keyutil.HashKey("header-path-", snap.data.RootPath, snap.data.Document.Path)
			}, func(pathKey string) {
				if pathKey == "" {
					return
				}
				snap := snapReader.Peek()
				docPath := snap.data.Document.Path
				renderFilesOpenInTabButton(docPath, o.OnOpenInTab)
				rootPath := snap.data.RootPath
				fullPath := panelchrome.JoinRootPath(rootPath, docPath)
				relPath := panelchrome.RelativeToRootPath(rootPath, docPath)
				onCopy := o.OnCopyPath

				var pathWidths textmeasure.Table
				shownPath := ui.NewMemo(func() string {
					_ = c.Locale()
					_ = c.Zoom()
					tok := tokens.Get()
					cur := snapReader.Get()
					tools := toolsReader.Get()
					lw := leadingWidth.Get()
					if !threadcore.IsFinitePositive(lw) {
						return relPath
					}
					btnH := button.Compact.Height()
					_, btnGap := buttonface.SizeSpacing(button.Compact, tok)
					overhead := 2*theme.SpaceMicro + 2*theme.BorderWidthBase + theme.IconSmall + btnGap + 2
					if o.OnOpenInTab != nil && docPath != "" {
						overhead += btnH + theme.SpaceMicro
					}
					if doc := cur.data.Document; doc != nil && !doc.Loading && doc.Error == "" && !doc.TooLarge && cur.kind == KindMarkdown && tools.frontmatter != "" {
						overhead += btnH + theme.SpaceMicro
					}
					if tools.dirty && !cur.autoSaveActive {
						overhead += 6 + btnGap
					}
					if fullPath != "" {
						overhead += theme.IconMicro + btnGap
					}
					avail := max(float32(1), lw-overhead)
					measure := func(text string) float32 {
						return textmeasure.WidthIn(c, &pathWidths, text, tok.Typography.UIFont, tok.Typography.Caption, 500, "")
					}
					return compactHeaderDisplayPath(relPath, avail, measure)
				})

				pathSlot := ui.Row().Key("header-path-slot").Style(s.Shrink(1), s.MinWidth(0), s.Align(s.Center))
				over := panelchrome.HoverOf(pathSlot)
				pathHighlighted := func() bool { return over.Get() || pathSlot.FocusWithin() }
				receipt := ui.NewSignal(clipboard.Idle)
				var pathBtn ui.Element
				pathSlot.Children(func() {
					pathBtn = button.Button(fullPath, button.Options{
						Style: button.Style{
							Variant: button.Quiet,
							Size:    button.Compact,
						},
						Content: func() {
							icons.DrawFileType(docPath, theme.IconSmall, theme.Tint{})
							pathInk := theme.Color(func(tok *theme.Tokens) s.Color {
								if pathHighlighted() {
									return tok.Text.Primary
								}
								return tok.Text.Secondary
							})
							ui.Text(shownPath.Get).Style(paintutil.CaptionSize(tokens), s.FontWeight(500), s.TextColor(pathInk), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1))
							ui.Show(func() bool {
								cur := snapReader.Get()
								return toolsReader.Get().dirty && !cur.autoSaveActive
							}, func() {
								unsavedLabel := i18n.Live(c, "threadPanelFilesUnsaved")
								badge.Badge(badge.Options{
									Dot:   true,
									Tone:  func() badge.Tone { return badge.Warning },
									Label: unsavedLabel,
								}).Key("dirty-dot").Style(s.Width(6), s.Height(6)).Tooltip(unsavedLabel)
							})
							ui.Dynamic(func() {
								switch receipt.Get() {
								case clipboard.Succeeded:
									ui.Icon(icons.Check()).Style(s.Width(theme.IconMicro), s.Height(theme.IconMicro), s.TextColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Status.Success.Text })), s.NoShrink(true)).AccessHidden(true)
								case clipboard.Failed:
									ui.Icon(icons.TriangleAlert()).Style(s.Width(theme.IconMicro), s.Height(theme.IconMicro), s.TextColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Status.Warning.Text })), s.NoShrink(true)).AccessHidden(true)
								default:
									if pathHighlighted() && fullPath != "" {
										ui.Icon(icons.Copy()).Style(s.Width(theme.IconMicro), s.Height(theme.IconMicro), paintutil.MutedText(tokens), s.NoShrink(true)).AccessHidden(true)
									}
								}
							})
						},
					}).Key(pathKey).KeepFocus().Style(s.Shrink(1), s.MinWidth(0), s.Justify(s.Start), s.Padding(0, theme.SpaceMicro))

					status := clipboard.Bind(pathBtn, func() string { return fullPath }, clipboard.Options[string]{Duration: 2 * time.Second, Allow: func() bool { return fullPath != "" }, OnCopied: onCopy})
					readers.WatchInt(func() int { return int(status.Get()) }, func(v, _ int) { receipt.Set(clipboard.Status(v)) })
					hint := func() string {
						switch status.Get() {
						case clipboard.Succeeded:
							return panelchrome.TextIn(c, "copyCopied", nil)
						case clipboard.Failed:
							return panelchrome.TextIn(c, "copyFailed", nil)
						}
						return panelchrome.TextIn(c, "threadPanelCopyPath", nil)
					}
					pathBtn.Tooltip(func() string {
						if status.Get() == clipboard.Idle {
							return fullPath + " — " + hint()
						}
						return hint() + ": " + fullPath
					})
				})

				pathGroups := func() []menu.MenuGroup {
					_ = c.Locale()
					groups := []menu.MenuGroup{
						{
							ID:    "path-copy",
							Items: []menu.Entry{panelchrome.CopyPathMenuEntry(c, docPath, true)},
						},
					}
					if o.OnOpenInTab != nil && docPath != "" {
						groups = append(groups, menu.MenuGroup{
							ID: "path-open",
							Items: []menu.Entry{
								{
									ID:    "open-in-tab",
									Label: panelchrome.TextIn(c, "threadPanelFilesOpenInTab", nil),
									Icon:  icons.SquareArrowOutUpLeft(),
								},
							},
						})
					}
					return groups
				}
				pathMenuOpen := state.bindMenuOpen(&state.pathMenuOpen, gate)
				menu.ContextMenu(pathBtn, pathMenuOpen, pathGroups, menu.ContextMenuOptions{
					Label: prop.Str(fullPath),
					OnAction: func(id string) {
						if panelchrome.HandleCopyPathAction(id, rootPath, docPath, onCopy) {
							return
						}
						if id == "open-in-tab" && o.OnOpenInTab != nil {
							o.OnOpenInTab(docPath)
						}
					},
				})
			})

			ui.Show(func() bool {
				snap := snapReader.Get()
				return snap.data.Document.ready() && snap.kind == KindMarkdown && toolsReader.Get().frontmatter != ""
			}, func() { renderFilesFrontmatterTrigger(state, toolsReader) })
		})

		// Structural key excludes per-edit undo/redo/dirty/format/mode flags so
		// Row 2 action buttons stay mounted and retain focus across edits and toggles.
		readLoad := func() uint64 {
			_ = snapReader.Get()
			return state.loadGen
		}
		actionsSnap := ui.NewMemoFunc(func() *filesRow2ActionsSnap {
			locale := c.Locale()
			snap := snapReader.Get()
			doc := snap.data.Document
			if doc == nil {
				return &filesRow2ActionsSnap{locale: locale}
			}
			docReady := !doc.Loading && doc.Error == "" && !doc.TooLarge && snap.kind != KindBinary
			isMarkdown := docReady && snap.kind == KindMarkdown
			display := doc.display(snap.kind)
			showDualToggle := display.SupportsDualPreviewSource()
			compactSwitch := threadcore.IsFinitePositive(snap.panelWidth) && snap.panelWidth < filesCompactSwitchW
			return &filesRow2ActionsSnap{
				docPath:        doc.Path,
				locale:         locale,
				isMarkdown:     isMarkdown,
				showDualToggle: showDualToggle,
				compactSwitch:  compactSwitch,
				readOnly:       snap.readOnly,
				autoSaveActive: snap.autoSaveActive,
			}
		}, func(a, b *filesRow2ActionsSnap) bool {
			return a != nil && b != nil && *a == *b
		})

		ui.Row().Key("doc-actions").Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.SpaceHairline)).Children(func() {
			ui.DynamicOn(actionsSnap.Get, func(a *filesRow2ActionsSnap) {
				if a.docPath == "" {
					return
				}
				if a.isMarkdown {
					renderFilesMarkdownRow2Actions(state, prefs, a.docPath, a.locale, o, a.readOnly, a.autoSaveActive, a.compactSwitch, toolsReader, readLoad)
					return
				}

				preview := func() bool {
					_ = snapReader.Get()
					return state.reveal.preview(prefs)
				}
				editable := func() bool {
					snap := snapReader.Get()
					return !snap.readOnly && snap.data.Document.display(snap.kind).ShowsCodeEditor(state.reveal.preview(prefs))
				}
				showCodeSave := ui.NewMemo(func() bool {
					return o.OnSave != nil && !a.autoSaveActive && !a.readOnly && toolsReader.Get().dirty
				})

				ui.Show(editable, func() {
					undoLabel := i18n.TextFor(a.locale, "markdownEditorUndo", nil)
					undoTip := undoLabel + " (" + panelchrome.ShortcutHint("⌘Z", "Ctrl+Z") + ")"
					state.bindEditorAction(button.IconButton(undoLabel, icons.Undo2(), button.Style{
						Variant: button.Quiet,
						Size:    button.Compact,
					}).Disabled(func() bool { return !toolsReader.Get().undo }).Key("code-undo").KeepFocus().Tooltip(undoTip).
						KeyShortcuts(ui.Cmd, ui.KeyZ), func() {
						defer state.Refresh()
						if !state.Code.Run(editor.Undo) && state.Code.Buffer != nil {
							state.Code.Buffer.Undo()
						}
						state.focusCode = true
					})

					redoLabel := i18n.TextFor(a.locale, "markdownEditorRedo", nil)
					redoTip := redoLabel + " (" + panelchrome.ShortcutHint("⇧⌘Z", "Ctrl+Shift+Z") + ")"
					state.bindEditorAction(button.IconButton(redoLabel, icons.Redo2(), button.Style{
						Variant: button.Quiet,
						Size:    button.Compact,
					}).Disabled(func() bool { return !toolsReader.Get().redo }).Key("code-redo").KeepFocus().Tooltip(redoTip).
						KeyShortcuts(ui.Cmd|ui.Shift, ui.KeyZ), func() {
						defer state.Refresh()
						if !state.Code.Run(editor.Redo) && state.Code.Buffer != nil {
							state.Code.Buffer.Redo()
						}
						state.focusCode = true
					})

					ui.Show(func() bool { return showCodeSave.Get() || a.showDualToggle }, func() {
						renderFilesHeaderDivider("code-edit-divider")
					})
				})
				ui.Show(showCodeSave.Get, func() {
					onSave := o.OnSave
					saveLabel := i18n.TextFor(a.locale, "threadPanelFilesSave", nil)
					saveTip := saveLabel + " (" + panelchrome.ShortcutHint("⌘S", "Ctrl+S") + ")"
					state.bindEditorAction(button.IconButton(saveLabel, icons.Save(), button.Style{
						Variant: button.Primary,
						Size:    button.Compact,
					}).Key("save-file").KeepFocus().Tooltip(saveTip).
						KeyShortcuts(ui.Cmd, ui.KeyS), func() {
						if q := state.save.queue; q != nil {
							state.saveDocument(q.key, onSave)
							state.Refresh()
						}
					})
				})

				if a.showDualToggle {
					if a.compactSwitch {
						toggleLabel := func() string {
							if preview() {
								return i18n.TextFor(a.locale, "threadPanelFilesViewSource", nil)
							}
							return i18n.TextFor(a.locale, "threadPanelFilesViewPreview", nil)
						}
						state.bindEditorAction(button.Button(toggleLabel, button.Options{
							Icon: func() *ui.SVG {
								if preview() {
									return icons.Code()
								}
								return icons.Eye()
							},
							Style: button.Style{
								Variant:  button.Quiet,
								Size:     button.Compact,
								IconOnly: true,
								Selected: func() bool { return !preview() },
							},
						}).Key("preview-toggle").KeepFocus().Tooltip(toggleLabel), func() {
							defer state.Refresh()
							state.reveal.setPreview(prefs, o.OnPrefsChange, !state.reveal.preview(prefs))
						})
					} else {
						selection := ui.NewSignal("source")
						readers.WatchBool(preview, func(showing, _ bool) {
							if showing {
								selection.Set("preview")
							} else {
								selection.Set("source")
							}
						})
						mount.KeyedUint64(readLoad, func(uint64) {
							segmented.Segmented(selection, []segmented.SegmentOption{
								{ID: "preview", Label: i18n.TextFor(a.locale, "threadPanelFilesViewPreview", nil)},
								{ID: "source", Label: i18n.TextFor(a.locale, "markdownEditorModeSource", nil)},
							}, segmented.Options{
								Label: i18n.Live(c, "markdownEditorModeLabel"),
								Size:  button.Compact,
								OnChange: func(id string) {
									defer state.Refresh()
									state.reveal.setPreview(prefs, o.OnPrefsChange, id == "preview")
								},
							}).Key("preview-toggle").Style(s.NoShrink(true))
						})
					}
				}
			})
		})
	})
}

func renderFilesFrontmatterTrigger(state *State, tools ui.Reader[*editorTools]) {
	c := ui.Current()
	tokens := theme.TokensOf()
	trimmed := func() string { return strings.TrimSpace(tools.Get().frontmatter) }
	pillLabel := func() string {
		_ = c.Locale()
		lines := strings.Count(trimmed(), "\n") + 1
		return panelchrome.TextIn(c, "markdownEditorFrontmatterPill", map[string]any{"count": lines})
	}
	hintLabel := i18n.Live(c, "markdownEditorFrontmatterClickHint")

	sz := button.Compact.Height()
	btn := state.bindEditorAction(button.Button(pillLabel, button.Options{
		Style: button.Style{
			Variant: button.Quiet,
			Size:    button.Compact,
		},
		Content: func() {
			ui.Icon(icons.Braces()).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall)).AccessHidden(true)
		},
	}).Key("frontmatter-trigger").Style(s.Width(sz), s.Height(sz), s.Padding(0), s.NoShrink(true)).KeepFocus(), func() {
		defer state.Refresh()
		if readers.UntrackValue(func() markdowneditor.Mode { return state.Markdown.Mode() }) != markdowneditor.ModeSource {
			state.Markdown.SetMode(markdowneditor.ModeSource)
		}
	})

	hovercard.HoverCard(btn, hovercard.Options{
		Placement:   hovercard.BottomStart,
		Width:       280,
		MaxHeight:   240,
		Interactive: false,
	}, func() {
		ui.Column().Key("frontmatter-card").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight)).Children(func() {
			ui.Row().Key("frontmatter-card-header").Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
				ui.Icon(icons.Braces()).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), paintutil.MutedText(tokens), s.NoShrink(true)).AccessHidden(true)
				ui.Text(pillLabel).Style(panelchrome.PrimaryCaption(tokens), s.FontWeight(600), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
			})
			ui.Box().Key("frontmatter-card-body").Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Padding(theme.SpaceTight),
				s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.RestingSurface(tok.Surface.Inset) })),
				s.BorderWidth(theme.BorderWidthBase),
				paintutil.BorderHairline(tokens),
				paintutil.ControlRadius(tokens),
			).Children(func() {
				ui.Text(trimmed).Style(panelchrome.MonoFont(tokens), paintutil.MicroSize(tokens), paintutil.SecondaryText(tokens))
			})
			ui.Text(hintLabel).Style(panelchrome.MutedMicro(tokens), s.SingleLine(true))
		})
	})
}

func renderFilesMarkdownRow2Actions(
	state *State,
	prefs *Prefs,
	docPath, locale string,
	o Options,
	readOnly, autoSaveActive, compactMode bool,
	toolsReader ui.Reader[*editorTools],
	readLoad func() uint64,
) {
	c := ui.Current()
	isRich := func() bool { return toolsReader.Get().mode == markdowneditor.ModeRich }
	fmtVisible := func() bool {
		t := toolsReader.Get()
		return t.mode == markdowneditor.ModeRich && t.format
	}
	canUndo := func() bool { return !readOnly && toolsReader.Get().undo }
	canRedo := func() bool { return !readOnly && toolsReader.Get().redo }

	notifyMDChange := func() {
		state.save.begin()
		defer state.save.end()
		if state.composing() {
			return
		}
		if state.PreviewPath == docPath {
			state.PreviewPath = ""
		}
		dirty := state.syncMarkdownBaseline()
		state.save.edited()
		if prefs.AutoSave && o.OnSave != nil {
			state.scheduleAutoSave(prefs.AutoSave, docPath, KindMarkdown, dirty, readOnly)
		}
		if o.OnChange != nil || o.OnDraftChange != nil {
			o.reportEdit(&state.save, docPath, dirty, state.Markdown.Markdown(), nil)
		}
	}

	undoLabel := i18n.TextFor(locale, "markdownEditorUndo", nil)
	undoTip := undoLabel + " (" + panelchrome.ShortcutHint("⌘Z", "Ctrl+Z") + ")"
	state.bindEditorAction(button.IconButton(undoLabel, icons.Undo2(), button.Style{
		Variant: button.Quiet,
		Size:    button.Compact,
	}).Disabled(func() bool { return !canUndo() }).Key("md-undo").KeepFocus().Tooltip(undoTip).
		KeyShortcuts(ui.Cmd, ui.KeyZ), func() {
		defer state.Refresh()
		if !readOnly && ui.Untrack(func() bool { return state.Markdown.CanUndo() }) {
			state.Markdown.Undo()
			notifyMDChange()
		}
	})

	redoLabel := i18n.TextFor(locale, "markdownEditorRedo", nil)
	redoTip := redoLabel + " (" + panelchrome.ShortcutHint("⇧⌘Z", "Ctrl+Shift+Z") + ")"
	state.bindEditorAction(button.IconButton(redoLabel, icons.Redo2(), button.Style{
		Variant: button.Quiet,
		Size:    button.Compact,
	}).Disabled(func() bool { return !canRedo() }).Key("md-redo").KeepFocus().Tooltip(redoTip).
		KeyShortcuts(ui.Cmd|ui.Shift, ui.KeyZ), func() {
		defer state.Refresh()
		if !readOnly && ui.Untrack(func() bool { return state.Markdown.CanRedo() }) {
			state.Markdown.Redo()
			notifyMDChange()
		}
	})

	formatLabel := i18n.TextFor(locale, "markdownEditorFormatToggle", nil)
	formatTip := i18n.TextFor(locale, "markdownEditorFormatToggleTip", nil)
	state.bindEditorAction(button.IconButton(formatLabel, icons.Type(), button.Style{
		Variant:  button.Quiet,
		Size:     button.Compact,
		Selected: fmtVisible,
	}).Disabled(func() bool { return !isRich() }).Key("md-format-toggle").KeepFocus().Tooltip(formatTip).Expanded(fmtVisible), func() {
		defer state.Refresh()
		if readers.UntrackValue(func() markdowneditor.Mode { return state.Markdown.Mode() }) == markdowneditor.ModeRich {
			state.Markdown.SetFormattingOpen(!ui.Untrack(func() bool { return state.Markdown.FormattingOpen() }))
		}
	})

	renderFilesHeaderDivider("md-edit-divider")

	showSave := ui.NewMemo(func() bool {
		return o.OnSave != nil && !autoSaveActive && toolsReader.Get().dirty
	})
	ui.Show(showSave.Get, func() {
		onSave := o.OnSave
		saveLabel := i18n.TextFor(locale, "markdownEditorSave", nil)
		saveTip := saveLabel + " (" + panelchrome.ShortcutHint("⌘S", "Ctrl+S") + ")"
		state.bindEditorAction(button.IconButton(saveLabel, icons.Save(), button.Style{
			Variant: button.Primary,
			Size:    button.Compact,
		}).Key("md-save").KeepFocus().Tooltip(saveTip).
			KeyShortcuts(ui.Cmd, ui.KeyS), func() {
			defer state.Refresh()
			if !readOnly && !state.composing() && ui.Untrack(func() bool { return state.Markdown.Dirty() }) {
				state.saveDocument(state.mdSyncedKey, onSave)
			}
		})
	})

	if compactMode {
		isSource := func() bool { return toolsReader.Get().mode == markdowneditor.ModeSource }
		toSourceLabel := i18n.TextFor(locale, "markdownEditorSwitchToSource", nil)
		toRichLabel := i18n.TextFor(locale, "markdownEditorSwitchToRich", nil)
		modeLabel := func() string {
			if isSource() {
				return toRichLabel
			}
			return toSourceLabel
		}
		state.bindEditorAction(button.Button(modeLabel, button.Options{
			Icon: func() *ui.SVG {
				if isSource() {
					return icons.BookOpen()
				}
				return icons.CodeXml()
			},
			Style: button.Style{
				Variant:  button.Quiet,
				Size:     button.Compact,
				IconOnly: true,
				Selected: isSource,
			},
		}).Key("md-mode-switch").KeepFocus().Style(s.NoShrink(true)).Tooltip(modeLabel), func() {
			defer state.Refresh()
			cur := readers.UntrackValue(func() markdowneditor.Mode { return state.Markdown.Mode() })
			nextMode := markdowneditor.ModeSource
			if cur == markdowneditor.ModeSource {
				nextMode = markdowneditor.ModeRich
			}
			if nextMode != cur {
				state.Markdown.SetMode(nextMode)
				state.reveal.syncMarkdownMode(&state.Markdown)
			}
		})
		return
	}

	state.mdModeSel = string(toolsReader.Peek().mode)
	modeSig := state.updates.BindString(&state.mdModeSel)
	readers.WatchString(func() string { return string(toolsReader.Get().mode) }, func(next, _ string) {
		state.mdModeSel = next
		if modeSig.Peek() != next {
			modeSig.Set(next)
		}
	})
	mount.KeyedUint64(readLoad, func(uint64) {
		segmented.Segmented(modeSig, []segmented.SegmentOption{
			{ID: string(markdowneditor.ModeRich), Label: i18n.TextFor(locale, "markdownEditorModeRich", nil)},
			{ID: string(markdowneditor.ModeSource), Label: i18n.TextFor(locale, "markdownEditorModeSource", nil)},
		}, segmented.Options{
			Label: i18n.Live(c, "markdownEditorModeLabel"),
			Size:  button.Compact,
			OnChange: func(id string) {
				defer state.Refresh()
				next := markdowneditor.ModeRich
				if id == string(markdowneditor.ModeSource) {
					next = markdowneditor.ModeSource
				}
				if next != readers.UntrackValue(func() markdowneditor.Mode { return state.Markdown.Mode() }) {
					state.Markdown.SetMode(next)
					state.reveal.syncMarkdownMode(&state.Markdown)
				}
			},
		}).Key("md-mode-switch").Style(s.NoShrink(true))
	})
}

func compactHeaderDisplayPath(relPath string, maxWidth float32, measure func(string) float32) string {
	if relPath == "" || measure == nil || !threadcore.IsFinitePositive(maxWidth) {
		return relPath
	}
	if measure(relPath) <= maxWidth {
		return relPath
	}
	trimmed := strings.TrimRight(relPath, "/\\")
	if trimmed == "" {
		return compactHeaderFileName(relPath, maxWidth, measure)
	}
	lastSep := strings.LastIndexAny(trimmed, "/\\")
	if lastSep < 0 {
		return compactHeaderFileName(trimmed, maxWidth, measure)
	}
	sep := trimmed[lastSep : lastSep+1]
	dir := trimmed[:lastSep]
	base := trimmed[lastSep+1:]
	if base == "" {
		return compactHeaderFileName(trimmed, maxWidth, measure)
	}
	best := "…" + sep + base
	if measure(best) <= maxWidth {
		pos := len(dir)
		for pos > 0 {
			prev := strings.LastIndexAny(dir[:pos], "/\\")
			if prev < 0 {
				break
			}
			seg := dir[prev+1:]
			if seg != "" && seg != dir && seg[0] != '/' && seg[0] != '\\' {
				candidate := "…" + sep + seg + sep + base
				if measure(candidate) <= maxWidth {
					best = candidate
				} else {
					break
				}
			}
			pos = prev
		}
		return best
	}
	if measure(base) <= maxWidth {
		return base
	}
	return compactHeaderFileName(base, maxWidth, measure)
}

func headerGraphemeOffsets(value string) []int {
	if value == "" {
		return []int{0}
	}
	var seg segmenter.Segmenter
	_ = seg.InitWithString(value)
	it := seg.GraphemeIterator()
	offsets := make([]int, 0, len(value)+1)
	for it.Next() {
		offsets = append(offsets, it.Grapheme().OffsetInBytes)
	}
	return append(offsets, len(value))
}

func compactHeaderFileName(name string, maxWidth float32, measure func(string) float32) string {
	if name == "" || measure(name) <= maxWidth {
		return name
	}
	if measure("…") > maxWidth {
		return "…"
	}
	dot := strings.LastIndexByte(name, '.')
	if dot > 0 && dot < len(name)-1 {
		stem, ext := name[:dot], name[dot:]
		if measure("…"+ext) <= maxWidth {
			offsets := headerGraphemeOffsets(stem)
			n := len(offsets) - 1
			maxPrefix := sort.Search(n+1, func(k int) bool {
				return measure(stem[:offsets[k]]+"…"+ext) > maxWidth
			}) - 1
			if maxPrefix <= 0 {
				return "…" + ext
			}
			if maxPrefix >= 4 {
				prefix := (maxPrefix*3 + 2) / 5
				maxSuffix := sort.Search(n-prefix+1, func(k int) bool {
					return measure(stem[:offsets[prefix]]+"…"+stem[offsets[n-k]:]+ext) > maxWidth
				}) - 1
				if maxSuffix > 0 {
					bestPrefix := prefix
					for bestPrefix+maxSuffix < n && measure(stem[:offsets[bestPrefix+1]]+"…"+stem[offsets[n-maxSuffix]:]+ext) <= maxWidth {
						bestPrefix++
					}
					return stem[:offsets[bestPrefix]] + "…" + stem[offsets[n-maxSuffix]:] + ext
				}
			}
			return stem[:offsets[maxPrefix]] + "…" + ext
		}
	}
	offsets := headerGraphemeOffsets(name)
	n := len(offsets) - 1
	maxSuffix := sort.Search(n+1, func(k int) bool {
		return measure("…"+name[offsets[n-k]:]) > maxWidth
	}) - 1
	if maxSuffix <= 0 {
		return "…"
	}
	suffix := max(1, (maxSuffix+1)/2)
	maxPrefix := sort.Search(n-suffix+1, func(k int) bool {
		return measure(name[:offsets[k]]+"…"+name[offsets[n-suffix]:]) > maxWidth
	}) - 1
	if maxPrefix <= 0 {
		return "…" + name[offsets[n-maxSuffix]:]
	}
	for maxPrefix+suffix < n && measure(name[:offsets[maxPrefix]]+"…"+name[offsets[n-suffix-1]:]) <= maxWidth {
		suffix++
	}
	return name[:offsets[maxPrefix]] + "…" + name[offsets[n-suffix]:]
}
