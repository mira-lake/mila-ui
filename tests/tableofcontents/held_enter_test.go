package tableofcontents_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/tableofcontents"
)

func TestDirectoryHeldEnterDoesNotRepeatNavigate(t *testing.T) {
	var state tableofcontents.State
	items := []tableofcontents.Item{
		{ID: "intro", Label: "Introduction", Level: 1},
		{ID: "setup", Label: "Setup", Level: 2},
		{ID: "usage", Label: "Usage", Level: 2},
	}
	reading := ui.NewSignal(tableofcontents.Reading{Y: 0, Max: 1000, Height: 200, ActiveID: "intro"})
	var navigated []string

	h := testkit.New(t, func() {
		tableofcontents.Navigation(&state, items, reading.Get, tableofcontents.Options{
			Height:     160,
			OnNavigate: func(id string) { navigated = append(navigated, id) },
		})
	}, testkit.WithSize(280, 220), testkit.WithReduceMotion(true))
	h.Frame()

	h.MustFocus("Introduction")
	h.KeyPress(0, ui.KeyEnter)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)

	if len(navigated) != 1 || navigated[0] != "intro" {
		t.Fatalf("held Enter navigated %v, want single [intro]", navigated)
	}

	// Repeating arrow navigation must continue working.
	h.KeyPress(0, ui.KeyDown)
	h.KeyRepeat(0, ui.KeyDown)
	h.KeyRelease(0, ui.KeyDown)
	if !h.Focused("Usage") {
		t.Fatal("repeating Down arrow did not advance focus to Usage")
	}

	// Fresh Enter after release must navigate again.
	h.Key(0, ui.KeyEnter)
	if len(navigated) != 2 || navigated[1] != "usage" {
		t.Fatalf("fresh Enter navigated %v, want [intro usage]", navigated)
	}
}
