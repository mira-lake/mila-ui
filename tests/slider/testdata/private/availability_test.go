package slider

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

func TestTrackAvailabilityIgnoresInactive(t *testing.T) {
	ui.TakeTurn(t)
	disabled := ui.NewSignal(true)
	var gate *overlay.AvailabilityGate
	retired := 0
	tt := ui.NewTester(func() {
		el := ui.Box().Style(s.Size(20)).Disabled(disabled)
		gate = overlay.TrackAvailability(el, disabled, nil)
		watchTrackAvailability(el, gate, func() { retired++ })
	}, 100, 100)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	if retired == 0 {
		t.Fatal("disabled track did not retire the drag")
	}
	// A disabled track calls retire on every apply, so an unrelated
	// window activation change must leave the count alone.
	before := retired
	want := gate.Peek()
	if !want.Disabled || want.Inactive {
		t.Fatalf("unexpected initial availability %+v", want)
	}
	for _, active := range []bool{false, true} {
		tt.SetWindowActive(active)
		tt.Frame()
		want.Inactive = !active
		if got := gate.Peek(); got != want {
			t.Fatalf("active=%t: got %+v, want %+v", active, got, want)
		}
		if retired != before {
			t.Errorf("active=%t: retire called %d extra times", active, retired-before)
		}
	}
}
