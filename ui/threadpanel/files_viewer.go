package threadpanel

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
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
	state *FilesState,
	prefs *FilesPrefs,
	data FilesData,
	o FilesOptions,
	kind FileKind,
	readOnly, hasRow2, reduced bool,
) {
	doc := data.Document
	viewer := ui.Column().Key("viewer-pane").Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Clip)).Ref(&state.viewerHandle)
	readers.WatchSnapshot(viewer.Size().Get, func(v, _ ui.Size) {
		hChanged := isFinitePositive(v.Height) && math.Abs(float64(v.Height-state.lastViewerH)) > 0.5
		wChanged := isFinitePositive(v.Width) && math.Abs(float64(v.Width-state.lastViewerW)) > 0.5
		if hChanged || wChanged {
			if isFinitePositive(v.Height) {
				state.lastViewerH = v.Height
			}
			if isFinitePositive(v.Width) {
				state.lastViewerW = v.Width
			}
			if hChanged && kind == FileKindImage && prefs.PreviewMode() {
				state.Refresh()
			}
		}
	})

	viewerH := resolveFilesViewerHeight(state, hasRow2)
	viewerW := resolveFilesViewerWidth(state)

	viewer.Children(func() {
		if doc == nil {
			renderEmptyPanelState(icons.FileText(),
				panelText("threadPanelFilesEmptyTitle", nil),
				panelText("threadPanelFilesEmptyDetail", nil))
			return
		}
		if doc.Loading {
			renderFilesLoadingState(reduced)
			return
		}
		if doc.Error != "" {
			renderFilesErrorState(doc.Error)
			return
		}
		if doc.TooLarge {
			renderFilesNoticeCard(icons.FileWarning(),
				panelText("threadPanelFilesTooLargeTitle", nil),
				joinMiddleDot(pathcore.LiteralBase(doc.Path), doc.SizeLabel),
				panelText("threadPanelFilesTooLargeDetail", nil),
				doc.Path, o.OnOpenInTab, nil, "", reduced)
			return
		}
		if kind == FileKindBinary {
			renderFilesNoticeCard(icons.Binary(),
				panelText("threadPanelFilesBinaryTitle", nil),
				joinMiddleDot(pathcore.LiteralBase(doc.Path), doc.SizeLabel),
				panelText("threadPanelFilesBinaryDetail", nil),
				doc.Path, o.OnOpenInTab, nil, "", reduced)
			return
		}

		switch kind {
		case FileKindMarkdown:
			renderFilesMarkdownViewer(state, prefs, data, o, viewerH, readOnly, reduced)
		case FileKindImage:
			if prefs.PreviewMode() || doc.Content == "" {
				renderFilesImageViewer(state, prefs, doc, o.OnPrefsChange, viewerW, viewerH, reduced)
			} else {
				renderFilesCodeViewer(state, prefs, doc, o, kind, viewerH, readOnly)
			}
		case FileKindHTML:
			if prefs.PreviewMode() || doc.Content == "" {
				renderFilesHTMLViewer(state, prefs, doc, o, reduced)
			} else {
				renderFilesCodeViewer(state, prefs, doc, o, kind, viewerH, readOnly)
			}
		default:
			renderFilesCodeViewer(state, prefs, doc, o, kind, viewerH, readOnly)
		}
	})
}

func resolveFilesViewerHeight(state *FilesState, hasRow2 bool) float32 {
	c := ui.Current()
	if b := state.viewerHandle.Bounds(); isFinitePositive(b.H) {
		return max(filesMinViewerH, b.H)
	}
	if isFinitePositive(state.lastViewerH) {
		return max(filesMinViewerH, state.lastViewerH)
	}
	inset := filesHeaderRowHeight
	if hasRow2 {
		inset += filesHeaderRowHeight
	}
	if rb := state.rootHandle.Bounds(); isFinitePositive(rb.H) && rb.H > inset {
		return max(filesMinViewerH, rb.H-inset)
	}
	if _, winH := c.Size().Peek().Width, c.Size().Peek().Height; isFinitePositive(winH) && winH > inset {
		return max(filesMinViewerH, winH-inset)
	}
	return filesDefaultViewerH
}

func resolveFilesViewerWidth(state *FilesState) float32 {
	c := ui.Current()
	if b := state.viewerHandle.Bounds(); isFinitePositive(b.W) {
		return b.W
	}
	if isFinitePositive(state.lastViewerW) {
		return state.lastViewerW
	}
	if rb := state.rootHandle.Bounds(); isFinitePositive(rb.W) {
		return rb.W
	}
	winW, _ := c.Size().Peek().Width, c.Size().Peek().Height
	return winW
}

func renderFilesMarkdownViewer(
	state *FilesState,
	prefs *FilesPrefs,
	data FilesData,
	o FilesOptions,
	viewerH float32,
	readOnly, reduced bool,
) {
	doc := data.Document
	docPath := doc.Path
	changed := func(md string, edited bool) {
		if readOnly || state.marked != nil || !state.hasMDSynced || state.mdSyncedKey.path != docPath {
			return
		}
		if edited && state.PreviewPath == docPath {
			state.PreviewPath = ""
		}
		if prefs.AutoSave && o.OnSave != nil {
			state.scheduleAutoSave(prefs.AutoSave, docPath, FileKindMarkdown, state.Markdown.Dirty(), readOnly)
		}
		if edited && o.OnChange != nil {
			o.OnChange(docPath, md)
		}
	}
	var onChange, onSave func(string)
	if !readOnly && (o.OnChange != nil || (prefs.AutoSave && o.OnSave != nil) || (state.PreviewTab && state.PreviewPath == docPath)) {
		onChange = func(md string) { changed(md, true) }
	}
	if !readOnly && o.OnSave != nil {
		cb := o.OnSave
		onSave = func(md string) {
			state.saveDocument(state.mdSyncedKey, md, cb)
		}
	}

	readH := viewerHeight(state.viewerHandle, viewerH)
	var handle ui.Element
	withPanelReduced(reduced, func() {
		handle = markdowneditor.MarkdownEditor(&state.Markdown, markdowneditor.Options{
			Label:       prop.Str(docPath),
			Frameless:   true,
			HideToolbar: true,
			OnLink:      markdownLink(o.OnLink),
			HideStatus:  true,
			Height:      viewerH,
			ReadOnly:    prop.Flag(readOnly),
			CodeStyle:   o.CodeStyle,
			ColorMode:   o.ColorMode,
			AutoSave:    prop.Flag(prefs.AutoSave && !readOnly && o.OnSave != nil),
			OnChange:    onChange,
			OnSave:      onSave,
		}).Style(s.Height(func() s.Length { return s.Px(readH()) })).Key("file-md")
	}, s.Width(s.Fill), s.MinWidth(0))
	state.watchComposition(state.Markdown.SourceState(), handle, state.cancelAutoSave, func(edited bool) {
		changed(state.Markdown.Markdown(), edited)
	})
}

func renderFilesCodeViewer(
	state *FilesState,
	prefs *FilesPrefs,
	doc *FileDocument,
	o FilesOptions,
	kind FileKind,
	viewerH float32,
	readOnly bool,
) {
	key := filesDocSyncKey{
		path:     doc.Path,
		revision: doc.Revision,
		kind:     kind,
	}
	ensureFilesCodeBuffer(state, doc, key)
	state.Code.ReadOnly = readOnly

	var saveFn func()
	if !readOnly && o.OnSave != nil {
		onSave := o.OnSave
		saveFn = func() {
			if state.marked == nil && state.Code.Buffer != nil {
				state.saveDocument(key, state.Code.Buffer.String(), onSave)
			}
		}
	}

	readH := viewerHeight(state.viewerHandle, viewerH)
	codeeditor.CodeEditor(&state.Code, codeeditor.Options{
		Label:      prop.Str(doc.Path),
		Frameless:  true,
		HideHeader: true,
		HideStatus: true,
		Style:      o.CodeStyle,
		ColorMode:  o.ColorMode,
		OnSave:     saveFn,
	}).Style(s.Height(func() s.Length { return s.Px(readH()) })).Key("file-code").Ref(&state.codeHandle)

	if state.focusCode {
		focusWhenMounted(state.codeHandle)
		state.focusCode = false
	}

	state.watchCode(&state.Code, state.codeHandle, state.cancelAutoSave, func(buf *editor.Buffer, edited bool) {
		if !readOnly {
			if edited && state.PreviewPath == doc.Path {
				state.PreviewPath = ""
			}
			if prefs.AutoSave && o.OnSave != nil {
				state.scheduleAutoSave(prefs.AutoSave, doc.Path, kind, buf.Modified(), readOnly)
			}
			if edited && o.OnChange != nil {
				o.OnChange(doc.Path, buf.String())
			}
		}
	})
}

func renderFilesImageViewer(
	state *FilesState,
	prefs *FilesPrefs,
	doc *FileDocument,
	onPrefsChange func(FilesPrefs),
	viewerW, viewerH float32,
	reduced bool,
) {
	tok := *theme.TokensOf().Peek()
	name := pathcore.LiteralBase(doc.Path)
	meta := joinMiddleDot(doc.ImageMetadata, doc.SizeLabel)

	if doc.Image == nil {
		var viewSource func()
		actionLabel := ""
		if doc.Content != "" {
			actionLabel = panelText("threadPanelFilesViewSource", nil)
			viewSource = func() {
				if !prefs.DisablePreview {
					prefs.DisablePreview = true
					notifyFilesPrefsChange(onPrefsChange, prefs)
				}
			}
		}
		renderFilesNoticeCard(icons.Image(),
			panelText("threadPanelFilesImageUnavailable", nil),
			joinMiddleDot(name, meta),
			"", "", nil, viewSource, actionLabel, reduced)
		return
	}

	thumbW := float32(360)
	if isFinitePositive(viewerW) {
		thumbW = min(float32(560), max(float32(160), viewerW-2*theme.SpaceSection))
	}
	thumbH := float32(260)
	if isFinitePositive(viewerH) {
		thumbH = min(float32(420), max(float32(120), viewerH-112))
	}

	stageBg := tok.RestingSurface(tok.Surface.Inset)

	ui.ScrollView().Key("image-scroll").TrackScroll(scrollState(&state.Scroll)).
		Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Background(stageBg)).Children(func() {
		ui.Column().Key("image-stage").Style(s.Width(s.Fill), s.MinHeight(viewerH), s.Align(s.Center), s.Justify(s.Center), s.Padding(theme.SpaceSection), s.Gap(theme.SpaceTight)).Children(func() {
			item := imageviewer.Item{
				Origin:   imageviewer.Origin{Source: "threadpanel-files", Item: doc.Path},
				Image:    doc.Image,
				Title:    name,
				Caption:  doc.ImageCaption,
				Metadata: meta,
			}
			withPanelReduced(reduced, func() {
				imageviewer.Thumbnail(&state.ImageViewer, item, imageviewer.ThumbnailOptions{
					Width:  thumbW,
					Height: thumbH,
					Fit:    ui.Contain,
				}).Key("file-image-thumb")
			})
			if doc.ImageCaption != "" {
				ui.Text(doc.ImageCaption).Style(s.FontSize(tok.Typography.Caption), s.FontWeight(500), s.TextColor(tok.Text.Secondary), s.TextAlign(s.Center))
			}
			if meta != "" {
				ui.Text(meta).Style(s.FontSize(tok.Typography.Micro), s.TextColor(tok.Text.Muted), s.FontFeatures("tnum"), s.TextAlign(s.Center))
			}
		})
	})

	withPanelOverlayReduced(reduced, func() {
		imageviewer.Viewer(&state.ImageViewer, imageviewer.Options{}).Key("file-image-lightbox")
	})
}

func renderFilesHTMLViewer(
	state *FilesState,
	prefs *FilesPrefs,
	doc *FileDocument,
	o FilesOptions,
	reduced bool,
) {
	if doc.RenderPreview != nil {
		ui.Column().Key("file-html-preview").Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Clip)).Children(func() {
			doc.RenderPreview()
		})
		return
	}
	var viewSource func()
	actionLabel := ""
	if doc.Content != "" {
		actionLabel = panelText("threadPanelFilesViewSource", nil)
		viewSource = func() {
			if !prefs.DisablePreview {
				prefs.DisablePreview = true
				notifyFilesPrefsChange(o.OnPrefsChange, prefs)
			}
		}
	}
	renderFilesNoticeCard(icons.Globe(),
		panelText("threadPanelFilesHTMLNoticeTitle", nil),
		joinMiddleDot(pathcore.LiteralBase(doc.Path), doc.SizeLabel),
		panelText("threadPanelFilesHTMLNoticeDetail", nil),
		doc.Path, o.OnOpenInTab, viewSource, actionLabel, reduced)
}

func renderFilesLoadingState(reduced bool) {
	tok := *theme.TokensOf().Peek()
	ui.Column().Key("files-loading").Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Align(s.Center), s.Justify(s.Center), s.Padding(theme.SpaceSection), s.Gap(theme.SpaceTight)).Children(func() {
		withPanelReduced(reduced, func() {
			spinner.Spinner(spinner.Options{
				Size: spinner.Medium,
			}).Key("spinner").AccessHidden(true)
		})
		ui.Text(panelText("threadPanelFilesLoading", nil)).
			Style(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted)).Role(ui.RoleStatus)
	})
}

func renderFilesErrorState(detail string) {
	tok := *theme.TokensOf().Peek()
	ui.Column().Key("files-error").Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Align(s.Center), s.Justify(s.Center), s.Padding(theme.SpaceSection), s.Gap(theme.SpaceMicro)).Children(func() {
		ui.Icon(icons.CircleAlert()).Style(s.Width(theme.IconDefault), s.Height(theme.IconDefault), s.TextColor(tok.Status.Danger.Mark)).AccessHidden(true)
		ui.Text(panelText("threadPanelFilesErrorTitle", nil)).
			Style(s.FontSize(tok.Typography.Body), s.FontWeight(500), s.TextColor(tok.Text.Primary))
		ui.Text(detail).Style(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Status.Danger.Text), s.TextAlign(s.Center)).Role(ui.RoleStatus)
	})
}

func renderFilesNoticeCard(
	icon *ui.SVG,
	title, meta, detail, docPath string,
	onOpenInTab func(string),
	secondaryAction func(),
	secondaryLabel string,
	reduced bool,
) {
	tok := *theme.TokensOf().Peek()
	ui.Column().Key("files-notice-stage").Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Align(s.Center), s.Justify(s.Center), s.Padding(theme.SpaceSection)).Children(func() {
		box := ui.Column().Key("files-notice-card").Style(s.MaxWidth(360), s.MinWidth(0), s.Align(s.Center), s.Justify(s.Center), s.Padding(theme.SpacePanel), s.Gap(theme.SpaceTight), s.Radius(tok.Radius.Card), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Border.Subtle), s.Background(tok.RestingSurface(tok.Surface.Subtle)))
		box.Children(func() {
			if icon != nil {
				ui.Icon(icon).Style(s.Width(theme.IconDefault), s.Height(theme.IconDefault), s.TextColor(tok.Text.Muted)).AccessHidden(true)
			}
			ui.Text(title).Style(s.FontSize(tok.Typography.Body), s.FontWeight(600), s.TextColor(tok.Text.Primary), s.TextAlign(s.Center))
			if meta != "" {
				ui.Text(meta).Style(s.FontSize(tok.Typography.Micro), s.FontFeatures("tnum"), s.TextColor(tok.Text.Muted), s.TextAlign(s.Center))
			}
			if detail != "" {
				ui.Text(detail).Style(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Secondary), s.TextAlign(s.Center))
			}
			if secondaryAction != nil || (onOpenInTab != nil && docPath != "") {
				ui.Row().Key("notice-actions").Style(s.Wrap(true), s.Align(s.Center), s.Justify(s.Center), s.Gap(theme.SpaceTight), s.Padding(theme.SpaceMicro, 0, 0, 0)).Children(func() {
					if secondaryAction != nil && secondaryLabel != "" {
						onPanelClick(button.Button(secondaryLabel, button.Options{
							Icon: icons.Code,
							Style: button.Style{
								Variant: button.Neutral,
								Size:    button.Small,
							},
						}).Key("notice-secondary"), secondaryAction)
					}
					if onOpenInTab != nil && docPath != "" {
						target := docPath
						cb := onOpenInTab
						onPanelClick(button.Button(panelText("threadPanelOpenInWorkspace", nil), button.Options{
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
}

func viewerHeight(viewer ui.Element, fallback float32) func() float32 {
	size := viewer.Size()
	return func() float32 {
		if h := size.Get().Height; isFinitePositive(h) {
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
