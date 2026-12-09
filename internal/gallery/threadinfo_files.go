package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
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

type threadInfoFilesModel struct {
	State      threadpanel.FilesState
	Prefs      threadpanel.FilesPrefs
	WidthMode  string
	ReadOnly   bool
	ActivePath string
	Feedback   string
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
	m.WidthMode = "wide"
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
	m.ActivePath = "README.md"
	m.rebuildTree()
}

func (m *threadInfoFilesModel) rebuildTree() {
	leaf := func(id, name, fp string) *filetree.FileNode {
		rec := m.files[fp]
		n := &filetree.FileNode{ID: id, Name: name, Path: fp}
		if rec != nil {
			n.Modified = rec.modified
			n.ReadOnly = rec.readOnly
			if rec.modified {
				n.Status = "M"
				n.StatusTone = filetree.FileTreeStatusWarning
			}
		}
		return n
	}
	dirty := func(paths ...string) bool {
		for _, fp := range paths {
			if rec := m.files[fp]; rec != nil && rec.modified {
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

func (m *threadInfoFilesModel) save(filePath, content string) {
	rec := m.files[filePath]
	if rec == nil || rec.readOnly {
		return
	}
	rec.content = content
	rec.revision++
	rec.modified = true
	if strings.HasSuffix(strings.ToLower(rec.path), ".svg") {
		if parsed, err := ui.ParseSVG([]byte(content)); err == nil && parsed != nil {
			rec.image = parsed
		}
	}
	m.rebuildTree()
	m.Feedback = fmt.Sprintf("saved %s (r%d)", filePath, rec.revision)
}

func (m *threadInfoFilesModel) data(c *ui.Context, locale string) threadpanel.FilesData {
	m.init()
	var doc *threadpanel.FileDocument
	if rec := m.files[m.ActivePath]; rec != nil {
		d := &threadpanel.FileDocument{
			Path:          rec.path,
			Revision:      fmt.Sprintf("r%d", rec.revision),
			Content:       rec.content,
			Language:      rec.language,
			SizeLabel:     rec.sizeLabel,
			ImageCaption:  rec.imageCaption,
			ImageMetadata: rec.imageMetadata,
			Kind:          rec.kind,
			Image:         rec.image,
			ReadOnly:      rec.readOnly,
			Binary:        rec.binary,
		}
		if rec.kind == threadpanel.FileKindHTML {
			fp := rec.path
			d.RenderPreview = func() {
				tok := theme.TokensOf(c)
				ui.Column(c.Key("gallery-html-preview")).Fill().Center().Padding(theme.SpacePanel).
					Background(tok.Surface.Inset).Children(func() {
					cardBox := ui.Column(c.Key("card")).FillWidth().MaxWidth(440).Padding(theme.SpacePanel).
						Gap(theme.SpaceTight).Radius(tok.Radius.Card).
						Border(theme.BorderWidthBase, tok.Border.Base).Background(tok.Surface.Raised)
					if tok.Mode == theme.AppearanceBlack {
						cardBox.Background(tok.Surface.Canvas)
					}
					cardBox.Children(func() {
						ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
							ui.Icon(c, icons.Globe()).Size(theme.IconSmall, theme.IconSmall).TextColor(tok.Text.Muted).AccessHidden(true)
							ui.Text(c, fp).FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted).Grow(1).SingleLine().Ellipsis("…")
							badge.Badge(c.Key("tag"), badge.Options{Text: "HTML", Tone: badge.BadgeAccent, Size: badge.BadgeSmall, Decorative: true})
						})
						ui.Text(c, threadInfoText(locale, "FilesPreviewHeading")).
							FontSize(tok.Typography.Title).FontWeight(600).TextColor(tok.Text.Primary)
						ui.Text(c, threadInfoText(locale, "FilesPreviewBody")).
							FontSize(tok.Typography.Caption).TextColor(tok.Text.Secondary)
					})
				})
			}
		}
		doc = d
	}
	return threadpanel.FilesData{
		Tree:     m.tree,
		RootPath: "/workspace/atlas",
		Document: doc,
	}
}

func (s *State) threadInfoFilesModel() *threadInfoFilesModel {
	if s.Browser.ModuleStageOnly {
		return &s.ThreadInfoFiles[1]
	}
	return &s.ThreadInfoFiles[0]
}

func renderThreadInfoFilesPanel(c *ui.Context, m *threadInfoFilesModel, width, height float32) ui.Element {
	data := m.data(c, c.Locale())
	tok := theme.TokensOf(c)
	return ui.Column(c).Width(width).Height(height).MinWidth(0).
		Background(tok.Surface.Canvas).
		Border(1, tok.Border.Base).Radius(tok.Radius.Card).Clip().
		Children(func() {
			threadpanel.FilesPanel(c.Key("thread-files"), &m.State, data, threadpanel.FilesOptions{
				Prefs: &m.Prefs,
				OnPrefsChange: func(next threadpanel.FilesPrefs) {
					m.Prefs = next
				},
				Width:    width,
				ReadOnly: m.ReadOnly,
				OnSelectFile: func(filePath string) {
					if _, ok := m.files[filePath]; ok {
						m.ActivePath = filePath
					}
				},
				OnOpenInTab: func(filePath string) {
					m.Feedback = fmt.Sprintf("open in tab %s", filePath)
				},
				OnSave: func(filePath, content string) {
					m.save(filePath, content)
				},
			})
		})
}

func (s *State) threadInfoFilesDetail() documentDetail {
	m := s.threadInfoFilesModel()
	m.init()
	stage := documentStage{
		ID:    "files-panel",
		Title: threadInfoText(s.locale, "FilesTitle"),
		Preview: func(c *ui.Context, availWidth float32) {
			w := float32(760)
			if m.WidthMode == "narrow" {
				w = 380
			} else if availWidth > 0 {
				w = min(float32(760), max(float32(380), availWidth-24))
			}
			renderThreadInfoFilesPanel(c, m, w, 580)
		},
		Settings: func(c *ui.Context) {
			locale := c.Locale()
			ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
				c.Key("files-width")
				segmented.Segmented(c, &m.WidthMode, []segmented.SegmentOption{
					{ID: "wide", Label: threadInfoText(locale, "FilesWidthWide")},
					{ID: "narrow", Label: threadInfoText(locale, "FilesWidthNarrow")},
				}, segmented.Options{
					Label: threadInfoText(locale, "FilesWidthLabel"),
					Size:  button.Small,
				})
				checkbox.Checkbox(c, &m.ReadOnly, checkbox.Options{Label: threadInfoText(locale, "FilesReadOnly")})
			})
		},
	}
	if m.Feedback != "" {
		stage.Feedback = func(c *ui.Context) {
			ui.Text(c, fmt.Sprintf(threadInfoText(c.Locale(), "FilesFeedback"), m.Feedback)).
				FontSize(12).TextColor(c.Theme().TextMuted).Role(ui.RoleStatus)
		}
	}
	return documentDetail{
		Stages: []documentStage{stage},
		Code: `c.Key("thread-files")
threadpanel.FilesPanel(c, &state.Files, data, threadpanel.FilesOptions{
    Prefs:         &prefs.Files,
    OnPrefsChange: saveFilesPrefs,
    Width:         panelWidth,
    OnSelectFile:  selectFile,
    OnOpenInTab:   openFileInMainTab,
    OnChange:      markDraft,
    OnSave:        saveFile,
})`,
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
		render: func(s *State, c *ui.Context, d demoSize) {
			s.renderDocumentDetail(c, s.threadInfoFilesDetail(), d.ContentWidth)
		},
	}
}
