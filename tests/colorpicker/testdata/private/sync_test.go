package colorpicker

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestPickerSameRevisionRefreshAllocFree(t *testing.T) {
	ui.TakeTurn(t)
	state := NewState(false, FormatHex)
	col := ui.NewSignal(s.Hex("#3B82F6"))
	tt := ui.NewTester(func() {
		ColorPicker(state, col, Options{})
	}, 420, 560)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	before := tt.Stats().Bindings
	if n := testing.AllocsPerRun(32, func() {
		state.rev.Notify()
		tt.Frame()
	}); n != 0 {
		t.Fatalf("same-revision refresh allocated %v times", n)
	}
	if tt.Stats().Bindings <= before {
		t.Fatal("picker did not resample the revision")
	}
}
