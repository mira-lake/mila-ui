package paintutil_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

func TestHostProbeInheritedState(t *testing.T) {
	ui.TakeTurn(t)
	disabled := ui.NewSignal(false)
	var probe *paintutil.HostProbe
	var changes []bool
	open := true
	tt := ui.NewTester(func() {
		parent := ui.Column().Disabled(disabled)
		parent.Children(func() {
			box := ui.Box().Style(s.Size(40))
			probe = paintutil.NewHostProbe(true, nil, func(d bool) { changes = append(changes, d) })
			probe.IsOpen = func() bool { return open }
			probe.Close = func() { open = false }
			probe.Attach(box)
		})
	}, 80, 80)
	t.Cleanup(tt.Close)
	tt.Frame()
	for _, d := range []bool{true, false} {
		disabled.Set(d)
		ui.Flush()
		if probe.IsDisabledSync() != d {
			t.Errorf("inherited state before paint should be %t", d)
		}
		tt.Frame()
		tt.Frame()
		if probe.Peek() != d || ui.Untrack(probe.Get) != d {
			t.Errorf("inherited state after paint should be %t", d)
		}
	}
	if open || probe.DisabledEdges() != 1 || !slices.Equal(changes, []bool{true, false}) {
		t.Fatalf("open %v, edges %d, changes %v", open, probe.DisabledEdges(), changes)
	}
}
