package threadpanel_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestCollaborationKeysAncestorDirection(t *testing.T) {
	var state threadpanel.CollaborationState
	data := sampleCollabData()
	var parent ui.Element
	h := testkit.New(t, func() {
		parent = ui.Column().Style(s.Size(s.Fill))
		parent.Children(func() {
			threadpanel.CollaborationPanel(&state, ui.NewSignal(&data), threadpanel.CollaborationOptions{})
		})
	}, testkit.WithSize(440, 800), testkit.WithReduceMotion(true))
	h.SettleFrames(3)

	for _, dir := range []ui.Direction{ui.RightToLeft, ui.LeftToRight} {
		parent.Direction(dir)
		h.SettleFrames(3)
		row := h.MustAccessByRole(ui.RoleTreeItem, "API contract worker")
		h.ClickAt(row.Bounds.Center())
		collapse, expand := ui.KeyLeft, ui.KeyRight
		if dir == ui.RightToLeft {
			collapse, expand = expand, collapse
		}
		h.Key(0, collapse)
		h.Frame()
		if h.HasText("Schema diff subagent") {
			t.Fatalf("%v collapse left child visible", dir)
		}
		h.Key(0, expand)
		h.Frame()
		if !h.HasText("Schema diff subagent") {
			t.Fatalf("%v expand left child hidden", dir)
		}
	}
}

func TestPanelArrowsAncestorDirection(t *testing.T) {
	for name, view := range map[string]func(){
		"overview": func() {
			data := threadpanel.OverviewData{Collaborators: []threadpanel.OverviewCollaborator{
				{ID: "root", Title: "Parent"}, {ID: "leaf", ParentID: "root", Title: "Child"},
			}}
			threadpanel.Overview(&threadpanel.OverviewState{}, ui.NewSignal(&data), threadpanel.OverviewOptions{})
		},
		"drill-back": func() {
			data := sampleGitData()
			state := threadpanel.GitState{DetailOpen: true, SelectedSHA: data.Commits[0].SHA}
			threadpanel.GitPanel(&state, ui.NewSignal(&data), threadpanel.GitOptions{Width: 340})
		},
		"git": func() {
			data := sampleGitData()
			threadpanel.GitPanel(&threadpanel.GitState{}, ui.NewSignal(&data), threadpanel.GitOptions{Width: 720, OnOpenChanges: func() {}})
		},
	} {
		t.Run(name, func(t *testing.T) {
			mountView := func() (*testkit.Harness, ui.Element) {
				var parent ui.Element
				h := testkit.New(t, func() {
					parent = ui.Column().Style(s.Size(s.Fill))
					parent.Children(view)
				}, testkit.WithSize(720, 640), testkit.WithReduceMotion(true))
				h.SettleFrames(3)
				return h, parent
			}
			local, parent := mountView()
			window, _ := mountView()
			for _, dir := range []ui.Direction{ui.RightToLeft, ui.LeftToRight} {
				parent.Direction(dir)
				window.SetDirection(dir)
				local.SettleFrames(3)
				window.SettleFrames(3)
				if n := testkit.DiffPixels(local.Image(), window.Image()); n != 0 {
					t.Fatalf("%v local and window rendering differ by %d pixels", dir, n)
				}
			}
		})
	}
}

func TestDirectionKeepsFocusedRowAction(t *testing.T) {
	var state threadpanel.CollaborationState
	data := sampleCollabData()
	var parent ui.Element
	opened := ""
	h := testkit.New(t, func() {
		parent = ui.Column().Style(s.Size(s.Fill))
		parent.Children(func() {
			threadpanel.CollaborationPanel(&state, ui.NewSignal(&data), threadpanel.CollaborationOptions{OnOpen: func(string) {}, OnOpenInTab: func(id string) { opened = id }})
		})
	}, testkit.WithSize(440, 800), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(3)
	h.ClickAt(h.MustAccessByRole(ui.RoleTreeItem, "API contract worker").Bounds.Center())
	h.MoveTo(ui.Point{X: 2, Y: 2})
	h.Frame()
	h.Key(0, ui.KeyTab)
	const action = "Open in tab: API contract worker"
	if !h.Focused(action) {
		t.Fatal("Tab did not focus action")
	}
	parent.Direction(ui.RightToLeft)
	h.SettleFrames(3)
	h.Key(0, ui.KeyEnter)
	if opened != "child-sub" {
		t.Fatalf("focused=%t opened=%q", h.Focused(action), opened)
	}
}
