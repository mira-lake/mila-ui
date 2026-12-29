package modelpicker_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	p "github.com/mira-lake/mila-ui/x/modelpicker"
)

type modelKeyboardFlow struct{ *testkit.Harness }

func (h modelKeyboardFlow) keys(ks ...ui.Key) {
	for _, k := range ks {
		h.Key(0, k)
	}
}

func modelKeyboardStart(t *testing.T, body func()) modelKeyboardFlow {
	t.Helper()
	h := modelKeyboardFlow{testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Button("Before")
			body()
			ui.Button("After")
		})
	}, testkit.WithSize(800, 650), testkit.WithReduceMotion(true))}
	h.SetLocale("en")
	h.keys(ui.KeyTab)
	if !h.Focused("Before") {
		t.Fatal("initial focus")
	}
	return h
}

func TestSearchRowNavigationMovesFocus(t *testing.T) {
	var s p.State
	id := ui.NewSignal("Old")
	rows := []p.Model{{ID: "Old", Label: "Old"}}
	for _, v := range []string{
		"M0", "M1", "M2", "M3", "M4", "M5",
		"M6", "M7", "M8", "M9", "M10", "M11",
	} {
		rows = append(rows, p.Model{ID: v, Label: v})
	}
	h := modelKeyboardStart(t, func() {
		p.Picker(&s, p.Options{
			Models:        func() []p.Model { return rows },
			ModelID:       id.Get,
			OnModelChange: id.Set,
		})
	})
	h.keys(ui.KeyTab, ui.KeyEnter, ui.KeyTab, ui.KeyEnter)
	h.Type("m")
	h.keys(ui.KeyTab, ui.KeyTab)
	row := func(v string) ui.AccessInfo {
		return h.MustAccessByRole(ui.RoleListItem, v)
	}
	if !row("M0").Focused {
		t.Fatal("Tab did not reach the first result")
	}
	for range 10 {
		h.keys(ui.KeyDown)
	}
	if target := row("M10"); !target.Focused || target.Bounds.H == 0 {
		t.Fatalf("navigation did not focus the visible result: %+v", target)
	}
	h.keys(ui.KeyEnter)
	if id.Peek() != "M10" {
		t.Fatalf("Enter selected %q, want M10", id.Peek())
	}
}
