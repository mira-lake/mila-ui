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

func TestControlProbeSeparatesHostAndChild(t *testing.T) {
	ui.TakeTurn(t)
	outer, inner := ui.NewSignal(false), ui.NewSignal(false)
	var probe *paintutil.ControlProbe
	tt := ui.NewTester(func() {
		host := ui.Column().Disabled(outer)
		host.Children(func() {
			child := ui.Box().Style(s.Size(40)).Disabled(inner)
			probe = paintutil.ObserveControl(host, child, true, nil)
		})
	}, 80, 80)
	t.Cleanup(tt.Close)
	tt.Frame()

	inner.Set(true)
	if !probe.IsDisabledSync() {
		t.Fatal("missed the child becoming disabled before paint")
	}
	tt.Frame()
	if probe.Peek() || ui.Untrack(probe.Get) {
		t.Fatal("own disabled state leaked into the host binding")
	}

	inner.Set(false)
	outer.Set(true)
	tt.Frame()
	tt.Frame()
	if !probe.Peek() || !ui.Untrack(probe.Get) || probe.DisabledEdges() != 1 {
		t.Fatal("missing inherited disabled state")
	}
	outer.Set(false)
	if probe.IsDisabledSync() || probe.Peek() {
		t.Fatal("kept a stale disabled sample after re-enabling")
	}
}
