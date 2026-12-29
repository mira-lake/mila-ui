package filepanel

import (
	"cmp"
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderFileViewMarkdown(
	state *ViewState,
	prefs *Prefs,
	docSig *ui.Signal[*Document],
	doc *Document,
	o ViewOptions,
	readRO func() bool,
	readCanSave func() bool,
	readAutoSaveActive func() bool,
) ui.Element {
	if doc == nil {
		return ui.Box()
	}
	c := ui.Current()
	tokens := theme.TokensOf()
	docPath := doc.Path
	name, dir := pathcore.SplitDisplayPath(docPath)
	if name == "" {
		name = docPath
	}

	initialRevision := doc.Revision
	currentKey := func() docSyncKey {
		rev := initialRevision
		if cur := panelchrome.PeekPtr(docSig); cur != nil && cur.Path == docPath {
			rev = cur.Revision
		}
		return docSyncKey{path: docPath, revision: rev, kind: KindMarkdown}
	}

	var saveMD func(string)
	if o.OnSave != nil {
		saveMD = func(string) {
			if ui.Untrack(readCanSave) {
				state.saveDocument(&o, currentKey())
			}
		}
	}

	root := ui.Column().Key("file-view").Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0), style.Overflow(style.Clip))
	fullH := observeFileViewHeight(state, root, false)
	root.Children(func() {
		changed := func(md string, edited bool) {
			state.save.begin()
			defer state.save.end()
			state.reveal.syncHighlightBuffer()
			key := currentKey()
			// A native edit can finish in the same batch that disables input.
			ro := ui.Untrack(readRO)
			if state.inputPending() || !state.ownsDocument(&o, key) {
				return
			}
			edited = edited && (!ro || state.Markdown.Mode() == markdowneditor.ModeRich)
			if edited {
				state.save.edited()
			}
			dirty := syncMarkdownBaseline(&state.Markdown)
			if !ro && o.OnSave != nil && prefs.AutoSave {
				state.updateAutoSave(key, dirty, edited)
			}
			state.save.settle(state.save.queue, nil, nil)
			if edited && o.OnChange != nil {
				state.save.change(state.save.queue, o.OnChange, md)
			}
		}
		handle := markdowneditor.MarkdownEditor(&state.Markdown, markdowneditor.Options{
			Label:             prop.Str(docPath),
			Frameless:         true,
			HideStatus:        true,
			Height:            ui.Untrack(fullH),
			ReadOnly:          readRO,
			CodeStyle:         o.CodeStyle,
			ColorMode:         o.ColorMode,
			HideSaveWhenClean: true,
			OnLink:            markdownLink(o.OnLink),
			AutoSave:          readAutoSaveActive,
			Leading: func() {
				idRow := ui.Row().Key("file-view-md-leading").Style(style.Shrink(1), style.MinWidth(0), style.Align(style.Center), style.Gap(theme.SpaceMicro)).Tooltip(docPath)
				idRow.Children(func() {
					icons.DrawFileType(docPath, theme.IconSmall, theme.Tint{})
					ui.Text(name).Style(paintutil.CaptionSize(tokens), paintutil.PrimaryText(tokens), style.FontWeight(600), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0), style.Shrink(1))
					if dir != "" {
						ui.Text(dir).Style(paintutil.MutedCaption(tokens), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0), style.Shrink(2))
					}
					ui.Show(func() bool { return !readRO() && state.Markdown.Dirty() && !readAutoSaveActive() }, func() {
						badge.Badge(badge.Options{
							Dot:   true,
							Tone:  func() badge.Tone { return badge.Warning },
							Label: i18n.Live(c, "threadPanelFilesUnsaved"),
						}).Key("dirty").Style(style.Width(6), style.Height(6))
					})
				})
				attachFileViewPathContextMenu(idRow, state, o.RootPath, docPath, o.OnCopyPath)
			},
			TrailingActions: func() {
				divider.Divider(divider.Options{
					Orientation: ui.Vertical,
					Hairline:    true,
					Length:      16,
					Decorative:  true,
				}).Key("file-view-md-options-divider").Style(style.Margin(0, theme.SpaceHairline))
				renderFileViewOptionsMenu(state, prefs, o.OnPrefsChange, readCanSave)
			},
			OnChange: func(md string) {
				if !state.sourceConfirmed(&state.Markdown) {
					changed(md, true)
				}
			},
			OnSave: saveMD,
		}).Key("file-view-md").Style(style.Width(style.Fill), style.MinWidth(0), style.Height(fullH))
		state.watchRichComposition(&state.Markdown, handle, &state.save, changed)
		state.watchComposition(state.Markdown.SourceState(), handle, func() {
			if o.RetainOnUnmount {
				state.preComposeMDSource = captureCodePosition(state.Markdown.SourceState(), retainedCodePosition{})
			}
			state.pauseAutoSave()
		}, func(edited bool) {
			state.preComposeMDSource = retainedCodePosition{}
			changed(readers.UntrackValue(func() string { return state.Markdown.Markdown() }), edited)
			if state.reveal.needsSync(panelchrome.PeekPtr(docSig)) {
				state.Refresh()
			}
		})
		var (
			liveRich        retainedRichPosition
			alignRich       *retainedRichPosition
			alignGen        uint64
			alignVer        uint64
			alignTries      int
			sampleQueued    bool
			richMode        bool
			sampleNeeded    bool
			lastBounds      ui.Rect
			lastCaret       ui.Rect
			lastVersion     uint64
			sourceUserMoved bool
		)
		alive := true
		ui.OnCleanup(func() { alive = false })
		sampleRich := func() {
			sampleQueued = false
			if !alive || !o.RetainOnUnmount || state.draft.kind != KindMarkdown {
				return
			}
			var mode markdowneditor.Mode
			var doc *richtext.Document
			readers.Untrack(func() {
				mode = state.Markdown.Mode()
				if mode == markdowneditor.ModeRich {
					doc = state.Markdown.Document()
				}
			})
			if mode != markdowneditor.ModeRich || doc == nil {
				return
			}
			boxes := readers.UntrackValue(doc.VisibleParagraphs)
			if len(boxes) == 0 {
				return
			}
			if alignRich != nil {
				if state.restoreGen != alignGen || alignRich.doc != doc || readers.UntrackValue(doc.Version) != alignVer {
					alignRich = nil
				} else {
					for _, box := range boxes {
						if box.Index == alignRich.paraIndex {
							targetTop := alignRich.paraTop
							if savedOff := -targetTop; savedOff > 0 {
								minRowH := max(28.0, float64(tokens.Peek().Typography.Body)*1.9)
								targetTop = -float32(clampIntraBlockOffset(float64(savedOff), float64(box.Height), minRowH))
							}
							if delta := box.Top - targetTop; math.Abs(float64(delta)) > 0.5 {
								readers.Untrack(func() { doc.ScrollBy(delta) })
							}
							liveRich = retainedRichPosition{
								doc:       doc,
								paraIndex: box.Index,
								paraTop:   targetTop,
								pending:   true,
							}
							alignRich = nil
							return
						}
					}
					alignTries++
					if alignTries >= 8 {
						alignRich = nil
					}
					return
				}
			}
			liveRich = retainedRichPosition{
				doc:       doc,
				paraIndex: boxes[0].Index,
				paraTop:   boxes[0].Top,
				pending:   true,
			}
		}
		if o.RetainOnUnmount {
			root.DrawOver(func(_ *ui.Painter, bounds ui.Rect) {
				if !richMode || sampleQueued {
					return
				}
				// Programmatic scrolls need not send input events. A visible
				// caret at the same position lets us skip the paragraph scan.
				if liveRich.pending && alignRich == nil && !sampleNeeded && bounds == lastBounds {
					caret, visible := liveRich.doc.CaretRect()
					version := readers.UntrackValue(liveRich.doc.Version)
					if visible && caret == lastCaret && version == lastVersion {
						return
					}
					lastCaret, lastVersion = caret, version
				}
				sampleNeeded = false
				lastBounds = bounds
				sampleQueued = true
				c.Post(sampleRich)
			})
			root.OnScroll(func(ui.ScrollEvent) bool {
				alignRich = nil
				sampleNeeded = true
				sourceUserMoved = true
				return false
			})
			mount.ObserveInput(root, func(ev ui.InputEvent) {
				if ev.Kind == ui.InputPointerDown || ev.Kind == ui.InputKeyDown {
					alignRich = nil
					sampleNeeded = true
					sourceUserMoved = true
				}
			})
		}
		readers.WatchString(func() string { return string(state.Markdown.Mode()) }, func(mode, _ string) {
			richMode = mode == string(markdowneditor.ModeRich)
			state.reveal.syncMarkdownMode(&state.Markdown)
			if mode == string(markdowneditor.ModeSource) {
				alignRich = nil
				liveRich = retainedRichPosition{}
				sourceUserMoved = false
				state.restoreCodePosition(state.Markdown.SourceState(), &state.retainedMDSource, handle, &sourceUserMoved)
				return
			}
			state.preComposeMDSource = retainedCodePosition{}
			saved, gen, ver := state.restoreRichPosition()
			if saved.pending {
				savedCopy := saved
				alignRich = &savedCopy
				alignGen = gen
				alignVer = ver
				alignTries = 0
				liveRich = saved
			}
			ui.OnCleanup(func() {
				if o.RetainOnUnmount {
					state.commitRichPosition(liveRich)
				}
			})
		})
	})
	return root
}

func renderFileViewStandard(
	state *ViewState,
	prefs *Prefs,
	docSig *ui.Signal[*Document],
	doc *Document,
	o ViewOptions,
	branch fileViewBranchKey,
	readRO func() bool,
	readCanSave func() bool,
	readAutoSaveActive func() bool,
	prefsRevSig *ui.Signal[uint64],
) ui.Element {
	if doc == nil {
		return ui.Box()
	}
	c := ui.Current()
	tokens := theme.TokensOf()
	docPath := doc.Path
	kind := branch.kind
	name, dir := pathcore.SplitDisplayPath(docPath)
	if name == "" {
		name = docPath
	}
	showsPreview := branch.showsPreview
	showCode := branch.showCode

	initialRevision := doc.Revision
	currentKey := func() docSyncKey {
		rev := initialRevision
		if cur := panelchrome.PeekPtr(docSig); cur != nil && cur.Path == docPath {
			rev = cur.Revision
		}
		return docSyncKey{path: docPath, revision: rev, kind: kind}
	}

	var saveCode func()
	if (showCode || showsPreview) && o.OnSave != nil {
		saveCode = func() {
			if ui.Untrack(readCanSave) {
				state.saveDocument(&o, currentKey())
			}
		}
	}

	editableCode := func() bool { return showCode && !readRO() }
	codeVer := func() uint64 {
		state.updates.Changes()
		if !showCode {
			return 0
		}
		return state.Code.Version()
	}
	dirtyState := ui.NewMemo(func() bool {
		codeVer()
		return !readRO() && state.Code.Buffer != nil && state.Code.Buffer.Modified()
	})
	canUndoState := ui.NewMemo(func() bool {
		codeVer()
		return editableCode() && state.Code.Buffer != nil && state.Code.Buffer.CanUndo()
	})
	canRedoState := ui.NewMemo(func() bool {
		codeVer()
		return editableCode() && state.Code.Buffer != nil && state.Code.Buffer.CanRedo()
	})

	return ui.Column().Key("file-view").Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).Children(func() {
		ui.Row().Key("file-view-bar").Style(
			style.Width(style.Fill),
			style.Height(panelchrome.SubHeaderHeight),
			style.NoShrink(true),
			style.MinWidth(0),
			style.Padding(0, theme.SpaceTight),
			style.Gap(theme.SpaceMicro),
			style.Align(style.Center),
			paintutil.SurfaceSubtle(tokens),
			panelchrome.SeamBorderColor(tokens),
			style.BorderWidth(0, 0, theme.BorderWidthBase, 0),
		).Children(func() {
			idRow := ui.Row().Key("file-view-identity").Style(style.Shrink(1), style.MinWidth(0), style.Align(style.Center), style.Gap(theme.SpaceMicro)).Tooltip(docPath)
			idRow.Children(func() {
				icons.DrawFileType(docPath, theme.IconSmall, theme.Tint{})
				ui.Text(name).Style(paintutil.CaptionSize(tokens), paintutil.PrimaryText(tokens), style.FontWeight(600), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0), style.Shrink(1))
				if dir != "" {
					ui.Text(dir).Style(paintutil.MutedCaption(tokens), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0), style.Shrink(2))
				}
				ui.Show(func() bool { return dirtyState.Get() && !readAutoSaveActive() }, func() {
					badge.Badge(badge.Options{
						Dot:   true,
						Tone:  func() badge.Tone { return badge.Warning },
						Label: i18n.Live(c, "threadPanelFilesUnsaved"),
					}).Key("dirty").Style(style.Width(6), style.Height(6))
				})
			})
			attachFileViewPathContextMenu(idRow, state, o.RootPath, docPath, o.OnCopyPath)

			ui.Box().Style(style.Grow(1), style.MinWidth(0)).AccessHidden(true)

			ui.Show(editableCode, func() {
				undoLabel := i18n.Live(c, "markdownEditorUndo")
				undoTip := func() string { return undoLabel() + " (" + panelchrome.ShortcutHint("⌘Z", "Ctrl+Z") + ")" }
				panelchrome.BindClick(button.IconButton(undoLabel, icons.Undo2(), button.Style{
					Variant: button.Quiet,
					Size:    button.Compact,
				}).Disabled(func() bool { return !canUndoState.Get() }).Key("code-undo").KeepFocus().Tooltip(undoTip).
					KeyShortcuts(ui.Cmd, ui.KeyZ), func() {
					defer state.Refresh()
					if !state.Code.Run(editor.Undo) && state.Code.Buffer != nil {
						state.Code.Buffer.Undo()
					}
				})
				redoLabel := i18n.Live(c, "markdownEditorRedo")
				redoTip := func() string { return redoLabel() + " (" + panelchrome.ShortcutHint("⇧⌘Z", "Ctrl+Shift+Z") + ")" }
				panelchrome.BindClick(button.IconButton(redoLabel, icons.Redo2(), button.Style{
					Variant: button.Quiet,
					Size:    button.Compact,
				}).Disabled(func() bool { return !canRedoState.Get() }).Key("code-redo").KeepFocus().Tooltip(redoTip).
					KeyShortcuts(ui.Cmd|ui.Shift, ui.KeyZ), func() {
					defer state.Refresh()
					if !state.Code.Run(editor.Redo) && state.Code.Buffer != nil {
						state.Code.Buffer.Redo()
					}
				})
				divider.Divider(divider.Options{
					Orientation: ui.Vertical,
					Hairline:    true,
					Length:      16,
					Decorative:  true,
				}).Key("code-divider").Style(style.Margin(0, theme.SpaceHairline))
			})

			if saveCode != nil {
				ui.Show(func() bool { return readCanSave() && !readAutoSaveActive() && dirtyState.Get() }, func() {
					saveLabel := i18n.Live(c, "threadPanelFilesSave")
					saveTip := func() string { return saveLabel() + " (" + panelchrome.ShortcutHint("⌘S", "Ctrl+S") + ")" }
					panelchrome.BindClick(button.IconButton(saveLabel, icons.Save(), button.Style{
						Variant: button.Primary,
						Size:    button.Compact,
					}).Key("save-code").KeepFocus().Tooltip(saveTip).
						KeyShortcuts(ui.Cmd, ui.KeyS), saveCode)
				})
			}

			// A source edit can invalidate a preview without replacing the editor.
			if kind == KindImage || kind == KindHTML {
				ui.Show(func() bool {
					cur := panelchrome.ReadPtr(docSig)
					return cur.hasSource() && o.canPreview(cur, kind)
				}, func() {
					previewMode := func() bool {
						state.updates.Changes()
						return state.reveal.preview(prefs)
					}
					lbl := func() string {
						if !previewMode() {
							return panelchrome.TextIn(c, "threadPanelFilesViewPreview", nil)
						}
						return panelchrome.TextIn(c, "threadPanelFilesViewSource", nil)
					}
					panelchrome.BindClick(button.Button(lbl, button.Options{
						Style: button.Style{
							Variant:  button.Quiet,
							Size:     button.Compact,
							IconOnly: true,
							Selected: func() bool { return !previewMode() },
						},
						Icon: func() *ui.SVG {
							if !previewMode() {
								return icons.Eye()
							}
							return icons.Code()
						},
					}).Key("toggle-preview").KeepFocus().Tooltip(lbl), func() {
						defer state.Refresh()
						state.reveal.setPreview(prefs, o.OnPrefsChange, !state.reveal.preview(prefs))
					})
				})
			}

			if showCode {
				renderFileViewOptionsMenu(state, prefs, o.OnPrefsChange, readCanSave)
			}
		})

		body := ui.Column().Key("file-view-body").Style(style.Width(style.Fill), style.Grow(1), style.MinWidth(0), style.MinHeight(0), style.Overflow(style.Clip))
		var bodyH func() float32
		if showCode {
			bodyH = observeFileViewHeight(state, body, true)
		}
		body.Children(func() {
			switch {
			case kind == KindBinary:
				ui.Column().Key("file-view-bin").Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center), style.Padding(theme.SpaceSection), style.Gap(theme.SpaceMicro)).Children(func() {
					ui.Icon(icons.Binary()).Style(style.Width(theme.IconDefault), style.Height(theme.IconDefault), paintutil.MutedText(tokens)).AccessHidden(true)
					ui.Text(i18n.Live(c, "threadPanelFilesBinaryTitle")).Style(paintutil.PrimaryBody(tokens), style.FontWeight(600))
					if doc.SizeLabel != "" {
						ui.Text(doc.SizeLabel).Style(paintutil.MutedCaption(tokens), style.FontFeatures("tnum"))
					}
				})
			case showsPreview && kind == KindImage:
				// A size notification arrives after layout. Keep the laid-out
				// thumbnail mounted so the first click has a live target.
				pane, window := body.Size(), c.Size()
				size := ui.NewMemoFunc(func() *ui.Size {
					v := pane.Get()
					if !threadcore.IsFinitePositive(v.Width) || !threadcore.IsFinitePositive(v.Height) {
						v = window.Get()
						v.Height -= 72 + panelchrome.SubHeaderHeight
					}
					v.Height = max(panelchrome.MinBodyHeight, v.Height)
					return &v
				}, func(a, b *ui.Size) bool { return *a == *b })
				src := o.OriginSource
				if src == "" {
					src = DefaultViewSource
				}
				itemID := o.OriginItem
				if itemID == "" {
					itemID = docPath
				}
				ui.ScrollView().Key("img-scroll").TrackScroll(panelchrome.ScrollState(&state.Scroll)).Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).Children(func() {
					ui.Column().Key("img-stage").Style(style.Width(style.Fill), style.MinHeight(func() float32 { return size.Get().Height }), style.Align(style.Center), style.Justify(style.Center), style.Padding(theme.SpaceSection), style.Gap(theme.SpaceTight)).Children(func() {
						ui.DynamicOn(func() uint64 {
							v := size.Get()
							w := min(640, max(200, v.Width-2*theme.SpaceSection))
							h := min(460, max(160, v.Height-112))
							return (uint64(math.Float32bits(w)) << 32) | uint64(math.Float32bits(h))
						}, func(bits uint64) {
							w := math.Float32frombits(uint32(bits >> 32))
							h := math.Float32frombits(uint32(bits))
							imageviewer.Thumbnail(&state.ImageViewer, imageviewer.Item{
								Origin:   imageviewer.Origin{Source: src, Item: itemID},
								Image:    doc.Image,
								Title:    name,
								Caption:  doc.ImageCaption,
								Metadata: doc.ImageMetadata,
							}, imageviewer.ThumbnailOptions{
								Width:  w,
								Height: h,
								Fit:    ui.Contain,
							}).Key("img-thumb")
						})
						if doc.ImageCaption != "" {
							ui.Text(doc.ImageCaption).Style(paintutil.SecondaryCaption(tokens))
						}
					})
				})
				imageviewer.Viewer(&state.ImageViewer, imageviewer.Options{}).Key("img-viewer")
			case showsPreview && kind == KindHTML:
				o.RenderHTML(*doc)
			case showCode:
				// The native editor reads the locale while mounting its commands; defer
				// locale remounts during active IME composition and rebind watchCode per mount.
				appliedLocale := state.deferredLocale(c)
				mount.KeyedString(appliedLocale.Get, func(_ string) {
					renderFileViewCodeEditor(state, docSig, docPath, o, currentKey, bodyH, readRO, prefs, saveCode, prefsRevSig)
				})
			case kind == KindImage:
				renderFilesNoticeCard(icons.Image(),
					i18n.Live(c, "threadPanelFilesImageUnavailable"),
					prop.Str(threadcore.JoinMiddleDot(name, threadcore.JoinMiddleDot(doc.ImageMetadata, doc.SizeLabel))),
					nil, "", nil, nil, nil)
			default:
				renderFilesNoticeCard(icons.Globe(),
					i18n.Live(c, "threadPanelFilesHTMLNoticeTitle"),
					prop.Str(threadcore.JoinMiddleDot(name, doc.SizeLabel)),
					i18n.Live(c, "threadPanelFilesHTMLNoticeDetail"),
					"", nil, nil, nil)
			}
		})
	})
}

func renderFileViewCodeEditor(
	state *ViewState,
	docSig *ui.Signal[*Document],
	docPath string,
	o ViewOptions,
	currentKey func() docSyncKey,
	bodyH func() float32,
	readRO func() bool,
	prefs *Prefs,
	saveCode func(),
	prefsRevSig *ui.Signal[uint64],
) {
	userMoved := false
	wrap := ui.Box().Style(style.Width(style.Fill), style.Height(bodyH))
	wrap.OnScroll(func(ui.ScrollEvent) bool {
		userMoved = true
		return false
	})
	mount.ObserveInput(wrap, func(ev ui.InputEvent) {
		if ev.Kind == ui.InputPointerDown || ev.Kind == ui.InputKeyDown {
			userMoved = true
		}
	})
	var codeEl ui.Element
	wrap.Children(func() {
		codeEl = codeeditor.CodeEditor(&state.Code, codeeditor.Options{
			Label:      prop.Str(docPath),
			Frameless:  true,
			HideHeader: true,
			HideStatus: true,
			Height:     ui.Untrack(bodyH),
			ReadOnly:   readRO,
			Style:      o.CodeStyle,
			ColorMode:  o.ColorMode,
			OnSave:     saveCode,
			Revision:   prefsRevSig.Get,
		}).Key("file-view-code").Style(style.Height(bodyH)).Ref(&state.codeHandle)
	})
	ui.OnCleanup(func() {
		if state.codeHandle == codeEl {
			state.codeHandle = ui.Element{}
		}
	})
	state.restoreCodePosition(&state.Code, &state.retainedCode, codeEl, &userMoved)

	state.watchCode(&state.Code, codeEl, readRO, func() {
		if o.RetainOnUnmount {
			state.preComposeCode = captureCodePosition(&state.Code, retainedCodePosition{})
		}
		state.pauseAutoSave()
	}, func(buf *editor.Buffer, edited bool) {
		state.save.begin()
		defer state.save.end()
		state.preComposeCode = retainedCodePosition{}
		state.reveal.syncHighlightBuffer()
		key := currentKey()
		ro := ui.Untrack(readRO)
		if !state.composing() && state.ownsDocument(&o, key) {
			edited = edited && !ro
			if edited {
				state.save.edited()
			}
			if !ro && o.OnSave != nil && prefs.AutoSave {
				state.updateAutoSave(key, buf.Modified(), edited)
			}
			state.save.settle(state.save.queue, nil, nil)
			if edited && o.OnChange != nil {
				state.save.change(state.save.queue, o.OnChange, snapshotText(buf.Snapshot()))
			}
		}
		if state.reveal.needsSync(panelchrome.PeekPtr(docSig)) {
			state.Refresh()
		}
	})
}

func renderFileViewOptionsMenu(state *ViewState, prefs *Prefs, onPrefsChange func(Prefs), showAutoSave func() bool) {
	c := ui.Current()
	lbl := i18n.Live(c, "threadPanelFilesOptions")
	menu.DropdownMenu(state.updates.BindBool(&state.optionsMenuOpen), func() []menu.MenuGroup {
		state.updates.Changes()
		return buildFilesEditorOptionGroups(c, &prefs.AutoSave, &prefs.Editor, showAutoSave())
	}, menu.Options{
		Label:     lbl,
		Placement: menu.BelowEnd,
		MaxHeight: 480,
		Trigger: button.Options{
			Icon: icons.Ellipsis,
			Style: button.Style{
				Variant:  button.Quiet,
				Size:     button.Compact,
				IconOnly: true,
			},
		},
		OnAction: func(id string) {
			defer state.Refresh()
			if handleFilesEditorOptionAction(id, &prefs.AutoSave, &prefs.Editor, func() { state.cancelAutoSave() }, func() {
				state.applyEditorPrefs(prefs)
			}) {
				notifyPrefsChange(onPrefsChange, prefs)
			}
		},
	}).Key("file-view-options").Tooltip(lbl)
}

func attachFileViewPathContextMenu(target ui.Element, state *ViewState, rootPath prop.Text, docPath string, onCopy func(string)) {
	if docPath == "" {
		return
	}
	c := ui.Current()
	menu.ContextMenu(target, state.updates.BindBool(&state.pathMenuOpen), func() []menu.MenuGroup {
		return []menu.MenuGroup{
			{ID: "copy", Items: []menu.Entry{panelchrome.CopyPathMenuEntry(c, docPath, false)}},
		}
	}, menu.ContextMenuOptions{
		Title: prop.Str(pathcore.LiteralBase(docPath)),
		Label: panelchrome.TextLive("threadPanelCopy", nil),
		OnAction: func(id string) {
			panelchrome.HandleCopyPathAction(id, readers.PeekText(rootPath), docPath, onCopy)
		},
	})
}

func (state *ViewState) moveRoot(rootPath string) {
	state.documentRoot = rootPath
	state.save.clearEffects()
	state.save.cancelAutoSave()
	// The old directory cannot confirm the new one, but the same
	// logical document still owns its write slot until completion.
	if q := state.save.queue; q != nil {
		q.waitingExplicit = false
		if f := q.flight; f != nil {
			f.moved = true
			f.queued = noSave
			state.save.publish(q, f.latest, q.unsettled())
			f.latest = nil
		} else if !state.inputPending() {
			q.retainDraft(nil)
		}
		if q.paused() || q.autoStopped {
			state.editorChanged()
		}
	}
	state.optionsMenuOpen, state.pathMenuOpen = false, false
	if state.previewKey.active {
		state.ImageViewer.Dismiss()
		state.previewKey = fileViewPreviewKey{}
	}
}

func prepareFileView(state *ViewState, doc *Document, o ViewOptions) {
	state.save.begin()
	defer state.save.end()
	ready := doc.ready()
	kind := resolveDocumentKind(doc)
	rootPath := readers.PeekText(o.RootPath)
	rootChanged := state.documentRoot != rootPath
	scopeChanged := state.scopeKey != o.ScopeKey || o.ScopeKey == "" && rootChanged
	if state.draft.kind != KindAuto && (scopeChanged ||
		doc != nil && state.draft.path != doc.Path || ready && state.draft.kind != kind) {
		state.Reset()
	} else if rootChanged || scopeChanged {
		state.moveRoot(rootPath)
	}
	state.documentRoot = rootPath
	state.scopeKey = o.ScopeKey
	preserveDraft := ready && ui.Untrack(func() bool { return state.HasUnsavedChanges() })
	state.save.reconcile(doc, &state.draft, preserveDraft, saveEditor{code: &state.Code, md: &state.Markdown, edits: &state.fileEdits})
	state.reveal.syncDocument(cmp.Or(o.ScopeKey, rootPath), doc, &state.Markdown)
	if !ready {
		state.optionsMenuOpen, state.pathMenuOpen = false, false
		state.waitForDocument()
		state.leaveEditor(state.save.queue, state.codeHandle, &state.Markdown)
		if state.previewKey.active {
			state.ImageViewer.Dismiss()
			state.previewKey = fileViewPreviewKey{}
		}
		return
	}
	prefs := o.Prefs
	if prefs == nil {
		prefs = &state.fallbackPrefs
	}

	// Reconciliation tracks the host revision separately from the draft base.
	// Keep the same dirty buffer even when the host rolls its revision back.
	key := docSyncKey{path: doc.Path, revision: doc.Revision, kind: kind}
	reload := state.draft != key && (state.draft.kind == KindAuto || !preserveDraft)
	if kind == KindMarkdown {
		if state.previewKey.active {
			state.ImageViewer.Dismiss()
			state.previewKey = fileViewPreviewKey{}
		}
		if reload {
			state.retainedMDSource = retainedCodePosition{}
			state.retainedRich = retainedRichPosition{}
			state.restoreGen++
			doc.loadMarkdown(&state.Markdown)
			state.draft = key
			state.editorChanged()
			state.cancelAutoSave()
		}
		state.applyEditorPrefs(prefs)
		if !state.inputPending() && state.reveal.apply(doc, kind, &state.Code, &state.Markdown, prefs, o.ColorMode) {
			state.clearRetainedPositions()
		}
		return
	}
	if state.reveal.pending(doc) && o.canPreview(doc, kind) && !state.inputPending() {
		buf := state.Code.Buffer
		if reload {
			buf = nil
		}
		state.reveal.prepareSource(doc, buf, prefs)
	}
	preview, showCode := o.displayMode(doc, kind, state.reveal.preview(prefs))
	if preview {
		var htmlDoc *Document

		if kind == KindHTML {
			htmlDoc = doc

		}
		nextPreview := fileViewPreviewKey{
			active:    true,
			root:      rootPath,
			path:      doc.Path,
			revision:  doc.Revision,
			kind:      kind,
			image:     doc.Image,
			caption:   doc.ImageCaption,
			metadata:  doc.ImageMetadata,
			sizeLabel: doc.SizeLabel,

			htmlDoc:      htmlDoc,
			originSource: o.OriginSource,
			originItem:   o.OriginItem,
		}
		if state.previewKey != nextPreview {
			if state.previewKey.active && state.previewKey.kind == KindImage {
				state.ImageViewer.Dismiss()
			}
			state.previewKey = nextPreview
			state.previewGen++
		}
	} else if state.previewKey.active {
		if state.previewKey.kind == KindImage {
			state.ImageViewer.Dismiss()
		}
		state.previewKey = fileViewPreviewKey{}
	}
	if !showCode {
		state.reveal.clearHighlight()
		state.leaveEditor(state.save.queue, state.codeHandle, &state.Markdown)
		if !doc.display(kind).SupportsDualPreviewSource() || !doc.hasDraft() {
			if reload && state.Code.Buffer != nil {
				state.Code.Buffer = nil
				state.resetCodeBuffer(nil)
				state.clearRetainedPositions()
				state.editorChanged()
			}
			return
		}
	}
	if state.Code.Buffer == nil || reload {
		state.retainedCode = retainedCodePosition{}
		state.restoreGen++
		state.leaveEditor(state.save.queue, state.codeHandle, &state.Markdown)
		state.Code.Buffer = doc.newCodeBuffer(state.save.queue)
		state.draft = key
		state.editorChanged()
		state.cancelAutoSave()
	}
	if !showCode {
		return
	}
	state.ensureCodeBuffer(state.Code.Buffer)
	doc.syncLanguage(&state.Code)
	state.applyEditorPrefs(prefs)
	if !state.inputPending() && state.reveal.apply(doc, kind, &state.Code, &state.Markdown, prefs, o.ColorMode) {
		state.clearRetainedPositions()
	}
}
