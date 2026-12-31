package keybindings_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	kb "github.com/mira-lake/mila-ui/ui/keybindings"
	sc "github.com/mira-lake/mila-ui/ui/shortcut"
)

func TestConflictTabConfirmsRecording(t *testing.T) {
	for _, width := range []float32{1000, 500} {
		for _, key := range []ui.Key{ui.KeyK, ui.KeyU} {
			t.Run(fmt.Sprint(width, "/", key), func(t *testing.T) {
				var st kb.State
				a, b := sc.NewChord(ui.Cmd, ui.KeyK), sc.NewChord(ui.Cmd, ui.KeyD)
				data := kb.Data{Items: []kb.Item{
					{ID: "a", Title: "Alpha", Chord: a, Default: sc.NewChord(ui.Cmd, key)},
					{ID: "b", Title: "Beta", Chord: b, Default: b},
				}}

				saved, calls := a, 0
				var reason sc.ChangeReason
				o := kb.Options{
					OnChordChange: func(id string, d sc.ChangeDetail) {
						if id != "a" {
							t.Fatalf("unexpected id %q", id)
						}
						calls++
						saved, reason = d.Current, d.Reason
					},
				}

				h := testkit.New(t, func() {
					kb.Panel(&st, data, o)
				}, testkit.WithSize(width, 800), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.SettleFrames(2)

				trigger := "Alpha: " + a.Spoken(sc.PlatformAuto)
				rec := st.Recorder("a")
				openPrompt := func() {
					t.Helper()
					h.MustFocus(trigger)
					h.Key(0, ui.KeyEnter)
					h.Frame()
					h.Key(ui.Cmd, ui.KeyD)
					h.SettleFrames(3)
					h.Key(0, ui.KeyTab)
					if !rec.HasConflict() || !h.Focused("Keep current") {
						t.Fatal("Tab did not reach Keep current first")
					}
					h.Key(0, ui.KeyTab)
					h.SettleFrames(2)
					if !rec.HasConflict() || !h.Focused("Share") {
						t.Fatal("Tab did not reach the conflict prompt")
					}
				}
				openPrompt()
				h.Key(ui.Shift, ui.KeyTab)
				if !h.Focused("Keep current") {
					t.Fatal("Shift+Tab missed Keep current")
				}
				h.Key(ui.Shift, ui.KeyTab)
				h.Frame()
				if !rec.HasConflict() || !h.Focused(trigger) {
					t.Fatal("Shift+Tab did not return to the recorder with the prompt open")
				}
				h.Key(0, ui.KeyTab)
				h.Frame()
				h.Key(0, ui.KeyEscape)
				h.SettleFrames(2)
				if rec.HasConflict() || !h.Focused(trigger) || calls != 0 {
					t.Fatal("Escape did not cancel and restore recorder focus")
				}
				if key == ui.KeyK {
					h.Key(0, ui.KeyTab)
					h.Frame()
					if !h.Focused("Clear shortcut") {
						t.Fatal("clear not restored to tab order")
					}
				}

				openPrompt()
				h.Key(0, ui.KeyEnter)
				h.SettleFrames(3)
				if calls != 1 || reason != sc.ChangeUseAnyway || saved != b {
					t.Fatalf("calls=%d reason=%v saved=%v", calls, reason, saved)
				}

				h.Key(0, ui.KeyTab)
				h.Frame()
				if !h.Focused("Reset shortcut") && !h.Focused("Reset modified") {
					t.Fatal("reset not restored to tab order")
				}
			})
		}
	}
}

func TestConflictAtViewportEdge(t *testing.T) {
	var st kb.State
	a, b := sc.NewChord(ui.Cmd, ui.KeyK), sc.NewChord(ui.Cmd, ui.KeyD)
	items := []kb.Item{{ID: "a", Title: "Alpha", Chord: a, Default: a}, {ID: "c", Title: "Anywhere"}, {ID: "d", Title: "Backup"}, {ID: "b", Title: "Beta", Chord: b, Default: b}}
	h := testkit.New(t, func() {
		kb.Panel(&st, kb.Data{Items: items}, kb.Options{MaxListHeight: 160, OnChordChange: func(string, sc.ChangeDetail) { t.Fatal("unexpected change") }})
	}, testkit.WithSize(800, 480), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(3)
	h.MustFocus("Beta: " + b.Spoken(sc.PlatformAuto))
	h.Key(0, ui.KeyEnter)
	h.Frame()
	h.Key(ui.Cmd, ui.KeyK)
	h.SettleFrames(4)
	for _, action := range []string{"Keep current", "Share"} {
		h.Key(0, ui.KeyTab)
		h.SettleFrames(3)
		if !st.Recorder("b").HasConflict() || !h.Focused(action) {
			t.Fatalf("expected focus on %q at viewport edge, conflict=%t clear=%t", action, st.Recorder("b").HasConflict(), h.Focused("Clear shortcut"))
		}
	}
}
