package hovercard_test

import (
	"context"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/hovercard"
)

func TestHoverCardReenterDuringFade(t *testing.T) {
	var scope hovercard.Scope
	var panel ui.Reader[ui.Element]
	var events []bool
	builds, cleanups := 0, 0
	h := testkit.New(t, func() {
		panel = hovercard.HoverCard(ui.Button("Anchor"), hovercard.Options{
			Scope: &scope, OpenDelay: -1, CloseDelay: -1,
			OnOpenChange: func(open bool) { events = append(events, open) },
		}, func() {
			builds++
			ui.OnCleanup(func() { cleanups++ })
			ui.Text("Preview")
		})
	}, testkit.WithSize(540, 360))
	away := ui.Point{X: 510, Y: 335}
	moveToHoverTrigger(t, h, "Anchor")
	h.Advance(time.Second)
	before := panel.Peek()
	if !before.Valid() || !scope.IsOpen() {
		t.Fatal("preview did not open")
	}
	h.MoveTo(away)
	h.Frame()
	if panel.Peek() != (ui.Element{}) || scope.IsOpen() || !before.Valid() || cleanups != 0 {
		t.Fatal("fading panel must remain mounted but no longer be published")
	}
	moveToHoverTrigger(t, h, "Anchor")
	if !scope.IsOpen() || panel.Peek() != before || !before.Valid() || builds != 1 || cleanups != 0 || !slices.Equal(events, []bool{true, false, true}) {
		t.Fatalf("reentry lost the fading panel: events=%v builds=%d cleanups=%d same=%v", events, builds, cleanups, panel.Peek() == before)
	}
	h.Advance(time.Second)
	h.MoveTo(away)
	h.Advance(time.Second)
	if panel.Peek() != (ui.Element{}) || before.Valid() || cleanups != 1 || h.FrameRequested() {
		t.Fatal("reopened preview did not retire")
	}
}

func TestHoverCardCloseCancelsPostedHover(t *testing.T) {
	for _, tc := range []struct {
		name  string
		delay time.Duration
	}{{"immediate", -1}, {"delayed", hovercard.DefaultOpenDelay}} {
		t.Run(tc.name, func(t *testing.T) {
			var scope hovercard.Scope
			var events []bool
			hovered := ui.NewSignal(false)
			h := testkit.New(t, func() {
				hovercard.HoverCard(ui.Button("Anchor"), hovercard.Options{
					Scope: &scope, Hovered: hovered, OpenDelay: tc.delay,
					OnOpenChange: func(open bool) { events = append(events, open) },
				}, func() { ui.Text("Preview") })
			}, testkit.WithSize(540, 360))
			h.MoveTo(ui.Point{X: 510, Y: 335})
			h.Advance(time.Second)
			idle := h.Timers()
			hovered.Set(true)
			scope.Close()
			h.Frame()
			if h.Timers() != idle {
				t.Fatalf("cancelled hover armed a timer: timers=%d, want %d", h.Timers(), idle)
			}
			h.Advance(time.Second)
			if scope.IsOpen() || len(events) != 0 || h.HasText("Preview") {
				t.Fatalf("posted hover survived Scope.Close: events=%v", events)
			}
			hovered.Set(false)
			hovered.Set(true)
			h.Advance(time.Second)
			if !scope.IsOpen() || !slices.Equal(events, []bool{true}) {
				t.Fatalf("fresh hover did not open after cancellation: events=%v", events)
			}
		})
	}
}

func TestHoverCardOpenCallbackDisablesPreview(t *testing.T) {
	var scope hovercard.Scope
	var panel ui.Reader[ui.Element]
	var events []bool
	builds := 0
	hovered, disabled := ui.NewSignal(false), ui.NewSignal(false)
	h := testkit.New(t, func() {
		panel = hovercard.HoverCard(ui.Button("Anchor"), func() hovercard.Options {
			off := disabled.Get()
			return hovercard.Options{
				Scope: &scope, Hovered: hovered, Disabled: off, OpenDelay: -1,
				OnOpenChange: func(open bool) {
					if off {
						t.Error("aborted opening notified the replacement callback")
					}
					events = append(events, open)
					if open {
						disabled.Set(true)
					}
				},
			}
		}, func() { builds++ })
	}, testkit.WithSize(540, 360))
	h.MoveTo(ui.Point{X: 510, Y: 335})
	h.Advance(time.Second)
	hovered.Set(true)
	h.Advance(time.Second)
	if !slices.Equal(events, []bool{true, false}) || builds != 0 || panel.Peek() != (ui.Element{}) || scope.IsOpen() || h.FrameRequested() {
		t.Fatalf("disabled in open callback: events=%v builds=%d open=%v", events, builds, scope.IsOpen())
	}
}

func TestHoverCardInstantExitRetiresContent(t *testing.T) {
	var c *ui.Context
	var scope hovercard.Scope
	hovered := ui.NewSignal(true)
	cleanups := 0
	h := testkit.New(t, func() {
		c = ui.Current()
		hovercard.HoverCard(ui.Button("Anchor"), hovercard.Options{
			Scope: &scope, Hovered: hovered, OpenDelay: -1, CloseDelay: -1,
		}, func() {
			ui.OnCleanup(func() { cleanups++ })
			ui.Text("Preview")
		})
	}, testkit.WithSize(540, 360))
	h.MoveTo(ui.Point{X: 510, Y: 335})
	h.Advance(time.Second)
	if !scope.IsOpen() || !h.HasText("Preview") {
		t.Fatal("preview did not open")
	}
	c.Post(func() {
		c.DisableAnimations()
		hovered.Set(false)
	})
	h.Frame()
	if cleanups != 1 || h.HasText("Preview") || scope.IsOpen() {
		t.Fatalf("instant exit left content mounted: cleanups=%d open=%v", cleanups, scope.IsOpen())
	}
}

func TestHoverCardAsyncFirstOptions(t *testing.T) {
	for _, mode := range []string{"external", "pointer", "focus", "disabled"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var scope hovercard.Scope
				var panel ui.Reader[ui.Element]
				builds := 0
				gate := make(chan struct{})
				h := testkit.New(t, func() {
					opts := hovercard.Options{ID: "preview", Scope: &scope, Disabled: mode == "disabled", OpenDelay: hovercard.DefaultOpenDelay}
					if mode == "external" {
						opts.Hovered = ui.NewSignal(true)
					}
					source := ui.NewAsync(nil, func(ctx context.Context, _ struct{}) (hovercard.Options, error) {
						select {
						case <-gate:
							return opts, nil
						case <-ctx.Done():
							return hovercard.Options{}, ctx.Err()
						}
					})
					panel = hovercard.HoverCard(ui.Button("Anchor"), source, func() {
						builds++
						ui.Text("Preview")
					})
				}, testkit.WithSize(540, 360))
				h.MoveTo(ui.Point{X: 510, Y: 335})
				h.Advance(time.Second)
				idle := h.Timers()
				switch mode {
				case "pointer", "disabled":
					moveToHoverTrigger(t, h, "Anchor")
				case "focus":
					h.Key(0, ui.KeyTab)
				}
				h.Advance(hovercard.DefaultOpenDelay / 2)
				if builds != 0 || panel.Peek() != (ui.Element{}) || h.Timers() != idle {
					t.Errorf("pending source started a preview: builds=%d timers=%d, want %d", builds, h.Timers(), idle)
				}
				close(gate)
				synctest.Wait()
				h.Frame()
				if mode == "focus" {
					if !scope.IsOpen() || !panel.Peek().Valid() {
						t.Fatal("focused trigger did not open immediately with the first options")
					}
					return
				}
				h.Advance(hovercard.DefaultOpenDelay / 2)
				if builds != 0 || scope.IsOpen() {
					t.Fatal("pending time counted toward the first dwell")
				}
				h.Advance(time.Second)
				if mode == "disabled" {
					if builds != 0 || scope.IsOpen() || panel.Peek() != (ui.Element{}) || h.Timers() != idle {
						t.Fatal("disabled first options opened a preview or left a timer")
					}
					return
				}
				if scope.ActiveID() != "preview" || !panel.Peek().Valid() || builds != 1 {
					t.Fatalf("first options missed held hover: active=%q builds=%d", scope.ActiveID(), builds)
				}
			})
		})
	}
}

func TestHoverCardRemountKeepsHostKeyOrder(t *testing.T) {
	var scope hovercard.Scope
	mounted := ui.NewSignal(false)
	var order []string
	h := testkit.New(t, func() {
		anchor := ui.Button("Anchor").OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyEnter {
				order = append(order, "host")
			}
			return false
		})
		ui.Show(mounted, func() {
			hovercard.HoverCard(anchor, hovercard.Options{
				Scope: &scope, ReduceMotion: true, OpenDelay: -1,
				OnOpenChange: func(open bool) {
					if !open {
						order = append(order, "close")
					}
				},
			}, func() { ui.Text("Preview") })
		})
	}, testkit.WithSize(540, 360))
	for range 4 {
		mounted.Set(true)
		h.Frame()
		mounted.Set(false)
		h.Frame()
	}
	mounted.Set(true)
	h.Frame()
	h.Key(0, ui.KeyTab)
	if !scope.IsOpen() {
		t.Fatal("remounted preview did not open on focus")
	}
	h.Key(0, ui.KeyEnter)
	mounted.Set(false)
	h.Frame()
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(order, []string{"close", "host", "host"}) {
		t.Fatalf("unexpected key order after remount: %v", order)
	}
}
