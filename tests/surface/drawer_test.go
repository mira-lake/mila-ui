package surface_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/surface"
)

func TestDrawerPresentationAndRetainedDraft(t *testing.T) {
	open := false
	draft := ""
	var scroll ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Button(c, "Open").OnClick(func() { open = true })
		c.Key("drawer")
		surface.Drawer(c, &open, surface.DrawerOptions{Title: "Preferences"}, func() { input.Input(c, &draft, input.InputOptions{Label: "Name"}).AutoFocus() }, func() { ui.Button(c, "Done").OnClick(func() { open = false }) }, &scroll)
	}, 1000, 700)
	tt.Click("Open")
	tt.Advance(time.Second)
	if !tt.Focused("Name") {
		t.Fatal("initial focus")
	}
	tt.Type("Retained draft")
	tt.Key(0, ui.KeyEscape)
	if open {
		t.Fatal("Escape did not notify host")
	}
	tt.Advance(40 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Preferences"); !ok {
		t.Fatal("exit disappeared immediately")
	}
	if tt.Focused("Open") {
		t.Fatal("exit released modal focus too soon")
	}
	open = true
	tt.Frame()
	tt.Advance(time.Second)
	if draft != "Retained draft" {
		t.Fatal("draft lost during reversal")
	}
	open = false
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Preferences"); ok {
		t.Fatal("closed modal retained")
	}
	if !tt.Focused("Open") {
		t.Fatal("focus did not return")
	}
}

func TestDrawerEdgesAndFixedRegions(t *testing.T) {
	for _, side := range []surface.DrawerSide{surface.DrawerRight, surface.DrawerLeft} {
		for _, w := range []int{390, 1000} {
			t.Run(fmt.Sprint(side, w), func(t *testing.T) {
				open := false
				var scroll ui.ScrollState
				tt := ui.NewTester(func(c *ui.Context) {
					c.Key("drawer")
					surface.Drawer(c, &open, surface.DrawerOptions{Title: "Reading", Side: side}, func() {
						for i := range 30 {
							ui.Button(c, fmt.Sprintf("Row %d", i))
						}
					}, func() { ui.Button(c, "Done") }, &scroll)
				}, w, 620)
				open = true
				tt.Frame()
				tt.Advance(time.Second)
				panel, _ := tt.AccessByRole(ui.RoleDialog, "Reading")
				expected := float32(460)
				if w < 720 {
					expected = float32(w)
				}
				if panel.Bounds.W != expected || panel.Bounds.H != 620 {
					t.Fatalf("geometry %+v", panel.Bounds)
				}
				if side == surface.DrawerLeft && panel.Bounds.X != 0 || side == surface.DrawerRight && panel.Bounds.X != float32(w)-expected {
					t.Fatalf("edge %+v", panel.Bounds)
				}
				before, ok := tt.Find("Done")
				if !ok {
					t.Fatal("fixed footer missing")
				}
				for range 32 {
					tt.Key(0, ui.KeyTab)
				}
				after, ok := tt.Find("Done")
				if !ok {
					t.Fatal("fixed footer disappeared")
				}
				if before != after {
					t.Fatalf("footer moved: %+v %+v", before, after)
				}
			})
		}
	}
}

func TestDrawerLifecycleIsolationAndReducedMotion(t *testing.T) {
	open := [2]bool{}
	values := [2]string{"First", "Second"}
	mounted := true
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		if !mounted {
			return
		}
		for i := range 2 {
			c.Key(i)
			surface.Drawer(c, &open[i], surface.DrawerOptions{Title: fmt.Sprint("Panel", i)}, func() { input.Input(c, &values[i], input.InputOptions{Label: fmt.Sprint("Value", i)}) }, nil, nil)
		}
	}, 1000, 700)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	open[0] = true
	tt.Frame()
	panel, ok := tt.AccessByRole(ui.RoleDialog, "Panel0")
	if !ok || panel.Bounds.X != 540 {
		t.Fatalf("reduced motion did not settle: %+v", panel)
	}
	values[0] = "Updated"
	tt.Frame()
	if values[1] != "Second" {
		t.Fatal("instances shared values")
	}
	open[0] = false
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Panel0"); ok {
		t.Fatal("reduced exit retained modal")
	}
	tt.SetPreferences(ui.Preferences{})
	open[1] = true
	tt.Frame()
	tt.Advance(time.Second)
	tt.SetSize(390, 540)
	panel, _ = tt.AccessByRole(ui.RoleDialog, "Panel1")
	if panel.Bounds.W != 390 || panel.Bounds.X != 0 {
		t.Fatalf("resize: %+v", panel)
	}
	tt.SetWindowHidden(true)
	open[1] = false
	tt.SetWindowHidden(false)
	tt.Advance(time.Second)
	mounted = false
	tt.Frame()
	tt.Advance(time.Second)
	before := builds
	tt.Advance(time.Second)
	if builds != before || tt.FramePending() {
		t.Fatal("removed drawer kept refreshing")
	}
	mounted = true
	open[0] = true
	open[1] = false
	tt.Frame()
	tt.Advance(time.Second)
	if values[0] != "Updated" {
		t.Fatal("remount cleared host value")
	}
}

func TestDrawerContinuousRetargetAndBackdrop(t *testing.T) {
	open := false
	clicks := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Button(c, "Underlying").OnClick(func() { clicks++ })
		c.Key("drawer")
		surface.Drawer(c, &open, surface.DrawerOptions{Title: "Panel"}, nil, nil, nil)
	}, 1000, 700)
	open = true
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	first, _ := tt.AccessByRole(ui.RoleDialog, "Panel")
	if first.Bounds.X <= 540 || first.Bounds.X >= 1000 {
		t.Fatalf("no intermediate entrance: %+v", first.Bounds)
	}
	open = false
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	leaving, _ := tt.AccessByRole(ui.RoleDialog, "Panel")
	open = true
	tt.Frame()
	reversed, _ := tt.AccessByRole(ui.RoleDialog, "Panel")
	// Frame advances the native clock; allow continued velocity over that frame.
	if math.Abs(float64(reversed.Bounds.X-leaving.Bounds.X)) > 35 {
		t.Fatalf("reversal jumped: %+v %+v", leaving.Bounds, reversed.Bounds)
	}
	tt.Advance(time.Second)
	tt.ClickAt(20, 20)
	if open || clicks != 0 {
		t.Fatal("backdrop did not consume initiating click")
	}
	tt.Advance(60 * time.Millisecond)
	tt.ClickAt(20, 20)
	if clicks != 0 {
		t.Fatal("exit clicked through")
	}
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Panel"); ok {
		t.Fatal("invisible modal retained")
	}
	if tt.FramePending() {
		t.Fatal("animation kept refreshing at rest")
	}
}
