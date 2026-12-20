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
	location        workspaceLocation
	now             time.Time
	bases           comparisonBases
	worktree        *worktreeMeta
	changesScope    threadpanel.ChangeScope
	changeNotes     []threadpanel.ChangeReviewNote
	changeNoteSeq   int
	changesFeedback *ui.Signal[string]
	files           map[string]*wbFileRecord
	sortedFilePaths []string
	openFiles       []string
	activeFilePath  string
	filesRevealSig  *ui.Signal[uint64]
	filesRev        *ui.Signal[uint64]
	changesRev      *ui.Signal[uint64]
	gitRev          *ui.Signal[uint64]
	collabRev       *ui.Signal[uint64]
	filesTree       []*filetree.FileNode
	filesFeedback   *ui.Signal[string]
	collabStopped   map[string]bool
	collabSubs      map[string]threadpanel.CollabSubscription
	overview        threadpanel.OverviewState
	collab          threadpanel.CollaborationState
	git             threadpanel.GitState
	changes         threadpanel.ChangesState
	artifacts       threadpanel.ArtifactsState
	filesPanel      threadpanel.FilesState
	filesMounted    int
}

func (p *c1PanelsState) close() {
	if p == nil {
		return
	}
	p.collab.Reset()
	p.git.Reset()
	p.filesPanel.Reset()
}

func newPanelState(prefs *panelPreferences) *c1PanelsState {
	return &c1PanelsState{
		panelPreferences: prefs,
		filesFeedback:    ui.NewSignal(""),
		changesFeedback:  ui.NewSignal(""),
		filesRev:         ui.NewSignal(uint64(0)),
		filesRevealSig:   ui.NewSignal(uint64(0)),
		changesRev:       ui.NewSignal(uint64(0)),
		gitRev:           ui.NewSignal(uint64(0)),
		collabRev:        ui.NewSignal(uint64(0)),
		changesScope:     threadpanel.ChangeScopeUncommitted,
		collabStopped:    make(map[string]bool),
		collabSubs:       make(map[string]threadpanel.CollabSubscription),
	}
}

// Each panel publishes an immutable snapshot only when its inputs change.
// Watch tracks the revision alone, so building a snapshot cannot subscribe
// the entire panel to a live editor buffer.
func panelData[T any](revision *ui.Signal[uint64], locale string, build func(string) T) *ui.Signal[*T] {
	data := ui.NewSignal[*T](nil)
	ui.Watch(revision.Get, func(_, _ uint64) { data.Set(new(build(locale))) })
	return data
}

func (p *c1PanelsState) filesChanged()       { bumpRev(p.filesRev) }
func (p *c1PanelsState) requestFilesReveal() { bumpRev(p.filesRevealSig) }
func (p *c1PanelsState) changesChanged()     { bumpRev(p.changesRev) }
func (p *c1PanelsState) gitChanged()         { bumpRev(p.gitRev) }
func (p *c1PanelsState) collabChanged()      { bumpRev(p.collabRev) }
