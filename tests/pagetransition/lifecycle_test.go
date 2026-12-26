package pagetransition_test

import (
	"image/color"
	"math"
	"runtime"
	"strings"
	"testing"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/pagetransition"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestUncomparableDynamicKeyPanicsWithDiagnostic(t *testing.T) {
	type ifaceWrapper struct {
		Key any
	}
	cases := []struct {
		name     string
		key      any
		wantType string
	}{
		{"slice", []int{1}, "[]int"},
		{"map", map[string]int{"a": 1}, "map[string]int"},
		{"func", func() {}, "func()"},
		{"struct-with-uncomparable-interface", ifaceWrapper{Key: []int{1}}, "ifaceWrapper"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var recovered any
			func() {
				defer func() { recovered = recover() }()
				_ = testkit.New(t, func() {
					pagetransition.Region(func() any { return tc.key }, pagetransition.Options{}, func(any) {
						ui.Text("page")
					})
				}, testkit.WithSize(200, 120))
			}()
			if recovered == nil {
				t.Fatal("expected panic for uncomparable dynamic key, got none")
			}
			msg, ok := recovered.(string)
			if !ok || !strings.Contains(msg, "pagetransition") || !strings.Contains(msg, tc.wantType) {
				t.Fatalf("panic = %#v, want diagnostic naming pagetransition and %q", recovered, tc.wantType)
			}
		})
	}
}

func TestNaNPageKeyRemainsStableAcrossSettingsChanges(t *testing.T) {
	type routeFloat float64
	type routeFloat32 float32
	type routeComplex complex128

	cases := []struct {
		name string
		key  any
	}{
		{"float64", math.NaN()},
		{"float32", float32(math.NaN())},
		{"named-float64", routeFloat(math.NaN())},
		{"named-float32", routeFloat32(float32(math.NaN()))},
		{"named-complex128", routeComplex(complex(math.NaN(), 2))},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reduced := ui.NewSignal(false)
			mounts := 0
			h := testkit.New(t, func() {
				theme.WithReducedMotion(reduced, func() {
					pagetransition.Region(func() any { return tc.key }, pagetransition.Options{
						Effect: pagetransition.Slide,
					}, func(any) {
						mounts++
						ui.Text("NaN page")
					})
				}).Style(s.Size(s.Fill), s.Direction(s.Vertical))
			}, testkit.WithSize(240, 120))
			if mounts != 1 {
				t.Fatalf("initial mounts = %d, want 1", mounts)
			}
			reduced.Set(true)
			h.Frame()
			reduced.Set(false)
			h.Frame()
			if mounts != 1 {
				t.Fatalf("mounts after reduced motion toggles = %d, want 1", mounts)
			}
		})
	}

	t.Run("distinct-named-nan-types-swap", func(t *testing.T) {
		var cur any = routeFloat(math.NaN())
		rev := ui.NewSignal(0)
		mounts := 0
		h := testkit.New(t, func() {
			pagetransition.Region(func() any {
				rev.Get()
				return cur
			}, pagetransition.Options{Effect: pagetransition.None}, func(any) {
				mounts++
				ui.Text("page")
			})
		}, testkit.WithSize(200, 100))
		cur = math.NaN()
		rev.Set(1)
		h.Frame()
		if mounts != 2 {
			t.Fatalf("switching named float64 NaN to built-in float64 NaN mounts = %d, want 2", mounts)
		}
	})
}

func TestExitedAndCanceledPageKeysCollected(t *testing.T) {
	type pageDoc struct {
		Name string
		Data [64]byte
	}
	for _, effect := range []pagetransition.Effect{pagetransition.Fade, pagetransition.Slide} {
		name := "fade"
		if effect == pagetransition.Slide {
			name = "slide"
		}
		t.Run(name, func(t *testing.T) {
			first := &pageDoc{Name: "p0"}
			wpFirst := weak.Make(first)
			page := ui.NewSignal(first)
			first = nil

			h := testkit.New(t, func() {
				pagetransition.Region(page.Get, pagetransition.Options{Effect: effect}, func(p *pageDoc) {
					ui.Text(p.Name)
				}).Style(s.Size(s.Fill))
			}, testkit.WithSize(240, 120))

			for i := 1; i <= 5; i++ {
				page.Set(&pageDoc{Name: "p" + string(rune('0'+i))})
				h.Frame()
				h.Advance(400 * time.Millisecond)
			}

			for range 10 {
				runtime.GC()
				if wpFirst.Value() == nil {
					break
				}
			}
			if wpFirst.Value() != nil {
				t.Fatalf("%s retained first exited page key after transition settled", name)
			}
		})
	}

	t.Run("canceled-pending", func(t *testing.T) {
		reduced := ui.NewSignal(true)
		page := ui.NewSignal(&pageDoc{Name: "start"})
		h := testkit.New(t, func() {
			theme.WithReducedMotion(reduced, func() {
				pagetransition.Region(page.Get, pagetransition.Options{Effect: pagetransition.Slide}, func(p *pageDoc) {
					ui.Text(p.Name)
				}).Style(s.Size(s.Fill))
			}).Style(s.Size(s.Fill), s.Direction(s.Vertical))
		}, testkit.WithSize(240, 120))

		// Begin a sequential exit targeting a pending doc, then cancel it with a Slide.
		pending := &pageDoc{Name: "canceled"}
		wpPending := weak.Make(pending)
		page.Set(pending)
		pending = nil
		h.Frame()

		reduced.Set(false)
		page.Set(&pageDoc{Name: "final1"})
		h.Frame()
		h.Advance(400 * time.Millisecond)
		page.Set(&pageDoc{Name: "final2"})
		h.Frame()
		h.Advance(400 * time.Millisecond)

		for range 10 {
			runtime.GC()
			if wpPending.Value() == nil {
				break
			}
		}
		if wpPending.Value() != nil {
			t.Fatal("canceled pending page key was retained after subsequent slides")
		}
	})
}

func TestReducedMotionMidTransitionSettlesDisplacement(t *testing.T) {
	t.Run("mid-slide", func(t *testing.T) {
		h := newHarness(t, pagetransition.Slide, pagetransition.Forward)
		before, _ := h.text("a")
		h.goTo("b")
		h.t.Advance(30 * time.Millisecond)
		mid, ok := h.text("b")
		if !ok || mid.X <= before.X {
			t.Fatalf("slide did not start moving horizontally: before=%v mid=%v", before.X, mid.X)
		}
		h.actionFocus.Focus()
		h.t.Frame()
		id := h.actionFocus.ID()

		h.reduced.Set(true)
		h.t.Frame()
		settled, ok := h.text("b")
		if !ok || settled.X != before.X || settled.Y != before.Y {
			t.Fatalf("enabling reduced motion mid-slide did not settle displacement: before=%+v settled=%+v", before, settled)
		}
		if !h.actionFocus.Valid() || h.actionFocus.ID() != id || !h.t.Focused("Action B") {
			t.Fatal("settling slide under reduced motion rebuilt page or lost focus")
		}
	})

	t.Run("mid-rise-exit", func(t *testing.T) {
		h := newHarness(t, pagetransition.Rise, pagetransition.Across)
		before, _ := h.text("a")
		h.goTo("b")
		h.t.Advance(30 * time.Millisecond)
		if h.t.HasText("Page b") {
			t.Fatal("rise mounted incoming page during exit")
		}
		h.reduced.Set(true)
		h.t.Frame()
		h.t.Advance(100 * time.Millisecond)
		incoming, ok := h.text("b")
		if !ok {
			t.Fatal("incoming page did not mount after exit")
		}
		if incoming.Y != before.Y || incoming.X != before.X {
			t.Fatalf("enabling reduced motion during rise exit still shifted incoming page: before=%+v incoming=%+v", before, incoming)
		}
	})

	t.Run("mid-rise-enter-then-exit-reduced-hides-displaced-exiting-page", func(t *testing.T) {
		page := ui.NewSignal(0)
		reduced := ui.NewSignal(false)
		h := testkit.New(t, func() {
			theme.WithReducedMotion(reduced, func() {
				pagetransition.Region(page.Get, pagetransition.Options{
					Effect: pagetransition.Rise,
				}, func(key int) {
					fills := [...]s.Color{s.Hex("#ff0000"), s.Hex("#00ff00"), s.Hex("#0000ff")}
					titles := [...]string{"Page A", "Page B", "Page C"}
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(fills[key])).Children(func() {
						ui.Text(titles[key])
					})
				}).Style(s.Background(s.Hex("#000000")))
			}).Style(s.Size(s.Fill), s.Direction(s.Vertical))
		}, testkit.WithSize(240, 120))

		before, ok := h.Find("Page A")
		if !ok {
			t.Fatal("initial page missing")
		}
		// Start A -> B (Rise): finish 90 ms exit, enter B mid-Rise so B is still vertically displaced.
		page.Set(1)
		h.Frame()
		h.Advance(110 * time.Millisecond)
		bMid, ok := h.Find("Page B")
		if !ok || bMid.Y <= before.Y {
			t.Fatalf("Page B not mid-Rise before switching to C: before=%+v bMid=%+v", before, bMid)
		}

		// Switch B -> C while B is still rising, then enable reduced motion during B's exit.
		page.Set(2)
		h.Frame()
		h.Advance(20 * time.Millisecond)
		reduced.Set(true)
		h.Frame()
		if h.Timers() != 1 {
			t.Fatalf("expected original sequential exit timer to remain active, timers=%d", h.Timers())
		}
		// Displaced exiting Page B must be hidden immediately (all black backdrop, no green pixels).
		frame := h.Image()
		black := color.RGBA{A: 255}
		for _, pt := range [][2]int{{120, 2}, {120, 60}, {120, 110}} {
			if got := frame.RGBAAt(pt[0], pt[1]); got != black {
				t.Fatalf("displaced exiting Page B remained visible at (%d,%d) after reduced motion: got=%v want=%v",
					pt[0], pt[1], got, black)
			}
		}

		// After the remaining exit duration, Page C must fade in at rest without vertical shift.
		h.Advance(90 * time.Millisecond)
		cIn, ok := h.Find("Page C")
		if !ok {
			t.Fatal("Page C did not mount after exit timer")
		}
		if cIn.X != before.X || cIn.Y != before.Y {
			t.Fatalf("Page C shifted under reduced motion: before=%+v cIn=%+v", before, cIn)
		}
		h.Advance(250 * time.Millisecond)
		if got := h.Image().RGBAAt(120, 60); got != (color.RGBA{B: 255, A: 255}) || transitionScheduled(h) {
			t.Fatalf("Page C did not settle cleanly: pixel=%v scheduled=%t", got, transitionScheduled(h))
		}
	})
}

func TestDirectionChangesIgnoredForNonSlideEffects(t *testing.T) {
	for _, effect := range []pagetransition.Effect{pagetransition.Fade, pagetransition.Rise, pagetransition.None} {
		dir := ui.NewSignal(pagetransition.Forward)
		pageReads := 0
		dirReads := 0
		h := testkit.New(t, func() {
			pagetransition.Region(func() string {
				pageReads++
				return "home"
			}, pagetransition.Options{
				Effect: effect,
				Direction: func() pagetransition.Direction {
					dirReads++
					return dir.Get()
				},
			}, func(p string) {
				ui.Text(p)
			})
		}, testkit.WithSize(200, 120))

		basePageReads := pageReads
		baseDirReads := dirReads
		dir.Set(pagetransition.Back)
		h.Frame()
		dir.Set(pagetransition.Across)
		h.Frame()
		dir.Set(pagetransition.Forward)
		h.Frame()
		if pageReads != basePageReads || dirReads != baseDirReads {
			t.Fatalf("effect %v reacted to direction changes: pageReads %d->%d, dirReads %d->%d",
				effect, basePageReads, pageReads, baseDirReads, dirReads)
		}
	}
}
