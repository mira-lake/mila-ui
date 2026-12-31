package menu_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestActionMenuHoldEdgeContrast(t *testing.T) {
	cases := testkit.DarkMenuAppearances()
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			cases = append(cases, testkit.AppearanceCase{Name: fmt.Sprintf("%s/contrast=%t", mode, hc), Opts: theme.AppearanceOptions{Mode: mode, HighContrast: hc}})
		}
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			o := tc.Opts
			mode := o.Mode
			a := theme.NewAppearance(o)
			tok := a.Tokens()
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
					t.Run(row.name+"/"+inputName, func(t *testing.T) {
						var state menu.ActionMenuState
						h := testkit.New(t, func() {
							menu.ActionMenu(&state, menu.ActionMenuOptions{
								ObjectID: prop.Str("original"), TriggerLabel: prop.Str("Actions"),
								Actions: func() []menu.ActionItem {
									return []menu.ActionItem{{
										ID: "confirm", Label: "Hold to confirm", Danger: row.danger,
										Highlight: row.highlight, HoldDuration: time.Second,
										OnInvoke: func(string) { t.Fatal("hold confirmed early") },
									}}
								},
							}, ui.Element{})
						}, testkit.WithSize(400, 200), testkit.WithAppearanceOptions(o))
						tt := h.Tester
						menuClick(t, tt, "Actions")
						tt.Advance(time.Second)
						r := menuAccess(t, tt, ui.RoleMenuItem, "Hold to confirm").Bounds
						sampleAt := func(x, y int) s.Color {
							p := tt.Image().RGBAAt(x, y)
							return s.RGB(p.R, p.G, p.B)
						}
						unfilledX, topY, botY := int(r.X+r.W-12), int(r.Y+4), int(r.Y+r.H-5)
						pt := ui.Point{X: r.X + r.W - 8, Y: r.Y + r.H/2}

						if pointer {
							tt.MoveTo(pt)
							tt.Press(pt, 0)
						} else {
							tt.Key(0, ui.KeyEnd)
							tt.KeyPress(0, ui.KeySpace)
						}

						tt.Advance(218 * time.Millisecond)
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
							if theme.ContrastRatio(tok.Action.DangerText, wantDangerFill) >= theme.ContrastNormalText && !testkit.RGBANear(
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
						tt.Advance(434*time.Millisecond + 100*time.Microsecond)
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
							tt.Release(pt)
						} else {
							tt.KeyRelease(0, ui.KeySpace)
						}
					})
				}
			}
		})
	}
}

func TestActionMenuHoldCustomHighlightEdgeCases(t *testing.T) {
	cases := []struct {
		name               string
		mode               theme.AppearanceMode
		highlight          menu.MenuHighlight
		labelInk           s.Color // zero means resolved from highlight/theme
		expectAA           bool
		allowUnchangedFill bool // true when no fill shift can preserve AA contrast
	}{
		{
			name:      "light-midgray-black",
			mode:      theme.AppearanceLight,
			highlight: menu.MenuHighlight{Background: s.Hex("#757575"), Text: s.Hex("#000000")},
			labelInk:  s.Hex("#000000"),
			expectAA:  true,
		},
		{
			name:      "dark-midgray-black",
			mode:      theme.AppearanceDark,
			highlight: menu.MenuHighlight{Background: s.Hex("#757575"), Text: s.Hex("#000000")},
			labelInk:  s.Hex("#000000"),
			expectAA:  true,
		},
		{
			name:      "light-midgray-white",
			mode:      theme.AppearanceLight,
			highlight: menu.MenuHighlight{Background: s.Hex("#757575"), Text: s.Hex("#ffffff")},
			labelInk:  s.Hex("#ffffff"),
			expectAA:  true,
		},
		{
			name:      "dark-midgray-white",
			mode:      theme.AppearanceDark,
			highlight: menu.MenuHighlight{Background: s.Hex("#757575"), Text: s.Hex("#ffffff")},
			labelInk:  s.Hex("#ffffff"),
			expectAA:  true,
		},
		{
			name:               "light-white-midgray",
			mode:               theme.AppearanceLight,
			highlight:          menu.MenuHighlight{Background: s.Hex("#ffffff"), Text: s.Hex("#757575")},
			labelInk:           s.Hex("#757575"),
			expectAA:           true,
			allowUnchangedFill: true,
		},
		{
			name:               "dark-white-midgray",
			mode:               theme.AppearanceDark,
			highlight:          menu.MenuHighlight{Background: s.Hex("#ffffff"), Text: s.Hex("#757575")},
			labelInk:           s.Hex("#757575"),
			expectAA:           true,
			allowUnchangedFill: true,
		},
		{
			name:               "light-black-midgray",
			mode:               theme.AppearanceLight,
			highlight:          menu.MenuHighlight{Background: s.Hex("#000000"), Text: s.Hex("#757575")},
			labelInk:           s.Hex("#757575"),
			expectAA:           true,
			allowUnchangedFill: true,
		},
		{
			name:               "dark-black-midgray",
			mode:               theme.AppearanceDark,
			highlight:          menu.MenuHighlight{Background: s.Hex("#000000"), Text: s.Hex("#757575")},
			labelInk:           s.Hex("#757575"),
			expectAA:           true,
			allowUnchangedFill: true,
		},
		{
			name:      "light-translucent-3pct-black",
			mode:      theme.AppearanceLight,
			highlight: menu.MenuHighlight{Background: s.Hex("#000000").Alpha(.03), Text: s.Hex("#000000")},
			labelInk:  s.Hex("#000000"),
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
			highlight: menu.MenuHighlight{Background: s.Hex("#2867a8")},
			labelInk:  s.Hex("#ffffff"),
			expectAA:  true,
		},
		{
			name:      "dark-bg-only",
			mode:      theme.AppearanceDark,
			highlight: menu.MenuHighlight{Background: s.Hex("#f5f5f5")},
			expectAA:  true,
		},
		{
			name:      "light-bg-only-midgray",
			mode:      theme.AppearanceLight,
			highlight: menu.MenuHighlight{Background: s.Hex("#808080")},
			expectAA:  true,
		},
		{
			name:      "dark-bg-only-midgray",
			mode:      theme.AppearanceDark,
			highlight: menu.MenuHighlight{Background: s.Hex("#808080")},
			expectAA:  true,
		},
		{
			name:      "light-degenerate-same-color",
			mode:      theme.AppearanceLight,
			highlight: menu.MenuHighlight{Background: s.Hex("#808080"), Text: s.Hex("#808080")},
			labelInk:  s.Hex("#808080"),
			expectAA:  false,
		},
	}
	for _, tc := range cases {
		for _, highContrast := range []bool{false, true} {
			for _, pointer := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/hc=%t/ptr=%t", tc.name, highContrast, pointer), func(t *testing.T) {
					o := theme.AppearanceOptions{Mode: tc.mode, HighContrast: highContrast}
					a := theme.NewAppearance(o)
					tok := a.Tokens()
					hl := tc.highlight
					var state menu.ActionMenuState
					h := testkit.New(t, func() {
						menu.ActionMenu(&state, menu.ActionMenuOptions{
							ObjectID: prop.Str("original"), TriggerLabel: prop.Str("Actions"),
							Actions: func() []menu.ActionItem {
								return []menu.ActionItem{{
									ID: "confirm", Label: "Hold to confirm",
									Highlight: &hl, HoldDuration: time.Second,
									OnInvoke: func(string) { t.Fatal("hold confirmed early") },
								}}
							},
						}, ui.Element{})
					}, testkit.WithSize(400, 200), testkit.WithAppearanceOptions(o))
					tt := h.Tester
					menuClick(t, tt, "Actions")
					tt.Advance(time.Second)
					r := menuAccess(t, tt, ui.RoleMenuItem, "Hold to confirm").Bounds
					pt := ui.Point{X: r.X + r.W - 8, Y: r.Y + r.H/2}
					if pointer {
						tt.MoveTo(pt)
						tt.Press(pt, 0)
					} else {
						tt.Key(0, ui.KeyEnd)
						tt.KeyPress(0, ui.KeySpace)
					}
					tt.Advance(268 * time.Millisecond)
					img := tt.Image()
					sampleAt := func(x, y int) s.Color {
						p := img.RGBAAt(x, y)
						return s.RGB(p.R, p.G, p.B)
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
									fg = theme.ContrastInk(unfilled, whitePole, s.Hex("#000000"))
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
						glyphCount := 0
						maxGlyphContrast := 1.0
						for y := int(r.Y + r.H*.25); y < int(r.Y+r.H*.75); y++ {
							for x := edgeX + 4; x < int(r.X+r.W-12); x++ {
								if px := sampleAt(x, y); px != unfilled {
									glyphCount++
									if c := theme.ContrastRatio(px, unfilled); c > maxGlyphContrast {
										maxGlyphContrast = c
									}
								}
							}
						}
						if glyphCount < 10 {
							t.Fatalf("rendered label glyph pixels on unfilled side = %d, want >= 10 (label may be transparent)", glyphCount)
						}
						if maxGlyphContrast < theme.ContrastNormalText {
							t.Fatalf("rendered label peak contrast on unfilled = %.2f, want >= 4.5:1", maxGlyphContrast)
						}
					} else if edge == unfilled || edge == filled {
						t.Fatalf("degenerate highlight lost visible edge: unfilled=%v filled=%v edge=%v", unfilled, filled, edge)
					}
					if pointer {
						tt.Release(pt)
					} else {
						tt.KeyRelease(0, ui.KeySpace)
					}
				})
			}
		}
	}
}

func TestActionMenuHoldTranslucentPanelBackdrop(t *testing.T) {
	t.Run("light-black-wash-white-text-on-black", func(t *testing.T) {
		for _, highContrast := range []bool{false, true} {
			for _, pointer := range []bool{false, true} {
				t.Run(fmt.Sprintf("hc=%t/ptr=%t", highContrast, pointer), func(t *testing.T) {
					o := theme.AppearanceOptions{
						Mode:          theme.AppearanceLight,
						HighContrast:  highContrast,
						PanelMaterial: theme.PanelTranslucent,
					}
					highlight := menu.MenuHighlight{
						Background: s.Hex("#000000").Alpha(.60),
						Text:       s.Hex("#ffffff"),
					}
					var state menu.ActionMenuState
					h := testkit.New(t, func() {
						ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Hex("#000000")), s.Padding(16)).Children(func() {
							menu.ActionMenu(&state, menu.ActionMenuOptions{
								ObjectID: prop.Str("original"), TriggerLabel: prop.Str("Actions"),
								Actions: func() []menu.ActionItem {
									return []menu.ActionItem{{
										ID: "confirm", Label: "Hold to confirm",
										Highlight: &highlight, HoldDuration: time.Second,
										OnInvoke: func(string) { t.Fatal("hold confirmed early") },
									}}
								},
							}, ui.Element{})
						})
					}, testkit.WithSize(400, 220), testkit.WithAppearanceOptions(o))
					tt := h.Tester
					menuClick(t, tt, "Actions")
					tt.Advance(time.Second)
					r := menuAccess(t, tt, ui.RoleMenuItem, "Hold to confirm").Bounds
					pt := ui.Point{X: r.X + r.W - 8, Y: r.Y + r.H/2}
					if pointer {
						tt.MoveTo(pt)
						tt.Press(pt, 0)
					} else {
						tt.Key(0, ui.KeyEnd)
						tt.KeyPress(0, ui.KeySpace)
					}
					tt.Advance(268 * time.Millisecond)
					img := tt.Image()
					sampleAt := func(x, y int) s.Color {
						p := img.RGBAAt(x, y)
						return s.RGB(p.R, p.G, p.B)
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
						tt.Release(pt)
					} else {
						tt.KeyRelease(0, ui.KeySpace)
					}
				})
			}
		}
	})

	t.Run("dark-3pct-primary-white-text-across-backdrops", func(t *testing.T) {
		for _, backdrop := range []struct {
			name  string
			color s.Color
		}{
			{name: "black", color: s.Hex("#000000")},
			{name: "midgray", color: s.Hex("#808080")},
			{name: "white", color: s.Hex("#ffffff")},
		} {
			for _, highContrast := range []bool{false, true} {
				for _, pointer := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s/hc=%t/ptr=%t", backdrop.name, highContrast, pointer), func(t *testing.T) {
						o := theme.AppearanceOptions{
							Mode:          theme.AppearanceDark,
							HighContrast:  highContrast,
							PanelMaterial: theme.PanelTranslucent,
						}
						a := theme.NewAppearance(o)
						tok := a.Tokens()
						highlight := menu.MenuHighlight{
							Background: tok.Action.Primary.Alpha(.03),
							Text:       s.Hex("#ffffff"),
						}
						var state menu.ActionMenuState
						h := testkit.New(t, func() {
							ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(backdrop.color), s.Padding(16)).Children(func() {
								menu.ActionMenu(&state, menu.ActionMenuOptions{
									ObjectID: prop.Str("original"), TriggerLabel: prop.Str("Actions"),
									Actions: func() []menu.ActionItem {
										return []menu.ActionItem{{
											ID: "confirm", Label: "Hold to confirm",
											Highlight: &highlight, HoldDuration: time.Second,
											OnInvoke: func(string) { t.Fatal("hold confirmed early") },
										}}
									},
								}, ui.Element{})
							})
						}, testkit.WithSize(400, 220), testkit.WithAppearanceOptions(o))
						tt := h.Tester
						menuClick(t, tt, "Actions")
						tt.Advance(time.Second)
						r := menuAccess(t, tt, ui.RoleMenuItem, "Hold to confirm").Bounds
						topY := int(r.Y + 4)
						filledX := int(r.X + r.W*.12)
						pt := ui.Point{X: r.X + r.W - 8, Y: r.Y + r.H/2}
						if pointer {
							tt.MoveTo(pt)
						} else {
							tt.Key(0, ui.KeyEnd)
						}
						beforeP := tt.Image().RGBAAt(filledX, topY)
						before := s.RGB(beforeP.R, beforeP.G, beforeP.B)
						if pointer {
							tt.Press(pt, 0)
						} else {
							tt.KeyPress(0, ui.KeySpace)
						}
						tt.Advance(268 * time.Millisecond)
						img := tt.Image()
						sampleAt := func(x, y int) s.Color {
							p := img.RGBAAt(x, y)
							return s.RGB(p.R, p.G, p.B)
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
							tt.Release(pt)
						} else {
							tt.KeyRelease(0, ui.KeySpace)
						}
					})
				}
			}
		}
	})

	t.Run("light-40pct-black-bg-only-across-backdrops", func(t *testing.T) {
		for _, backdrop := range []struct {
			name  string
			color s.Color
		}{
			{name: "black", color: s.Hex("#000000")},
			{name: "midgray", color: s.Hex("#808080")},
			{name: "white", color: s.Hex("#ffffff")},
		} {
			for _, highContrast := range []bool{false, true} {
				for _, pointer := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s/hc=%t/ptr=%t", backdrop.name, highContrast, pointer), func(t *testing.T) {
						o := theme.AppearanceOptions{
							Mode:          theme.AppearanceLight,
							HighContrast:  highContrast,
							PanelMaterial: theme.PanelTranslucent,
						}
						highlight := menu.MenuHighlight{
							Background: s.Hex("#000000").Alpha(.40),
						}
						var state menu.ActionMenuState
						h := testkit.New(t, func() {
							ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(backdrop.color), s.Padding(16)).Children(func() {
								menu.ActionMenu(&state, menu.ActionMenuOptions{
									ObjectID: prop.Str("original"), TriggerLabel: prop.Str("Actions"),
									Actions: func() []menu.ActionItem {
										return []menu.ActionItem{{
											ID: "confirm", Label: "Hold to confirm",
											Highlight: &highlight, HoldDuration: time.Second,
											OnInvoke: func(string) { t.Fatal("hold confirmed early") },
										}}
									},
								}, ui.Element{})
							})
						}, testkit.WithSize(400, 220), testkit.WithAppearanceOptions(o))
						tt := h.Tester
						menuClick(t, tt, "Actions")
						tt.Advance(time.Second)
						r := menuAccess(t, tt, ui.RoleMenuItem, "Hold to confirm").Bounds
						pt := ui.Point{X: r.X + r.W - 8, Y: r.Y + r.H/2}
						if pointer {
							tt.MoveTo(pt)
							tt.Press(pt, 0)
						} else {
							tt.Key(0, ui.KeyEnd)
							tt.KeyPress(0, ui.KeySpace)
						}
						tt.Advance(268*time.Millisecond + 100*time.Microsecond)
						img := tt.Image()
						sampleAt := func(x, y int) s.Color {
							p := img.RGBAAt(x, y)
							return s.RGB(p.R, p.G, p.B)
						}
						topY := int(r.Y + 4)
						unfilled := sampleAt(int(r.X+r.W-12), topY)
						filled := sampleAt(int(r.X+r.W*.12), topY)
						edgeX := int(r.X + r.W*.30 - 1)
						edge := sampleAt(edgeX, topY)
						// Verify peak rendered glyph contrast on BOTH unfilled and filled sides
						// meets AA (>= 4.5:1) regardless of backdrop behind the translucent panel.
						peakContrast := func(x0, x1 int, bg s.Color) float64 {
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
							tt.Release(pt)
						} else {
							tt.KeyRelease(0, ui.KeySpace)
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
				o := theme.AppearanceOptions{Mode: theme.AppearanceLight, HighContrast: highContrast}
				a := theme.NewAppearance(o)
				tok := a.Tokens()
				highlight := menu.MenuHighlight{
					Background: s.Hex("#ffffff"),
					Text:       tok.Action.InlineHover.Alpha(.80),
				}
				var state menu.ActionMenuState
				var ctx *ui.Context
				h := testkit.New(t, func() {
					ctx = ui.Current()
					menu.ActionMenu(&state, menu.ActionMenuOptions{
						ObjectID: prop.Str("original"), TriggerLabel: prop.Str("Actions"),
						Actions: func() []menu.ActionItem {
							return []menu.ActionItem{{
								ID: "confirm", Label: "Hold to confirm",
								Highlight: &highlight, HoldDuration: time.Second,
								OnInvoke: func(string) { t.Fatal("hold confirmed early") },
							}}
						},
					}, ui.Element{})
				}, testkit.WithSize(400, 200), testkit.WithAppearanceOptions(o))
				tt := h.Tester
				menuClick(t, tt, "Actions")
				tt.Advance(time.Second)
				r := menuAccess(t, tt, ui.RoleMenuItem, "Hold to confirm").Bounds
				pt := ui.Point{X: r.X + r.W - 8, Y: r.Y + r.H/2}
				start := ctx.Now()
				if pointer {
					tt.MoveTo(pt)
					start = ctx.Now()
					tt.Press(pt, 0)
				} else {
					tt.Key(0, ui.KeyEnd)
					start = ctx.Now()
					tt.KeyPress(0, ui.KeySpace)
				}
				topY := int(r.Y + 4)
				crossedGlyph := false
				for step := 1; step <= 18; step++ {
					tt.Advance(9 * time.Millisecond)
					img := tt.Image()
					sampleAt := func(x, y int) s.Color {
						p := img.RGBAAt(x, y)
						return s.RGB(p.R, p.G, p.B)
					}
					fraction := float32(ctx.Now().Sub(start)) / float32(time.Second)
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
					tt.Release(pt)
				} else {
					tt.KeyRelease(0, ui.KeySpace)
				}
			})
		}
	}
}

func TestActionMenuHoldProgressEachRefresh(t *testing.T) {
	state := menu.ActionMenuState{}
	calls := 0
	h := testkit.New(t, func() {
		menu.ActionMenu(&state, menu.ActionMenuOptions{
			ObjectID: prop.Str("original"), TriggerLabel: prop.Str("Actions"),
			Actions: func() []menu.ActionItem {
				return []menu.ActionItem{{
					ID: "delete", Label: "Hold delete", Danger: true,
					HoldDuration: 600 * time.Millisecond,
					OnInvoke:     func(string) { calls++ },
				}}
			},
		}, ui.Element{})
	}, testkit.WithSize(400, 200))
	tt := h.Tester
	menuClick(t, tt, "Actions")
	tt.Advance(time.Second)
	tt.Key(0, ui.KeyEnd)
	tt.KeyPress(0, ui.KeySpace)
	previous := bytes.Clone(tt.Image().Pix)
	// Essential, short hold feedback must advance on each refresh without
	// rebuilding or relayouting the menu.
	h.AssertBudget("hold-progress", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		for frame := range 12 {
			tt.Advance(time.Second / 60)
			current := tt.Image().Pix
			if bytes.Equal(previous, current) {
				t.Fatalf("hold progress skipped refresh %d", frame+1)
			}
			copy(previous, current)
		}
	})
	if calls != 0 {
		t.Fatalf("progress confirmed early: calls %d", calls)
	}
	tt.KeyRelease(0, ui.KeySpace)
	tt.Advance(time.Second)
	if calls != 0 || tt.FrameRequested() || tt.Animating() {
		t.Fatal("released hold confirmed or kept requesting frames")
	}
}

func TestActionMenuHoldPointerAndKeys(t *testing.T) {
	for _, context := range []bool{false, true} {
		for _, key := range []ui.Key{ui.KeyUnknown, ui.KeySpace, ui.KeyEnter} {
			state := menu.NewActionMenuState()
			calls := []string{}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
					target := ui.ButtonBase().Style(s.Size(300, 48)).Label("Session")
					target.Children(func() {
						ui.Text("Session").Style(s.Grow(1))
						menu.ActionMenu(state, menu.ActionMenuOptions{
							ObjectID: prop.Str("original"), Title: prop.Str("Session"), TriggerLabel: prop.Str("Actions"),
							Actions: func() []menu.ActionItem {
								return []menu.ActionItem{
									{ID: "rename", Label: "Rename", OnInvoke: func(id string) { calls = append(calls, "rename "+id) }},
									{ID: "delete", Label: "Hold delete", Danger: true, Section: 2, HoldDuration: 600 * time.Millisecond, ConfirmLabel: "Must not arm", OnInvoke: func(id string) { calls = append(calls, id) }},
								}
							},
						}, target)
					})
				})
			}, testkit.WithSize(600, 400))
			tt := h.Tester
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
			if len(calls) != 0 || (!state.IsOpen() && !state.IsContextOpen()) {
				t.Fatal("short click fired or closed the menu")
			}
			r := menuAccess(t, tt, ui.RoleMenuItem, "Hold delete").Bounds
			pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
			if key == ui.KeyUnknown {
				tt.Press(pt, 0)
			} else {
				tt.Key(0, ui.KeyEnd)
				tt.KeyPress(0, key)
			}
			tt.Advance(560 * time.Millisecond)
			if len(calls) != 0 {
				t.Fatal("confirmation fired early")
			}
			if key != ui.KeyUnknown {
				tt.KeyRepeat(0, key)
			}
			tt.Advance(16 * time.Millisecond)
			tt.Frame()
			if len(calls) != 1 || calls[0] != "original" {
				t.Fatalf("context=%v key=%v calls=%v", context, key, calls)
			}
			if state.IsOpen() || state.IsContextOpen() {
				t.Fatal("completed hold did not close menu")
			}
			tt.Advance(time.Second)
			if len(calls) != 1 {
				t.Fatal("held input fired again")
			}
			if key == ui.KeyUnknown {
				tt.Release(pt)
			} else {
				tt.KeyRelease(0, key)
			}
			open()
			menuClick(t, tt, "Rename")
			if len(calls) != 2 || calls[1] != "rename original" {
				t.Fatal("ordinary menu item behavior changed")
			}
		}
	}
}

func TestActionMenuKeyboardHoldCommandContrastAndEscape(t *testing.T) {
	for _, key := range []ui.Key{ui.KeySpace, ui.KeyEnter} {
		var state menu.ActionMenuState
		h := testkit.New(t, func() {
			menu.ActionMenu(&state, menu.ActionMenuOptions{
				ObjectID: prop.Str("session"), TriggerLabel: prop.Str("Actions"),
				Actions: func() []menu.ActionItem {
					return []menu.ActionItem{{
						ID: "archive", Label: "Archive", Command: "/archive", Highlight: &menu.MenuHighlight{},
						HoldDuration: time.Second, OnInvoke: func(string) { t.Fatal("canceled hold fired") },
					}}
				},
			}, ui.Element{})
		}, testkit.WithSize(400, 200), testkit.WithMode(theme.AppearanceDark))
		open := func() {
			h.MustClick("Actions")
			h.Key(0, ui.KeyEnd)
			h.Advance(time.Second)
		}
		open()
		prefix := h.MustFind("/archive")
		row := menuAccess(t, h.Tester, ui.RoleMenuItem, "Archive").Bounds
		fillX, fillY := int(prefix.Center().X), int(row.Y+4)
		idle := h.Image().RGBAAt(fillX, fillY)
		before := h.CountColorIn(prefix, h.Tokens().Peek().Text.Muted, 2)
		h.KeyPress(0, key)
		h.Advance(750 * time.Millisecond)
		img := h.Image()
		bg := img.RGBAAt(fillX, fillY)
		if bg == idle {
			t.Fatalf("key %v: hold did not reach the prefix", key)
		}
		var best float64
		for y := int(prefix.Y); y < int(prefix.Y+prefix.H); y++ {
			for x := int(prefix.X); x < int(prefix.X+prefix.W); x++ {
				px := img.RGBAAt(x, y)
				best = max(best, theme.ContrastRatio(s.RGB(px.R, px.G, px.B), s.RGB(bg.R, bg.G, bg.B)))
			}
		}
		if best < theme.ContrastNormalText {
			t.Errorf("key %v: prefix contrast on held fill = %.2f", key, best)
		}
		h.Key(0, ui.KeyEscape)
		h.Advance(time.Second)
		h.KeyRelease(0, key)
		if !state.IsOpen() {
			open()
		}
		if got := h.CountColorIn(h.MustFind("/archive"), h.Tokens().Peek().Text.Muted, 2); before == 0 || got != before {
			t.Errorf("key %v: prefix did not reset after Escape, muted pixels %d to %d", key, before, got)
		}
	}
}

func TestActionMenuHoldCancellationAndOwnership(t *testing.T) {
	for _, mode := range []string{"release", "leave", "escape", "tab", "up", "disabled", "close", "switch-object", "window-hidden", "key-blur", "pointer-cancel"} {
		t.Run(mode, func(t *testing.T) {
			state := menu.NewActionMenuState()
			objectID := ui.NewSignal("original")
			calls := []string{}
			disabled := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
					menu.ActionMenu(state, menu.ActionMenuOptions{
						ObjectID:     objectID.Get,
						TriggerLabel: prop.Str("Actions"),
						Actions: func() []menu.ActionItem {
							return []menu.ActionItem{
								{ID: "rename", Label: "Rename", OnInvoke: func(string) {}},
								{ID: "delete", Label: "Hold delete", Danger: true, Disabled: disabled.Get(), HoldDuration: 600 * time.Millisecond, OnInvoke: func(id string) { calls = append(calls, id) }},
							}
						},
					}, ui.Element{})
				})
			}, testkit.WithSize(600, 400))
			tt := h.Tester
			menuClick(t, tt, "Actions")
			r := menuAccess(t, tt, ui.RoleMenuItem, "Hold delete").Bounds
			pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
			keyboard := mode == "up" || mode == "key-blur"
			if keyboard {
				tt.Key(0, ui.KeyEnd)
				tt.KeyPress(0, ui.KeySpace)
			} else {
				tt.Press(pt, 0)
			}
			tt.Advance(300 * time.Millisecond)
			switch mode {
			case "release":
				tt.Release(pt)
			case "leave":
				tt.MoveTo(ui.Point{X: 550, Y: 350})
				tt.MoveTo(pt)
			case "escape":
				tt.Key(0, ui.KeyEscape)
			case "tab":
				tt.Key(0, ui.KeyTab)
			case "up":
				tt.Key(0, ui.KeyUp)
			case "disabled":
				disabled.Set(true)
			case "close":
				state.Open.Set(false)
			case "switch-object":
				objectID.Set("replacement")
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
			tt.KeyRelease(0, ui.KeySpace)
			tt.Advance(time.Second)
			if tt.FrameRequested() || tt.Animating() {
				t.Fatal("canceled hold keeps scheduling")
			}
		})
	}
}

func TestActionMenuHoldSmoothRetractOnEarlyRelease(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		t.Run(fmt.Sprintf("reduced=%t", reduced), func(t *testing.T) {
			state := menu.ActionMenuState{}
			calls := 0
			h := testkit.New(t, func() {
				menu.ActionMenu(&state, menu.ActionMenuOptions{
					ObjectID: prop.Str("original"), TriggerLabel: prop.Str("Actions"),
					Actions: func() []menu.ActionItem {
						return []menu.ActionItem{{
							ID: "delete", Label: "Hold delete", Danger: true,
							HoldDuration: 600 * time.Millisecond,
							OnInvoke:     func(string) { calls++ },
						}}
					},
				}, ui.Element{})
			}, testkit.WithSize(400, 200), testkit.WithReduceMotion(reduced))
			tt := h.Tester
			menuClick(t, tt, "Actions")
			tt.Advance(time.Second)
			tt.Key(0, ui.KeyEnd)
			tt.KeyPress(0, ui.KeySpace)
			tt.Advance(300 * time.Millisecond)
			tt.KeyRelease(0, ui.KeySpace)
			if reduced {
				if tt.FrameRequested() || tt.Animating() {
					t.Fatal("reduced-motion menu hold cancel kept scheduling retract frames")
				}
				return
			}
			prev := bytes.Clone(tt.Image().Pix)
			steps := 0
			h.AssertBudget("hold-retract", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
				for range 6 {
					tt.Advance(time.Second / 60)
					if !bytes.Equal(prev, tt.Image().Pix) {
						steps++
						copy(prev, tt.Image().Pix)
					}
				}
			})
			if steps < 3 {
				t.Fatalf("menu hold retract painted only %d changing frames, want smooth multi-frame retract", steps)
			}
			tt.Advance(300 * time.Millisecond)
			if calls != 0 || tt.FrameRequested() || tt.Animating() {
				t.Fatalf("menu hold retract did not settle: calls=%d frame=%v anim=%v", calls, tt.FrameRequested(), tt.Animating())
			}
		})
	}
}

func TestActionMenuDefaultDangerOverTranslucentOverlay(t *testing.T) {
	backdrops := []struct {
		name  string
		color s.Color
	}{
		{name: "black", color: s.Hex("#000000")},
		{name: "midgray", color: s.Hex("#808080")},
		{name: "white", color: s.Hex("#ffffff")},
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		for _, backdrop := range backdrops {
			for _, highContrast := range []bool{false, true} {
				for _, pointer := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s/%s/hc=%t/ptr=%t", mode, backdrop.name, highContrast, pointer), func(t *testing.T) {
						o := theme.AppearanceOptions{
							Mode:          mode,
							HighContrast:  highContrast,
							PanelMaterial: theme.PanelTranslucent,
						}
						a := theme.NewAppearance(o)
						tok := a.Tokens()
						var state menu.ActionMenuState
						h := testkit.New(t, func() {
							ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(backdrop.color), s.Padding(16)).Children(func() {
								menu.ActionMenu(&state, menu.ActionMenuOptions{
									ObjectID: prop.Str("original"), TriggerLabel: prop.Str("Actions"),
									Actions: func() []menu.ActionItem {
										return []menu.ActionItem{{
											ID: "delete", Label: "Hold to delete", Danger: true,
											HoldDuration: time.Second,
											OnInvoke:     func(string) { t.Fatal("hold confirmed early") },
										}}
									},
								}, ui.Element{})
							})
						}, testkit.WithSize(400, 220), testkit.WithAppearanceOptions(o))
						tt := h.Tester
						menuClick(t, tt, "Actions")
						tt.Advance(time.Second)
						r := menuAccess(t, tt, ui.RoleMenuItem, "Hold to delete").Bounds
						sampleAt := func(img *image.RGBA, x, y int) s.Color {
							p := img.RGBAAt(x, y)
							return s.RGB(p.R, p.G, p.B)
						}
						topY := int(r.Y + 4)
						pt := ui.Point{X: r.X + r.W - 8, Y: r.Y + r.H/2}
						if pointer {
							tt.MoveTo(pt)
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
							tt.Press(pt, 0)
						} else {
							tt.KeyPress(0, ui.KeySpace)
						}
						tt.Advance(268 * time.Millisecond)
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
							tt.Release(pt)
						} else {
							tt.KeyRelease(0, ui.KeySpace)
						}
					})
				}
			}
		}
	}
}

func TestActionMenuHoldInterruptedByNavigation(t *testing.T) {
	calls := 0
	tt := testkit.New(t, func() {
		menu.ActionMenu(menu.NewActionMenuState(), menu.ActionMenuOptions{TriggerLabel: prop.Str("Actions"), Actions: func() []menu.ActionItem {
			return []menu.ActionItem{{ID: "delete", Label: "Delete", HoldDuration: time.Second, OnInvoke: func(string) { calls++ }}}
		}}, ui.Element{})
	}).Tester
	menuClick(t, tt, "Actions")
	tt.Key(0, ui.KeyHome)
	tt.KeyPress(0, ui.KeySpace)
	tt.Key(0, ui.KeyDown)
	tt.Advance(2 * time.Second)
	if calls != 0 {
		t.Fatal("hold survived navigation")
	}
	tt.KeyRelease(0, ui.KeySpace)
	tt.KeyPress(0, ui.KeySpace)
	tt.Advance(2 * time.Second)
	if calls != 1 {
		t.Fatal("fresh hold did not confirm")
	}
}

func BenchmarkMenuHoldUpdates(b *testing.B) {
	for _, kind := range []string{"idle", "progress", "sibling"} {
		b.Run(kind, func(b *testing.B) {
			n := 32
			if kind == "progress" {
				n = 1
			}
			list := make([]menu.ActionItem, n+1)
			for i := range n {
				id := fmt.Sprintf("Hold %d", i)
				list[i] = menu.ActionItem{ID: id, Label: id, HoldDuration: time.Hour, OnInvoke: func(string) {}}
			}
			rev := ui.NewSignal(false)
			tt := testkit.New(b, func() {
				menu.ActionMenu(menu.NewActionMenuState(), menu.ActionMenuOptions{TriggerLabel: prop.Str("Actions"), Actions: func() []menu.ActionItem {
					list[n] = menu.ActionItem{ID: "other", Label: "Other", Disabled: rev.Get(), OnInvoke: func(string) {}}
					return list
				}}, ui.Element{})
			}, testkit.WithSize(520, 480)).Tester
			if err := tt.Click("Actions"); err != nil {
				b.Fatal(err)
			}
			tt.Key(0, ui.KeyHome)
			if kind == "progress" {
				tt.KeyPress(0, ui.KeySpace)
			}
			b.ReportAllocs()
			for b.Loop() {
				switch kind {
				case "idle":
					tt.Key(0, ui.KeyF8)
				case "progress":
					tt.Frame()
				case "sibling":
					rev.Set(!rev.Peek())
					tt.Frame()
				}
			}
		})
	}
}

func TestActionMenuPressSession(t *testing.T) {
	for _, context := range []bool{false, true} {
		for _, hold := range []time.Duration{0, time.Second} {
			for _, dismiss := range []bool{true, false} {
				t.Run(fmt.Sprintf("context=%t/hold=%s/dismiss=%t", context, hold, dismiss), func(t *testing.T) {
					state := menu.NewActionMenuState()
					open := state.Open
					if context {
						open = state.ContextOpen
					}
					calls := 0
					reopen := ui.NewSignal(false)
					h := testkit.New(t, func() {
						target := ui.Button("Target")
						menu.ActionMenu(state, menu.ActionMenuOptions{ObjectID: prop.Str("row"), TriggerLabel: prop.Str("Actions"), Actions: func() []menu.ActionItem {
							return []menu.ActionItem{{ID: "delete", Label: "Delete", HoldDuration: hold, OnInvoke: func(string) { calls++ }}}
						}}, target)
						ui.Watch(reopen.Get, func(now, _ bool) {
							if !now {
								return
							}
							if dismiss {
								state.Dismiss()
							} else {
								open.Set(false)
							}
							open.Set(true)
						})
					}, testkit.WithSize(480, 340), testkit.WithReduceMotion(true))
					open.Set(true)
					h.Frame()
					pt := menuAccess(t, h.Tester, ui.RoleMenuItem, "Delete").Bounds.Center()
					h.Press(pt, 0)
					reopen.Set(true)
					h.Frame()
					h.Advance(time.Second)
					h.Release(pt)
					if calls != 0 || !open.Peek() {
						t.Fatalf("old press calls=%d open=%t", calls, open.Peek())
					}
					pt = menuAccess(t, h.Tester, ui.RoleMenuItem, "Delete").Bounds.Center()
					h.Press(pt, 0)
					h.Advance(time.Second)
					h.Release(pt)
					if calls != 1 {
						t.Fatalf("fresh press calls=%d", calls)
					}
				})
			}
		}
	}
}

func TestActionMenuCompetingRelease(t *testing.T) {
	var state menu.ActionMenuState
	calls := 0
	h := testkit.New(t, func() {
		menu.ActionMenu(&state, menu.ActionMenuOptions{ObjectID: prop.Str("row"), TriggerLabel: prop.Str("Actions"), Actions: func() []menu.ActionItem {
			return []menu.ActionItem{{ID: "delete", Label: "Delete", HoldDuration: time.Second, OnInvoke: func(string) { calls++ }}}
		}}, ui.Element{})
	}, testkit.WithSize(480, 340), testkit.WithReduceMotion(true))
	menuClick(t, h.Tester, "Actions")
	pt := menuAccess(t, h.Tester, ui.RoleMenuItem, "Delete").Bounds.Center()
	h.PressButton(pt, 2, 1)
	h.Press(pt, 0)
	h.ReleaseButton(pt, 2)
	h.Release(pt)
	h.Advance(time.Second)
	if calls != 0 {
		t.Fatal("short press completed hold")
	}
	h.Press(pt, 0)
	h.Advance(time.Second)
	h.Release(pt)
	if calls != 1 {
		t.Fatal("fresh hold failed")
	}
}

func TestActionMenuReopenResetsIntent(t *testing.T) {
	for _, context := range []bool{false, true} {
		for _, dispatch := range []bool{false, true} {
			t.Run(fmt.Sprintf("context=%t/dispatch=%t", context, dispatch), func(t *testing.T) {
				st := menu.NewActionMenuState()
				open := st.Open
				if context {
					open = st.ContextOpen
				}
				reopen := ui.NewSignal(false)
				calls := 0
				h := testkit.New(t, func() {
					target := ui.Button("Target")
					menu.ActionMenu(st, menu.ActionMenuOptions{
						ObjectID: prop.Str("row"), TriggerLabel: prop.Str("Actions"),
						Actions: func() []menu.ActionItem {
							return []menu.ActionItem{{ID: "delete", Label: "Delete", ConfirmLabel: "Confirm delete", OnInvoke: func(string) { calls++ }}}
						},
					}, target)
					ui.Watch(reopen.Get, func(now, _ bool) {
						if now {
							open.Set(false)
							open.Set(true)
						}
					})
				}, testkit.WithSize(480, 340), testkit.WithReduceMotion(true))
				open.Set(true)
				h.Frame()
				h.MustClick("Delete")
				if st.ArmedID() != "delete" {
					t.Fatal("action did not arm")
				}
				if dispatch {
					h.Advance(time.Second)
					h.MustClick("Confirm delete")
					if st.DispatchedID() != "delete" || calls != 1 {
						t.Fatal("action did not dispatch")
					}
				}
				reopen.Set(true)
				h.Frame()
				if !open.Peek() || st.ArmedID() != "" || st.DispatchedID() != "" {
					t.Fatalf("reopened=%t armed=%q dispatched=%q", open.Peek(), st.ArmedID(), st.DispatchedID())
				}
				before := calls
				h.MustClick("Delete")
				if calls != before || st.ArmedID() != "delete" {
					t.Fatal("fresh confirmation missing")
				}
			})
		}
	}
}
