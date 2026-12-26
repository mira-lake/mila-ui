package motion_test

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestScopedReduceMotionSiblingsDynamicAndOSOverride(t *testing.T) {
	localA := ui.NewSignal(false)
	localB := ui.NewSignal(true)
	var (
		redRoot ui.Reader[bool]
		redA    ui.Reader[bool]
		redB    ui.Reader[bool]
	)

	h := testkit.New(t, func() {
		redRoot = motion.Reduced()
		ui.Column().Style(s.Size(s.Fill), s.Padding(8)).Children(func() {
			theme.WithReducedMotion(localA, func() {
				redA = motion.Reduced()
				ui.Text(func() string {
					if redA.Get() {
						return "A:reduced"
					}
					return "A:live"
				})
			})
			theme.WithReducedMotion(localB, func() {
				redB = motion.Reduced()
				ui.Text(func() string {
					if redB.Get() {
						return "B:reduced"
					}
					return "B:live"
				})
			})
		})
	}, testkit.WithSize(200, 120), testkit.WithMode(theme.AppearanceDark))

	if redRoot.Peek() || redA.Peek() || !redB.Peek() {
		t.Fatalf("initial reduced mismatch: root=%v A=%v B=%v", redRoot.Peek(), redA.Peek(), redB.Peek())
	}
	if !h.HasText("A:live") || !h.HasText("B:reduced") {
		t.Fatal("initial sibling motion labels wrong")
	}

	// Dynamic toggle false -> true -> false on A.
	localA.Set(true)
	h.Frame()
	if !redA.Peek() || !h.HasText("A:reduced") || redRoot.Peek() {
		t.Fatalf("A toggle true failed: root=%v A=%v", redRoot.Peek(), redA.Peek())
	}
	localA.Set(false)
	h.Frame()
	if redA.Peek() || !h.HasText("A:live") || !redB.Peek() {
		t.Fatalf("A toggle back to false failed: A=%v B=%v", redA.Peek(), redB.Peek())
	}

	// OS ReduceMotion preference always overrides false scoped settings.
	h.SetPreferences(ui.Preferences{ReduceMotion: true})
	h.Frame()
	if !redRoot.Peek() || !redA.Peek() || !redB.Peek() || !h.HasText("A:reduced") {
		t.Fatalf("OS ReduceMotion did not override scopes: root=%v A=%v B=%v",
			redRoot.Peek(), redA.Peek(), redB.Peek())
	}

	// Clearing OS ReduceMotion restores per-scope values.
	h.SetPreferences(ui.Preferences{ReduceMotion: false})
	h.Frame()
	if redRoot.Peek() || redA.Peek() || !redB.Peek() || !h.HasText("A:live") {
		t.Fatalf("clearing OS ReduceMotion did not restore scopes: root=%v A=%v B=%v",
			redRoot.Peek(), redA.Peek(), redB.Peek())
	}
	h.AssertClean()
}

func TestScopedReduceMotionPausesWidgetAndPeekUntracked(t *testing.T) {
	scoped := ui.NewSignal(false)
	tick := ui.NewSignal(0)
	var (
		red       ui.Reader[bool]
		watchRuns int
	)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(8)).Children(func() {
			theme.WithReducedMotion(scoped, func() {
				red = motion.Reduced()
				motion.TextShimmer("Working", motion.TextShimmerOptions{
					Active: prop.True,
				})
				ui.Watch(func() int {
					watchRuns++
					_ = red.Peek()
					return tick.Get()
				}, func(int, int) {})
			})
		})
	}, testkit.WithSize(180, 60), testkit.WithMode(theme.AppearanceDark))

	if !shimmerScheduled(h) {
		t.Fatal("expected active TextShimmer to schedule frames when scoped ReduceMotion is false")
	}
	runsBefore := watchRuns

	scoped.Set(true)
	h.Frame()
	if shimmerScheduled(h) {
		t.Fatal("scoped ReduceMotion=true did not pause TextShimmer")
	}
	// Peek inside Watch must not have subscribed to scoped or OS preferences.
	if watchRuns != runsBefore {
		t.Fatalf("red.Peek() subscribed to scoped changes: %d -> %d", runsBefore, watchRuns)
	}

	h.SetPreferences(ui.Preferences{ReduceMotion: true})
	h.Frame()
	if watchRuns != runsBefore {
		t.Fatalf("red.Peek() subscribed to OS preferences: %d -> %d", runsBefore, watchRuns)
	}

	h.SetPreferences(ui.Preferences{ReduceMotion: false})
	scoped.Set(false)
	h.Frame()
	if !shimmerScheduled(h) {
		t.Fatal("clearing scoped ReduceMotion did not resume TextShimmer")
	}
	h.AssertClean()
}

func TestTrackedAnimatedMotionReducedHiddenAndCleanup(t *testing.T) {
	target := ui.NewSignal(float32(0))
	scoped := ui.NewSignal(false)
	mounted := ui.NewSignal(true)
	anim := ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}
	var val *ui.Animated

	h := testkit.New(t, func() {
		theme.WithReducedMotion(scoped, func() {
			ui.Show(mounted.Get, func() {
				val = motion.TrackedAnimated(0, anim, target.Get)
				ui.Box().Style(s.Size(20)).Draw(func(_ *ui.Painter, _ ui.Rect) {
					_ = val.Peek()
				})
			})
		})
	}, testkit.WithSize(100, 60), testkit.WithMode(theme.AppearanceDark))

	if got := val.Peek(); got != 0 || !val.Settled() {
		t.Fatalf("initial TrackedAnimated: val=%v settled=%v", got, val.Settled())
	}

	// Normal animation: moves partway and stays animating until duration elapses.
	target.Set(100)
	h.Frame()
	h.Advance(50 * time.Millisecond)
	mid := val.Peek()
	if mid <= 0 || mid >= 100 || val.Settled() {
		t.Fatalf("expected mid-flight animation, got val=%v settled=%v", mid, val.Settled())
	}

	// Enabling scoped ReduceMotion mid-flight snaps immediately and settles.
	scoped.Set(true)
	h.Frame()
	if got := val.Peek(); got != 100 || !val.Settled() {
		t.Fatalf("scoped ReduceMotion did not snap mid-flight: val=%v settled=%v", got, val.Settled())
	}

	// While reduced, new targets jump immediately.
	target.Set(25)
	h.Frame()
	if got := val.Peek(); got != 25 || !val.Settled() {
		t.Fatalf("reduced target did not snap: val=%v settled=%v", got, val.Settled())
	}

	// Window hidden also snaps immediately even when reduced motion is off.
	scoped.Set(false)
	h.Frame()
	h.SetWindowHidden(true)
	target.Set(75)
	h.Frame()
	if got := val.Peek(); got != 75 || !val.Settled() {
		t.Fatalf("hidden window target did not snap: val=%v settled=%v", got, val.Settled())
	}

	// Unmounting mid-flight stops the animation cleanly.
	h.SetWindowHidden(false)
	target.Set(10)
	h.Frame()
	mounted.Set(false)
	h.Frame()
	if !val.Settled() {
		t.Fatal("unmounting owner did not stop TrackedAnimated")
	}

	// Non-finite init and nil target never panic.
	var nilVal *ui.Animated
	h2 := testkit.New(t, func() {
		nilVal = motion.TrackedAnimated(float32(math.NaN()), anim, nil)
	}, testkit.WithSize(40, 40))
	if nilVal.Peek() != 0 {
		t.Fatalf("NaN init = %v, want 0", nilVal.Peek())
	}
	h.AssertClean()
	h2.AssertClean()
}

func TestTrackedAnimatedManualPolicy(t *testing.T) {
	reduced := ui.NewSignal(false)
	var x *ui.Animated
	h := testkit.New(t, func() {
		theme.WithReducedMotion(reduced, func() { x = motion.TrackedAnimated(0, ui.Animation{Duration: time.Second}, nil) })
	})
	check := func(v float32) {
		t.Helper()
		ui.Flush()
		if x.Peek() != v || !x.Settled() {
			t.Errorf("got %v, want settled at %v", x.Peek(), v)
		}
	}
	x.Set(100)
	h.Frame()
	if x.Settled() {
		t.Fatal("manual animation did not start")
	}
	reduced.Set(true)
	check(100)
	x.Set(200)
	check(200)
	reduced.Set(false)
	h.Frame()
	x.Set(300)
	h.Frame()
	if x.Settled() {
		t.Fatal("manual animation did not resume")
	}
	h.SetWindowHidden(true)
	check(300)
	x.Set(400)
	check(400)
	h.AssertClean()
}

func TestTrackedAnimatedSpringRange(t *testing.T) {
	target := ui.NewSignal(float32(42))
	var x *ui.Animated
	h := testkit.New(t, func() { x = motion.TrackedAnimated(7, ui.Bouncy, target.Get) })
	if x.Peek() != 42 || !x.Settled() {
		t.Fatal("first sample did not settle")
	}
	for _, v := range []float32{math.MaxFloat32, -math.MaxFloat32, math.MaxFloat32, 0} {
		target.Set(v)
		for range 125 {
			h.Frame()
			if f := float64(x.Peek()); math.IsInf(f, 0) || math.IsNaN(f) {
				t.Fatalf("nonfinite %v toward %v", f, v)
			}
		}
	}
	target.Set(float32(math.NaN()))
	h.Advance(time.Second)
	if x.Target() != 7 {
		t.Fatalf("invalid target fallback = %v", x.Target())
	}
	h.AssertClean()
}
