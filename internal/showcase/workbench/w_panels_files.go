package workbench

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

type wbFileRecord struct {
	path         string
	revision     int
	tabDrafts    int
	content      string
	language     string
	binarySize   string
	imageCaption string
	kind         threadpanel.FileKind
	image        *ui.SVG
	imageChecked bool
	binary       bool
	readOnly     bool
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

// Build a fresh snapshot from the same paths used by the editor. A marker
// belongs to the current worktree, never to a shared document template.
func (p *c1PanelsState) rebuildFilesTree() {
	modified := make(map[string]bool, len(p.changeFiles()))
	for _, change := range p.changeFiles() {
		modified[change.Path] = true
	}
	var root filetree.FileNode
	dirs := make(map[string]*filetree.FileNode)
	for _, path := range p.filePaths() {
		parent, rest := &root, path
		changed := modified[path]
		for {
			name, tail, directory := strings.Cut(rest, "/")
			if !directory {
				node := &filetree.FileNode{
					ID: path, Name: name, Path: path, ReadOnly: p.files[path].readOnly, ContainsChanges: changed,
				}
				if changed {
					node.Status = "M"
					node.StatusTone = filetree.FileTreeStatusWarning
				}
				parent.Children = append(parent.Children, node)
				break
			}
			prefix := name
			if parent != &root {
				prefix = parent.Path + "/" + name
			}
			dir := dirs[prefix]
			if dir == nil {
				dir = &filetree.FileNode{
					ID: prefix, Name: name, Path: prefix, Directory: true, Loaded: true, Expanded: true,
				}
				dirs[prefix] = dir
				parent.Children = append(parent.Children, dir)
			}
			dir.ContainsChanges = dir.ContainsChanges || changed
			parent, rest = dir, tail
		}
	}
	p.filesTree = root.Children
}

func (rec *wbFileRecord) setContent(content string) {
	rec.content = content
	rec.revision++
	rec.image, rec.imageChecked = nil, false
}

func (rec *wbFileRecord) changeRevision() string {
	return fmt.Sprintf("rev-%d", rec.revision)
}

func (p *c1PanelsState) saveFile(filePath, content string) {
	rec := p.files[filePath]
	if rec == nil || rec.readOnly {
		return
	}
	before := rec.content
	rec.setContent(content)
	active := p.activeFilePath == filePath
	track := p.worktree != nil && before != content
	if track && p.worktree.recordSave(rec, before) {
		p.syncWorkingFiles()
	} else {
		if active {
			p.filesChanged()
		}
		if track {
			p.publishWorkingChanges()
		}
	}
	if active {
		p.filesPanel.Refresh()
	}
}

// Keep the baseline and staging choice across saves. Return whether the
// changed-only file tree gained or lost a path.
func (m *worktreeMeta) recordSave(rec *wbFileRecord, before string) bool {
	files := m.changes
	i := slices.IndexFunc(files, func(f threadpanel.ChangeFile) bool { return f.Path == rec.path })
	if i < 0 {
		m.changes = append(files, rec.changeFrom(before, false))
		return true
	}
	if rec.content == files[i].OldText {
		m.changes = slices.Delete(files, i, i+1)
		return true
	}
	files[i] = rec.changeFrom(files[i].OldText, files[i].Staged)
	return false
}

func (rec *wbFileRecord) changeFrom(before string, staged bool) threadpanel.ChangeFile {
	// Stats normally tracks live editor buffers. These two only exist for
	// the duration of this snapshot and must never become view dependencies.
	return ui.Untrack(func() threadpanel.ChangeFile {
		diff := editor.DiffState{Old: editor.NewBuffer(before), New: editor.NewBuffer(rec.content)}
		added, deleted := diff.Stats()
		return threadpanel.ChangeFile{
			Path: rec.path, Revision: rec.changeRevision(),
			Language: rec.language, Staged: staged, IsTest: strings.HasSuffix(rec.path, "_test.go"),
			OldText: before, NewText: rec.content, Added: uint64(added), Deleted: uint64(deleted),
		}
	})
}

// The inspector and tabs share a saved document but track different buffer
// revisions. Decode image content only when a viewer first opens the file.
func (rec *wbFileRecord) document(revision string) *threadpanel.FileDocument {
	if rec == nil {
		return nil
	}
	doc := &threadpanel.FileDocument{
		Path: rec.path, Revision: revision,
		Content: rec.content, Language: rec.language,
		Kind: rec.kind, Binary: rec.binary, ReadOnly: rec.readOnly,
	}
	if rec.binary {
		doc.SizeLabel = rec.binarySize
		return doc
	}
	doc.SizeLabel = dropzone.FormatFileSize(int64(len(rec.content)))
	doc.HasSource = rec.kind == threadpanel.FileKindImage || rec.kind == threadpanel.FileKindHTML
	if doc.Kind == threadpanel.FileKindImage {
		// Cache failures too, so a broken source is parsed once per save.
		if !rec.imageChecked {
			rec.image, _ = ui.ParseSVG([]byte(rec.content))
			rec.imageChecked = true
		}
		if rec.image != nil {
			w, h := rec.image.Size()
			doc.Image = rec.image
			doc.ImageCaption = rec.imageCaption
			doc.ImageMetadata = fmt.Sprintf("%g × %g · SVG", w, h)
		}
	}
	return doc
}

func (p *c1PanelsState) filesData(locale string) threadpanel.FilesData {
	var doc *threadpanel.FileDocument
	if rec := p.files[p.activeFilePath]; rec != nil {
		doc = rec.document(fmt.Sprintf("r%d", rec.revision))
		if rec.kind == threadpanel.FileKindHTML {
			captured := *rec
			doc.RenderPreview = func() {
				p.renderSampleHTMLPreview(locale, &captured)
			}
		}
	}
	return threadpanel.FilesData{
		Tree:      p.filesTree,
		RootPath:  p.location.directory,
		OpenFiles: append([]string(nil), p.openFiles...),
		Document:  doc,
	}
}
