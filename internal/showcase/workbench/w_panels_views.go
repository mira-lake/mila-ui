package workbench

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func (s *State) openFileInC1Files(filePath string) {
	p := s.panels()
	if !p.openFile(filePath) {
		return
	}
	s.c1Panel = c1PanelFiles
	p.requestFilesReveal()
	s.setToolClosed(false)
}

func (s *State) openChangeInC1Changes(filePath string) {
	p := s.panels()
	p.changesScope = threadpanel.ChangeScopeUncommitted
	p.changesChanged()
	if filePath != "" {
		p.changes.SelectedPath = filePath
		p.changes.SetExpanded(filePath, true)
	} else {
		p.changes.Refresh()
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

type fixedBool bool

func (b fixedBool) Get() bool  { return bool(b) }
func (b fixedBool) Peek() bool { return bool(b) }

func reducedReader(local bool) ui.Reader[bool] {
	if local {
		return fixedBool(true)
	}
	return motion.Reduced()
}

// The pane owns the selection boundary. Only the mounted panel reads its
// layout and data, so unrelated workspace activity leaves editors in place.
func (s *State) renderC1Body(locale string, effectiveW float32, reduced bool) {
	p := s.panels()
	var empty string
	if p.location.parent.projectID == "" {
		empty = wbText(locale, "未选择项目", "No project selected")
	} else if p.worktree == nil && (s.c1Panel == c1PanelGit || s.c1Panel == c1PanelChanges) {
		empty = wbText(locale, "此文件夹未关联 Git 仓库", "No Git repository for this folder")
	}
	if empty != "" {
		ui.Column().Style(style.Size(style.Fill), style.Align(style.Center), style.Justify(style.Center),
			style.Padding(theme.SpaceSection)).Children(func() {
			ui.Text(empty).Style(wbStyle(wbRecipeSecondaryBody))
		})
		return
	}
	motionPolicy := reducedReader(reduced)
	switch s.c1Panel {
	case c1PanelCollaboration:
		s.renderCollaborationPanel(locale, motionPolicy)
	case c1PanelGit:
		panelBody("wb-c1-git-wrap", effectiveW, func(width ui.Reader[float32]) {
			p.renderGitPanel(locale, width, motionPolicy, s.workspaceChanged, func() {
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
				DismissLabel: wbProp(locale, "关闭提示", "Dismiss"),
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
	p := s.panels()
	var data *ui.Signal[*threadpanel.OverviewData]
	ui.Watch(p.observeGit, func(_, _ uint64) {
		next := new(p.overviewData(locale))
		if data == nil {
			data = ui.NewSignal(next)
		} else {
			data.Set(next)
		}
	})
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
	render := func() {
		threadpanel.Overview(&p.overview, data, opts).Key("wb-c1-overview-panel")
	}
	if reduced != nil {
		theme.WithReducedMotion(reduced, render).Style(style.Size(style.Fill), style.MinWidth(0), style.MinHeight(0))
		return
	}
	render()
}

func (p *c1PanelsState) renderGitPanel(locale string, width ui.Reader[float32], reduced ui.Reader[bool], changed, showChanges func()) {
	// Git fills its slot and only uses Width to pick a layout. Keep the
	// input mounted as the divider moves within the same layout.
	isWide := ui.NewMemo(func() bool {
		return width.Get() >= threadpanel.WideSplitThreshold
	})
	var data *ui.Signal[*threadpanel.GitData]
	ui.Watch(p.observeGit, func(_, _ uint64) {
		next := new(p.gitData(locale))
		if data == nil {
			data = ui.NewSignal(next)
		} else {
			data.Set(next)
		}
	})
	openCommit := func(sha string) {
		p.selectedCommitSHA = sha
		p.changesScope = threadpanel.ChangeScopeCommit
		p.changesChanged()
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
			p.gitChanged()
			changed()
		},
		OnPrimaryAction: func(id, message string) {
			if id == "commit" {
				p.commitChanges(locale, message)
			} else {
				p.gitAction(id)
			}
			p.gitChanged()
			p.changesChanged()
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
			p.gitChanged()
			p.changesChanged()
			changed()
		},
		OnMenuAction: func(id string) {
			p.gitAction(id)
			p.gitChanged()
			p.git.Refresh()
			changed()
		},
		OnSelectCommit: func(sha string) {
			p.selectedCommitSHA = sha
			p.gitChanged()
			changed()
		},
		OnOpenChanges: func() {
			p.changesScope = threadpanel.ChangeScopeUncommitted
			p.changesChanged()
			showChanges()
		},
		OnOpenCommitFile: func(sha, path string) {
			p.changes.SelectedPath = path
			p.changes.SetExpanded(path, true)
			openCommit(sha)
		},
		OnOpenCommitDiff: openCommit,
	}
	render := func() {
		ui.DynamicOn(isWide.Get, func(wide bool) {
			next := opts
			if wide {
				next.Width = threadpanel.WideSplitThreshold
			}
			threadpanel.GitPanel(&p.git, data, next).Key("wb-c1-git-panel")
		})
	}
	if reduced != nil {
		theme.WithReducedMotion(reduced, render).Style(style.Size(style.Fill), style.MinWidth(0), style.MinHeight(0))
		return
	}
	render()
}
