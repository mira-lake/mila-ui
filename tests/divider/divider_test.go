package divider_test

import (
	"fmt"
	"image/color"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDividerUsesSemanticRuleAndFilledSurface(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/highContrast=%t", mode, highContrast), func(t *testing.T) {
				tok := theme.Resolve(mode, highContrast)
				edge := tok.Border.Subtle
				if highContrast {
					edge = tok.Border.Base
				}
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
						divider.Divider(divider.Options{})
						divider.Divider(divider.Options{Variant: divider.Double})
						divider.Divider(divider.Options{Variant: divider.Filled})
						ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(edge))
						ui.Box().Style(s.Width(s.Fill), s.Height(3), s.BorderWidth(1, 0), s.BorderColor(edge))
					})
				}, testkit.WithSize(160, 40), testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: mode, HighContrast: highContrast}))

				img := h.Image()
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
			tok := theme.Resolve(theme.AppearanceBlack, highContrast)
			wantEdge := tok.Border.Subtle
			if highContrast {
				wantEdge = tok.Border.Base
			}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
					divider.Divider(divider.Options{Variant: divider.Filled, Text: "Today", Label: "Date break"})
				})
			}, testkit.WithSize(320, 96), testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: highContrast}))

			group := h.MustAccessByRole(ui.RoleGroup, "Date break")
			img := h.Image()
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
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
					divider.Divider(divider.Options{Variant: variant, Label: "Section break"})
					divider.Divider(divider.Options{Variant: variant, Text: "Today", Label: "Activity"})
				})
			}, testkit.WithSize(320, 160))

			plain := h.MustAccessByRole(ui.RoleSeparator, "Section break")
			if plain.Focusable || !plain.Horizontal || plain.Vertical || plain.Bounds.W != 320 || plain.Bounds.H <= 0 {
				t.Fatalf("plain separator: %+v", plain)
			}
			h.MustAccessByRole(ui.RoleGroup, "Activity")
			h.MustAccessByRole(ui.RoleText, "Today")
		})
	}
}

func TestAlignmentAndLongLabelBounds(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		for _, variant := range []divider.Variant{divider.Single, divider.Double, divider.Filled} {
			for _, align := range []divider.Alignment{divider.Start, divider.Center, divider.End} {
				t.Run(fmt.Sprintf("rtl%v/%d/%d", rtl, variant, align), func(t *testing.T) {
					label := ui.NewSignal("Today")
					dir := ui.LeftToRight
					if rtl {
						dir = ui.RightToLeft
					}
					h := testkit.New(t, func() {
						ui.Column().Direction(dir).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
							divider.Divider(divider.Options{
								Variant:    variant,
								Align:      align,
								TextReader: label,
								Label:      "Break",
							})
						})
					}, testkit.WithSize(240, 100))

					info := h.MustAccessByRole(ui.RoleText, "Today")
					x := info.Bounds.X + info.Bounds.W/2
					if align == divider.Center && (x < 119 || x > 121) {
						t.Fatalf("center=%v", x)
					}
					if align != divider.Center && ((align == divider.Start) != rtl) != (x < 120) {
						t.Fatalf("wrong reading edge: x=%v", x)
					}
					longText := strings.Repeat("A long section heading ", 12)
					label.Set(longText)
					h.Frame()
					info = h.MustAccessByRole(ui.RoleText, longText)
					if info.Bounds.X < 0 || info.Bounds.X+info.Bounds.W > 240.1 {
						t.Fatalf("long text bounds: %+v", info)
					}
				})
			}
		}
	}
}

func TestContentKeepsKeyboardFocusAcrossPresentationChanges(t *testing.T) {
	variant := ui.NewSignal(divider.Single)
	align := ui.NewSignal(divider.Center)
	count := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			divider.Divider(divider.Options{
				VariantReader: variant,
				AlignReader:   align,
				Text:          "Replaced",
				Label:         "History",
				Content: func() {
					ui.Button("Load earlier").Key("action").OnClick(func() { count++ })
				},
			}).Key("break")
		})
	}, testkit.WithSize(240, 120))

	if _, ok := h.AccessByRole(ui.RoleText, "Replaced"); ok {
		t.Fatal("Content must replace Text")
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("Load earlier") {
		t.Fatal("slot button cannot receive keyboard focus")
	}
	h.Key(0, ui.KeyEnter)
	if count != 1 {
		t.Fatalf("activation count=%d", count)
	}
	for _, next := range []divider.Variant{divider.Double, divider.Filled, divider.Single} {
		variant.Set(next)
		align.Set(divider.End)
		h.Frame()
		if !h.Focused("Load earlier") {
			t.Fatal("presentation change lost content identity")
		}
		h.Key(0, ui.KeySpace)
	}
	if count != 4 {
		t.Fatalf("activation count=%d", count)
	}
}

func TestInsetActionMirrorsAndKeepsFocus(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(fmt.Sprint(direction), func(t *testing.T) {
			align := ui.NewSignal(divider.Start)
			label := ui.NewSignal("Review point")
			count := 0

			h := testkit.New(t, func() {
				ui.Column().Direction(direction).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					divider.Divider(divider.Options{
						AlignReader: align,
						Inset:       true,
						TextReader:  label,
						Actions: func() {
							ui.Button("Inspect").Key("inspect").OnClick(func() { count++ })
						},
					}).Key("point")
				})
			}, testkit.WithSize(300, 100))

			h.Key(0, ui.KeyTab)
			for _, next := range []divider.Alignment{divider.Start, divider.End, divider.Center, divider.Start} {
				align.Set(next)
				h.Frame()
				if !h.Focused("Inspect") {
					t.Fatal("moving the action slot lost native keyboard focus")
				}
				text := h.MustAccessByRole(ui.RoleText, label.Peek())
				action := h.MustAccessByRole(ui.RoleButton, "Inspect")
				if action.Bounds.W < 40 {
					t.Fatalf("action lost its usable width: %+v", action)
				}
				if next != divider.Center {
					labelFirst := text.Bounds.X < action.Bounds.X
					wantFirst := (next == divider.Start) == (direction == ui.LeftToRight)
					if labelFirst != wantFirst {
						t.Fatalf("align=%v dir=%v: action did not move to opposite reading edge (text=%+v action=%+v)",
							next, direction, text.Bounds, action.Bounds)
					}
					if text.Bounds.X < 27 || text.Bounds.X+text.Bounds.W > 273 {
						t.Fatalf("label lost its outer inset: %+v", text.Bounds)
					}
				}
				h.Key(0, ui.KeyEnter)
			}
			if count != 4 {
				t.Fatalf("action fired %d times, want 4", count)
			}
			longLabel := strings.Repeat("A long review point ", 20)
			label.Set(longLabel)
			h.Frame()
			text := h.MustAccessByRole(ui.RoleText, longLabel)
			action := h.MustAccessByRole(ui.RoleButton, "Inspect")
			if text.Bounds.X < 0 || text.Bounds.X+text.Bounds.W > 300 || action.Bounds.W < 40 {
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
					h := testkit.New(t, func() {
						ui.Column().Direction(direction).Style(s.Width(40)).Children(func() {
							divider.Divider(divider.Options{
								Variant: variant,
								Align:   align,
								Inset:   true,
								Label:   "Section",
								Text:    label,
								Actions: func() {
									ui.Button("Use").Style(s.Width(40)).OnClick(func() { clicks++ })
								},
							})
						})
					}, testkit.WithSize(160, 100))

					group := h.MustAccessByRole(ui.RoleGroup, "Section")
					action := h.MustAccessByRole(ui.RoleButton, "Use")
					if group.Bounds.W != 40 || action.Bounds.W != 40 ||
						action.Bounds.X < group.Bounds.X-.1 || action.Bounds.X+action.Bounds.W > group.Bounds.X+group.Bounds.W+.1 {
						t.Fatalf("action must fit its divider: group=%+v button=%+v", group.Bounds, action.Bounds)
					}
					h.MustAccessByRole(ui.RoleText, label)
					h.ClickAt(ui.Point{X: action.Bounds.X + 20, Y: action.Bounds.Y + action.Bounds.H/2})
					if clicks != 1 || !h.Focused("Use") {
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
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
					ui.Row().Style(s.Height(28), s.Align(s.Center), s.Gap(8)).Children(func() {
						divider.Divider(divider.Options{
							Orientation: ui.Vertical,
							Hairline:    true,
							Length:      14,
							Label:       "Toolbar split",
						})
						divider.Divider(divider.Options{
							Orientation: ui.Vertical,
							Hairline:    true,
							Length:      14,
							Decorative:  true,
							Label:       "Hidden vertical",
						})
					})
					divider.Divider(divider.Options{
						Hairline:   true,
						Length:     24,
						Decorative: true,
						Label:      "Hidden horizontal",
					})
					divider.Divider(divider.Options{
						Hairline: true,
						Length:   48,
						Label:    "Short rule",
					})
				})
			}, testkit.WithSize(200, 120), testkit.WithMode(mode))

			vSep := h.MustAccessByRole(ui.RoleSeparator, "Toolbar split")
			if !vSep.Vertical || vSep.Horizontal || vSep.Bounds.W != theme.BorderWidthBase || vSep.Bounds.H != 14 {
				t.Fatalf("vertical separator = %+v, want 1x14 vertical", vSep)
			}
			if _, ok := h.AccessByRole(ui.RoleSeparator, "Hidden vertical"); ok {
				t.Fatal("decorative vertical divider should stay access-hidden")
			}
			if _, ok := h.AccessByRole(ui.RoleSeparator, "Hidden horizontal"); ok {
				t.Fatal("decorative horizontal divider should stay access-hidden")
			}
			hSep := h.MustAccessByRole(ui.RoleSeparator, "Short rule")
			if !hSep.Horizontal || hSep.Bounds.W != 48 || hSep.Bounds.H != theme.BorderWidthBase {
				t.Fatalf("short horizontal separator = %+v, want 48x1 horizontal", hSep)
			}
		})
	}
}

func TestDividerHairlineToneAndLengthAcrossPlainVariants(t *testing.T) {
	for _, hc := range []bool{false, true} {
		t.Run(fmt.Sprintf("highContrast=%t", hc), func(t *testing.T) {
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Column().Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
					s.Padding(12),
					s.Gap(8),
				).Children(func() {
					divider.Divider(divider.Options{Length: 80, Label: "Subtle rule"})
					divider.Divider(divider.Options{Hairline: true, Length: 80, Label: "Hairline rule"})
					divider.Divider(divider.Options{Variant: divider.Double, Length: 48, Label: "Short double"})
					divider.Divider(divider.Options{Variant: divider.Filled, Length: 48, Label: "Short filled"})
				})
			}, testkit.WithSize(200, 140), testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: theme.AppearanceLight, HighContrast: hc}))

			subNode := h.MustAccessByRole(ui.RoleSeparator, "Subtle rule")
			hairNode := h.MustAccessByRole(ui.RoleSeparator, "Hairline rule")
			img := h.Image()
			subPx := img.RGBAAt(int(subNode.Bounds.X+20), int(subNode.Bounds.Y))
			hairPx := img.RGBAAt(int(hairNode.Bounds.X+20), int(hairNode.Bounds.Y))
			if hc {
				if subPx != hairPx {
					t.Fatalf("HighContrast should promote Hairline (%+v) to match Subtle/Base (%+v)", hairPx, subPx)
				}
			} else if subPx == hairPx {
				t.Fatalf("normal contrast Hairline (%+v) should be lighter than Subtle (%+v)", hairPx, subPx)
			}

			dblNode := h.MustAccessByRole(ui.RoleSeparator, "Short double")
			if dblNode.Bounds.W != 48 {
				t.Fatalf("plain Double divider with Length=48 got %+v", dblNode.Bounds)
			}
			fillNode := h.MustAccessByRole(ui.RoleSeparator, "Short filled")
			if fillNode.Bounds.W != 48 {
				t.Fatalf("plain Filled divider with Length=48 got %+v", fillNode.Bounds)
			}
		})
	}
}

func TestDividerUpdatesLiveOnThemeModeSwitch(t *testing.T) {
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			divider.Divider(divider.Options{Variant: divider.Filled, Text: "Live", Label: "Live break"})
		})
	}, testkit.WithSize(240, 80), testkit.WithMode(theme.AppearanceLight))

	group := h.MustAccessByRole(ui.RoleGroup, "Live break")
	x := int(group.Bounds.X + group.Bounds.W/2)
	topY := int(group.Bounds.Y)

	lightTok := theme.Resolve(theme.AppearanceLight, false)
	lightFace := color.RGBA{R: lightTok.Surface.Base.R, G: lightTok.Surface.Base.G, B: lightTok.Surface.Base.B, A: 255}
	if got := h.Image().RGBAAt(x, topY); got != lightFace {
		t.Fatalf("light filled top pixel = %v, want surface %v", got, lightFace)
	}

	// Switching to OLED Black adds the stroke-elevation edge dynamically.
	h.SetMode(theme.AppearanceBlack)
	oledTok := theme.Resolve(theme.AppearanceBlack, false)
	oledEdge := color.RGBA{R: oledTok.Border.Subtle.R, G: oledTok.Border.Subtle.G, B: oledTok.Border.Subtle.B, A: 255}
	if got := h.Image().RGBAAt(x, topY); got != oledEdge {
		t.Fatalf("OLED filled top pixel = %v, want edge %v", got, oledEdge)
	}

	// Switching to Dark removes the OLED border and applies dark Surface.Base.
	h.SetMode(theme.AppearanceDark)
	darkTok := theme.Resolve(theme.AppearanceDark, false)
	darkFace := color.RGBA{R: darkTok.Surface.Base.R, G: darkTok.Surface.Base.G, B: darkTok.Surface.Base.B, A: 255}
	if got := h.Image().RGBAAt(x, topY); got != darkFace {
		t.Fatalf("dark filled top pixel = %v, want surface %v", got, darkFace)
	}
}

func TestReactiveDividerTabOrderMatchesVisualOrderAcrossAlignments(t *testing.T) {
	variant := ui.NewSignal(divider.Single)
	align := ui.NewSignal(divider.Start)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(8)).Children(func() {
			ui.Button("Before").Key("before-btn")
			divider.Divider(divider.Options{
				VariantReader: variant,
				AlignReader:   align,
				Inset:         true,
				Label:         "Dual slot",
				Content: func() {
					ui.Button("ContentBtn").Key("content-btn")
				},
				Actions: func() {
					ui.Button("ActionBtn").Key("action-btn")
				},
			}).Key("dual-divider")
			ui.Button("After").Key("after-btn")
		})
	}, testkit.WithSize(360, 140))

	checkOrder := func(label string, first, second string) {
		t.Helper()
		if err := h.Focus("Before"); err != nil {
			t.Fatalf("%s: focus Before: %v", label, err)
		}
		h.Key(0, ui.KeyTab)
		if !h.Focused(first) {
			t.Fatalf("%s: Tab from Before focused wrong control, want %q", label, first)
		}
		h.Key(0, ui.KeyTab)
		if !h.Focused(second) {
			t.Fatalf("%s: Tab from %q focused wrong control, want %q", label, first, second)
		}
		h.Key(0, ui.KeyTab)
		if !h.Focused("After") {
			t.Fatalf("%s: Tab from %q did not reach After", label, second)
		}
		// Reverse Shift+Tab must walk back in exact reverse order.
		h.Key(ui.Shift, ui.KeyTab)
		if !h.Focused(second) {
			t.Fatalf("%s: Shift+Tab from After focused wrong control, want %q", label, second)
		}
		h.Key(ui.Shift, ui.KeyTab)
		if !h.Focused(first) {
			t.Fatalf("%s: Shift+Tab from %q focused wrong control, want %q", label, second, first)
		}
		h.Key(ui.Shift, ui.KeyTab)
		if !h.Focused("Before") {
			t.Fatalf("%s: Shift+Tab from %q did not return to Before", label, first)
		}
	}

	// Start: Content precedes Actions visually and in Tab order.
	checkOrder("single/start", "ContentBtn", "ActionBtn")

	// Center: Content still precedes Actions; focus survives alignment change.
	if err := h.Focus("ContentBtn"); err != nil {
		t.Fatal(err)
	}
	align.Set(divider.Center)
	h.Frame()
	if !h.Focused("ContentBtn") {
		t.Fatal("changing Start->Center lost focus on ContentBtn")
	}
	checkOrder("single/center", "ContentBtn", "ActionBtn")

	// End: Actions moves before Content visually and in Tab order while ContentBtn keeps focus.
	if err := h.Focus("ContentBtn"); err != nil {
		t.Fatal(err)
	}
	align.Set(divider.End)
	h.Frame()
	if !h.Focused("ContentBtn") {
		t.Fatal("changing Center->End lost focus on ContentBtn")
	}
	checkOrder("single/end", "ActionBtn", "ContentBtn")

	// Returning End->Start while ActionBtn is focused preserves ActionBtn focus and restores order.
	if err := h.Focus("ActionBtn"); err != nil {
		t.Fatal(err)
	}
	align.Set(divider.Start)
	h.Frame()
	if !h.Focused("ActionBtn") {
		t.Fatal("changing End->Start lost focus on ActionBtn")
	}
	checkOrder("single/start-return", "ContentBtn", "ActionBtn")

	// Variant transitions keep exact Tab order for both End and Start.
	for _, v := range []divider.Variant{divider.Double, divider.Filled} {
		variant.Set(v)
		align.Set(divider.End)
		h.Frame()
		checkOrder(fmt.Sprintf("variant=%d/end", v), "ActionBtn", "ContentBtn")
		align.Set(divider.Start)
		h.Frame()
		checkOrder(fmt.Sprintf("variant=%d/start", v), "ContentBtn", "ActionBtn")
	}
}
