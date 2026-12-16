package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func newCityTester(t *testing.T, view func()) *ui.Tester {
	t.Helper()
	ui.TakeTurn(t)
	tt := ui.NewTester(view, 420, 300)
	t.Cleanup(tt.Close)
	t.Cleanup(func() {
		for kind, issues := range map[string][]string{
			"untracked reads": tt.Untracked(),
			"owned writes":    tt.OwnedWrites(),
			"static effects":  tt.StaticEffects(),
			"store writes":    tt.StoreWrites(),
		} {
			if len(issues) > 0 {
				t.Errorf("%s: %v", kind, issues)
			}
		}
	})
	tt.SetLocale("en")
	return tt
}

func clickRole(t *testing.T, tt *ui.Tester, role ui.AccessRole, name string) {
	t.Helper()
	a, ok := tt.AccessByRole(role, name)
	if !ok || a.Offscreen {
		t.Fatalf("missing visible %q (role %v) in %v", name, role, tt.Texts())
	}
	tt.ClickAt(a.Bounds.Center())
}

func checkCity(t *testing.T, tt *ui.Tester, m *model, id, label, query string) {
	t.Helper()
	status := "Selected city: " + label
	if m.selectedID.Peek() != id || m.query.Peek() != query || !tt.HasExactText(status) {
		t.Fatalf("selection %q, query %q, texts %v; want %q, %q, %q", m.selectedID.Peek(), m.query.Peek(), tt.Texts(), id, query, status)
	}
}

func TestFilterAndConfirmCity(t *testing.T) {
	m := newModel()
	tt := newCityTester(t, m.view)
	clickRole(t, tt, ui.RoleComboBox, "City")
	tt.Type("tor")
	checkCity(t, tt, m, "ams", "Amsterdam", "tor")
	if !tt.HasText("Toronto") || tt.HasText("Kyoto") {
		t.Fatal("the draft did not filter the visible options")
	}
	tt.Key(0, ui.KeyEnter)
	checkCity(t, tt, m, "tor", "Toronto", "")
	if input, ok := tt.AccessByRole(ui.RoleComboBox, "City"); !ok || input.Expanded || input.Description != "Toronto" {
		t.Fatalf("after confirmation: %+v", input)
	}
}

func TestCancelAndReopenCity(t *testing.T) {
	m := newModel()
	tt := newCityTester(t, m.view)
	tt.Key(0, ui.KeyTab)
	tt.Type("kyo")
	if m.query.Peek() != "kyo" || !tt.HasText("Kyoto") || tt.HasText("Toronto") {
		t.Fatalf("keyboard search: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	checkCity(t, tt, m, "ams", "Amsterdam", "")
	if input, ok := tt.AccessByRole(ui.RoleComboBox, "City"); !ok || input.Expanded || !input.Focused {
		t.Fatalf("after Escape: %+v", input)
	}
	tt.Key(0, ui.KeyDown)
	for _, name := range []string{"Amsterdam", "Kyoto", "Oslo", "Toronto"} {
		if _, ok := tt.AccessByRole(ui.RoleListItem, name); !ok {
			t.Fatalf("missing %s after reopening: %v", name, tt.Texts())
		}
	}
	clickRole(t, tt, ui.RoleListItem, "Oslo")
	checkCity(t, tt, m, "osl", "Oslo", "")
	tt.Type("tor")
	checkCity(t, tt, m, "osl", "Oslo", "tor")
	clickRole(t, tt, ui.RoleButton, "Clear selection")
	checkCity(t, tt, m, "", "None", "")
}

func TestNoMatchingCity(t *testing.T) {
	m := newModel()
	tt := newCityTester(t, m.view)
	clickRole(t, tt, ui.RoleComboBox, "City")
	tt.Type("torx")
	tt.Key(0, ui.KeyEnter)
	checkCity(t, tt, m, "ams", "Amsterdam", "torx")
	if _, ok := tt.AccessByRole(ui.RoleListItem, ""); ok || !tt.HasText("No matching options") {
		t.Fatalf("Enter on empty results: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyBackspace)
	checkCity(t, tt, m, "ams", "Amsterdam", "tor")
	if !tt.HasText("Toronto") {
		t.Fatal("Backspace did not restore the candidate")
	}
	tt.SetFocused(false)
	checkCity(t, tt, m, "ams", "Amsterdam", "")
	if tt.Timers() != 0 || tt.HasText("Toronto") {
		t.Fatalf("window blur left %d timers and texts %v", tt.Timers(), tt.Texts())
	}
}

func TestUnmountOpenCitySearch(t *testing.T) {
	m := newModel()
	show := ui.NewSignal(true)
	tt := newCityTester(t, func() { ui.Show(show, m.view) })
	clickRole(t, tt, ui.RoleComboBox, "City")
	tt.Type("tor")
	if !tt.HasText("Toronto") || m.query.Peek() != "tor" {
		t.Fatal("search did not open")
	}
	show.Set(false)
	tt.Frame()
	if active, _ := tt.TextInputActive(); active || tt.HasText("Toronto") || tt.FrameRequested() {
		t.Fatalf("unmounted search still active: input %t, texts %v, frame requested %t", active, tt.Texts(), tt.FrameRequested())
	}
	if m.query.Peek() != "" || m.selectedID.Peek() != "ams" {
		t.Fatalf("unmount left query %q, selection %q", m.query.Peek(), m.selectedID.Peek())
	}
	show.Set(true)
	tt.Frame()
	checkCity(t, tt, m, "ams", "Amsterdam", "")
}
