package gallery

import (
	"fmt"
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
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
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
	content       string
	draft         *string
	language      string
	sizeLabel     string
	imageCaption  string
	imageMetadata string
	kind          threadpanel.FileKind
	image         ui.ImageSource
	binary        bool
	modified      bool
	readOnly      bool
}

func (rec *galleryFileEntry) changed() bool {
	return rec.modified || rec.draft != nil
}

type threadInfoFilesModel struct {
	State      threadpanel.FilesState
	Prefs      threadpanel.FilesPrefs
	WidthMode  *ui.Signal[string]
	ReadOnly   *ui.Signal[bool]
	ActivePath string
	Feedback   *ui.Signal[string]
	rev        *ui.Signal[uint64]
	openFiles  []string
	document   *threadpanel.FileDocument
	files      map[string]*galleryFileEntry
	tree       []*filetree.FileNode
	inited     bool
}

func (m *threadInfoFilesModel) close() {
	if m == nil {
		return
	}
	m.State.Close()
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
			content:   "---\ntitle: Session Files\nowner: ui-core\n---\n\n# Session Files Panel\n\nBrowse workspace directories and edit documents directly beside a conversation.\n\n- **Rich Markdown** editing with frontmatter preservation.\n- **Syntax-highlighted source** editing via `ui/codeeditor`.\n- **Preview toggles** for `.svg` and `.html` assets.\n\n```go\nkind := threadpanel.ResolveFileKind(\"README.md\", threadpanel.FileKindAuto)\n```\n",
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
		"assets/diagram.svg": {
			path:          "assets/diagram.svg",
			revision:      1,
			kind:          threadpanel.FileKindImage,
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
			kind:      threadpanel.FileKindHTML,
			language:  "html",
			sizeLabel: "0.4 KB",
			content:   galleryFilesSampleHTML,
		},
		"assets/snapshot.bin": {
			path:      "assets/snapshot.bin",
			revision:  1,
			kind:      threadpanel.FileKindBinary,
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
			n.Modified = rec.changed()
			n.ReadOnly = rec.readOnly
			if n.Modified {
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
			ContainsChanges: dirty("internal/review/view.go"),
			Children: []*filetree.FileNode{
				{
					ID: "dir-review", Name: "review", Path: "internal/review", Directory: true, Loaded: true, Expanded: true,
					ContainsChanges: dirty("internal/review/view.go"),
					Children: []*filetree.FileNode{
						leaf("review-view", "view.go", "internal/review/view.go"),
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
	if !slices.Contains(m.openFiles, path) {
		m.openFiles = append(m.openFiles, path)
	}
	m.ActivePath = path
	m.document = rec.snapshot()
	if m.rev != nil {
		m.rev.Set(m.rev.Peek() + 1)
	}
	m.State.Refresh()
}

func (m *threadInfoFilesModel) closeFiles(paths []string) {
	m.openFiles = slices.DeleteFunc(m.openFiles, func(path string) bool { return slices.Contains(paths, path) })
	if !slices.Contains(m.openFiles, m.ActivePath) {
		m.ActivePath = ""
		m.document = nil
		m.State.SelectedPath = ""
		if len(m.openFiles) > 0 {
			m.selectFile(m.openFiles[len(m.openFiles)-1])
			return
		}
	}
	if m.rev != nil {
		m.rev.Set(m.rev.Peek() + 1)
	}
	m.State.Refresh()
}

// Keep the live editor on its saved revision. Only changes to the tree
// marker need publishing while typing.
func (m *threadInfoFilesModel) change(path, content string) {
	rec := m.files[path]
	if rec == nil || path != m.ActivePath || m.ReadOnly.Peek() || rec.readOnly || rec.binary {
		return
	}
	wasModified := rec.changed()
	rec.draft = &content
	if content == rec.content {
		rec.draft = nil
	}
	if wasModified != rec.changed() {
		m.rebuildTree()
		if m.rev != nil {
			m.rev.Set(m.rev.Peek() + 1)
		}
		m.State.Refresh()
	}
}

func (m *threadInfoFilesModel) save(filePath, content string) {
	rec := m.files[filePath]
	if rec == nil || m.ReadOnly.Peek() || rec.readOnly || rec.binary {
		return
	}
	// Switching tabs can flush the outgoing document's pending auto-save.
	if filePath != m.ActivePath && (rec.draft == nil || *rec.draft != content) {
		return
	}
	wasModified := rec.changed()
	rec.content = content
	rec.draft = nil
	rec.revision++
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
	if !wasModified {
		m.rebuildTree()
	}
	m.Feedback.Set(fmt.Sprintf("saved %s (r%d)", filePath, rec.revision))
	if m.rev != nil {
		m.rev.Set(m.rev.Peek() + 1)
	}
	m.State.Refresh()
}

func (rec *galleryFileEntry) snapshot() *threadpanel.FileDocument {
	doc := &threadpanel.FileDocument{
		Path: rec.path, Revision: fmt.Sprintf("r%d", rec.revision), Content: rec.content, Draft: rec.draft,
		Language: rec.language, SizeLabel: rec.sizeLabel, ImageCaption: rec.imageCaption,
		ImageMetadata: rec.imageMetadata, Kind: rec.kind, Image: rec.image, ReadOnly: rec.readOnly, Binary: rec.binary,
	}
	// Empty text-backed previews still need a way to edit their source.
	if doc.Content == "" && (doc.Kind == threadpanel.FileKindImage || doc.Kind == threadpanel.FileKindHTML) {
		doc.Kind = threadpanel.FileKindCode
	}
	if doc.Kind == threadpanel.FileKindHTML {
		path := rec.path
		doc.RenderPreview = func() { renderThreadHTMLPreview(path) }
	}
	return doc
}

func renderThreadHTMLPreview(path string) {
	ui.Column().Key("gallery-html-preview").Style(style.Size(style.Fill), style.Align(style.Center), style.Justify(style.Center),
		style.Padding(theme.SpacePanel), style.Background(theme.Color(func(t *theme.Tokens) style.Color { return t.Surface.Inset }))).Children(func() {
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
				ui.Text(path).Style(paintutil.MicroSize(theme.TokensOf()),
					style.TextColor(ink), style.Grow(1), style.SingleLine(true), style.Ellipsis("…"))
				badge.Text("HTML", badge.Options{Tone: func() badge.Tone { return badge.BadgeAccent }, Size: badge.BadgeSmall, Decorative: true}).Key("tag")
			})
			ui.Text(threadInfoLabel("FilesPreviewHeading")).Style(style.FontWeight(600), theme.Style(func(t *theme.Tokens) style.Attr {
				return style.Of(style.FontSize(t.Typography.Title), style.TextColor(t.Text.Primary))
			}))
			ui.Text(threadInfoLabel("FilesPreviewBody")).Style(theme.Style(func(t *theme.Tokens) style.Attr {
				return style.Of(style.FontSize(t.Typography.Caption), style.TextColor(t.Text.Secondary))
			}))
		})
	})
}

func (m *threadInfoFilesModel) data() threadpanel.FilesData {
	return threadpanel.FilesData{
		Tree: m.tree, RootPath: "/workspace/atlas", Document: m.document, OpenFiles: slices.Clone(m.openFiles),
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
	return threadInfoFrame(available, height, true, m.width, func(_ func() float32) {
		var dataSig *ui.Signal[*threadpanel.FilesData]
		ui.Watch(m.rev.Get, func(_, _ uint64) {
			next := new(m.data())
			if dataSig == nil {
				dataSig = ui.NewSignal(next)
			} else {
				dataSig.Set(next)
			}
		})
		threadpanel.FilesPanel(&m.State, dataSig, threadpanel.FilesOptions{
			Prefs: &m.Prefs, OnPrefsChange: func(next threadpanel.FilesPrefs) { m.Prefs = next },
			ReadOnly:     m.ReadOnly.Get,
			OnSelectFile: m.selectFile,
			OnCloseFile:  func(path string) { m.closeFiles([]string{path}) },
			OnCloseFiles: m.closeFiles,
			OnOpenInTab:  func(path string) { m.Feedback.Set("open in tab " + path) },
			OnCopyPath:   func(value string) { m.Feedback.Set("copy " + value) },
			OnChange:     m.change,
			OnSave:       m.save,
			OnLink:       func(target string) { m.Feedback.Set("link " + target) },
		}).Key("thread-files")
	})
}

func (s *State) threadInfoFilesDetail() documentDetail {
	return s.threadInfoFilesModel().detail(s.locale)
}

func (m *threadInfoFilesModel) detail(locale string) documentDetail {
	m.init()
	stage := documentStage{
		ID: "files-panel", Title: threadInfoText(locale, "FilesTitle"),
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
		BuildCode: func() string {
			return threadInfoPanelCode(m.WidthMode.Get() == "wide", 380, 380, 760, func(width string) string {
				return fmt.Sprintf(`snapshot := threadpanel.FilesData{
    RootPath: "/workspace/app",
    Document: &threadpanel.FileDocument{Path: "README.md"},
}
data := ui.NewSignal(&snapshot)
threadpanel.FilesPanel(&state.Files, data, threadpanel.FilesOptions{
    Prefs: &prefs.Files,
    OnPrefsChange: saveFilesPrefs,
    Width: %s,
    ReadOnly: prop.Flag(%t),
    OnSelectFile: selectFile,
    OnCloseFile: closeFile,
    OnCloseFiles: closeFiles,
    OnOpenInTab: openFileInMainTab,
    OnCopyPath: showCopiedPath,
    OnChange: markDraft,
    OnSave: saveFile,
    OnLink: openLink,
}).Key("thread-files")`, width, m.ReadOnly.Get())
			})
		},
	}
}

func threadInfoFilesCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index: threadInfoFilesPage, ID: "thread-info-files",
		Name: threadInfoText("zh-Hans", "FilesTitle"), ShortName: threadInfoText("zh-Hans", "FilesTitle"),
		Purpose:         threadInfoText("zh-Hans", "FilesPurpose"),
		PurposeKey:      "threadInfoFilesPurpose",
		NavigationGroup: "工作台与场景", NavigationModule: "会话面板", Category: "布局与容器",
		Topic: "thread-info", Guide: "thread-info",
		sourceFile: "threadinfo_files.go", Measure: MeasureWide, LivePreview: false, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.threadInfoFilesDetail() },
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.threadInfoFilesDetail(), d.ContentWidth)
		},
	}
}
