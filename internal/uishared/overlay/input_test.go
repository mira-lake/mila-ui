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
	enter := ui.TextKey{Key: ui.KeyEnter}
	pending := Preedit(true).Enter(enter)
	if !TakePreeditSubmit(&pending) || TakePreeditSubmit(&pending) || Preedit(false).Enter(enter) {
		t.Fatal("composition confirmation must suppress exactly one submit")
	}
	escape := ui.TextKey{Key: ui.KeyEscape}
	if !Preedit(true).Escape(escape) || Preedit(false).Escape(escape) || Preedit(true).Escape(enter) {
		t.Fatal("only Escape during preedit should consume plain Escape")
	}
	escape.Mods = ui.Shift
	if Preedit(true).Escape(escape) {
		t.Fatal("modified Escape must remain available")
	}
}
