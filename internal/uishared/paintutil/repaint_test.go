package paintutil_test

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
)

func TestRepaintTimerDeadlineAndDisplayRefresh(t *testing.T) {
	ui.TakeTurn(t)
	var box ui.Element
	var now time.Time
	fps := float32(5)
	paints := 0
	tt := ui.NewTester(func() {
		box = ui.Box().Style(s.Size(24))
		timer := paintutil.NewRepaintTimer(box)
		box.Draw(func(p *ui.Painter, _ ui.Rect) {
			paints++
			now = p.Now()
			timer.Request(p, motion.BoundedFrameDelay(fps, 0))
		})
	}, 32, 32)
	t.Cleanup(func() {
		tt.Close()
		if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StoreWrites())+len(tt.StaticEffects()) != 0 {
			t.Fatalf("binding issues: %v %v %v %v", tt.Untracked(), tt.OwnedWrites(), tt.StoreWrites(), tt.StaticEffects())
		}
	})
	check := func(want time.Duration) {
		t.Helper()
		if got, ok := tt.NextTimer(); !ok || got != want || tt.Timers() != 1 || tt.FrameRequested() {
			t.Fatalf("timers=%d requested=%t delay=%v, want one timer in %v", tt.Timers(), tt.FrameRequested(), got, want)
		}
	}
	check(time.Second / 5)
	start := now
	box.Repaint()
	tt.Frame()
	check(time.Second/5 - now.Sub(start))
	before := paints
	tt.Advance(time.Second / 5)
	if paints != before+1 {
		t.Fatalf("deadline produced %d paints, want one", paints-before)
	}

	fps = 10
	box.Repaint()
	tt.Frame()
	check(time.Second / 10)
	fps = math.SmallestNonzeroFloat32
	box.Repaint()
	tt.Frame()
	if delay, ok := tt.NextTimer(); !ok || delay < time.Hour {
		t.Fatalf("small rate overflowed: delay=%v pending=%t", delay, ok)
	}

	fps = 0
	box.Repaint()
	tt.Frame()
	if !tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("display refresh: timers=%d requested=%t", tt.Timers(), tt.FrameRequested())
	}
	fps = 5
	tt.Frame()
	check(time.Second / 5)
}

func TestRepaintOnSkipsInitialDeduplicatesAndRepaintsLiveTargets(t *testing.T) {
	ui.TakeTurn(t)
	type snap struct {
		bucket int
		flag   bool
	}
	src := ui.NewSignal(0)
	flag := ui.NewSignal(false)
	showB := ui.NewSignal(true)
	paintsA, paintsB := 0, 0
	var boxA, boxB ui.Element

	tt := ui.NewTester(func() {
		ui.Row().Style(s.Size(s.Fill)).Children(func() {
			boxA = ui.Box().Style(s.Size(16)).Draw(func(_ *ui.Painter, _ ui.Rect) {
				paintsA++
			})
			ui.Show(showB, func() {
				boxB = ui.Box().Style(s.Size(16)).Draw(func(_ *ui.Painter, _ ui.Rect) {
					paintsB++
				})
			})
			// Nil compute or empty targets are safe no-ops without static-effect warnings.
			paintutil.RepaintOn(nil, boxA)
			paintutil.RepaintOn(func() any { return src.Get() })

			paintutil.RepaintOn(func() any {
				return snap{bucket: src.Get() / 2, flag: flag.Get()}
			}, boxA, boxB)
		})
	}, 48, 32)
	t.Cleanup(func() {
		tt.Close()
		if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StoreWrites())+len(tt.StaticEffects())+len(tt.DisposedMemos()) != 0 {
			t.Fatalf("binding issues: untracked=%v owned=%v store=%v static=%v disposed=%v",
				tt.Untracked(), tt.OwnedWrites(), tt.StoreWrites(), tt.StaticEffects(), tt.DisposedMemos())
		}
	})

	// Initial sample must not schedule a duplicate repaint or leave frame pending.
	if paintsA != 1 || paintsB != 1 {
		t.Fatalf("initial paints = (%d, %d), want (1, 1)", paintsA, paintsB)
	}
	if tt.FrameRequested() || tt.Animating() {
		t.Fatalf("initial mount left pending frame: requested=%t animating=%t", tt.FrameRequested(), tt.Animating())
	}

	// Idle frames trigger zero repaints.
	tt.Frame()
	tt.Frame()
	if paintsA != 1 || paintsB != 1 {
		t.Fatalf("idle frames repainted targets: (%d, %d), want (1, 1)", paintsA, paintsB)
	}

	// Changing src from 0 -> 1 keeps bucket 0/2 == 1/2: no repaint.
	src.Set(1)
	tt.Frame()
	if paintsA != 1 || paintsB != 1 {
		t.Fatalf("unchanged snapshot repainted targets: (%d, %d), want (1, 1)", paintsA, paintsB)
	}

	// Changing src to 2 flips bucket 0 -> 1: both targets repaint once.
	src.Set(2)
	tt.Frame()
	if paintsA != 2 || paintsB != 2 {
		t.Fatalf("changed snapshot paints = (%d, %d), want (2, 2)", paintsA, paintsB)
	}

	// Removing boxB leaves it invalid; subsequent changes still repaint boxA cleanly.
	showB.Set(false)
	tt.Frame()
	flag.Set(true)
	tt.Frame()
	if paintsA != 3 || paintsB != 2 {
		t.Fatalf("after removing target B, paints = (%d, %d), want (3, 2)", paintsA, paintsB)
	}
}

func TestAsyncPaintSubscriptions(t *testing.T) {
	ui.TakeTurn(t)
	var src *ui.AsyncSource[int]
	var bound, observed int
	tt := ui.NewTester(func() {
		value, supply := ui.NewAsyncSource[int]()
		src = supply
		a, b := ui.Box().Style(s.Size(24)), ui.Box().Style(s.Size(24))
		read := paintutil.Bind(value.Get, a)
		paintutil.RepaintOn(func() any { return value.Get() }, b)
		a.Draw(func(*ui.Painter, ui.Rect) { bound = read() })
		b.Draw(func(*ui.Painter, ui.Rect) { observed = value.Peek() })
	}, 80, 80)
	defer tt.Close()
	tt.Frame()
	src.Resolve(42)
	tt.Frame()
	if bound != 42 || observed != 42 {
		t.Fatalf("first paint: Bind=%d RepaintOn=%d", bound, observed)
	}
}
