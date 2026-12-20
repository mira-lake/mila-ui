package workbench

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func (s *State) renderChangesPanel(locale string, _ ui.Reader[float32], reduced ui.Reader[bool]) {
	p := s.panels()
	var data *ui.Signal[*threadpanel.ChangesData]
	ui.Watch(func() string {
		s.observeWorkspace()
		sha := p.selectedCommitSHA
		if sha == "" {
			sha = p.git.SelectedSHA
		}
		return fmt.Sprintf("%d:%s:%s:%s", p.observeChanges(), p.changesScope, sha, p.overview.Base)
	}, func(_, _ string) {
		next := new(p.changesData(locale))
		if data == nil {
			data = ui.NewSignal(next)
		} else {
			data.Set(next)
		}
	})
	stage := func(path string, staged bool) {
		p.setFileStaged(path, staged)
		p.changes.Refresh()
		s.workspaceChanged()
	}
	opts := threadpanel.ChangesOptions{
		Prefs:         &p.changesPrefs,
		OnPrefsChange: func(next threadpanel.ChangesPrefs) { p.changesPrefs = next },
		OnScopeChange: func(scope threadpanel.ChangeScope) {
			p.changesScope = scope
			p.changesChanged()
			p.changes.Refresh()
			s.workspaceChanged()
		},
		OnStageFile:   func(path string) { stage(path, true) },
		OnUnstageFile: func(path string) { stage(path, false) },
		OnRevertFile: p.discardFileDialog(locale, func() bool {
			return s.isActivePanels(p) && !s.layoutPrefs.ToolClosed && s.c1Panel == c1PanelChanges && s.activeSurface() == wbSurfaceSession
		}, s.workspaceChanged),
		OnOpenFileInTab: func(path string) {
			s.openDiffInB1Tab(locale, path)
			s.workspaceChanged()
		},
		OnAttachToChat: func(ref threadpanel.ChangeSelectionRef) {
			path := ref.Path
			if ref.StartLine > 0 {
				path = fmt.Sprintf("%s:L%d–L%d", path, ref.StartLine, ref.EndLine)
			}
			p.changesFeedback.Set(fmt.Sprintf(wbText(locale, "已引用 %s", "Attached %s"), path))
		},
		OnAddNote: func(note threadpanel.ChangeReviewNote) {
			p.changeNoteSeq++
			if note.ID == "" {
				note.ID = fmt.Sprintf("wb-note-%d", p.changeNoteSeq)
			}
			p.changeNotes = append(p.changeNotes, note)
			p.changesChanged()
			p.changes.Refresh()
		},
		OnSendNoteNow: func(note threadpanel.ChangeReviewNote) {
			p.changesFeedback.Set(fmt.Sprintf(wbText(locale, "已发送批注 %s:%d", "Sent note %s:%d"), note.Path, note.Line))
		},
		OnDeleteNote: func(id string) {
			n := 0
			for _, note := range p.changeNotes {
				if note.ID != id {
					p.changeNotes[n] = note
					n++
				}
			}
			clear(p.changeNotes[n:])
			p.changeNotes = p.changeNotes[:n]
			p.changesChanged()
			p.changes.Refresh()
		},
		OnSendNotes: func(notes []threadpanel.ChangeReviewNote) {
			p.changeNotes = nil
			p.changesFeedback.Set(fmt.Sprintf(wbText(locale, "已发回 %d 条批注", "Sent %d review notes"), len(notes)))
			p.changesChanged()
			p.changes.Refresh()
		},
	}
	render := func() {
		threadpanel.ChangesPanel(&p.changes, data, opts).Key("wb-c1-changes-panel").Style(style.Grow(1), style.MinHeight(0))
	}
	if reduced != nil {
		theme.WithReducedMotion(reduced, render).Style(style.Width(style.Fill), style.Grow(1), style.MinWidth(0), style.MinHeight(0))
	} else {
		render()
	}
	panelFeedback("wb-c1-changes-feedback", locale, p.changesFeedback)
}

type discardFileTarget struct {
	scope    threadpanel.ChangeScope
	path     string
	revision string
	staged   bool
	version  uint64
}

// The alert is a separate input tree. Check the originating pane again at
// delivery, including ancestor disablement before its next layout pass.
func (p *c1PanelsState) discardFileDialog(locale string, active func() bool, changed func()) func(string) {
	open := ui.NewSignal(false)
	target := ui.NewSignal("")
	var pending discardFileTarget
	anchor := wbDisabledProbe()
	available := func() bool {
		return active() && wbProbeEnabled(anchor)
	}
	closeDialog := func() {
		open.Set(false)
		target.Set("")
		pending = discardFileTarget{}
	}
	if anchor.Valid() {
		anchorSize := anchor.Size()
		ui.Watch(func() bool { return anchorSize.Get().Width > 0 }, func(dis, _ bool) {
			if dis {
				closeDialog()
			}
		})
	}
	blocked := func() string {
		p.observeGit()
		return p.draftBlockReason(locale, target.Get())
	}
	surface.AlertDialog(open, surface.DialogOptions{
		Title: wbProp(locale, "放弃文件改动？", "Discard file changes?"),
		Description: func() string {
			if reason := blocked(); reason != "" {
				return reason
			}
			return fmt.Sprintf(wbText(locale, "将还原 %s 中的未提交修改，此操作无法撤销。",
				"Uncommitted changes in %s will be discarded. This cannot be undone."), target.Get())
		},
		Icon:      icons.Trash2(),
		Configure: func(panel ui.Element) { panel.Key("wb-c1-discard-dialog") },
		OnDismiss: func() {
			target.Set("")
			pending = discardFileTarget{}
		},
	}, nil, func() {
		cancel := button.Button(wbText(locale, "取消", "Cancel"), button.Options{
			Style: button.Style{Variant: button.Neutral, Size: button.Small},
		}).Key("cancel-discard").AutoFocus()
		onProjectClick(cancel, func() {
			if available() {
				closeDialog()
			}
		})
		confirm := button.Button(wbText(locale, "放弃改动", "Discard changes"), button.Options{
			Style: button.Style{Variant: button.Danger, Size: button.Small},
		}).Key("confirm-discard").Disabled(func() bool { return blocked() != "" })
		onProjectClick(confirm, func() {
			if !open.Peek() || !available() {
				return
			}
			req := pending
			closeDialog()
			if req.path == "" || req.scope != threadpanel.ChangeScopeUncommitted || p.changesScope != req.scope {
				return
			}
			if p.changesRev != nil && p.changesRev.Peek() != req.version {
				return
			}
			if p.discardFileMatching(req.path, req.revision, req.staged) {
				p.changes.Refresh()
				changed()
			}
		})
	}, ui.NewScrollState())
	return func(path string) {
		if path == "" || !available() || p.changesScope != threadpanel.ChangeScopeUncommitted {
			return
		}
		file, ok := p.findChangeFileForScope(locale, threadpanel.ChangeScopeUncommitted, "", path)
		if !ok {
			return
		}
		var ver uint64
		if p.changesRev != nil {
			ver = p.changesRev.Peek()
		}
		pending = discardFileTarget{
			scope:    p.changesScope,
			path:     file.Path,
			revision: file.Revision,
			staged:   file.Staged,
			version:  ver,
		}
		target.Set(file.Path)
		open.Set(true)
	}
}
