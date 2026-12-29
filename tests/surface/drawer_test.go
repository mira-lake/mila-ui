package surface_test

import (
	"fmt"
	"image/color"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDrawerPresentationAndRetainedDraft(t *testing.T) {
	open := ui.NewSignal(false)
	draft := ui.NewSignal("")
	configured := 0
	scroll := ui.NewScrollState()
	tt := testkit.New(t, func() {
		ui.Button("Open").OnClick(func() { open.Set(true) })
		surface.Drawer(open, surface.DrawerOptions{
			Title:     prop.Str("Preferences"),
			Configure: func(ui.Element) { configured++ },
		}, func() {
			ui.TextInput(draft).Label("Name").AutoFocus()
		}, func() {
			ui.Button("Done").OnClick(func() { open.Set(false) })
		}, scroll)
	}, testkit.WithSize(1000, 700))

	tt.MustClick("Open")
	tt.SettleMotion(2 * time.Second)
	if !tt.Focused("Name") {
		t.Fatal("initial focus")
	}
	tt.Type("Retained draft")
	tt.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("Escape did not notify host")
	}
	tt.Advance(40 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Preferences"); !ok {
		t.Fatal("exit disappeared immediately")
	}
	if tt.Focused("Open") {
		t.Fatal("exit released modal focus too soon")
	}
	open.Set(true)
	tt.Frame()
	tt.SettleMotion(2 * time.Second)
	if configured != 1 {
		t.Fatalf("Configure called %d times across exit reversal, want 1", configured)
	}
	if draft.Peek() != "Retained draft" {
		t.Fatal("draft lost during reversal")
	}
	open.Set(false)
	tt.Frame()
	tt.SettleMotion(2 * time.Second)
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Preferences"); ok {
		t.Fatal("closed modal retained")
	}
	if !tt.Focused("Open") {
		t.Fatal("focus did not return")
	}
	tt.MustClick("Open")
	tt.SettleMotion(2 * time.Second)
	if configured != 2 {
		t.Fatalf("Configure called %d times after remount, want 2", configured)
	}
}

func TestDrawerEdgesAndFixedRegions(t *testing.T) {
	for _, side := range []surface.DrawerSide{surface.DrawerRight, surface.DrawerLeft} {
		for _, w := range []float32{390, 1000} {
			t.Run(fmt.Sprint(side, w), func(t *testing.T) {
				open := ui.NewSignal(false)
				scroll := ui.NewScrollState()
				tt := testkit.New(t, func() {
					surface.Drawer(open, surface.DrawerOptions{Title: prop.Str("Reading"), Side: side}, func() {
						for i := range 30 {
							ui.Button(fmt.Sprintf("Row %d", i))
						}
					}, func() {
						ui.Button("Done")
					}, scroll)
				}, testkit.WithSize(w, 620))

				open.Set(true)
				tt.Frame()
				tt.SettleMotion(2 * time.Second)
				panel := tt.MustAccessByRole(ui.RoleDialog, "Reading")
				expected := float32(460)
				if w < 720 {
					expected = w
				}
				if panel.Bounds.W != expected || panel.Bounds.H != 620 {
					t.Fatalf("geometry %+v", panel.Bounds)
				}
				if side == surface.DrawerLeft && panel.Bounds.X != 0 || side == surface.DrawerRight && panel.Bounds.X != w-expected {
					t.Fatalf("edge %+v", panel.Bounds)
				}
				before := tt.MustFind("Done")
				for range 32 {
					tt.Key(0, ui.KeyTab)
				}
				after := tt.MustFind("Done")
				if before != after {
					t.Fatalf("footer moved: %+v %+v", before, after)
				}
			})
		}
	}
}

func TestDrawerLifecycleIsolationAndReducedMotion(t *testing.T) {
	open := [2]*ui.Signal[bool]{ui.NewSignal(false), ui.NewSignal(false)}
	values := [2]*ui.Signal[string]{ui.NewSignal("First"), ui.NewSignal("Second")}
	mounted := ui.NewSignal(true)
	tt := testkit.New(t, func() {
		ui.Show(mounted, func() {
			for i := range 2 {
				surface.Drawer(open[i], surface.DrawerOptions{Title: prop.Str(fmt.Sprint("Panel", i))}, func() {
					ui.TextInput(values[i]).Label(fmt.Sprint("Value", i))
				}, nil, nil)
			}
		})
	}, testkit.WithSize(1000, 700))

	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	open[0].Set(true)
	tt.Frame()
	panel, ok := tt.AccessByRole(ui.RoleDialog, "Panel0")
	if !ok || panel.Bounds.X != 540 {
		t.Fatalf("reduced motion did not settle: %+v", panel)
	}
	values[0].Set("Updated")
	tt.Frame()
	if values[1].Peek() != "Second" {
		t.Fatal("instances shared values")
	}
	open[0].Set(false)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Panel0"); ok {
		t.Fatal("reduced exit retained modal")
	}
	tt.SetPreferences(ui.Preferences{})
	open[1].Set(true)
	tt.Frame()
	tt.SettleMotion(2 * time.Second)
	tt.Resize(390, 540)
	panel = tt.MustAccessByRole(ui.RoleDialog, "Panel1")
	if panel.Bounds.W != 390 || panel.Bounds.X != 0 {
		t.Fatalf("resize: %+v", panel)
	}

	// Closing while window is visible and then unmounting discards presentation cleanly.
	open[1].Set(false)
	tt.Frame()
	tt.Advance(40 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Panel1"); !ok {
		t.Fatal("drawer exit did not animate")
	}
	mounted.Set(false)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Panel1"); ok {
		t.Fatal("removed drawer finished its exit on screen")
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("removed drawer kept refreshing")
	}
	mounted.Set(true)
	open[0].Set(true)
	open[1].Set(false)
	tt.Frame()
	tt.SettleMotion(2 * time.Second)
	if values[0].Peek() != "Updated" {
		t.Fatal("remount cleared host value")
	}
}

func TestDrawerContinuousRetargetBackdropAndPurePaintBudget(t *testing.T) {
	open := ui.NewSignal(false)
	clicks := 0
	tt := testkit.New(t, func() {
		ui.Button("Underlying").OnClick(func() { clicks++ })
		surface.Drawer(open, surface.DrawerOptions{Title: prop.Str("Panel")}, nil, nil, nil)
	}, testkit.WithSize(1000, 700))

	underlying := tt.MustFind("Underlying")
	open.Set(true)
	tt.Frame()
	tt.Advance(48 * time.Millisecond)
	// Steady enter animation frames must be pure paint (Made == 0, Measured == 0).
	tt.AssertBudget("drawer steady enter frame", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		tt.Frame()
	})
	first := tt.MustAccessByRole(ui.RoleDialog, "Panel")
	if first.Bounds.X <= 540 || first.Bounds.X >= 1000 {
		t.Fatalf("no intermediate entrance: %+v", first.Bounds)
	}

	open.Set(false)
	tt.Frame()
	tt.Advance(48 * time.Millisecond)
	// Steady exit animation frames must be pure paint (Made == 0, Measured == 0).
	tt.AssertBudget("drawer steady exit frame", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		tt.Frame()
	})
	leaving := tt.MustAccessByRole(ui.RoleDialog, "Panel")
	open.Set(true)
	tt.Frame()
	reversed := tt.MustAccessByRole(ui.RoleDialog, "Panel")
	if math.Abs(float64(reversed.Bounds.X-leaving.Bounds.X)) > 35 {
		t.Fatalf("reversal jumped: %+v %+v", leaving.Bounds, reversed.Bounds)
	}
	tt.SettleMotion(2 * time.Second)
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("settled open drawer kept refreshing")
	}

	tt.ClickRect(underlying)
	if open.Peek() || clicks != 0 {
		t.Fatal("backdrop did not consume initiating click")
	}
	tt.Advance(60 * time.Millisecond)
	tt.ClickRect(underlying)
	if clicks != 0 {
		t.Fatal("exit clicked through")
	}
	tt.SettleMotion(2 * time.Second)
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Panel"); ok {
		t.Fatal("invisible modal retained")
	}
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("animation kept refreshing at rest")
	}

	open.Set(true)
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	panel, ok := tt.AccessByRole(ui.RoleDialog, "Panel")
	if !ok || panel.Bounds.X != 540 {
		t.Fatalf("enabling reduced motion did not settle entrance: %+v", panel.Bounds)
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("drawer kept refreshing after enabling reduced motion")
	}
}

func TestDrawerRetainsTopModalWhenEarlierOneCloses(t *testing.T) {
	open := [2]*ui.Signal[bool]{ui.NewSignal(false), ui.NewSignal(false)}
	tt := testkit.New(t, func() {
		ui.Button("Open first").OnClick(func() { open[0].Set(true) })
		surface.Drawer(open[0], surface.DrawerOptions{Title: prop.Str("First")}, func() {
			ui.Button("Open second").OnClick(func() { open[1].Set(true) })
		}, nil, nil)
		surface.Drawer(open[1], surface.DrawerOptions{Title: prop.Str("Second")}, func() {
			ui.Button("Inspect").AutoFocus()
			ui.Button("Continue")
		}, nil, nil)
	}, testkit.WithSize(1000, 700), testkit.WithReduceMotion(true))

	tt.MustClick("Open first")
	tt.MustClick("Open second")
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Continue") {
		t.Fatal("second drawer did not take keyboard focus")
	}
	open[0].Set(false)
	tt.Frame()
	if !tt.Focused("Continue") {
		t.Fatal("focus changed in the second drawer when the first closed")
	}
	tt.Key(0, ui.KeyEscape)
	if open[1].Peek() {
		t.Fatal("Escape did not close the remaining drawer")
	}
}

func TestDrawerClosedDoesNotAffectHostLayout(t *testing.T) {
	open := ui.NewSignal(false)
	mounted := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Gap(16)).Children(func() {
			ui.Button("Open")
			ui.Show(mounted, func() {
				surface.Drawer(open, surface.DrawerOptions{}, nil, nil, nil)
			})
			ui.Button("Next")
		})
	}, testkit.WithSize(1000, 700))

	before := tt.MustFind("Next")
	mounted.Set(true)
	tt.Frame()
	after := tt.MustFind("Next")
	if after != before {
		t.Fatalf("closed drawer changed host layout: before %+v, after %+v", before, after)
	}
}

func TestDrawerCloseFitsNarrowViewport(t *testing.T) {
	open := ui.NewSignal(true)
	tt := testkit.New(t, func() {
		surface.Drawer(open, surface.DrawerOptions{Title: prop.Str("Reading preferences")}, nil, nil, nil)
	}, testkit.WithSize(40, 420))

	tt.SetLocale("en")
	tt.SettleMotion(2 * time.Second)
	closeBtn := tt.MustFind("Close panel")
	if closeBtn.X < 0 || closeBtn.X+closeBtn.W > 40 || closeBtn.W != 28 {
		t.Fatalf("close control does not fit the viewport: %+v", closeBtn)
	}
	tt.ClickAt(ui.Point{X: closeBtn.X + closeBtn.W/2, Y: closeBtn.Y + closeBtn.H/2})
	if open.Peek() {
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
			open := ui.NewSignal(true)
			tt := testkit.New(t, func() {
				ui.Column().Direction(ui.RightToLeft).Children(func() {
					surface.Drawer(open, surface.DrawerOptions{Title: prop.Str("Panel"), Side: tc.side}, nil, nil, nil)
				})
			}, testkit.WithSize(1000, 700))

			tt.Advance(60 * time.Millisecond)
			panelRect, ok := tt.Find("Panel")
			delta := panelRect.X - tc.settledX
			if !ok || (tc.side == surface.DrawerRight && delta >= 0) || (tc.side == surface.DrawerLeft && delta <= 0) {
				t.Fatalf("drawer entered from the wrong side of x=%g: %+v, found %v", tc.settledX, panelRect, ok)
			}
			tt.SettleMotion(2 * time.Second)
			panel, ok := tt.AccessByRole(ui.RoleDialog, "Panel")
			if !ok || panel.Bounds.X != tc.settledX {
				t.Fatalf("settled panel at wrong edge: %+v, found %v", panel.Bounds, ok)
			}
		})
	}
}

func TestOLEDDrawerBorderFacesExposedCanvas(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		width                 float32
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
			open := ui.NewSignal(true)
			mode := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
			tt := testkit.New(t, func() {
				host := ui.Column()
				if tc.rtl {
					host.Direction(ui.RightToLeft)
				}
				host.Children(func() {
					if tc.legacy {
						surface.Surface(open, surface.Options{Label: prop.Str("Panel"), Drawer: true, Expanded: prop.Flag(tc.expanded)}, nil, nil, nil, nil)
					} else {
						surface.Drawer(open, surface.DrawerOptions{Title: prop.Str("Panel"), Side: tc.side, Width: tc.panelWidth}, nil, nil, nil)
					}
				})
			}, testkit.WithSize(tc.width, 620), testkit.WithMode(theme.AppearanceBlack))

			tt.SettleMotion(2 * time.Second)
			panel := tt.MustAccessByRole(ui.RoleDialog, "Panel")
			b := panel.Bounds
			black := color.RGBA{A: 255}
			ink := mode.Tokens().Border.Floating
			seam := color.RGBA{R: ink.R, G: ink.G, B: ink.B, A: 255}
			left, right := int(b.X), int(b.X+b.W)-1
			for _, x := range []int{left, left + 1, right - 1, right} {
				want := black
				if (x == left && left > 0) || (x == right && right < int(tc.width)-1) {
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
	bg := s.RGB(200, 160, 120)
	sample := func(scrim surface.DrawerScrim) (color.RGBA, bool, int) {
		open := ui.NewSignal(false)
		clicks := 0
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Background(bg)).Children(func() {
				ui.Button("Behind").
					Style(s.Position(s.Absolute), s.Left(140), s.Top(270), s.Size(120, 60)).
					OnClick(func() { clicks++ })
				surface.Drawer(open, surface.DrawerOptions{Title: prop.Str("Appearance"), Scrim: scrim}, nil, nil, nil)
			})
		}, testkit.WithSize(1000, 620), testkit.WithReduceMotion(true))

		behind := tt.MustAccessByRole(ui.RoleButton, "Behind")
		clickX, clickY := behind.Bounds.X+behind.Bounds.W/2, behind.Bounds.Y+behind.Bounds.H/2
		tt.ClickAt(ui.Point{X: clickX, Y: clickY})
		if clicks != 1 {
			t.Fatalf("closed-drawer click at (%.1f,%.1f) did not trigger Behind: clicks=%d", clickX, clickY, clicks)
		}
		open.Set(true)
		tt.Frame()
		panel := tt.MustAccessByRole(ui.RoleDialog, "Appearance")
		if clickX >= panel.Bounds.X {
			t.Fatalf("Behind button (%+v) is not inside the exposed scrim left of drawer (%+v)", behind.Bounds, panel.Bounds)
		}
		px := tt.Image().RGBAAt(60, 300)
		tt.ClickAt(ui.Point{X: clickX, Y: clickY})
		return px, open.Peek(), clicks - 1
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
			open := ui.NewSignal(true)
			tt := testkit.New(t, func() {
				host := ui.Column().Style(s.Size(s.Fill, s.Fill), s.Background(tok.Surface.Canvas))
				if tc.rtl {
					host.Direction(ui.RightToLeft)
				}
				host.Children(func() {
					surface.Drawer(open, surface.DrawerOptions{
						Title: prop.Str("Panel"), Side: tc.side, Scrim: surface.DrawerScrimTransparent,
					}, nil, nil, nil)
				})
			}, testkit.WithSize(1000, 620), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

			panel := tt.MustAccessByRole(ui.RoleDialog, "Panel")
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
	open := ui.NewSignal(false)
	reduce := ui.NewSignal(true)
	tt := testkit.New(t, func() {
		theme.WithReducedMotion(reduce, func() {
			surface.Drawer(open, surface.DrawerOptions{
				Title: prop.Str("Settings"),
			}, nil, nil, nil)
		})
	}, testkit.WithSize(1000, 700))

	// Explicit ReduceMotion: true opens and closes immediately without system preference.
	open.Set(true)
	tt.Frame()
	panel, ok := tt.AccessByRole(ui.RoleDialog, "Settings")
	if !ok || panel.Bounds.X != 540 || tt.FrameRequested() || tt.Animating() {
		t.Fatalf("explicit ReduceMotion open did not settle immediately: found=%v bounds=%+v pending=%v animating=%v",
			ok, panel.Bounds, tt.FrameRequested(), tt.Animating())
	}
	open.Set(false)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Settings"); ok || tt.FrameRequested() || tt.Animating() {
		t.Fatalf("explicit ReduceMotion close did not settle immediately: present=%v pending=%v animating=%v",
			ok, tt.FrameRequested(), tt.Animating())
	}

	// Default motion animates; enabling ReduceMotion mid-open settles immediately.
	reduce.Set(false)
	open.Set(true)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	midOpen, ok := tt.AccessByRole(ui.RoleDialog, "Settings")
	if !ok || midOpen.Bounds.X <= 540 || midOpen.Bounds.X >= 1000 {
		t.Fatalf("default motion did not show intermediate open frame: found=%v bounds=%+v", ok, midOpen.Bounds)
	}
	reduce.Set(true)
	tt.Frame()
	settledOpen, ok := tt.AccessByRole(ui.RoleDialog, "Settings")
	if !ok || settledOpen.Bounds.X != 540 || tt.FrameRequested() || tt.Animating() {
		t.Fatalf("toggling ReduceMotion mid-open did not converge immediately: found=%v bounds=%+v pending=%v animating=%v",
			ok, settledOpen.Bounds, tt.FrameRequested(), tt.Animating())
	}

	// Default exit animates; enabling ReduceMotion mid-close settles immediately.
	reduce.Set(false)
	tt.Frame()
	open.Set(false)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Settings"); !ok {
		t.Fatal("default exit disappeared without animating")
	}
	reduce.Set(true)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Settings"); ok || tt.FrameRequested() || tt.Animating() {
		t.Fatalf("toggling ReduceMotion mid-close did not converge immediately: present=%v pending=%v animating=%v",
			ok, tt.FrameRequested(), tt.Animating())
	}

	// System reduced-motion preference also converges immediately when option is false.
	reduce.Set(false)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	open.Set(true)
	tt.Frame()
	sysOpen, ok := tt.AccessByRole(ui.RoleDialog, "Settings")
	if !ok || sysOpen.Bounds.X != 540 || tt.FrameRequested() || tt.Animating() {
		t.Fatalf("system reduced motion open did not settle immediately: found=%v bounds=%+v pending=%v animating=%v",
			ok, sysOpen.Bounds, tt.FrameRequested(), tt.Animating())
	}
	open.Set(false)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Settings"); ok || tt.FrameRequested() || tt.Animating() {
		t.Fatalf("system reduced motion close did not settle immediately: present=%v pending=%v animating=%v",
			ok, tt.FrameRequested(), tt.Animating())
	}
}
