package threadpanel

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	fileViewSubHeaderHeight float32 = 36
	fileViewMinBodyH        float32 = 160
	fileViewDefaultBodyH    float32 = 420
)

// FileViewState holds caller-owned state for one mounted standalone FileView
// workspace tab (Markdown, code, image, HTML preview, or binary notice). Its
// zero value is ready to use; call Close when retiring the state early.
type FileViewState struct {
	// Markdown retains the rich/source Markdown editor state.
	Markdown markdowneditor.State
	// Code retains the code editor buffer and cursor state.
	Code editor.State
	// ImageViewer retains the lightbox viewer state for image files.
	ImageViewer imageviewer.State
	// Scroll retains vertical scroll position for image and notice stages.
	Scroll ui.ScrollState

	fallbackPrefs   FilesPrefs
	editorMenu      filesEditorMenuBools
	mdRev           string
	hasMDRev        bool
	mdPath          string
	codeRev         string
	hasCodeRev      bool
	codePath        string
	lastCodeBuf     *editor.Buffer
	lastCodeVer     uint64
	autoSavePending bool
	autoSavePath    string
	autoSaveRev     string
	autoSaveKind    FileKind
	autoSaveDue     time.Time
	lastAutoSave    bool
	optionsMenuOpen bool
	pathMenuOpen    bool
	bodyHandle      ui.Handle
	lastBodyW       float32
	lastBodyH       float32
}

// Close releases transient image viewer overlays, pending auto-save timers,
// and retained code buffers held by FileViewState.
func (s *FileViewState) Close() {
	if s == nil {
		return
	}
	s.Markdown.Close()
	s.ImageViewer.Close()
	s.cancelAutoSave()
	s.Code.Buffer = nil
	s.lastCodeBuf = nil
	s.lastCodeVer = 0
	s.hasCodeRev = false
	s.codePath = ""
	s.codeRev = ""
	s.hasMDRev = false
	s.mdPath = ""
	s.mdRev = ""
	s.optionsMenuOpen = false
	s.pathMenuOpen = false
}

func (s *FileViewState) applyEditorPrefs(prefs *FilesPrefs) {
	if prefs == nil {
		return
	}
	applyEditorStatePrefs(&s.Code, prefs.Editor)
	applyEditorStatePrefs(s.Markdown.SourceState(), prefs.Editor)
}

func (s *FileViewState) cancelAutoSave() {
	s.autoSavePending = false
	s.autoSavePath = ""
	s.autoSaveRev = ""
	s.autoSaveKind = FileKindAuto
	s.autoSaveDue = time.Time{}
}

func (s *FileViewState) scheduleAutoSave(c *ui.Context, autoSave bool, docPath, docRev string, kind FileKind, dirty, canSave bool) {
	if !autoSave || !canSave || docPath == "" || !dirty {
		s.cancelAutoSave()
		return
	}
	s.autoSavePending = true
	s.autoSavePath = docPath
	s.autoSaveRev = docRev
	s.autoSaveKind = kind
	s.autoSaveDue = c.Now().Add(filesAutoSaveDelay)
	c.After(filesAutoSaveDelay)
}

// reconcileAutoSave validates any armed debounce timer against the current
// snapshot's path, revision, kind, and write capability, cancelling stale
// intents so an older draft never overwrites a newer host revision.
func (s *FileViewState) reconcileAutoSave(c *ui.Context, autoSave bool, docPath, docRev string, kind FileKind, dirty, canSave bool, flush func()) {
	if !autoSave || !canSave {
		s.cancelAutoSave()
		s.lastAutoSave = autoSave
		return
	}
	if s.autoSavePending && (s.autoSavePath != docPath || s.autoSaveRev != docRev || s.autoSaveKind != kind) {
		// Target path, revision, or mode changed before debounce elapsed: cancel
		// auto-save while keeping the user's dirty draft intact for explicit save.
		s.cancelAutoSave()
	}
	if !s.lastAutoSave && dirty && !s.autoSavePending {
		// Turning AutoSave on for an already-dirty document only arms if the
		// draft matches the current host revision.
		matchesRev := (kind == FileKindMarkdown && s.hasMDRev && s.mdPath == docPath && s.mdRev == docRev) ||
			(kind != FileKindMarkdown && s.hasCodeRev && s.codePath == docPath && s.codeRev == docRev)
		if matchesRev {
			s.scheduleAutoSave(c, autoSave, docPath, docRev, kind, true, canSave)
		}
	} else if s.autoSavePending {
		if !dirty {
			s.cancelAutoSave()
		} else if now := c.Now(); !now.Before(s.autoSaveDue) {
			s.cancelAutoSave()
			if flush != nil {
				flush()
			}
		} else {
			c.After(s.autoSaveDue.Sub(now))
		}
	}
	s.lastAutoSave = autoSave
}

// FileViewOptions configures standalone workspace document rendering, persistent
// preferences, and host callbacks for FileView.
type FileViewOptions struct {
	// Prefs optionally supplies caller-owned persistent editor and preview
	// preferences shared across FilesPanel and FileView. When nil, FileView
	// uses an internal per-state fallback.
	Prefs *FilesPrefs
	// OnPrefsChange reports updated persistent FilesPrefs snapshots after user
	// editor, auto-save, or preview/source preference toggles.
	OnPrefsChange func(FilesPrefs)
	// RootPath optionally supplies the workspace root path for Copy Path actions.
	RootPath string
	// MissingPath is shown as secondary context when doc is nil.
	MissingPath string
	// OriginSource optionally tags image lightbox transitions (defaults to "threadpanel-file-view").
	OriginSource string
	// OriginItem optionally tags the lightbox item ID (defaults to doc.Path).
	OriginItem string
	// ReadOnly disables editing and save actions even when doc.ReadOnly is false.
	ReadOnly bool
	// ReduceMotion additionally disables optional view transitions.
	ReduceMotion bool
	// CodeStyle optionally overrides the code editor syntax palette.
	CodeStyle codeblock.CodeStyle
	// ColorMode optionally overrides syntax color mode.
	ColorMode codeblock.CodeColorMode
	// OnChange fires when editable Markdown or code text changes.
	OnChange func(path, content string)
	// OnSave fires when the user saves or debounced AutoSave flushes edits.
	OnSave func(path, content string)
	// OnCopyPath optionally observes clipboard writes from the path Copy menu.
	OnCopyPath func(value string)
	// RenderHTML optionally renders custom HTML preview content when PreviewMode is true.
	RenderHTML func(doc FileDocument)
}

// FileView renders a single promoted workspace file tab (Markdown with a single
// unified 36-DIP header, or Code/Image/HTML/Binary with a 36-DIP sub-header),
// sharing editor preferences, auto-save debounce, status guards, and language
// detection with FilesPanel. Supply a retained, non-nil state per open file tab.
func FileView(c *ui.Context, state *FileViewState, doc *FileDocument, o FileViewOptions) ui.Element {
	if state == nil {
		panic("threadpanel: FileView requires a non-nil *FileViewState")
	}
	tok := theme.TokensOf(c)
	reduced := motion.Reduced(c, o.ReduceMotion)

	if doc == nil {
		state.cancelAutoSave()
		return ui.Column(c.Key("file-view-missing")).Fill().Center().
			Padding(theme.SpaceSection).Gap(theme.SpaceMicro).Children(func() {
			ui.Text(c, panelText(c, "threadPanelFileNotFound", nil)).
				FontSize(tok.Typography.Body).TextColor(tok.Text.Secondary)
			if o.MissingPath != "" {
				ui.Text(c, o.MissingPath).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
			}
		})
	}

	// Guard transient, error, and oversized snapshots before allocating editors.
	if doc.Loading {
		state.cancelAutoSave()
		return ui.Column(c.Key("file-view-loading")).Fill().MinWidth(0).MinHeight(0).Children(func() {
			renderFilesLoadingState(c, reduced)
		})
	}
	if doc.Error != "" {
		state.cancelAutoSave()
		return ui.Column(c.Key("file-view-error")).Fill().MinWidth(0).MinHeight(0).Children(func() {
			renderFilesErrorState(c, doc.Error)
		})
	}
	if doc.TooLarge {
		state.cancelAutoSave()
		return ui.Column(c.Key("file-view-large")).Fill().MinWidth(0).MinHeight(0).Children(func() {
			renderFilesNoticeCard(c, icons.FileWarning(),
				panelText(c, "threadPanelFilesTooLargeTitle", nil),
				joinMiddleDot(pathcore.LiteralBase(doc.Path), doc.SizeLabel),
				panelText(c, "threadPanelFilesTooLargeDetail", nil),
				doc.Path, nil, nil, "", reduced)
		})
	}

	kind := ResolveFileKind(doc.Path, doc.Kind)
	if doc.Binary {
		kind = FileKindBinary
	}
	prefs := o.Prefs
	if prefs == nil {
		prefs = &state.fallbackPrefs
	}
	readOnly := o.ReadOnly || doc.ReadOnly
	palette := icons.NewFileTypePalette(tok, tok.Text.Muted)
	name, dir := pathcore.SplitDisplayPath(doc.Path)
	if name == "" {
		name = doc.Path
	}

	if kind == FileKindMarkdown {
		return renderFileViewMarkdown(c, state, prefs, doc, o, palette, name, dir, readOnly, reduced)
	}
	return renderFileViewStandard(c, state, prefs, doc, o, kind, palette, name, dir, readOnly, reduced)
}

func observeFileViewBounds(c *ui.Context, state *FileViewState, el ui.Element, hasSubHeader bool) (float32, float32) {
	el.Bind(&state.bodyHandle)
	services := c.Services()
	el.Draw(func(_ *ui.Painter, r ui.Rect) {
		hChanged := isFinitePositive(r.H) && math.Abs(float64(r.H-state.lastBodyH)) > 0.5
		wChanged := isFinitePositive(r.W) && math.Abs(float64(r.W-state.lastBodyW)) > 0.5
		if hChanged || wChanged {
			if isFinitePositive(r.H) {
				state.lastBodyH = r.H
			}
			if isFinitePositive(r.W) {
				state.lastBodyW = r.W
			}
			services.Invalidate()
		}
	})
	h := state.bodyHandle.Bounds(c).H
	w := state.bodyHandle.Bounds(c).W
	if !isFinitePositive(h) {
		h = state.lastBodyH
	}
	if !isFinitePositive(h) {
		_, winH := c.Size()
		inset := float32(72)
		if hasSubHeader {
			inset += fileViewSubHeaderHeight
		}
		if winH > inset {
			h = winH - inset
		} else {
			h = fileViewDefaultBodyH
		}
	}
	if !isFinitePositive(w) {
		w = state.lastBodyW
	}
	if !isFinitePositive(w) {
		w, _ = c.Size()
	}
	return max(fileViewMinBodyH, h), w
}

func renderFileViewMarkdown(
	c *ui.Context,
	state *FileViewState,
	prefs *FilesPrefs,
	doc *FileDocument,
	o FileViewOptions,
	palette icons.FileTypePalette,
	name, dir string,
	readOnly, reduced bool,
) ui.Element {
	tok := theme.TokensOf(c)
	docPath := doc.Path
	docRev := doc.Revision
	canSave := !readOnly && o.OnSave != nil

	if !state.hasMDRev || state.mdPath != docPath || state.mdRev != docRev {
		if !state.hasMDRev || state.mdPath != docPath || !state.Markdown.Dirty() {
			state.Markdown.SetMarkdown(doc.Content)
			state.mdPath = docPath
			state.mdRev = docRev
			state.hasMDRev = true
			state.cancelAutoSave()
		}
	}
	state.applyEditorPrefs(prefs)

	var saveMD func(string)
	if canSave {
		onSave := o.OnSave
		saveMD = func(md string) {
			state.cancelAutoSave()
			onSave(docPath, md)
			if state.Markdown.Markdown() == md {
				state.Markdown.MarkSaved()
				state.mdPath = docPath
				state.mdRev = docRev
				state.hasMDRev = true
			}
		}
	}

	state.reconcileAutoSave(c, prefs.AutoSave, docPath, docRev, FileKindMarkdown, state.Markdown.Dirty(), canSave, func() {
		if saveMD != nil {
			saveMD(state.Markdown.Markdown())
		}
	})

	autoSaveActive := prefs.AutoSave && canSave
	dirtyMD := !readOnly && state.Markdown.Dirty()
	root := ui.Column(c.Key("file-view")).Fill().MinWidth(0).MinHeight(0).Clip()
	fullH, _ := observeFileViewBounds(c, state, root, false)
	root.Children(func() {
		markdowneditor.MarkdownEditor(c.Key("file-view-md"), &state.Markdown, markdowneditor.Options{
			Label:             docPath,
			Frameless:         true,
			HideStatus:        true,
			Height:            fullH,
			ReadOnly:          readOnly,
			CodeStyle:         o.CodeStyle,
			ColorMode:         o.ColorMode,
			ReduceMotion:      reduced,
			HideSaveWhenClean: true,
			AutoSave:          autoSaveActive,
			Leading: func() {
				idRow := ui.Row(c.Key("file-view-md-leading")).Shrink(1).MinWidth(0).AlignItems(ui.Center).
					Gap(theme.SpaceMicro).Tooltip(docPath)
				idRow.Children(func() {
					palette.DrawFile(c, docPath, theme.IconSmall, theme.Tint{})
					ui.Text(c, name).FontSize(tok.Typography.Caption).FontWeight(600).
						TextColor(tok.Text.Primary).SingleLine().Ellipsis("…").MinWidth(0).Shrink(1)
					if dir != "" {
						ui.Text(c, dir).FontSize(tok.Typography.Caption).
							TextColor(tok.Text.Muted).SingleLine().Ellipsis("…").MinWidth(0).Shrink(2)
					}
					if dirtyMD && !autoSaveActive {
						badge.Badge(c.Key("dirty"), badge.Options{
							Dot:   true,
							Tone:  badge.BadgeWarning,
							Label: panelText(c, "threadPanelFilesUnsaved", nil),
						}).Size(6, 6)
					}
				})
				attachFileViewPathContextMenu(c, idRow, state, o.RootPath, docPath, o.OnCopyPath)
			},
			TrailingActions: func() {
				c.Key("file-view-md-options-divider")
				divider.Divider(c, divider.Options{
					Orientation: ui.Vertical,
					Hairline:    true,
					Length:      16,
					Decorative:  true,
				}).Margin(0, theme.SpaceHairline)
				renderFileViewOptionsMenu(c, state, prefs, o.OnPrefsChange, canSave, reduced)
			},
			OnChange: func(md string) {
				if autoSaveActive && state.hasMDRev && state.mdPath == docPath && state.mdRev == docRev {
					state.scheduleAutoSave(c, prefs.AutoSave, docPath, docRev, FileKindMarkdown, state.Markdown.Dirty(), canSave)
				}
				if !readOnly && o.OnChange != nil {
					o.OnChange(docPath, md)
				}
			},
			OnSave: saveMD,
		})
	})
	return root
}

func renderFileViewStandard(
	c *ui.Context,
	state *FileViewState,
	prefs *FilesPrefs,
	doc *FileDocument,
	o FileViewOptions,
	kind FileKind,
	palette icons.FileTypePalette,
	name, dir string,
	readOnly, reduced bool,
) ui.Element {
	tok := theme.TokensOf(c)
	docPath := doc.Path
	docRev := doc.Revision
	canSave := !readOnly && o.OnSave != nil

	// Decide the active viewer once so buffer sync, header controls, and body stay aligned.
	previewMode := prefs.PreviewMode()
	canPreviewImage := kind == FileKindImage && doc.Image != nil
	canPreviewHTML := kind == FileKindHTML && o.RenderHTML != nil
	showsPreview := (canPreviewImage && previewMode) || (canPreviewHTML && previewMode)
	showCode := kind == FileKindCode || (!showsPreview && (kind == FileKindImage || kind == FileKindHTML) && doc.Content != "")
	dualToggle := (canPreviewImage || canPreviewHTML) && doc.Content != ""

	if showCode {
		if !state.hasCodeRev || state.codePath != docPath || state.codeRev != docRev || state.Code.Buffer == nil {
			if !state.hasCodeRev || state.codePath != docPath || state.Code.Buffer == nil || !state.Code.Buffer.Modified() {
				buf := editor.NewBuffer(doc.Content)
				if lang := resolveCodeLanguage(docPath, doc.Language); lang != nil {
					buf.SetLanguage(lang)
				}
				buf.MarkSaved()
				state.Code.Buffer = buf
				state.codePath = docPath
				state.codeRev = docRev
				state.hasCodeRev = true
				state.lastCodeBuf = buf
				state.lastCodeVer = buf.Version()
				state.cancelAutoSave()
			}
		}
		state.applyEditorPrefs(prefs)
	} else {
		state.cancelAutoSave()
	}

	var saveCode func()
	if showCode && canSave {
		onSave := o.OnSave
		saveCode = func() {
			if state.Code.Buffer == nil {
				return
			}
			buf := state.Code.Buffer
			ver := buf.Version()
			body := buf.String()
			state.cancelAutoSave()
			onSave(docPath, body)
			if state.Code.Buffer == buf && buf.Version() == ver {
				buf.MarkSaved()
				state.codePath = docPath
				state.codeRev = docRev
				state.hasCodeRev = true
				state.lastCodeBuf = buf
				state.lastCodeVer = buf.Version()
			}
		}
	}

	if showCode {
		dirtyNow := state.Code.Buffer != nil && state.Code.Buffer.Modified()
		state.reconcileAutoSave(c, prefs.AutoSave, docPath, docRev, kind, dirtyNow, canSave, saveCode)
	}

	autoSaveActive := prefs.AutoSave && canSave
	dirty := showCode && !readOnly && state.Code.Buffer != nil && state.Code.Buffer.Modified()
	editableCode := showCode && !readOnly
	showCodeSave := editableCode && canSave && !autoSaveActive && dirty

	return ui.Column(c.Key("file-view")).Fill().MinWidth(0).MinHeight(0).Children(func() {
		ui.Row(c.Key("file-view-bar")).FillWidth().Height(fileViewSubHeaderHeight).Shrink(0).MinWidth(0).
			Padding(0, theme.SpaceTight).Gap(theme.SpaceMicro).AlignItems(ui.Center).
			Background(tok.Surface.Subtle).
			BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(seamColor(tok)).Children(func() {
			idRow := ui.Row(c.Key("file-view-identity")).Shrink(1).MinWidth(0).AlignItems(ui.Center).
				Gap(theme.SpaceMicro).Tooltip(docPath)
			idRow.Children(func() {
				palette.DrawFile(c, docPath, theme.IconSmall, theme.Tint{})
				ui.Text(c, name).FontSize(tok.Typography.Caption).FontWeight(600).
					TextColor(tok.Text.Primary).SingleLine().Ellipsis("…").MinWidth(0).Shrink(1)
				if dir != "" {
					ui.Text(c, dir).FontSize(tok.Typography.Caption).
						TextColor(tok.Text.Muted).SingleLine().Ellipsis("…").MinWidth(0).Shrink(2)
				}
				if dirty && !autoSaveActive {
					badge.Badge(c.Key("dirty"), badge.Options{
						Dot:   true,
						Tone:  badge.BadgeWarning,
						Label: panelText(c, "threadPanelFilesUnsaved", nil),
					}).Size(6, 6)
				}
			})
			attachFileViewPathContextMenu(c, idRow, state, o.RootPath, docPath, o.OnCopyPath)

			ui.Box(c).Grow(1).MinWidth(0).AccessHidden(true)

			if editableCode {
				canUndo := state.Code.Buffer != nil && state.Code.Buffer.CanUndo()
				canRedo := state.Code.Buffer != nil && state.Code.Buffer.CanRedo()
				undoLabel := panelText(c, "markdownEditorUndo", nil)
				undoTip := undoLabel + " (" + filesShortcutHint("⌘Z", "Ctrl+Z") + ")"
				button.IconButton(c.Key("code-undo"), undoLabel, icons.Undo2(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					Disabled:     !canUndo,
					ReduceMotion: reduced,
				}).KeepFocus().Tooltip(undoTip).Description(undoTip).
					KeyShortcuts(ui.Cmd, ui.KeyZ).
					OnClick(func() {
						if !state.Code.Run(editor.Undo) && state.Code.Buffer != nil {
							state.Code.Buffer.Undo()
						}
					})
				redoLabel := panelText(c, "markdownEditorRedo", nil)
				redoTip := redoLabel + " (" + filesShortcutHint("⇧⌘Z", "Ctrl+Shift+Z") + ")"
				button.IconButton(c.Key("code-redo"), redoLabel, icons.Redo2(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					Disabled:     !canRedo,
					ReduceMotion: reduced,
				}).KeepFocus().Tooltip(redoTip).Description(redoTip).
					KeyShortcuts(ui.Cmd|ui.Shift, ui.KeyZ).
					OnClick(func() {
						if !state.Code.Run(editor.Redo) && state.Code.Buffer != nil {
							state.Code.Buffer.Redo()
						}
					})
				if showCodeSave || dualToggle || showCode {
					c.Key("code-divider")
					divider.Divider(c, divider.Options{
						Orientation: ui.Vertical,
						Hairline:    true,
						Length:      16,
						Decorative:  true,
					}).Margin(0, theme.SpaceHairline)
				}
			}
			if showCodeSave && saveCode != nil {
				saveLabel := panelText(c, "threadPanelFilesSave", nil)
				saveTip := saveLabel + " (" + filesShortcutHint("⌘S", "Ctrl+S") + ")"
				button.IconButton(c.Key("save-code"), saveLabel, icons.Save(), button.Style{
					Variant:      button.Primary,
					Size:         button.Compact,
					ReduceMotion: reduced,
				}).KeepFocus().Tooltip(saveTip).Description(saveTip).
					KeyShortcuts(ui.Cmd, ui.KeyS).
					OnClick(saveCode)
			}
			if dualToggle {
				lbl := panelText(c, "threadPanelFilesViewSource", nil)
				ic := icons.Code()
				if !previewMode {
					lbl = panelText(c, "threadPanelFilesViewPreview", nil)
					ic = icons.Eye()
				}
				button.IconButton(c.Key("toggle-preview"), lbl, ic, button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					Selected:     !previewMode,
					ReduceMotion: reduced,
				}).KeepFocus().Tooltip(lbl).OnClick(func() {
					prefs.DisablePreview = !prefs.DisablePreview
					notifyFilesPrefsChange(o.OnPrefsChange, prefs)
				})
			}
			if showCode {
				renderFileViewOptionsMenu(c, state, prefs, o.OnPrefsChange, canSave, reduced)
			}
		})

		body := ui.Column(c.Key("file-view-body")).FillWidth().Grow(1).MinWidth(0).MinHeight(0).Clip()
		bodyH, bodyW := observeFileViewBounds(c, state, body, true)
		body.Children(func() {
			switch {
			case kind == FileKindBinary:
				ui.Column(c.Key("file-view-bin")).Fill().Center().Padding(theme.SpaceSection).Gap(theme.SpaceMicro).Children(func() {
					ui.Icon(c, icons.Binary()).Size(theme.IconDefault, theme.IconDefault).TextColor(tok.Text.Muted).AccessHidden(true)
					ui.Text(c, panelText(c, "threadPanelFilesBinaryTitle", nil)).
						FontSize(tok.Typography.Body).FontWeight(600).TextColor(tok.Text.Primary)
					if doc.SizeLabel != "" {
						ui.Text(c, doc.SizeLabel).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).FontFeatures("tnum")
					}
				})
			case showsPreview && kind == FileKindImage:
				thumbW := min(float32(640), max(float32(200), bodyW-2*theme.SpaceSection))
				thumbH := min(float32(460), max(float32(160), bodyH-112))
				src := o.OriginSource
				if src == "" {
					src = "threadpanel-file-view"
				}
				itemID := o.OriginItem
				if itemID == "" {
					itemID = docPath
				}
				ui.Scroll(c.Key("img-scroll")).TrackScroll(&state.Scroll).Fill().MinWidth(0).MinHeight(0).Children(func() {
					ui.Column(c.Key("img-stage")).FillWidth().MinHeight(bodyH).Center().
						Padding(theme.SpaceSection).Gap(theme.SpaceTight).Children(func() {
						imageviewer.Thumbnail(c.Key("img-thumb"), &state.ImageViewer, imageviewer.Item{
							Origin:   imageviewer.Origin{Source: src, Item: itemID},
							Image:    doc.Image,
							Title:    name,
							Caption:  doc.ImageCaption,
							Metadata: doc.ImageMetadata,
						}, imageviewer.ThumbnailOptions{
							Width:        thumbW,
							Height:       thumbH,
							Fit:          ui.Contain,
							ReduceMotion: reduced,
						})
						if doc.ImageCaption != "" {
							ui.Text(c, doc.ImageCaption).FontSize(tok.Typography.Caption).TextColor(tok.Text.Secondary)
						}
					})
				})
				imageviewer.Viewer(c.Key("img-viewer"), &state.ImageViewer, imageviewer.Options{ReduceMotion: reduced})
			case showsPreview && kind == FileKindHTML:
				o.RenderHTML(*doc)
			case showCode:
				renderFileViewCodeEditor(c, state, prefs, doc, o, kind, bodyH, readOnly, canSave, saveCode)
			case kind == FileKindImage:
				renderFilesNoticeCard(c, icons.Image(),
					panelText(c, "threadPanelFilesImageUnavailable", nil),
					joinMiddleDot(name, joinMiddleDot(doc.ImageMetadata, doc.SizeLabel)),
					"", "", nil, nil, "", reduced)
			default:
				renderFilesNoticeCard(c, icons.Globe(),
					panelText(c, "threadPanelFilesHTMLNoticeTitle", nil),
					joinMiddleDot(name, doc.SizeLabel),
					panelText(c, "threadPanelFilesHTMLNoticeDetail", nil),
					"", nil, nil, "", reduced)
			}
		})
	})
}

func renderFileViewCodeEditor(
	c *ui.Context,
	state *FileViewState,
	prefs *FilesPrefs,
	doc *FileDocument,
	o FileViewOptions,
	kind FileKind,
	bodyH float32,
	readOnly, canSave bool,
	saveCode func(),
) {
	state.Code.ReadOnly = readOnly
	docPath := doc.Path
	docRev := doc.Revision
	codeeditor.CodeEditor(c.Key("file-view-code"), &state.Code, codeeditor.Options{
		Label:      docPath,
		Frameless:  true,
		HideHeader: true,
		HideStatus: true,
		Height:     bodyH,
		Style:      o.CodeStyle,
		ColorMode:  o.ColorMode,
		OnSave:     saveCode,
	})
	if state.Code.Buffer != nil && (state.Code.Buffer != state.lastCodeBuf || state.Code.Buffer.Version() != state.lastCodeVer) {
		state.lastCodeBuf = state.Code.Buffer
		state.lastCodeVer = state.Code.Buffer.Version()
		if !readOnly {
			if prefs.AutoSave && canSave && state.hasCodeRev && state.codePath == docPath && state.codeRev == docRev {
				state.scheduleAutoSave(c, prefs.AutoSave, docPath, docRev, kind, state.Code.Buffer.Modified(), canSave)
			}
			if o.OnChange != nil {
				o.OnChange(docPath, state.Code.Buffer.String())
			}
		}
	}
}

func renderFileViewOptionsMenu(c *ui.Context, state *FileViewState, prefs *FilesPrefs, onPrefsChange func(FilesPrefs), showAutoSave, reduced bool) {
	groups := buildFilesEditorOptionGroups(c, &prefs.AutoSave, &prefs.Editor, &state.editorMenu, showAutoSave)
	lbl := panelText(c, "threadPanelFilesOptions", nil)
	menu.DropdownMenu(c.Key("file-view-options"), &state.optionsMenuOpen, groups, menu.Options{
		Label:     lbl,
		Placement: menu.MenuBelowEnd,
		MaxHeight: 480,
		Trigger: button.Options{
			Icon: icons.Ellipsis(),
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				IconOnly:     true,
				ReduceMotion: reduced,
			},
		},
		OnAction: func(id string) {
			if handleFilesEditorOptionAction(id, &prefs.AutoSave, &prefs.Editor, &state.editorMenu, state.cancelAutoSave, func() {
				state.applyEditorPrefs(prefs)
			}) {
				notifyFilesPrefsChange(onPrefsChange, prefs)
			}
		},
	}).Tooltip(lbl)
}

func attachFileViewPathContextMenu(c *ui.Context, target ui.Element, state *FileViewState, rootPath, docPath string, onCopy func(string)) {
	if docPath == "" {
		return
	}
	services := c.Services()
	groups := []menu.MenuGroup{
		{ID: "copy", Items: []menu.Entry{copyPathMenuEntry(c, docPath, false)}},
	}
	menu.ContextMenu(c.Key("file-view-path-ctx"), target, &state.pathMenuOpen, groups, menu.ContextMenuOptions{
		Title: pathcore.LiteralBase(docPath),
		Label: panelText(c, "threadPanelCopy", nil),
		OnAction: func(id string) {
			handleCopyPathAction(services, id, rootPath, docPath, onCopy)
		},
	})
}
