package divider_test

import (
	"fmt"
	"image/color"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDividerUsesSemanticRuleAndFilledSurface(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/highContrast=%t", mode, highContrast), func(t *testing.T) {
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: highContrast})
				tok := app.Tokens()
				edge := tok.Border.Subtle
				if highContrast {
					edge = tok.Border.Base
				}
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(app.Theme)
					ui.Column(c).Fill().Children(func() {
						divider.Divider(c, divider.Options{})
						divider.Divider(c, divider.Options{Variant: divider.Double})
						divider.Divider(c, divider.Options{Variant: divider.Filled})
						ui.Box(c).FillWidth().Height(1).Background(edge)
						ui.Box(c).FillWidth().Height(3).BorderWidth(1, 0).BorderColor(edge)
					})
				}, 160, 40)
				img := tt.Image()
				if got, want := img.RGBAAt(80, 0), img.RGBAAt(80, 17); got != want {
					t.Errorf("single rule = %v, want %v", got, want)
				}
				for _, y := range []int{1, 8} {
					if got, want := img.RGBAAt(80, y), img.RGBAAt(80, 18); got != want {
						t.Errorf("double rule at y=%d = %v, want %v", y, got, want)
					}
				}
				face := tok.Surface.Base
				if got, want := img.RGBAAt(80, 12), (color.RGBA{R: face.R, G: face.G, B: face.B, A: 255}); got != want {
					t.Errorf("filled strip = %v, want %v", got, want)
				}
				if mode == theme.AppearanceBlack {
					// On OLED, Filled renders a subtle border so the strip stays visible on pure black.
					wantEdge := color.RGBA{R: edge.R, G: edge.G, B: edge.B, A: 255}
					if got := img.RGBAAt(80, 9); got != wantEdge {
						t.Errorf("OLED filled top edge = %v, want %v", got, wantEdge)
					}
					if got := img.RGBAAt(80, 16); got != wantEdge {
						t.Errorf("OLED filled bottom edge = %v, want %v", got, wantEdge)
					}
				}
			})
		}
	}
}

func TestFilledDividerRemainsVisibleOnOLED(t *testing.T) {
	for _, highContrast := range []bool{false, true} {
		t.Run(fmt.Sprintf("highContrast=%t", highContrast), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: highContrast})
			tok := app.Tokens()
			wantEdge := tok.Border.Subtle
			if highContrast {
				wantEdge = tok.Border.Base
			}
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Padding(16).Children(func() {
					divider.Divider(c, divider.Options{Variant: divider.Filled, Text: "Today", Label: "Date break"})
				})
			}, 320, 96)
			group, ok := tt.AccessByRole(ui.RoleGroup, "Date break")
			if !ok {
				t.Fatal("missing populated filled divider")
			}
			img := tt.Image()
			want := color.RGBA{R: wantEdge.R, G: wantEdge.G, B: wantEdge.B, A: 255}
			top := img.RGBAAt(int(group.Bounds.X+group.Bounds.W/2), int(group.Bounds.Y))
			bottom := img.RGBAAt(int(group.Bounds.X+group.Bounds.W/2), int(group.Bounds.Y+group.Bounds.H-1))
			if top != want || bottom != want {
				t.Fatalf("OLED filled divider edges = (%v, %v), want %v", top, bottom, want)
			}
		})
	}
}

func TestPlainAndPopulatedSemantics(t *testing.T) {
	for _, variant := range []divider.Variant{divider.Single, divider.Double, divider.Filled} {
		t.Run(fmt.Sprint(variant), func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).FillWidth().Gap(16).Children(func() {
					divider.Divider(c, divider.Options{Variant: variant, Label: "Section break"})
					divider.Divider(c, divider.Options{Variant: variant, Text: "Today", Label: "Activity"})
				})
			}, 320, 160)
			plain, ok := tt.AccessByRole(ui.RoleSeparator, "Section break")
			if !ok || plain.Focusable || !plain.Horizontal || plain.Vertical || plain.Bounds.W != 320 || plain.Bounds.H <= 0 {
				t.Fatalf("plain separator: %+v, present=%v", plain, ok)
			}
			if _, ok := tt.AccessByRole(ui.RoleGroup, "Activity"); !ok {
				t.Fatal("populated divider must be a group")
			}
			if _, ok := tt.AccessByRole(ui.RoleText, "Today"); !ok {
				t.Fatal("label missing from semantic tree")
			}
		})
	}
}

func TestAlignmentAndLongLabelBounds(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		for _, variant := range []divider.Variant{divider.Single, divider.Double, divider.Filled} {
			for _, align := range []divider.Alignment{divider.Start, divider.Center, divider.End} {
				t.Run(fmt.Sprintf("rtl%v/%d/%d", rtl, variant, align), func(t *testing.T) {
					label := "Today"
					tt := ui.NewTester(func(c *ui.Context) {
						ui.Column(c).Fill().Direction(func() ui.Direction {
							if rtl {
								return ui.RightToLeft
							}
							return ui.LeftToRight
						}()).Children(func() {
							divider.Divider(c, divider.Options{Variant: variant, Align: align, Text: label, Label: "Break"})
						})
					}, 240, 100)
					info, ok := tt.AccessByRole(ui.RoleText, label)
					if !ok {
						t.Fatal("missing text")
					}
					x := info.Bounds.X + info.Bounds.W/2
					if align == divider.Center && (x < 119 || x > 121) {
						t.Fatalf("center=%v", x)
					}
					if align != divider.Center && ((align == divider.Start) != rtl) != (x < 120) {
						t.Fatalf("wrong reading edge: x=%v", x)
					}
					label = strings.Repeat("A long section heading ", 12)
					tt.Frame()
					info, ok = tt.AccessByRole(ui.RoleText, label)
					if !ok || info.Bounds.X < 0 || info.Bounds.X+info.Bounds.W > 240.1 {
						t.Fatalf("long text bounds: %+v", info)
					}
				})
			}
		}
	}
}

func TestContentKeepsKeyboardFocusAcrossPresentationChanges(t *testing.T) {
	variant, align := divider.Single, divider.Center
	count := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).FillWidth().Children(func() {
			divider.Divider(c.Key("break"), divider.Options{Variant: variant, Align: align, Text: "Replaced", Label: "History", Content: func() {
				ui.Button(c.Key("action"), "Load earlier").OnClick(func() { count++ })
			}})
		})
	}, 240, 120)
	if _, ok := tt.AccessByRole(ui.RoleText, "Replaced"); ok {
		t.Fatal("Content must replace Text")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Load earlier") {
		t.Fatal("slot button cannot receive keyboard focus")
	}
	tt.Key(0, ui.KeyEnter)
	if count != 1 {
		t.Fatalf("activation count=%d", count)
	}
	for _, next := range []divider.Variant{divider.Double, divider.Filled, divider.Single} {
		variant, align = next, divider.End
		tt.Frame()
		if !tt.Focused("Load earlier") {
			t.Fatal("presentation change lost content identity")
		}
		tt.Key(0, ui.KeySpace)
	}
	if count != 4 {
		t.Fatalf("activation count=%d", count)
	}
}

func TestInsetActionMirrorsAndKeepsFocus(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(fmt.Sprint(direction), func(t *testing.T) {
			align, label, count := divider.Start, "Review point", 0
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Direction(direction).Children(func() {
					divider.Divider(c.Key("point"), divider.Options{
						Align: align, Inset: true, Text: label,
						Actions: func() {
							ui.Button(c.Key("inspect"), "Inspect").OnClick(func() { count++ })
						},
					})
				})
			}, 300, 100)
			tt.Key(0, ui.KeyTab)
			for _, next := range []divider.Alignment{divider.Start, divider.End, divider.Center, divider.Start} {
				align = next
				tt.Frame()
				if !tt.Focused("Inspect") {
					t.Fatal("moving the action slot lost native keyboard focus")
				}
				text, ok := tt.AccessByRole(ui.RoleText, label)
				if !ok {
					t.Fatal("label is not accessible")
				}
				action, ok := tt.AccessByRole(ui.RoleButton, "Inspect")
				if !ok || action.Bounds.W < 40 {
					t.Fatalf("action lost its usable width: %+v", action)
				}
				if align != divider.Center {
					labelFirst := text.Bounds.X < action.Bounds.X
					wantFirst := (align == divider.Start) == (direction == ui.LeftToRight)
					if labelFirst != wantFirst {
						t.Fatal("action did not move to the opposite reading edge")
					}
					if text.Bounds.X < 27 || text.Bounds.X+text.Bounds.W > 273 {
						t.Fatalf("label lost its outer inset: %+v", text.Bounds)
					}
				}
				tt.Key(0, ui.KeyEnter)
			}
			if count != 4 {
				t.Fatalf("action fired %d times, want 4", count)
			}
			label = strings.Repeat("A long review point ", 20)
			tt.Frame()
			text, ok := tt.AccessByRole(ui.RoleText, label)
			action, actionOK := tt.AccessByRole(ui.RoleButton, "Inspect")
			if !ok || !actionOK || text.Bounds.X < 0 || text.Bounds.X+text.Bounds.W > 300 || action.Bounds.W < 40 {
				t.Fatalf("long content squeezed the action: text=%+v action=%+v", text.Bounds, action.Bounds)
			}
		})
	}
}

func TestNarrowDividerKeepsAButtonThatFitsInsideItsBounds(t *testing.T) {
	const label = "A lengthy section heading"
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		for _, variant := range []divider.Variant{divider.Single, divider.Double, divider.Filled} {
			for _, align := range []divider.Alignment{divider.Start, divider.Center, divider.End} {
				t.Run(fmt.Sprintf("%s/%d/%d", direction, variant, align), func(t *testing.T) {
					clicks := 0
					tt := ui.NewTester(func(c *ui.Context) {
						ui.Column(c).Width(40).Direction(direction).Children(func() {
							divider.Divider(c, divider.Options{
								Variant: variant, Align: align, Inset: true,
								Label: "Section", Text: label,
								Actions: func() { ui.Button(c, "Use").Width(40).OnClick(func() { clicks++ }) },
							})
						})
					}, 160, 100)
					group, groupOK := tt.AccessByRole(ui.RoleGroup, "Section")
					action, actionOK := tt.AccessByRole(ui.RoleButton, "Use")
					if !groupOK || !actionOK || group.Bounds.W != 40 || action.Bounds.W != 40 ||
						action.Bounds.X < group.Bounds.X-.1 || action.Bounds.X+action.Bounds.W > group.Bounds.X+group.Bounds.W+.1 {
						t.Fatalf("action must fit its divider: group=%+v button=%+v", group.Bounds, action.Bounds)
					}
					if _, ok := tt.AccessByRole(ui.RoleText, label); !ok {
						t.Fatal("full label was lost at minimum width")
					}
					tt.ClickAt(action.Bounds.X+20, action.Bounds.Y+action.Bounds.H/2)
					if clicks != 1 || !tt.Focused("Use") {
						t.Fatal("button lost pointer activation or focus")
					}
				})
			}
		}
	}
}

func TestVerticalHairlineLengthAndDecorativeDividers(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Padding(12).Gap(8).Children(func() {
					ui.Row(c).Height(28).AlignItems(ui.Center).Gap(8).Children(func() {
						divider.Divider(c, divider.Options{
							Orientation: ui.Vertical,
							Hairline:    true,
							Length:      14,
							Label:       "Toolbar split",
						})
						divider.Divider(c, divider.Options{
							Orientation: ui.Vertical,
							Hairline:    true,
							Length:      14,
							Decorative:  true,
							Label:       "Hidden vertical",
						})
					})
					divider.Divider(c, divider.Options{
						Hairline:   true,
						Length:     24,
						Decorative: true,
						Label:      "Hidden horizontal",
					})
					divider.Divider(c, divider.Options{
						Hairline: true,
						Length:   48,
						Label:    "Short rule",
					})
				})
			}, 200, 120)

			vSep, ok := tt.AccessByRole(ui.RoleSeparator, "Toolbar split")
			if !ok || !vSep.Vertical || vSep.Horizontal || vSep.Bounds.W != theme.BorderWidthBase || vSep.Bounds.H != 14 {
				t.Fatalf("vertical separator = %+v, ok=%v, want 1x14 vertical", vSep, ok)
			}
			if _, ok := tt.AccessByRole(ui.RoleSeparator, "Hidden vertical"); ok {
				t.Fatal("decorative vertical divider should stay access-hidden")
			}
			if _, ok := tt.AccessByRole(ui.RoleSeparator, "Hidden horizontal"); ok {
				t.Fatal("decorative horizontal divider should stay access-hidden")
			}
			hSep, ok := tt.AccessByRole(ui.RoleSeparator, "Short rule")
			if !ok || !hSep.Horizontal || hSep.Bounds.W != 48 || hSep.Bounds.H != theme.BorderWidthBase {
				t.Fatalf("short horizontal separator = %+v, ok=%v, want 48x1 horizontal", hSep, ok)
			}
		})
	}
}

func TestDividerHairlineToneAndLengthAcrossPlainVariants(t *testing.T) {
	for _, hc := range []bool{false, true} {
		t.Run(fmt.Sprintf("highContrast=%t", hc), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, HighContrast: hc})
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Background(app.Tokens().Surface.Canvas).Padding(12).Gap(8).Children(func() {
					divider.Divider(c, divider.Options{Length: 80, Label: "Subtle rule"})
					divider.Divider(c, divider.Options{Hairline: true, Length: 80, Label: "Hairline rule"})
					divider.Divider(c, divider.Options{Variant: divider.Double, Length: 48, Label: "Short double"})
					divider.Divider(c, divider.Options{Variant: divider.Filled, Length: 48, Label: "Short filled"})
				})
			}, 200, 140)

			subNode, ok := tt.AccessByRole(ui.RoleSeparator, "Subtle rule")
			if !ok {
				t.Fatal("missing Subtle rule")
			}
			hairNode, ok := tt.AccessByRole(ui.RoleSeparator, "Hairline rule")
			if !ok {
				t.Fatal("missing Hairline rule")
			}
			img := tt.Image()
			subPx := img.RGBAAt(int(subNode.Bounds.X+20), int(subNode.Bounds.Y))
			hairPx := img.RGBAAt(int(hairNode.Bounds.X+20), int(hairNode.Bounds.Y))
			if hc {
				if subPx != hairPx {
					t.Fatalf("HighContrast should promote Hairline (%+v) to match Subtle/Base (%+v)", hairPx, subPx)
				}
			} else if subPx == hairPx {
				t.Fatalf("normal contrast Hairline (%+v) should be lighter than Subtle (%+v)", hairPx, subPx)
			}

			dblNode, ok := tt.AccessByRole(ui.RoleSeparator, "Short double")
			if !ok || dblNode.Bounds.W != 48 {
				t.Fatalf("plain Double divider with Length=48 got %+v, ok=%v", dblNode.Bounds, ok)
			}
			fillNode, ok := tt.AccessByRole(ui.RoleSeparator, "Short filled")
			if !ok || fillNode.Bounds.W != 48 {
				t.Fatalf("plain Filled divider with Length=48 got %+v, ok=%v", fillNode.Bounds, ok)
			}
		})
	}
}
