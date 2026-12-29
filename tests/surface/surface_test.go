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

func TestPopoverShortEdge(t *testing.T) {
	open := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Align(s.End), s.Justify(s.End), s.Padding(12)).Children(func() {
			b := ui.Button("详细说明").OnClick(func() { open.Set(!open.Peek()) })
			surface.Popover(b, open, func() {
				for i := range 20 {
					ui.Button(fmt.Sprintf("操作 %02d", i))
				}
			})
		})
	}, testkit.WithSize(390, 260), testkit.WithMode(theme.AppearanceDark))

	tt.MustClick("详细说明")
	for range 21 {
		tt.Key(0, ui.KeyTab)
	}
	r, ok := tt.Find("操作 19")
	if !ok || r.X < 0 || r.Y < 0 || r.X+r.W > 390 || r.Y+r.H > 260 {
		t.Fatalf("last action unreachable: %+v", r)
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || !tt.Focused("详细说明") {
		t.Fatal("popover failed to dismiss/restore")
	}
}

func TestHeaderImmediateEscape(t *testing.T) {
	open := ui.NewSignal(false)
	scroll := ui.NewScrollState()
	tt := testkit.New(t, func() {
		ui.Button("打开").OnClick(func() { open.Set(true) })
		surface.Surface(open, surface.Options{Label: prop.Str("标题")}, func() {
			surface.PanelHeader(surface.PanelHeaderOptions{Title: prop.Str("完整的较长中文标题"), OnClose: func() { open.Set(false) }})
		}, func() { ui.Text("正文") }, nil, scroll)
	}, testkit.WithSize(390, 844), testkit.WithMode(theme.AppearanceDark))

	tt.MustClick("打开")
	tt.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("automatic tip consumed Escape")
	}
	tt.MustClick("打开")
	tt.MustClick("查看完整标题：完整的较长中文标题")
	if !tt.HasText("完整的较长中文标题") {
		t.Fatal("full title absent")
	}
	tt.Key(0, ui.KeyEscape)
	if !open.Peek() {
		t.Fatal("title popover closed outer dialog")
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("outer did not close")
	}
}

func TestTooltipKeyboardAndReducedDisclosure(t *testing.T) {
	open := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Button("短提示").Tooltip("补充说明")
		ui.Collapsible("独立披露", open, func() { ui.Text("保留内容") })
	}, testkit.WithSize(390, 844), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	tt.Key(0, ui.KeyTab)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("keyboard tip missing")
	}
	tt.Key(0, ui.KeyEscape)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("tip remained after Escape")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if !open.Peek() || !tt.HasText("保留内容") {
		t.Fatal("reduced-motion disclosure failed")
	}
}

func TestPopoverFitsShortWindowWithCenteredAnchor(t *testing.T) {
	open := ui.NewSignal(false)
	activated := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			anchor := ui.Button("Details").Style(s.Height(32)).OnClick(func() { open.Set(true) })
			surface.Popover(anchor, open, func() {
				for _, label := range []string{"First", "Middle", "Last"} {
					ui.Button(label).Style(s.Height(28)).OnClick(func() { activated++ })
				}
			})
		})
	}, testkit.WithSize(280, 300))

	tt.MustClick("Details")
	tt.Resize(240, 140)
	info := tt.MustAccessByRole(ui.RolePopup, "")
	if r := info.Bounds; r.Y < 12 || r.Y+r.H > 128 {
		t.Fatalf("popup outside its vertical inset: %+v", r)
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("settled popup scheduled extra frames at rest")
	}
	for range 3 {
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused("Last") {
		t.Fatal("last action did not receive focus")
	}
	tt.MustClick("Last")
	if activated != 1 {
		t.Fatalf("last action activations = %d, want 1", activated)
	}
}

func TestPopoverKeepsFocusWhenAnEarlierOverlayMounts(t *testing.T) {
	open := ui.NewSignal(false)
	badge := ui.NewSignal(false)
	draft := ui.NewSignal("")
	tt := testkit.New(t, func() {
		ui.Show(badge, func() {
			ui.Overlay(func() { ui.Box().Style(s.Position(s.Absolute), s.Size(8, 8)) })
		})
		anchor := ui.Button("Details").OnClick(func() { open.Set(true) })
		surface.Popover(anchor, open, func() {
			ui.TextInput(draft).Label("Details draft")
		})
	}, testkit.WithSize(480, 360))

	tt.MustClick("Details")
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Details draft") {
		t.Fatal("draft did not receive focus")
	}
	badge.Set(true)
	tt.Frame()
	if !open.Peek() || !tt.Focused("Details draft") {
		t.Fatal("an unrelated overlay displaced the draft's focus")
	}
}

func TestPopoverReturnsFocusAndPassesOutsidePress(t *testing.T) {
	open := ui.NewSignal(false)
	draft := ui.NewSignal("")
	outsideClicks := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
			anchor := ui.Button("Open details").OnClick(func() { open.Set(true) })
			surface.Popover(anchor, open, func() {
				ui.TextInput(draft).Label("Details draft").AutoFocus()
			})
			ui.Button("Outside").OnClick(func() { outsideClicks++ })
		})
	}, testkit.WithSize(480, 360))

	tt.MustClick("Open details")
	if !open.Peek() || !tt.Focused("Details draft") {
		t.Fatal("popover did not focus the draft")
	}
	tt.Type("Retained notes")
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || !tt.Focused("Open details") || draft.Peek() != "Retained notes" {
		t.Errorf("dismissed = %v, launcher focused = %v, draft = %q", !open.Peek(), tt.Focused("Open details"), draft.Peek())
	}
	tt.MustClick("Open details")
	tt.MustClick("Outside")
	if open.Peek() || outsideClicks != 1 {
		t.Fatalf("outside click left popup open = %v, activations = %d", open.Peek(), outsideClicks)
	}
}

func TestPanelHeaderAnnouncesTitlePopup(t *testing.T) {
	tt := testkit.New(t, func() {
		surface.PanelHeader(surface.PanelHeaderOptions{Title: prop.Str("Release notes"), OnClose: func() {}})
	}, testkit.WithSize(260, 180))

	tt.SetLocale("en")
	const label = "Show full title: Release notes"
	trigger := tt.MustAccessByRole(ui.RoleButton, label)
	if trigger.HasPopup == ui.PopupNone || trigger.Expanded {
		t.Fatalf("closed title trigger = %+v", trigger)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Close panel"); !ok {
		t.Fatal("English close button missing")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	trigger = tt.MustAccessByRole(ui.RoleButton, label)
	if !trigger.Expanded {
		t.Fatalf("open title trigger = %+v", trigger)
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Release notes"); !ok {
		t.Fatal("title activation did not open a popup")
	}
	tt.Key(0, ui.KeyEscape)
	trigger = tt.MustAccessByRole(ui.RoleButton, label)
	if trigger.Expanded || !trigger.Focused {
		t.Fatalf("title trigger after Escape = %+v", trigger)
	}
}

func TestSurfaceReturnsFocusFromInitialBodyFocus(t *testing.T) {
	open := ui.NewSignal(false)
	draft := ui.NewSignal("")
	var sibling ui.Element
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill)).Children(func() {
			ui.Button("Open notes").OnClick(func() { open.Set(true) })
			surface.Surface(open, surface.Options{Label: prop.Str("Notes")}, nil, func() {
				ui.TextInput(draft).Label("Draft").AutoFocus()
			}, nil, nil)
			sibling = ui.Button("Another action")
		})
	}, testkit.WithSize(480, 360))

	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Open notes") {
		t.Fatal("launcher did not receive focus")
	}
	tt.Key(0, ui.KeyEnter)
	if !open.Peek() || !tt.Focused("Draft") {
		t.Fatal("opening did not focus the draft")
	}
	if !sibling.Valid() {
		t.Error("the sibling's identity was invalidated when the surface opened")
	}
	tt.Type("Retained notes")
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || !tt.Focused("Open notes") || draft.Peek() != "Retained notes" {
		t.Errorf("dismissed = %v, launcher focused = %v, draft = %q", !open.Peek(), tt.Focused("Open notes"), draft.Peek())
	}
}

func TestPopoverWithUpwardAndEndPlacements(t *testing.T) {
	for _, tc := range []struct {
		name      string
		placement surface.Placement
		justify   s.Alignment
		align     s.Alignment
		wantAbove bool
		wantEnd   bool
	}{
		{"above-start", surface.PlacementAboveStart, s.Center, s.Start, true, false},
		{"above-end", surface.PlacementAboveEnd, s.End, s.End, true, true},
		{"below-end", surface.PlacementBelowEnd, s.Start, s.End, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Justify(tc.justify), s.Align(tc.align), s.Padding(20)).Children(func() {
					anchor := ui.Button("Trigger").Style(s.Size(96, 32)).OnClick(func() { open.Set(true) })
					surface.PopoverWith(anchor, open, surface.PopoverOptions{
						Placement: tc.placement,
						Width:     220,
						Padding:   10,
						Gap:       6,
					}, func() {
						for i := range 14 {
							ui.Button(fmt.Sprintf("Item %02d", i)).Style(s.Height(28))
						}
					})
				})
			}, testkit.WithSize(400, 300), testkit.WithMode(theme.AppearanceLight))

			tt.MustClick("Trigger")
			anchorRect := tt.MustAccessByRole(ui.RoleButton, "Trigger").Bounds
			r := tt.MustAccessByRole(ui.RolePopup, "").Bounds
			if r.Y < 11.5 || r.Y+r.H > 288.5 {
				t.Fatalf("popup escaped vertical viewport inset: %+v", r)
			}
			if tc.wantAbove {
				if r.Y+r.H > anchorRect.Y-3.5 {
					t.Fatalf("expected popup above anchor %+v with 4 DIP gap, got %+v", anchorRect, r)
				}
			} else {
				if r.Y < anchorRect.Y+anchorRect.H+5.5 {
					t.Fatalf("expected popup below anchor %+v, got %+v", anchorRect, r)
				}
			}
			if tc.wantEnd {
				if math.Abs(float64((r.X+r.W)-(anchorRect.X+anchorRect.W))) > 1 {
					t.Fatalf("expected trailing-edge alignment with anchor %+v, got %+v", anchorRect, r)
				}
			} else {
				if math.Abs(float64(r.X-anchorRect.X)) > 1 {
					t.Fatalf("expected leading-edge alignment with anchor %+v, got %+v", anchorRect, r)
				}
			}
			tt.Frame()
			if tt.FrameRequested() || tt.Animating() {
				t.Fatalf("popover did not settle: frameRequested=%v animating=%v timers=%d", tt.FrameRequested(), tt.Animating(), tt.Timers())
			}
		})
	}
}

func TestPopoverWithMatchAnchorWidthAndClamping(t *testing.T) {
	open := ui.NewSignal(false)
	maxW := ui.NewSignal(float32(0))
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
			anchor := ui.Button("Composer").Style(s.Size(260, 32)).OnClick(func() { open.Set(true) })
			ui.DynamicOn(maxW.Get, func(mw float32) {
				surface.PopoverWith(anchor, open, surface.PopoverOptions{
					Placement:        surface.PlacementBelowStart,
					MatchAnchorWidth: true,
					MaxWidth:         mw,
					NoPadding:        true,
					Gap:              4,
				}, func() {
					ui.Button("Option").Style(s.Width(s.Fill))
				})
			})
		})
	}, testkit.WithSize(420, 260), testkit.WithMode(theme.AppearanceLight))

	tt.MustClick("Composer")
	popup := tt.MustAccessByRole(ui.RolePopup, "")
	if math.Abs(float64(popup.Bounds.W-260)) > 1 {
		t.Fatalf("popup width = %+v, want 260", popup.Bounds)
	}
	maxW.Set(220)
	tt.Frame()
	popup = tt.MustAccessByRole(ui.RolePopup, "")
	if math.Abs(float64(popup.Bounds.W-220)) > 1 {
		t.Fatalf("MaxWidth clamped popup = %+v, want 220", popup.Bounds)
	}
	maxW.Set(0)
	tt.Resize(200, 260)
	popup = tt.MustAccessByRole(ui.RolePopup, "")
	if math.Abs(float64(popup.Bounds.W-176)) > 1 {
		t.Fatalf("viewport-clamped popup = %+v, want 176", popup.Bounds)
	}
}

func TestPopoverLiveAnchorBoundsTrackingWithoutIdleLoops(t *testing.T) {
	open := ui.NewSignal(false)
	anchorH := ui.NewSignal(float32(40))
	anchorW := ui.NewSignal(float32(240))
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Justify(s.End), s.Align(s.Start), s.Padding(16)).Children(func() {
			anchor := ui.Button("Composer").
				Style(s.Dynamic(func() s.Attr { return s.Size(s.Px(anchorW.Get()), s.Px(anchorH.Get())) })).
				OnClick(func() { open.Set(true) })
			surface.PopoverWith(anchor, open, surface.PopoverOptions{
				Placement:        surface.PlacementAboveStart,
				MatchAnchorWidth: true,
			}, func() {
				for i := range 12 {
					ui.Button(fmt.Sprintf("Command %02d", i)).Style(s.Height(28))
				}
			})
		})
	}, testkit.WithSize(420, 300), testkit.WithMode(theme.AppearanceLight))

	tt.MustClick("Composer")
	anchorRect := tt.MustAccessByRole(ui.RoleButton, "Composer").Bounds
	popup := tt.MustAccessByRole(ui.RolePopup, "")
	if math.Abs(float64(popup.Bounds.W-240)) > 1 || popup.Bounds.Y < 11.5 || popup.Bounds.Y+popup.Bounds.H > anchorRect.Y-3.5 {
		t.Fatalf("initial upward popup = %+v for anchor %+v", popup.Bounds, anchorRect)
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("settled popup scheduled extra frames")
	}

	// Simulate an auto-growing composer at fixed window size.
	anchorH.Set(140)
	tt.SettleFrames(2)
	anchorRect = tt.MustAccessByRole(ui.RoleButton, "Composer").Bounds
	popup = tt.MustAccessByRole(ui.RolePopup, "")
	if popup.Bounds.Y < 11.5 || popup.Bounds.Y+popup.Bounds.H > anchorRect.Y-3.5 {
		t.Fatalf("upward popup clipped after anchor growth: popup=%+v anchor=%+v", popup.Bounds, anchorRect)
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("popup after anchor growth scheduled extra frames")
	}

	// Simulate a split-pane widening the anchor at fixed window size.
	anchorW.Set(320)
	tt.SettleFrames(2)
	popup = tt.MustAccessByRole(ui.RolePopup, "")
	if math.Abs(float64(popup.Bounds.W-320)) > 1 {
		t.Fatalf("popup did not track resized anchor width: %+v", popup.Bounds)
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("popup after anchor width resize scheduled extra frames")
	}
}

func TestPopoverWithTransformedPanelDoesNotLoop(t *testing.T) {
	open := ui.NewSignal(true)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
			anchor := ui.Button("Trigger").Style(s.Size(160, 32))
			surface.PopoverWith(anchor, open, surface.PopoverOptions{
				Placement:        surface.PlacementBelowStart,
				MatchAnchorWidth: true,
				Configure: func(panel ui.Element) {
					panel.Style(s.Scale(float32(.98)))
				},
			}, func() {
				ui.Text("Transformed popover content")
			})
		})
	}, testkit.WithSize(480, 320), testkit.WithMode(theme.AppearanceLight))

	if _, ok := tt.AccessByRole(ui.RolePopup, ""); !ok {
		t.Fatal("transformed popover missing")
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("steady transformed PopoverWith kept scheduling frames")
	}
}

func TestStylePopoverElevatedSurfaceAndNarrowGuard(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		want := theme.TokensFor(theme.Theme(mode == theme.AppearanceDark)).Surface.Overlay
		open := ui.NewSignal(true)
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
				anchor := ui.Button("Open")
				surface.Popover(anchor, open, func() {
					ui.Box().Style(s.Size(120, 48))
				})
			})
		}, testkit.WithSize(320, 240), testkit.WithMode(mode))

		popup := tt.MustAccessByRole(ui.RolePopup, "")
		got := tt.Image().RGBAAt(int(popup.Bounds.X+popup.Bounds.W/2), int(popup.Bounds.Y+popup.Bounds.H/2))
		if got.R != want.R || got.G != want.G || got.B != want.B {
			t.Fatalf("mode=%s: popover surface = %v, want elevated %v", mode, got, want)
		}
		// Narrow window below 2*popoverEdge must not produce negative width.
		tt.Resize(16, 120)
		if pop, ok := tt.AccessByRole(ui.RolePopup, ""); ok && pop.Bounds.W < 0 {
			t.Fatalf("mode=%s: narrow window produced negative width %+v", mode, pop.Bounds)
		}
	}
}

func TestApplyFloatingUnifiedElevationAndOLEDBlack(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
		want := theme.TokensFor(app.Theme).Surface.Overlay
		open := ui.NewSignal(true)
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(24), s.Background(app.Theme.Background)).Children(func() {
				anchor := ui.Button("Open")
				surface.Popover(anchor, open, func() {
					ui.Box().Style(s.Size(120, 48))
				})
			})
		}, testkit.WithSize(320, 240), testkit.WithMode(mode))

		popup := tt.MustAccessByRole(ui.RolePopup, "")
		img := tt.Image()
		got := img.RGBAAt(int(popup.Bounds.X+popup.Bounds.W/2), int(popup.Bounds.Y+popup.Bounds.H/2))
		if got.R != want.R || got.G != want.G || got.B != want.B {
			t.Fatalf("mode=%s: floating center = %v, want %v", mode, got, want)
		}
		if mode == theme.AppearanceBlack {
			below := img.RGBAAt(int(popup.Bounds.X+popup.Bounds.W/2), int(popup.Bounds.Y+popup.Bounds.H+8))
			if below.R != 0 || below.G != 0 || below.B != 0 {
				t.Fatalf("mode=black: unexpected shadow bleed below panel = %v", below)
			}
		}
	}
}

func TestFloatingStyleRespectsOverlayMaterialAndClearsOLEDShadows(t *testing.T) {
	page := s.RGB(218, 119, 86)
	pagePixel := color.RGBA{R: page.R, G: page.G, B: page.B, A: 255}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/highContrast=%t", mode, highContrast), func(t *testing.T) {
				appOpts := theme.AppearanceOptions{Mode: mode, HighContrast: highContrast, PanelMaterial: theme.PanelTranslucent}
				app := theme.NewAppearance(appOpts)
				tt := testkit.New(t, func() {
					tokens := theme.TokensOf()
					ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(page), s.Padding(32)).Children(func() {
						panel := ui.Box().Style(
							s.Size(120, 80),
							s.Shadow(
								s.BoxShadow{Blur: 14, Spread: 8, Color: s.Hex("#ff0000")},
								s.BoxShadow{Y: 1, Color: s.Hex("#ff0000"), Inset: true},
							),
							s.Dynamic(func() s.Attr { return tokens.Get().FloatingStyle() }),
						)
						panel.MaterialFunc(func() ui.Material { return tokens.Get().FloatingMaterial() })
					})
				}, testkit.WithSize(200, 160), testkit.WithAppearanceOptions(appOpts))

				img := tt.Image()
				face := img.RGBAAt(90, 70)
				if mode == theme.AppearanceBlack {
					black := color.RGBA{A: 255}
					if topInterior := img.RGBAAt(90, 33); face != black || topInterior != black {
						t.Errorf("OLED face = %v, top interior = %v, want %v", face, topInterior, black)
					}
					if got := img.RGBAAt(90, 119); got != pagePixel {
						t.Errorf("OLED shadow outside the panel = %v, want backdrop %v", got, pagePixel)
					}
					return
				}
				if got := img.RGBAAt(90, 119); got == pagePixel {
					t.Error("Light/Dark floating panel did not cast an elevation shadow")
				}
				tt.SetPreferences(ui.Preferences{ReduceTransparency: true})
				tint := app.Overlay
				want := color.RGBA{R: tint.R, G: tint.G, B: tint.B, A: 255}
				if got := tt.Image().RGBAAt(90, 70); got != want || face == got {
					t.Errorf("translucent face = %v, with ReduceTransparency = %v, want %v", face, got, want)
				}
			})
		}
	}
}

func TestOLEDCardUsesBlackCanvasWithCustomThemeSurface(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	app.Theme.Surface = s.Hex("#272725")
	tt := testkit.New(t, func() {
		theme.AdoptAppearance(ui.NewSignal(app))
		ui.Row().Style(s.Size(s.Fill, s.Fill), s.Background(s.Hex("#ffffff")), s.Padding(16), s.Gap(16)).Children(func() {
			surface.Card(surface.CardInfo).Style(s.Size(80, 80))
			surface.Card(surface.CardQuestion).Style(s.Size(80, 80))
		})
	}, testkit.WithSize(208, 112), testkit.WithoutTheme())

	img := tt.Image()
	for _, x := range []int{56, 152} {
		if got := img.RGBAAt(x, 56); got != (color.RGBA{A: 255}) {
			t.Errorf("OLED card face at x=%d = %v, want opaque black", x, got)
		}
		if got := img.RGBAAt(x, 100); got != (color.RGBA{R: 255, G: 255, B: 255, A: 255}) {
			t.Errorf("OLED card shadow at x=%d = %v, want white backdrop", x, got)
		}
	}
}

func TestModalSurfacesUseSemanticScrimAndOLEDMaterial(t *testing.T) {
	panels := []struct {
		name  string
		build func(*ui.Signal[bool])
	}{
		{"Surface", func(open *ui.Signal[bool]) {
			surface.Surface(open, surface.Options{Label: prop.Str("Panel")}, nil, nil, nil, nil)
		}},
		{"Dialog", func(open *ui.Signal[bool]) {
			surface.Dialog(open, surface.DialogOptions{Title: prop.Str("Panel")}, func() { ui.Box().Style(s.Height(160)) }, nil, nil)
		}},
		{"Drawer", func(open *ui.Signal[bool]) {
			surface.Drawer(open, surface.DrawerOptions{Title: prop.Str("Panel")}, nil, nil, nil)
		}},
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		appOpts := theme.AppearanceOptions{Mode: mode, PanelMaterial: theme.PanelTranslucent}
		app := theme.NewAppearance(appOpts)
		for _, panel := range panels {
			t.Run(string(mode)+"/"+panel.name, func(t *testing.T) {
				open := ui.NewSignal(true)
				tt := testkit.New(t, func() {
					ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.Hex("#ffffff")))
					panel.build(open)
				}, testkit.WithSize(960, 540), testkit.WithAppearanceOptions(appOpts))

				tt.SettleMotion(2 * time.Second)
				info := tt.MustAccessByRole(ui.RoleDialog, "Panel")
				img := tt.Image()
				scrim := app.Tokens().Surface.Scrim
				level := 255 - scrim.A
				want := color.RGBA{R: level, G: level, B: level, A: 255}
				if got := img.RGBAAt(8, 8); got != want {
					t.Errorf("scrim over white = %v, want %v", got, want)
				}
				if mode == theme.AppearanceBlack {
					b := info.Bounds
					if got := img.RGBAAt(int(b.X+b.W/2), int(b.Y+b.H*3/4)); got != (color.RGBA{A: 255}) {
						t.Errorf("OLED modal face = %v, want opaque black", got)
					}
					if got := img.RGBAAt(int(b.X)-6, int(b.Y+b.H/2)); got != want {
						t.Errorf("OLED modal shadow over scrim = %v, want %v", got, want)
					}
				}
			})
		}
	}
}

func TestPopoverReopenWithChangingAnchors(t *testing.T) {
	open := [2]*ui.Signal[bool]{ui.NewSignal(false), ui.NewSignal(false)}
	anchorWidths := [2]*ui.Signal[float32]{ui.NewSignal(float32(120)), ui.NewSignal(float32(220))}
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(100), s.Align(s.Start)).Children(func() {
			for i := range 2 {
				idx := i
				anchor := ui.Button(fmt.Sprintf("Trigger %d", idx)).
					Style(s.Dynamic(func() s.Attr { return s.Width(anchorWidths[idx].Get()) }))
				surface.PopoverWith(anchor, open[idx], surface.PopoverOptions{
					MatchAnchorWidth: true,
					Label:            prop.Str(fmt.Sprintf("Details %d", idx)),
				}, func() { ui.Text("Details") })
			}
		})
	}, testkit.WithSize(540, 420))

	for cycle := range 6 {
		open[0].Set(cycle%2 == 0)
		open[1].Set(cycle%2 != 0)
		tt.SettleFrames(2)
		open[0].Set(true)
		open[1].Set(true)
		w0, w1 := anchorWidths[0].Peek(), anchorWidths[1].Peek()
		anchorWidths[0].Set(w1)
		anchorWidths[1].Set(w0)
		tt.SettleFrames(2)
		for i := range 2 {
			wantW := anchorWidths[i].Peek()
			popup, ok := tt.AccessByRole(ui.RolePopup, fmt.Sprintf("Details %d", i))
			if !ok || popup.Bounds.W != wantW {
				t.Fatalf("cycle %d popup %d: present=%v width=%v want %v", cycle, i, ok, popup.Bounds.W, wantW)
			}
		}
		if tt.FrameRequested() || tt.Animating() {
			t.Fatal("remounted popovers did not settle")
		}
		open[0].Set(false)
		open[1].Set(false)
		tt.Frame()
	}
}

type sentinelMaterial struct{}

func (sentinelMaterial) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	p.FillRadii(box, radii, s.Hex("#f00080"))
}

func TestOpaqueOverlaySurfaceReplacesPriorMaterial(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode)+"/popover", func(t *testing.T) {
			appOpts := theme.AppearanceOptions{Mode: mode, PanelMaterial: theme.PanelSolid}
			app := theme.NewAppearance(appOpts)
			face := app.Overlay
			if mode == theme.AppearanceBlack {
				face = app.Tokens().Surface.Canvas
			}
			tt := testkit.New(t, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					panel := ui.Box().Material(sentinelMaterial{}).Style(s.Size(80, 80))
					surface.StylePopover(panel)
				})
			}, testkit.WithSize(160, 160), testkit.WithAppearanceOptions(appOpts))

			want := color.RGBA{R: face.R, G: face.G, B: face.B, A: 255}
			if got := tt.Image().RGBAAt(80, 80); got != want {
				t.Errorf("overlay face = %v, want solid %v", got, want)
			}
		})
	}
}

func TestPopoverWithPaddingAndFlipThreshold(t *testing.T) {
	measure := func(anchorY, padding float32) ui.Rect {
		t.Helper()
		open := ui.NewSignal(true)
		tt := testkit.New(t, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill)).Children(func() {
				anchor := ui.Button("Open").Style(s.Position(s.Absolute), s.Top(anchorY), s.Left(40), s.Size(80, 24))
				surface.PopoverWith(anchor, open, surface.PopoverOptions{
					Placement: surface.PlacementBelowStart,
					Padding:   padding,
					MaxHeight: 240,
					Label:     prop.Str("Bounded"),
				}, func() {
					ui.Box().Style(s.Size(120, 200))
				})
			})
		}, testkit.WithSize(400, 300))

		tt.SettleFrames(2)
		return tt.MustAccessByRole(ui.RolePopup, "Bounded").Bounds
	}
	atThreshold := measure(178, 12)
	if atThreshold.H > 80.5 || atThreshold.H < 70 {
		t.Fatalf("below=80 popover height = %g, want ~80", atThreshold.H)
	}
	flipped := measure(200, 12)
	if flipped.H <= 120 || flipped.H > 182.5 {
		t.Fatalf("below=58 flipped popover height = %g, want >120 and <=182", flipped.H)
	}
}

func TestPopoverWithNoScrollAndAutoWidth(t *testing.T) {
	t.Run("NoScroll keeps fixed header footer inner scroll and focus return", func(t *testing.T) {
		open := ui.NewSignal(false)
		innerScroll := ui.NewScrollState()
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
				anchor := ui.Button("Open List").Style(s.Size(120, 32)).OnClick(func() { open.Set(!open.Peek()) })
				surface.PopoverWith(anchor, open, surface.PopoverOptions{
					Placement: surface.PlacementBelowStart,
					NoPadding: true,
					NoScroll:  true,
					MaxHeight: 160,
					Label:     prop.Str("Structured"),
				}, func() {
					ui.Text("Fixed Header").Style(s.Height(28), s.NoShrink(true))
					ui.ScrollView().TrackScroll(innerScroll).Style(s.Grow(1), s.MinHeight(0)).Children(func() {
						for i := range 20 {
							ui.Button(fmt.Sprintf("Item %02d", i)).Style(s.Height(24))
						}
					})
					ui.Button("Fixed Footer").Style(s.Height(28), s.NoShrink(true))
				})
			})
		}, testkit.WithSize(420, 320), testkit.WithMode(theme.AppearanceLight))

		tt.MustClick("Open List")
		pop := tt.MustAccessByRole(ui.RolePopup, "Structured")
		if pop.Bounds.H > 160.5 {
			t.Fatalf("NoScroll popover exceeded MaxHeight: %.1f", pop.Bounds.H)
		}
		headerBefore := tt.MustFind("Fixed Header")
		footerBefore := tt.MustFind("Fixed Footer")
		tt.Scroll(ui.Point{X: pop.Bounds.X + 40, Y: pop.Bounds.Y + 60}, 0, 80)
		if innerScroll.Y() <= 0 {
			t.Fatal("inner scroll region did not scroll under NoScroll")
		}
		headerAfter := tt.MustFind("Fixed Header")
		footerAfter := tt.MustFind("Fixed Footer")
		if headerAfter != headerBefore || footerAfter != footerBefore {
			t.Fatalf("fixed header/footer moved during inner scroll: header %+v->%+v footer %+v->%+v", headerBefore, headerAfter, footerBefore, footerAfter)
		}
		tt.Key(0, ui.KeyEscape)
		if open.Peek() || !tt.Focused("Open List") {
			t.Fatalf("NoScroll popover did not close and return focus: open=%v focused=%v", open.Peek(), tt.Focused("Open List"))
		}
	})

	t.Run("AutoWidth shrinks to content clamps narrow viewport and obeys precedence", func(t *testing.T) {
		contentW := ui.NewSignal(float32(140))
		type widthCfg struct {
			maxW, width float32
			matchAnchor bool
		}
		cfg := ui.NewSignal(widthCfg{})
		open := ui.NewSignal(true)
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
				anchor := ui.Button("Anchor").Style(s.Size(220, 32))
				ui.DynamicOn(cfg.Get, func(c widthCfg) {
					surface.PopoverWith(anchor, open, surface.PopoverOptions{
						Placement:        surface.PlacementBelowStart,
						AutoWidth:        true,
						NoPadding:        true,
						Label:            prop.Str("AutoPop"),
						MaxWidth:         c.maxW,
						Width:            c.width,
						MatchAnchorWidth: c.matchAnchor,
					}, func() {
						ui.Box().Style(s.Dynamic(func() s.Attr { return s.Size(contentW.Get(), 40) }))
					})
				})
			})
		}, testkit.WithSize(480, 260), testkit.WithMode(theme.AppearanceLight))

		pop := tt.MustAccessByRole(ui.RolePopup, "AutoPop")
		if pop.Bounds.W < 140 || pop.Bounds.W > 160 {
			t.Fatalf("AutoWidth did not shrink to natural content width: got %.1f, want ~142", pop.Bounds.W)
		}

		contentW.Set(360)
		cfg.Set(widthCfg{maxW: 240})
		tt.Frame()
		pop = tt.MustAccessByRole(ui.RolePopup, "AutoPop")
		if pop.Bounds.W > 240.5 {
			t.Fatalf("AutoWidth exceeded MaxWidth=240: got %.1f", pop.Bounds.W)
		}

		cfg.Set(widthCfg{})
		tt.Resize(200, 260)
		pop = tt.MustAccessByRole(ui.RolePopup, "AutoPop")
		if pop.Bounds.W > 176.5 {
			t.Fatalf("AutoWidth exceeded narrow viewport budget (176): got %.1f", pop.Bounds.W)
		}

		tt.Resize(480, 260)
		contentW.Set(100)
		cfg.Set(widthCfg{width: 180})
		tt.Frame()
		pop = tt.MustAccessByRole(ui.RolePopup, "AutoPop")
		if math.Abs(float64(pop.Bounds.W-180)) > 1 {
			t.Fatalf("Width did not override AutoWidth: got %.1f, want 180", pop.Bounds.W)
		}
		cfg.Set(widthCfg{width: 180, matchAnchor: true})
		tt.Frame()
		pop = tt.MustAccessByRole(ui.RolePopup, "AutoPop")
		if math.Abs(float64(pop.Bounds.W-220)) > 1 {
			t.Fatalf("MatchAnchorWidth did not override Width+AutoWidth: got %.1f, want 220", pop.Bounds.W)
		}
	})
}

func TestPopoverSuspendsInputWithoutRoom(t *testing.T) {
	for _, size := range []ui.Size{{Width: 360, Height: 240}, {Width: 360, Height: 254}, {Width: 360, Height: 256}, {Width: 4, Height: 540}} {
		t.Run(fmt.Sprintf("%gx%g", size.Width, size.Height), func(t *testing.T) {
			open := ui.NewSignal(false)
			draft := ui.NewSignal("")
			invoked := 0
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					anchor := ui.Button("Details").Style(s.Height(216)).OnClick(func() { open.Set(true) })
					surface.Popover(anchor, open, func() {
						ui.TextInput(draft).Label("Draft").AutoFocus()
						ui.Button("Apply").OnClick(func() { invoked++ })
					})
				})
			}, testkit.WithSize(360, 540), testkit.WithReduceMotion(true))
			tt.MustClick("Details")
			if !tt.Focused("Draft") {
				t.Fatal("draft did not take focus")
			}
			tt.Resize(size.Width, size.Height)
			tt.SettleFrames(2)
			tt.Type("xyz")
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyEnter)
			if draft.Peek() != "" || invoked != 0 {
				t.Fatalf("invisible popover accepted draft=%q actions=%d", draft.Peek(), invoked)
			}
			tt.Resize(360, 540)
			tt.SettleFrames(2)
			if !open.Peek() || !tt.Focused("Draft") {
				t.Fatal("popover did not resume")
			}
		})
	}
}

func TestPopoverResizeKeepsResponsiveAnchorMounted(t *testing.T) {
	open := ui.NewSignal(false)
	builds := 0
	var draft *ui.Signal[string]
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Align(s.Start)).Children(func() {
			anchor := ui.Button("Details").Style(s.Height(s.Percent(50))).OnClick(func() { open.Set(true) })
			surface.Popover(anchor, open, func() {
				builds++
				draft = ui.NewSignal("")
				ui.TextInput(draft).Label("Draft").AutoFocus()
			})
		})
	}, testkit.WithSize(360, 540))
	tt.MustClick("Details")
	tt.Type("abc")
	if builds != 1 {
		t.Fatalf("initial panel builds=%d", builds)
	}
	tt.Resize(360, 280)
	tt.SettleFrames(3)
	if builds != 1 || draft.Peek() != "abc" || !tt.Focused("Draft") {
		t.Fatalf("resizing rebuilt the panel: builds=%d focused=%v", builds, tt.Focused("Draft"))
	}
}
