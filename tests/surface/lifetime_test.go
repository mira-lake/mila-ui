package surface_test

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/surface"
)

func TestModalFollowsHiddenAndDisabledOwner(t *testing.T) {
	for _, kind := range []string{"surface", "dialog", "alert", "drawer"} {
		for _, name := range []string{"hidden", "disabled", "late-disabled"} {
			t.Run(kind+"/"+name, func(t *testing.T) {
				var hidden, disabled, open bool
				var draft string
				clicks, escapes := 0, 0
				tt := ui.NewTesterWith(func(c *ui.Context) {
					c.OnShortcut(0, ui.KeyEscape, func() { escapes++ })
					ui.Button(c.Key("background"), "Background").OnClick(func() { clicks++ })
					route := ui.Column(c.Key("route")).Hidden(hidden).Disabled(disabled && name == "disabled")
					route.Children(func() {
						ui.Button(c.Key("open"), "Open").OnClick(func() { open = true })
						c.Key("modal")
						body := func() { ui.TextInput(c, &draft).Label("Inside").AutoFocus() }
						switch kind {
						case "surface":
							surface.Surface(c, &open, surface.Options{Label: "Settings"}, nil, body, nil, nil)
						case "dialog":
							surface.Dialog(c, &open, surface.DialogOptions{Title: "Settings"}, body, nil, nil)
						case "alert":
							surface.AlertDialog(c, &open, surface.DialogOptions{Title: "Settings"}, body, nil, nil)
						case "drawer":
							surface.Drawer(c, &open, surface.DrawerOptions{Title: "Settings"}, body, nil, nil)
						}
					})
					if name == "late-disabled" {
						route.Disabled(disabled)
					}
				}, 900, 500, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				if err := tt.Click("Open"); err != nil || !tt.Focused("Inside") {
					t.Fatalf("modal did not open and focus its body: %v", err)
				}
				tt.Type("draft")
				tt.Compose("候補", 1)
				hidden, disabled = name == "hidden", name != "hidden"
				tt.Frame()
				if tt.HasText("Inside") {
					t.Fatal("modal escaped its unavailable owner")
				}
				if active, _ := tt.TextInputActive(); active {
					t.Fatal("unavailable modal still owned text input")
				}
				tt.Key(0, ui.KeyEscape)
				tt.Type("outside")
				if err := tt.Click("Background"); err != nil || clicks != 1 || escapes != 1 || !open || draft != "draft" {
					t.Fatalf("inactive overlay intercepted input or changed host state: clicks=%d, escapes=%d, open=%v, draft=%q, err=%v",
						clicks, escapes, open, draft, err)
				}
				hidden, disabled = false, false
				tt.Frame()
				if !tt.HasText("Inside") {
					t.Fatal("owner restoration did not restore the host-controlled modal")
				}
			})
		}
	}
}

func TestClosedDialogConsumesItsKey(t *testing.T) {
	var open bool
	var draft string
	var draftID uint64
	tt := ui.NewTester(func(c *ui.Context) {
		surface.Dialog(c.Key("settings"), &open, surface.DialogOptions{}, nil, nil, nil)
		draftID = ui.TextInput(c, &draft).Label("Draft").ID()
	}, 600, 400)
	if err := tt.Click("Draft"); err != nil {
		t.Fatal(err)
	}
	tt.Type("abc")
	closedID := draftID
	open = true
	tt.Frame()
	if draftID != closedID {
		t.Fatal("dialog opening changed the next control's identity")
	}
	tt.Key(0, ui.KeyEscape)
	if open || !tt.Focused("Draft") {
		t.Fatal("opening the dialog changed the following control's identity and lost return focus")
	}
}

func TestPopoverWithUnavailableAnchor(t *testing.T) {
	for _, name := range []string{"disabled", "removed", "hidden"} {
		t.Run(name, func(t *testing.T) {
			var open, unavailable bool
			var draft string
			tt := ui.NewTester(func(c *ui.Context) {
				var anchor ui.Element
				if name != "removed" || !unavailable {
					anchor = ui.Button(c.Key("anchor"), "Open").Disabled(name == "disabled" && unavailable).
						Hidden(name == "hidden" && unavailable).OnClick(func() { open = true })
				}
				present := open
				surface.PopoverWith(c.Key("popover"), anchor, &present, surface.PopoverOptions{}, func() {
					ui.TextInput(c, &draft).Label("Popup draft").AutoFocus()
				})
				open = present
				ui.Button(c.Key("fallback"), "Continue")
			}, 600, 400)
			if err := tt.Click("Open"); err != nil || !tt.Focused("Popup draft") {
				t.Fatalf("popover did not take focus: %v", err)
			}
			unavailable = true
			tt.Frame()
			if tt.HasText("Popup draft") || tt.Focused("Popup draft") {
				t.Fatal("popover remained interactive after its anchor became unavailable")
			}
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Continue") {
				t.Fatal("keyboard did not reach the remaining control")
			}
			tt.Key(0, ui.KeyEscape)
			if !open {
				t.Fatal("unavailable popover still owned Escape")
			}
			unavailable = false
			tt.Frame()
			if !open || !tt.HasText("Popup draft") {
				t.Fatal("restoring the anchor did not restore the host-controlled popover")
			}
		})
	}
}

func TestDrawerSettlesExitWhenWindowHides(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		surface.Drawer(c, &open, surface.DrawerOptions{Title: "Settings"}, nil, nil, nil)
	}, 900, 500)
	tt.Advance(time.Second)
	open = false
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Settings"); !ok {
		t.Fatal("visible exit did not start")
	}
	tt.SetWindowHidden(true)
	tt.SetWindowHidden(false)
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Settings"); ok {
		t.Fatal("an interrupted exit was still modal after the window returned")
	}
	// Opening and closing before the clock advances must retire that enter
	// transition as well, so the next open gets its own motion.
	open = true
	tt.Frame()
	open = false
	tt.Frame()
	tt.Advance(time.Second)
	open = true
	tt.Frame()
	tt.Advance(30 * time.Millisecond)
	panel, ok := tt.AccessByRole(ui.RoleDialog, "Settings")
	if !ok || panel.Bounds.X <= 440 {
		t.Fatalf("reopening skipped its enter motion: %+v", panel.Bounds)
	}
}

func TestModalRejectsNaNWidth(t *testing.T) {
	for _, kind := range []string{"dialog", "drawer"} {
		t.Run(kind, func(t *testing.T) {
			defer func() {
				if p := recover(); p != nil {
					t.Errorf("NaN width panicked: %v", p)
				}
			}()
			open := true
			width := float32(math.NaN())
			tt := ui.NewTesterWith(func(c *ui.Context) {
				if kind == "drawer" {
					surface.Drawer(c, &open, surface.DrawerOptions{Title: "Settings", Width: width}, nil, nil, nil)
				} else {
					surface.Dialog(c, &open, surface.DialogOptions{Title: "Settings", Width: width}, nil, nil, nil)
				}
			}, 900, 500, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			panel, ok := tt.AccessByRole(ui.RoleDialog, "Settings")
			want := float32(440)
			if kind == "drawer" {
				want = 460
			}
			if !ok || panel.Bounds.W != want {
				t.Fatalf("NaN width produced %+v, want width %v", panel.Bounds, want)
			}
		})
	}
}

func TestPopoverTracksTransformWithoutMovingItsLeadingEdge(t *testing.T) {
	open, scale := true, float32(1)
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ui.Column(c).Fill().Padding(24).Children(func() {
			anchor := ui.Button(c.Key("trigger"), "Trigger").Width(90).TransformOrigin(0, 0).Scale(scale, 1)
			surface.PopoverWith(c.Key("popup"), anchor, &open, surface.PopoverOptions{
				Placement: surface.PlacementBelowStart, MatchAnchorWidth: true,
			}, func() { ui.Button(c, "Action") })
		})
	}, 600, 400)
	before, ok := tt.AccessByRole(ui.RolePopup, "")
	if !ok || before.Bounds.W != 90 {
		t.Fatalf("initial popover width: %+v", before.Bounds)
	}
	scale = 2
	tt.Frame()
	after, ok := tt.AccessByRole(ui.RolePopup, "")
	if !ok || after.Bounds.W != 180 || after.Bounds.X != before.Bounds.X {
		t.Fatalf("popover did not match the scaled trigger: before=%+v after=%+v", before.Bounds, after.Bounds)
	}
	settled := builds
	tt.Advance(time.Second)
	if builds != settled || tt.FramePending() {
		t.Fatal("stationary scaled anchor kept scheduling frames")
	}
}

func TestPopoverPaddingFitsAvailableWidth(t *testing.T) {
	for _, padding := range []float32{0, 1000, float32(math.Inf(1))} {
		open := true
		tt := ui.NewTester(func(c *ui.Context) {
			anchor := ui.Button(c.Key("trigger"), "Open").Width(25)
			surface.PopoverWith(c, anchor, &open, surface.PopoverOptions{Padding: padding}, func() {
				ui.Text(c, "Item")
			})
		}, 50, 160)
		panel, ok := tt.AccessByRole(ui.RolePopup, "")
		r := panel.Bounds
		if !ok || !(r.W > 0 && r.X >= 0 && r.X+r.W <= 50) {
			t.Errorf("padding %v escaped the viewport: %+v", padding, r)
		}
	}
}

func TestDialogCloseFitsNarrowViewport(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		open := true
		tt := ui.NewTester(func(c *ui.Context) {
			surface.Dialog(c, &open, surface.DialogOptions{Title: "Settings"}, nil, nil, nil)
		}, 40, 160)
		tt.SetLocale("en")
		tt.SetDirection(direction)
		r, ok := tt.Find("Close dialog")
		if !ok || r.W != 28 || r.X < 0 || r.X+r.W > 40 {
			t.Fatalf("direction %v: close control outside the narrow dialog: %+v", direction, r)
		}
		if err := tt.Click("Close dialog"); err != nil || open {
			t.Fatalf("direction %v: close did not work: open=%v, err=%v", direction, open, err)
		}
	}
}

func TestDrawerFooterFitsShortViewport(t *testing.T) {
	open, applied := true, false
	tt := ui.NewTesterWith(func(c *ui.Context) {
		surface.Drawer(c, &open, surface.DrawerOptions{
			Title: "Workspace preferences", Description: "Configure navigation, shortcuts and workspace preferences.",
		}, func() { ui.Text(c, "Workspace") }, func() {
			ui.Button(c, "Apply").Height(28).OnClick(func() { applied = true })
		}, nil)
	}, 170, 110, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	action, ok := tt.AccessByRole(ui.RoleButton, "Apply")
	r := action.Bounds
	if !ok || r.H != 28 || r.Y < 0 || r.Y+r.H > 110 {
		t.Fatalf("footer action outside the drawer: %+v", r)
	}
	if err := tt.Click("Apply"); err != nil || !applied {
		t.Fatalf("footer action could not be activated: %v", err)
	}
}

func TestDrawerExitDoesNotFollowReplacementOpenState(t *testing.T) {
	first, second := true, false
	open := &first
	tt := ui.NewTester(func(c *ui.Context) {
		surface.Drawer(c.Key("drawer"), open, surface.DrawerOptions{Title: "Settings"}, nil, nil, nil)
	}, 900, 500)
	tt.Advance(time.Second)
	if !tt.HasText("Settings") {
		t.Fatal("initial drawer did not open")
	}
	open = &second
	tt.Frame()
	if tt.HasText("Settings") || !first || second {
		t.Fatal("replacing the model kept the outgoing drawer active or changed host state")
	}
}
