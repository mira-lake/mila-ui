package workbench

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

func (s *State) renderChangesPanel(locale string, width ui.Reader[float32], reduced ui.Reader[bool]) {
	p := &s.c1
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
			p.changes.Refresh()
			s.workspaceChanged()
		},
		OnStageFile:   func(path string) { stage(path, true) },
		OnUnstageFile: func(path string) { stage(path, false) },
		OnRevertFile: p.discardFileDialog(locale, func() bool {
			return !s.closed && !s.layoutPrefs.ToolClosed && s.c1Panel == c1PanelChanges && s.activeSurface() == wbSurfaceSession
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
			p.changes.Refresh()
		},
		OnSendNoteNow: func(note threadpanel.ChangeReviewNote) {
			p.changesFeedback.Set(fmt.Sprintf(wbText(locale, "已发送批注 %s:%d", "Sent note %s:%d"), note.Path, note.Line))
		},
		OnDeleteNote: func(id string) {
			p.changeNotes = slices.DeleteFunc(p.changeNotes, func(note threadpanel.ChangeReviewNote) bool { return note.ID == id })
			p.changes.Refresh()
		},
		OnSendNotes: func(notes []threadpanel.ChangeReviewNote) {
			p.changeNotes = nil
			p.changesFeedback.Set(fmt.Sprintf(wbText(locale, "已发回 %d 条批注", "Sent %d review notes"), len(notes)))
			p.changes.Refresh()
		},
	}
	threadpanel.ChangesPanel(&p.changes, threadpanel.ChangesData{}, threadpanel.ChangesOptions{
		Snapshot: func() (threadpanel.ChangesData, threadpanel.ChangesOptions) {
			next := opts
			next.Width = width.Get()
			next.ReduceMotion = reduced.Get()
			return p.changesData(locale), next
		},
	}).Key("wb-c1-changes-panel").Style(style.Grow(1), style.MinHeight(0))
	panelFeedback("wb-c1-changes-feedback", locale, p.changesFeedback)
}

// The alert is a separate input tree. Check the originating pane again at
// delivery, including ancestor disablement before its next layout pass.
func (p *c1PanelsState) discardFileDialog(locale string, active func() bool, changed func()) func(string) {
	open := ui.NewSignal(false)
	target := ui.NewSignal("")
	anchor := ui.Box().Style(style.Position(style.Absolute), style.Size(0), style.Disabled(style.Skew(45, 45))).
		IgnoreInput(true).PassThrough(true).AccessHidden(true)
	available := func() bool {
		if !anchor.Valid() || !active() {
			return false
		}
		_, _, ok := anchor.WindowToLocal(0, 0)
		return ok
	}
	closeDialog := func() {
		open.Set(false)
		target.Set("")
	}
	surface.AlertDialog(open, surface.DialogOptions{
		Title: wbText(locale, "放弃文件改动？", "Discard file changes?"),
		DescriptionFunc: func() string {
			return fmt.Sprintf(wbText(locale, "将还原 %s 中的未提交修改，此操作无法撤销。",
				"Uncommitted changes in %s will be discarded. This cannot be undone."), target.Get())
		},
		Icon:      icons.Trash2(),
		Configure: func(panel ui.Element) { panel.Key("wb-c1-discard-dialog") },
		OnDismiss: func() { target.Set("") },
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
		}).Key("confirm-discard")
		onProjectClick(confirm, func() {
			if !open.Peek() || !available() {
				return
			}
			path := target.Peek()
			closeDialog()
			if path != "" {
				p.discardFile(path)
				p.changes.Refresh()
				changed()
			}
		})
	}, ui.NewScrollState())
	return func(path string) {
		if path != "" && available() {
			target.Set(path)
			open.Set(true)
		}
	}
}
