package filepanel

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderFilesViewerPane(
	state *State,
	prefs *Prefs,
	snapReader ui.Reader[*filesViewSnap],
	o Options,
) {
	c := ui.Current()
	viewer := ui.Column().Key("viewer-pane").Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Clip)).Ref(&state.viewerHandle)
	ui.OnCleanup(func() {
		if state.viewerHandle == viewer {
			state.viewerHandle = ui.Element{}
		}
	})

	lastSize := ui.Size{Width: state.lastViewerW, Height: state.lastViewerH}
	mount.WatchSize(viewer, &lastSize, func(wChanged, hChanged bool) {
		if hChanged {
			state.lastViewerH = lastSize.Height
		}
		if wChanged {
			state.lastViewerW = lastSize.Width
		}
	})

	viewer.Children(func() {
		mount.KeyedString(func() string {
			return snapReader.Get().viewerKey
		}, func(_ string) {
			snap := snapReader.Peek()
			doc := snap.data.Document
			kind := snap.kind
			viewerH := resolveFilesViewerHeight(state, snap.showRow2)

			if doc == nil {
				panelchrome.RenderEmptyState(icons.FileText(),
					i18n.Live(c, "threadPanelFilesEmptyTitle"),
					i18n.Live(c, "threadPanelFilesEmptyDetail"))
				return
			}
			if doc.Loading {
				renderFilesLoadingState()
				return
			}
			if doc.Error != "" {
				renderFilesErrorState(doc.Error)
				return
			}
			if doc.TooLarge {
				renderFilesNoticeCard(icons.FileWarning(),
					i18n.Live(c, "threadPanelFilesTooLargeTitle"),
					prop.Str(threadcore.JoinMiddleDot(pathcore.LiteralBase(doc.Path), doc.SizeLabel)),
					i18n.Live(c, "threadPanelFilesTooLargeDetail"),
					doc.Path, o.OnOpenInTab, nil, nil)
				return
			}
			if kind == KindBinary {
				renderFilesNoticeCard(icons.Binary(),
					i18n.Live(c, "threadPanelFilesBinaryTitle"),
					prop.Str(threadcore.JoinMiddleDot(pathcore.LiteralBase(doc.Path), doc.SizeLabel)),
					i18n.Live(c, "threadPanelFilesBinaryDetail"),
					doc.Path, o.OnOpenInTab, nil, nil)
				return
			}

			switch kind {
			case KindMarkdown:
				renderFilesMarkdownViewer(state, prefs, snapReader, doc, o, viewer, viewerH)
			case KindImage:
				if !doc.display(kind).ShowsCodeEditor(state.reveal.preview(prefs)) {
					renderFilesImageViewer(state, prefs, doc, o.OnPrefsChange, viewer, viewerH)
					imageviewer.Viewer(&state.ImageViewer, imageviewer.Options{}).Key("file-image-lightbox")
				} else {
					renderFilesCodeViewer(state, prefs, snapReader, doc, o, kind, viewer, viewerH)
				}
			case KindHTML:
				if !doc.display(kind).ShowsCodeEditor(state.reveal.preview(prefs)) {
					renderFilesHTMLViewer(state, prefs, doc, o)
				} else {
					renderFilesCodeViewer(state, prefs, snapReader, doc, o, kind, viewer, viewerH)
				}
			default:
				renderFilesCodeViewer(state, prefs, snapReader, doc, o, kind, viewer, viewerH)
			}
		})
	})
}

func resolveFilesViewerHeight(state *State, hasRow2 bool) float32 {
	c := ui.Current()
	if b := state.viewerHandle.Bounds(); threadcore.IsFinitePositive(b.H) {
		return max(filesMinViewerH, b.H)
	}
	if threadcore.IsFinitePositive(state.lastViewerH) {
		return max(filesMinViewerH, state.lastViewerH)
	}
	inset := filesHeaderRowHeight
	if hasRow2 {
		inset += filesHeaderRowHeight
	}
	if rb := state.rootHandle.Bounds(); threadcore.IsFinitePositive(rb.H) && rb.H > inset {
		return max(filesMinViewerH, rb.H-inset)
	}
	if _, winH := c.Size().Peek().Width, c.Size().Peek().Height; threadcore.IsFinitePositive(winH) && winH > inset {
		return max(filesMinViewerH, winH-inset)
	}
	return filesDefaultViewerH
}

func resolveFilesViewerWidth(state *State) float32 {
	c := ui.Current()
	if b := state.viewerHandle.Bounds(); threadcore.IsFinitePositive(b.W) {
		return b.W
	}
	if threadcore.IsFinitePositive(state.lastViewerW) {
		return state.lastViewerW
	}
	if rb := state.rootHandle.Bounds(); threadcore.IsFinitePositive(rb.W) {
		return rb.W
	}
	winW, _ := c.Size().Peek().Width, c.Size().Peek().Height
	return winW
}

// Capture the edit before invoking either callback. A host may replace
// the active document synchronously. Code snapshots share unchanged text.
func (o *Options) reportEdit(p *savePipeline, path string, dirty bool, text string, buf *editor.Buffer) {
	q := p.queue
	if q == nil || q.key.path != path || q.reload {
		return
	}
	if o.OnChange != nil && buf != nil {
		text = snapshotText(buf.Snapshot())
	}
	if q.conflicted() && q.flight == nil {
		// A peer may have saved this text while the panel was on
		// another tab. Returning to it also resolves the conflict.
		if dirty {
			content := text
			if buf != nil && o.OnChange == nil {
				content = snapshotText(buf.Snapshot())
			}
			if content == q.conflict.Content {
				if buf != nil {
					buf.MarkSaved()
				} else {
					md := q.editor.md
					md.MarkSavedAs(content)
					p.mdReceipt = codechrome.SavedMarkdown(md).Confirmations().Peek()
				}
				dirty = false
			}
		}
		if !dirty {
			p.refresh(q)
		}
	}
	if o.OnDraftChange != nil {
		var read func() string
		if dirty || q.pendingOverwrite() {
			if buf != nil && o.OnChange == nil {
				read = saveAttempt{code: buf.Snapshot()}.reader(KindCode)
			} else {
				read = func() string { return text }
			}
		}
		p.notify(q, read)
	}
	if o.OnChange != nil {
		p.change(q, o.OnChange, text)
	}
}

func renderFilesMarkdownViewer(
	state *State,
	prefs *Prefs,
	snapReader ui.Reader[*filesViewSnap],
	doc *Document,
	o Options,
	viewer ui.Element,
	viewerH float32,
) {
	docPath := doc.Path
	readRO := func() bool { return snapReader.Get().readOnly }
	readAutoSave := func() bool { return snapReader.Get().autoSaveActive }
	changed := func(md string, edited bool) {
		state.save.begin()
		defer state.save.end()
		state.reveal.syncHighlightBuffer()
		ro := snapReader.Peek().readOnly
		// A native edit can finish in the same batch that disables input.
		if ro && state.Markdown.Mode() == markdowneditor.ModeSource || state.inputPending() || !state.hasMDSynced || state.mdSyncedKey.path != docPath {
			return
		}
		dirty := state.syncMarkdownBaseline()
		if edited {
			state.save.edited()
		}
		if edited && state.PreviewPath == docPath {
			state.PreviewPath = ""
		}
		if prefs.AutoSave && o.OnSave != nil && (edited || !state.draftSubmitted()) {
			state.scheduleAutoSave(prefs.AutoSave, docPath, KindMarkdown, dirty, ro)
		}
		if edited {
			o.reportEdit(&state.save, docPath, dirty, md, nil)
		}
	}
	onChange := func(md string) {
		if state.sourceConfirmed(&state.Markdown) {
			return
		}
		changed(md, true)
	}
	var onSave func(string)
	if o.OnSave != nil {
		cb := o.OnSave
		onSave = func(string) {
			if snapReader.Peek().readOnly {
				return
			}
			state.saveDocument(state.mdSyncedKey, cb)
		}
	}

	readH := viewerHeight(viewer, viewerH)
	handle := markdowneditor.MarkdownEditor(&state.Markdown, markdowneditor.Options{
		Label:       prop.Str(docPath),
		Frameless:   true,
		HideToolbar: true,
		OnLink:      markdownLink(o.OnLink),
		HideStatus:  true,
		Height:      viewerH,
		ReadOnly:    readRO,
		CodeStyle:   o.CodeStyle,
		ColorMode:   o.ColorMode,
		AutoSave:    readAutoSave,
		OnChange:    onChange,
		OnSave:      onSave,
	}).Style(s.Width(s.Fill), s.MinWidth(0), s.Height(func() s.Length { return s.Px(readH()) })).Key("file-md")
	state.watchRichComposition(&state.Markdown, handle, changed)
	state.watchComposition(state.Markdown.SourceState(), handle, func() { state.save.pauseAutoSave() }, func(edited bool) {
		changed(readers.UntrackValue(func() string { return state.Markdown.Markdown() }), edited)
		if state.reveal.pending(snapReader.Peek().data.Document) {
			state.Refresh()
		}
	})
	readers.WatchString(func() string { return string(state.Markdown.Mode()) }, func(_, _ string) {
		state.reveal.syncMarkdownMode(&state.Markdown)
	})
}

func renderFilesCodeViewer(
	state *State,
	prefs *Prefs,
	snapReader ui.Reader[*filesViewSnap],
	doc *Document,
	o Options,
	kind Kind,
	viewer ui.Element,
	viewerH float32,
) {
	docPath := doc.Path
	readRO := func() bool { return snapReader.Get().readOnly }
	key := docSyncKey{
		path:     doc.Path,
		revision: doc.Revision,
		kind:     kind,
	}
	ensureFilesCodeBuffer(state, doc, key)
	state.Code.ReadOnly = snapReader.Peek().readOnly

	var saveFn func()
	if o.OnSave != nil {
		onSave := o.OnSave
		saveFn = func() {
			if snapReader.Peek().readOnly {
				return
			}
			if !state.composing() && state.Code.Buffer != nil {
				state.saveDocument(state.codeSyncedKey, onSave)
			}
		}
	}

	c := ui.Current()
	readH := viewerHeight(viewer, viewerH)
	// The native editor reads the locale while mounting its commands; defer
	// locale remounts during active IME composition and rebind watchCode per mount.
	appliedLocale := state.deferredLocale(c)
	mount.KeyedString(appliedLocale.Get, func(_ string) {
		state.codeMountGen++
		mountGen := state.codeMountGen
		state.codeMounted = true
		var codeEl ui.Element
		// Register before CodeEditor so LIFO cleanup runs after the native
		// editor has detached and never clobbers a newly mounted replacement.
		ui.OnCleanup(func() {
			if state.codeHandle == codeEl {
				state.codeHandle = ui.Element{}
			}
			if state.codeMountGen == mountGen {
				state.codeMounted = false
				codechrome.ReleaseDetachedMark(&state.Code)
			}
		})
		codeEl = codeeditor.CodeEditor(&state.Code, codeeditor.Options{
			Label:      prop.Str(docPath),
			Frameless:  true,
			HideHeader: true,
			HideStatus: true,
			Style:      o.CodeStyle,
			ColorMode:  o.ColorMode,
			ReadOnly:   readRO,
			Modified:   func() bool { return state.codeDirty() },
			OnSave:     saveFn,
			Revision:   func() uint64 { return state.updates.Changes() },
		}).Style(s.Height(func() s.Length { return s.Px(readH()) })).Key("file-code").Ref(&state.codeHandle)

		flushCodeFocus := func() {
			if state.focusCode {
				panelchrome.FocusWhenMounted(codeEl)
				state.focusCode = false
			}
		}
		flushCodeFocus()
		readers.WatchUint64(func() uint64 { return state.updates.Changes() }, func(_, _ uint64) {
			flushCodeFocus()
		})

		state.watchCode(&state.Code, codeEl, readRO, func() { state.save.pauseAutoSave() }, func(buf *editor.Buffer, edited bool) {
			state.save.begin()
			defer state.save.end()
			state.reveal.syncHighlightBuffer()
			dirty := state.codeDirty()
			ro := snapReader.Peek().readOnly
			if !ro {
				if edited {
					state.save.edited()
				}
				if edited && state.PreviewPath == docPath {
					state.PreviewPath = ""
				}
				if prefs.AutoSave && o.OnSave != nil && (edited || !state.draftSubmitted()) {
					state.scheduleAutoSave(prefs.AutoSave, docPath, kind, dirty, ro)
				}
				if edited {
					o.reportEdit(&state.save, docPath, dirty, "", buf)
				}
			}
			if state.reveal.pending(snapReader.Peek().data.Document) {
				state.Refresh()
			}
		})
	})
}

func renderFilesImageViewer(
	state *State,
	prefs *Prefs,
	doc *Document,
	onPrefsChange func(Prefs),
	viewer ui.Element, viewerH float32,
) {
	c := ui.Current()
	tokens := theme.TokensOf()
	name := pathcore.LiteralBase(doc.Path)
	meta := threadcore.JoinMiddleDot(doc.ImageMetadata, doc.SizeLabel)

	if doc.Image == nil {
		viewSource, actionLabel := sourceAction(c, state, prefs, doc, onPrefsChange)
		renderFilesNoticeCard(icons.Image(),
			i18n.Live(c, "threadPanelFilesImageUnavailable"),
			prop.Str(threadcore.JoinMiddleDot(name, meta)),
			nil, "", nil, viewSource, actionLabel)
		return
	}

	size := viewer.Size()
	fallbackW := resolveFilesViewerWidth(state)
	height := viewerHeight(viewer, viewerH)
	thumbWidth := func() float32 {
		w := size.Get().Width
		if !threadcore.IsFinitePositive(w) {
			w = fallbackW
		}
		return min(560, max(160, w-2*theme.SpaceSection))
	}
	thumbHeight := func() float32 { return min(420, max(120, height()-112)) }
	ui.ScrollView().Key("image-scroll").TrackScroll(panelchrome.ScrollState(&state.Scroll)).
		Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.MinWidth(0),
			s.MinHeight(0),
			s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.RestingSurface(tok.Surface.Inset) })),
		).Children(func() {
		ui.Column().Key("image-stage").Style(s.Width(s.Fill), s.MinHeight(height), s.Align(s.Center), s.Justify(s.Center), s.Padding(theme.SpaceSection), s.Gap(theme.SpaceTight)).Children(func() {
			item := imageviewer.Item{
				Origin:   imageviewer.Origin{Source: DefaultSource, Item: doc.Path},
				Image:    doc.Image,
				Title:    name,
				Caption:  doc.ImageCaption,
				Metadata: meta,
			}
			imageviewer.Thumbnail(&state.ImageViewer, item, imageviewer.ThumbnailOptions{

				Fit: ui.Contain,
			}).Key("file-image-thumb").Style(s.Width(thumbWidth), s.Height(thumbHeight))
			if doc.ImageCaption != "" {
				ui.Text(doc.ImageCaption).Style(paintutil.CaptionSize(tokens), s.FontWeight(500), paintutil.SecondaryText(tokens), s.TextAlign(s.Center))
			}
			if meta != "" {
				ui.Text(meta).Style(panelchrome.MutedMicro(tokens), s.FontFeatures("tnum"), s.TextAlign(s.Center))
			}
		})
	})
}

func renderFilesHTMLViewer(
	state *State,
	prefs *Prefs,
	doc *Document,
	o Options,
) {
	c := ui.Current()
	if doc.RenderPreview != nil {
		ui.Column().Key("file-html-preview").Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Clip)).Children(func() {
			doc.RenderPreview()
		})
		return
	}
	viewSource, actionLabel := sourceAction(c, state, prefs, doc, o.OnPrefsChange)
	renderFilesNoticeCard(icons.Globe(),
		i18n.Live(c, "threadPanelFilesHTMLNoticeTitle"),
		prop.Str(threadcore.JoinMiddleDot(pathcore.LiteralBase(doc.Path), doc.SizeLabel)),
		i18n.Live(c, "threadPanelFilesHTMLNoticeDetail"),
		doc.Path, o.OnOpenInTab, viewSource, actionLabel)
}

func renderFilesLoadingState() {
	c := ui.Current()
	tokens := theme.TokensOf()
	ui.Column().Key("files-loading").Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Align(s.Center), s.Justify(s.Center), s.Padding(theme.SpaceSection), s.Gap(theme.SpaceTight)).Children(func() {
		spinner.Spinner(spinner.Options{
			Size: spinner.Medium,
		}).Key("spinner").AccessHidden(true)
		ui.Text(i18n.Live(c, "threadPanelFilesLoading")).
			Style(paintutil.MutedCaption(tokens)).Role(ui.RoleStatus)
	})
}

func renderFilesErrorState(detail string) {
	c := ui.Current()
	tokens := theme.TokensOf()
	ui.Column().Key("files-error").Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Align(s.Center), s.Justify(s.Center), s.Padding(theme.SpaceSection), s.Gap(theme.SpaceMicro)).Children(func() {
		ui.Icon(icons.CircleAlert()).Style(s.Width(theme.IconDefault), s.Height(theme.IconDefault), s.TextColor(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Status.Danger.Mark }))).AccessHidden(true)
		ui.Text(i18n.Live(c, "threadPanelFilesErrorTitle")).
			Style(paintutil.PrimaryBody(tokens), s.FontWeight(500))
		ui.Text(detail).Style(paintutil.CaptionSize(tokens), s.TextColor(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Status.Danger.Text })), s.TextAlign(s.Center)).Role(ui.RoleStatus)
	})
}

func sourceAction(c *ui.Context, state *State, prefs *Prefs, doc *Document, notify func(Prefs)) (func(), prop.Text) {
	if !doc.hasSource() {
		return nil, nil
	}
	return func() {
		state.reveal.setPreview(prefs, notify, false)
		state.Refresh()
	}, i18n.Live(c, "threadPanelFilesViewSource")
}

func renderFilesNoticeCard(
	icon *ui.SVG,
	title, meta, detail prop.Text,
	docPath string,
	onOpenInTab func(string),
	secondaryAction func(),
	secondaryLabel prop.Text,
) {
	c := ui.Current()
	tokens := theme.TokensOf()
	scroll := ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.MinWidth(0))
	size := scroll.Size()
	scroll.Children(func() {
		ui.Column().Key("files-notice-stage").Style(s.Width(s.Fill), s.MinHeight(func() float32 { return size.Get().Height }), s.MinWidth(0), s.Align(s.Center), s.Justify(s.Center), s.Padding(theme.SpaceSection)).Children(func() {
			box := ui.Column().Key("files-notice-card").Style(
				s.MaxWidth(360),
				s.MinWidth(0),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Padding(theme.SpacePanel),
				s.Gap(theme.SpaceTight),
				paintutil.CardRadius(tokens),
				s.BorderWidth(theme.BorderWidthBase),
				paintutil.SubtleBorder(tokens),
				s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.RestingSurface(tok.Surface.Subtle) })),
			)
			box.Children(func() {
				if icon != nil {
					ui.Icon(icon).Style(s.Width(theme.IconDefault), s.Height(theme.IconDefault), paintutil.MutedText(tokens)).AccessHidden(true)
				}
				if title != nil {
					ui.Text(title).Style(paintutil.PrimaryBody(tokens), s.FontWeight(600), s.TextAlign(s.Center))
				}
				if meta != nil {
					ui.Show(func() bool { return meta() != "" }, func() {
						ui.Text(meta).Style(panelchrome.MutedMicro(tokens), s.FontFeatures("tnum"), s.TextAlign(s.Center))
					})
				}
				if detail != nil {
					ui.Show(func() bool { return detail() != "" }, func() {
						ui.Text(detail).Style(paintutil.SecondaryCaption(tokens), s.TextAlign(s.Center))
					})
				}
				if (secondaryAction != nil && secondaryLabel != nil) || (onOpenInTab != nil && docPath != "") {
					// A wrapped row can exceed the viewport. Reveal the focused
					// button itself on both keyboard navigation and resize.
					var focused ui.Element
					reveal := func() {
						if focused.Focused() {
							focused.ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: true})
						}
					}
					bindAction := func(el ui.Element, action func()) {
						panelchrome.BindClick(el, action).OnFocus(func(in bool) {
							if in {
								focused = el
								reveal()
							}
						})
					}
					readers.WatchChange(func() any { return size.Get() }, reveal)
					ui.Row().Key("notice-actions").Style(s.Wrap(true), s.Align(s.Center), s.Justify(s.Center), s.Gap(theme.SpaceTight), s.Padding(theme.SpaceMicro, 0, 0, 0)).Children(func() {
						if secondaryAction != nil && secondaryLabel != nil {
							ui.Show(func() bool { return secondaryLabel() != "" }, func() {
								bindAction(button.Button(secondaryLabel, button.Options{
									Icon: icons.Code,
									Style: button.Style{
										Variant: button.Neutral,
										Size:    button.Small,
									},
								}).Key("notice-secondary"), secondaryAction)
							})
						}
						if onOpenInTab != nil && docPath != "" {
							target := docPath
							cb := onOpenInTab
							bindAction(button.Button(i18n.Live(c, "threadPanelOpenInWorkspace"), button.Options{
								Icon: icons.SquareArrowOutUpLeft,
								Style: button.Style{
									Variant: button.Quiet,
									Size:    button.Small,
								},
							}).Key("notice-open-tab"), func() { cb(target) })
						}
					})
				}
			})
		})
	})
}

func viewerHeight(viewer ui.Element, fallback float32) func() float32 {
	size := viewer.Size()
	return func() float32 {
		if h := size.Get().Height; threadcore.IsFinitePositive(h) {
			return max(filesMinViewerH, h)
		}
		return fallback
	}
}

// Supply a handler even when navigation is disabled so the editor never
// falls back to opening an external URL itself.
func markdownLink(open func(string)) func(string) {
	if open != nil {
		return open
	}
	return func(string) {}
}
