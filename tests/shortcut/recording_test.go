package shortcut_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/shortcut"
)

func TestRecordingRequiresReadyBindings(t *testing.T) {
	var state shortcut.RecorderState
	var src *ui.AsyncSource[[]shortcut.Binding]
	initial := shortcut.NewChord(ui.Ctrl, ui.KeyK)
	value := ui.NewSignal(initial)
	changes := 0
	h := testkit.New(t, func() {
		bindings, supply := ui.NewAsyncSource[[]shortcut.Binding]()
		src = supply
		shortcut.Recorder(value, &state, shortcut.RecorderOptions{
			Bindings: bindings.Get,
			OnChange: func(shortcut.ChangeDetail) { changes++ },
		})
	})
	state.Start()
	h.Frame()
	if !state.Recording() {
		t.Fatal("expected recording to start")
	}
	h.Key(ui.Ctrl, ui.KeyJ)
	src.Resolve([]shortcut.Binding{{ID: "other", Chord: shortcut.NewChord(ui.Ctrl, ui.KeyJ)}})
	h.Frame()
	if changes != 0 || value.Peek() != initial {
		t.Fatalf("pending lookup wrote %v, changes=%d", value.Peek(), changes)
	}
	state.Start()
	h.Frame()
	h.Key(ui.Ctrl, ui.KeyJ)
	if conflict, ok := state.Conflict(); !ok || conflict.ID != "other" {
		t.Fatalf("resolved conflict=%v", conflict)
	}
}

func TestConfirmationRechecksPostedConflict(t *testing.T) {
	var state shortcut.RecorderState
	value := ui.NewSignal(shortcut.Chord{})
	owner := "print"
	var swap bool
	var delivered []string
	h := testkit.New(t, func() {
		c := ui.Current()
		shortcut.Recorder(value, &state, shortcut.RecorderOptions{
			ConflictFunc: func(shortcut.Chord, string, string) *shortcut.Conflict {
				if swap {
					swap = false
					c.Post(func() { owner = "preview" })
				}
				return &shortcut.Conflict{ID: owner, Label: owner}
			},
			OnChange: func(d shortcut.ChangeDetail) {
				if d.Conflict == nil || d.Conflict.ID != owner {
					t.Errorf("confirmed %+v while %q owned the chord", d.Conflict, owner)
				}
				delivered = append(delivered, owner)
			},
		})
	}, testkit.WithSize(480, 240))
	h.SetLocale("en")
	state.Start()
	h.Frame()
	h.Key(ui.Ctrl, ui.KeyP)
	swap = true
	h.MustClick("Use anyway")
	h.SettleFrames(3)
	if owner != "preview" || len(delivered) != 1 || delivered[0] != "print" {
		t.Fatalf("owner=%q deliveries=%v", owner, delivered)
	}
}
