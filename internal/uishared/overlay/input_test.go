package overlay

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestPointerMoved(t *testing.T) {
	for _, tc := range []struct {
		x, y      float32
		tolerance float64
		moved     bool
	}{
		{10, 20, 0, false}, {10.0005, 20, 0, true},
		{10.0005, 20, .001, false}, {9.998, 20, .001, true}, {10, 20.002, .001, true},
	} {
		if got := PointerMoved(tc.x, tc.y, 10, 20, tc.tolerance); got != tc.moved {
			t.Errorf("sample %+v: moved = %v", tc, got)
		}
	}
}

func TestPreedit(t *testing.T) {
	var draft string
	active := false
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.TextInputBase(c, &draft).AutoFocus().OnTextKey(func(chord ui.TextKey) bool {
			calls++
			// Use a live editor event for each key shape. Tester routes
			// unmodified keys to the input method while a candidate is active.
			enter := chord
			enter.Mods = 0
			escape := enter
			escape.Key = ui.KeyEscape
			shiftEscape := escape
			shiftEscape.Mods = ui.Shift
			_, live := any(chord).(interface{ Composing() bool })
			for _, snapshot := range []Preedit{false, true} {
				want := bool(snapshot)
				if live {
					want = active
				}
				pending := snapshot.Enter(enter)
				if TakePreeditSubmit(&pending) != want || TakePreeditSubmit(&pending) {
					t.Errorf("active=%t snapshot=%t: Enter suppression should be %t, then false", active, snapshot, want)
				}
				if got := snapshot.Enter(chord); got != want {
					t.Errorf("active=%t snapshot=%t: Ctrl+Enter = %t, want %t", active, snapshot, got, want)
				}
				if got := snapshot.Escape(escape); got != want {
					t.Errorf("active=%t snapshot=%t: Escape = %t, want %t", active, snapshot, got, want)
				}
				if snapshot.Escape(enter) || snapshot.Escape(shiftEscape) || snapshot.Enter(escape) {
					t.Error("preedit matched a different key or modified Escape")
				}
			}
			return true
		})
	}, 240, 80)
	tt.Key(ui.Ctrl, ui.KeyEnter)
	active = true
	tt.Compose("ni", 2)
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if calls != 2 {
		t.Fatalf("received %d text keys, want 2", calls)
	}
}
