package workbench

import (
	"fmt"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/x/threadpanel"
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
	if !stringSliceContains(p.openFiles, filePath) {
		p.openFiles = append(p.openFiles, filePath)
	}
	p.activeFilePath = filePath
	p.filesChanged()
	return true
}

func (p *c1PanelsState) closeFile(filePath string) {
	idx := stringSliceIndex(p.openFiles, filePath)
	if idx < 0 {
		if p.activeFilePath == filePath {
			p.activeFilePath = ""
			p.filesChanged()
		}
		return
	}
	copy(p.openFiles[idx:], p.openFiles[idx+1:])
	p.openFiles[len(p.openFiles)-1] = ""
	p.openFiles = p.openFiles[:len(p.openFiles)-1]
	if p.activeFilePath != filePath {
		p.filesChanged()
		return
	}
	if len(p.openFiles) == 0 {
		p.activeFilePath = ""
		p.filesChanged()
		return
	}
	if idx >= len(p.openFiles) {
		idx = len(p.openFiles) - 1
	}
	p.activeFilePath = p.openFiles[idx]
	p.filesChanged()
}

func (p *c1PanelsState) closeFiles(paths []string) {
	if len(paths) == 0 {
		return
	}
	drop := make(map[string]bool, len(paths))
	for _, fp := range paths {
		drop[fp] = true
	}
	activeIdx := stringSliceIndex(p.openFiles, p.activeFilePath)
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
		p.filesChanged()
		return
	}
	if len(kept) == 0 {
		p.activeFilePath = ""
		p.filesChanged()
		return
	}
	if nextIdx < 0 || nextIdx >= len(kept) {
		nextIdx = len(kept) - 1
	}
	p.activeFilePath = kept[nextIdx]
	p.filesChanged()
}

func (p *c1PanelsState) filePaths() []string {
	if len(p.sortedFilePaths) == len(p.files) && p.sortedFilePaths != nil {
		return p.sortedFilePaths
	}
	paths := make([]string, 0, len(p.files))
	for fp := range p.files {
		paths = append(paths, fp)
	}
	sort.Strings(paths)
	p.sortedFilePaths = paths
	return paths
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
	treeChanged := !rec.modified
	rec.content = content
	rec.revision++
	rec.modified = true
	if strings.HasSuffix(strings.ToLower(rec.path), ".svg") {
		if parsed, err := ui.ParseSVG([]byte(content)); err == nil && parsed != nil {
			rec.image = parsed
		}
	}
	if treeChanged {
		p.rebuildFilesTree()
	}
	if treeChanged || p.activeFilePath == filePath {
		p.filesChanged()
		p.filesPanel.Refresh()
	}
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
			captured := *rec
			d.RenderPreview = func() {
				p.renderSampleHTMLPreview(locale, &captured)
			}
		}
		doc = d
	}
	return threadpanel.FilesData{
		Tree:      p.filesTree,
		RootPath:  p.location.directory,
		OpenFiles: append([]string(nil), p.openFiles...),
		Document:  doc,
	}
}
