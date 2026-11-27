package floatingpanel_test

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/floatingpanel"
)

func TestPanelRetiresWhenItsAnchorLeavesView(t *testing.T) {
	for _, cause := range []string{"clipped", "outside window", "hidden", "unmounted", "disabled", "zero width"} {
		t.Run(cause, func(t *testing.T) {
			var state floatingpanel.State
			var anchor, fallback ui.Handle
			unavailable := false
			closes, builds := 0, 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				ui.Button(c, "Outside").Bind(&fallback)
				floatingpanel.Panel(c.Key("panel"), &state, floatingpanel.PanelOptions{
					Title: "Editor", FallbackFocus: &fallback, OnClose: func() { closes++ },
				}, func() { ui.Button(c, "Inside").AutoFocus() }, nil)
				// The positioning anchor can be on a different route built after the panel.
				if unavailable && cause == "unmounted" {
					return
				}
				y := float32(8)
				if unavailable && cause == "clipped" {
					y = 52
				}
				x := float32(40)
				if unavailable && cause == "outside window" {
					x = 520
				}
				route := ui.Box(c.Key("route")).Absolute().Left(x).Top(60).Size(120, 50).Clip()
				route.Children(func() {
					row := ui.Box(c).Absolute().Top(y).Size(90, 25).Bind(&anchor)
					if unavailable && cause == "zero width" {
						row.Width(0)
					}
				})
				route.Hidden(unavailable && cause == "hidden").Disabled(unavailable && cause == "disabled")
			}, 480, 320)
			state.Open(&anchor)
			state.SetDraft("Unsaved")
			tt.Frame()
			tt.Advance(time.Second)
			if !state.IsOpen() || !tt.Focused("Inside") {
				t.Fatal("visible anchor did not open its panel")
			}
			unavailable = true
			tt.Frame()
			if state.IsOpen() || closes != 1 || !tt.Focused("Outside") || state.Draft() != "Unsaved" || tt.HasText("Inside") {
				t.Fatalf("after anchor loss: open=%t closes=%d fallback=%t draft=%q texts=%v",
					state.IsOpen(), closes, tt.Focused("Outside"), state.Draft(), tt.Texts())
			}
			idle := builds
			tt.Advance(time.Second)
			if builds != idle || tt.FramePending() {
				t.Fatalf("retirement scheduled %d more builds, pending=%t", builds-idle, tt.FramePending())
			}
			unavailable = false
			tt.Frame()
			if state.IsOpen() || closes != 1 || !tt.Focused("Outside") {
				t.Fatal("returning anchor reopened the panel or stole focus")
			}
		})
	}
}

func TestPanelTracksAnchorUntilItScrollsFullyOutOfView(t *testing.T) {
	var state floatingpanel.State
	var anchor ui.Handle
	var scroll ui.ScrollState
	closes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Scroll(c).Size(200, 100).TrackScroll(&scroll).Children(func() {
			ui.Box(c).Height(40).Shrink(0).Bind(&anchor)
			ui.Box(c).Height(400).Shrink(0)
		})
		floatingpanel.Panel(c, &state, floatingpanel.PanelOptions{
			Title: "Edit", ReduceMotion: true, OnClose: func() { closes++ },
		}, nil, nil)
	}, 480, 320)
	for _, resize := range []bool{false, true} {
		closes = 0
		scroll.Y = 0
		state.Open(&anchor)
		tt.Frame()
		scroll.Y = 20
		tt.Frame()
		if !state.IsOpen() || closes != 0 {
			t.Fatal("partly visible anchor dismissed the panel")
		}
		scroll.Y = 80
		if resize {
			tt.SetSize(440, 300)
		} else {
			tt.Frame()
		}
		if state.IsOpen() || closes != 1 {
			t.Fatalf("scrolled-away anchor: resize=%t open=%t closes=%d", resize, state.IsOpen(), closes)
		}
	}
}

func TestPanelRetiresUnavailableOwner(t *testing.T) {
	for _, cause := range []string{"disabled", "late disable", "hidden", "unmounted", "replaced"} {
		t.Run(cause, func(t *testing.T) {
			var a, b floatingpanel.State
			state := &a
			unavailable, closes := false, 0
			a.Open(nil)
			a.SetDraft("Host draft")
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Button(c, "Outside").Size(100, 28)
				if unavailable && cause == "unmounted" {
					return
				}
				route := ui.Column(c).Size(400, 200).
					Disabled(unavailable && cause == "disabled").Hidden(unavailable && cause == "hidden")
				route.Children(func() {
					floatingpanel.Panel(c.Key("editor"), state, floatingpanel.PanelOptions{
						Title: "Editor", ReduceMotion: true, OnClose: func() { closes++ },
					}, nil, nil)
				})
				if cause == "late disable" {
					route.Disabled(unavailable)
				}
			}, 640, 400)
			if _, ok := tt.AccessByRole(ui.RoleDialog, "Editor"); !ok || !a.IsOpen() {
				t.Fatal("initial panel did not open")
			}
			unavailable = true
			if cause == "replaced" {
				state = &b
				b.Open(nil)
			}
			tt.Frame()
			if a.IsOpen() || closes != 1 || a.Draft() != "Host draft" {
				t.Fatalf("retirement left open=%v, closes=%d, draft=%q", a.IsOpen(), closes, a.Draft())
			}
			if cause == "replaced" {
				if !b.IsOpen() {
					t.Fatal("replacement panel did not open")
				}
				state = &a
			} else if err := tt.Click("Outside"); err != nil {
				t.Fatalf("retired panel still blocks focus: %v", err)
			}
			unavailable = false
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleDialog, "Editor"); ok || a.IsOpen() || b.IsOpen() {
				t.Fatal("retired session reopened when the call site returned")
			}
		})
	}
}

func TestPanelNonFiniteWidthUsesDefault(t *testing.T) {
	var state floatingpanel.State
	state.Open(nil)
	width := float32(0)
	tt := ui.NewTester(func(c *ui.Context) {
		floatingpanel.Panel(c, &state, floatingpanel.PanelOptions{Title: "Editor", Width: width, ReduceMotion: true}, nil, nil)
	}, 640, 400)
	for _, invalid := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		width = float32(invalid)
		tt.Frame()
		got, ok := tt.AccessByRole(ui.RoleDialog, "Editor")
		if !ok || got.Bounds.W != 360 || got.Bounds.X < 0 || got.Bounds.X+got.Bounds.W > 640 {
			t.Fatalf("width %v: panel bounds %+v", width, got.Bounds)
		}
	}
}

func TestPanelDismissalChecksLateAncestorDisable(t *testing.T) {
	for _, action := range []string{"close button", "backdrop", "Escape"} {
		t.Run(action, func(t *testing.T) {
			for _, lateDisabled := range []bool{false, true} {
				var state floatingpanel.State
				var fallback ui.Handle
				disabled, closes := false, 0
				tt := ui.NewTester(func(c *ui.Context) {
					ui.Button(c.Key("fallback"), "Fallback").Bind(&fallback)
					parent := ui.Column(c).Size(400, 200)
					parent.Children(func() {
						floatingpanel.Panel(c, &state, floatingpanel.PanelOptions{
							Title: "Editor", ShowCloseButton: true, ReduceMotion: true,
							FallbackFocus: &fallback, OnClose: func() { closes++ },
						}, func() { ui.Button(c, "Inside").AutoFocus() }, nil)
					})
					parent.Disabled(disabled)
				}, 640, 400)
				tt.SetLocale("en")
				state.Open(nil)
				tt.Frame()
				if !tt.Focused("Inside") {
					t.Fatal("panel did not take focus")
				}
				if action == "Escape" {
					disabled = lateDisabled
					tt.Key(0, ui.KeyEscape)
				} else {
					x, y := float32(5), float32(395)
					if action == "close button" {
						r, ok := tt.Find("Close panel")
						if !ok {
							t.Fatal("missing panel close button")
						}
						x, y = r.X+r.W/2, r.Y+r.H/2
					}
					tt.Press(x, y)
					disabled = lateDisabled
					tt.Release(x, y)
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
			unavailable := false
			tt := ui.NewTester(func(c *ui.Context) {
				route := ui.Column(c).Size(400, 200)
				route.Children(func() {
					floatingpanel.TextPanel(c, &state, source, floatingpanel.TextPanelOptions{
						PanelOptions: floatingpanel.PanelOptions{
							Title: "Edit", ReduceMotion: true, OnClose: func() { closes++ },
						},
						ConfirmUnchanged: true,
						OnConfirm:        func(floatingpanel.Change) error { confirms++; return nil },
					})
				})
				route.Disabled(unavailable && cause == "late disable").Hidden(unavailable && cause == "route hidden")
			}, 640, 400)
			tt.SetLocale("en")
			tt.Type("Pending")
			release := pressAction(t, tt, "Save")
			unavailable = true
			windowHidden := cause == "window hidden"
			if windowHidden {
				tt.SetWindowHidden(true)
				tt.SetWindowHidden(false)
			}
			release()
			if confirms != 0 || state.Draft() != "Pending" || state.IsOpen() != windowHidden {
				t.Fatalf("release: confirms=%d draft=%q open=%v", confirms, state.Draft(), state.IsOpen())
			}
			if windowHidden && closes != 0 || !windowHidden && closes != 1 {
				t.Fatalf("unexpected close count %d", closes)
			}
		})
	}
}
