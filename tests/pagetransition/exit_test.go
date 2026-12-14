package pagetransition_test

import (
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/pagetransition"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestReducedSlideExit(t *testing.T) {
	for _, source := range []string{"initial", "instance", "system", "same frame", "interrupted"} {
		t.Run(source, func(t *testing.T) {
			page := ui.NewSignal(0)
			reduced := ui.NewSignal(source == "initial")
			h := testkit.New(t, func() {
				theme.WithReducedMotion(ui.NewMemo(func() bool {
					return reduced.Get() || source == "same frame" && page.Get() == 2
				}), func() {
					pagetransition.Region(page.Get, pagetransition.Options{
						Effect: pagetransition.Slide,
					}, func(key int) {
						fills := [...]s.Color{s.Hex("#ff0000"), s.Hex("#00ff00"), s.Hex("#0000ff")}
						titles := [...]string{"Old", "Intermediate", "New"}
						ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(fills[key])).Children(func() {
							ui.Text(titles[key])
						})
					}).Style(s.Background(s.Hex("#000000")))
				}).Style(s.Size(s.Fill), s.Direction(s.Vertical))
			}, testkit.WithSize(240, 120))

			before, ok := h.Find("Old")
			if !ok {
				t.Fatal("initial page missing")
			}
			if source == "interrupted" {
				page.Set(1)
				h.Frame()
				page.Set(0)
				h.Frame()
			}
			switch source {
			case "system":
				h.SetReduceMotion(true)
			case "instance", "interrupted":
				reduced.Set(true)
			}
			h.Frame()
			page.Set(2)

			// Sample the center and both edges to catch a slide under the fade.
			// Advance adds a final 16 ms frame to the requested interval.
			sample := func(elapsed time.Duration) color.RGBA {
				t.Helper()
				h.Advance(elapsed - 16*time.Millisecond)
				frame := h.Image()
				center := frame.RGBAAt(120, 60)
				if left, right := frame.RGBAAt(0, 60), frame.RGBAAt(239, 60); left != center || right != center {
					t.Fatalf("uneven fade: left=%v center=%v right=%v", left, center, right)
				}
				return center
			}
			if p := sample(50 * time.Millisecond); h.HasText("New") || p.R == 0 || p.R == 255 || p.G != 0 || p.B != 0 {
				t.Fatalf("at 50 ms only the old page should be fading out: %v", p)
			}
			if due, ok := h.NextTimer(); !ok || due != 40*time.Millisecond {
				t.Fatalf("at 50 ms expected 40 ms of exit remaining, got %v", due)
			}
			if p := sample(40 * time.Millisecond); p != (color.RGBA{A: 255}) || h.Timers() != 0 {
				t.Fatalf("at 90 ms the exit should be complete: pixel=%v timers=%d", p, h.Timers())
			}
			if p := sample(30 * time.Millisecond); p.R != 0 || p.G != 0 || p.B == 0 || p.B == 255 {
				t.Fatalf("at 120 ms only the new page should be fading in: %v", p)
			}
			after, ok := h.Find("New")
			if !ok || after.X != before.X || after.Y != before.Y {
				t.Fatalf("new page missing or displaced at 120 ms: before=%v after=%v", before, after)
			}
			if p := sample(130 * time.Millisecond); p != (color.RGBA{B: 255, A: 255}) || transitionScheduled(h) {
				t.Fatalf("fade did not settle after 250 ms: pixel=%v timers=%d", p, h.Timers())
			}
		})
	}
}

func TestMotionSettingsKeepEditor(t *testing.T) {
	draft := ui.NewSignal("original")
	direction := ui.NewSignal(pagetransition.Forward)
	reduced := ui.NewSignal(false)
	var editor ui.Element
	h := testkit.New(t, func() {
		theme.WithReducedMotion(reduced, func() {
			pagetransition.Region(func() int { return 0 }, pagetransition.Options{
				Effect: pagetransition.Slide, Direction: direction.Get,
			}, func(int) {
				ui.TextInput(draft).Label("Draft").Ref(&editor)
			})
		}).Style(s.Size(s.Fill), s.Direction(s.Vertical))
	})
	h.MustClick("Draft")
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("edited")
	id := editor.ID()
	reduced.Set(true)
	h.Frame()
	direction.Set(pagetransition.Back)
	h.SetReduceMotion(true)
	h.Frame()
	reduced.Set(false)
	h.Frame()
	if !editor.Valid() || editor.ID() != id || !h.Focused("Draft") || draft.Peek() != "edited" {
		t.Fatal("changing motion settings replaced the editor or lost focus or text")
	}
	h.Key(ui.Ctrl, ui.KeyZ)
	if draft.Peek() != "original" {
		t.Fatal("changing motion settings discarded the native undo history")
	}
}

func TestReducedExitRetargetAndUnmount(t *testing.T) {
	h := newHarness(t, pagetransition.Slide, pagetransition.Forward)
	h.reduced.Set(true)
	h.goTo("b")
	h.goTo("a")
	if h.t.Timers() != 1 || h.t.HasText("Page a") || h.t.HasText("Page b") {
		t.Fatal("retargeting did not keep the original exit")
	}
	h.t.Advance(44 * time.Millisecond)
	if !h.t.HasText("Page a") || h.t.HasText("Page b") || h.t.Timers() != 0 {
		t.Fatal("retargeting restarted the exit or showed a superseded page")
	}
	h.goTo("c")
	h.mounted.Set(false)
	h.t.Frame()
	if transitionScheduled(h.t) {
		t.Fatal("unmount left the reduced transition running")
	}
}

func TestReducedSwapRespectsDisabledRegionAndInstantChange(t *testing.T) {
	page := ui.NewSignal("Old")
	reduced := ui.NewSignal(false)
	ancestor := ui.NewSignal(true)
	disabled := ui.NewSignal(false)
	var c *ui.Context
	h := testkit.New(t, func() {
		c = ui.Current()
		ui.Column().Style(s.Size(s.Fill)).Disabled(ancestor).Children(func() {
			theme.WithReducedMotion(reduced, func() {
				pagetransition.Region(page.Get, pagetransition.Options{
					Effect: pagetransition.Slide,
				}, func(key string) {
					ui.Button(key)
				}).Disabled(disabled)
			}).Style(s.Size(s.Fill), s.Direction(s.Vertical))
		})
	})
	reduced.Set(true)
	h.Frame()
	page.Set("New")
	h.Frame()
	h.Advance(120 * time.Millisecond)
	if !h.MustAccessByRole(ui.RoleButton, "New").Disabled {
		t.Fatal("new page ignored its disabled ancestor")
	}
	disabled.Set(true)
	ancestor.Set(false)
	h.Frame()
	if !h.MustAccessByRole(ui.RoleButton, "New").Disabled {
		t.Fatal("enabling the ancestor overrode the disabled region")
	}
	page.Set("Pending")
	h.Frame()
	if h.Timers() != 1 {
		t.Fatal("missing exit timer")
	}
	c.DisableAnimations()
	page.Set("Last")
	h.Frame()
	if transitionScheduled(h) || !h.MustAccessByRole(ui.RoleButton, "Last").Disabled {
		t.Fatal("instant navigation left a transition running or enabled the page")
	}
}

func TestRestoredSlideUsesCurrentDirectionAndTiming(t *testing.T) {
	h := newHarness(t, pagetransition.Slide, pagetransition.Forward)
	h.reduced.Set(true)
	h.goTo("b")
	h.t.Advance(300 * time.Millisecond)
	before, _ := h.text("b")
	h.reduced.Set(false)
	h.direction.Set(pagetransition.Back)
	h.goTo("c")
	h.t.Advance(70 * time.Millisecond)
	incoming, ok := h.text("c")
	if !ok || incoming.X >= before.X || h.t.Timers() != 0 {
		t.Fatalf("restored back slide did not enter from the left: before=%v incoming=%v", before, incoming)
	}
	if len(h.closed) != 1 || h.closed[0] != "a" {
		t.Fatalf("the outgoing page still used the shorter fade: closed=%v", h.closed)
	}
	h.t.Advance(70 * time.Millisecond)
	if len(h.closed) != 2 || h.closed[1] != "b" {
		t.Fatalf("the outgoing page did not finish its slide: closed=%v", h.closed)
	}
}

func TestRegionDisabledContract(t *testing.T) {
	page := ui.NewSignal("a")
	fires := 0
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			return pagetransition.Region(page.Get, pagetransition.Options{Effect: pagetransition.None}, func(p string) {
				ui.Button("Run " + p).OnClick(func() { fires++ })
			})
		},
		Trigger: func(h *testkit.Harness) { h.MustClick("Run a") },
		Fires:   func() int { return fires },
	})
}
