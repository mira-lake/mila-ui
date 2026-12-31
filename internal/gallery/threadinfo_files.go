package gallery

import (
	"context"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

const galleryFilesSampleSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="320" height="160" viewBox="0 0 320 160" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
  <rect x="20" y="42" width="76" height="76" rx="10"/>
  <rect x="122" y="26" width="76" height="108" rx="10"/>
  <rect x="224" y="42" width="76" height="76" rx="10"/>
  <path d="M96 80h26M198 80h26"/>
  <path d="M114 72l8 8-8 8M216 72l8 8-8 8"/>
  <line x1="36" y1="68" x2="78" y2="68"/>
  <line x1="36" y1="86" x2="68" y2="86"/>
  <line x1="138" y1="56" x2="180" y2="56"/>
  <line x1="138" y1="74" x2="180" y2="74"/>
  <line x1="138" y1="92" x2="168" y2="92"/>
  <line x1="240" y1="68" x2="282" y2="68"/>
  <line x1="240" y1="86" x2="272" y2="86"/>
</svg>`

const galleryFilesSampleHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>Workspace Summary</title>
</head>
<body>
  <main>
    <h1>Workspace Summary</h1>
    <p>Sample HTML preview rendered inside the embedded file viewer.</p>
  </main>
</body>
</html>
`

type galleryFileEntry struct {
	path          string
	revision      int
	discards      int
	content       string
	draft         *string
	language      string
	sizeLabel     string
	imageCaption  string
	imageMetadata string
	kind          filepanel.Kind
	image         ui.ImageSource
	binary        bool
	modified      bool
	readOnly      bool
}

func (rec *galleryFileEntry) changed() bool {
	return rec.modified || rec.draft != nil
}

type threadInfoFilesModel struct {
	State      filepanel.State
	Prefs      filepanel.Prefs
	panelPrefs filepanel.Prefs
	lastPrefs  filepanel.Prefs
	closeHold  []string
	WidthMode  *ui.Signal[string]
	ReadOnly   *ui.Signal[bool]
	ActivePath string
	Feedback   *ui.Signal[string]
	rev        *ui.Signal[uint64]
	openFiles  []string
	document   *filepanel.Document
	files      map[string]*galleryFileEntry
	tree       []*filetree.FileNode
	inited     bool
}

func (m *threadInfoFilesModel) pausesActiveAutoSave() bool {
	return m.ActivePath != "" && slices.Contains(m.closeHold, m.ActivePath)
}

func (m *threadInfoFilesModel) syncPanelPrefs() {
	if m.Prefs != m.lastPrefs {
		m.panelPrefs = m.Prefs
		m.lastPrefs = m.Prefs
	}
	if m.pausesActiveAutoSave() {
		m.panelPrefs.AutoSave = false
	} else {
		m.panelPrefs.AutoSave = m.Prefs.AutoSave
	}
}

func (m *threadInfoFilesModel) close() {
	if m == nil {
		return
	}
	m.closeHold = nil
	m.syncPanelPrefs()
	m.State.Reset()
}

func (m *threadInfoFilesModel) init() {
	if m.inited {
		return
	}
	m.inited = true
	m.WidthMode = ui.NewSignal("wide")
	m.ReadOnly = ui.NewSignal(false)
	m.Feedback = ui.NewSignal("")
	svgImg, _ := ui.ParseSVG([]byte(galleryFilesSampleSVG))
	m.files = map[string]*galleryFileEntry{
		"README.md": {
			path:      "README.md",
			revision:  1,
			language:  "markdown",
			sizeLabel: "1.4 KB",
			content:   "---\ntitle: Session Files\nowner: ui-core\n---\n\n# Session Files Panel\n\nBrowse workspace directories and edit documents directly beside a conversation.\n\n- **Rich Markdown** editing with frontmatter preservation.\n- **Syntax-highlighted source** editing via `ui/codeeditor`.\n- **Preview toggles** for `.svg` and `.html` assets.\n\n```go\nkind := filepanel.ResolveKind(\"README.md\", filepanel.KindAuto)\n```\n",
		},
		"docs/matrix.md": {
			path:      "docs/matrix.md",
			revision:  1,
			language:  "markdown",
			sizeLabel: "0.8 KB",
			modified:  true,
			content:   "# Layout Matrix\n\nPipe tables preserve exact Markdown fidelity in source mode.\n\n| Mode | Width | Tree placement |\n| --- | --- | --- |\n| Wide | >= 520 DIP | Docked 220 DIP right rail |\n| Narrow | < 520 DIP | Right overlay drawer |\n",
		},
		"internal/review/view.go": {
			path:      "internal/review/view.go",
			revision:  1,
			language:  "go",
			sizeLabel: "0.5 KB",
			modified:  true,
			content:   "package review\n\n// MarkViewed binds viewed state to the file's revision token.\nfunc MarkViewed(path, rev string) bool {\n\tif path == \"\" || rev == \"\" {\n\t\treturn false\n\t}\n\treturn store.SetRevision(path, rev)\n}\n",
		},
		"internal/review/inspector/reading/path_formatter.go": {
			path:      "internal/review/inspector/reading/path_formatter.go",
			revision:  1,
			language:  "go",
			sizeLabel: "0.4 KB",
			content:   "package reading\n\n// FormatDisplayPath shortens deep parent segments while preserving the file name.\nfunc FormatDisplayPath(rel string) string {\n\treturn rel\n}\n",
		},
		"assets/diagram.svg": {
			path:          "assets/diagram.svg",
			revision:      1,
			kind:          filepanel.KindImage,
			language:      "xml",
			sizeLabel:     "0.9 KB",
			imageCaption:  "Responsive panel layout diagram",
			imageMetadata: "320 × 160 · SVG",
			image:         svgImg,
			content:       galleryFilesSampleSVG,
		},
		"preview/summary.html": {
			path:      "preview/summary.html",
			revision:  1,
			kind:      filepanel.KindHTML,
			language:  "html",
			sizeLabel: "0.4 KB",
			content:   galleryFilesSampleHTML,
		},
		"assets/snapshot.bin": {
			path:      "assets/snapshot.bin",
			revision:  1,
			kind:      filepanel.KindBinary,
			sizeLabel: "2.4 MB",
			binary:    true,
			readOnly:  true,
		},
	}
	m.rebuildTree()
	m.selectFile("README.md")
	m.rev = ui.NewSignal(uint64(0))
}

func (m *threadInfoFilesModel) rebuildTree() {
	leaf := func(id, name, fp string) *filetree.FileNode {
		rec := m.files[fp]
		n := &filetree.FileNode{ID: id, Name: name, Path: fp}
		if rec != nil {
			n.Modified = rec.draft != nil
			n.ContainsChanges = rec.modified
			n.ReadOnly = rec.readOnly
			if rec.changed() {
				n.Status = "M"
				n.StatusTone = filetree.FileTreeStatusWarning
			}
		}
		return n
	}
	dirty := func(paths ...string) bool {
		for _, fp := range paths {
			if rec := m.files[fp]; rec != nil && rec.changed() {
				return true
			}
		}
		return false
	}
	m.tree = []*filetree.FileNode{
		leaf("readme", "README.md", "README.md"),
		{
			ID: "dir-docs", Name: "docs", Path: "docs", Directory: true, Loaded: true, Expanded: true,
			ContainsChanges: dirty("docs/matrix.md"),
			Children: []*filetree.FileNode{
				leaf("docs-matrix", "matrix.md", "docs/matrix.md"),
			},
		},
		{
			ID: "dir-internal", Name: "internal", Path: "internal", Directory: true, Loaded: true, Expanded: true,
			ContainsChanges: dirty("internal/review/view.go", "internal/review/inspector/reading/path_formatter.go"),
			Children: []*filetree.FileNode{
				{
					ID: "dir-review", Name: "review", Path: "internal/review", Directory: true, Loaded: true, Expanded: true,
					ContainsChanges: dirty("internal/review/view.go", "internal/review/inspector/reading/path_formatter.go"),
					Children: []*filetree.FileNode{
						leaf("review-view", "view.go", "internal/review/view.go"),
						{
							ID: "dir-inspector", Name: "inspector", Path: "internal/review/inspector", Directory: true, Loaded: true, Expanded: true,
							ContainsChanges: dirty("internal/review/inspector/reading/path_formatter.go"),
							Children: []*filetree.FileNode{
								{
									ID: "dir-reading", Name: "reading", Path: "internal/review/inspector/reading", Directory: true, Loaded: true, Expanded: true,
									ContainsChanges: dirty("internal/review/inspector/reading/path_formatter.go"),
									Children: []*filetree.FileNode{
										leaf("review-path-formatter", "path_formatter.go", "internal/review/inspector/reading/path_formatter.go"),
									},
								},
							},
						},
					},
				},
			},
		},
		{
			ID: "dir-assets", Name: "assets", Path: "assets", Directory: true, Loaded: true, Expanded: true,
			ContainsChanges: dirty("assets/diagram.svg"),
			Children: []*filetree.FileNode{
				leaf("assets-diagram", "diagram.svg", "assets/diagram.svg"),
				leaf("assets-snapshot", "snapshot.bin", "assets/snapshot.bin"),
			},
		},
		{
			ID: "dir-preview", Name: "preview", Path: "preview", Directory: true, Loaded: true, Expanded: true,
			ContainsChanges: dirty("preview/summary.html"),
			Children: []*filetree.FileNode{
				leaf("preview-summary", "summary.html", "preview/summary.html"),
			},
		},
	}
}

func (m *threadInfoFilesModel) selectFile(path string) {
	rec := m.files[path]
	if rec == nil || path == m.ActivePath {
		return
	}
	if !stringContains(m.openFiles, path) {
		m.openFiles = append(m.openFiles, path)
	}
	m.ActivePath = path
	m.document = rec.snapshot()
	m.syncPanelPrefs()
	if m.rev != nil {
		m.rev.Set(m.rev.Peek() + 1)
	}
	m.State.Refresh()
}

func (m *threadInfoFilesModel) closeFiles(paths []string) {
	nextActive := nextActiveAfterClose(m.openFiles, m.ActivePath, paths)
	kept := m.openFiles[:0]
	for _, fp := range m.openFiles {
		if !stringContains(paths, fp) {
			kept = append(kept, fp)
		}
	}
	clear(m.openFiles[len(kept):])
	m.openFiles = kept
	if !stringContains(m.openFiles, m.ActivePath) {
		m.ActivePath, m.document = "", nil
		m.State.SelectedPath = ""
		if nextActive != "" {
			m.selectFile(nextActive)
			return
		}
	}
	m.syncPanelPrefs()
	if m.rev != nil {
		m.rev.Set(m.rev.Peek() + 1)
	}
	m.State.Refresh()
}

type filesClosePrompt struct {
	targets []string
	dirty   []string
}

func (m *threadInfoFilesModel) hasUnsaved(filePath string) bool {
	rec := m.files[filePath]
	if rec == nil || rec.readOnly || rec.binary {
		return false
	}
	if rec.draft != nil {
		return true
	}
	return filePath == m.ActivePath && m.State.HasUnsavedChanges(filePath)
}

func (m *threadInfoFilesModel) prepareClosePrompt(paths []string) (targets, dirty []string) {
	for _, fp := range paths {
		if !stringContains(m.openFiles, fp) || stringContains(targets, fp) {
			continue
		}
		targets = append(targets, fp)
		if m.hasUnsaved(fp) {
			dirty = append(dirty, fp)
		}
	}
	return targets, dirty
}

func (m *threadInfoFilesModel) discardAndClose(targets, dirty []string) {
	discarded := 0
	lastPath := ""
	for _, fp := range dirty {
		rec := m.files[fp]
		if rec == nil {
			continue
		}
		if rec.draft != nil || fp == m.ActivePath {
			rec.draft = nil
			rec.discards++
			discarded++
			lastPath = fp
		}
	}
	m.rebuildTree()
	m.closeFiles(targets)
	switch discarded {
	case 0:
	case 1:
		m.Feedback.Set("discarded " + lastPath)
	default:
		m.Feedback.Set(fmt.Sprintf("discarded %d files", discarded))
	}
}

func (m *threadInfoFilesModel) saveAndClose(targets, dirty []string) bool {
	if m.ReadOnly.Peek() {
		for _, fp := range dirty {
			if rec := m.files[fp]; rec != nil && rec.draft != nil {
				return false
			}
		}
	}
	saved := 0
	lastPath := ""
	lastRev := 0
	for _, fp := range dirty {
		rec := m.files[fp]
		if rec == nil || rec.draft == nil {
			continue
		}
		m.save(fp, *rec.draft)
		saved++
		lastPath = fp
		lastRev = rec.revision
	}
	m.closeFiles(targets)
	switch saved {
	case 0:
	case 1:
		m.Feedback.Set(fmt.Sprintf("saved %s (r%d)", lastPath, lastRev))
	default:
		m.Feedback.Set(fmt.Sprintf("saved %d files", saved))
	}
	return true
}

func (m *threadInfoFilesModel) closeConfirmDialog() func([]string) {
	c := ui.Current()
	tok := theme.TokensOf()
	open := ui.NewSignal(false)
	pending := ui.NewSignalFunc(&filesClosePrompt{}, func(a, b *filesClosePrompt) bool {
		return slices.Equal(a.targets, b.targets) && slices.Equal(a.dirty, b.dirty)
	})
	hidden := c.WindowHidden()
	releaseHold := func() {
		if len(m.closeHold) == 0 {
			return
		}
		m.closeHold = nil
		m.syncPanelPrefs()
		m.State.Refresh()
	}
	clearPrompt := func() {
		open.Set(false)
		pending.Set(&filesClosePrompt{})
		releaseHold()
	}
	ui.Watch(hidden.Get, func(hide, _ bool) {
		if hide {
			clearPrompt()
		}
	})
	ui.OnCleanup(func() {
		open.Set(false)
		pending.Set(&filesClosePrompt{})
		m.closeHold = nil
		m.syncPanelPrefs()
	})

	title := func() string {
		lang := c.Locale()
		p := pending.Get()
		if len(p.dirty) == 1 {
			name := path.Base(p.dirty[0])
			if name == "" || name == "." || name == "/" {
				name = p.dirty[0]
			}
			return galleryText(lang, "threadInfoFilesCloseSingleTitle", map[string]any{"name": name})
		}
		return galleryText(lang, "threadInfoFilesCloseMultiTitle", map[string]any{"count": len(p.dirty)})
	}
	desc := func() string {
		lang := c.Locale()
		if len(pending.Get().dirty) == 1 {
			return galleryText(lang, "threadInfoFilesCloseSingleDesc")
		}
		return galleryText(lang, "threadInfoFilesCloseMultiDesc")
	}

	surface.AlertDialog(open, surface.DialogOptions{
		Title:       title,
		Description: desc,
		Icon:        icons.TriangleAlert(),
		Width:       440,
		OnDismiss: func() {
			pending.Set(&filesClosePrompt{})
			releaseHold()
		},
	}, func() {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6)).Children(func() {
			ui.For(func() []string { return pending.Get().dirty }, func(fp string) string { return fp }, func(filePath string) {
				ui.Row().Key(filePath).Style(
					style.Width(style.Fill),
					style.MinWidth(0),
					style.Padding(8, 10),
					style.Gap(8),
					style.Align(style.Center),
					paintutil.ControlRadius(tok),
					paintutil.SurfaceInset(tok),
					paintutil.SubtleBorder(tok),
				).Tooltip(filePath).Children(func() {
					icons.DrawFileType(filePath, theme.IconSmall, theme.Tint{})
					ui.Text(filePath).Style(
						style.Grow(1),
						style.MinWidth(0),
						cardCaption(),
						theme.Style(func(t *theme.Tokens) style.Attr { return style.Font(t.Typography.MonoFont) }),
						style.SingleLine(true),
						style.Ellipsis("…"),
					)
				})
			})
		})
	}, func() {
		button.ActionGroup().Children(func() {
			button.Button(threadInfoLabel("FilesCloseDiscard"), button.Options{
				Style: button.Style{Variant: button.Danger, Size: button.Small},
			}).Key("discard").OnClick(func() {
				if !open.Peek() || hidden.Peek() {
					return
				}
				cur := pending.Peek()
				targets, dirty := slices.Clone(cur.targets), slices.Clone(cur.dirty)
				m.discardAndClose(targets, dirty)
				clearPrompt()
			})
			button.Button(threadInfoLabel("FilesCloseCancel"), button.Options{
				Style: button.Style{Variant: button.Neutral, Size: button.Small},
			}).Key("cancel").AutoFocus().OnClick(clearPrompt)
			button.Button(threadInfoLabel("FilesCloseSave"), button.Options{
				Style: button.Style{Variant: button.Primary, Size: button.Small},
			}).Key("save-close").Disabled(m.ReadOnly.Get).OnClick(func() {
				if !open.Peek() || hidden.Peek() {
					return
				}
				cur := pending.Peek()
				targets, dirty := slices.Clone(cur.targets), slices.Clone(cur.dirty)
				if m.saveAndClose(targets, dirty) {
					clearPrompt()
				}
			})
		})
	}, ui.NewScrollState())

	return func(paths []string) {
		targets, dirty := m.prepareClosePrompt(paths)
		if len(targets) == 0 {
			return
		}
		if len(dirty) == 0 {
			m.closeFiles(targets)
			return
		}
		m.closeHold = slices.Clone(dirty)
		m.syncPanelPrefs()
		m.State.Refresh()
		pending.Set(&filesClosePrompt{targets: targets, dirty: dirty})
		open.Set(true)
	}
}

// Keep the live editor on its saved revision. Only changes to the tree
// marker need publishing while typing.
func (m *threadInfoFilesModel) change(path, content string) {
	rec := m.files[path]
	if rec == nil || path != m.ActivePath || m.ReadOnly.Peek() || rec.readOnly || rec.binary {
		return
	}
	hadDraft := rec.draft != nil
	rec.draft = &content
	if content == rec.content {
		rec.draft = nil
	}
	if hadDraft != (rec.draft != nil) {
		m.rebuildTree()
		if m.rev != nil {
			m.rev.Set(m.rev.Peek() + 1)
		}
		m.State.Refresh()
	}
}

func (m *threadInfoFilesModel) save(filePath, content string) bool {
	rec := m.files[filePath]
	if rec == nil || m.ReadOnly.Peek() || rec.readOnly || rec.binary {
		return false
	}
	// Switching tabs can flush the outgoing document's pending auto-save.
	if filePath != m.ActivePath && (rec.draft == nil || *rec.draft != content) {
		return false
	}
	refreshTree := rec.draft != nil || !rec.modified
	rec.content = content
	rec.draft = nil
	rec.revision++
	rec.discards = 0
	rec.modified = true
	if strings.HasSuffix(strings.ToLower(rec.path), ".svg") {
		rec.image = nil
		if parsed, err := ui.ParseSVG([]byte(content)); err == nil && parsed != nil {
			rec.image = parsed
		}
	}
	if filePath == m.ActivePath {
		m.document = rec.snapshot()
	}
	if refreshTree {
		m.rebuildTree()
	}
	m.Feedback.Set(fmt.Sprintf("saved %s (r%d)", filePath, rec.revision))
	if m.rev != nil {
		m.rev.Set(m.rev.Peek() + 1)
	}
	m.State.Refresh()
	return true
}

func (rec *galleryFileEntry) snapshot() *filepanel.Document {
	doc := &filepanel.Document{
		Path: rec.path, Revision: fmt.Sprintf("r%d", rec.revision), Content: rec.content, Draft: rec.draft,
		Language: rec.language, SizeLabel: rec.sizeLabel, ImageCaption: rec.imageCaption,
		ImageMetadata: rec.imageMetadata, Kind: rec.kind, Image: rec.image, ReadOnly: rec.readOnly, Binary: rec.binary,
	}
	// Discard invalidates the retained session on reopen without counting
	// as a write or resetting other tabs.
	if rec.discards != 0 {
		doc.Revision += fmt.Sprintf(".%d", rec.discards)
	}
	// Empty text-backed previews still need a way to edit their source.
	if doc.Content == "" && (doc.Kind == filepanel.KindImage || doc.Kind == filepanel.KindHTML) {
		doc.Kind = filepanel.KindCode
	}
	if doc.Kind == filepanel.KindHTML {
		path := rec.path
		doc.RenderPreview = func() { renderThreadHTMLPreview(path) }
	}
	return doc
}

func renderThreadHTMLPreview(path string) {
	tok := theme.TokensOf()
	ui.Column().Key("gallery-html-preview").Style(style.Size(style.Fill), style.Align(style.Center), style.Justify(style.Center),
		style.Padding(theme.SpacePanel), paintutil.SurfaceInset(tok)).Children(func() {
		ui.Column().Key("card").Style(style.Width(style.Fill), style.MaxWidth(440), style.Padding(theme.SpacePanel),
			style.Gap(theme.SpaceTight), style.BorderWidth(theme.BorderWidthBase), theme.Style(func(t *theme.Tokens) style.Attr {
				bg := t.Surface.Raised
				if t.Mode == theme.AppearanceBlack {
					bg = t.Surface.Canvas
				}
				return style.Of(style.Radius(t.Radius.Card), style.BorderColor(t.Border.Base), style.Background(bg))
			})).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(theme.SpaceMicro)).Children(func() {
				ink := theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Muted })
				ui.Icon(icons.Globe()).Style(style.Size(theme.IconSmall), style.TextColor(ink)).AccessHidden(true)
				ui.Text(path).Style(paintutil.MicroSize(tok),
					style.TextColor(ink), style.Grow(1), style.SingleLine(true), style.Ellipsis("…"))
				badge.Text("HTML", badge.Options{Tone: func() badge.Tone { return badge.Accent }, Size: badge.Small, Decorative: true}).Key("tag")
			})
			ui.Text(threadInfoLabel("FilesPreviewHeading")).Style(style.FontWeight(600), theme.Style(func(t *theme.Tokens) style.Attr {
				return style.Of(style.FontSize(t.Typography.Title), style.TextColor(t.Text.Primary))
			}))
			ui.Text(threadInfoLabel("FilesPreviewBody")).Style(paintutil.SecondaryCaption(tok))
		})
	})
}

func (m *threadInfoFilesModel) data() filepanel.Data {
	return filepanel.Data{
		Tree: m.tree, RootPath: "/workspace/atlas", Document: m.document, OpenFiles: cloneStrings(m.openFiles),
	}
}

func (s *State) threadInfoFilesModel() *threadInfoFilesModel {
	if s.Browser.ModuleStageOnly {
		return &s.ThreadInfoFiles[1]
	}
	return &s.ThreadInfoFiles[0]
}

func (m *threadInfoFilesModel) width(available float32) float32 {
	if m.WidthMode.Get() == "narrow" {
		return 380
	}
	if available > 0 {
		return min(760, max(380, available-24))
	}
	return 760
}

func renderThreadInfoFilesPanel(m *threadInfoFilesModel, available, height float32) ui.Element {
	m.init()
	m.syncPanelPrefs()
	requestClose := m.closeConfirmDialog()
	return threadInfoFrame(available, height, true, m.width, func(_ func() float32) {
		var dataSig *ui.Signal[*filepanel.Data]
		ui.Watch(m.rev.Get, func(_, _ uint64) {
			m.syncPanelPrefs()
			next := new(m.data())
			if dataSig == nil {
				dataSig = ui.NewSignal(next)
			} else {
				dataSig.Set(next)
			}
		})
		filepanel.Panel(&m.State, dataSig, filepanel.Options{
			Prefs: &m.panelPrefs,
			OnPrefsChange: func(next filepanel.Prefs) {
				autoSave := m.Prefs.AutoSave
				m.Prefs = next
				if m.pausesActiveAutoSave() {
					m.Prefs.AutoSave = autoSave
				}
				m.lastPrefs = m.Prefs
				m.syncPanelPrefs()
			},
			ReadOnly: func() bool {
				m.syncPanelPrefs()
				return m.ReadOnly.Get()
			},
			OnSelectFile: m.selectFile,
			OnCloseFile:  func(fp string) { requestClose([]string{fp}) },
			OnCloseFiles: requestClose,
			OnOpenInTab:  func(fp string) { m.Feedback.Set("open in tab " + fp) },
			OnCopyPath:   func(value string) { m.Feedback.Set("copy " + value) },
			OnChange:     m.change,
			OnSave: func(req filepanel.SaveRequest, complete func(string, error)) {
				if !m.save(req.Path, req.Content) {
					complete("", context.Canceled)
					return
				}
				complete(fmt.Sprintf("r%d", m.files[req.Path].revision), nil)
			},
			OnLink: func(target string) { m.Feedback.Set("link " + target) },
		}).Key("thread-files")
	})
}

func (s *State) threadInfoFilesDetail() documentDetail {
	return s.threadInfoFilesModel().detail(s.locale)
}

func (m *threadInfoFilesModel) detail(locale string) documentDetail {
	m.init()
	stage := documentStage{
		HeadingInBody: true, DirectStage: true, ID: "files-panel", Title: threadInfoText(locale, "FilesTitle"),
		Preview: func(available float32) { renderThreadInfoFilesPanel(m, available, 580) },
		Settings: func() {
			language := ui.Current().Locale
			ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
				segmented.Segmented(m.WidthMode, func() []segmented.SegmentOption {
					lang := language()
					return []segmented.SegmentOption{
						{ID: "wide", Label: threadInfoText(lang, "FilesWidthWide")},
						{ID: "narrow", Label: threadInfoText(lang, "FilesWidthNarrow")},
					}
				}, segmented.Options{Label: threadInfoLabel("FilesWidthLabel"), Size: button.Small}).Key("files-width")
				checkbox.Checkbox(m.ReadOnly, checkbox.Options{Label: threadInfoLabel("FilesReadOnly")})
			})
		},
		Feedback: threadInfoFeedback("FilesFeedback", m.Feedback.Get),
	}
	return documentDetail{
		Stages: []documentStage{stage},
		Code:   compiledExample("FilePanel-01"),
	}
}

func threadInfoFilesCatalogEntry() CatalogEntry {
	return CatalogEntry{
		key:  "thread-info-files",
		Name: threadInfoText("zh-Hans", "FilesTitle"), ShortName: threadInfoText("zh-Hans", "FilesTitle"),
		Purpose:         threadInfoText("zh-Hans", "FilesPurpose"),
		PurposeKey:      "threadInfoFilesPurpose",
		NavigationGroup: "工作台与场景", NavigationModule: "会话面板", Category: "布局与容器",
		Topic: "file-panel", Guide: "file-panel",
		sourceFile: "threadinfo_files.go", Measure: MeasureWide, LivePreview: false, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.threadInfoFilesDetail() },
	}
}

func nextActiveAfterClose(openFiles []string, active string, closing []string) string {
	activeIdx := slices.Index(openFiles, active)
	if activeIdx >= 0 && stringContains(closing, active) {
		for _, fp := range openFiles[activeIdx+1:] {
			if !stringContains(closing, fp) {
				return fp
			}
		}
		for i := activeIdx - 1; i >= 0; i-- {
			if !stringContains(closing, openFiles[i]) {
				return openFiles[i]
			}
		}
		return ""
	}
	for i := len(openFiles) - 1; i >= 0; i-- {
		if !stringContains(closing, openFiles[i]) {
			return openFiles[i]
		}
	}
	return ""
}
