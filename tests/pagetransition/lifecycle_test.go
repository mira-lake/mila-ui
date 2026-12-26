package pagetransition_test

import (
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
	reduced := ui.NewSignal(false)
	mounts := 0
	h := testkit.New(t, func() {
		theme.WithReducedMotion(reduced, func() {
			pagetransition.Region(func() any { return math.NaN() }, pagetransition.Options{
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
