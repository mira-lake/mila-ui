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

				h.MustFocus("Alpha: " + a.Spoken(sc.PlatformAuto))
				h.Key(0, ui.KeyEnter)
				h.Frame()
				h.Key(ui.Cmd, ui.KeyD)
				h.SettleFrames(3)

				if !st.Recorder("a").HasConflict() {
					t.Fatal("missing prompt")
				}

				h.Key(0, ui.KeyTab)
				h.SettleFrames(2)
				pending := st.Recorder("a").HasConflict()
				rowAction := h.Focused("Clear shortcut") || h.Focused("Reset shortcut") || h.Focused("Reset modified")

				h.Key(0, ui.KeyEnter)
				h.SettleFrames(3)

				if !pending || calls != 1 ||
					reason != sc.ChangeUseAnyway || saved != b {
					t.Fatalf(
						"pending=%v rowActionFocused=%v calls=%d cleared=%v zero=%v",
						pending, rowAction, calls, reason == sc.ChangeCleared, saved.IsZero(),
					)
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
