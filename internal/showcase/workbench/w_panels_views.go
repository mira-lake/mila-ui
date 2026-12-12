package workbench

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

func (s *State) openFileInC1Files(filePath string) {
	s.c1.init()
	if !s.c1.openFile(filePath) {
		return
	}
	s.c1Panel = c1PanelFiles
	s.c1.filesRevealSeq++
	s.setToolClosed(false)
}

func (s *State) openChangeInC1Changes(filePath string) {
	s.c1.init()
	s.c1.changesScope = threadpanel.ChangeScopeUncommitted
	if filePath != "" {
		s.c1.changes.SelectedPath = filePath
		s.c1.changes.SetExpanded(filePath, true)
	} else {
		s.c1.changes.Refresh()
	}
	s.c1Panel = c1PanelChanges
	s.setToolClosed(false)
}

func (s *State) c1EffectiveWidth(totalW float32) float32 {
	navUsed := float32(0)
	if !s.layoutPrefs.NavigationClosed {
		navUsed = s.effectiveNavWidth()
	}
	avail := max(shellToolMinWidth, totalW-shellRailWidth-navUsed-shellConversationMin)
	return min(s.effectiveToolWidth(), avail)
}

// The pane owns the selection boundary. Only the mounted panel reads its
// layout and data, so unrelated workspace activity leaves editors in place.
func (s *State) renderC1Body(locale string, effectiveW float32, reduced bool) {
	s.c1.init()
	motionPolicy := motion.Reduced(false)
	if reduced && !motionPolicy.Peek() {
		motionPolicy = motion.Reduced(true)
	}
	switch s.c1Panel {
	case c1PanelCollaboration:
		s.renderCollaborationPanel(locale, motionPolicy)
	case c1PanelGit:
		panelBody("wb-c1-git-wrap", effectiveW, func(width ui.Reader[float32]) {
			s.c1.renderGitPanel(locale, width, motionPolicy, s.workspaceChanged, func() {
				s.showInspectorPanel(c1PanelChanges)
			})
		})
	case c1PanelChanges:
		panelBody("wb-c1-changes-wrap", effectiveW, func(width ui.Reader[float32]) {
			s.renderChangesPanel(locale, width, motionPolicy)
		})
	case c1PanelFiles:
		panelBody("wb-c1-files-wrap", effectiveW, func(width ui.Reader[float32]) {
			s.renderFilesPanel(locale, width, motionPolicy)
		})
	default:
		s.renderOverviewPanel(locale, motionPolicy)
	}
}

// Use the shell estimate until the slot has been measured. A status bar
// changing the available height must not invalidate the width binding.
func panelBody(key string, initial float32, render func(ui.Reader[float32])) {
	body := ui.Column().Key(key).Style(style.Size(style.Fill), style.MinWidth(0), style.MinHeight(0))
	size := body.Size()
	body.Children(func() {
		render(ui.NewMemo(func() float32 {
			if w := size.Get().Width; w > 0 {
				return w
			}
			return initial
		}))
	})
}

func panelFeedback(key, locale string, message *ui.Signal[string]) {
	ui.DynamicOn(message.Get, func(text string) {
		if text != "" {
			threadpanel.PanelFeedbackBar(text, threadpanel.PanelFeedbackBarOptions{
				DismissLabel: wbText(locale, "关闭提示", "Dismiss"),
				OnDismiss:    func() { message.Set("") },
			}).Key(key)
		}
	})
}

func (s *State) showInspectorPanel(panel c1Panel) {
	s.c1Panel = panel
	s.workspaceChanged()
}

func (s *State) renderOverviewPanel(locale string, reduced ui.Reader[bool]) {
	p := &s.c1
	opts := threadpanel.OverviewOptions{
		FitViewport: true,
		OnBaseChange: func(ref string) {
			p.baseBranch = ref
			s.workspaceChanged()
		},
		OnOpenCollaboration: func() { s.showInspectorPanel(c1PanelCollaboration) },
		OnOpenGit:           func() { s.showInspectorPanel(c1PanelGit) },
		OnOpenChanges:       func() { s.showInspectorPanel(c1PanelChanges) },
	}
	threadpanel.Overview(&p.overview, threadpanel.OverviewData{}, threadpanel.OverviewOptions{
		Snapshot: func() (threadpanel.OverviewData, threadpanel.OverviewOptions) {
			next := opts
			next.ReduceMotion = reduced.Get()
			return p.overviewData(locale), next
		},
	}).Key("wb-c1-overview-panel")
}

func (p *c1PanelsState) renderGitPanel(locale string, width ui.Reader[float32], reduced ui.Reader[bool], changed, showChanges func()) {
	// Git fills its slot and only uses Width to pick a layout. Keep the
	// input mounted as the divider moves within the same layout.
	layoutWidth := ui.NewMemoFunc(width.Get, func(a, b float32) bool {
		return (a >= threadpanel.WideSplitThreshold) == (b >= threadpanel.WideSplitThreshold)
	})
	openCommit := func(sha string) {
		p.selectedCommitSHA = sha
		p.changesScope = threadpanel.ChangeScopeCommit
		showChanges()
	}
	opts := threadpanel.GitOptions{
		FitViewport: true,
		ValidateCommitMessage: func(message string) string {
			if strings.TrimSpace(message) == "" {
				return wbText(locale, "请先输入提交说明", "Enter a commit message first")
			}
			return ""
		},
		OnSelectBase: func(ref string) {
			p.baseBranch = ref
			p.overview.Base = ref
			changed()
		},
		OnPrimaryAction: func(id, message string) {
			if id == "commit" {
				p.commitChanges(locale, message)
			} else {
				p.gitAction(id)
			}
			changed()
		},
		OnGenerateCommitMessage: func() {
			p.git.CommitMessage = wbText(locale,
				"完善按版本绑定的审阅标记与面板状态",
				"Refine revision-bound review markers and panel state")
			p.git.Refresh()
		},
		OnToggleCommitFile: func(path string, included bool) {
			p.setFileStaged(path, included)
			changed()
		},
		OnMenuAction: func(id string) {
			p.gitAction(id)
			p.git.Refresh()
			changed()
		},
		OnSelectCommit: func(sha string) {
			p.selectedCommitSHA = sha
			changed()
		},
		OnOpenChanges: func() {
			p.changesScope = threadpanel.ChangeScopeUncommitted
			showChanges()
		},
		OnOpenCommitFile: func(sha, path string) {
			p.changes.SelectedPath = path
			p.changes.SetExpanded(path, true)
			openCommit(sha)
		},
		OnOpenCommitDiff: openCommit,
	}
	threadpanel.GitPanel(&p.git, threadpanel.GitData{}, threadpanel.GitOptions{
		Snapshot: func() (threadpanel.GitData, threadpanel.GitOptions) {
			next := opts
			next.Width = layoutWidth.Get()
			next.ReduceMotion = reduced.Get()
			return p.gitData(locale), next
		},
	}).Key("wb-c1-git-panel")
}
