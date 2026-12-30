package modelpicker_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/surface"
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
	h.keys(ui.KeyDown, ui.KeyUp)
	h.Type("0")
	if s.Query != "m0" {
		t.Fatalf("navigation left search: %q", s.Query)
	}
	h.Key(0, ui.KeyBackspace)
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

func TestOpeningPickerOrSearchDoesNotSubmit(t *testing.T) {
	for _, k := range []ui.Key{ui.KeyEscape, ui.KeyTab} {
		var s p.State
		id := ui.NewSignal("a")
		h := modelKeyboardStart(t, func() {
			p.Picker(&s, p.Options{
				Providers: func() []p.Provider {
					return []p.Provider{
						{ID: "x", Label: "X"},
						{ID: "y", Label: "Y"},
					}
				},
				Models: func() []p.Model {
					return []p.Model{
						{ID: "a", Label: "Alpha", ProviderID: "x"},
						{ID: "b", Label: "Beta", ProviderID: "y"},
					}
				},
				ModelID:       id.Get,
				OnModelChange: id.Set,
			})
		})
		h.keys(ui.KeyTab, ui.KeyEnter, ui.KeyTab, ui.KeyDown, k)
		h.KeyPress(0, ui.KeyEnter)
		if !s.Open || s.ActiveProvider != "y" || id.Peek() != "a" {
			t.Fatalf("unexpected picker before repeat: open=%t provider=%q model=%q", s.Open, s.ActiveProvider, id.Peek())
		}
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)
		if id.Peek() != "a" {
			t.Errorf("held Enter after %v selected %q", k, id.Peek())
		}
	}
}

func TestHeldEscapeClosesSearchOnly(t *testing.T) {
	var ps p.State
	hostEscapes := 0
	g := modelKeyboardStart(t, func() {
		ui.Current().Root().OnShortcut(0, ui.KeyEscape, func() { hostEscapes++ })
		p.Picker(&ps, p.Options{
			ModelID: func() string { return "a" },
			Models: func() []p.Model {
				return []p.Model{{ID: "a", Label: "Alpha"}}
			},
		})
	})
	g.keys(ui.KeyTab, ui.KeyEnter, ui.KeyTab, ui.KeyEnter)
	g.Type("a")
	g.KeyPress(0, ui.KeyEscape)
	if ps.Query != "" || !ps.Open {
		t.Fatal("search")
	}
	g.KeyRepeat(0, ui.KeyEscape)
	g.KeyRelease(0, ui.KeyEscape)
	if !ps.Open {
		t.Error("picker dismissed")
	}

	g.keys(ui.KeyEscape)
	if ps.Open {
		t.Fatal("fresh Escape did not dismiss picker")
	}
	g.KeyPress(0, ui.KeyEscape)
	g.KeyRepeat(0, ui.KeyEscape)
	g.KeyRelease(0, ui.KeyEscape)
	if hostEscapes != 2 {
		t.Fatalf("host received %d Escape events", hostEscapes)
	}
}

func TestHeldEscapeClosesPickerInsideDialog(t *testing.T) {
	open := ui.NewSignal(true)
	var st p.State
	h := testkit.New(t, func() {
		surface.Dialog(open, surface.DialogOptions{}, func() {
			p.Picker(&st, p.Options{
				ModelID: func() string { return "a" },
				Models:  func() []p.Model { return []p.Model{{ID: "a", Label: "Alpha"}} },
			})
		}, nil, nil)
	}, testkit.WithSize(800, 650), testkit.WithReduceMotion(true))
	h.MustFocus("Alpha")
	h.Key(0, ui.KeyEnter)
	if !st.Open {
		t.Fatal("picker did not open")
	}
	h.KeyPress(0, ui.KeyEscape)
	if st.Open || !open.Peek() {
		t.Fatal("expected only picker to close")
	}
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	if !open.Peek() {
		t.Fatal("held Escape dismissed dialog")
	}
	h.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("fresh Escape did not dismiss dialog")
	}
}
