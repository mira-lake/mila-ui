package surface_test

import (
	"fmt"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDrawerPresentationAndRetainedDraft(t *testing.T) {
	open := false
	draft := ""
	var scroll ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Button(c, "Open").OnClick(func() { open = true })
		c.Key("drawer")
		surface.Drawer(c, &open, surface.DrawerOptions{Title: "Preferences"}, func() { input.Input(c, &draft, input.Options{Label: "Name"}).AutoFocus() }, func() { ui.Button(c, "Done").OnClick(func() { open = false }) }, &scroll)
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
			surface.Drawer(c, &open[i], surface.DrawerOptions{Title: fmt.Sprint("Panel", i)}, func() { input.Input(c, &values[i], input.Options{Label: fmt.Sprint("Value", i)}) }, nil, nil)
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
	tt.Advance(60 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Panel1"); !ok {
		t.Fatal("drawer did not resume its exit after the window was shown")
	}
	mounted = false
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Panel1"); ok {
		t.Fatal("removed drawer finished its exit on screen")
	}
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
	if tt.FramePending() {
		t.Fatal("settled open drawer kept refreshing")
	}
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

	open = true
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	panel, ok := tt.AccessByRole(ui.RoleDialog, "Panel")
	if !ok || panel.Bounds.X != 540 {
		t.Fatalf("enabling reduced motion did not settle entrance: %+v", panel.Bounds)
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("drawer kept refreshing after enabling reduced motion")
	}
}

func TestDrawerRetainsTopModalWhenEarlierOneCloses(t *testing.T) {
	open := [2]bool{}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Button(c, "Open first").OnClick(func() { open[0] = true })
		c.Key("first")
		surface.Drawer(c, &open[0], surface.DrawerOptions{Title: "First"}, func() {
			ui.Button(c, "Open second").OnClick(func() { open[1] = true })
		}, nil, nil)
		c.Key("second")
		surface.Drawer(c, &open[1], surface.DrawerOptions{Title: "Second"}, func() {
			ui.Button(c, "Inspect").AutoFocus()
			ui.Button(c, "Continue")
		}, nil, nil)
	}, 1000, 700)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	if err := tt.Click("Open first"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Open second"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Continue") {
		t.Fatal("second drawer did not take keyboard focus")
	}
	open[0] = false
	tt.Frame()
	if !tt.Focused("Continue") {
		t.Fatal("focus changed in the second drawer when the first closed")
	}
	tt.Key(0, ui.KeyEscape)
	if open[1] {
		t.Fatal("Escape did not close the remaining drawer")
	}
}

func TestDrawerClosedDoesNotAffectHostLayout(t *testing.T) {
	open := false
	mounted := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Gap(16).Children(func() {
			ui.Button(c, "Open")
			if mounted {
				c.Key("drawer")
				surface.Drawer(c, &open, surface.DrawerOptions{}, nil, nil, nil)
			}
			c.Key("next")
			ui.Button(c, "Next")
		})
	}, 1000, 700)
	before, ok := tt.Find("Next")
	if !ok {
		t.Fatal("missing host button")
	}
	mounted = true
	tt.Frame()
	after, ok := tt.Find("Next")
	if !ok || after != before {
		t.Fatalf("closed drawer changed host layout: before %+v, after %+v", before, after)
	}
}

func TestDrawerCloseFitsNarrowViewport(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		c.Key("drawer")
		surface.Drawer(c, &open, surface.DrawerOptions{Title: "Reading preferences"}, nil, nil, nil)
	}, 40, 420)
	tt.SetLocale("en")
	tt.Advance(time.Second)
	close, ok := tt.Find("Close panel")
	if !ok || close.X < 0 || close.X+close.W > 40 || close.W != 28 {
		t.Fatalf("close control does not fit the viewport: %+v, found %v", close, ok)
	}
	tt.ClickAt(close.X+close.W/2, close.Y+close.H/2)
	if open {
		t.Fatal("visible close control did not dismiss the drawer")
	}
}

func TestDrawerEntersFromLogicalEdgeInRTL(t *testing.T) {
	for _, tc := range []struct {
		name     string
		side     surface.DrawerSide
		settledX float32
	}{
		{"trailing", surface.DrawerRight, 0},
		{"leading", surface.DrawerLeft, 540},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := true
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Direction(ui.RightToLeft).Children(func() {
					c.Key("drawer")
					surface.Drawer(c, &open, surface.DrawerOptions{Title: "Panel", Side: tc.side}, nil, nil, nil)
				})
			}, 1000, 700)
			tt.Advance(60 * time.Millisecond)
			panel, ok := tt.AccessByRole(ui.RoleDialog, "Panel")
			delta := panel.Bounds.X - tc.settledX
			if !ok || (tc.side == surface.DrawerRight && delta >= 0) || (tc.side == surface.DrawerLeft && delta <= 0) {
				t.Fatalf("drawer entered from the wrong side of x=%g: %+v, found %v", tc.settledX, panel.Bounds, ok)
			}
			tt.Advance(time.Second)
			panel, ok = tt.AccessByRole(ui.RoleDialog, "Panel")
			if !ok || panel.Bounds.X != tc.settledX {
				t.Fatalf("settled panel at wrong edge: %+v, found %v", panel.Bounds, ok)
			}
		})
	}
}

func TestOLEDDrawerBorderFacesExposedCanvas(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		width                 int
		panelWidth            float32
		side                  surface.DrawerSide
		rtl, legacy, expanded bool
	}{
		{name: "trailing", width: 1000},
		{name: "leading", width: 1000, side: surface.DrawerLeft},
		{name: "rtl-trailing", width: 1000, rtl: true},
		{name: "rtl-leading", width: 1000, side: surface.DrawerLeft, rtl: true},
		{name: "narrow", width: 390},
		{name: "clamped", width: 1000, panelWidth: 1500},
		{name: "surface-trailing", width: 1000, legacy: true},
		{name: "surface-rtl", width: 1000, legacy: true, rtl: true},
		{name: "surface-narrow", width: 390, legacy: true},
		{name: "surface-expanded", width: 1000, legacy: true, expanded: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := true
			mode := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(mode.Theme)
				host := ui.Column(c)
				if tc.rtl {
					host.Direction(ui.RightToLeft)
				}
				host.Children(func() {
					if tc.legacy {
						surface.Surface(c, &open, surface.Options{Label: "Panel", Drawer: true, Expanded: tc.expanded}, nil, nil, nil, nil)
					} else {
						surface.Drawer(c, &open, surface.DrawerOptions{Title: "Panel", Side: tc.side, Width: tc.panelWidth}, nil, nil, nil)
					}
				})
			}, tc.width, 620)
			tt.Advance(time.Second)
			panel, ok := tt.AccessByRole(ui.RoleDialog, "Panel")
			if !ok {
				t.Fatal("drawer missing")
			}
			b := panel.Bounds
			black := color.RGBA{A: 255}
			ink := mode.Theme.Border
			seam := color.RGBA{R: ink.R, G: ink.G, B: ink.B, A: 255}
			left, right := int(b.X), int(b.X+b.W)-1
			for _, x := range []int{left, left + 1, right - 1, right} {
				want := black
				if (x == left && left > 0) || (x == right && right < tc.width-1) {
					want = seam
				}
				if got := tt.Image().RGBAAt(x, 300); got != want {
					t.Errorf("panel %v: pixel (%d,300) = %v, want %v", b, x, got, want)
				}
			}
			for _, y := range []int{0, 619} {
				if got := tt.Image().RGBAAt((left+right)/2, y); got != black {
					t.Errorf("unexpected outside edge at y=%d: %v", y, got)
				}
			}
		})
	}
}

func TestDrawerScrimModesAndOutsideDismiss(t *testing.T) {
	bg := ui.RGB(200, 160, 120)
	sample := func(scrim surface.DrawerScrim) (color.RGBA, bool, int) {
		open := false
		clicks := 0
		tt := ui.NewTesterWith(func(c *ui.Context) {
			ui.Column(c).Fill().Background(bg).Children(func() {
				ui.Button(c, "Behind").Absolute().Left(140).Top(270).Size(120, 60).OnClick(func() { clicks++ })
				c.Key("drawer")
				surface.Drawer(c, &open, surface.DrawerOptions{Title: "Appearance", Scrim: scrim}, nil, nil, nil)
			})
		}, 1000, 620, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		behind, ok := tt.AccessByRole(ui.RoleButton, "Behind")
		if !ok {
			t.Fatal("missing Behind button")
		}
		clickX, clickY := behind.Bounds.X+behind.Bounds.W/2, behind.Bounds.Y+behind.Bounds.H/2
		// Confirm the exact target coordinate triggers Behind while the drawer is closed.
		tt.ClickAt(clickX, clickY)
		if clicks != 1 {
			t.Fatalf("closed-drawer click at (%.1f,%.1f) did not trigger Behind: clicks=%d", clickX, clickY, clicks)
		}
		open = true
		tt.Frame()
		panel, ok := tt.AccessByRole(ui.RoleDialog, "Appearance")
		if !ok || clickX >= panel.Bounds.X {
			t.Fatalf("Behind button (%+v) is not inside the exposed scrim left of drawer (%+v)", behind.Bounds, panel.Bounds)
		}
		px := tt.Image().RGBAAt(60, 300)
		// Clicking the exact Behind coordinate while open must dismiss the drawer without clicking through.
		tt.ClickAt(clickX, clickY)
		return px, open, clicks - 1
	}

	pxDefault, openDefault, clicksDefault := sample(surface.DrawerScrimDefault)
	pxSubtle, openSubtle, clicksSubtle := sample(surface.DrawerScrimSubtle)
	pxTrans, openTrans, clicksTrans := sample(surface.DrawerScrimTransparent)

	wantUntinted := color.RGBA{R: bg.R, G: bg.G, B: bg.B, A: 255}
	if pxTrans != wantUntinted {
		t.Fatalf("transparent scrim altered canvas color: got %v want %v", pxTrans, wantUntinted)
	}
	if pxSubtle.R <= pxDefault.R || pxSubtle.R >= pxTrans.R {
		t.Fatalf("expected default (%v) < subtle (%v) < transparent (%v)", pxDefault, pxSubtle, pxTrans)
	}
	if openDefault || openSubtle || openTrans || clicksDefault != 0 || clicksSubtle != 0 || clicksTrans != 0 {
		t.Fatalf("outside click did not dismiss without click-through: open=(%v,%v,%v) clicks=(%d,%d,%d)",
			openDefault, openSubtle, openTrans, clicksDefault, clicksSubtle, clicksTrans)
	}
}

func TestDarkDrawerInnerEdgeSeam(t *testing.T) {
	dark := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tok := dark.Tokens()
	wantSeam := color.RGBA{R: tok.Border.Floating.R, G: tok.Border.Floating.G, B: tok.Border.Floating.B, A: 255}
	for _, tc := range []struct {
		name string
		side surface.DrawerSide
		rtl  bool
	}{
		{"right", surface.DrawerRight, false},
		{"left", surface.DrawerLeft, false},
		{"rtl-right", surface.DrawerRight, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := true
			tt := ui.NewTesterWith(func(c *ui.Context) {
				theme.Adopt(c, dark)
				host := ui.Column(c).Fill().Background(tok.Surface.Canvas)
				if tc.rtl {
					host.Direction(ui.RightToLeft)
				}
				host.Children(func() {
					c.Key("drawer")
					surface.Drawer(c, &open, surface.DrawerOptions{
						Title: "Panel", Side: tc.side, Scrim: surface.DrawerScrimTransparent,
					}, nil, nil, nil)
				})
			}, 1000, 620, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			panel, ok := tt.AccessByRole(ui.RoleDialog, "Panel")
			if !ok {
				t.Fatal("drawer missing")
			}
			edgeX := int(panel.Bounds.X)
			if panel.Bounds.X == 0 {
				edgeX = int(panel.Bounds.X+panel.Bounds.W) - 1
			}
			got := tt.Image().RGBAAt(edgeX, 300)
			dr, dg, db := int(got.R)-int(wantSeam.R), int(got.G)-int(wantSeam.G), int(got.B)-int(wantSeam.B)
			if max(dr, dg, db) > 1 || min(dr, dg, db) < -1 {
				t.Fatalf("dark drawer inner edge at x=%d = %v, want %v", edgeX, got, wantSeam)
			}
		})
	}
}

func TestDrawerOptionReduceMotionAndMidFlightToggle(t *testing.T) {
	open := false
	reduce := true
	tt := ui.NewTester(func(c *ui.Context) {
		c.Key("drawer")
		surface.Drawer(c, &open, surface.DrawerOptions{
			Title:        "Settings",
			ReduceMotion: reduce,
		}, nil, nil, nil)
	}, 1000, 700)

	// Explicit ReduceMotion: true opens and closes immediately without system preference.
	open = true
	tt.Frame()
	panel, ok := tt.AccessByRole(ui.RoleDialog, "Settings")
	if !ok || panel.Bounds.X != 540 || tt.FramePending() {
		t.Fatalf("explicit ReduceMotion open did not settle immediately: found=%v bounds=%+v pending=%v", ok, panel.Bounds, tt.FramePending())
	}
	open = false
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Settings"); ok || tt.FramePending() {
		t.Fatalf("explicit ReduceMotion close did not settle immediately: present=%v pending=%v", ok, tt.FramePending())
	}

	// Default motion animates; enabling ReduceMotion mid-open settles immediately.
	reduce = false
	open = true
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	midOpen, ok := tt.AccessByRole(ui.RoleDialog, "Settings")
	if !ok || midOpen.Bounds.X <= 540 || midOpen.Bounds.X >= 1000 {
		t.Fatalf("default motion did not show intermediate open frame: found=%v bounds=%+v", ok, midOpen.Bounds)
	}
	reduce = true
	tt.Frame()
	settledOpen, ok := tt.AccessByRole(ui.RoleDialog, "Settings")
	if !ok || settledOpen.Bounds.X != 540 || tt.FramePending() {
		t.Fatalf("toggling ReduceMotion mid-open did not converge immediately: found=%v bounds=%+v pending=%v", ok, settledOpen.Bounds, tt.FramePending())
	}

	// Default exit animates; enabling ReduceMotion mid-close settles immediately.
	reduce = false
	tt.Frame()
	open = false
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Settings"); !ok {
		t.Fatal("default exit disappeared without animating")
	}
	reduce = true
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Settings"); ok || tt.FramePending() {
		t.Fatalf("toggling ReduceMotion mid-close did not converge immediately: present=%v pending=%v", ok, tt.FramePending())
	}

	// System reduced-motion preference also converges immediately when option is false.
	reduce = false
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	open = true
	tt.Frame()
	sysOpen, ok := tt.AccessByRole(ui.RoleDialog, "Settings")
	if !ok || sysOpen.Bounds.X != 540 || tt.FramePending() {
		t.Fatalf("system reduced motion open did not settle immediately: found=%v bounds=%+v pending=%v", ok, sysOpen.Bounds, tt.FramePending())
	}
	open = false
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Settings"); ok || tt.FramePending() {
		t.Fatalf("system reduced motion close did not settle immediately: present=%v pending=%v", ok, tt.FramePending())
	}
}
