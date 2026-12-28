package overlay

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

func TestAvailabilityOffscreenFirstFrame(t *testing.T) {
	ui.TakeTurn(t)
	var animation []bool
	tt := ui.NewTester(func() {
		el := ui.Box().Style(s.Size(20), s.X(200))
		gate := TrackAvailability(el, nil, nil)
		readers.WatchBool(func() bool { return gate.Get().CanAnimate() }, func(ok, _ bool) { animation = append(animation, ok) })
	}, 100, 100)
	defer tt.Close()
	tt.Frame()
	if len(animation) != 2 || !animation[0] || animation[1] {
		t.Fatalf("animation eligibility=%v", animation)
	}
}

func TestAvailabilityWatchPaint(t *testing.T) {
	ui.TakeTurn(t)
	opacity := ui.NewSignal(float32(0))
	blocked := ui.NewSignal(false)
	var canAct bool
	var el ui.Element
	reads := 0
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Size(80), s.Opacity(opacity)).Disabled(blocked).Children(func() {
			el = ui.Box().Style(s.Size(20))
			gate := TrackAvailability(el, nil, nil)
			readers.WatchBool(func() bool { reads++; return gate.Get().CanAct() }, func(ok, _ bool) { canAct = ok })
		})
	}, 100, 100)
	defer tt.Close()
	if canAct {
		t.Fatal("unpainted container accepted input")
	}
	opacity.Set(1)
	tt.Frame()
	tt.Frame()
	if !canAct {
		t.Error("first paint did not wake watch")
	}
	before := reads
	for range 4 {
		el.Repaint()
		tt.Frame()
	}
	if reads != before {
		t.Errorf("unchanged paint woke watch %d times", reads-before)
	}
	for _, disable := range []bool{true, false} {
		blocked.Set(disable)
		tt.Frame()
		tt.Frame()
		if canAct == disable {
			t.Errorf("inherited disabled=%v, canAct=%v", disable, canAct)
		}
	}
}

func TestAvailabilityWatchInputs(t *testing.T) {
	ui.TakeTurn(t)
	ignored, disabled := ui.NewSignal(false), ui.NewSignal(false)
	var enabled bool
	tt := ui.NewTester(func() {
		gate := TrackAvailability(ui.Box().Style(s.Size(25)), disabled, ignored)
		readers.WatchBool(func() bool { return gate.Get().CanAnimate() }, func(ok, _ bool) { enabled = ok })
	}, 120, 120)
	defer tt.Close()
	for _, signal := range []*ui.Signal[bool]{ignored, disabled} {
		signal.Set(true)
		ui.Flush()
		if enabled {
			t.Error("blocked input did not stop animation")
		}
		signal.Set(false)
		ui.Flush()
		if !enabled {
			t.Error("input did not recover")
		}
	}
	tt.SetWindowActive(false)
	if enabled {
		t.Error("inactive window did not stop animation")
	}
	tt.SetWindowActive(true)
	if !enabled {
		t.Error("active window did not recover")
	}
	tt.SetWindowHidden(true)
	if enabled {
		t.Error("hidden window did not stop animation")
	}
}

func TestFrameQueueCloseHeadFirst(t *testing.T) {
	ui.TakeTurn(t)
	var show [128]*ui.Signal[bool]
	var order []int
	tt := ui.NewTester(func() {
		for i := range show {
			show[i] = ui.NewSignal(false)
			ui.Show(show[i], func() {
				afterLayout(ui.Current(), false, func() {})
				ui.OnCleanup(func() { order = append(order, i) })
			})
		}
	}, 100, 100)
	for i := len(show) - 1; i >= 0; i-- {
		show[i].Set(true)
		ui.Flush()
	}
	tt.Frame()
	before := tt.Stats().Bindings
	tt.Close()
	if len(order) != len(show) || order[0] != len(show)-1 {
		t.Fatal("queue head did not unmount first")
	}
	if n := tt.Stats().Bindings - before; n != 0 {
		t.Fatalf("closing window ran %d bindings", n)
	}
}

func TestFrameQueueSharesHookAcrossBatches(t *testing.T) {
	ui.TakeTurn(t)
	var c *ui.Context
	var show [3]*ui.Signal[bool]
	var calls int
	tt := ui.NewTester(func() {
		c = ui.Current()
		for i, n := range []int{1, 64, 512} {
			show[i] = ui.NewSignal(false)
			ui.Show(show[i], func() {
				ui.Box().Style(s.Size(20))
				for range n {
					afterLayout(c, true, func() { calls++ })
				}
			})
		}
	}, 100, 100)
	defer tt.Close()
	base := frameHookCount(c)
	for _, visible := range show {
		visible.Set(true)
		ui.Flush()
		if n := frameHookCount(c) - base; n != 1 {
			t.Fatalf("mounted hooks=%d", n)
		}
		tt.Frame()
		if n := frameHookCount(c) - base; n != 1 {
			t.Fatalf("window hook not retained across batches, count=%d", n)
		}
		visible.Set(false)
		ui.Flush()
	}
	if calls != 577 {
		t.Fatalf("one-shot calls=%d", calls)
	}
}

func TestAvailabilityPeekDoesNotSubscribe(t *testing.T) {
	ui.TakeTurn(t)
	ignored := ui.NewSignal(false)
	force := ui.NewSignal(0)
	var gate *AvailabilityGate
	reads := 0
	tt := ui.NewTester(func() {
		gate = TrackAvailability(ui.Box().Style(s.Size(20)), nil, ignored)
		readers.WatchInt(func() int {
			reads++
			_ = gate.Peek()
			return force.Get()
		}, func(int, int) {})
	}, 100, 100)
	defer tt.Close()
	ignored.Set(true)
	tt.Frame()
	if gate.Peek().CanAct() || reads != 1 || gate.rev != nil {
		t.Fatalf("peek subscribed or stale, reads=%d", reads)
	}
}

func TestFrameQueueFirstPresentationWithoutPosts(t *testing.T) {
	ui.TakeTurn(t)
	calls := 0
	ui.Render(func() {
		ui.Box().Style(s.Size(12))
		afterLayout(ui.Current(), true, func() { calls++ })
	}, 80, 80, 1)
	if calls != 1 {
		t.Fatalf("first presentation calls=%d", calls)
	}
}

func BenchmarkAnchorGuardBatch(b *testing.B) {
	ui.TakeTurn(b)
	show := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Show(show, func() {
			for range 1000 {
				WatchAnchor(ui.Box().Style(s.Size(4)), nil, nil)
			}
		})
	}, 100, 100)
	defer tt.Close()
	for b.Loop() {
		show.Set(true)
		tt.Frame()
		show.Set(false)
		tt.Frame()
	}
}

func TestFrameQueueIsolatedAcrossWindows(t *testing.T) {
	ui.TakeTurn(t)
	var calls [2]int
	var el [2]ui.Element
	window := func(i int) *ui.Tester {
		return ui.NewTester(func() {
			el[i] = ui.Box().Style(s.Size(12))
			afterLayout(ui.Current(), false, func() { calls[i]++ })
		}, 80, 80)
	}
	first := window(0)
	second := window(1)
	defer second.Close()
	before := calls
	el[0].Repaint()
	first.Frame()
	first.Close()
	if calls[0] != before[0]+1 || calls[1] != before[1] {
		t.Fatalf("unexpected window callbacks %v after %v", calls, before)
	}
	el[1].Repaint()
	second.Frame()
	if calls[1] != before[1]+1 {
		t.Fatal("closing one window detached the other's hook")
	}
}

func TestFrameQueueFirstOwnerGoneBeforeRender(t *testing.T) {
	ui.TakeTurn(t)
	calls := 0
	ui.Render(func() {
		lead := ui.NewSignal(true)
		ui.Show(lead, func() { AfterLayout(ui.Current(), func() { t.Error("retired callback") }) })
		AfterLayout(ui.Current(), func() { calls++ })
		lead.Set(false)
		ui.Flush()
	}, 80, 80, 1)
	if calls != 1 {
		t.Fatalf("surviving callbacks = %d", calls)
	}
}

func TestAfterLayoutNilArguments(t *testing.T) {
	ui.TakeTurn(t)
	tt := ui.NewTester(func() { AfterLayout(nil, func() { t.Error("missing context") }); AfterLayout(ui.Current(), nil) }, 80, 80)
	tt.Close()
}

func TestFrameQueueSiblingRemoval(t *testing.T) {
	ui.TakeTurn(t)
	visible := ui.NewSignal(true)
	calls := 0
	tt := ui.NewTester(func() {
		afterLayout(ui.Current(), false, func() { visible.Set(false); ui.Flush() })
		ui.Show(visible, func() { afterLayout(ui.Current(), false, func() { t.Error("removed task ran") }) })
		afterLayout(ui.Current(), false, func() { calls++ })
	}, 80, 80)
	defer tt.Close()
	if calls == 0 {
		t.Error("lost last task")
	}
}
