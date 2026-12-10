package workbench

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

const wbWorkspaceRootPath = "/workspace/atlas"

type c1Panel uint8

const (
	c1PanelThreadInfo c1Panel = iota
	c1PanelFiles
	c1PanelCollaboration
	c1PanelChanges
	c1PanelGit
)

func defaultC1PanelOrder() []c1Panel {
	return []c1Panel{
		c1PanelThreadInfo,
		c1PanelFiles,
		c1PanelCollaboration,
		c1PanelChanges,
		c1PanelGit,
	}
}

func c1PanelMeta(panel c1Panel, locale string) (key, label string, icon *ui.SVG) {
	switch panel {
	case c1PanelFiles:
		return "wb-c1-files", wbText(locale, "文件", "Files"), icons.FolderOpen()
	case c1PanelCollaboration:
		return "wb-c1-collab", wbText(locale, "协作", "Collaboration"), icons.Users()
	case c1PanelChanges:
		return "wb-c1-changes", wbText(locale, "变更", "Changes"), icons.FileDiff()
	case c1PanelGit:
		return "wb-c1-git", "Git", icons.GitBranch()
	default:
		return "wb-c1-thread", wbText(locale, "会话信息", "Overview"), icons.Info()
	}
}

type wbFileRecord struct {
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

const sampleDiagramSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="320" height="160" viewBox="0 0 320 160" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
  <rect x="16" y="44" width="76" height="72" rx="10"/>
  <rect x="122" y="28" width="76" height="104" rx="10"/>
  <rect x="228" y="44" width="76" height="72" rx="10"/>
  <path d="M92 80h30M198 80h30"/>
  <path d="M114 72l8 8-8 8M220 72l8 8-8 8"/>
  <line x1="34" y1="68" x2="74" y2="68"/>
  <line x1="34" y1="84" x2="66" y2="84"/>
  <line x1="140" y1="56" x2="180" y2="56"/>
  <line x1="140" y1="74" x2="180" y2="74"/>
  <line x1="140" y1="92" x2="170" y2="92"/>
  <line x1="246" y1="68" x2="286" y2="68"/>
  <line x1="246" y1="84" x2="278" y2="84"/>
</svg>`

const sampleSummaryHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>Workspace Overview</title>
</head>
<body>
  <main>
    <h1>Workspace Overview</h1>
    <p>Sample HTML preview rendered inside the embedded file viewer.</p>
    <ul>
      <li>Embedded Markdown, code, image, and HTML views</li>
      <li>Responsive single-column and split layouts at 340 and 760 DIP</li>
    </ul>
  </main>
</body>
</html>
`

type c1PanelsState struct {
	initialized         bool
	panelOrder          []c1Panel
	now                 time.Time
	baseBranch          string
	selectedCommitSHA   string
	gitCommits          []threadpanel.GitCommit
	gitCommitLocale     string
	gitCommitSeq        int
	gitAhead            int
	gitBehind           int
	gitSyncNote         string
	changesScope        threadpanel.ChangeScope
	changeFiles         []threadpanel.ChangeFile
	changeNotes         []threadpanel.ChangeReviewNote
	changeNoteSeq       int
	changesFeedback     string
	pendingDiscardPath  string
	discardDialogOpen   bool
	discardDialogScroll ui.ScrollState
	files               map[string]*wbFileRecord
	sortedFilePaths     []string
	openFiles           []string
	activeFilePath      string
	filesRevealSeq      uint64
	filesTree           []*filetree.FileNode
	filesFeedback       string
	collabStopped       map[string]bool
	collabSubs          map[string]threadpanel.CollabSubscription
	overview            threadpanel.OverviewState
	collab              threadpanel.CollaborationState
	collabPrefs         threadpanel.CollaborationPrefs
	git                 threadpanel.GitState
	changes             threadpanel.ChangesState
	changesPrefs        threadpanel.ChangesPrefs
	artifacts           threadpanel.ArtifactsState
	filesPanel          threadpanel.FilesState
	filesPrefs          threadpanel.FilesPrefs
}

func (p *c1PanelsState) close() {
	if p == nil {
		return
	}
	p.collab.Close()
	p.filesPanel.Close()
}

func (p *c1PanelsState) init() {
	if p.initialized {
		return
	}
	p.initialized = true
	p.panelOrder = defaultC1PanelOrder()
	p.now = time.Date(2026, 11, 14, 18, 0, 0, 0, time.FixedZone("UTC+8", 8*60*60))
	p.baseBranch = "main"
	p.gitAhead = 7
	p.gitBehind = 2
	p.changesScope = threadpanel.ChangeScopeUncommitted
	p.changeFiles = []threadpanel.ChangeFile{
		{
			Path: "internal/review/view.go", Revision: "rev-1", Staged: true, Added: 14, Deleted: 4, Language: "go",
			OldText: "package review\n\nfunc MarkViewed(path string) bool {\n\tif path == \"\" {\n\t\treturn false\n\t}\n\treturn store.Set(path, true)\n}\n",
			NewText: "package review\n\n// MarkViewed binds viewed status to the file's content revision.\nfunc MarkViewed(path, rev string) bool {\n\tif path == \"\" || rev == \"\" {\n\t\treturn false\n\t}\n\treturn store.SetRevision(path, rev)\n}\n",
		},
		{
			Path: "internal/review/state/store.go", Revision: "rev-1", Staged: false, Added: 9, Deleted: 2, Language: "go",
			OldText: "package state\n\ntype Store struct {\n\tviewed map[string]bool\n}\n\nfunc (s *Store) IsViewed(path string) bool {\n\treturn s.viewed[path]\n}\n",
			NewText: "package state\n\ntype Store struct {\n\tviewed map[string]string\n}\n\n// IsViewed returns true only while the recorded revision still matches.\nfunc (s *Store) IsViewed(path, rev string) bool {\n\tif rev == \"\" {\n\t\treturn false\n\t}\n\treturn s.viewed[path] == rev\n}\n",
		},
		{
			Path: "internal/review/tests/keyboard_test.go", Revision: "rev-1", Staged: false, IsTest: true, Added: 16, Deleted: 0, Language: "go",
			OldText: "package review_test\n\nimport \"testing\"\n\nfunc TestFocusOrder(t *testing.T) {}\n",
			NewText: "package review_test\n\nimport \"testing\"\n\nfunc TestFocusOrder(t *testing.T) {\n\tstate := newFixture()\n\tstate.ToggleViewed(\"internal/review/view.go\", \"rev-1\")\n\tif !state.TreeFocused() {\n\t\tt.Fatal(\"tree lost focus after toggle\")\n\t}\n}\n",
		},
		{
			Path: "docs/review.md", Revision: "rev-1", Staged: false, Added: 6, Deleted: 3, Language: "markdown",
			OldText: "# Review Workflow\n\nViewed markers stay checked across edits.\n",
			NewText: "# Review Workflow\n\nViewed markers bind to each file's revision token.\nWhen the working tree updates a file, its marker resets automatically.\n",
		},
	}
	p.changes.SelectedPath = p.changeFiles[0].Path
	p.git.SelectedSHA = "b74e91a463197e9cc8f422b32ac083beb62cc841"
	p.selectedCommitSHA = p.git.SelectedSHA
	p.artifacts.SelectedID = "specification"
	p.collabStopped = make(map[string]bool)
	p.collabSubs = make(map[string]threadpanel.CollabSubscription)
	p.initFiles()
}

func (p *c1PanelsState) initFiles() {
	svgImg, _ := ui.ParseSVG([]byte(sampleDiagramSVG))
	p.files = map[string]*wbFileRecord{
		"README.md": {
			path:      "README.md",
			revision:  1,
			language:  "markdown",
			sizeLabel: "1.8 KB",
			content:   "# Atlas Workspace\n\nDesktop review workspace combining scoped tabs with live inspector panels.\n\n## Highlights\n\n- **Files**: edit Markdown and source code inline beside a collapsible directory tree.\n- **Changes**: review staged and unstaged diffs with revision-bound viewed markers.\n- **Git**: inspect branch status, commit history, and working tree actions.\n\n```go\nfunc MarkViewed(path, rev string) bool {\n\treturn path != \"\" && rev != \"\"\n}\n```\n",
		},
		"docs/review.md": {
			path:      "docs/review.md",
			revision:  1,
			language:  "markdown",
			sizeLabel: "0.6 KB",
			modified:  true,
			content:   "# Review Workflow\n\nViewed markers bind to each file's revision token.\nWhen the working tree updates a file, its marker resets automatically.\n",
		},
		"internal/review/view.go": {
			path:      "internal/review/view.go",
			revision:  1,
			language:  "go",
			sizeLabel: "0.4 KB",
			modified:  true,
			content:   "package review\n\n// MarkViewed binds viewed status to the file's content revision.\nfunc MarkViewed(path, rev string) bool {\n\tif path == \"\" || rev == \"\" {\n\t\treturn false\n\t}\n\treturn store.SetRevision(path, rev)\n}\n",
		},
		"internal/review/state/store.go": {
			path:      "internal/review/state/store.go",
			revision:  1,
			language:  "go",
			sizeLabel: "0.5 KB",
			modified:  true,
			content:   "package state\n\ntype Store struct {\n\tviewed map[string]string\n}\n\n// IsViewed returns true only while the recorded revision still matches.\nfunc (s *Store) IsViewed(path, rev string) bool {\n\tif rev == \"\" {\n\t\treturn false\n\t}\n\treturn s.viewed[path] == rev\n}\n",
		},
		"assets/diagram.svg": {
			path:          "assets/diagram.svg",
			revision:      1,
			kind:          threadpanel.FileKindImage,
			language:      "xml",
			sizeLabel:     "0.9 KB",
			imageCaption:  "Three-pane desktop workbench flow",
			imageMetadata: "320 × 160 · SVG",
			image:         svgImg,
			content:       sampleDiagramSVG,
		},
		"preview/summary.html": {
			path:      "preview/summary.html",
			revision:  1,
			kind:      threadpanel.FileKindHTML,
			language:  "html",
			sizeLabel: "0.5 KB",
			content:   sampleSummaryHTML,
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
	p.openFiles = []string{"README.md"}
	p.activeFilePath = "README.md"
	p.rebuildFilesTree()
}

func (p *c1PanelsState) openFile(filePath string) bool {
	if _, ok := p.files[filePath]; !ok {
		return false
	}
	if !slices.Contains(p.openFiles, filePath) {
		p.openFiles = append(p.openFiles, filePath)
	}
	p.activeFilePath = filePath
	return true
}

func (p *c1PanelsState) closeFile(filePath string) {
	idx := slices.Index(p.openFiles, filePath)
	if idx < 0 {
		if p.activeFilePath == filePath {
			p.activeFilePath = ""
		}
		return
	}
	p.openFiles = slices.Delete(p.openFiles, idx, idx+1)
	if p.activeFilePath != filePath {
		return
	}
	if len(p.openFiles) == 0 {
		p.activeFilePath = ""
		return
	}
	if idx >= len(p.openFiles) {
		idx = len(p.openFiles) - 1
	}
	p.activeFilePath = p.openFiles[idx]
}

func (p *c1PanelsState) closeFiles(paths []string) {
	if len(paths) == 0 {
		return
	}
	drop := make(map[string]bool, len(paths))
	for _, fp := range paths {
		drop[fp] = true
	}
	activeIdx := slices.Index(p.openFiles, p.activeFilePath)
	activeDropped := drop[p.activeFilePath]
	kept := make([]string, 0, len(p.openFiles))
	nextIdx := -1
	for i, fp := range p.openFiles {
		if drop[fp] {
			continue
		}
		if activeDropped && nextIdx < 0 && activeIdx >= 0 && i > activeIdx {
			nextIdx = len(kept)
		}
		kept = append(kept, fp)
	}
	p.openFiles = kept
	if !activeDropped {
		return
	}
	if len(kept) == 0 {
		p.activeFilePath = ""
		return
	}
	if nextIdx < 0 || nextIdx >= len(kept) {
		nextIdx = len(kept) - 1
	}
	p.activeFilePath = kept[nextIdx]
}

func (p *c1PanelsState) filePaths() []string {
	if len(p.sortedFilePaths) == len(p.files) && p.sortedFilePaths != nil {
		return p.sortedFilePaths
	}
	paths := make([]string, 0, len(p.files))
	for fp := range p.files {
		paths = append(paths, fp)
	}
	slices.Sort(paths)
	p.sortedFilePaths = paths
	return paths
}

func (s *State) openFileInC1Files(filePath string) {
	s.c1.init()
	if !s.c1.openFile(filePath) {
		return
	}
	s.setToolClosed(false)
	s.c1Panel = c1PanelFiles
	s.c1.filesRevealSeq++
}

func (s *State) openChangeInC1Changes(filePath string) {
	s.c1.init()
	s.c1.changesScope = threadpanel.ChangeScopeUncommitted
	if filePath != "" {
		s.c1.changes.SelectedPath = filePath
		s.c1.changes.SetExpanded(filePath, true)
	}
	s.setToolClosed(false)
	s.c1Panel = c1PanelChanges
}

func (p *c1PanelsState) rebuildFilesTree() {
	fileNode := func(id, name, fullPath string) *filetree.FileNode {
		rec := p.files[fullPath]
		n := &filetree.FileNode{
			ID:   id,
			Name: name,
			Path: fullPath,
		}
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
	hasChanges := func(paths ...string) bool {
		for _, fp := range paths {
			if rec := p.files[fp]; rec != nil && rec.modified {
				return true
			}
		}
		return false
	}

	p.filesTree = []*filetree.FileNode{
		fileNode("f-readme", "README.md", "README.md"),
		{
			ID: "d-docs", Name: "docs", Path: "docs", Directory: true, Loaded: true, Expanded: true,
			ContainsChanges: hasChanges("docs/review.md"),
			Children: []*filetree.FileNode{
				fileNode("f-docs-review", "review.md", "docs/review.md"),
			},
		},
		{
			ID: "d-internal", Name: "internal", Path: "internal", Directory: true, Loaded: true, Expanded: true,
			ContainsChanges: hasChanges("internal/review/view.go", "internal/review/state/store.go"),
			Children: []*filetree.FileNode{
				{
					ID: "d-review", Name: "review", Path: "internal/review", Directory: true, Loaded: true, Expanded: true,
					ContainsChanges: hasChanges("internal/review/view.go", "internal/review/state/store.go"),
					Children: []*filetree.FileNode{
						fileNode("f-review-view", "view.go", "internal/review/view.go"),
						{
							ID: "d-state", Name: "state", Path: "internal/review/state", Directory: true, Loaded: true, Expanded: true,
							ContainsChanges: hasChanges("internal/review/state/store.go"),
							Children: []*filetree.FileNode{
								fileNode("f-state-store", "store.go", "internal/review/state/store.go"),
							},
						},
					},
				},
			},
		},
		{
			ID: "d-assets", Name: "assets", Path: "assets", Directory: true, Loaded: true, Expanded: true,
			ContainsChanges: hasChanges("assets/diagram.svg"),
			Children: []*filetree.FileNode{
				fileNode("f-diagram", "diagram.svg", "assets/diagram.svg"),
				fileNode("f-snapshot", "snapshot.bin", "assets/snapshot.bin"),
			},
		},
		{
			ID: "d-preview", Name: "preview", Path: "preview", Directory: true, Loaded: true, Expanded: true,
			ContainsChanges: hasChanges("preview/summary.html"),
			Children: []*filetree.FileNode{
				fileNode("f-summary-html", "summary.html", "preview/summary.html"),
			},
		},
	}
}

func (p *c1PanelsState) saveFile(filePath, content string) {
	rec := p.files[filePath]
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
	p.rebuildFilesTree()
}

func (p *c1PanelsState) renderSampleHTMLPreview(c *ui.Context, locale string, rec *wbFileRecord) {
	tok := theme.TokensOf(c)
	ui.Column(c.Key("html-preview-stage")).Fill().MinWidth(0).MinHeight(0).
		Padding(theme.SpacePanel).Gap(theme.SpaceControl).Background(tok.Surface.Inset).Children(func() {
		cardBox := ui.Column(c.Key("html-preview-card")).FillWidth().MaxWidth(520).AlignSelf(ui.Center).
			Padding(theme.SpacePanel).Gap(theme.SpaceTight).Radius(tok.Radius.Card).
			Border(theme.BorderWidthBase, tok.Border.Base).Background(tok.Surface.Raised)
		if tok.Mode == theme.AppearanceBlack {
			cardBox.Background(tok.Surface.Canvas)
		}
		cardBox.Children(func() {
			ui.Row(c.Key("preview-head")).FillWidth().AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
				ui.Icon(c, icons.Globe()).Size(theme.IconSmall, theme.IconSmall).TextColor(tok.Text.Muted).AccessHidden(true)
				ui.Text(c, rec.path).FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted).Grow(1).SingleLine().Ellipsis("…")
				badge.Badge(c.Key("tag"), badge.Options{Text: "HTML", Tone: badge.BadgeAccent, Size: badge.BadgeSmall, Decorative: true})
			})
			ui.Text(c, wbText(locale, "工作区概览", "Workspace Overview")).
				FontSize(tok.Typography.Title).FontWeight(600).TextColor(tok.Text.Primary)
			ui.Text(c, wbText(locale,
				"嵌入文件查看器中渲染的 HTML 示例预览页面。",
				"Sample HTML preview rendered inside the embedded file viewer.")).
				FontSize(tok.Typography.Body).TextColor(tok.Text.Secondary)
			ui.Row(c.Key("metrics")).Wrap().Gap(theme.SpaceTight).Padding(theme.SpaceMicro, 0, 0, 0).Children(func() {
				badge.Badge(c.Key("passed"), badge.Options{Text: wbText(locale, "示例预览", "Sample preview"), Tone: badge.BadgeSuccess, Size: badge.BadgeSmall})
				badge.Badge(c.Key("widths"), badge.Options{Text: "340 / 760 DIP", Tone: badge.BadgeNeutral, Size: badge.BadgeSmall})
			})
		})
	})
}

func (p *c1PanelsState) filesData(c *ui.Context, locale string) threadpanel.FilesData {
	var doc *threadpanel.FileDocument
	if rec := p.files[p.activeFilePath]; rec != nil {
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
			captured := rec
			d.RenderPreview = func() {
				p.renderSampleHTMLPreview(c, locale, captured)
			}
		}
		doc = d
	}
	return threadpanel.FilesData{
		Tree:      p.filesTree,
		RootPath:  wbWorkspaceRootPath,
		OpenFiles: slices.Clone(p.openFiles),
		Document:  doc,
	}
}

func (p *c1PanelsState) resolvedCommitSHA(locale, sha string) string {
	if sha == "" {
		sha = p.selectedCommitSHA
	}
	if sha == "" {
		sha = p.git.SelectedSHA
	}
	if sha == "" {
		if commits := p.commits(locale); len(commits) > 0 {
			sha = commits[0].SHA
		}
	}
	return sha
}

func (p *c1PanelsState) findChangeFileForScope(locale string, scope threadpanel.ChangeScope, sha, filePath string) (threadpanel.ChangeFile, bool) {
	if scope == threadpanel.ChangeScopeCommit {
		for _, f := range p.commitChangeFiles(locale, sha) {
			if f.Path == filePath {
				return f, true
			}
		}
		return threadpanel.ChangeFile{}, false
	}
	for _, f := range p.changeFiles {
		if f.Path == filePath {
			return f, true
		}
	}
	return threadpanel.ChangeFile{}, false
}

func (p *c1PanelsState) findArtifact(locale, id string) (threadpanel.Artifact, bool) {
	for _, item := range p.artifactsData(locale).Items {
		if item.ID == id {
			return item, true
		}
	}
	return threadpanel.Artifact{}, false
}

func (p *c1PanelsState) setFileStaged(path string, staged bool) {
	for i := range p.changeFiles {
		if p.changeFiles[i].Path == path {
			p.changeFiles[i].Staged = staged
		}
	}
}

func (p *c1PanelsState) discardFile(path string) {
	kept := p.changeFiles[:0]
	for _, f := range p.changeFiles {
		if f.Path != path {
			kept = append(kept, f)
		}
	}
	p.changeFiles = kept
	if p.changes.SelectedPath == path {
		p.changes.SelectedPath = ""
	}
}

func (p *c1PanelsState) commitChanges(locale, message string) {
	subject := strings.TrimSpace(message)
	if subject == "" || len(p.changeFiles) == 0 {
		return
	}
	p.ensureCommits(locale)
	hasStaged := false
	for _, f := range p.changeFiles {
		if f.Staged {
			hasStaged = true
			break
		}
	}
	var committed []threadpanel.GitCommitFile
	var remaining []threadpanel.ChangeFile
	for _, f := range p.changeFiles {
		if !hasStaged || f.Staged {
			committed = append(committed, threadpanel.GitCommitFile{
				Path:     f.Path,
				Added:    f.Added,
				Deleted:  f.Deleted,
				OldText:  f.OldText,
				NewText:  f.NewText,
				Language: f.Language,
			})
		} else {
			remaining = append(remaining, f)
		}
	}
	p.gitCommitSeq++
	sha := fmt.Sprintf("e9%038x", p.gitCommitSeq)
	entry := threadpanel.GitCommit{
		SHA:       sha,
		ShortSHA:  sha[:7],
		Subject:   subject,
		Author:    "Dev-01",
		Timestamp: p.now,
		Files:     committed,
	}
	p.gitCommits = append([]threadpanel.GitCommit{entry}, p.gitCommits...)
	p.changeFiles = remaining
	p.gitAhead++
	p.git.CommitMessage = ""
	p.git.SelectedSHA = sha
	p.selectedCommitSHA = sha
	if len(p.changeFiles) == 0 {
		p.changes.SelectedPath = ""
	}
}

func (p *c1PanelsState) seedCommits(locale string) []threadpanel.GitCommit {
	return []threadpanel.GitCommit{
		{
			SHA:       "b74e91a463197e9cc8f422b32ac083beb62cc841",
			Subject:   wbText(locale, "在布局切换后保留文件审阅状态", "Preserve file review status across layout changes"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-3 * time.Minute),
			Files: []threadpanel.GitCommitFile{
				{
					Path:     "internal/review/view.go",
					Added:    88,
					Deleted:  20,
					Language: "go",
					OldText:  "package review\n\nfunc PreserveLayout(open bool) bool {\n\treturn open\n}\n",
					NewText:  "package review\n\n// PreserveLayout keeps review state intact across width switches.\nfunc PreserveLayout(open bool, width float32) bool {\n\treturn open && width > 0\n}\n",
				},
				{Path: "internal/review/state/store.go", Added: 46, Deleted: 8},
				{Path: "docs/review.md", Added: 58, Deleted: 12},
			},
		},
		{
			SHA:       "c31d7f29b70df5015a1cffde3963cb9169ed4d02",
			Subject:   wbText(locale, "为已读标记增加键盘操作", "Add keyboard controls for review markers"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-12 * time.Minute),
			Files:     []threadpanel.GitCommitFile{{Path: "internal/review/tests/keyboard_test.go", Added: 65, Deleted: 0}},
		},
		{
			SHA:       "a81e965d578adbf7933f6a259c59d98dbe3e6b5e",
			Subject:   wbText(locale, "按当前版本筛选已读文件", "Filter reviewed files by their current revision"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-28 * time.Minute),
			Files:     []threadpanel.GitCommitFile{{Path: "internal/review/state/cache/filter.go", Added: 22, Deleted: 10}},
		},
		{
			SHA:       "8d9f1030ba725b94f9aefed869ca1e3802868f0e",
			Subject:   wbText(locale, "文件版本变化时重置已读标记", "Reset review markers when file revisions change"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-44 * time.Minute),
			Files:     []threadpanel.GitCommitFile{{Path: "internal/review/state/revision.go", Added: 39, Deleted: 6}},
		},
		{
			SHA:       "5c4602fe654b54ad3e3a1c1c5c788c24ae80a221",
			Subject:   wbText(locale, "按 Worktree 保存审阅进度", "Save review progress per worktree"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-63 * time.Minute),
			Files:     []threadpanel.GitCommitFile{{Path: "internal/review/state/store.go", Added: 31, Deleted: 4}},
		},
		{
			SHA:       "31c92a7b9acb048f36a263dff19a22217c23a730",
			Subject:   wbText(locale, "覆盖重命名与分支切换的回归场景", "Cover renames and branch switching"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-98 * time.Minute),
			Files:     []threadpanel.GitCommitFile{{Path: "internal/review/tests/review_test.go", Added: 42, Deleted: 0}},
		},
		{
			SHA:       "f209acd40132ae6ceded123ba90bd91c3fc3c118",
			Subject:   wbText(locale, "建立文件审阅状态与版本模型", "Define file review state and revision ownership"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-143 * time.Minute),
			Files:     []threadpanel.GitCommitFile{{Path: "internal/review/legacy.go", Added: 0, Deleted: 18}},
		},
		{
			SHA:       "d4a18c72e9031f6a4bc82e5d7019f4a2b8c30e11",
			Subject:   wbText(locale, "统一右侧面板各标签页左侧内容基线对齐", "Align left content rail across inspector tabs"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-3 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "ui/threadpanel/git.go", Added: 18, Deleted: 12}},
		},
		{
			SHA:       "91e4b30f2c7d85a6104e9b2f6c1d3e5a7f8b2042",
			Subject:   wbText(locale, "文件面板支持多标签平铺与溢出下拉列表", "Add multi-file tabs and overflow menu to Files panel"),
			Author:    "Dev-02",
			Timestamp: p.now.Add(-4 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "ui/threadpanel/files_tabs.go", Added: 164, Deleted: 24}},
		},
		{
			SHA:       "6c72a914d8e5f3b0291a4c6e8f0b2d4a6e8c1039",
			Subject:   wbText(locale, "变更面板默认折叠单行列表并移除窄屏抽屉", "Default Changes panel to collapsed rows without narrow drawer"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-5 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "ui/threadpanel/changes.go", Added: 52, Deleted: 68}},
		},
		{
			SHA:       "4f81c2e7a5b3d9061e4f7a2c8d0e3b5f9a1c4028",
			Subject:   wbText(locale, "协作面板行样式对齐左侧工作区会话列表", "Align Collaboration rows with workspace session list"),
			Author:    "Dev-02",
			Timestamp: p.now.Add(-6 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "ui/threadpanel/collaboration.go", Added: 112, Deleted: 84}},
		},
		{
			SHA:       "2b95d4a8c1e6f7039a2b5c8d1e4f7a0b3c6d5017",
			Subject:   wbText(locale, "补充纯黑主题微徽章边框与文字对比度校验", "Verify OLED micro-badge border and foreground contrast"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-8 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "tests/threadpanel/collaboration_test.go", Added: 48, Deleted: 6}},
		},
		{
			SHA:       "7e3a1f9c4b6d8025a7e9c1b3d5f7a9c1e3b56096",
			Subject:   wbText(locale, "统一路径复制子菜单（绝对路径 / 相对路径 / 文件名）", "Unify Copy Path submenu across Files, Changes, and FileTree"),
			Author:    "Dev-03",
			Timestamp: p.now.Add(-11 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "ui/filetree/filetree.go", Added: 76, Deleted: 18}},
		},
		{
			SHA:       "5a0c8e2b7d4f1963c5a7e9b1d3f5a7c9e1b37085",
			Subject:   wbText(locale, "为文件树搜索补齐空态自动展开与输入聚焦", "Auto-open tree and focus search when no file is open"),
			Author:    "Dev-02",
			Timestamp: p.now.Add(-15 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "ui/threadpanel/files.go", Added: 34, Deleted: 9}},
		},
		{
			SHA:       "1d6e9a4c8b2f5073e1d3a5c7b9f1e3d5a7c98074",
			Subject:   wbText(locale, "修复宽窄切换时侧边目录树显隐偏好记忆", "Preserve tree visibility preference across wide-narrow transitions"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-19 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "ui/threadpanel/files_state.go", Added: 28, Deleted: 11}},
		},
		{
			SHA:       "8f2b4d6e0a9c3157f8b0d2e4a6c8f0b2d4e69063",
			Subject:   wbText(locale, "添加 YAML 头部属性悬停卡片预览", "Add YAML frontmatter HoverCard preview in Files header"),
			Author:    "Dev-03",
			Timestamp: p.now.Add(-24 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "ui/threadpanel/files_tabs.go", Added: 94, Deleted: 12}},
		},
		{
			SHA:       "3c7e1a5d9b0f4268c3e5a7d9b1f3c5e7a9d10152",
			Subject:   wbText(locale, "保留隐藏工具栏模式下的选区悬浮格式条", "Keep floating format bar active when HideToolbar is enabled"),
			Author:    "Dev-02",
			Timestamp: p.now.Add(-29 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "ui/markdowneditor/markdowneditor.go", Added: 8, Deleted: 4}},
		},
		{
			SHA:       "e94b2d8f6a1c5370b9d1f3a5c7e9b1d3f5a71241",
			Subject:   wbText(locale, "支持文件变更索引栏拖拽调宽与左右停靠", "Add draggable divider and side docking to Changes index"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-34 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "ui/threadpanel/changes_index.go", Added: 68, Deleted: 22}},
		},
		{
			SHA:       "b61d8f3a5c0e9427d6f8a0c2e4b6d8f0a2c42330",
			Subject:   wbText(locale, "为长按停止按钮补充防误触阈值单测", "Cover Hold-to-stop threshold against accidental clicks"),
			Author:    "Dev-03",
			Timestamp: p.now.Add(-40 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "tests/threadpanel/collaboration_test.go", Added: 39, Deleted: 0}},
		},
		{
			SHA:       "a28f5c1e7b4d0693f2c4e6b8d0a2f4c6e8b03429",
			Subject:   wbText(locale, "工作区标签页拖拽排序与溢出搜索补强", "Polish workspace tab drag reorder and overflow search"),
			Author:    "Dev-02",
			Timestamp: p.now.Add(-46 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "internal/showcase/workbench/b1_tabs.go", Added: 82, Deleted: 31}},
		},
		{
			SHA:       "74e1a9c3f5b82064e4a6c8f0b2d4e6a8c0f24518",
			Subject:   wbText(locale, "修正分组列表展开按钮的键盘焦点顺序", "Fix keyboard focus order on expandable list controls"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-53 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "ui/list/list.go", Added: 14, Deleted: 7}},
		},
		{
			SHA:       "59c3f7a1d8e24056c9f1a3d5e7b9c1f3a5d75607",
			Subject:   wbText(locale, "精简右侧面板默认排序并移除产物标签", "Streamline inspector tab order to five Git-focused panels"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-60 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "internal/showcase/workbench/c1_panels.go", Added: 24, Deleted: 32}},
		},
		{
			SHA:       "38a7d1e5b9c46208a8d0e2b4c6f8a0d2e4b66796",
			Subject:   wbText(locale, "补充会话信息一屏均匀折叠配额回归测试", "Add viewport-fit balanced quota regression tests for Overview"),
			Author:    "Dev-03",
			Timestamp: p.now.Add(-68 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "tests/threadpanel/overview_test.go", Added: 54, Deleted: 8}},
		},
		{
			SHA:       "1f5b9d3e7a2c8410f5d7e9a1c3b5f7d9e1a37885",
			Subject:   wbText(locale, "优化大仓库文件树延迟加载与滚动裁切", "Optimize deferred loading and scroll clipping in FileTree"),
			Author:    "Dev-02",
			Timestamp: p.now.Add(-75 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "tests/filetree/deferred_test.go", Added: 42, Deleted: 10}},
		},
		{
			SHA:       "c04e8a2d6f1b9537e0a2d4f6b8c0e2a4d6f88974",
			Subject:   wbText(locale, "统一三主题分割线与细线边框对比度 Token", "Unify hairline divider contrast tokens across three themes"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-82 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "ui/threadpanel/chrome.go", Added: 19, Deleted: 14}},
		},
		{
			SHA:       "9d3a7c1f5e0b8624a3c5f7e9b1d3a5c7f9e19063",
			Subject:   wbText(locale, "为协作树补充订阅徽章一键显隐开关", "Add header bell toggle for collaboration subscription pills"),
			Author:    "Dev-02",
			Timestamp: p.now.Add(-90 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "ui/threadpanel/collaboration.go", Added: 31, Deleted: 6}},
		},
		{
			SHA:       "6b1e5a9c3d8f7402e1a3c5d7f9b1e3a5c7d90152",
			Subject:   wbText(locale, "为品牌图标扩展常用模型厂商矢量图元", "Expand brand vector icons for workspace providers"),
			Author:    "Dev-03",
			Timestamp: p.now.Add(-98 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "ui/icons/brands/brands.go", Added: 46, Deleted: 4}},
		},
		{
			SHA:       "48f2c6a0e4b95173f2c4a6e8b0d2f4c6a8e01241",
			Subject:   wbText(locale, "初始化桌面审阅工作台三栏骨架与主题挂载", "Bootstrap three-pane desktop review workbench shell"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-110 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "internal/showcase/workbench/workbench.go", Added: 210, Deleted: 0}},
		},
	}
}

func (p *c1PanelsState) ensureCommits(locale string) []threadpanel.GitCommit {
	if len(p.gitCommits) == 0 {
		p.gitCommits = p.seedCommits(locale)
		p.gitCommitLocale = locale
		return p.gitCommits
	}
	if p.gitCommitLocale != locale {
		seeded := p.seedCommits(locale)
		bySHA := make(map[string]string, len(seeded))
		for _, cm := range seeded {
			bySHA[cm.SHA] = cm.Subject
		}
		for i := range p.gitCommits {
			if subj, ok := bySHA[p.gitCommits[i].SHA]; ok {
				p.gitCommits[i].Subject = subj
			}
		}
		p.gitCommitLocale = locale
	}
	return p.gitCommits
}

func (p *c1PanelsState) commits(locale string) []threadpanel.GitCommit {
	return p.ensureCommits(locale)
}

func (p *c1PanelsState) artifactsData(locale string) threadpanel.ArtifactsData {
	turnExcerpt := wbText(locale, "同步生成新版审阅规格书与键盘导航说明。", "Generated updated review specification and keyboard navigation notes.")
	return threadpanel.ArtifactsData{
		Now: p.now,
		Items: []threadpanel.Artifact{
			{
				ID:           "specification",
				Title:        wbText(locale, "审阅标记设计", "Review specification"),
				Kind:         threadpanel.ArtifactKindDoc,
				SourceAgent:  "revision",
				SourceTurnID: "turn-14",
				TurnExcerpt:  turnExcerpt,
				SiblingIDs:   []string{"verification"},
				Revisions: []threadpanel.ArtifactRevision{
					{
						ID:        "1",
						Path:      "/workspace/atlas/deliverables/review-spec-v1.md",
						SizeLabel: "4.2 KB",
						UpdatedAt: p.now.Add(-52 * time.Minute),
						Content:   "# Review Markers v1\n\nInitial draft covering per-file checkboxes.\n\n- Stores viewed state by path only.\n- Resets on branch switch.\n",
					},
					{
						ID:        "2",
						Path:      "/workspace/atlas/deliverables/review-spec-v2.md",
						SizeLabel: "6.8 KB",
						UpdatedAt: p.now.Add(-12 * time.Minute),
						Content:   "# Review Markers v2\n\nRevision-bound viewed state for desktop review panels.\n\n## Guarantees\n\n- **Revision binding**: marks reset automatically when file content changes.\n- **Keyboard focus**: toggling `Viewed` retains tree selection.\n- **Adaptive layout**: switches to split diff at `>= 760` DIP.\n",
					},
				},
			},
			{
				ID:           "keyboard-report",
				Title:        wbText(locale, "键盘导航报告", "Keyboard navigation report"),
				Kind:         threadpanel.ArtifactKindDoc,
				SourceAgent:  "keyboard",
				SourceTurnID: "turn-13",
				Revisions: []threadpanel.ArtifactRevision{
					{
						ID:        "1",
						Path:      "/workspace/atlas/deliverables/keyboard-checklist.md",
						SizeLabel: "2.4 KB",
						UpdatedAt: p.now.Add(-18 * time.Minute),
						Content:   "# Keyboard Checklist\n\n- `ArrowUp` / `ArrowDown`: traverse file tree\n- `Escape`: close popover before outer disclosure\n- `Tab`: reach copy action cleanly\n",
					},
				},
			},
			{
				ID:           "screenshots",
				Title:        wbText(locale, "审阅界面截图组", "Review screenshots"),
				Kind:         threadpanel.ArtifactKindImage,
				SourceAgent:  "visual",
				SourceTurnID: "turn-11",
				Revisions: []threadpanel.ArtifactRevision{
					{
						ID:        "1",
						Path:      "/workspace/atlas/deliverables/review-screenshots.png",
						SizeLabel: "312 KB",
						UpdatedAt: p.now.Add(-24 * time.Minute),
						Summary:   wbText(locale, "浅色、深色与纯黑三主题会话面板界面截图。", "Light, Dark, and OLED captures of the session panel suite."),
					},
				},
			},
			{
				ID:           "preview",
				Title:        wbText(locale, "审阅标记交互预览", "Review marker preview"),
				Kind:         threadpanel.ArtifactKindPage,
				SourceTurnID: "turn-12",
				Revisions: []threadpanel.ArtifactRevision{
					{
						ID:        "1",
						Path:      "/workspace/atlas/deliverables/review-markers.html",
						SizeLabel: "48 KB",
						UpdatedAt: p.now.Add(-8 * time.Minute),
						Summary:   wbText(locale, "审阅标记状态的静态交互预览页面。", "Interactive static preview bundle for review marker states."),
					},
				},
			},
			{
				ID:           "verification",
				Title:        wbText(locale, "回归验证记录", "Regression results"),
				Kind:         threadpanel.ArtifactKindData,
				SourceAgent:  "regression",
				SourceTurnID: "turn-14",
				TurnExcerpt:  turnExcerpt,
				SiblingIDs:   []string{"specification"},
				Revisions: []threadpanel.ArtifactRevision{
					{
						ID:        "1",
						Path:      "/workspace/atlas/deliverables/review-verification.json",
						SizeLabel: "1.9 KB",
						UpdatedAt: p.now.Add(-3 * time.Minute),
						Language:  "json",
						Content:   "{\n  \"suite\": \"threadpanel\",\n  \"themes\": [\"light\", \"dark\", \"black\"],\n  \"widths\": [340, 760],\n  \"passed\": 24,\n  \"failed\": 0\n}\n",
					},
				},
			},
		},
	}
}

func (p *c1PanelsState) overviewData(locale string) threadpanel.OverviewData {
	commits := p.commits(locale)
	return threadpanel.OverviewData{
		ParentOptions: []threadpanel.OverviewSelectOption{
			{ID: "none", Label: wbText(locale, "无", "None")},
			{ID: "review", Label: wbText(locale, "完善变更审阅工作流", "Improve the change review workflow")},
		},
		Project:      "atlas-workspace",
		Environment:  "Worktree",
		Machine:      "usw1",
		Directory:    "/workspace/atlas/worktrees/review-markers",
		RootPath:     "/workspace/atlas",
		Branch:       "feature/review-markers",
		BaseOptions:  []threadpanel.OverviewSelectOption{{ID: "main", Label: "main"}, {ID: "origin/main", Label: "origin/main"}},
		BaseRevision: "a71c9e2",
		Ahead:        p.gitAhead,
		Behind:       p.gitBehind,
		Collaborators: []threadpanel.OverviewCollaborator{
			{
				ID:           "revision",
				Title:        wbText(locale, "审查已读状态的版本归属", "Review revision ownership of read markers"),
				ProviderIcon: brands.OpenAI(),
				Tone:         status.SessionRunning,
				Duration:     "1m 12s",
				Relation:     threadpanel.CollabRelationChildSession,
				Subscription: threadpanel.CollabSubscriptionSubscribed,
				DeliveryMode: threadpanel.CollabDeliveryQueued,
				Runtime:      status.RuntimeAgent,
				Worktree:     "feat/review-markers",
				Summary:      wbText(locale, "核对 Revision 绑定与文件重载后的已读状态归属。", "Checking revision binding and read-marker ownership across reloads."),
				UpdatedText:  wbText(locale, "开始 · 1m", "Started · 1m"),
				DefaultOpen:  true,
			},
			{
				ID:            "visual",
				ParentID:      "revision",
				Title:         wbText(locale, "检查审阅标记的视觉状态", "Check review marker states"),
				ProviderIcon:  brands.Gemini(),
				Tone:          status.SessionIdle,
				Completed:     true,
				TotalDuration: "46s",
				Relation:      threadpanel.CollabRelationSubagent,
				Subscription:  threadpanel.CollabSubscriptionSubscribed,
				DeliveryMode:  threadpanel.CollabDeliveryImmediate,
				Summary:       wbText(locale, "三主题审阅标记前景与边框对比度核对完成。", "Verified review marker contrast across all three themes."),
				UpdatedText:   wbText(locale, "完成 · 4m", "Finished · 4m"),
			},
			{
				ID:           "keyboard",
				ParentID:     "revision",
				Title:        wbText(locale, "检查键盘与焦点顺序", "Check keyboard controls and focus order"),
				ProviderIcon: brands.Claude(),
				Tone:         status.SessionRunning,
				Duration:     "54s",
				Relation:     threadpanel.CollabRelationChildSession,
				Subscription: threadpanel.CollabSubscriptionSubscribed,
				DeliveryMode: threadpanel.CollabDeliveryQueued,
				Runtime:      status.RuntimeCLI,
				Summary:      wbText(locale, "核查树节点折叠、方向键与焦点归位链路。", "Verifying tree disclosure, arrow keys, and focus return."),
				UpdatedText:  wbText(locale, "开始 · 1m", "Started · 1m"),
			},
			{
				ID:           "regression",
				ParentID:     "keyboard",
				Title:        wbText(locale, "验证焦点与键盘快捷键", "Validate focus and keyboard shortcuts"),
				ProviderIcon: brands.OpenAI(),
				Tone:         status.SessionRunning,
				Duration:     "22s",
				Relation:     threadpanel.CollabRelationSubagent,
				Subscription: threadpanel.CollabSubscriptionSubscribed,
				DeliveryMode: threadpanel.CollabDeliveryImmediate,
				Summary:      wbText(locale, "执行键盘快捷键矩阵回归测试。", "Running keyboard shortcut regression matrix."),
				UpdatedText:  wbText(locale, "开始 · 刚刚", "Started · now"),
			},
			{
				ID:           "architecture",
				Title:        wbText(locale, "审查状态保存边界", "Review state ownership"),
				ProviderIcon: brands.Claude(),
				Tone:         status.SessionWaiting,
				Duration:     "38s",
				Relation:     threadpanel.CollabRelationSubagent,
				Subscription: threadpanel.CollabSubscriptionSubscribed,
				DeliveryMode: threadpanel.CollabDeliveryImmediate,
				Summary:      wbText(locale, "等待确认持久化字段与回放边界。", "Waiting to confirm persisted fields and replay boundaries."),
				UpdatedText:  wbText(locale, "开始 · 刚刚", "Started · now"),
			},
			{
				ID:            "terminology",
				Title:         wbText(locale, "统一审阅标记术语", "Align review terminology"),
				ProviderIcon:  brands.Kimi(),
				Tone:          status.SessionIdle,
				Completed:     true,
				TotalDuration: "31s",
				Relation:      threadpanel.CollabRelationChildSession,
				Subscription:  threadpanel.CollabSubscriptionUnwatched,
				Origin:        threadpanel.CollabOriginFork,
				Runtime:       status.RuntimeAgent,
				Summary:       wbText(locale, "双语词表核对与术语对齐已完成。", "Bilingual glossary and terminology alignment finished."),
				UpdatedText:   wbText(locale, "完成 · 9m", "Finished · 9m"),
			},
		},
		Commits: commits,
		CommittedFiles: []threadpanel.GitCommitFile{
			{Path: "internal/review/view.go", Added: 88, Deleted: 20},
			{Path: "internal/review/state/store.go", Added: 46, Deleted: 8},
			{Path: "internal/review/state/revision.go", Added: 39, Deleted: 6},
			{Path: "internal/review/state/cache/filter.go", Added: 22, Deleted: 10},
			{Path: "internal/review/tests/review_test.go", Added: 65, Deleted: 0},
			{Path: "internal/review/legacy.go", Added: 0, Deleted: 18},
			{Path: "docs/review.md", Added: 58, Deleted: 12},
		},
		Now: p.now,
	}
}

func (p *c1PanelsState) gitData(locale string) threadpanel.GitData {
	commits := p.ensureCommits(locale)
	var added, deleted uint64
	commitFiles := make([]threadpanel.GitFileSelection, 0, len(p.changeFiles))
	for _, f := range p.changeFiles {
		added += f.Added
		deleted += f.Deleted
		commitFiles = append(commitFiles, threadpanel.GitFileSelection{
			Path:    f.Path,
			Staged:  f.Staged,
			Added:   f.Added,
			Deleted: f.Deleted,
		})
	}

	var showCommitBox bool
	var primary threadpanel.GitPrimaryAction
	switch {
	case len(p.changeFiles) > 0:
		showCommitBox = true
		msgEmpty := strings.TrimSpace(p.git.CommitMessage) == ""
		primary = threadpanel.GitPrimaryAction{
			ID:       "commit",
			Label:    wbText(locale, "保存并提交", "Commit changes"),
			Disabled: msgEmpty,
		}
		if msgEmpty {
			primary.DisabledReason = wbText(locale, "请先输入提交说明", "Enter a commit message first")
		}
	case p.gitAhead > 0:
		primary = threadpanel.GitPrimaryAction{
			ID:    "push",
			Label: wbText(locale, fmt.Sprintf("推送到远端 (%d)", p.gitAhead), fmt.Sprintf("Push to remote (%d)", p.gitAhead)),
		}
	case p.gitBehind > 0:
		primary = threadpanel.GitPrimaryAction{
			ID:    "pull",
			Label: wbText(locale, fmt.Sprintf("拉取并同步 (%d)", p.gitBehind), fmt.Sprintf("Pull updates (%d)", p.gitBehind)),
		}
	}

	syncState := threadpanel.GitSyncAheadBehind
	if p.gitAhead == 0 && p.gitBehind == 0 {
		syncState = threadpanel.GitSyncEven
	}
	noChangesReason := ""
	if len(p.changeFiles) == 0 {
		noChangesReason = wbText(locale, "当前没有未提交改动", "No uncommitted changes")
	}
	noAheadReason := ""
	if p.gitAhead == 0 {
		noAheadReason = wbText(locale, "没有待推送的提交", "No commits to push")
	}

	return threadpanel.GitData{
		Branch:     "feature/review-markers",
		BaseBranch: p.baseBranch,
		BaseOptions: []threadpanel.GitBranchOption{
			{ID: "main", Label: "main", Meta: "a71c9e2"},
			{ID: "origin/main", Label: "origin/main", Meta: "a71c9e2"},
		},
		SyncState:     syncState,
		SyncWarning:   p.gitSyncNote,
		Ahead:         p.gitAhead,
		Behind:        p.gitBehind,
		ChangedCount:  len(p.changeFiles),
		AddedLines:    added,
		DeletedLines:  deleted,
		ShowCommitBox: showCommitBox,
		CommitFiles:   commitFiles,
		PrimaryAction: primary,
		MenuActions: []threadpanel.GitMenuAction{
			{ID: "push", Label: wbText(locale, "推送分支", "Push branch"), Command: "git push", Icon: icons.Upload(), Disabled: p.gitAhead == 0, Reason: noAheadReason},
			{ID: "fetch", Label: wbText(locale, "获取远端", "Fetch"), Command: "git fetch", Icon: icons.RefreshCw()},
			{ID: "pull", Label: wbText(locale, "拉取更新", "Pull"), Command: "git pull", Icon: icons.Download()},
			{ID: "stash", Label: wbText(locale, "贮藏变更", "Stash changes"), Command: "git stash", Icon: icons.Archive(), Section: 1, Disabled: len(p.changeFiles) == 0, Reason: noChangesReason},
			{ID: "discard", Label: wbText(locale, "放弃全部未提交改动", "Discard all changes"), Command: "git checkout -- .", Icon: icons.Trash2(), Section: 2, Danger: true, HoldDuration: 600 * time.Millisecond, Disabled: len(p.changeFiles) == 0, Reason: noChangesReason},
		},
		Commits: commits,
		Now:     p.now,
	}
}

func (p *c1PanelsState) commitChangeFiles(locale, sha string) []threadpanel.ChangeFile {
	commits := p.commits(locale)
	var target *threadpanel.GitCommit
	for i := range commits {
		if commits[i].SHA == sha {
			target = &commits[i]
			break
		}
	}
	if target == nil && len(commits) > 0 {
		target = &commits[0]
	}
	if target == nil {
		return nil
	}
	rev := target.SHA
	if len(rev) > 7 {
		rev = rev[:7]
	}
	out := make([]threadpanel.ChangeFile, 0, len(target.Files))
	for _, f := range target.Files {
		oldText, newText := f.OldText, f.NewText
		if oldText == "" && newText == "" {
			oldText, newText = commitFilePreviewText(rev, f.Path)
		}
		out = append(out, threadpanel.ChangeFile{
			Path:     f.Path,
			Revision: "commit-" + rev,
			Staged:   false,
			IsTest:   strings.HasSuffix(f.Path, "_test.go"),
			Added:    f.Added,
			Deleted:  f.Deleted,
			OldText:  oldText,
			NewText:  newText,
			Language: f.Language,
		})
	}
	return out
}

func commitFilePreviewText(shortSHA, filePath string) (string, string) {
	switch filePath {
	case "internal/review/view.go":
		return "package review\n\n// Commit " + shortSHA + " baseline\nfunc PreserveLayout(open bool) bool {\n\treturn open\n}\n",
			"package review\n\n// Commit " + shortSHA + " snapshot (historical commit diff)\nfunc PreserveLayout(open bool, width float32) bool {\n\treturn open && width > 0\n}\n"
	case "internal/review/legacy.go":
		return "package review\n\n// Removed in commit " + shortSHA + "\nfunc legacyFlag() bool { return false }\n", ""
	default:
		return "// Baseline before commit " + shortSHA + ": " + filePath + "\n",
			"// Snapshot at commit " + shortSHA + ": " + filePath + "\n"
	}
}

func (p *c1PanelsState) changesData(locale string) threadpanel.ChangesData {
	if p.changesScope == threadpanel.ChangeScopeCommit {
		sha := p.selectedCommitSHA
		if sha == "" {
			sha = p.git.SelectedSHA
		}
		return threadpanel.ChangesData{
			Scope:        threadpanel.ChangeScopeCommit,
			BaseLabel:    p.baseBranch,
			RootPath:     wbWorkspaceRootPath,
			Files:        p.commitChangeFiles(locale, sha),
			AllowStaging: false,
		}
	}
	return threadpanel.ChangesData{
		Scope:        p.changesScope,
		BaseLabel:    p.baseBranch,
		HeadLabel:    wbText(locale, "Worktree", "worktree"),
		RootPath:     wbWorkspaceRootPath,
		Files:        p.changeFiles,
		AllowStaging: p.changesScope == threadpanel.ChangeScopeUncommitted,
		Notes:        p.changeNotes,
	}
}

func (s *State) c1EffectiveWidth(totalW float32) float32 {
	navUsed := float32(0)
	if !s.layoutPrefs.NavigationClosed {
		navUsed = s.effectiveNavWidth()
	}
	avail := max(shellToolMinWidth, totalW-shellRailWidth-navUsed-shellConversationMin)
	return min(s.effectiveToolWidth(), avail)
}

func (s *State) collaborationData(locale string) threadpanel.CollaborationData {
	s.c1.init()
	ctx := s.resolveActiveB1View()
	return s.collaborationDataForOwner(locale, ctx, s.resolveEffectiveOwner(ctx))
}

func (s *State) collaborationDataForOwner(locale string, ctx b1ViewContext, ownerID string) threadpanel.CollaborationData {
	s.c1.init()
	now := s.c1.now

	currentID := ownerID
	currentTitle := wbText(locale, "当前工作区会话", "Current workspace session")
	currentIcon := brands.OpenAI()
	currentRuntime := status.RuntimeAgent
	currentTone := status.SessionRunning
	currentPaused := false
	for _, sess := range ctx.sessions {
		if sess.ID == currentID {
			currentTitle = sess.Title
			if sess.ProviderIcon != nil {
				currentIcon = sess.ProviderIcon
			}
			if sess.Runtime != "" {
				currentRuntime = sess.Runtime
			}
			if sess.Status.Tone != "" {
				currentTone = sess.Status.Tone
			}
			currentPaused = sess.Status.QueuePaused
			break
		}
	}
	if currentID == "" {
		currentID = "collab-current"
		if ctx.branch != "" {
			currentTitle = ctx.branch
		}
	}

	applyStop := func(m threadpanel.CollabMember) threadpanel.CollabMember {
		if s.c1.collabStopped[m.ID] {
			m.Completed = true
			m.Tone = status.SessionIdle
			m.QueuePaused = false
			m.CanStop = false
			m.FinishedAt = now
			m.UpdatedAt = now
		}
		return m
	}

	subFor := func(id string, fallback threadpanel.CollabSubscription) threadpanel.CollabSubscription {
		if sub, ok := s.c1.collabSubs[id]; ok {
			return sub
		}
		return fallback
	}

	members := []threadpanel.CollabMember{
		{
			ID:           "collab-parent",
			Title:        wbText(locale, "完善变更审阅工作流", "Improve the change review workflow"),
			ProviderIcon: brands.OpenAI(),
			Relation:     threadpanel.CollabRelationParent,
			Runtime:      status.RuntimeAgent,
			Tone:         status.SessionIdle,
			Summary:      wbText(locale, "协调面板架构、拆分子任务并汇总验证结果的上级会话。", "Parent session coordinating panel contracts and subtask integration."),
			UpdatedAt:    now.Add(-15 * time.Minute),
		},
		{
			ID:           currentID,
			ParentID:     "collab-parent",
			Title:        currentTitle,
			ProviderIcon: currentIcon,
			Relation:     threadpanel.CollabRelationCurrent,
			Runtime:      currentRuntime,
			Tone:         currentTone,
			QueuePaused:  currentPaused,
			Summary:      wbText(locale, "当前正在执行审阅与集成的焦点会话。", "Active focal session running review and integration."),
			StartedAt:    now.Add(-18 * time.Minute),
		},
	}

	addedSibling := false
	for _, sess := range ctx.sessions {
		if sess.ID == currentID {
			continue
		}
		members = append(members, threadpanel.CollabMember{
			ID:           sess.ID,
			ParentID:     "collab-parent",
			Title:        sess.Title,
			ProviderIcon: sess.ProviderIcon,
			Relation:     threadpanel.CollabRelationSibling,
			Subscription: subFor(sess.ID, threadpanel.CollabSubscriptionUnwatched),
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Runtime:      sess.Runtime,
			Tone:         sess.Status.Tone,
			QueuePaused:  sess.Status.QueuePaused,
			UpdatedAt:    now.Add(-6 * time.Minute),
		})
		addedSibling = true
	}
	if !addedSibling {
		for _, peer := range s.sameViewSiblingSessions(ctx, currentID) {
			members = append(members, threadpanel.CollabMember{
				ID:           peer.ID,
				ParentID:     "collab-parent",
				Title:        peer.Title,
				ProviderIcon: peer.ProviderIcon,
				Relation:     threadpanel.CollabRelationSibling,
				Subscription: subFor(peer.ID, threadpanel.CollabSubscriptionUnwatched),
				DeliveryMode: threadpanel.CollabDeliveryQueued,
				Runtime:      peer.Runtime,
				Tone:         peer.Status.Tone,
				QueuePaused:  peer.Status.QueuePaused,
				UpdatedAt:    now.Add(-6 * time.Minute),
			})
		}
	}
	members = append(members,
		threadpanel.CollabMember{
			ID:           "collab-sib-fork",
			ParentID:     "collab-parent",
			Title:        wbText(locale, "token 对齐", "Token sync"),
			ProviderIcon: brands.Claude(),
			Relation:     threadpanel.CollabRelationSibling,
			Subscription: subFor("collab-sib-fork", threadpanel.CollabSubscriptionSubscribed),
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Origin:       threadpanel.CollabOriginFork,
			Runtime:      status.RuntimeAgent,
			Tone:         status.SessionRunning,
			Summary:      wbText(locale, "同级 Fork 会话且已订阅，保持单行平铺显示。", "Subscribed peer fork session kept flat in Context."),
			StartedAt:    now.Add(-6 * time.Minute),
		},
		threadpanel.CollabMember{
			ID:           "collab-sib-cli",
			ParentID:     "collab-parent",
			Title:        wbText(locale, "全仓构建缓存清理与增量回归终端会话", "Workspace cache prune and incremental regression terminal"),
			ProviderIcon: brands.Kimi(),
			Relation:     threadpanel.CollabRelationSibling,
			Subscription: subFor("collab-sib-cli", threadpanel.CollabSubscriptionUnwatched),
			Runtime:      status.RuntimeCLI,
			Tone:         status.SessionHibernated,
			Summary:      wbText(locale, "同级 CLI 终端会话，当前未订阅。", "Unwatched peer CLI session."),
			UpdatedAt:    now.Add(-32 * time.Minute),
		},
		threadpanel.CollabMember{
			ID:           "collab-sib-ci",
			ParentID:     "collab-parent",
			Title:        "CI",
			ProviderIcon: brands.OpenAI(),
			Relation:     threadpanel.CollabRelationSibling,
			Subscription: subFor("collab-sib-ci", threadpanel.CollabSubscriptionSubscribed),
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Runtime:      status.RuntimeCLI,
			Tone:         status.SessionRunning,
			StartedAt:    now.Add(-2 * time.Minute),
		},
		threadpanel.CollabMember{
			ID:           "collab-sib-layout",
			ParentID:     "collab-parent",
			Title:        wbText(locale, "三栏拖拽边界与窄屏阈值验证", "Three-pane drag bounds & narrow threshold check"),
			ProviderIcon: brands.Qwen(),
			Relation:     threadpanel.CollabRelationSibling,
			Subscription: subFor("collab-sib-layout", threadpanel.CollabSubscriptionUnwatched),
			Origin:       threadpanel.CollabOriginCrossModelFork,
			Runtime:      status.RuntimeAgent,
			Tone:         status.SessionIdle,
			UpdatedAt:    now.Add(-14 * time.Minute),
		},
		threadpanel.CollabMember{
			ID:           "collab-sib-theme",
			ParentID:     "collab-parent",
			Title:        wbText(locale, "浅色边框微调", "Light border polish"),
			ProviderIcon: brands.Gemini(),
			Relation:     threadpanel.CollabRelationSibling,
			Subscription: subFor("collab-sib-theme", threadpanel.CollabSubscriptionSubscribed),
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Origin:       threadpanel.CollabOriginFork,
			Runtime:      status.RuntimeAgent,
			Tone:         status.SessionWaiting,
			StartedAt:    now.Add(-11 * time.Minute),
		},
		threadpanel.CollabMember{
			ID:           "collab-sib-a11y",
			ParentID:     "collab-parent",
			Title:        "a11y",
			ProviderIcon: brands.OpenAI(),
			Relation:     threadpanel.CollabRelationSibling,
			Subscription: subFor("collab-sib-a11y", threadpanel.CollabSubscriptionUnwatched),
			Runtime:      status.RuntimeCLI,
			Tone:         status.SessionIdle,
		},
		threadpanel.CollabMember{
			ID:           "collab-sib-kbd",
			ParentID:     "collab-parent",
			Title:        wbText(locale, "快捷键冲突排查与焦点环顺序回归", "Shortcut conflict check and focus-ring regression"),
			ProviderIcon: brands.Claude(),
			Relation:     threadpanel.CollabRelationSibling,
			Subscription: subFor("collab-sib-kbd", threadpanel.CollabSubscriptionSubscribed),
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Origin:       threadpanel.CollabOriginFork,
			Runtime:      status.RuntimeAgent,
			Tone:         status.SessionRunning,
			StartedAt:    now.Add(-4 * time.Minute),
		},
		threadpanel.CollabMember{
			ID:           "collab-sib-wasm",
			ParentID:     "collab-parent",
			Title:        wbText(locale, "Wasm 产物压缩", "Wasm bundle trim"),
			ProviderIcon: brands.Kimi(),
			Relation:     threadpanel.CollabRelationSibling,
			Subscription: subFor("collab-sib-wasm", threadpanel.CollabSubscriptionUnwatched),
			Origin:       threadpanel.CollabOriginCrossModelFork,
			Runtime:      status.RuntimeCLI,
			Tone:         status.SessionIdle,
		},
		threadpanel.CollabMember{
			ID:           "collab-sib-perf",
			ParentID:     "collab-parent",
			Title:        "fps",
			ProviderIcon: brands.Qwen(),
			Relation:     threadpanel.CollabRelationSibling,
			Subscription: subFor("collab-sib-perf", threadpanel.CollabSubscriptionSubscribed),
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Runtime:      status.RuntimeCLI,
			Tone:         status.SessionRunning,
			StartedAt:    now.Add(-14 * time.Minute),
		},
		threadpanel.CollabMember{
			ID:           "collab-sib-diff",
			ParentID:     "collab-parent",
			Title:        wbText(locale, "变更面板默认折叠与索引拖拽体验校对", "Changes panel collapsed default and index drag polish"),
			ProviderIcon: brands.Gemini(),
			Relation:     threadpanel.CollabRelationSibling,
			Subscription: subFor("collab-sib-diff", threadpanel.CollabSubscriptionUnwatched),
			Runtime:      status.RuntimeAgent,
			Tone:         status.SessionIdle,
		},
		threadpanel.CollabMember{
			ID:           "collab-sib-tree",
			ParentID:     "collab-parent",
			Title:        wbText(locale, "目录树搜索", "Tree search"),
			ProviderIcon: brands.OpenAI(),
			Relation:     threadpanel.CollabRelationSibling,
			Subscription: subFor("collab-sib-tree", threadpanel.CollabSubscriptionSubscribed),
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Runtime:      status.RuntimeAgent,
			Tone:         status.SessionIdle,
		},
		threadpanel.CollabMember{
			ID:           "collab-sib-locale",
			ParentID:     "collab-parent",
			Title:        wbText(locale, "双语词条缺漏与长文本截断复查", "Bilingual locale coverage and truncation pass"),
			ProviderIcon: brands.Qwen(),
			Relation:     threadpanel.CollabRelationSibling,
			Subscription: subFor("collab-sib-locale", threadpanel.CollabSubscriptionUnwatched),
			Origin:       threadpanel.CollabOriginCrossModelFork,
			Runtime:      status.RuntimeAgent,
			Tone:         status.SessionHibernated,
		},
		threadpanel.CollabMember{
			ID:           "collab-sib-scroll",
			ParentID:     "collab-parent",
			Title:        wbText(locale, "滚动惯性", "Scroll inertia"),
			ProviderIcon: brands.Claude(),
			Relation:     threadpanel.CollabRelationSibling,
			Subscription: subFor("collab-sib-scroll", threadpanel.CollabSubscriptionSubscribed),
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Runtime:      status.RuntimeCLI,
			Tone:         status.SessionRunning,
			StartedAt:    now.Add(-9 * time.Minute),
		},
		threadpanel.CollabMember{
			ID:           "collab-sib-menu",
			ParentID:     "collab-parent",
			Title:        wbText(locale, "右键路径复制子菜单键盘导航校验", "Context menu copy-path keyboard navigation audit"),
			ProviderIcon: brands.Kimi(),
			Relation:     threadpanel.CollabRelationSibling,
			Subscription: subFor("collab-sib-menu", threadpanel.CollabSubscriptionUnwatched),
			Runtime:      status.RuntimeAgent,
			Tone:         status.SessionIdle,
		},
		threadpanel.CollabMember{
			ID:           "collab-sib-docs",
			ParentID:     "collab-parent",
			Title:        "docs",
			ProviderIcon: brands.Gemini(),
			Relation:     threadpanel.CollabRelationSibling,
			Subscription: subFor("collab-sib-docs", threadpanel.CollabSubscriptionUnwatched),
			Runtime:      status.RuntimeAgent,
			Tone:         status.SessionIdle,
		},
	)

	members = append(members,
		applyStop(threadpanel.CollabMember{
			ID:           "collab-wt-files",
			ParentID:     currentID,
			Title:        "files-and-tabs",
			ProviderIcon: brands.OpenAI(),
			Relation:     threadpanel.CollabRelationChildSession,
			Subscription: subFor("collab-wt-files", threadpanel.CollabSubscriptionSubscribed),
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Runtime:      status.RuntimeCLI,
			Tone:         status.SessionAgents,
			Worktree:     "feat/files-and-tabs",
			Summary:      wbText(locale, "已订阅的子 Worktree，负责文件面板与标签栏实现。", "Subscribed child worktree implementing the files panel and tabs."),
			StartedAt:    now.Add(-12 * time.Minute),
			CanStop:      true,
			DefaultOpen:  true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-sub-revision",
			ParentID:     "collab-wt-files",
			Title:        wbText(locale, "审查已读状态的版本归属", "Review revision ownership"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionRunning,
			Summary:      wbText(locale, "核对 Revision 绑定与缓冲重载边界。", "Checking revision binding and buffer reload edges."),
			StartedAt:    now.Add(-4 * time.Minute),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-l3-lint",
			ParentID:     "collab-wt-files",
			Title:        "lint",
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionIdle,
			Summary:      wbText(locale, "静态检查与格式校验已完成。", "Static lint and formatting pass idle."),
			UpdatedAt:    now.Add(-3 * time.Minute),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-l3-tokens",
			ParentID:     "collab-wt-files",
			Title:        wbText(locale, "等待审批后更新三主题语义 Token 映射与边框对比度", "Await approval to update semantic token mapping and border contrast"),
			ProviderIcon: brands.Claude(),
			Relation:     threadpanel.CollabRelationChildSession,
			Subscription: subFor("collab-l3-tokens", threadpanel.CollabSubscriptionSubscribed),
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Runtime:      status.RuntimeAgent,
			Tone:         status.SessionWaiting,
			Summary:      wbText(locale, "等待确认浅色与纯黑分割线 Token 调整。", "Waiting to confirm hairline divider token update."),
			StartedAt:    now.Add(-3 * time.Minute),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-l3-queue",
			ParentID:     "collab-wt-files",
			Title:        wbText(locale, "标签拖拽队列", "Tab drag queue"),
			ProviderIcon: brands.Gemini(),
			Relation:     threadpanel.CollabRelationChildSession,
			Subscription: subFor("collab-l3-queue", threadpanel.CollabSubscriptionSubscribed),
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Runtime:      status.RuntimeCLI,
			Tone:         status.SessionRunning,
			QueuePaused:  true,
			Summary:      wbText(locale, "后续排队任务已暂停，当前步骤仍在执行。", "Queued follow-ups paused while active step finishes."),
			StartedAt:    now.Add(-9 * time.Minute),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-l3-error",
			ParentID:     "collab-wt-files",
			Title:        wbText(locale, "diff 锚点失败", "Diff anchor error"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionError,
			Summary:      wbText(locale, "重命名文件后未能定位旧批注行号。", "Could not resolve prior note line after rename."),
			UpdatedAt:    now.Add(-2 * time.Minute),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-l3-copy",
			ParentID:     "collab-wt-files",
			Title:        wbText(locale, "路径复制", "Copy path"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionIdle,
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-l3-keys",
			ParentID:     "collab-wt-files",
			Title:        wbText(locale, "文件标签快捷键 Ctrl+W / Ctrl+Alt+C 冲突矩阵回归", "File tab shortcut conflict matrix regression"),
			ProviderIcon: brands.OpenAI(),
			Relation:     threadpanel.CollabRelationChildSession,
			Subscription: subFor("collab-l3-keys", threadpanel.CollabSubscriptionSubscribed),
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Runtime:      status.RuntimeExec,
			Tone:         status.SessionRunning,
			Summary:      wbText(locale, "非交互式无头回归测试，逐项校验快捷键冲突矩阵。", "Headless non-interactive suite validating shortcut conflict matrix."),
			StartedAt:    now.Add(-5 * time.Minute),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-l3-empty",
			ParentID:     "collab-wt-files",
			Title:        wbText(locale, "空态聚焦", "Empty focus"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionIdle,
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-wt-tokens",
			ParentID:     currentID,
			Title:        "design-token-audit",
			ProviderIcon: brands.Gemini(),
			Relation:     threadpanel.CollabRelationChildSession,
			Subscription: subFor("collab-wt-tokens", threadpanel.CollabSubscriptionSubscribed),
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Runtime:      status.RuntimeAgent,
			Tone:         status.SessionIdle,
			Worktree:     "chore/token-audit",
			Summary:      wbText(locale, "默认折叠的已订阅子 Worktree，展开后包含 4 项子任务。", "Collapsed subscribed child worktree with 4 nested items."),
			CanStop:      true,
			DefaultOpen:  false,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-tok-oled",
			ParentID:     "collab-wt-tokens",
			Title:        wbText(locale, "OLED 复核", "OLED audit"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionRunning,
			StartedAt:    now.Add(-5 * time.Minute),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-tok-contrast",
			ParentID:     "collab-wt-tokens",
			Title:        wbText(locale, "浅深纯黑三主题微徽章前景对比度采样", "Sample micro-badge contrast across light, dark, and OLED"),
			ProviderIcon: brands.Qwen(),
			Relation:     threadpanel.CollabRelationChildSession,
			Subscription: subFor("collab-tok-contrast", threadpanel.CollabSubscriptionSubscribed),
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Runtime:      status.RuntimeAgent,
			Tone:         status.SessionWaiting,
			StartedAt:    now.Add(-1 * time.Minute),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-tok-ratchet",
			ParentID:     "collab-wt-tokens",
			Title:        "ratchet",
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionIdle,
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-tok-seam",
			ParentID:     "collab-wt-tokens",
			Title:        wbText(locale, "细线对齐检查", "Seam alignment check"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionIdle,
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-wt-scroll",
			ParentID:     currentID,
			Title:        "scroll-perf",
			ProviderIcon: brands.Claude(),
			Relation:     threadpanel.CollabRelationChildSession,
			Subscription: subFor("collab-wt-scroll", threadpanel.CollabSubscriptionSubscribed),
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Runtime:      status.RuntimeCLI,
			Tone:         status.SessionRunning,
			Worktree:     "perf/scroll-virtual",
			StartedAt:    now.Add(-15 * time.Minute),
			CanStop:      true,
			DefaultOpen:  true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-scr-fps",
			ParentID:     "collab-wt-scroll",
			Title:        "60fps",
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionRunning,
			StartedAt:    now.Add(-6 * time.Minute),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-scr-mem",
			ParentID:     "collab-wt-scroll",
			Title:        wbText(locale, "长对话万行虚拟化滚轮惯性与内存驻留基线采集", "10k-line virtual scroll wheel inertia and RSS baseline"),
			ProviderIcon: brands.Kimi(),
			Relation:     threadpanel.CollabRelationChildSession,
			Subscription: subFor("collab-scr-mem", threadpanel.CollabSubscriptionSubscribed),
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Runtime:      status.RuntimeAgent,
			Tone:         status.SessionRunning,
			StartedAt:    now.Add(-10 * time.Minute),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-scr-clip",
			ParentID:     "collab-wt-scroll",
			Title:        wbText(locale, "裁切边界", "Clip bounds"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionIdle,
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-fork-terms",
			ParentID:     currentID,
			Title:        wbText(locale, "统一审阅标记术语", "Align review terminology"),
			ProviderIcon: brands.Claude(),
			Relation:     threadpanel.CollabRelationChildSession,
			Subscription: subFor("collab-fork-terms", threadpanel.CollabSubscriptionUnwatched),
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Origin:       threadpanel.CollabOriginFork,
			Runtime:      status.RuntimeAgent,
			Tone:         status.SessionIdle,
			Summary:      wbText(locale, "同模型 Fork 且当前未订阅，不展开下级。", "Same-model fork currently unwatched; descendants stay hidden."),
			UpdatedAt:    now.Add(-11 * time.Minute),
			CanStop:      true,
		}),
		threadpanel.CollabMember{
			ID:       "collab-fork-leaf",
			ParentID: "collab-fork-terms",
			Title:    wbText(locale, "未订阅子节点", "Unwatched child"),
			Relation: threadpanel.CollabRelationSubagent,
			Tone:     status.SessionError,
		},
		applyStop(threadpanel.CollabMember{
			ID:           "collab-cross-bench",
			ParentID:     currentID,
			Title:        wbText(locale, "跨模型长会话滚动与虚拟化内存回归复核", "Cross-model long-session scroll and virtualization relay"),
			ProviderIcon: brands.Kimi(),
			Relation:     threadpanel.CollabRelationChildSession,
			Subscription: subFor("collab-cross-bench", threadpanel.CollabSubscriptionUnwatched),
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Origin:       threadpanel.CollabOriginCrossModelFork,
			Runtime:      status.RuntimeCLI,
			Tone:         status.SessionRunning,
			Summary:      wbText(locale, "跨模型上下文接续且当前未订阅，保持单行显示。", "Cross-model context relay currently unwatched."),
			StartedAt:    now.Add(-8 * time.Minute),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-wt-i18n",
			ParentID:     currentID,
			Title:        wbText(locale, "词条同步", "Locale sync"),
			ProviderIcon: brands.Qwen(),
			Relation:     threadpanel.CollabRelationChildSession,
			Subscription: subFor("collab-wt-i18n", threadpanel.CollabSubscriptionUnwatched),
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Runtime:      status.RuntimeExec,
			Tone:         status.SessionIdle,
			Summary:      wbText(locale, "非交互式词条一致性同步脚本。", "Headless locale parity sync job."),
			UpdatedAt:    now.Add(-7 * time.Minute),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-wt-a11y",
			ParentID:     currentID,
			Title:        wbText(locale, "读屏角色与焦点环语义全量核对", "Full screen-reader role and focus-ring audit"),
			ProviderIcon: brands.OpenAI(),
			Relation:     threadpanel.CollabRelationChildSession,
			Subscription: subFor("collab-wt-a11y", threadpanel.CollabSubscriptionSubscribed),
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Origin:       threadpanel.CollabOriginFork,
			Runtime:      status.RuntimeAgent,
			Tone:         status.SessionWaiting,
			StartedAt:    now.Add(-13 * time.Minute),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-wt-diff",
			ParentID:     currentID,
			Title:        "diff-gutter",
			ProviderIcon: brands.Claude(),
			Relation:     threadpanel.CollabRelationChildSession,
			Subscription: subFor("collab-wt-diff", threadpanel.CollabSubscriptionSubscribed),
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Runtime:      status.RuntimeCLI,
			Tone:         status.SessionRunning,
			Worktree:     "feat/diff-gutter",
			StartedAt:    now.Add(-16 * time.Minute),
			CanStop:      true,
			DefaultOpen:  true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-dif-line",
			ParentID:     "collab-wt-diff",
			Title:        wbText(locale, "行号对齐", "Line gutter"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionRunning,
			StartedAt:    now.Add(-5 * time.Minute),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-dif-fold",
			ParentID:     "collab-wt-diff",
			Title:        wbText(locale, "大文件未修改上下文块默认折叠阈值测试", "Large diff unchanged hunk collapse threshold test"),
			ProviderIcon: brands.Kimi(),
			Relation:     threadpanel.CollabRelationChildSession,
			Subscription: subFor("collab-dif-fold", threadpanel.CollabSubscriptionSubscribed),
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Runtime:      status.RuntimeExec,
			Tone:         status.SessionIdle,
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-dif-note",
			ParentID:     "collab-wt-diff",
			Title:        wbText(locale, "行内批注", "Inline notes"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionWaiting,
			StartedAt:    now.Add(-2 * time.Minute),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-dif-split",
			ParentID:     "collab-wt-diff",
			Title:        wbText(locale, "双栏并排模式横向同步滚动校验", "Split-view horizontal scroll sync check"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionIdle,
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-dif-copy",
			ParentID:     "collab-wt-diff",
			Title:        "copy",
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionIdle,
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-wt-hotkey",
			ParentID:     currentID,
			Title:        "hotkey-matrix",
			ProviderIcon: brands.Gemini(),
			Relation:     threadpanel.CollabRelationChildSession,
			Subscription: subFor("collab-wt-hotkey", threadpanel.CollabSubscriptionSubscribed),
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Runtime:      status.RuntimeAgent,
			Tone:         status.SessionIdle,
			Worktree:     "chore/hotkey-matrix",
			CanStop:      true,
			DefaultOpen:  false,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-hk-mac",
			ParentID:     "collab-wt-hotkey",
			Title:        "macOS",
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionIdle,
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-hk-win",
			ParentID:     "collab-wt-hotkey",
			Title:        wbText(locale, "Windows 快捷键映射", "Windows shortcut map"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionRunning,
			StartedAt:    now.Add(-4 * time.Minute),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-hk-esc",
			ParentID:     "collab-wt-hotkey",
			Title:        wbText(locale, "浮层 Escape 逐层退出顺序核验", "Layered Escape dismissal order check"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionIdle,
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-wt-search",
			ParentID:     currentID,
			Title:        wbText(locale, "全局搜索高亮", "Global search highlight"),
			ProviderIcon: brands.Qwen(),
			Relation:     threadpanel.CollabRelationChildSession,
			Subscription: subFor("collab-wt-search", threadpanel.CollabSubscriptionUnwatched),
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Origin:       threadpanel.CollabOriginFork,
			Runtime:      status.RuntimeAgent,
			Tone:         status.SessionRunning,
			StartedAt:    now.Add(-11 * time.Minute),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-wt-hover",
			ParentID:     currentID,
			Title:        wbText(locale, "YAML 头部属性浮卡定位与视口边缘自动翻转回归", "YAML frontmatter hover card flip and edge clamping"),
			ProviderIcon: brands.OpenAI(),
			Relation:     threadpanel.CollabRelationChildSession,
			Subscription: subFor("collab-wt-hover", threadpanel.CollabSubscriptionSubscribed),
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Origin:       threadpanel.CollabOriginCrossModelFork,
			Runtime:      status.RuntimeCLI,
			Tone:         status.SessionIdle,
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-sub-focus",
			ParentID:     currentID,
			Title:        wbText(locale, "焦点回归", "Focus check"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionRunning,
			Summary:      wbText(locale, "快速抽查 Tab 与 Shift+Tab 顺序。", "Spot-checking Tab and Shift+Tab focus flow."),
			StartedAt:    now.Add(-42 * time.Second),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-sub-keyboard",
			ParentID:     currentID,
			Title:        wbText(locale, "检查键盘与焦点顺序", "Check keyboard & focus order"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionWaiting,
			Summary:      wbText(locale, "等待确认抽屉 Escape 焦点回收方案。", "Waiting to confirm drawer Escape focus return."),
			StartedAt:    now.Add(-2 * time.Minute),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-sub-contrast",
			ParentID:     currentID,
			Title:        wbText(locale, "全量三主题对比度与滚动条裁剪边界抽查", "Audit three-theme contrast and scrollbar clipping bounds"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionRunning,
			Summary:      wbText(locale, "核对浅色、深色与纯黑模式下的文字与微徽章对比度。", "Checking text and micro-badge contrast across light, dark, and OLED."),
			StartedAt:    now.Add(-7 * time.Minute),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-sub-vet",
			ParentID:     currentID,
			Title:        "vet",
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionIdle,
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-sub-wasm",
			ParentID:     currentID,
			Title:        wbText(locale, "Wasm 体积检查", "Wasm size check"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionRunning,
			StartedAt:    now.Add(-3 * time.Minute),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-sub-rtl",
			ParentID:     currentID,
			Title:        wbText(locale, "RTL 镜像布局与边框方向核验", "RTL mirrored layout & border edge check"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionIdle,
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-sub-doc",
			ParentID:     currentID,
			Title:        wbText(locale, "文档示例编译", "Doc example build"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionRunning,
			StartedAt:    now.Add(-55 * time.Second),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-sub-leak",
			ParentID:     currentID,
			Title:        wbText(locale, "依赖边界与公开导出符号扫描", "Dependency boundary & public export scan"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionIdle,
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-sub-a11y",
			ParentID:     currentID,
			Title:        "a11y",
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionRunning,
			StartedAt:    now.Add(-90 * time.Second),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-sub-fmt",
			ParentID:     currentID,
			Title:        "fmt",
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionIdle,
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-sub-hover",
			ParentID:     currentID,
			Title:        wbText(locale, "悬停动作区显隐与防抖时长抽查", "Hover action reveal & debounce spot-check"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionRunning,
			StartedAt:    now.Add(-4 * time.Minute),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-sub-drag",
			ParentID:     currentID,
			Title:        wbText(locale, "分割线拖拽回弹", "Splitter drag clamp"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionIdle,
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-sub-tooltip",
			ParentID:     currentID,
			Title:        wbText(locale, "截断标题 Tooltip 完整文案核对", "Truncated title tooltip fidelity check"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionIdle,
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-sub-scroll",
			ParentID:     currentID,
			Title:        wbText(locale, "滚动条自动隐藏与纯黑对比度采样", "Scrollbar auto-hide and OLED contrast sample"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionWaiting,
			StartedAt:    now.Add(-6 * time.Minute),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-sub-memory",
			ParentID:     currentID,
			Title:        wbText(locale, "资源释放检查", "Close lifecycle check"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionRunning,
			StartedAt:    now.Add(-3 * time.Minute),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-sub-focus-trap",
			ParentID:     currentID,
			Title:        wbText(locale, "对话框关闭后焦点归位与读屏播报回归", "Dialog focus return and screen-reader announcement check"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionIdle,
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-sub-i18n",
			ParentID:     currentID,
			Title:        wbText(locale, "中英切换", "Locale switch"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionIdle,
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-sub-snapshot",
			ParentID:     currentID,
			Title:        wbText(locale, "原生展厅三主题像素基线回归抽样", "Native gallery three-theme pixel baseline sample"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionRunning,
			StartedAt:    now.Add(-8 * time.Minute),
			CanStop:      true,
		}),
		threadpanel.CollabMember{
			ID:           "collab-done-visual",
			ParentID:     currentID,
			Title:        wbText(locale, "检查审阅标记的视觉状态", "Check review marker visual states"),
			Relation:     threadpanel.CollabRelationSubagent,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionIdle,
			Summary:      wbText(locale, "浅色、深色与纯黑三主题的标记对比度全部通过。", "Marker contrast verified across Light, Dark, and OLED."),
			StartedAt:    now.Add(-15*time.Minute - 20*time.Second),
			FinishedAt:   now.Add(-14 * time.Minute),
			Duration:     time.Minute + 20*time.Second,
			Completed:    true,
			UpdatedAt:    now.Add(-14 * time.Minute),
		},
		threadpanel.CollabMember{
			ID:           "collab-done-state",
			ParentID:     currentID,
			Title:        wbText(locale, "审查状态保存边界", "Review state ownership"),
			ProviderIcon: brands.Qwen(),
			Relation:     threadpanel.CollabRelationChildSession,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Runtime:      status.RuntimeExec,
			Tone:         status.SessionIdle,
			Summary:      wbText(locale, "无头静态边界扫描完成，零越界状态引用。", "Headless boundary scan finished with zero state leaks."),
			StartedAt:    now.Add(-27 * time.Minute),
			FinishedAt:   now.Add(-25 * time.Minute),
			Duration:     2 * time.Minute,
			Completed:    true,
			UpdatedAt:    now.Add(-25 * time.Minute),
		},
		threadpanel.CollabMember{
			ID:           "collab-done-i18n",
			ParentID:     currentID,
			Title:        wbText(locale, "i18n 校验", "i18n check"),
			Relation:     threadpanel.CollabRelationSubagent,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionIdle,
			Summary:      wbText(locale, "中英文词条键与占位符完全对齐。", "All bilingual locale keys and placeholders match."),
			StartedAt:    now.Add(-38*time.Minute - 45*time.Second),
			FinishedAt:   now.Add(-38 * time.Minute),
			Duration:     45 * time.Second,
			Completed:    true,
			UpdatedAt:    now.Add(-38 * time.Minute),
		},
		threadpanel.CollabMember{
			ID:           "collab-done-split",
			ParentID:     currentID,
			Title:        wbText(locale, "分割线拖拽最小宽度钳制验证", "Splitter min-width clamp check"),
			ProviderIcon: brands.OpenAI(),
			Relation:     threadpanel.CollabRelationChildSession,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Runtime:      status.RuntimeAgent,
			Tone:         status.SessionIdle,
			StartedAt:    now.Add(-55 * time.Minute),
			FinishedAt:   now.Add(-52 * time.Minute),
			Duration:     3 * time.Minute,
			Completed:    true,
			UpdatedAt:    now.Add(-52 * time.Minute),
		},
		threadpanel.CollabMember{
			ID:           "collab-done-fmt",
			ParentID:     currentID,
			Title:        "gofmt",
			Relation:     threadpanel.CollabRelationSubagent,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionIdle,
			StartedAt:    now.Add(-64*time.Minute - 12*time.Second),
			FinishedAt:   now.Add(-64 * time.Minute),
			Duration:     12 * time.Second,
			Completed:    true,
			UpdatedAt:    now.Add(-64 * time.Minute),
		},
		threadpanel.CollabMember{
			ID:           "collab-done-tree",
			ParentID:     currentID,
			Title:        wbText(locale, "窄窗目录树整面切换验证", "Narrow tree full-pane swap check"),
			ProviderIcon: brands.Claude(),
			Relation:     threadpanel.CollabRelationChildSession,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Runtime:      status.RuntimeAgent,
			Tone:         status.SessionIdle,
			StartedAt:    now.Add(-82 * time.Minute),
			FinishedAt:   now.Add(-78 * time.Minute),
			Duration:     4 * time.Minute,
			Completed:    true,
			UpdatedAt:    now.Add(-78 * time.Minute),
		},
		threadpanel.CollabMember{
			ID:           "collab-done-tabs",
			ParentID:     currentID,
			Title:        wbText(locale, "多标签溢出下拉菜单检查", "Multi-tab overflow dropdown check"),
			Relation:     threadpanel.CollabRelationSubagent,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionIdle,
			StartedAt:    now.Add(-93*time.Minute - 15*time.Second),
			FinishedAt:   now.Add(-92 * time.Minute),
			Duration:     time.Minute + 15*time.Second,
			Completed:    true,
			UpdatedAt:    now.Add(-92 * time.Minute),
		},
		threadpanel.CollabMember{
			ID:           "collab-done-docs",
			ParentID:     currentID,
			Title:        wbText(locale, "文档与 Skill 指南同步", "Docs & Skill guide sync"),
			ProviderIcon: brands.Gemini(),
			Relation:     threadpanel.CollabRelationChildSession,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Runtime:      status.RuntimeAgent,
			Tone:         status.SessionIdle,
			StartedAt:    now.Add(-118 * time.Minute),
			FinishedAt:   now.Add(-115 * time.Minute),
			Duration:     3 * time.Minute,
			Completed:    true,
			UpdatedAt:    now.Add(-115 * time.Minute),
		},
	)

	return threadpanel.CollaborationData{
		Members:   members,
		CurrentID: currentID,
		Now:       now,
	}
}

func (s *State) renderC1Body(c *ui.Context, locale string, effectiveW float32, reduced bool) {
	s.c1.init()
	switch s.c1Panel {
	case c1PanelCollaboration:
		c.Key("wb-c1-collab-panel")
		threadpanel.CollaborationPanel(c, &s.c1.collab, s.collaborationData(locale), threadpanel.CollaborationOptions{
			Prefs:         &s.c1.collabPrefs,
			OnPrefsChange: func(next threadpanel.CollaborationPrefs) { s.c1.collabPrefs = next },
			FitViewport:   true,
			ReduceMotion:  reduced,
			OnOpen: func(id string) {
				s.openCollabMemberInB1Tab(locale, id)
			},
			OnOpenInTab: func(id string) {
				s.openCollabMemberInB1Tab(locale, id)
			},
			OnToggleSubscription: func(id string, subscribed bool) {
				if s.c1.collabSubs == nil {
					s.c1.collabSubs = make(map[string]threadpanel.CollabSubscription)
				}
				if subscribed {
					s.c1.collabSubs[id] = threadpanel.CollabSubscriptionSubscribed
				} else {
					s.c1.collabSubs[id] = threadpanel.CollabSubscriptionUnwatched
				}
			},
			OnStop: func(id string) {
				if s.c1.collabStopped == nil {
					s.c1.collabStopped = make(map[string]bool)
				}
				s.c1.collabStopped[id] = true
			},
		})
	case c1PanelGit:
		c.Key("wb-c1-git-panel")
		threadpanel.GitPanel(c, &s.c1.git, s.c1.gitData(locale), threadpanel.GitOptions{
			Width:        effectiveW,
			FitViewport:  true,
			ReduceMotion: reduced,
			OnSelectBase: func(ref string) {
				s.c1.baseBranch = ref
				s.c1.overview.Base = ref
			},
			OnPrimaryAction: func(actionID, message string) {
				switch actionID {
				case "commit":
					s.c1.commitChanges(locale, message)
				case "push":
					s.c1.gitAhead = 0
					s.c1.gitSyncNote = ""
				case "pull":
					s.c1.gitBehind = 0
					s.c1.gitSyncNote = ""
				}
			},
			OnGenerateCommitMessage: func() {
				s.c1.git.CommitMessage = wbText(locale,
					"完善按版本绑定的审阅标记与面板状态",
					"Refine revision-bound review markers and panel state")
			},
			OnToggleCommitFile: func(path string, included bool) {
				s.c1.setFileStaged(path, included)
			},
			OnMenuAction: func(actionID string) {
				switch actionID {
				case "fetch", "pull":
					s.c1.gitBehind = 0
					s.c1.gitSyncNote = ""
				case "push":
					s.c1.gitAhead = 0
					s.c1.gitSyncNote = ""
				case "stash", "discard":
					s.c1.changeFiles = nil
					s.c1.changes.SelectedPath = ""
				}
			},
			OnSelectCommit: func(sha string) {
				s.c1.selectedCommitSHA = sha
			},
			OnOpenChanges: func() {
				s.c1.changesScope = threadpanel.ChangeScopeUncommitted
				s.c1Panel = c1PanelChanges
			},
			OnOpenCommitFile: func(sha, path string) {
				s.c1.selectedCommitSHA = sha
				s.c1.changesScope = threadpanel.ChangeScopeCommit
				s.c1.changes.SelectedPath = path
				s.c1.changes.SetExpanded(path, true)
				s.c1Panel = c1PanelChanges
			},
			OnOpenCommitDiff: func(sha string) {
				s.c1.selectedCommitSHA = sha
				s.c1.changesScope = threadpanel.ChangeScopeCommit
				s.c1Panel = c1PanelChanges
			},
		})
	case c1PanelChanges:
		ui.Column(c.Key("wb-c1-changes-wrap")).Fill().MinWidth(0).MinHeight(0).Children(func() {
			c.Key("wb-c1-changes-panel")
			threadpanel.ChangesPanel(c, &s.c1.changes, s.c1.changesData(locale), threadpanel.ChangesOptions{
				Prefs:         &s.c1.changesPrefs,
				OnPrefsChange: func(next threadpanel.ChangesPrefs) { s.c1.changesPrefs = next },
				Width:         effectiveW,
				ReduceMotion:  reduced,
				OnScopeChange: func(scope threadpanel.ChangeScope) {
					s.c1.changesScope = scope
				},
				OnStageFile: func(path string) {
					s.c1.setFileStaged(path, true)
				},
				OnUnstageFile: func(path string) {
					s.c1.setFileStaged(path, false)
				},
				OnRevertFile: func(path string) {
					s.c1.pendingDiscardPath = path
					s.c1.discardDialogOpen = true
				},
				OnOpenFileInTab: func(path string) {
					s.openDiffInB1Tab(locale, path)
				},
				OnAttachToChat: func(ref threadpanel.ChangeSelectionRef) {
					if ref.StartLine > 0 {
						s.c1.changesFeedback = wbText(locale,
							fmt.Sprintf("已引用 %s:L%d–L%d", ref.Path, ref.StartLine, ref.EndLine),
							fmt.Sprintf("Attached %s:L%d–L%d", ref.Path, ref.StartLine, ref.EndLine))
					} else {
						s.c1.changesFeedback = wbText(locale,
							fmt.Sprintf("已引用 %s", ref.Path),
							fmt.Sprintf("Attached %s", ref.Path))
					}
				},
				OnAddNote: func(note threadpanel.ChangeReviewNote) {
					s.c1.changeNoteSeq++
					if note.ID == "" {
						note.ID = fmt.Sprintf("wb-note-%d", s.c1.changeNoteSeq)
					}
					s.c1.changeNotes = append(s.c1.changeNotes, note)
				},
				OnSendNoteNow: func(note threadpanel.ChangeReviewNote) {
					s.c1.changesFeedback = wbText(locale,
						fmt.Sprintf("已发送批注 %s:%d", note.Path, note.Line),
						fmt.Sprintf("Sent note %s:%d", note.Path, note.Line))
				},
				OnDeleteNote: func(id string) {
					kept := s.c1.changeNotes[:0]
					for _, n := range s.c1.changeNotes {
						if n.ID != id {
							kept = append(kept, n)
						}
					}
					s.c1.changeNotes = kept
				},
				OnSendNotes: func(notes []threadpanel.ChangeReviewNote) {
					s.c1.changesFeedback = wbText(locale,
						fmt.Sprintf("已发回 %d 条批注", len(notes)),
						fmt.Sprintf("Sent %d review notes", len(notes)))
					s.c1.changeNotes = nil
				},
			}).Grow(1).MinHeight(0)
			if s.c1.changesFeedback != "" {
				c.Key("wb-c1-changes-feedback")
				threadpanel.PanelFeedbackBar(c, s.c1.changesFeedback, threadpanel.PanelFeedbackBarOptions{
					DismissLabel: wbText(locale, "关闭提示", "Dismiss"),
					ReduceMotion: reduced,
					OnDismiss: func() {
						s.c1.changesFeedback = ""
					},
				})
			}
			surface.AlertDialog(c.Key("wb-c1-discard-dialog"), &s.c1.discardDialogOpen, surface.DialogOptions{
				Title: wbText(locale, "放弃文件改动？", "Discard file changes?"),
				Description: wbText(locale,
					fmt.Sprintf("将还原 %s 中的未提交修改，此操作无法撤销。", s.c1.pendingDiscardPath),
					fmt.Sprintf("Uncommitted changes in %s will be discarded. This cannot be undone.", s.c1.pendingDiscardPath)),
				Icon: icons.Trash2(),
			}, nil, func() {
				button.Button(c.Key("cancel-discard"), wbText(locale, "取消", "Cancel"), button.Options{
					Style: button.Style{
						Variant:      button.Neutral,
						Size:         button.Small,
						ReduceMotion: reduced,
					},
				}).AutoFocus().OnClick(func() {
					s.c1.discardDialogOpen = false
					s.c1.pendingDiscardPath = ""
				})
				button.Button(c.Key("confirm-discard"), wbText(locale, "放弃改动", "Discard changes"), button.Options{
					Style: button.Style{
						Variant:      button.Danger,
						Size:         button.Small,
						ReduceMotion: reduced,
					},
				}).OnClick(func() {
					target := s.c1.pendingDiscardPath
					s.c1.discardDialogOpen = false
					s.c1.pendingDiscardPath = ""
					if target != "" {
						s.c1.discardFile(target)
					}
				})
			}, &s.c1.discardDialogScroll)
		})
	case c1PanelFiles:
		ui.Column(c.Key("wb-c1-files-wrap")).Fill().MinWidth(0).MinHeight(0).Children(func() {
			c.Key("wb-c1-files-panel")
			threadpanel.FilesPanel(c, &s.c1.filesPanel, s.c1.filesData(c, locale), threadpanel.FilesOptions{
				Prefs:           &s.c1.filesPrefs,
				OnPrefsChange:   func(next threadpanel.FilesPrefs) { s.c1.filesPrefs = next },
				Width:           effectiveW,
				ReduceMotion:    reduced,
				RevealHighlight: s.nav.prefs.RevealHighlight(),
				RevealSeq:       s.c1.filesRevealSeq,
				OnSelectFile: func(filePath string) {
					s.c1.openFile(filePath)
				},
				OnCloseFile: func(filePath string) {
					s.c1.closeFile(filePath)
				},
				OnCloseFiles: func(paths []string) {
					s.c1.closeFiles(paths)
				},
				OnCopyPath: func(value string) {
					s.c1.filesFeedback = wbText(locale,
						fmt.Sprintf("已复制 %s", value),
						fmt.Sprintf("Copied %s", value))
				},
				OnOpenInTab: func(filePath string) {
					s.openFileInB1Tab(locale, filePath)
				},
				OnSave: func(filePath, content string) {
					s.c1.saveFile(filePath, content)
					s.c1.filesFeedback = wbText(locale,
						fmt.Sprintf("已保存 %s", filePath),
						fmt.Sprintf("Saved %s", filePath))
				},
			}).Grow(1).MinHeight(0)
			if s.c1.filesFeedback != "" {
				c.Key("wb-c1-files-feedback")
				threadpanel.PanelFeedbackBar(c, s.c1.filesFeedback, threadpanel.PanelFeedbackBarOptions{
					DismissLabel: wbText(locale, "关闭提示", "Dismiss"),
					ReduceMotion: reduced,
					OnDismiss: func() {
						s.c1.filesFeedback = ""
					},
				})
			}
		})
	default:
		s.c1.overview.Base = s.c1.baseBranch
		c.Key("wb-c1-overview-panel")
		threadpanel.Overview(c, &s.c1.overview, s.c1.overviewData(locale), threadpanel.OverviewOptions{
			FitViewport:  true,
			ReduceMotion: reduced,
			OnBaseChange: func(ref string) {
				s.c1.baseBranch = ref
			},
			OnOpenCollaboration: func() {
				s.c1Panel = c1PanelCollaboration
			},
			OnOpenGit: func() {
				s.c1Panel = c1PanelGit
			},
			OnOpenChanges: func() {
				s.c1Panel = c1PanelChanges
			},
		})
	}
}
