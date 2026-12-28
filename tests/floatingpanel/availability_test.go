package floatingpanel_test

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/floatingpanel"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestPanelRetiresWhenItsAnchorLeavesView(t *testing.T) {
	for _, cause := range []string{"clipped", "outside window", "hidden", "unmounted", "disabled", "zero width"} {
		t.Run(cause, func(t *testing.T) {
			var state floatingpanel.State
			var anchor, fallback floatingpanel.Anchor
			unavailable := ui.NewSignal(false)
			closes := 0
			tt := testkit.New(t, func() {
				fallback.Bind(ui.Button("Outside"))
				floatingpanel.Panel(&state, floatingpanel.PanelOptions{
					Title:         prop.Str("Editor"),
					FallbackFocus: &fallback,
					OnClose:       func() { closes++ },
				}, func() { ui.Button("Inside").AutoFocus() }, nil).Key("panel")

				// Positioning anchor mounted after the panel.
				mounted := ui.NewMemo(func() bool {
					return !(unavailable.Get() && cause == "unmounted")
				})
				ui.Show(mounted.Get, func() {
					route := ui.Box().
						Key("route").
						Style(
							s.Position(s.Absolute),
							s.Top(60),
							s.Width(120),
							s.Height(50),
							s.Overflow(s.Clip),
							s.Dynamic(func() s.Attr {
								x := float32(40)
								if unavailable.Get() && cause == "outside window" {
									x = 520
								}
								return s.Left(x)
							}),
						).
						Hidden(func() bool { return unavailable.Get() && cause == "hidden" }).
						Disabled(func() bool { return unavailable.Get() && cause == "disabled" })
					route.Children(func() {
						row := ui.Box().Style(
							s.Position(s.Absolute),
							s.Height(25),
							s.Dynamic(func() s.Attr {
								y := float32(8)
								if unavailable.Get() && cause == "clipped" {
									y = 52
								}
								w := float32(90)
								if unavailable.Get() && cause == "zero width" {
									w = 0
								}
								return s.Of(s.Top(y), s.Width(w))
							}),
						)
						anchor.Bind(row)
					})
				})
			}, testkit.WithSize(480, 320))

			state.Open(&anchor)
			state.SetDraft("Unsaved")
			tt.Frame()
			tt.Advance(time.Second)
			if !state.IsOpen() || !tt.Focused("Inside") {
				t.Fatal("visible anchor did not open its panel")
			}

			unavailable.Set(true)
			tt.Frame()
			tt.Frame()
			if state.IsOpen() || closes != 1 || !tt.Focused("Outside") || state.Draft() != "Unsaved" || tt.HasText("Inside") {
				t.Fatalf("after anchor loss (%s): open=%t closes=%d fallback=%t draft=%q texts=%v",
					cause, state.IsOpen(), closes, tt.Focused("Outside"), state.Draft(), tt.Texts())
			}

			tt.AssertBudget("retired anchor steady state", testkit.Budget{
				Made:     testkit.Zero,
				Measured: testkit.Zero,
			}, func() {
				tt.Advance(time.Second)
			})
			if tt.MotionPending() {
				t.Fatalf("retirement left pending frame/timer: anim=%t req=%t timers=%d", tt.Animating(), tt.FrameRequested(), tt.Timers())
			}

			unavailable.Set(false)
			tt.Frame()
			if state.IsOpen() || closes != 1 || !tt.Focused("Outside") {
				t.Fatal("returning anchor reopened the panel or stole focus")
			}
		})
	}
}

func TestPanelTracksAnchorUntilItScrollsFullyOutOfView(t *testing.T) {
	var state floatingpanel.State
	var anchor floatingpanel.Anchor
	scroll := ui.NewScrollState()
	closes := 0
	tt := testkit.New(t, func() {
		ui.ScrollView().Style(s.Width(200), s.Height(100)).TrackScroll(scroll).Children(func() {
			anchor.Bind(ui.Box().Style(s.Height(40), s.Shrink(0)))
			ui.Box().Style(s.Height(400), s.Shrink(0))
		})
		floatingpanel.Panel(&state, floatingpanel.PanelOptions{
			Title:   prop.Str("Edit"),
			OnClose: func() { closes++ },
		}, nil, nil)
	}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))

	for _, resize := range []bool{false, true} {
		closes = 0
		scroll.ScrollTo(0, 0)
		tt.Frame()
		state.Open(&anchor)
		tt.Frame()
		dlg0, ok := tt.AccessByRole(ui.RoleDialog, "Edit")
		if !ok {
			t.Fatal("panel did not open")
		}
		scroll.ScrollTo(0, 20)
		tt.Frame()
		tt.Frame()
		if !state.IsOpen() || closes != 0 {
			t.Fatal("partly visible anchor dismissed the panel")
		}
		dlg1, ok := tt.AccessByRole(ui.RoleDialog, "Edit")
		if !ok || dlg1.Bounds.Y >= dlg0.Bounds.Y {
			t.Fatalf("panel did not follow vertically scrolled anchor: before=%+v after=%+v", dlg0.Bounds, dlg1.Bounds)
		}
		scroll.ScrollTo(0, 80)
		if resize {
			tt.Resize(440, 300)
		} else {
			tt.Frame()
		}
		tt.Frame()
		if state.IsOpen() || closes != 1 {
			t.Fatalf("scrolled-away anchor: resize=%t open=%t closes=%d", resize, state.IsOpen(), closes)
		}
	}
}

func TestPanelRetiresUnavailableOwner(t *testing.T) {
	for _, cause := range []string{"disabled", "hidden", "unmounted", "replaced"} {
		t.Run(cause, func(t *testing.T) {
			var a, b floatingpanel.State
			stateSig := ui.NewSignal(&a)
			unavailable := ui.NewSignal(false)
			closes := 0
			a.Open(nil)
			a.SetDraft("Host draft")
			tt := testkit.New(t, func() {
				ui.Button("Outside").Style(s.Width(100), s.Height(28))
				mounted := ui.NewMemo(func() bool {
					return !(unavailable.Get() && cause == "unmounted")
				})
				ui.Show(mounted.Get, func() {
					route := ui.Column().
						Style(s.Width(400), s.Height(200)).
						Disabled(func() bool { return unavailable.Get() && cause == "disabled" }).
						Hidden(func() bool { return unavailable.Get() && cause == "hidden" })
					route.Children(func() {
						ui.DynamicOn(stateSig.Get, func(st *floatingpanel.State) {
							floatingpanel.Panel(st, floatingpanel.PanelOptions{
								Title:   prop.Str("Editor"),
								OnClose: func() { closes++ },
							}, nil, nil).Key("editor")
						})
					})
				})
			}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))

			if _, ok := tt.AccessByRole(ui.RoleDialog, "Editor"); !ok || !a.IsOpen() {
				t.Fatal("initial panel did not open")
			}

			unavailable.Set(true)
			if cause == "replaced" {
				b.Open(nil)
				stateSig.Set(&b)
			}
			tt.Frame()
			tt.Frame()
			if a.IsOpen() || closes != 1 || a.Draft() != "Host draft" {
				t.Fatalf("retirement (%s) left open=%v, closes=%d, draft=%q", cause, a.IsOpen(), closes, a.Draft())
			}
			if cause == "replaced" {
				if !b.IsOpen() {
					t.Fatal("replacement panel did not open")
				}
				stateSig.Set(&a)
			} else if err := tt.Click("Outside"); err != nil {
				t.Fatalf("retired panel still blocks focus: %v", err)
			}
			unavailable.Set(false)
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleDialog, "Editor"); ok || a.IsOpen() || b.IsOpen() {
				t.Fatal("retired session reopened when the call site returned")
			}
		})
	}
}

func TestPanelNonFiniteWidthUsesDefault(t *testing.T) {
	for _, invalid := range []float64{0, math.NaN(), math.Inf(1), math.Inf(-1)} {
		var state floatingpanel.State
		state.Open(nil)
		tt := testkit.New(t, func() {
			floatingpanel.Panel(&state, floatingpanel.PanelOptions{
				Title: prop.Str("Editor"),
				Width: float32(invalid),
			}, nil, nil)
		}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))
		got, ok := tt.AccessByRole(ui.RoleDialog, "Editor")
		if !ok || got.Bounds.W != 360 || got.Bounds.X < 0 || got.Bounds.X+got.Bounds.W > 640 {
			t.Fatalf("width %v: panel bounds %+v", invalid, got.Bounds)
		}
	}
}

func TestPanelDismissalChecksLateAncestorDisable(t *testing.T) {
	for _, action := range []string{"close button", "backdrop", "Escape"} {
		t.Run(action, func(t *testing.T) {
			for _, lateDisabled := range []bool{false, true} {
				var state floatingpanel.State
				var fallback floatingpanel.Anchor
				disabled := ui.NewSignal(false)
				closes := 0
				tt := testkit.New(t, func() {
					fallback.Bind(ui.Button("Fallback").Key("fallback"))
					parent := ui.Column().Style(s.Width(400), s.Height(200)).Disabled(disabled)
					parent.Children(func() {
						floatingpanel.Panel(&state, floatingpanel.PanelOptions{
							Title:           prop.Str("Editor"),
							ShowCloseButton: true,
							FallbackFocus:   &fallback,
							OnClose:         func() { closes++ },
						}, func() { ui.Button("Inside").AutoFocus() }, nil)
					})
				}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))
				tt.SetLocale("en")
				state.Open(nil)
				tt.Frame()
				if !tt.Focused("Inside") {
					t.Fatal("panel did not take focus")
				}
				if action == "Escape" {
					disabled.Set(lateDisabled)
					tt.Key(0, ui.KeyEscape)
				} else {
					pt := ui.Point{X: 5, Y: 395}
					if action == "close button" {
						r, ok := tt.Find("Close panel")
						if !ok {
							t.Fatal("missing panel close button")
						}
						pt = ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
					}
					tt.Press(pt, 0)
					disabled.Set(lateDisabled)
					tt.Release(pt)
				}
				tt.Frame()
				if state.IsOpen() || closes != 1 || tt.Focused("Fallback") == lateDisabled {
					t.Errorf("late disabled=%t: open=%t, close callbacks=%d, fallback focused=%t",
						lateDisabled, state.IsOpen(), closes, tt.Focused("Fallback"))
				}
			}
		})
	}
}

func TestHeldTextPanelSaveWhenUnavailable(t *testing.T) {
	for _, cause := range []string{"window hidden", "route hidden", "late disable"} {
		t.Run(cause, func(t *testing.T) {
			var state floatingpanel.State
			source := floatingpanel.Source{ID: "doc", Value: "Original"}
			state.OpenDraft(nil, source)
			confirms, closes := 0, 0
			unavailable := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				route := ui.Column().
					Style(s.Width(400), s.Height(200)).
					Disabled(func() bool { return unavailable.Get() && cause == "late disable" }).
					Hidden(func() bool { return unavailable.Get() && cause == "route hidden" })
				route.Children(func() {
					floatingpanel.TextPanel(&state, constSource(source), floatingpanel.TextPanelOptions{
						PanelOptions: floatingpanel.PanelOptions{
							Title:   prop.Str("Edit"),
							OnClose: func() { closes++ },
						},
						ConfirmUnchanged: true,
						OnConfirm:        func(floatingpanel.Change) error { confirms++; return nil },
					})
				})
			}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Type("Pending")
			release := pressAction(t, tt, "Save")
			unavailable.Set(true)
			windowHidden := cause == "window hidden"
			if windowHidden {
				tt.SetWindowHidden(true)
				tt.SetWindowHidden(false)
			} else if cause == "route hidden" {
				tt.Frame()
			}
			release()
			tt.Frame()
			if confirms != 0 || state.Draft() != "Pending" || state.IsOpen() != windowHidden {
				t.Fatalf("release (%s): confirms=%d draft=%q open=%v", cause, confirms, state.Draft(), state.IsOpen())
			}
			if windowHidden && closes != 0 || !windowHidden && closes != 1 {
				t.Fatalf("unexpected close count %d", closes)
			}
		})
	}
}

func TestPanelShrinkGraceDoesNotCarryOverToLaterViewportExit(t *testing.T) {
	t.Run("horizontal move outside window after earlier shrink", func(t *testing.T) {
		var state floatingpanel.State
		var anchor, fallback floatingpanel.Anchor
		moved := ui.NewSignal(false)
		closes := 0
		tt := testkit.New(t, func() {
			fallback.Bind(ui.Button("Outside"))
			floatingpanel.Panel(&state, floatingpanel.PanelOptions{
				Title:         prop.Str("Editor"),
				FallbackFocus: &fallback,
				OnClose:       func() { closes++ },
			}, func() { ui.Button("Inside").AutoFocus() }, nil).Key("panel")

			route := ui.Box().
				Key("route").
				Style(
					s.Position(s.Absolute),
					s.Top(60),
					s.Width(120),
					s.Height(50),
					s.Overflow(s.Clip),
					s.Dynamic(func() s.Attr {
						x := float32(40)
						if moved.Get() {
							x = 520
						}
						return s.Left(x)
					}),
				)
			route.Children(func() {
				anchor.Bind(ui.Box().Style(s.Position(s.Absolute), s.Top(8), s.Width(90), s.Height(25)))
			})
		}, testkit.WithSize(480, 320))

		state.Open(&anchor)
		tt.Frame()
		tt.Advance(time.Second)
		if !state.IsOpen() || !tt.Focused("Inside") {
			t.Fatal("setup: panel did not open")
		}

		// Shrink window while anchor stays visible.
		tt.Resize(440, 320)
		tt.Frame()
		tt.Frame()
		if !state.IsOpen() || closes != 0 {
			t.Fatalf("visible anchor dismissed on minor shrink: open=%t closes=%d", state.IsOpen(), closes)
		}

		// Independently move anchor outside the right edge at unchanged size.
		moved.Set(true)
		tt.Frame()
		tt.Frame()
		if state.IsOpen() || closes != 1 || !tt.Focused("Outside") || tt.HasText("Inside") {
			t.Fatalf("later move outside window was excused by prior shrink: open=%t closes=%d fallback=%t",
				state.IsOpen(), closes, tt.Focused("Outside"))
		}
		tt.AssertBudget("post-retire steady state", testkit.Budget{
			Made:     testkit.Zero,
			Measured: testkit.Zero,
		}, func() {
			tt.Advance(time.Second)
		})
		if tt.MotionPending() {
			t.Fatalf("retirement left motion pending: anim=%t req=%t timers=%d", tt.Animating(), tt.FrameRequested(), tt.Timers())
		}
	})

	t.Run("mixed width growth and height shrink then move past bottom", func(t *testing.T) {
		var state floatingpanel.State
		var anchor, fallback floatingpanel.Anchor
		moved := ui.NewSignal(false)
		closes := 0
		tt := testkit.New(t, func() {
			fallback.Bind(ui.Button("Outside"))
			floatingpanel.Panel(&state, floatingpanel.PanelOptions{
				Title:         prop.Str("Editor"),
				FallbackFocus: &fallback,
				OnClose:       func() { closes++ },
			}, func() { ui.Button("Inside").AutoFocus() }, nil)

			ui.Box().Style(
				s.Position(s.Absolute),
				s.Left(40),
				s.Width(120),
				s.Height(50),
				s.Dynamic(func() s.Attr {
					y := float32(60)
					if moved.Get() {
						y = 340
					}
					return s.Top(y)
				}),
			).Children(func() {
				anchor.Bind(ui.Box().Style(s.Width(90), s.Height(25)))
			})
		}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))

		state.Open(&anchor)
		tt.Frame()
		tt.Resize(520, 280)
		tt.Frame()
		if !state.IsOpen() || closes != 0 {
			t.Fatalf("visible anchor dismissed on mixed resize: open=%t closes=%d", state.IsOpen(), closes)
		}

		moved.Set(true)
		tt.Frame()
		tt.Frame()
		if state.IsOpen() || closes != 1 || !tt.Focused("Outside") {
			t.Fatalf("later move past bottom edge after mixed resize did not close: open=%t closes=%d fallback=%t",
				state.IsOpen(), closes, tt.Focused("Outside"))
		}
	})

	t.Run("reverse scroll past bottom after earlier shrink", func(t *testing.T) {
		var state floatingpanel.State
		var anchor, fallback floatingpanel.Anchor
		scroll := ui.NewScrollState()
		closes := 0
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill)).Children(func() {
				fallback.Bind(ui.Button("Outside"))
				ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).TrackScroll(scroll).Children(func() {
					ui.Box().Style(s.Height(360), s.Shrink(0))
					anchor.Bind(ui.Box().Style(s.Width(120), s.Height(40), s.Shrink(0)))
					ui.Box().Style(s.Height(400), s.Shrink(0))
				})
			})
			floatingpanel.Panel(&state, floatingpanel.PanelOptions{
				Title:         prop.Str("Editor"),
				FallbackFocus: &fallback,
				OnClose:       func() { closes++ },
			}, func() { ui.Button("Inside").AutoFocus() }, nil)
		}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))

		scroll.ScrollTo(0, 320)
		tt.Frame()
		state.Open(&anchor)
		tt.Frame()
		if !state.IsOpen() || !tt.Focused("Inside") {
			t.Fatal("setup: panel did not open on scrolled anchor")
		}

		tt.Resize(480, 300)
		tt.Frame()
		tt.Frame()
		if !state.IsOpen() || closes != 0 {
			t.Fatalf("visible anchor dismissed on minor vertical shrink: open=%t closes=%d", state.IsOpen(), closes)
		}

		// Reverse scroll moves anchor completely past the bottom edge.
		scroll.ScrollTo(0, 0)
		tt.Frame()
		tt.Frame()
		if state.IsOpen() || closes != 1 || !tt.Focused("Outside") {
			t.Fatalf("reverse scroll past bottom after prior shrink did not close: open=%t closes=%d fallback=%t",
				state.IsOpen(), closes, tt.Focused("Outside"))
		}
	})
}

func TestPanelInitialOffscreenCheckClosesDuringContinuousShrink(t *testing.T) {
	t.Run("reuses pending initial check across per-frame shrink", func(t *testing.T) {
		var state floatingpanel.State
		var anchor, fallback floatingpanel.Anchor
		closes := 0
		tt := testkit.New(t, func() {
			fallback.Bind(ui.Button("Outside"))
			floatingpanel.Panel(&state, floatingpanel.PanelOptions{
				Title:         prop.Str("Editor"),
				FallbackFocus: &fallback,
				OnClose:       func() { closes++ },
			}, func() { ui.Button("Inside").AutoFocus() }, nil)

			anchor.Bind(ui.Box().Style(
				s.Position(s.Absolute),
				s.Left(600),
				s.Top(60),
				s.Width(90),
				s.Height(25),
			))
		}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))

		state.Open(&anchor)
		tt.Frame()

		const maxShrinkFrames = 6
		closedAt := -1
		for i := 1; i <= maxShrinkFrames; i++ {
			tt.Resize(480-float32(i*4), 320)
			if !state.IsOpen() && closedAt < 0 {
				closedAt = i
			}
		}
		if closedAt < 0 || closedAt > 3 || state.IsOpen() || closes != 1 || tt.HasText("Inside") {
			t.Fatalf("initial offscreen anchor check starved under per-frame shrink: closedAt=%d open=%t closes=%d texts=%v",
				closedAt, state.IsOpen(), closes, tt.Texts())
		}
		if tt.MotionPending() {
			t.Fatalf("closed panel left pending frame/timer: anim=%t req=%t timers=%d", tt.Animating(), tt.FrameRequested(), tt.Timers())
		}
	})

	t.Run("upgrades pending shrink check when offscreen anchor mounts", func(t *testing.T) {
		var state floatingpanel.State
		var anchor, fallback floatingpanel.Anchor
		mounted := ui.NewSignal(false)
		closes := 0
		tt := testkit.New(t, func() {
			fallback.Bind(ui.Button("Outside"))
			floatingpanel.Panel(&state, floatingpanel.PanelOptions{
				Title:         prop.Str("Editor"),
				FallbackFocus: &fallback,
				OnClose:       func() { closes++ },
			}, func() { ui.Button("Inside").AutoFocus() }, nil)

			ui.Show(mounted.Get, func() {
				anchor.Bind(ui.Box().Style(
					s.Position(s.Absolute),
					s.Left(600),
					s.Top(60),
					s.Width(90),
					s.Height(25),
				))
			})
		}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))

		state.Open(&anchor)
		tt.Frame()
		if !state.IsOpen() {
			t.Fatal("setup: unbound panel did not stay open")
		}

		// Mount the offscreen anchor (posting anchor signal) and immediately shrink
		// so the shrink check is pending when lifeMemo upgrades it to an initial check.
		mounted.Set(true)
		const maxShrinkFrames = 6
		closedAt := -1
		for i := 1; i <= maxShrinkFrames; i++ {
			tt.Resize(480-float32(i*4), 320)
			if !state.IsOpen() && closedAt < 0 {
				closedAt = i
			}
		}
		if closedAt < 0 || closedAt > 4 || state.IsOpen() || closes != 1 || tt.HasText("Inside") {
			t.Fatalf("upgraded initial check did not close within bound: closedAt=%d open=%t closes=%d texts=%v",
				closedAt, state.IsOpen(), closes, tt.Texts())
		}
		if tt.MotionPending() {
			t.Fatalf("closed panel left pending frame/timer: anim=%t req=%t timers=%d", tt.Animating(), tt.FrameRequested(), tt.Timers())
		}
	})
}
