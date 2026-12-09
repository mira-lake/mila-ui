package threadpanel

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderFilesViewerPane(
	c *ui.Context,
	state *FilesState,
	prefs *FilesPrefs,
	data FilesData,
	o FilesOptions,
	kind FileKind,
	readOnly, hasRow2, reduced bool,
) {
	doc := data.Document
	viewer := ui.Column(c.Key("viewer-pane")).FillWidth().Grow(1).MinWidth(0).MinHeight(0).Clip().Bind(&state.viewerHandle)
	services := c.Services()
	viewer.Draw(func(_ *ui.Painter, r ui.Rect) {
		hChanged := isFinitePositive(r.H) && math.Abs(float64(r.H-state.lastViewerH)) > 0.5
		wChanged := isFinitePositive(r.W) && math.Abs(float64(r.W-state.lastViewerW)) > 0.5
		if hChanged || wChanged {
			if isFinitePositive(r.H) {
				state.lastViewerH = r.H
			}
			if isFinitePositive(r.W) {
				state.lastViewerW = r.W
			}
			services.Invalidate()
		}
	})

	viewerH := resolveFilesViewerHeight(c, state, hasRow2)
	viewerW := resolveFilesViewerWidth(c, state)

	viewer.Children(func() {
		if doc == nil {
			renderEmptyPanelState(c, icons.FileText(),
				panelText(c, "threadPanelFilesEmptyTitle", nil),
				panelText(c, "threadPanelFilesEmptyDetail", nil))
			return
		}
		if doc.Loading {
			renderFilesLoadingState(c, reduced)
			return
		}
		if doc.Error != "" {
			renderFilesErrorState(c, doc.Error)
			return
		}
		if doc.TooLarge {
			renderFilesNoticeCard(c, icons.FileWarning(),
				panelText(c, "threadPanelFilesTooLargeTitle", nil),
				joinMiddleDot(pathcore.LiteralBase(doc.Path), doc.SizeLabel),
				panelText(c, "threadPanelFilesTooLargeDetail", nil),
				doc.Path, o.OnOpenInTab, nil, "", reduced)
			return
		}
		if kind == FileKindBinary {
			renderFilesNoticeCard(c, icons.Binary(),
				panelText(c, "threadPanelFilesBinaryTitle", nil),
				joinMiddleDot(pathcore.LiteralBase(doc.Path), doc.SizeLabel),
				panelText(c, "threadPanelFilesBinaryDetail", nil),
				doc.Path, o.OnOpenInTab, nil, "", reduced)
			return
		}

		switch kind {
		case FileKindMarkdown:
			renderFilesMarkdownViewer(c, state, prefs, data, o, viewerH, readOnly, reduced)
		case FileKindImage:
			if prefs.PreviewMode() || doc.Content == "" {
				renderFilesImageViewer(c, state, prefs, doc, o.OnPrefsChange, viewerW, viewerH, reduced)
			} else {
				renderFilesCodeViewer(c, state, prefs, doc, o, kind, viewerH, readOnly)
			}
		case FileKindHTML:
			if prefs.PreviewMode() || doc.Content == "" {
				renderFilesHTMLViewer(c, state, prefs, doc, o, reduced)
			} else {
				renderFilesCodeViewer(c, state, prefs, doc, o, kind, viewerH, readOnly)
			}
		default:
			renderFilesCodeViewer(c, state, prefs, doc, o, kind, viewerH, readOnly)
		}
	})
}

func resolveFilesViewerHeight(c *ui.Context, state *FilesState, hasRow2 bool) float32 {
	if b := state.viewerHandle.Bounds(c); isFinitePositive(b.H) {
		return max(filesMinViewerH, b.H)
	}
	if isFinitePositive(state.lastViewerH) {
		return max(filesMinViewerH, state.lastViewerH)
	}
	inset := filesHeaderRowHeight
	if hasRow2 {
		inset += filesHeaderRowHeight
	}
	if rb := state.rootHandle.Bounds(c); isFinitePositive(rb.H) && rb.H > inset {
		return max(filesMinViewerH, rb.H-inset)
	}
	if _, winH := c.Size(); isFinitePositive(winH) && winH > inset {
		return max(filesMinViewerH, winH-inset)
	}
	return filesDefaultViewerH
}

func resolveFilesViewerWidth(c *ui.Context, state *FilesState) float32 {
	if b := state.viewerHandle.Bounds(c); isFinitePositive(b.W) {
		return b.W
	}
	if isFinitePositive(state.lastViewerW) {
		return state.lastViewerW
	}
	if rb := state.rootHandle.Bounds(c); isFinitePositive(rb.W) {
		return rb.W
	}
	winW, _ := c.Size()
	return winW
}

func renderFilesMarkdownViewer(
	c *ui.Context,
	state *FilesState,
	prefs *FilesPrefs,
	data FilesData,
	o FilesOptions,
	viewerH float32,
	readOnly, reduced bool,
) {
	doc := data.Document
	docPath := doc.Path
	var onChange, onSave func(string)
	if !readOnly && (o.OnChange != nil || (prefs.AutoSave && o.OnSave != nil) || (state.PreviewTab && state.PreviewPath == docPath)) {
		cb := o.OnChange
		onChange = func(md string) {
			if state.PreviewPath == docPath {
				state.PreviewPath = ""
			}
			if prefs.AutoSave && o.OnSave != nil {
				state.scheduleAutoSave(c, prefs.AutoSave, docPath, FileKindMarkdown, state.Markdown.Dirty(), readOnly)
			}
			if cb != nil {
				cb(docPath, md)
			}
		}
	}
	if !readOnly && o.OnSave != nil {
		cb := o.OnSave
		onSave = func(md string) {
			state.cancelAutoSave()
			cb(docPath, md)
		}
	}

	markdowneditor.MarkdownEditor(c.Key("file-md"), &state.Markdown, markdowneditor.Options{
		Label:        docPath,
		Frameless:    true,
		HideToolbar:  true,
		HideStatus:   true,
		Height:       viewerH,
		ReadOnly:     readOnly,
		CodeStyle:    o.CodeStyle,
		ColorMode:    o.ColorMode,
		ReduceMotion: reduced,
		AutoSave:     prefs.AutoSave && !readOnly && o.OnSave != nil,
		OnChange:     onChange,
		OnSave:       onSave,
	})
}

func renderFilesCodeViewer(
	c *ui.Context,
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
		docPath := doc.Path
		onSave := o.OnSave
		saveFn = func() {
			if state.Code.Buffer != nil {
				state.cancelAutoSave()
				onSave(docPath, state.Code.Buffer.String())
			}
		}
	}

	codeeditor.CodeEditor(c.Key("file-code"), &state.Code, codeeditor.Options{
		Label:      doc.Path,
		Frameless:  true,
		HideHeader: true,
		HideStatus: true,
		Height:     viewerH,
		Style:      o.CodeStyle,
		ColorMode:  o.ColorMode,
		OnSave:     saveFn,
	})

	if state.Code.Buffer != nil && (state.Code.Buffer != state.lastCodeBuf || state.Code.Buffer.Version() != state.lastCodeVer) {
		state.lastCodeBuf = state.Code.Buffer
		state.lastCodeVer = state.Code.Buffer.Version()
		if !readOnly {
			if state.PreviewPath == doc.Path {
				state.PreviewPath = ""
			}
			if prefs.AutoSave && o.OnSave != nil {
				state.scheduleAutoSave(c, prefs.AutoSave, doc.Path, kind, state.Code.Buffer.Modified(), readOnly)
			}
			if o.OnChange != nil {
				o.OnChange(doc.Path, state.Code.Buffer.String())
			}
		}
	}
}

func renderFilesImageViewer(
	c *ui.Context,
	state *FilesState,
	prefs *FilesPrefs,
	doc *FileDocument,
	onPrefsChange func(FilesPrefs),
	viewerW, viewerH float32,
	reduced bool,
) {
	tok := theme.TokensOf(c)
	name := pathcore.LiteralBase(doc.Path)
	meta := joinMiddleDot(doc.ImageMetadata, doc.SizeLabel)

	if doc.Image == nil {
		var viewSource func()
		actionLabel := ""
		if doc.Content != "" {
			actionLabel = panelText(c, "threadPanelFilesViewSource", nil)
			viewSource = func() {
				if !prefs.DisablePreview {
					prefs.DisablePreview = true
					notifyFilesPrefsChange(onPrefsChange, prefs)
				}
			}
		}
		renderFilesNoticeCard(c, icons.Image(),
			panelText(c, "threadPanelFilesImageUnavailable", nil),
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

	stageBg := tok.Surface.Inset
	if tok.Mode == theme.AppearanceBlack {
		stageBg = tok.Surface.Canvas
	}

	ui.Scroll(c.Key("image-scroll")).TrackScroll(&state.Scroll).
		Fill().MinWidth(0).MinHeight(0).Background(stageBg).Children(func() {
		ui.Column(c.Key("image-stage")).FillWidth().MinHeight(viewerH).Center().
			Padding(theme.SpaceSection).Gap(theme.SpaceTight).Children(func() {
			item := imageviewer.Item{
				Origin:   imageviewer.Origin{Source: "threadpanel-files", Item: doc.Path},
				Image:    doc.Image,
				Title:    name,
				Caption:  doc.ImageCaption,
				Metadata: meta,
			}
			imageviewer.Thumbnail(c.Key("file-image-thumb"), &state.ImageViewer, item, imageviewer.ThumbnailOptions{
				Width:        thumbW,
				Height:       thumbH,
				Fit:          ui.Contain,
				ReduceMotion: reduced,
			})
			if doc.ImageCaption != "" {
				ui.Text(c, doc.ImageCaption).FontSize(tok.Typography.Caption).FontWeight(500).
					TextColor(tok.Text.Secondary).TextAlign(ui.Center)
			}
			if meta != "" {
				ui.Text(c, meta).FontSize(tok.Typography.Micro).
					TextColor(tok.Text.Muted).FontFeatures("tnum").TextAlign(ui.Center)
			}
		})
	})

	imageviewer.Viewer(c.Key("file-image-lightbox"), &state.ImageViewer, imageviewer.Options{
		ReduceMotion: reduced,
	})
}

func renderFilesHTMLViewer(
	c *ui.Context,
	state *FilesState,
	prefs *FilesPrefs,
	doc *FileDocument,
	o FilesOptions,
	reduced bool,
) {
	if doc.RenderPreview != nil {
		ui.Column(c.Key("file-html-preview")).Fill().MinWidth(0).MinHeight(0).Clip().Children(func() {
			doc.RenderPreview()
		})
		return
	}
	var viewSource func()
	actionLabel := ""
	if doc.Content != "" {
		actionLabel = panelText(c, "threadPanelFilesViewSource", nil)
		viewSource = func() {
			if !prefs.DisablePreview {
				prefs.DisablePreview = true
				notifyFilesPrefsChange(o.OnPrefsChange, prefs)
			}
		}
	}
	renderFilesNoticeCard(c, icons.Globe(),
		panelText(c, "threadPanelFilesHTMLNoticeTitle", nil),
		joinMiddleDot(pathcore.LiteralBase(doc.Path), doc.SizeLabel),
		panelText(c, "threadPanelFilesHTMLNoticeDetail", nil),
		doc.Path, o.OnOpenInTab, viewSource, actionLabel, reduced)
}

func renderFilesLoadingState(c *ui.Context, reduced bool) {
	tok := theme.TokensOf(c)
	ui.Column(c.Key("files-loading")).Fill().MinWidth(0).MinHeight(0).Center().
		Padding(theme.SpaceSection).Gap(theme.SpaceTight).Children(func() {
		spinner.Spinner(c.Key("spinner"), spinner.Options{
			Size:         spinner.Medium,
			ReduceMotion: reduced,
		}).AccessHidden(true)
		ui.Text(c, panelText(c, "threadPanelFilesLoading", nil)).
			FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).Role(ui.RoleStatus)
	})
}

func renderFilesErrorState(c *ui.Context, detail string) {
	tok := theme.TokensOf(c)
	ui.Column(c.Key("files-error")).Fill().MinWidth(0).MinHeight(0).Center().
		Padding(theme.SpaceSection).Gap(theme.SpaceMicro).Children(func() {
		ui.Icon(c, icons.CircleAlert()).Size(theme.IconDefault, theme.IconDefault).
			TextColor(tok.Status.Danger.Mark).AccessHidden(true)
		ui.Text(c, panelText(c, "threadPanelFilesErrorTitle", nil)).
			FontSize(tok.Typography.Body).FontWeight(500).TextColor(tok.Text.Primary)
		ui.Text(c, detail).FontSize(tok.Typography.Caption).
			TextColor(tok.Status.Danger.Text).TextAlign(ui.Center).Role(ui.RoleStatus)
	})
}

func renderFilesNoticeCard(
	c *ui.Context,
	icon *ui.SVG,
	title, meta, detail, docPath string,
	onOpenInTab func(string),
	secondaryAction func(),
	secondaryLabel string,
	reduced bool,
) {
	tok := theme.TokensOf(c)
	ui.Column(c.Key("files-notice-stage")).Fill().MinWidth(0).MinHeight(0).Center().
		Padding(theme.SpaceSection).Children(func() {
		box := ui.Column(c.Key("files-notice-card")).MaxWidth(360).MinWidth(0).Center().
			Padding(theme.SpacePanel).Gap(theme.SpaceTight).Radius(tok.Radius.Card).
			Border(theme.BorderWidthBase, tok.Border.Subtle).Background(tok.Surface.Subtle)
		if tok.Mode == theme.AppearanceBlack {
			box.Background(tok.Surface.Canvas)
		}
		box.Children(func() {
			if icon != nil {
				ui.Icon(c, icon).Size(theme.IconDefault, theme.IconDefault).
					TextColor(tok.Text.Muted).AccessHidden(true)
			}
			ui.Text(c, title).FontSize(tok.Typography.Body).FontWeight(600).
				TextColor(tok.Text.Primary).TextAlign(ui.Center)
			if meta != "" {
				ui.Text(c, meta).FontSize(tok.Typography.Micro).FontFeatures("tnum").
					TextColor(tok.Text.Muted).TextAlign(ui.Center)
			}
			if detail != "" {
				ui.Text(c, detail).FontSize(tok.Typography.Caption).
					TextColor(tok.Text.Secondary).TextAlign(ui.Center)
			}
			if secondaryAction != nil || (onOpenInTab != nil && docPath != "") {
				ui.Row(c.Key("notice-actions")).Wrap().Center().Gap(theme.SpaceTight).Padding(theme.SpaceMicro, 0, 0, 0).Children(func() {
					if secondaryAction != nil && secondaryLabel != "" {
						button.Button(c.Key("notice-secondary"), secondaryLabel, button.Options{
							Icon: icons.Code(),
							Style: button.Style{
								Variant:      button.Neutral,
								Size:         button.Small,
								ReduceMotion: reduced,
							},
						}).OnClick(secondaryAction)
					}
					if onOpenInTab != nil && docPath != "" {
						target := docPath
						cb := onOpenInTab
						button.Button(c.Key("notice-open-tab"), panelText(c, "threadPanelOpenInWorkspace", nil), button.Options{
							Icon: icons.SquareArrowOutUpLeft(),
							Style: button.Style{
								Variant:      button.Quiet,
								Size:         button.Small,
								ReduceMotion: reduced,
							},
						}).OnClick(func() { cb(target) })
					}
				})
			}
		})
	})
}
