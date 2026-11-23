package menu_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestActionMenuHoldEdgeContrast(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			a := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: highContrast})
			tok := theme.TokensForAppearance(a)
			custom := menu.MenuHighlight{
				Background: tok.Progress.Active,
				Text:       theme.ContrastInk(tok.Progress.Active, tok.Text.Primary, tok.Surface.Canvas),
			}
			for _, row := range []struct {
				name      string
				highlight *menu.MenuHighlight
				danger    bool
			}{
				{name: "default"},
				{name: "custom", highlight: &custom},
				{name: "danger", danger: true},
			} {
				for _, pointer := range []bool{false, true} {
					inputName := "keyboard"
					if pointer {
						inputName = "pointer"
					}
					t.Run(fmt.Sprintf("%s/contrast=%t/%s/%s", mode, highContrast, row.name, inputName), func(t *testing.T) {
						var state menu.ActionMenuState
						tt := ui.NewTester(func(c *ui.Context) {
							c.SetTheme(a.Theme)
							menu.ActionMenu(c, &state, menu.ActionMenuOptions{
								ObjectID: "original", TriggerLabel: "Actions", Appearance: a,
								Actions: []menu.ActionItem{{
									ID: "confirm", Label: "Hold to confirm", Danger: row.danger,
									Highlight: row.highlight, HoldDuration: time.Second,
									Invoke: func(string) { t.Fatal("hold confirmed early") },
								}},
							}, ui.Element{})
						}, 400, 200)
						menuClick(t, tt, "Actions")
						tt.Advance(time.Second)
						r := menuAccess(t, tt, ui.RoleMenuItem, "Hold to confirm").Bounds
						sampleAt := func(x, y int) ui.Color {
							p := tt.Image().RGBAAt(x, y)
							return ui.RGB(p.R, p.G, p.B)
						}
						unfilledX, topY, botY := int(r.X+r.W-12), int(r.Y+4), int(r.Y+r.H-5)

						if pointer {
							tt.Move(r.X+r.W-8, r.Y+r.H/2)
							tt.Press(r.X+r.W-8, r.Y+r.H/2)
						} else {
							tt.Key(0, ui.KeyEnd)
							tt.KeyDown(ui.KeySpace)
						}

						tt.Advance(250 * time.Millisecond)
						unfilledColor := sampleAt(unfilledX, topY)
						if row.highlight != nil && mode != theme.AppearanceBlack &&
							unfilledColor != custom.Background {
							t.Fatalf("custom face = %v, want %v", unfilledColor, custom.Background)
						}
						filledTop := sampleAt(int(r.X+r.W*.12), topY)
						filledBot := sampleAt(int(r.X+r.W*.12), botY)
						if filledTop != filledBot {
							t.Fatalf("full-row hold fill inconsistent vertically: top=%v bottom=%v", filledTop, filledBot)
						}
						if filledTop == unfilledColor {
							t.Fatalf("filled region matches unfilled face %v", unfilledColor)
						}
						if row.danger {
							wantDangerFill := theme.Composite(tok.Status.Danger.SurfaceHover, unfilledColor)
							if mode == theme.AppearanceBlack {
								wantDangerFill = tok.Status.Danger.SurfacePressed
							}
							if !rgbaNear(
								color.RGBA{R: filledTop.R, G: filledTop.G, B: filledTop.B, A: 255},
								color.RGBA{R: wantDangerFill.R, G: wantDangerFill.G, B: wantDangerFill.B, A: 255},
								1,
							) {
								t.Fatalf("danger hold fill = %v, want restrained danger fill %v", filledTop, wantDangerFill)
							}
						}
						if sampleAt(int(r.X+r.W*.5), topY) != unfilledColor || sampleAt(int(r.X+r.W*.5), botY) != unfilledColor {
							t.Fatalf("unfilled half at 25%% changed unexpectedly")
						}
						// Verify the leading edge is clearly visible (>= 3:1 against BOTH
						// unfilled and filled regions) across the full row height.
						edge25X := int(r.X + r.W*.25 - 1)
						edgeTop, edgeBot := sampleAt(edge25X, topY), sampleAt(edge25X, botY)
						if edgeTop != edgeBot {
							t.Fatalf("leading edge does not span full row height: top=%v bottom=%v", edgeTop, edgeBot)
						}
						if ratio := theme.ContrastRatio(edgeTop, unfilledColor); ratio < theme.ContrastNonText {
							t.Fatalf("leading edge contrast vs unfilled = %.2f (%v vs %v), want >= 3:1", ratio, edgeTop, unfilledColor)
						}
						if ratio := theme.ContrastRatio(edgeTop, filledTop); ratio < theme.ContrastNonText {
							t.Fatalf("leading edge contrast vs filled = %.2f (%v vs %v), want >= 3:1", ratio, edgeTop, filledTop)
						}
						// Verify label ink remains AA-legible (>= 4.5:1) over both filled and unfilled regions,
						// and that the leading edge never equals the label ink (which would swallow strokes).
						labelInk := tok.Text.Primary
						switch {
						case mode != theme.AppearanceBlack && row.highlight != nil:
							labelInk = row.highlight.Text
						case row.danger:
							labelInk = tok.Action.DangerText
						}
						if edgeTop == labelInk {
							t.Fatalf("leading edge %v matches label ink %v and would swallow strokes", edgeTop, labelInk)
						}
						if ratio := theme.ContrastRatio(labelInk, filledTop); ratio < theme.ContrastNormalText {
							t.Fatalf("label ink contrast on filled region = %.2f (%v on %v), want >= 4.5:1", ratio, labelInk, filledTop)
						}
						if ratio := theme.ContrastRatio(labelInk, unfilledColor); ratio < theme.ContrastNormalText {
							t.Fatalf("label ink contrast on unfilled region = %.2f (%v on %v), want >= 4.5:1", ratio, labelInk, unfilledColor)
						}

						// Advance to 70%: verify full-height filled region advances rightward,
						// occupying the full row height (not a 3 DIP bottom strip).
						tt.Advance(450 * time.Millisecond)
						if midTop, midBot := sampleAt(int(r.X+r.W*.5), topY), sampleAt(int(r.X+r.W*.5), botY); midTop != filledTop || midBot != filledTop {
							t.Fatalf("full-row fill did not advance across middle: top=%v bottom=%v, want %v", midTop, midBot, filledTop)
						}
						if endTop, endBot := sampleAt(int(r.X+r.W*.85), topY), sampleAt(int(r.X+r.W*.85), botY); endTop != unfilledColor || endBot != unfilledColor {
							t.Fatalf("unfilled tail at 70%% changed: top=%v bottom=%v, want %v", endTop, endBot, unfilledColor)
						}
						edge70X := int(r.X + r.W*.70 - 1)
						changedRows := 0
						img70 := tt.Image()
						for y := int(r.Y) + 2; y < int(r.Y+r.H)-2; y++ {
							if img70.RGBAAt(edge70X, y) != (color.RGBA{R: unfilledColor.R, G: unfilledColor.G, B: unfilledColor.B, A: 255}) {
								changedRows++
							}
						}
						if minRows := int(r.H) - 6; changedRows < minRows {
							t.Fatalf("leading edge height = %d rows, want at least %d (full row height %.0f)", changedRows, minRows, r.H)
						}
						edge70 := sampleAt(edge70X, topY)
						if theme.ContrastRatio(edge70, unfilledColor) < theme.ContrastNonText ||
							theme.ContrastRatio(edge70, filledTop) < theme.ContrastNonText {
							t.Fatalf("moved leading edge contrast vs unfilled=%.2f filled=%.2f, want >= 3:1 on both",
								theme.ContrastRatio(edge70, unfilledColor), theme.ContrastRatio(edge70, filledTop))
						}
						if pointer {
							tt.Release(r.X+r.W-8, r.Y+r.H/2)
						} else {
							tt.KeyUp(ui.KeySpace)
						}
					})
				}
			}
		}
	}
}

func TestActionMenuHoldCustomHighlightEdgeCases(t *testing.T) {
	cases := []struct {
		name               string
		mode               theme.AppearanceMode
		highlight          menu.MenuHighlight
		labelInk           ui.Color // zero means resolved from highlight/theme
		expectAA           bool
		allowUnchangedFill bool // true when no fill shift can preserve AA contrast
	}{
		{
			name:      "light-midgray-black",
			mode:      theme.AppearanceLight,
			highlight: menu.MenuHighlight{Background: ui.Hex("#757575"), Text: ui.Hex("#000000")},
			labelInk:  ui.Hex("#000000"),
			expectAA:  true,
		},
		{
			name:      "dark-midgray-black",
			mode:      theme.AppearanceDark,
			highlight: menu.MenuHighlight{Background: ui.Hex("#757575"), Text: ui.Hex("#000000")},
			labelInk:  ui.Hex("#000000"),
			expectAA:  true,
		},
		{
			name:      "light-midgray-white",
			mode:      theme.AppearanceLight,
			highlight: menu.MenuHighlight{Background: ui.Hex("#757575"), Text: ui.Hex("#ffffff")},
			labelInk:  ui.Hex("#ffffff"),
			expectAA:  true,
		},
		{
			name:      "dark-midgray-white",
			mode:      theme.AppearanceDark,
			highlight: menu.MenuHighlight{Background: ui.Hex("#757575"), Text: ui.Hex("#ffffff")},
			labelInk:  ui.Hex("#ffffff"),
			expectAA:  true,
		},
		{
			name:               "light-white-midgray",
			mode:               theme.AppearanceLight,
			highlight:          menu.MenuHighlight{Background: ui.Hex("#ffffff"), Text: ui.Hex("#757575")},
			labelInk:           ui.Hex("#757575"),
			expectAA:           true,
			allowUnchangedFill: true,
		},
		{
			name:               "dark-white-midgray",
			mode:               theme.AppearanceDark,
			highlight:          menu.MenuHighlight{Background: ui.Hex("#ffffff"), Text: ui.Hex("#757575")},
			labelInk:           ui.Hex("#757575"),
			expectAA:           true,
			allowUnchangedFill: true,
		},
		{
			name:               "light-black-midgray",
			mode:               theme.AppearanceLight,
			highlight:          menu.MenuHighlight{Background: ui.Hex("#000000"), Text: ui.Hex("#757575")},
			labelInk:           ui.Hex("#757575"),
			expectAA:           true,
			allowUnchangedFill: true,
		},
		{
			name:               "dark-black-midgray",
			mode:               theme.AppearanceDark,
			highlight:          menu.MenuHighlight{Background: ui.Hex("#000000"), Text: ui.Hex("#757575")},
			labelInk:           ui.Hex("#757575"),
			expectAA:           true,
			allowUnchangedFill: true,
		},
		{
			name:      "light-translucent-3pct-black",
			mode:      theme.AppearanceLight,
			highlight: menu.MenuHighlight{Background: ui.Hex("#000000").Alpha(.03), Text: ui.Hex("#000000")},
			labelInk:  ui.Hex("#000000"),
			expectAA:  true,
		},
		{
			name:      "light-zero-fields",
			mode:      theme.AppearanceLight,
			highlight: menu.MenuHighlight{},
			expectAA:  true,
		},
		{
			name:      "dark-zero-fields",
			mode:      theme.AppearanceDark,
			highlight: menu.MenuHighlight{},
			expectAA:  true,
		},
		{
			name:      "light-bg-only",
			mode:      theme.AppearanceLight,
			highlight: menu.MenuHighlight{Background: ui.Hex("#2867a8")},
			labelInk:  ui.Hex("#ffffff"),
			expectAA:  true,
		},
		{
			name:      "dark-bg-only",
			mode:      theme.AppearanceDark,
			highlight: menu.MenuHighlight{Background: ui.Hex("#f5f5f5")},
			expectAA:  true,
		},
		{
			name:      "light-bg-only-midgray",
			mode:      theme.AppearanceLight,
			highlight: menu.MenuHighlight{Background: ui.Hex("#808080")},
			expectAA:  true,
		},
		{
			name:      "dark-bg-only-midgray",
			mode:      theme.AppearanceDark,
			highlight: menu.MenuHighlight{Background: ui.Hex("#808080")},
			expectAA:  true,
		},
		{
			name:      "light-degenerate-same-color",
			mode:      theme.AppearanceLight,
			highlight: menu.MenuHighlight{Background: ui.Hex("#808080"), Text: ui.Hex("#808080")},
			labelInk:  ui.Hex("#808080"),
			expectAA:  false,
		},
	}
	for _, tc := range cases {
		for _, highContrast := range []bool{false, true} {
			for _, pointer := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/hc=%t/ptr=%t", tc.name, highContrast, pointer), func(t *testing.T) {
					a := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode, HighContrast: highContrast})
					tok := theme.TokensForAppearance(a)
					h := tc.highlight
					var state menu.ActionMenuState
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(a.Theme)
						menu.ActionMenu(c, &state, menu.ActionMenuOptions{
							ObjectID: "original", TriggerLabel: "Actions", Appearance: a,
							Actions: []menu.ActionItem{{
								ID: "confirm", Label: "Hold to confirm",
								Highlight: &h, HoldDuration: time.Second,
								Invoke: func(string) { t.Fatal("hold confirmed early") },
							}},
						}, ui.Element{})
					}, 400, 200)
					menuClick(t, tt, "Actions")
					tt.Advance(time.Second)
					r := menuAccess(t, tt, ui.RoleMenuItem, "Hold to confirm").Bounds
					if pointer {
						tt.Move(r.X+r.W-8, r.Y+r.H/2)
						tt.Press(r.X+r.W-8, r.Y+r.H/2)
					} else {
						tt.Key(0, ui.KeyEnd)
						tt.KeyDown(ui.KeySpace)
					}
					tt.Advance(300 * time.Millisecond)
					img := tt.Image()
					sampleAt := func(x, y int) ui.Color {
						p := img.RGBAAt(x, y)
						return ui.RGB(p.R, p.G, p.B)
					}
					topY := int(r.Y + 4)
					unfilled := sampleAt(int(r.X+r.W-12), topY)
					filled := sampleAt(int(r.X+r.W*.12), topY)
					edgeX := int(r.X + r.W*.30 - 1)
					edge := sampleAt(edgeX, topY)
					if !tc.allowUnchangedFill && filled == unfilled {
						t.Fatalf("filled region matches unfilled face %v", unfilled)
					}
					if tc.expectAA {
						fg := tc.labelInk
						if fg.A == 0 {
							if tc.highlight.Background.A > 0 {
								whitePole := tok.Status.Danger.OnFill
								darkPole := theme.ContrastInk(whitePole, tok.Text.Primary, tok.Surface.Inset)
								fg = theme.ContrastInk(unfilled, whitePole, darkPole)
								if theme.ContrastRatio(fg, unfilled) < theme.ContrastNormalText {
									fg = theme.ContrastInk(unfilled, whitePole, ui.Hex("#000000"))
								}
							} else {
								fg = tok.Text.Primary
							}
						}
						if ratio := theme.ContrastRatio(fg, filled); ratio < theme.ContrastNormalText {
							t.Fatalf("filled label contrast = %.2f (%v on %v), want >= 4.5:1", ratio, fg, filled)
						}
						if ratio := theme.ContrastRatio(fg, unfilled); ratio < theme.ContrastNormalText {
							t.Fatalf("unfilled label contrast = %.2f (%v on %v), want >= 4.5:1", ratio, fg, unfilled)
						}
						if edge == fg {
							t.Fatalf("leading edge %v equals label ink %v", edge, fg)
						}
						if ratio := theme.ContrastRatio(fg, edge); ratio < 1.30 {
							t.Fatalf("label-on-edge contrast = %.2f (%v on %v), want >= 1.30:1", ratio, fg, edge)
						}
						if ratio := theme.ContrastRatio(edge, unfilled); ratio < theme.ContrastNonText {
							t.Fatalf("edge contrast vs unfilled = %.2f (%v vs %v), want >= 3:1", ratio, edge, unfilled)
						}
						if ratio := theme.ContrastRatio(edge, filled); ratio < theme.ContrastNonText {
							t.Fatalf("edge contrast vs filled = %.2f (%v vs %v), want >= 3:1", ratio, edge, filled)
						}
						// Confirm label glyphs are actually painted (not transparent) on the
						// unfilled right side of the row away from the leading edge, and that
						// the strongest painted glyph pixel actually meets AA (>= 4.5:1).
						glyphPixels := 0
						maxGlyphContrast := 1.0
						for y := int(r.Y + r.H*.25); y < int(r.Y+r.H*.75); y++ {
							for x := edgeX + 4; x < int(r.X+r.W-12); x++ {
								if px := sampleAt(x, y); px != unfilled {
									glyphPixels++
									if c := theme.ContrastRatio(px, unfilled); c > maxGlyphContrast {
										maxGlyphContrast = c
									}
								}
							}
						}
						if glyphPixels < 10 {
							t.Fatalf("rendered label glyph pixels on unfilled side = %d, want >= 10 (label may be transparent)", glyphPixels)
						}
						if maxGlyphContrast < theme.ContrastNormalText {
							t.Fatalf("rendered label peak contrast on unfilled = %.2f, want >= 4.5:1", maxGlyphContrast)
						}
					} else if edge == unfilled || edge == filled {
						t.Fatalf("degenerate highlight lost visible edge: unfilled=%v filled=%v edge=%v", unfilled, filled, edge)
					}
					if pointer {
						tt.Release(r.X+r.W-8, r.Y+r.H/2)
					} else {
						tt.KeyUp(ui.KeySpace)
					}
				})
			}
		}
	}
}

func TestActionMenuHoldTranslucentPanelBackdrop(t *testing.T) {
	t.Run("light-22pct-black-white-text-on-black", func(t *testing.T) {
		for _, highContrast := range []bool{false, true} {
			for _, pointer := range []bool{false, true} {
				t.Run(fmt.Sprintf("hc=%t/ptr=%t", highContrast, pointer), func(t *testing.T) {
					a := theme.NewAppearance(theme.AppearanceOptions{
						Mode:           theme.AppearanceLight,
						HighContrast:   highContrast,
						OverlayOpacity: .5,
					})
					highlight := menu.MenuHighlight{
						Background: ui.Hex("#000000").Alpha(.22),
						Text:       ui.Hex("#ffffff"),
					}
					var state menu.ActionMenuState
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(a.Theme)
						ui.Column(c).Fill().Background(ui.Hex("#000000")).Padding(16).Children(func() {
							menu.ActionMenu(c, &state, menu.ActionMenuOptions{
								ObjectID: "original", TriggerLabel: "Actions", Appearance: a,
								Actions: []menu.ActionItem{{
									ID: "confirm", Label: "Hold to confirm",
									Highlight: &highlight, HoldDuration: time.Second,
									Invoke: func(string) { t.Fatal("hold confirmed early") },
								}},
							}, ui.Element{})
						})
					}, 400, 220)
					menuClick(t, tt, "Actions")
					tt.Advance(time.Second)
					r := menuAccess(t, tt, ui.RoleMenuItem, "Hold to confirm").Bounds
					if pointer {
						tt.Move(r.X+r.W-8, r.Y+r.H/2)
						tt.Press(r.X+r.W-8, r.Y+r.H/2)
					} else {
						tt.Key(0, ui.KeyEnd)
						tt.KeyDown(ui.KeySpace)
					}
					tt.Advance(300 * time.Millisecond)
					img := tt.Image()
					sampleAt := func(x, y int) ui.Color {
						p := img.RGBAAt(x, y)
						return ui.RGB(p.R, p.G, p.B)
					}
					topY := int(r.Y + 4)
					unfilled := sampleAt(int(r.X+r.W-12), topY)
					filled := sampleAt(int(r.X+r.W*.12), topY)
					edgeX := int(r.X + r.W*.30 - 1)
					edge := sampleAt(edgeX, topY)
					if ratio := theme.ContrastRatio(highlight.Text, filled); ratio < theme.ContrastNormalText {
						t.Fatalf("translucent panel hold washed out label contrast to %.2f (%v on %v), want >= 4.5:1", ratio, highlight.Text, filled)
					}
					if filled != unfilled {
						t.Fatalf("translucent panel with translucent highlight altered pixels under text: filled=%v unfilled=%v", filled, unfilled)
					}
					if edge == highlight.Text {
						t.Fatalf("leading edge %v equals label ink %v", edge, highlight.Text)
					}
					if ratio := theme.ContrastRatio(edge, unfilled); ratio < theme.ContrastNonText {
						t.Fatalf("leading edge contrast vs translucent row = %.2f (%v vs %v), want >= 3:1", ratio, edge, unfilled)
					}
					if pointer {
						tt.Release(r.X+r.W-8, r.Y+r.H/2)
					} else {
						tt.KeyUp(ui.KeySpace)
					}
				})
			}
		}
	})

	t.Run("dark-3pct-primary-white-text-across-backdrops", func(t *testing.T) {
		for _, backdrop := range []struct {
			name  string
			color ui.Color
		}{
			{name: "black", color: ui.Hex("#000000")},
			{name: "midgray", color: ui.Hex("#808080")},
			{name: "white", color: ui.Hex("#ffffff")},
		} {
			for _, highContrast := range []bool{false, true} {
				for _, pointer := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s/hc=%t/ptr=%t", backdrop.name, highContrast, pointer), func(t *testing.T) {
						a := theme.NewAppearance(theme.AppearanceOptions{
							Mode:           theme.AppearanceDark,
							HighContrast:   highContrast,
							OverlayOpacity: .5,
						})
						tok := theme.TokensForAppearance(a)
						highlight := menu.MenuHighlight{
							Background: tok.Action.Primary.Alpha(.03),
							Text:       ui.Hex("#ffffff"),
						}
						var state menu.ActionMenuState
						tt := ui.NewTester(func(c *ui.Context) {
							c.SetTheme(a.Theme)
							ui.Column(c).Fill().Background(backdrop.color).Padding(16).Children(func() {
								menu.ActionMenu(c, &state, menu.ActionMenuOptions{
									ObjectID: "original", TriggerLabel: "Actions", Appearance: a,
									Actions: []menu.ActionItem{{
										ID: "confirm", Label: "Hold to confirm",
										Highlight: &highlight, HoldDuration: time.Second,
										Invoke: func(string) { t.Fatal("hold confirmed early") },
									}},
								}, ui.Element{})
							})
						}, 400, 220)
						menuClick(t, tt, "Actions")
						tt.Advance(time.Second)
						r := menuAccess(t, tt, ui.RoleMenuItem, "Hold to confirm").Bounds
						topY := int(r.Y + 4)
						filledX := int(r.X + r.W*.12)
						if pointer {
							tt.Move(r.X+r.W-8, r.Y+r.H/2)
						} else {
							tt.Key(0, ui.KeyEnd)
						}
						beforeP := tt.Image().RGBAAt(filledX, topY)
						before := ui.RGB(beforeP.R, beforeP.G, beforeP.B)
						if pointer {
							tt.Press(r.X+r.W-8, r.Y+r.H/2)
						} else {
							tt.KeyDown(ui.KeySpace)
						}
						tt.Advance(300 * time.Millisecond)
						img := tt.Image()
						sampleAt := func(x, y int) ui.Color {
							p := img.RGBAAt(x, y)
							return ui.RGB(p.R, p.G, p.B)
						}
						unfilled := sampleAt(int(r.X+r.W-12), topY)
						filled := sampleAt(filledX, topY)
						if filled != before {
							t.Fatalf("translucent panel altered pixels under label: filled=%v before=%v", filled, before)
						}
						if backdrop.name != "white" {
							if ratio := theme.ContrastRatio(highlight.Text, filled); ratio < theme.ContrastNormalText {
								t.Fatalf("label contrast = %.2f (%v on %v), want >= 4.5:1", ratio, highlight.Text, filled)
							}
						}
						// Verify the advancing progress mark (single or dual-tone stripe)
						// achieves >= 3:1 against the actual rendered row pixels on every
						// backdrop (including #808080) while keeping every stripe distinct
						// from the white label ink.
						edgeRightX := int(r.X + r.W*.30 - 1)
						maxEdgeContrast := 1.0
						for x := edgeRightX - 3; x <= edgeRightX; x++ {
							px := sampleAt(x, topY)
							if px == unfilled {
								continue
							}
							if ratio := theme.ContrastRatio(highlight.Text, px); ratio < 1.30 {
								t.Fatalf("edge stripe pixel %v at x=%d too close to white label (%.2f:1)", px, x, ratio)
							}
							if ratio := theme.ContrastRatio(px, unfilled); ratio > maxEdgeContrast {
								maxEdgeContrast = ratio
							}
						}
						if maxEdgeContrast < theme.ContrastNonText {
							t.Fatalf("advancing edge peak contrast vs %s backdrop row (%v) = %.2f:1, want >= 3:1", backdrop.name, unfilled, maxEdgeContrast)
						}
						if pointer {
							tt.Release(r.X+r.W-8, r.Y+r.H/2)
						} else {
							tt.KeyUp(ui.KeySpace)
						}
					})
				}
			}
		}
	})

	t.Run("light-40pct-black-bg-only-across-backdrops", func(t *testing.T) {
		for _, backdrop := range []struct {
			name  string
			color ui.Color
		}{
			{name: "black", color: ui.Hex("#000000")},
			{name: "midgray", color: ui.Hex("#808080")},
			{name: "white", color: ui.Hex("#ffffff")},
		} {
			for _, highContrast := range []bool{false, true} {
				for _, pointer := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s/hc=%t/ptr=%t", backdrop.name, highContrast, pointer), func(t *testing.T) {
						a := theme.NewAppearance(theme.AppearanceOptions{
							Mode:           theme.AppearanceLight,
							HighContrast:   highContrast,
							OverlayOpacity: .5,
						})
						highlight := menu.MenuHighlight{
							Background: ui.Hex("#000000").Alpha(.40),
						}
						var state menu.ActionMenuState
						tt := ui.NewTester(func(c *ui.Context) {
							c.SetTheme(a.Theme)
							ui.Column(c).Fill().Background(backdrop.color).Padding(16).Children(func() {
								menu.ActionMenu(c, &state, menu.ActionMenuOptions{
									ObjectID: "original", TriggerLabel: "Actions", Appearance: a,
									Actions: []menu.ActionItem{{
										ID: "confirm", Label: "Hold to confirm",
										Highlight: &highlight, HoldDuration: time.Second,
										Invoke: func(string) { t.Fatal("hold confirmed early") },
									}},
								}, ui.Element{})
							})
						}, 400, 220)
						menuClick(t, tt, "Actions")
						tt.Advance(time.Second)
						r := menuAccess(t, tt, ui.RoleMenuItem, "Hold to confirm").Bounds
						if pointer {
							tt.Move(r.X+r.W-8, r.Y+r.H/2)
							tt.Press(r.X+r.W-8, r.Y+r.H/2)
						} else {
							tt.Key(0, ui.KeyEnd)
							tt.KeyDown(ui.KeySpace)
						}
						tt.Advance(300 * time.Millisecond)
						img := tt.Image()
						sampleAt := func(x, y int) ui.Color {
							p := img.RGBAAt(x, y)
							return ui.RGB(p.R, p.G, p.B)
						}
						topY := int(r.Y + 4)
						unfilled := sampleAt(int(r.X+r.W-12), topY)
						filled := sampleAt(int(r.X+r.W*.12), topY)
						edgeX := int(r.X + r.W*.30 - 1)
						edge := sampleAt(edgeX, topY)
						// Verify peak rendered glyph contrast on BOTH unfilled and filled sides
						// meets AA (>= 4.5:1) regardless of backdrop behind the translucent panel.
						peakContrast := func(x0, x1 int, bg ui.Color) float64 {
							best := 1.0
							for y := int(r.Y + r.H*.25); y < int(r.Y+r.H*.75); y++ {
								for x := x0; x < x1; x++ {
									if px := sampleAt(x, y); px != bg {
										if c := theme.ContrastRatio(px, bg); c > best {
											best = c
										}
									}
								}
							}
							return best
						}
						if c := peakContrast(edgeX+4, int(r.X+r.W-12), unfilled); c < theme.ContrastNormalText {
							t.Fatalf("auto-ink peak contrast on unfilled (%s backdrop, face %v) = %.2f:1, want >= 4.5:1", backdrop.name, unfilled, c)
						}
						if c := peakContrast(int(r.X+10), edgeX-4, filled); c < theme.ContrastNormalText {
							t.Fatalf("auto-ink peak contrast on filled (%s backdrop, face %v) = %.2f:1, want >= 4.5:1", backdrop.name, filled, c)
						}
						if ratio := theme.ContrastRatio(edge, unfilled); ratio < theme.ContrastNonText {
							t.Fatalf("edge contrast vs unfilled = %.2f (%v vs %v), want >= 3:1", ratio, edge, unfilled)
						}
						if ratio := theme.ContrastRatio(edge, filled); ratio < theme.ContrastNonText {
							t.Fatalf("edge contrast vs filled = %.2f (%v vs %v), want >= 3:1", ratio, edge, filled)
						}
						if pointer {
							tt.Release(r.X+r.W-8, r.Y+r.H/2)
						} else {
							tt.KeyUp(ui.KeySpace)
						}
					})
				}
			}
		}
	})
}

func TestActionMenuHoldEdgeOverTranslucentLabel(t *testing.T) {
	for _, highContrast := range []bool{false, true} {
		for _, pointer := range []bool{false, true} {
			t.Run(fmt.Sprintf("light-translucent-ink/hc=%t/ptr=%t", highContrast, pointer), func(t *testing.T) {
				a := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, HighContrast: highContrast})
				tok := theme.TokensForAppearance(a)
				highlight := menu.MenuHighlight{
					Background: ui.Hex("#ffffff"),
					Text:       tok.Action.InlineHover.Alpha(.80),
				}
				var state menu.ActionMenuState
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(a.Theme)
					menu.ActionMenu(c, &state, menu.ActionMenuOptions{
						ObjectID: "original", TriggerLabel: "Actions", Appearance: a,
						Actions: []menu.ActionItem{{
							ID: "confirm", Label: "Hold to confirm",
							Highlight: &highlight, HoldDuration: time.Second,
							Invoke: func(string) { t.Fatal("hold confirmed early") },
						}},
					}, ui.Element{})
				}, 400, 200)
				menuClick(t, tt, "Actions")
				tt.Advance(time.Second)
				r := menuAccess(t, tt, ui.RoleMenuItem, "Hold to confirm").Bounds
				if pointer {
					tt.Move(r.X+r.W-8, r.Y+r.H/2)
					tt.Press(r.X+r.W-8, r.Y+r.H/2)
				} else {
					tt.Key(0, ui.KeyEnd)
					tt.KeyDown(ui.KeySpace)
				}
				topY := int(r.Y + 4)
				crossedGlyph := false
				for step := 1; step <= 18; step++ {
					tt.Advance(25 * time.Millisecond)
					img := tt.Image()
					sampleAt := func(x, y int) ui.Color {
						p := img.RGBAAt(x, y)
						return ui.RGB(p.R, p.G, p.B)
					}
					fraction := float32(step*25) / 1000
					edgeX := int(r.X + r.W*fraction - 1)
					unfilled := sampleAt(int(r.X+r.W-12), topY)
					filled := sampleAt(int(r.X+r.W*.04), topY)
					edge := sampleAt(edgeX, topY)
					if step == 12 {
						if ratio := theme.ContrastRatio(highlight.Text, filled); ratio < theme.ContrastNormalText {
							t.Fatalf("filled label contrast = %.2f, want >= 4.5:1", ratio)
						}
						if ratio := theme.ContrastRatio(edge, unfilled); ratio < theme.ContrastNonText {
							t.Fatalf("edge contrast vs unfilled = %.2f (%v vs %v), want >= 3:1", ratio, edge, unfilled)
						}
						if ratio := theme.ContrastRatio(edge, filled); ratio < theme.ContrastNonText {
							t.Fatalf("edge contrast vs filled = %.2f (%v vs %v), want >= 3:1", ratio, edge, filled)
						}
						if ratio := theme.ContrastRatio(highlight.Text, edge); ratio < 1.30 {
							t.Fatalf("translucent label painted over edge contrast = %.2f (%v on %v), want >= 1.30:1", ratio, highlight.Text, edge)
						}
					}
					// Check when the edge bar sweeps across label glyphs that painted
					// glyph pixels on the edge column stay visibly distinct from edge.
					for y := int(r.Y + r.H*.28); y < int(r.Y+r.H*.72); y++ {
						if px := sampleAt(edgeX, y); px != edge && theme.ContrastRatio(px, edge) >= 1.25 {
							crossedGlyph = true
							break
						}
					}
				}
				if !crossedGlyph {
					t.Fatal("advancing edge never showed visibly distinct translucent label strokes when crossing glyphs")
				}
				if pointer {
					tt.Release(r.X+r.W-8, r.Y+r.H/2)
				} else {
					tt.KeyUp(ui.KeySpace)
				}
			})
		}
	}
}

func TestActionMenuHoldProgressEachRefresh(t *testing.T) {
	state := menu.ActionMenuState{}
	builds, calls := 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		menu.ActionMenu(c, &state, menu.ActionMenuOptions{
			ObjectID: "original", TriggerLabel: "Actions",
			Actions: []menu.ActionItem{{
				ID: "delete", Label: "Hold delete", Danger: true,
				HoldDuration: 600 * time.Millisecond,
				Invoke:       func(string) { calls++ },
			}},
		}, ui.Element{})
	}, 400, 200)
	menuClick(t, tt, "Actions")
	tt.Advance(time.Second)
	tt.Key(0, ui.KeyEnd)
	tt.KeyDown(ui.KeySpace)
	before := builds
	previous := bytes.Clone(tt.Image().Pix)
	// The Tester's default refresh is 60 Hz. Essential, short hold feedback
	// must advance on each refresh, without rebuilding the menu to do so.
	for frame := range 12 {
		tt.Advance(time.Second / 60)
		current := tt.Image().Pix
		if bytes.Equal(previous, current) {
			t.Fatalf("hold progress skipped refresh %d", frame+1)
		}
		copy(previous, current)
	}
	if builds != before || calls != 0 {
		t.Fatalf("progress rebuilt the view or confirmed early: builds %d -> %d, calls %d", before, builds, calls)
	}
	tt.KeyUp(ui.KeySpace)
	tt.Advance(time.Second)
	if calls != 0 || tt.FramePending() {
		t.Fatal("released hold confirmed or kept requesting frames")
	}
}

func TestActionMenuHoldPointerAndKeys(t *testing.T) {
	for _, context := range []bool{false, true} {
		for _, key := range []ui.Key{ui.KeyUnknown, ui.KeySpace, ui.KeyEnter} {
			state := menu.ActionMenuState{}
			calls := []string{}
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(20).Children(func() {
					target := ui.ButtonBase(c).Size(300, 48).Label("Session")
					target.Children(func() {
						ui.Text(c, "Session").Grow(1)
						menu.ActionMenu(c, &state, menu.ActionMenuOptions{ObjectID: "original", Title: "Session", TriggerLabel: "Actions", Actions: []menu.ActionItem{
							{ID: "rename", Label: "Rename", Invoke: func(id string) { calls = append(calls, "rename "+id) }},
							{ID: "delete", Label: "Hold delete", Danger: true, Section: 2, HoldDuration: 600 * time.Millisecond, ConfirmLabel: "Must not arm", Invoke: func(id string) { calls = append(calls, id) }},
						}}, target)
					})
				})
			}, 600, 400)
			open := func() {
				if context {
					if err := tt.RightClick("Session"); err != nil {
						t.Fatal(err)
					}
				} else {
					menuClick(t, tt, "Actions")
				}
			}
			open()
			menuClick(t, tt, "Hold delete")
			if len(calls) != 0 || (!state.Open && !state.ContextOpen) {
				t.Fatal("short click fired or closed the menu")
			}
			r := menuAccess(t, tt, ui.RoleMenuItem, "Hold delete").Bounds
			if key == ui.KeyUnknown {
				tt.Press(r.X+r.W/2, r.Y+r.H/2)
			} else {
				tt.Key(0, ui.KeyEnd)
				tt.KeyDown(key)
			}
			tt.Advance(599 * time.Millisecond)
			if len(calls) != 0 {
				t.Fatal("confirmation fired early")
			}
			if key != ui.KeyUnknown {
				tt.KeyRepeat(0, key)
			}
			tt.Advance(time.Millisecond)
			tt.Frame()
			if len(calls) != 1 || calls[0] != "original" {
				t.Fatalf("context=%v key=%v calls=%v", context, key, calls)
			}
			if state.Open || state.ContextOpen {
				t.Fatal("completed hold did not close menu")
			}
			tt.Advance(time.Second)
			if len(calls) != 1 {
				t.Fatal("held input fired again")
			}
			if key == ui.KeyUnknown {
				tt.Release(r.X+r.W/2, r.Y+r.H/2)
			} else {
				tt.KeyUp(key)
			}
			open()
			menuClick(t, tt, "Rename")
			if len(calls) != 2 || calls[1] != "rename original" {
				t.Fatal("ordinary menu item behavior changed")
			}
		}
	}
}

func TestActionMenuHoldCancellationAndOwnership(t *testing.T) {
	for _, mode := range []string{"release", "leave", "escape", "tab", "up", "disabled", "close", "switch-object", "window-hidden", "key-blur", "pointer-cancel"} {
		t.Run(mode, func(t *testing.T) {
			state := menu.ActionMenuState{}
			objectID := "original"
			calls := []string{}
			disabled := false
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(20).Children(func() {
					menu.ActionMenu(c, &state, menu.ActionMenuOptions{ObjectID: objectID, TriggerLabel: "Actions", Actions: []menu.ActionItem{
						{ID: "rename", Label: "Rename", Invoke: func(string) {}},
						{ID: "delete", Label: "Hold delete", Danger: true, Disabled: disabled, HoldDuration: 600 * time.Millisecond, Invoke: func(id string) { calls = append(calls, id) }},
					}}, ui.Element{})
				})
			}, 600, 400)
			menuClick(t, tt, "Actions")
			r := menuAccess(t, tt, ui.RoleMenuItem, "Hold delete").Bounds
			keyboard := mode == "up" || mode == "key-blur"
			if keyboard {
				tt.Key(0, ui.KeyEnd)
				tt.KeyDown(ui.KeySpace)
			} else {
				tt.Press(r.X+r.W/2, r.Y+r.H/2)
			}
			tt.Advance(300 * time.Millisecond)
			switch mode {
			case "release":
				tt.Release(r.X+r.W/2, r.Y+r.H/2)
			case "leave":
				tt.Move(550, 350)
				tt.Move(r.X+r.W/2, r.Y+r.H/2)
			case "escape":
				tt.Key(0, ui.KeyEscape)
			case "tab":
				tt.Key(0, ui.KeyTab)
			case "up":
				tt.Key(0, ui.KeyUp)
			case "disabled":
				disabled = true
			case "close":
				state.Open = false
			case "switch-object":
				objectID = "replacement"
			case "window-hidden":
				tt.SetWindowHidden(true)
			case "key-blur":
				tt.SetFocused(false)
				tt.SetFocused(true)
				tt.KeyRepeat(0, ui.KeySpace)
			case "pointer-cancel":
				tt.CancelPress()
			}
			tt.Frame()
			tt.Advance(time.Second)
			if len(calls) != 0 {
				t.Fatalf("canceled hold invoked %v", calls)
			}
			tt.CancelPress()
			tt.KeyUp(ui.KeySpace)
			tt.Advance(time.Second)
			if tt.FramePending() {
				t.Fatal("canceled hold keeps scheduling")
			}
		})
	}
}

func TestActionMenuHoldSmoothRetractOnEarlyRelease(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		t.Run(fmt.Sprintf("reduced=%t", reduced), func(t *testing.T) {
			state := menu.ActionMenuState{}
			builds, calls := 0, 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				menu.ActionMenu(c, &state, menu.ActionMenuOptions{
					ObjectID: "original", TriggerLabel: "Actions",
					Actions: []menu.ActionItem{{
						ID: "delete", Label: "Hold delete", Danger: true,
						HoldDuration: 600 * time.Millisecond,
						Invoke:       func(string) { calls++ },
					}},
				}, ui.Element{})
			}, 400, 200)
			tt.SetPreferences(ui.Preferences{ReduceMotion: reduced})
			menuClick(t, tt, "Actions")
			tt.Advance(time.Second)
			tt.Key(0, ui.KeyEnd)
			tt.KeyDown(ui.KeySpace)
			tt.Advance(300 * time.Millisecond)
			tt.KeyUp(ui.KeySpace)
			if reduced {
				if tt.FramePending() {
					t.Fatal("reduced-motion menu hold cancel kept scheduling retract frames")
				}
				return
			}
			retractBuilds := builds
			prev := bytes.Clone(tt.Image().Pix)
			steps := 0
			for range 6 {
				tt.Advance(time.Second / 60)
				if !bytes.Equal(prev, tt.Image().Pix) {
					steps++
					copy(prev, tt.Image().Pix)
				}
			}
			if steps < 3 {
				t.Fatalf("menu hold retract painted only %d changing frames, want smooth multi-frame retract", steps)
			}
			if builds != retractBuilds {
				t.Fatalf("menu hold retract rebuilt view: %d -> %d", retractBuilds, builds)
			}
			tt.Advance(300 * time.Millisecond)
			if calls != 0 || tt.FramePending() {
				t.Fatalf("menu hold retract did not settle: calls=%d pending=%v", calls, tt.FramePending())
			}
		})
	}
}

func TestActionMenuDefaultDangerOverTranslucentOverlay(t *testing.T) {
	backdrops := []struct {
		name  string
		color ui.Color
	}{
		{name: "black", color: ui.Hex("#000000")},
		{name: "midgray", color: ui.Hex("#808080")},
		{name: "white", color: ui.Hex("#ffffff")},
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		for _, backdrop := range backdrops {
			for _, highContrast := range []bool{false, true} {
				for _, pointer := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s/%s/hc=%t/ptr=%t", mode, backdrop.name, highContrast, pointer), func(t *testing.T) {
						a := theme.NewAppearance(theme.AppearanceOptions{
							Mode:           mode,
							HighContrast:   highContrast,
							OverlayOpacity: .5,
						})
						tok := theme.TokensForAppearance(a)
						var state menu.ActionMenuState
						tt := ui.NewTester(func(c *ui.Context) {
							c.SetTheme(a.Theme)
							ui.Column(c).Fill().Background(backdrop.color).Padding(16).Children(func() {
								menu.ActionMenu(c, &state, menu.ActionMenuOptions{
									ObjectID: "original", TriggerLabel: "Actions", Appearance: a,
									Actions: []menu.ActionItem{{
										ID: "delete", Label: "Hold to delete", Danger: true,
										HoldDuration: time.Second,
										Invoke:       func(string) { t.Fatal("hold confirmed early") },
									}},
								}, ui.Element{})
							})
						}, 400, 220)
						menuClick(t, tt, "Actions")
						tt.Advance(time.Second)
						r := menuAccess(t, tt, ui.RoleMenuItem, "Hold to delete").Bounds
						sampleAt := func(img *image.RGBA, x, y int) ui.Color {
							p := img.RGBAAt(x, y)
							return ui.RGB(p.R, p.G, p.B)
						}
						topY := int(r.Y + 4)
						if pointer {
							tt.Move(r.X+r.W-8, r.Y+r.H/2)
						} else {
							tt.Key(0, ui.KeyEnd)
						}
						// Idle highlighted default danger row over translucent panel must stay AA (>= 4.5:1)
						// regardless of arbitrary host content behind the panel.
						idleBg := sampleAt(tt.Image(), int(r.X+r.W-12), topY)
						if ratio := theme.ContrastRatio(tok.Action.DangerText, idleBg); ratio < theme.ContrastNormalText {
							t.Fatalf("idle highlighted danger contrast = %.2f (%v on %v), want >= 4.5:1", ratio, tok.Action.DangerText, idleBg)
						}
						if pointer {
							tt.Press(r.X+r.W-8, r.Y+r.H/2)
						} else {
							tt.KeyDown(ui.KeySpace)
						}
						tt.Advance(300 * time.Millisecond)
						img := tt.Image()
						unfilled := sampleAt(img, int(r.X+r.W-12), topY)
						filled := sampleAt(img, int(r.X+r.W*.12), topY)
						edge := sampleAt(img, int(r.X+r.W*.30-1), topY)
						if ratio := theme.ContrastRatio(tok.Action.DangerText, unfilled); ratio < theme.ContrastNormalText {
							t.Fatalf("hold unfilled danger contrast = %.2f (%v on %v), want >= 4.5:1", ratio, tok.Action.DangerText, unfilled)
						}
						if ratio := theme.ContrastRatio(tok.Action.DangerText, filled); ratio < theme.ContrastNormalText {
							t.Fatalf("hold filled danger contrast = %.2f (%v on %v), want >= 4.5:1", ratio, tok.Action.DangerText, filled)
						}
						if ratio := theme.ContrastRatio(edge, unfilled); ratio < theme.ContrastNonText {
							t.Fatalf("edge contrast vs unfilled = %.2f (%v vs %v), want >= 3:1", ratio, edge, unfilled)
						}
						if ratio := theme.ContrastRatio(edge, filled); ratio < theme.ContrastNonText {
							t.Fatalf("edge contrast vs filled = %.2f (%v vs %v), want >= 3:1", ratio, edge, filled)
						}
						if pointer {
							tt.Release(r.X+r.W-8, r.Y+r.H/2)
						} else {
							tt.KeyUp(ui.KeySpace)
						}
					})
				}
			}
		}
	}
}
