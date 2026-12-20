package workbench

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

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

type panelPreferences struct {
	collabPrefs  threadpanel.CollaborationPrefs
	changesPrefs threadpanel.ChangesPrefs
	filesPrefs   threadpanel.FilesPrefs
}

type c1PanelsState struct {
	*panelPreferences
	initialized       bool
	location          workspaceLocation
	panelOrder        []c1Panel
	now               time.Time
	bases             comparisonBases
	selectedCommitSHA string
	gitCommits        []threadpanel.GitCommit
	gitCommitLocale   string
	gitCommitSeq      int
	worktree          *worktreeMeta
	changesScope      threadpanel.ChangeScope
	changeFiles       []threadpanel.ChangeFile
	changeNotes       []threadpanel.ChangeReviewNote
	changeNoteSeq     int
	changesFeedback   *ui.Signal[string]
	files             map[string]*wbFileRecord
	sortedFilePaths   []string
	openFiles         []string
	activeFilePath    string
	filesRevealSeq    uint64
	filesRevealSig    *ui.Signal[uint64]
	filesRev          *ui.Signal[uint64]
	changesRev        *ui.Signal[uint64]
	gitRev            *ui.Signal[uint64]
	collabRev         *ui.Signal[uint64]
	filesTree         []*filetree.FileNode
	filesFeedback     *ui.Signal[string]
	collabStopped     map[string]bool
	collabSubs        map[string]threadpanel.CollabSubscription
	overview          threadpanel.OverviewState
	collab            threadpanel.CollaborationState
	git               threadpanel.GitState
	changes           threadpanel.ChangesState
	artifacts         threadpanel.ArtifactsState
	filesPanel        threadpanel.FilesState
}

func (p *c1PanelsState) close() {
	if p == nil {
		return
	}
	p.collab.Reset()
	p.git.Reset()
	p.filesPanel.Reset()
}

func (p *c1PanelsState) init() {
	if p.initialized {
		return
	}
	p.initialized = true
	if p.panelPreferences == nil {
		p.panelPreferences = new(panelPreferences)
	}
	p.panelOrder = defaultC1PanelOrder()
	p.now = time.Date(2026, 11, 14, 18, 0, 0, 0, time.FixedZone("UTC+8", 8*60*60))
	p.bases.local = "main"
	p.overview.Base = p.bases.local
	p.filesFeedback = ui.NewSignal("")
	p.changesFeedback = ui.NewSignal("")
	p.filesRev = ui.NewSignal(uint64(0))
	p.filesRevealSig = ui.NewSignal(uint64(0))
	p.changesRev = ui.NewSignal(uint64(0))
	p.gitRev = ui.NewSignal(uint64(0))
	p.collabRev = ui.NewSignal(uint64(0))
	p.worktree = new(worktreeMeta)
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
	p.worktree.dirtyFiles = len(p.changeFiles)
	p.git.SelectedSHA = "b74e91a463197e9cc8f422b32ac083beb62cc841"
	p.selectedCommitSHA = p.git.SelectedSHA
	p.artifacts.SelectedID = "specification"
	p.collabStopped = make(map[string]bool)
	p.collabSubs = make(map[string]threadpanel.CollabSubscription)
	p.initFiles()
}

// Publish a location change on the same revisions used by the mounted
// panels. Switching sessions within one checkout leaves the editors intact.
func (p *c1PanelsState) setLocation(next workspaceLocation, meta *worktreeMeta, bases comparisonBases) {
	prev := p.location
	if next == prev && meta == p.worktree && p.bases == bases {
		return
	}
	p.location = next
	p.worktree = meta
	if p.bases != bases {
		p.bases = bases
		p.overview.Base = bases.target
		if p.overview.Base == "" {
			p.overview.Base = bases.local
		}
	}
	if next.parent.projectID == "" {
		p.files, p.filesTree, p.sortedFilePaths = nil, nil, nil
		p.openFiles, p.activeFilePath = nil, ""
	}
	if meta == nil || meta.dirtyFiles == 0 {
		p.replaceChanges(nil)
	}
	if next.directory != prev.directory || next.parent.projectID == "" {
		p.filesChanged()
	}
	p.changesChanged()
	p.gitChanged()
}

func (p *c1PanelsState) observeFiles() uint64 {
	if p.filesRev == nil {
		return 0
	}
	return p.filesRev.Get()
}

func (p *c1PanelsState) filesChanged() {
	if p.filesRev != nil {
		p.filesRev.Set(p.filesRev.Peek() + 1)
	}
}

func (p *c1PanelsState) observeFilesReveal() uint64 {
	if p.filesRevealSig == nil {
		return p.filesRevealSeq
	}
	return p.filesRevealSig.Get()
}

func (p *c1PanelsState) requestFilesReveal() {
	p.filesRevealSeq++
	if p.filesRevealSig != nil {
		p.filesRevealSig.Set(p.filesRevealSeq)
	}
}

func (p *c1PanelsState) observeChanges() uint64 {
	if p.changesRev == nil {
		return 0
	}
	return p.changesRev.Get()
}

func (p *c1PanelsState) changesChanged() {
	if p.changesRev != nil {
		p.changesRev.Set(p.changesRev.Peek() + 1)
	}
}

func (p *c1PanelsState) observeGit() uint64 {
	if p.gitRev == nil {
		return 0
	}
	return p.gitRev.Get()
}

func (p *c1PanelsState) gitChanged() {
	if p.gitRev != nil {
		p.gitRev.Set(p.gitRev.Peek() + 1)
	}
}

func (p *c1PanelsState) observeCollab() uint64 {
	if p.collabRev == nil {
		return 0
	}
	return p.collabRev.Get()
}

func (p *c1PanelsState) collabChanged() {
	if p.collabRev != nil {
		p.collabRev.Set(p.collabRev.Peek() + 1)
	}
}
