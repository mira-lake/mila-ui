package surface_test

import (
	"fmt"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPopoverShortEdge(t *testing.T) {
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().AlignItems(ui.End).Justify(ui.End).Padding(12).Children(func() {
			c.Key("anchor")
			b := ui.Button(c, "详细说明").OnClick(func() { open = !open })
			surface.Popover(c, b, &open, func() {
				for i := range 20 {
					ui.Button(c, fmt.Sprintf("操作 %02d", i))
				}
			})
		})
	}, 390, 260)
	if err := tt.Click("详细说明"); err != nil {
		t.Fatal(err)
	}
	for range 21 {
		tt.Key(0, ui.KeyTab)
	}
	r, ok := tt.Find("操作 19")
	if !ok || r.X < 0 || r.Y < 0 || r.X+r.W > 390 || r.Y+r.H > 260 {
		t.Fatalf("last action unreachable: %+v", r)
	}
	tt.Key(0, ui.KeyEscape)
	if open || !tt.Focused("详细说明") {
		t.Fatal("popover failed to dismiss/restore")
	}
}
func TestHeaderImmediateEscape(t *testing.T) {
	open := false
	var scroll ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Button(c, "打开").OnClick(func() { open = true })
		surface.Surface(c, &open, surface.Options{Label: "标题"}, func() {
			surface.PanelHeader(c, surface.PanelHeaderOptions{Title: "完整的较长中文标题", OnClose: func() { open = false }})
		}, func() { ui.Text(c, "正文") }, nil, &scroll)
	}, 390, 844)
	if err := tt.Click("打开"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	if open {
		t.Fatal("automatic tip consumed Escape")
	}
	if err := tt.Click("打开"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("查看完整标题：完整的较长中文标题"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("完整的较长中文标题") {
		t.Fatal("full title absent")
	}
	tt.Key(0, ui.KeyEscape)
	if !open {
		t.Fatal("title popover closed outer dialog")
	}
	tt.Key(0, ui.KeyEscape)
	if open {
		t.Fatal("outer did not close")
	}
}

func TestTooltipKeyboardAndReducedDisclosure(t *testing.T) {
	open := false
	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Button(c, "短提示").Tooltip("补充说明")
		ui.Collapsible(c, "独立披露", &open, func() { ui.Text(c, "保留内容") })
	}, 390, 844, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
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
	if !open || !tt.HasText("保留内容") {
		t.Fatal("reduced-motion disclosure failed")
	}
}

func TestPopoverFitsShortWindowWithCenteredAnchor(t *testing.T) {
	open := false
	activated := 0
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ui.Column(c).Fill().Center().Children(func() {
			anchor := ui.Button(c.Key("anchor"), "Details").Height(32).OnClick(func() { open = true })
			surface.Popover(c.Key("details"), anchor, &open, func() {
				for _, label := range []string{"First", "Middle", "Last"} {
					ui.Button(c.Key(label), label).Height(28).OnClick(func() { activated++ })
				}
			})
		})
	}, 280, 300)
	if err := tt.Click("Details"); err != nil {
		t.Fatal(err)
	}
	tt.SetSize(240, 140)
	info, ok := tt.AccessByRole(ui.RolePopup, "")
	if r := info.Bounds; !ok || r.Y < 12 || r.Y+r.H > 128 {
		t.Fatalf("popup outside its vertical inset: %+v, found %v", r, ok)
	}
	settled := builds
	tt.Advance(time.Second)
	if builds != settled {
		t.Fatalf("settled popup rebuilt %d times at rest", builds-settled)
	}
	for range 3 {
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused("Last") {
		t.Fatal("last action did not receive focus")
	}
	if err := tt.Click("Last"); err != nil {
		t.Fatal(err)
	}
	if activated != 1 {
		t.Fatalf("last action activations = %d, want 1", activated)
	}
}

func TestPopoverKeepsFocusWhenAnEarlierOverlayMounts(t *testing.T) {
	var open, badge bool
	var draft string
	tt := ui.NewTester(func(c *ui.Context) {
		if badge {
			ui.Overlay(c, func() { ui.Box(c).Absolute().Size(8, 8) })
		}
		anchor := ui.Button(c.Key("anchor"), "Details").OnClick(func() { open = true })
		surface.Popover(c, anchor, &open, func() {
			ui.TextInput(c.Key("draft"), &draft).Label("Details draft")
		})
	}, 480, 360)
	if err := tt.Click("Details"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Details draft") {
		t.Fatal("draft did not receive focus")
	}
	badge = true
	tt.Frame()
	if !open || !tt.Focused("Details draft") {
		t.Fatal("an unrelated overlay displaced the draft's focus")
	}
}

func TestPopoverReturnsFocusAndPassesOutsidePress(t *testing.T) {
	var open bool
	var draft string
	var outsideClicks int
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Justify(ui.SpaceBetween).Children(func() {
			anchor := ui.Button(c.Key("anchor"), "Open details").OnClick(func() { open = true })
			surface.Popover(c, anchor, &open, func() {
				ui.TextInput(c.Key("draft"), &draft).Label("Details draft").AutoFocus()
			})
			ui.Button(c.Key("outside"), "Outside").OnClick(func() { outsideClicks++ })
		})
	}, 480, 360)
	if err := tt.Click("Open details"); err != nil {
		t.Fatal(err)
	}
	if !open || !tt.Focused("Details draft") {
		t.Fatal("popover did not focus the draft")
	}
	tt.Type("Retained notes")
	tt.Key(0, ui.KeyEscape)
	if open || !tt.Focused("Open details") || draft != "Retained notes" {
		t.Errorf("dismissed = %v, launcher focused = %v, draft = %q", !open, tt.Focused("Open details"), draft)
	}
	if err := tt.Click("Open details"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Outside"); err != nil {
		t.Fatal(err)
	}
	if open || outsideClicks != 1 {
		t.Fatalf("outside click left popup open = %v, activations = %d", open, outsideClicks)
	}
}

func TestPanelHeaderAnnouncesTitlePopup(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		surface.PanelHeader(c, surface.PanelHeaderOptions{Title: "Release notes", OnClose: func() {}})
	}, 260, 180)
	tt.SetLocale("en")
	const label = "Show full title: Release notes"
	trigger, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok || trigger.HasPopup == ui.PopupNone || trigger.Expanded {
		t.Fatalf("closed title trigger = %+v, found %v", trigger, ok)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Close panel"); !ok {
		t.Fatal("English close button missing")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if trigger, ok = tt.AccessByRole(ui.RoleButton, label); !ok || !trigger.Expanded {
		t.Fatalf("open title trigger = %+v, found %v", trigger, ok)
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Release notes"); !ok {
		t.Fatal("title activation did not open a popup")
	}
	tt.Key(0, ui.KeyEscape)
	if trigger, ok = tt.AccessByRole(ui.RoleButton, label); !ok || trigger.Expanded || !trigger.Focused {
		t.Fatalf("title trigger after Escape = %+v, found %v", trigger, ok)
	}
}

func TestSurfaceReturnsFocusFromInitialBodyFocus(t *testing.T) {
	var open bool
	var draft string
	var siblingID uint64
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			ui.Button(c.Key("launch"), "Open notes").OnClick(func() { open = true })
			surface.Surface(c.Key("notes"), &open, surface.Options{Label: "Notes"}, nil, func() {
				ui.TextInput(c.Key("draft"), &draft).Label("Draft").AutoFocus()
			}, nil, nil)
			siblingID = ui.Button(c, "Another action").ID()
		})
	}, 480, 360)
	closedSiblingID := siblingID
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Open notes") {
		t.Fatal("launcher did not receive focus")
	}
	tt.Key(0, ui.KeyEnter)
	if !open || !tt.Focused("Draft") {
		t.Fatal("opening did not focus the draft")
	}
	if siblingID != closedSiblingID {
		t.Error("the sibling's identity changed when the keyed surface opened")
	}
	tt.Type("Retained notes")
	tt.Key(0, ui.KeyEscape)
	if open || !tt.Focused("Open notes") || draft != "Retained notes" {
		t.Errorf("dismissed = %v, launcher focused = %v, draft = %q", !open, tt.Focused("Open notes"), draft)
	}
}

func TestPopoverWithUpwardAndEndPlacements(t *testing.T) {
	for _, tc := range []struct {
		name      string
		placement surface.Placement
		justify   ui.Align
		align     ui.Align
		wantAbove bool
		wantEnd   bool
	}{
		{"above-start", surface.PlacementAboveStart, ui.Center, ui.Start, true, false},
		{"above-end", surface.PlacementAboveEnd, ui.End, ui.End, true, true},
		{"below-end", surface.PlacementBelowEnd, ui.Start, ui.End, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := false
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Fill().Justify(tc.justify).AlignItems(tc.align).Padding(20).Children(func() {
					anchor := ui.Button(c.Key("trigger"), "Trigger").Width(96).Height(32).OnClick(func() { open = true })
					surface.PopoverWith(c.Key("pop"), anchor, &open, surface.PopoverOptions{
						Placement: tc.placement,
						Width:     220,
						Padding:   10,
						Gap:       6,
					}, func() {
						for i := range 14 {
							ui.Button(c.Key(i), fmt.Sprintf("Item %02d", i)).Height(28)
						}
					})
				})
			}, 400, 300)
			if err := tt.Click("Trigger"); err != nil {
				t.Fatal(err)
			}
			anchorInfo, ok := tt.AccessByRole(ui.RoleButton, "Trigger")
			if !ok {
				t.Fatal("trigger missing")
			}
			anchorRect := anchorInfo.Bounds
			popup, ok := tt.AccessByRole(ui.RolePopup, "")
			if !ok {
				t.Fatal("popup missing")
			}
			r := popup.Bounds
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
			if tt.FramePending() {
				t.Fatal("popover did not settle")
			}
		})
	}
}

func TestPopoverWithMatchAnchorWidthAndClamping(t *testing.T) {
	open := false
	maxW := float32(0)
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(16).Children(func() {
			anchor := ui.Button(c.Key("composer"), "Composer").Width(260).Height(32).OnClick(func() { open = true })
			surface.PopoverWith(c.Key("menu"), anchor, &open, surface.PopoverOptions{
				Placement:        surface.PlacementBelowStart,
				MatchAnchorWidth: true,
				MaxWidth:         maxW,
				NoPadding:        true,
				Gap:              4,
			}, func() {
				ui.Button(c.Key("opt"), "Option").FillWidth()
			})
		})
	}, 420, 260)
	if err := tt.Click("Composer"); err != nil {
		t.Fatal(err)
	}
	popup, ok := tt.AccessByRole(ui.RolePopup, "")
	if !ok || math.Abs(float64(popup.Bounds.W-260)) > 1 {
		t.Fatalf("popup width = %+v, want 260", popup.Bounds)
	}
	maxW = 220
	tt.Frame()
	popup, ok = tt.AccessByRole(ui.RolePopup, "")
	if !ok || math.Abs(float64(popup.Bounds.W-220)) > 1 {
		t.Fatalf("MaxWidth clamped popup = %+v, want 220", popup.Bounds)
	}
	maxW = 0
	tt.SetSize(200, 260)
	popup, ok = tt.AccessByRole(ui.RolePopup, "")
	if !ok || math.Abs(float64(popup.Bounds.W-176)) > 1 {
		t.Fatalf("viewport-clamped popup = %+v, want 176", popup.Bounds)
	}
}

func TestPopoverLiveAnchorBoundsTrackingWithoutIdleLoops(t *testing.T) {
	open := false
	anchorH := float32(40)
	anchorW := float32(240)
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Justify(ui.End).AlignItems(ui.Start).Padding(16).Children(func() {
			anchor := ui.Button(c.Key("composer"), "Composer").Width(anchorW).Height(anchorH).OnClick(func() { open = true })
			surface.PopoverWith(c.Key("suggest"), anchor, &open, surface.PopoverOptions{
				Placement:        surface.PlacementAboveStart,
				MatchAnchorWidth: true,
			}, func() {
				for i := range 12 {
					ui.Button(c.Key(i), fmt.Sprintf("Command %02d", i)).Height(28)
				}
			})
		})
	}, 420, 300)
	if err := tt.Click("Composer"); err != nil {
		t.Fatal(err)
	}
	anchorInfo, ok := tt.AccessByRole(ui.RoleButton, "Composer")
	if !ok {
		t.Fatal("anchor missing")
	}
	anchorRect := anchorInfo.Bounds
	popup, ok := tt.AccessByRole(ui.RolePopup, "")
	if !ok {
		t.Fatal("popup missing")
	}
	if math.Abs(float64(popup.Bounds.W-240)) > 1 || popup.Bounds.Y < 11.5 || popup.Bounds.Y+popup.Bounds.H > anchorRect.Y-3.5 {
		t.Fatalf("initial upward popup = %+v for anchor %+v", popup.Bounds, anchorRect)
	}
	settled := builds
	tt.Advance(time.Second)
	if builds != settled || tt.FramePending() {
		t.Fatalf("settled popup rebuilt %d times, pending=%v", builds-settled, tt.FramePending())
	}

	// Simulate an auto-growing composer at fixed window size.
	anchorH = 140
	tt.Frame()
	anchorInfo, _ = tt.AccessByRole(ui.RoleButton, "Composer")
	anchorRect = anchorInfo.Bounds
	popup, ok = tt.AccessByRole(ui.RolePopup, "")
	if !ok {
		t.Fatal("popup disappeared after anchor growth")
	}
	if popup.Bounds.Y < 11.5 || popup.Bounds.Y+popup.Bounds.H > anchorRect.Y-3.5 {
		t.Fatalf("upward popup clipped after anchor growth: popup=%+v anchor=%+v", popup.Bounds, anchorRect)
	}
	settled = builds
	tt.Advance(time.Second)
	if builds != settled || tt.FramePending() {
		t.Fatalf("popup after anchor growth rebuilt %d times, pending=%v", builds-settled, tt.FramePending())
	}

	// Simulate a split-pane widening the anchor at fixed window size.
	anchorW = 320
	tt.Frame()
	popup, ok = tt.AccessByRole(ui.RolePopup, "")
	if !ok || math.Abs(float64(popup.Bounds.W-320)) > 1 {
		t.Fatalf("popup did not track resized anchor width in one frame: %+v", popup.Bounds)
	}
	settled = builds
	tt.Advance(time.Second)
	if builds != settled || tt.FramePending() {
		t.Fatalf("popup after anchor width resize rebuilt %d times, pending=%v", builds-settled, tt.FramePending())
	}
}

func TestPopoverWithTransformedPanelDoesNotLoop(t *testing.T) {
	open, builds := true, 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(16).Children(func() {
			anchor := ui.Button(c.Key("anchor"), "Trigger").Size(160, 32)
			panel := surface.PopoverWith(c.Key("pop"), anchor, &open, surface.PopoverOptions{
				Placement:        surface.PlacementBelowStart,
				MatchAnchorWidth: true,
			}, func() {
				ui.Text(c, "Transformed popover content")
			})
			if panel.Valid() {
				panel.Scale(.98, .98)
			}
		})
	}, 480, 320)

	if _, ok := tt.AccessByRole(ui.RolePopup, ""); !ok {
		t.Fatal("transformed popover missing")
	}
	settled := builds
	tt.Advance(time.Second)
	if builds != settled || tt.FramePending() {
		t.Fatalf("steady transformed PopoverWith kept rebuilding: %d extra builds, pending=%v", builds-settled, tt.FramePending())
	}
}

func TestStylePopoverElevatedSurfaceAndNarrowGuard(t *testing.T) {
	for _, dark := range []bool{false, true} {
		skin := theme.Theme(dark)
		want := theme.TokensFor(skin).Surface.Overlay
		open := true
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(skin)
			ui.Column(c).Fill().Padding(16).Children(func() {
				anchor := ui.Button(c.Key("anchor"), "Open")
				surface.Popover(c.Key("pop"), anchor, &open, func() {
					ui.Box(c).Size(120, 48)
				})
			})
		}, 320, 240)
		popup, ok := tt.AccessByRole(ui.RolePopup, "")
		if !ok {
			t.Fatalf("dark=%v: popup missing", dark)
		}
		got := tt.Image().RGBAAt(int(popup.Bounds.X+popup.Bounds.W/2), int(popup.Bounds.Y+popup.Bounds.H/2))
		if got.R != want.R || got.G != want.G || got.B != want.B {
			t.Fatalf("dark=%v: popover surface = %v, want elevated %v", dark, got, want)
		}
		// Narrow window below 2*popoverEdge must not produce negative width.
		tt.SetSize(16, 120)
		popup, ok = tt.AccessByRole(ui.RolePopup, "")
		if ok && popup.Bounds.W < 0 {
			t.Fatalf("dark=%v: narrow window produced negative width %+v", dark, popup.Bounds)
		}
	}
}

func TestApplyFloatingUnifiedElevationAndOLEDBlack(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
		want := theme.TokensFor(app.Theme).Surface.Overlay
		open := true
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, app)
			ui.Column(c).Fill().Padding(24).Background(app.Theme.Background).Children(func() {
				anchor := ui.Button(c.Key("anchor"), "Open")
				surface.Popover(c.Key("pop"), anchor, &open, func() {
					ui.Box(c).Size(120, 48)
				})
			})
		}, 320, 240)
		popup, ok := tt.AccessByRole(ui.RolePopup, "")
		if !ok {
			t.Fatalf("mode=%s: popup missing", mode)
		}
		img := tt.Image()
		got := img.RGBAAt(int(popup.Bounds.X+popup.Bounds.W/2), int(popup.Bounds.Y+popup.Bounds.H/2))
		if got.R != want.R || got.G != want.G || got.B != want.B {
			t.Fatalf("mode=%s: floating center = %v, want %v", mode, got, want)
		}
		if mode == theme.AppearanceBlack {
			// OLED black floating panels stay shadow-free outside their perimeter.
			below := img.RGBAAt(int(popup.Bounds.X+popup.Bounds.W/2), int(popup.Bounds.Y+popup.Bounds.H+8))
			if below.R != 0 || below.G != 0 || below.B != 0 {
				t.Fatalf("mode=black: unexpected shadow bleed below panel = %v", below)
			}
		}
	}
}

func TestApplyFloatingRespectsOverlayMaterialAndClearsOLEDShadows(t *testing.T) {
	page := ui.RGB(218, 119, 86)
	pagePixel := color.RGBA{R: page.R, G: page.G, B: page.B, A: 255}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/highContrast=%t", mode, highContrast), func(t *testing.T) {
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: highContrast, PanelMaterial: theme.PanelTranslucent})
				tt := ui.NewTester(func(c *ui.Context) {
					theme.Adopt(c, app)
					ui.Box(c).Fill().Background(page).Padding(32).Children(func() {
						panel := ui.Box(c).Size(120, 80).
							Shadow(0, 0, 14, 8, ui.Hex("#ff0000")).
							InsetShadow(0, 1, 0, 0, ui.Hex("#ff0000"))
						theme.TokensOf(c).ApplyFloatingMaterial(panel)
					})
				}, 200, 160)
				img := tt.Image()
				face := img.RGBAAt(90, 70)
				if mode == theme.AppearanceBlack {
					black := color.RGBA{A: 255}
					if top := img.RGBAAt(90, 32); face != black || top != black {
						t.Errorf("OLED face = %v, top = %v, want %v", face, top, black)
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
	app.Theme.Surface = ui.Hex("#272725")
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		ui.Row(c).Fill().Background(ui.Hex("#ffffff")).Padding(16).Gap(16).Children(func() {
			surface.Card(c, surface.CardInfo).Size(80, 80)
			surface.Card(c, surface.CardQuestion).Size(80, 80)
		})
	}, 208, 112)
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
		build func(*ui.Context, *bool, *theme.Appearance)
	}{
		{"Surface", func(c *ui.Context, open *bool, app *theme.Appearance) {
			surface.Surface(c, open, surface.Options{Label: "Panel"}, nil, nil, nil, nil)
		}},
		{"Dialog", func(c *ui.Context, open *bool, app *theme.Appearance) {
			surface.Dialog(c, open, surface.DialogOptions{Title: "Panel"}, func() { ui.Box(c).Height(160) }, nil, nil)
		}},
		{"Drawer", func(c *ui.Context, open *bool, app *theme.Appearance) {
			surface.Drawer(c, open, surface.DrawerOptions{Title: "Panel"}, nil, nil, nil)
		}},
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, PanelMaterial: theme.PanelTranslucent})
		for _, panel := range panels {
			t.Run(string(mode)+"/"+panel.name, func(t *testing.T) {
				open := true
				tt := ui.NewTester(func(c *ui.Context) {
					theme.Adopt(c, app)
					ui.Box(c).Fill().Background(ui.Hex("#ffffff"))
					panel.build(c, &open, app)
				}, 960, 540)
				tt.Advance(time.Second)
				info, ok := tt.AccessByRole(ui.RoleDialog, "Panel")
				if !ok {
					t.Fatal("missing modal")
				}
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
	var open [2]bool
	anchorWidths := [2]float32{120, 220}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(16).Gap(100).AlignItems(ui.Start).Children(func() {
			for i, width := range anchorWidths {
				anchor := ui.Button(c.Key(i), fmt.Sprintf("Trigger %d", i)).Width(width)
				if open[i] {
					surface.PopoverWith(c.Key(fmt.Sprintf("pop-%d", i)), anchor, &open[i],
						surface.PopoverOptions{MatchAnchorWidth: true}, func() { ui.Text(c, "Details") }).
						Label(fmt.Sprintf("Details %d", i))
				}
			}
		})
	}, 540, 420)
	for cycle := range 6 {
		open = [2]bool{cycle%2 == 0, cycle%2 != 0}
		tt.Frame()
		open = [2]bool{true, true}
		anchorWidths[0], anchorWidths[1] = anchorWidths[1], anchorWidths[0]
		tt.Frame()
		for i, width := range anchorWidths {
			popup, ok := tt.AccessByRole(ui.RolePopup, fmt.Sprintf("Details %d", i))
			if !ok || popup.Bounds.W != width {
				t.Fatalf("cycle %d popup %d: present=%v width=%v want %v", cycle, i, ok, popup.Bounds.W, width)
			}
		}
		if tt.FramePending() {
			t.Fatal("remounted popovers did not settle")
		}
		open = [2]bool{}
		tt.Frame()
	}
}

type sentinelMaterial struct{}

func (sentinelMaterial) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	p.FillRadii(box, radii, ui.Hex("#f00080"))
}

func TestOpaqueOverlaySurfaceReplacesPriorMaterial(t *testing.T) {
	styles := []struct {
		name  string
		apply func(*ui.Context, ui.Element) ui.Element
	}{
		{"floating", func(c *ui.Context, panel ui.Element) ui.Element {
			return theme.TokensOf(c).ApplyFloatingMaterial(panel)
		}},
		{"popover", surface.StylePopover},
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, style := range styles {
			t.Run(string(mode)+"/"+style.name, func(t *testing.T) {
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, PanelMaterial: theme.PanelSolid})
				translucent := *app
				translucent.Overlay = ui.Hex("#f00080").Alpha(.5)
				face := app.Overlay
				if mode == theme.AppearanceBlack {
					face = app.Tokens().Surface.Canvas
				}
				tt := ui.NewTester(func(c *ui.Context) {
					theme.Adopt(c, app)
					ui.Box(c).Fill().Center().Children(func() {
						panel := ui.Box(c).Material(sentinelMaterial{})
						translucent.Tokens().ApplyFloatingMaterial(panel)
						style.apply(c, panel).Size(80, 80)
					})
				}, 160, 160)
				want := color.RGBA{R: face.R, G: face.G, B: face.B, A: 255}
				if got := tt.Image().RGBAAt(80, 80); got != want {
					t.Errorf("overlay face = %v, want solid %v", got, want)
				}
			})
		}
	}
}

func TestPopoverWithPaddingAndFlipThreshold(t *testing.T) {
	// With viewport height 300, edge 12, gap 6, anchor height 24:
	// anchorY=200 gives below = 300-200-24-12-6 = 58 (<80), flipping above (above = 182).
	// anchorY=178 gives below = 300-178-24-12-6 = 80 (>=80), staying below (room = 80).
	measure := func(anchorY, padding float32) ui.Rect {
		t.Helper()
		open := true
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Fill().Children(func() {
				anchor := ui.Button(c.Key("a"), "Open").Absolute().Top(anchorY).Left(40).Size(80, 24)
				surface.PopoverWith(c.Key("p"), anchor, &open, surface.PopoverOptions{
					Placement: surface.PlacementBelowStart,
					Padding:   padding,
					MaxHeight: 240,
				}, func() {
					ui.Box(c).Height(200).Width(120)
				}).Label("Bounded")
			})
		}, 400, 300)
		tt.Frame()
		pop, ok := tt.AccessByRole(ui.RolePopup, "Bounded")
		if !ok {
			t.Fatal("popover missing")
		}
		return pop.Bounds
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
		open := false
		var innerScroll ui.ScrollState
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Fill().Padding(16).Children(func() {
				anchor := ui.Button(c.Key("anchor"), "Open List").Size(120, 32).OnClick(func() { open = !open })
				surface.PopoverWith(c.Key("pop"), anchor, &open, surface.PopoverOptions{
					Placement: surface.PlacementBelowStart,
					NoPadding: true,
					NoScroll:  true,
					MaxHeight: 160,
				}, func() {
					ui.Text(c, "Fixed Header").Height(28).Shrink(0)
					ui.Scroll(c.Key("inner")).TrackScroll(&innerScroll).Grow(1).MinHeight(0).Children(func() {
						for i := range 20 {
							ui.Button(c.Key(i), fmt.Sprintf("Item %02d", i)).Height(24)
						}
					})
					ui.Button(c.Key("footer"), "Fixed Footer").Height(28).Shrink(0)
				}).Label("Structured")
			})
		}, 420, 320)

		if err := tt.Click("Open List"); err != nil {
			t.Fatal(err)
		}
		pop, ok := tt.AccessByRole(ui.RolePopup, "Structured")
		if !ok {
			t.Fatal("NoScroll popover missing")
		}
		if pop.Bounds.H > 160.5 {
			t.Fatalf("NoScroll popover exceeded MaxHeight: %.1f", pop.Bounds.H)
		}
		headerBefore, ok1 := tt.Find("Fixed Header")
		footerBefore, ok2 := tt.Find("Fixed Footer")
		if !ok1 || !ok2 {
			t.Fatalf("missing fixed header/footer: header=%v footer=%v", ok1, ok2)
		}
		tt.Scroll(pop.Bounds.X+40, pop.Bounds.Y+60, 0, 80)
		if innerScroll.Y <= 0 {
			t.Fatal("inner scroll region did not scroll under NoScroll")
		}
		headerAfter, _ := tt.Find("Fixed Header")
		footerAfter, _ := tt.Find("Fixed Footer")
		if headerAfter != headerBefore || footerAfter != footerBefore {
			t.Fatalf("fixed header/footer moved during inner scroll: header %+v->%+v footer %+v->%+v", headerBefore, headerAfter, footerBefore, footerAfter)
		}
		tt.Key(0, ui.KeyEscape)
		if open || !tt.Focused("Open List") {
			t.Fatalf("NoScroll popover did not close and return focus: open=%v focused=%v", open, tt.Focused("Open List"))
		}
	})

	t.Run("AutoWidth shrinks to content clamps narrow viewport and obeys precedence", func(t *testing.T) {
		opts := surface.PopoverOptions{
			Placement: surface.PlacementBelowStart,
			AutoWidth: true,
			NoPadding: true,
		}
		contentW := float32(140)
		open := true
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Fill().Padding(16).Children(func() {
				anchor := ui.Button(c.Key("anchor"), "Anchor").Size(220, 32)
				surface.PopoverWith(c.Key("pop"), anchor, &open, opts, func() {
					ui.Box(c).Size(contentW, 40)
				}).Label("AutoPop")
			})
		}, 480, 260)

		pop, ok := tt.AccessByRole(ui.RolePopup, "AutoPop")
		if !ok {
			t.Fatal("AutoWidth popover missing")
		}
		if pop.Bounds.W < 140 || pop.Bounds.W > 160 {
			t.Fatalf("AutoWidth did not shrink to natural content width: got %.1f, want ~142", pop.Bounds.W)
		}

		contentW = 360
		opts.MaxWidth = 240
		tt.Frame()
		pop, _ = tt.AccessByRole(ui.RolePopup, "AutoPop")
		if pop.Bounds.W > 240.5 {
			t.Fatalf("AutoWidth exceeded MaxWidth=240: got %.1f", pop.Bounds.W)
		}

		opts.MaxWidth = 0
		tt.SetSize(200, 260)
		pop, _ = tt.AccessByRole(ui.RolePopup, "AutoPop")
		if pop.Bounds.W > 176.5 {
			t.Fatalf("AutoWidth exceeded narrow viewport budget (176): got %.1f", pop.Bounds.W)
		}

		tt.SetSize(480, 260)
		contentW = 100
		opts.Width = 180
		tt.Frame()
		pop, _ = tt.AccessByRole(ui.RolePopup, "AutoPop")
		if math.Abs(float64(pop.Bounds.W-180)) > 1 {
			t.Fatalf("Width did not override AutoWidth: got %.1f, want 180", pop.Bounds.W)
		}
		opts.MatchAnchorWidth = true
		tt.Frame()
		pop, _ = tt.AccessByRole(ui.RolePopup, "AutoPop")
		if math.Abs(float64(pop.Bounds.W-220)) > 1 {
			t.Fatalf("MatchAnchorWidth did not override Width+AutoWidth: got %.1f, want 220", pop.Bounds.W)
		}
	})
}
