package messagenav_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/messagenav"
)

func TestCollapsedRailPreservesExistingFocus(t *testing.T) {
	height := ui.NewSignal(float32(100))
	var state messagenav.State
	var jumps []string
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Button("Before")
			messagenav.Rail(&state, railTurns(3), messagenav.Options{
				AvailableHeight: height.Get,
				OnNavigate:      func(id string) { jumps = append(jumps, id) },
			})
			ui.Button("After")
		})
	}, testkit.WithSize(400, 280), testkit.WithReduceMotion(true))
	h.MustClick("Turn 0")
	height.Set(1)
	h.Frame()
	h.Key(0, ui.KeyDown)
	height.Set(100)
	h.Frame()
	h.Key(0, ui.KeyDown)
	if len(jumps) != 2 || jumps[1] != "1" {
		t.Errorf("navigation across collapse = %v", jumps)
	}
	height.Set(1)
	h.Frame()
	h.Key(0, ui.KeyTab)
	if !h.Focused("After") {
		t.Error("Tab did not continue past the rail")
	}
}

func TestCollapsedRailRejectsSelectionAndYieldsShortcuts(t *testing.T) {
	height := ui.NewSignal(float32(100))
	var state messagenav.State
	var jumps []string
	shortcuts := 0
	h := testkit.New(t, func() {
		ui.Column().OnKey(func(ev ui.KeyEvent) bool {
			if ev.Mods != 0 {
				shortcuts++
				return true
			}
			return false
		}).Children(func() {
			messagenav.Rail(&state, []messagenav.Entry{{ID: "one", Label: "Alpha"}, {ID: "two", Label: "Beta"}, {ID: "three", Label: "Gamma"}}, messagenav.Options{
				AvailableHeight: height.Get, OnNavigate: func(id string) { jumps = append(jumps, id) },
			})
		})
	}, testkit.WithSize(400, 280), testkit.WithReduceMotion(true))
	h.MustClick("Alpha")
	height.Set(1)
	h.Frame()
	for _, node := range h.AccessAll() {
		if node.Role == ui.RoleListItem && node.Selectable {
			t.Errorf("collapsed item remains selectable: %q", node.Name)
		}
	}
	h.Key(ui.Ctrl, ui.KeyEnter)
	h.Key(ui.Alt, ui.KeyUp)
	h.Key(ui.Ctrl, ui.KeyPageDown)
	h.Key(ui.Shift, ui.KeyB)
	h.Key(ui.Shift, ui.KeySpace)
	if shortcuts != 5 {
		t.Errorf("host shortcuts = %d", shortcuts)
	}
	h.Key(0, ui.KeyB)
	height.Set(100)
	h.Frame()
	h.Key(0, ui.KeyDown)
	if len(jumps) != 2 || jumps[1] != "two" {
		t.Fatalf("navigation = %v", jumps)
	}
}
