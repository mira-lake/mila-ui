package workbench

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

type c1Panel uint8

const (
	c1PanelThreadInfo c1Panel = iota
	c1PanelCollaboration
	c1PanelGit
	c1PanelChanges
	c1PanelArtifacts
	c1PanelFiles
)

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
	activeFilePath      string
	filesTree           []*filetree.FileNode
	filesFeedback       string
	collabStopped       map[string]bool
	collabSubs          map[string]threadpanel.CollabSubscription
	overview            threadpanel.OverviewState
	collab              threadpanel.CollaborationState
	git                 threadpanel.GitState
	changes             threadpanel.ChangesState
	artifacts           threadpanel.ArtifactsState
	filesPanel          threadpanel.FilesState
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
			content:   "# Atlas Workspace\n\nDesktop review workspace combining scoped tabs with live inspector panels.\n\n## Highlights\n\n- **Files**: edit Markdown and source code inline beside a collapsible directory tree.\n- **Changes**: review staged and unstaged diffs with revision-bound viewed markers.\n- **Artifacts**: inspect versioned reports and promote them into the main workspace tab bar.\n\n```go\nfunc MarkViewed(path, rev string) bool {\n\treturn path != \"\" && rev != \"\"\n}\n```\n",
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
	p.activeFilePath = "README.md"
	p.rebuildFilesTree()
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

func (p *c1PanelsState) filesData(locale string) threadpanel.FilesData {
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
			d.RenderPreview = func(c *ui.Context) {
				p.renderSampleHTMLPreview(c, locale, captured)
			}
		}
		doc = d
	}
	return threadpanel.FilesData{
		Tree:     p.filesTree,
		RootPath: "/workspace/atlas",
		Document: doc,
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
		Machine:      "Dev-01",
		Directory:    "/workspace/atlas/worktrees/review-markers",
		RootPath:     "/workspace/atlas",
		Branch:       "feature/review-markers",
		BaseOptions:  []threadpanel.OverviewSelectOption{{ID: "main", Label: "main"}, {ID: "origin/main", Label: "origin/main"}},
		BaseRevision: "a71c9e2",
		Ahead:        len(commits),
		Behind:       2,
		Collaborators: []threadpanel.OverviewCollaborator{
			{ID: "revision", Title: wbText(locale, "审查已读状态的版本归属", "Review revision ownership of read markers"), Tone: status.SessionAgents, DefaultOpen: true},
			{ID: "visual", ParentID: "revision", Title: wbText(locale, "检查审阅标记的视觉状态", "Check review marker states"), Tone: status.SessionIdle},
			{ID: "keyboard", ParentID: "revision", Title: wbText(locale, "检查键盘与焦点顺序", "Check keyboard controls and focus order"), Tone: status.SessionAgents},
			{ID: "regression", ParentID: "keyboard", Title: wbText(locale, "验证焦点与键盘快捷键", "Validate focus and keyboard shortcuts"), Tone: status.SessionRunning},
			{ID: "architecture", Title: wbText(locale, "审查状态保存边界", "Review state ownership"), Tone: status.SessionWaiting},
			{ID: "terminology", Title: wbText(locale, "统一审阅标记术语", "Align review terminology"), Tone: status.SessionIdle},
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
		Artifacts: p.artifactsData(locale).Items,
		Now:       p.now,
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
			Files:        p.commitChangeFiles(locale, sha),
			AllowStaging: false,
		}
	}
	return threadpanel.ChangesData{
		Scope:        p.changesScope,
		BaseLabel:    p.baseBranch,
		HeadLabel:    wbText(locale, "Worktree", "worktree"),
		Files:        p.changeFiles,
		AllowStaging: p.changesScope == threadpanel.ChangeScopeUncommitted,
		Notes:        p.changeNotes,
	}
}

func (s *State) c1EffectiveWidth(totalW float32) float32 {
	navUsed := float32(0)
	if !s.navClosed {
		navUsed = s.navWidth
	}
	avail := max(shellToolMinWidth, totalW-shellRailWidth-navUsed-shellConversationMin)
	return min(s.toolWidth, avail)
}

func (s *State) collaborationData(locale string) threadpanel.CollaborationData {
	s.c1.init()
	ctx := s.resolveActiveB1Scope()
	now := s.c1.now

	currentID := ctx.sessionID
	currentTitle := wbText(locale, "当前工作区会话", "Current workspace session")
	currentRuntime := status.RuntimeAgent
	currentTone := status.SessionRunning
	for _, sess := range ctx.sessions {
		if sess.ID == currentID {
			currentTitle = sess.Title
			if sess.Runtime != "" {
				currentRuntime = sess.Runtime
			}
			if sess.Status.Tone != "" {
				currentTone = sess.Status.Tone
			}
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
			m.Unread = false
			m.CanStop = false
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
			Relation:     threadpanel.CollabRelationParent,
			Subscription: subFor("collab-parent", threadpanel.CollabSubscriptionUnwatched),
			Runtime:      status.RuntimeAgent,
			Tone:         status.SessionIdle,
		},
		{
			ID:        currentID,
			ParentID:  "collab-parent",
			Title:     currentTitle,
			Relation:  threadpanel.CollabRelationCurrent,
			Runtime:   currentRuntime,
			Tone:      currentTone,
			StartedAt: now.Add(-18 * time.Minute),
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
			Relation:     threadpanel.CollabRelationSibling,
			Subscription: subFor(sess.ID, threadpanel.CollabSubscriptionUnwatched),
			Runtime:      sess.Runtime,
			Tone:         sess.Status.Tone,
			Unread:       sess.Status.Unread,
		})
		addedSibling = true
	}
	if !addedSibling {
		for _, peer := range s.sameScopeSiblingSessions(ctx) {
			members = append(members, threadpanel.CollabMember{
				ID:           peer.ID,
				ParentID:     "collab-parent",
				Title:        peer.Title,
				Relation:     threadpanel.CollabRelationSibling,
				Subscription: subFor(peer.ID, threadpanel.CollabSubscriptionUnwatched),
				Runtime:      peer.Runtime,
				Tone:         peer.Status.Tone,
				Unread:       peer.Status.Unread,
			})
		}
	}

	members = append(members,
		applyStop(threadpanel.CollabMember{
			ID:           "collab-wt-files",
			ParentID:     currentID,
			Title:        "files-and-tabs",
			Relation:     threadpanel.CollabRelationChildSession,
			Subscription: subFor("collab-wt-files", threadpanel.CollabSubscriptionSubscribed),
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
			Runtime:      status.RuntimeExec,
			Tone:         status.SessionRunning,
			Summary:      wbText(locale, "核对 Revision 绑定与缓冲重载边界。", "Checking revision binding and buffer reload edges."),
			StartedAt:    now.Add(-4 * time.Minute),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-fork-terms",
			ParentID:     currentID,
			Title:        wbText(locale, "统一审阅标记术语", "Align review terminology"),
			Relation:     threadpanel.CollabRelationChildSession,
			Subscription: subFor("collab-fork-terms", threadpanel.CollabSubscriptionUnwatched),
			Origin:       threadpanel.CollabOriginFork,
			Runtime:      status.RuntimeAgent,
			Tone:         status.SessionIdle,
			Summary:      wbText(locale, "同模型 Fork 且当前未订阅，不展开下级。", "Same-model fork currently unwatched; descendants stay hidden."),
			CanStop:      true,
		}),
		threadpanel.CollabMember{
			ID:       "collab-fork-leaf",
			ParentID: "collab-fork-terms",
			Title:    wbText(locale, "未订阅子节点", "Unwatched child"),
			Relation: threadpanel.CollabRelationSubagent,
			Runtime:  status.RuntimeExec,
			Tone:     status.SessionError,
		},
		applyStop(threadpanel.CollabMember{
			ID:           "collab-cross-bench",
			ParentID:     currentID,
			Title:        wbText(locale, "跨模型回归复核", "Cross-model regression relay"),
			Relation:     threadpanel.CollabRelationChildSession,
			Subscription: subFor("collab-cross-bench", threadpanel.CollabSubscriptionUnwatched),
			Origin:       threadpanel.CollabOriginCrossModelFork,
			Runtime:      status.RuntimeCLI,
			Tone:         status.SessionRunning,
			Summary:      wbText(locale, "跨模型上下文接续且当前未订阅，保持单行显示。", "Cross-model context relay currently unwatched."),
			StartedAt:    now.Add(-8 * time.Minute),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "collab-sub-keyboard",
			ParentID:     currentID,
			Title:        wbText(locale, "检查键盘与焦点顺序", "Check keyboard & focus order"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			Runtime:      status.RuntimeExec,
			Tone:         status.SessionWaiting,
			Summary:      wbText(locale, "等待确认抽屉 Escape 焦点回收方案。", "Waiting to confirm drawer Escape focus return."),
			StartedAt:    now.Add(-2 * time.Minute),
			CanStop:      true,
		}),
		threadpanel.CollabMember{
			ID:        "collab-done-visual",
			ParentID:  currentID,
			Title:     wbText(locale, "检查审阅标记的视觉状态", "Check review marker visual states"),
			Relation:  threadpanel.CollabRelationSubagent,
			Runtime:   status.RuntimeExec,
			Tone:      status.SessionIdle,
			Completed: true,
			UpdatedAt: now.Add(-14 * time.Minute),
		},
		threadpanel.CollabMember{
			ID:        "collab-done-state",
			ParentID:  currentID,
			Title:     wbText(locale, "审查状态保存边界", "Review state ownership"),
			Relation:  threadpanel.CollabRelationSubagent,
			Runtime:   status.RuntimeCLI,
			Tone:      status.SessionIdle,
			Completed: true,
			UpdatedAt: now.Add(-25 * time.Minute),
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
			ReduceMotion: reduced,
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
		tok := theme.TokensOf(c)
		ui.Column(c.Key("wb-c1-changes-wrap")).Fill().MinWidth(0).MinHeight(0).Children(func() {
			c.Key("wb-c1-changes-panel")
			threadpanel.ChangesPanel(c, &s.c1.changes, s.c1.changesData(locale), threadpanel.ChangesOptions{
				Width:        effectiveW,
				ReduceMotion: reduced,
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
				ui.Row(c.Key("wb-c1-changes-feedback")).FillWidth().Height(26).Shrink(0).MinWidth(0).
					Padding(0, theme.SpaceTight).Gap(theme.SpaceMicro).AlignItems(ui.Center).
					Background(tok.Surface.Subtle).
					BorderWidth(theme.BorderWidthBase, 0, 0, 0).BorderColor(wbSeamColor(tok)).Children(func() {
					ui.Text(c, s.c1.changesFeedback).FontSize(tok.Typography.Caption).
						TextColor(tok.Text.Secondary).SingleLine().Ellipsis("…").Grow(1).MinWidth(0).Role(ui.RoleStatus)
					button.IconButton(c.Key("dismiss"), wbText(locale, "关闭提示", "Dismiss"), icons.X(), button.Style{
						Variant:      button.Quiet,
						Size:         button.Mini,
						ReduceMotion: reduced,
					}).OnClick(func() {
						s.c1.changesFeedback = ""
					})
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
	case c1PanelArtifacts:
		// Resolve collaborator IDs into localized display labels for ArtifactsPanel provenance.
		artData := s.c1.artifactsData(locale)
		collabTitles := map[string]string{
			"revision":   wbText(locale, "审查已读状态的版本归属", "Review revision ownership of read markers"),
			"visual":     wbText(locale, "检查审阅标记的视觉状态", "Check review marker states"),
			"keyboard":   wbText(locale, "检查键盘与焦点顺序", "Check keyboard controls and focus order"),
			"regression": wbText(locale, "验证焦点与键盘快捷键", "Validate focus and keyboard shortcuts"),
		}
		for i := range artData.Items {
			if title, ok := collabTitles[artData.Items[i].SourceAgent]; ok {
				artData.Items[i].SourceAgent = title
			}
		}
		c.Key("wb-c1-artifacts-panel")
		threadpanel.ArtifactsPanel(c, &s.c1.artifacts, artData, threadpanel.ArtifactsOptions{
			Width:        effectiveW,
			ReduceMotion: reduced,
			OnOpenInWorkspace: func(artifactID, filePath string) {
				s.openArtifactInB1Tab(locale, artifactID, filePath)
			},
		})
	case c1PanelFiles:
		c.Key("wb-c1-files-panel")
		threadpanel.FilesPanel(c, &s.c1.filesPanel, s.c1.filesData(locale), threadpanel.FilesOptions{
			Width:        effectiveW,
			ReduceMotion: reduced,
			OnSelectFile: func(filePath string) {
				if _, ok := s.c1.files[filePath]; ok {
					s.c1.activeFilePath = filePath
				}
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
			OnOpenArtifacts: func() {
				s.c1Panel = c1PanelArtifacts
			},
			OnOpenArtifact: func(id, ver string) {
				s.c1.artifacts.SelectedID = id
				if ver != "" {
					if s.c1.artifacts.SelectedVersions == nil {
						s.c1.artifacts.SelectedVersions = make(map[string]string)
					}
					s.c1.artifacts.SelectedVersions[id] = ver
				}
				s.c1.artifacts.DetailOpen = true
				s.c1Panel = c1PanelArtifacts
			},
		})
	}
}
