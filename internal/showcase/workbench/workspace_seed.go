package workbench

import (
	"slices"
	"sort"
	"sync"
	"time"

	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func sampleWorkspaceTime() time.Time {
	return time.Date(2026, 11, 14, 18, 0, 0, 0, time.FixedZone("UTC+8", 8*60*60))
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

// A single catalog supplies file completion, editable documents and the initial
// changes of the two worktrees with pending work. Templates are copied on use.
var sampleDocuments = [...]struct {
	file   wbFileRecord
	before string
	staged bool
}{
	{file: wbFileRecord{
		path:      "README.md",
		language:  "markdown",
		sizeLabel: "1.8 KB",
		content:   "# Atlas Workspace\n\nDesktop review workspace combining scoped tabs with live inspector panels.\n\n## Highlights\n\n- **Files**: edit Markdown and source code inline beside a collapsible directory tree.\n- **Changes**: review staged and unstaged diffs with revision-bound viewed markers.\n- **Git**: inspect branch status, commit history, and working tree actions.\n\n```go\nfunc MarkViewed(path, rev string) bool {\n\treturn path != \"\" && rev != \"\"\n}\n```\n",
	}},
	{
		file: wbFileRecord{
			path: "internal/review/view.go", language: "go", sizeLabel: "0.4 KB",
			content: "package review\n\n// MarkViewed binds viewed status to the file's content revision.\nfunc MarkViewed(path, rev string) bool {\n\tif path == \"\" || rev == \"\" {\n\t\treturn false\n\t}\n\treturn store.SetRevision(path, rev)\n}\n",
		},
		before: "package review\n\nfunc MarkViewed(path string) bool {\n\tif path == \"\" {\n\t\treturn false\n\t}\n\treturn store.Set(path, true)\n}\n",
		staged: true,
	},
	{
		file: wbFileRecord{
			path: "internal/review/state/store.go", language: "go", sizeLabel: "0.5 KB",
			content: "package state\n\ntype Store struct {\n\tviewed map[string]string\n}\n\n// IsViewed returns true only while the recorded revision still matches.\nfunc (s *Store) IsViewed(path, rev string) bool {\n\tif rev == \"\" {\n\t\treturn false\n\t}\n\treturn s.viewed[path] == rev\n}\n",
		},
		before: "package state\n\ntype Store struct {\n\tviewed map[string]bool\n}\n\nfunc (s *Store) IsViewed(path string) bool {\n\treturn s.viewed[path]\n}\n",
	},
	{
		file: wbFileRecord{
			path: "internal/review/tests/keyboard_test.go", language: "go", sizeLabel: "0.3 KB",
			content: "package review_test\n\nimport \"testing\"\n\nfunc TestFocusOrder(t *testing.T) {\n\tstate := newFixture()\n\tstate.ToggleViewed(\"internal/review/view.go\", \"rev-1\")\n\tif !state.TreeFocused() {\n\t\tt.Fatal(\"tree lost focus after toggle\")\n\t}\n}\n",
		},
		before: "package review_test\n\nimport \"testing\"\n\nfunc TestFocusOrder(t *testing.T) {}\n",
	},
	{
		file: wbFileRecord{
			path: "docs/review.md", language: "markdown", sizeLabel: "0.6 KB",
			content: "# Review Workflow\n\nViewed markers bind to each file's revision token.\nWhen the working tree updates a file, its marker resets automatically.\n",
		},
		before: "# Review Workflow\n\nViewed markers stay checked across edits.\n",
	},
	{file: wbFileRecord{
		path:          "assets/diagram.svg",
		kind:          threadpanel.FileKindImage,
		language:      "xml",
		sizeLabel:     "0.9 KB",
		imageCaption:  "Three-pane desktop workbench flow",
		imageMetadata: "320 × 160 · SVG",
		content:       sampleDiagramSVG,
	}},
	{file: wbFileRecord{
		path:      "preview/summary.html",
		kind:      threadpanel.FileKindHTML,
		language:  "html",
		sizeLabel: "0.5 KB",
		content:   sampleSummaryHTML,
	}},
	{file: wbFileRecord{
		path:      "assets/snapshot.bin",
		kind:      threadpanel.FileKindBinary,
		sizeLabel: "2.4 MB",
		binary:    true,
		readOnly:  true,
	}},
}

// Compute the static line counts once. Each worktree gets its own mutable
// slice so staging, replacing or discarding a change cannot edit a template.
var initialSampleChanges = sync.OnceValue(func() []threadpanel.ChangeFile {
	var changes []threadpanel.ChangeFile
	for _, doc := range sampleDocuments {
		if doc.before != "" {
			rec := doc.file
			rec.revision = 1
			changes = append(changes, rec.changeFrom(doc.before, doc.staged))
		}
	}
	return changes
})

func sampleChanges() []threadpanel.ChangeFile {
	return slices.Clone(initialSampleChanges())
}

// The launcher can offer paths without opening an editor or selecting a checkout.
func sampleFilePaths() []string {
	paths := make([]string, len(sampleDocuments))
	for i := range sampleDocuments {
		paths[i] = sampleDocuments[i].file.path
	}
	sort.Strings(paths)
	return paths
}

// Copy the catalog into checkout-owned records. Only Git worktrees have a
// selected commit and only their actual changes supply review markers.
func (p *c1PanelsState) loadSampleWorkspace() {
	p.now = sampleWorkspaceTime()
	p.artifacts.SelectedID = "specification"
	p.files = make(map[string]*wbFileRecord, len(sampleDocuments))
	for _, doc := range sampleDocuments {
		rec := doc.file
		rec.revision = 1
		p.files[rec.path] = &rec
	}
	p.openFiles = []string{"README.md"}
	p.activeFilePath = p.openFiles[0]
	p.rebuildFilesTree()
	if p.worktree != nil {
		p.selectHead()
		if len(p.worktree.changes) != 0 {
			p.changes.SelectedPath = p.worktree.changes[0].Path
		}
	}
}
