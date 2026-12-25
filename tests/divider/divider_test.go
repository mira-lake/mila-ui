package divider_test

import (
	"fmt"
	"image/color"
	"math"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/prop"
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
					divider.Divider(divider.Options{Variant: divider.Filled, Text: prop.Str("Today")}).Label("Date break")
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
					divider.Divider(divider.Options{Variant: variant}).Label("Section break")
					divider.Divider(divider.Options{Variant: variant, Text: prop.Str("Today")}).Label("Activity")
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
								Variant: variant,
								Align:   align,
								Text:    label.Get,
							}).Label("Break")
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

func TestContentReplacesTextAndSupportsDynamicPresentationSwap(t *testing.T) {
	variant := ui.NewSignal(divider.Single)
	align := ui.NewSignal(divider.Center)
	count := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			ui.DynamicOn(func() int { return int(variant.Get())*4 + int(align.Get()) }, func(int) {
				divider.Divider(divider.Options{
					Variant: variant.Peek(),
					Align:   align.Peek(),
					Text:    prop.Str("Replaced"),
					Content: func() {
						ui.Button("Load earlier").Key("action").OnClick(func() { count++ })
					},
				}).Label("History")
			})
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
		h.MustClickRole(ui.RoleButton, "Load earlier")
	}
	if count != 4 {
		t.Fatalf("activation count=%d", count)
	}
}

func TestInsetActionMirrorsAndKeepsFocusAcrossLiveTextUpdates(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		for _, align := range []divider.Alignment{divider.Start, divider.Center, divider.End} {
			t.Run(fmt.Sprintf("%v/%d", direction, align), func(t *testing.T) {
				label := ui.NewSignal("Review point")
				count := 0

				h := testkit.New(t, func() {
					ui.Column().Direction(direction).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
						divider.Divider(divider.Options{
							Align: align,
							Inset: true,
							Text:  label.Get,
							Actions: func() {
								ui.Button("Inspect").Key("inspect").OnClick(func() { count++ })
							},
						}).Key("point")
					})
				}, testkit.WithSize(300, 100))

				h.Key(0, ui.KeyTab)
				if !h.Focused("Inspect") {
					t.Fatal("action slot did not receive keyboard focus")
				}
				text := h.MustAccessByRole(ui.RoleText, label.Peek())
				action := h.MustAccessByRole(ui.RoleButton, "Inspect")
				if action.Bounds.W < 40 {
					t.Fatalf("action lost its usable width: %+v", action)
				}
				if align != divider.Center {
					labelFirst := text.Bounds.X < action.Bounds.X
					wantFirst := (align == divider.Start) == (direction == ui.LeftToRight)
					if labelFirst != wantFirst {
						t.Fatalf("align=%v dir=%v: action did not sit on opposite reading edge (text=%+v action=%+v)",
							align, direction, text.Bounds, action.Bounds)
					}
					if text.Bounds.X < 27 || text.Bounds.X+text.Bounds.W > 273 {
						t.Fatalf("label lost its outer inset: %+v", text.Bounds)
					}
				}
				h.Key(0, ui.KeyEnter)
				if count != 1 {
					t.Fatalf("action fired %d times, want 1", count)
				}

				longLabel := strings.Repeat("A long review point ", 20)
				label.Set(longLabel)
				h.Frame()
				if !h.Focused("Inspect") {
					t.Fatal("updating live Text lost native keyboard focus on action slot")
				}
				text = h.MustAccessByRole(ui.RoleText, longLabel)
				action = h.MustAccessByRole(ui.RoleButton, "Inspect")
				if text.Bounds.X < 0 || text.Bounds.X+text.Bounds.W > 300 || action.Bounds.W < 40 {
					t.Fatalf("long content squeezed the action: text=%+v action=%+v", text.Bounds, action.Bounds)
				}
			})
		}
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
								Text:    prop.Str(label),
								Actions: func() {
									ui.Button("Use").Style(s.Width(40)).OnClick(func() { clicks++ })
								},
							}).Label("Section")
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
						}).Label("Toolbar split")
						divider.Divider(divider.Options{
							Orientation: ui.Vertical,
							Hairline:    true,
							Length:      14,
							Decorative:  true,
						})
					})
					divider.Divider(divider.Options{
						Hairline:   true,
						Length:     24,
						Decorative: true,
					})
					divider.Divider(divider.Options{
						Hairline: true,
						Length:   48,
					}).Label("Short rule")
				})
			}, testkit.WithSize(200, 120), testkit.WithMode(mode))

			vSep := h.MustAccessByRole(ui.RoleSeparator, "Toolbar split")
			if !vSep.Vertical || vSep.Horizontal || vSep.Bounds.W != theme.BorderWidthBase || vSep.Bounds.H != 14 {
				t.Fatalf("vertical separator = %+v, want 1x14 vertical", vSep)
			}
			// Only the two non-decorative separators should appear in accessibility.
			seps := 0
			for _, a := range h.AccessAll() {
				if a.Role == ui.RoleSeparator {
					seps++
				}
			}
			if seps != 2 {
				t.Fatalf("separators = %d, want 2 (decorative rules must stay access-hidden)", seps)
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
					divider.Divider(divider.Options{Length: 80}).Label("Subtle rule")
					divider.Divider(divider.Options{Hairline: true, Length: 80}).Label("Hairline rule")
					divider.Divider(divider.Options{Variant: divider.Double, Length: 48}).Label("Short double")
					divider.Divider(divider.Options{Variant: divider.Filled, Length: 48}).Label("Short filled")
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
			divider.Divider(divider.Options{Variant: divider.Filled, Text: prop.Str("Live")}).Label("Live break")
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

func TestDividerTabOrderMatchesVisualOrderAcrossVariantsAndAlignments(t *testing.T) {
	for _, v := range []divider.Variant{divider.Single, divider.Double, divider.Filled} {
		for _, a := range []divider.Alignment{divider.Start, divider.Center, divider.End} {
			t.Run(fmt.Sprintf("variant=%d/align=%d", v, a), func(t *testing.T) {
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(8)).Children(func() {
						ui.Button("Before").Key("before-btn")
						divider.Divider(divider.Options{
							Variant: v,
							Align:   a,
							Inset:   true,
							Content: func() {
								ui.Button("ContentBtn").Key("content-btn")
							},
							Actions: func() {
								ui.Button("ActionBtn").Key("action-btn")
							},
						}).Label("Dual slot").Key("dual-divider")
						ui.Button("After").Key("after-btn")
					})
				}, testkit.WithSize(360, 140))

				first, second := "ContentBtn", "ActionBtn"
				if a == divider.End {
					first, second = "ActionBtn", "ContentBtn"
				}
				if err := h.Focus("Before"); err != nil {
					t.Fatalf("focus Before: %v", err)
				}
				h.Key(0, ui.KeyTab)
				if !h.Focused(first) {
					t.Fatalf("Tab from Before focused wrong control, want %q", first)
				}
				h.Key(0, ui.KeyTab)
				if !h.Focused(second) {
					t.Fatalf("Tab from %q focused wrong control, want %q", first, second)
				}
				h.Key(0, ui.KeyTab)
				if !h.Focused("After") {
					t.Fatalf("Tab from %q did not reach After", second)
				}
				h.Key(ui.Shift, ui.KeyTab)
				if !h.Focused(second) {
					t.Fatalf("Shift+Tab from After focused wrong control, want %q", second)
				}
				h.Key(ui.Shift, ui.KeyTab)
				if !h.Focused(first) {
					t.Fatalf("Shift+Tab from %q focused wrong control, want %q", second, first)
				}
				h.Key(ui.Shift, ui.KeyTab)
				if !h.Focused("Before") {
					t.Fatalf("Shift+Tab from %q did not return to Before", first)
				}
			})
		}
	}
}

func TestDividerInfiniteLengthEmptyDynamicTextAndLocalTheme(t *testing.T) {
	t.Run("infinite length falls back to fill", func(t *testing.T) {
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(180), s.Height(80)).Children(func() {
				divider.Divider(divider.Options{Length: float32(math.Inf(1))}).Label("Inf rule")
			})
		}, testkit.WithSize(200, 100))
		sep := h.MustAccessByRole(ui.RoleSeparator, "Inf rule")
		if math.IsInf(float64(sep.Bounds.W), 0) || sep.Bounds.W <= 0 || sep.Bounds.W > 180.5 {
			t.Fatalf("infinite Length produced invalid width: %+v", sep.Bounds)
		}
	})

	t.Run("empty dynamic text renders plain rule without gap", func(t *testing.T) {
		label := ui.NewSignal("")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(160), s.Height(60), s.Padding(8), s.Gap(12)).Children(func() {
				divider.Divider(divider.Options{Text: label.Get}).Label("Dyn rule")
				divider.Divider(divider.Options{}).Label("Ref rule")
			})
		}, testkit.WithSize(180, 72), testkit.WithMode(theme.AppearanceLight))

		img := h.Image()
		ref := h.MustAccessByRole(ui.RoleSeparator, "Ref rule")
		wantEdge := img.RGBAAt(int(ref.Bounds.X+ref.Bounds.W/2), int(ref.Bounds.Y))
		dyn := h.MustAccessByRole(ui.RoleGroup, "Dyn rule")
		gotEdge := img.RGBAAt(int(dyn.Bounds.X+dyn.Bounds.W/2), int(dyn.Bounds.Y+dyn.Bounds.H/2))
		if gotEdge != wantEdge {
			t.Fatalf("empty dynamic Text left a gap or wrong rule color: got=%v want=%v (bounds=%+v)", gotEdge, wantEdge, dyn.Bounds)
		}

		label.Set("Today")
		h.Frame()
		h.MustAccessByRole(ui.RoleText, "Today")
	})

	t.Run("local ui.Themed overrides rule color", func(t *testing.T) {
		light := theme.Resolve(theme.AppearanceLight, false).Native
		dark := theme.Resolve(theme.AppearanceDark, false).Native
		darkEdge := theme.Resolve(theme.AppearanceDark, false).Border.Subtle
		scoped := ui.NewSignal(light)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(160), s.Height(80), s.Background(s.RGB(0, 0, 0)), s.Gap(8)).Children(func() {
				ui.Themed(scoped).Style(s.Width(160), s.Background(s.RGB(0, 0, 0))).Children(func() {
					divider.Divider(divider.Options{}).Label("Scoped rule")
				})
				divider.Divider(divider.Options{}).Label("Light rule")
				ui.Box().Style(s.Width(160), s.Height(1), s.Background(darkEdge)).Label("Dark ref").Role(ui.RoleSeparator)
			})
		}, testkit.WithSize(180, 96), testkit.WithMode(theme.AppearanceLight))

		scoped.Set(dark)
		h.Frame()
		h.Frame()
		img := h.Image()
		sep := h.MustAccessByRole(ui.RoleSeparator, "Scoped rule")
		lightSep := h.MustAccessByRole(ui.RoleSeparator, "Light rule")
		refSep := h.MustAccessByRole(ui.RoleSeparator, "Dark ref")
		got := img.RGBAAt(int(sep.Bounds.X+sep.Bounds.W/2), int(sep.Bounds.Y))
		lightPx := img.RGBAAt(int(lightSep.Bounds.X+lightSep.Bounds.W/2), int(lightSep.Bounds.Y))
		want := img.RGBAAt(int(refSep.Bounds.X+refSep.Bounds.W/2), int(refSep.Bounds.Y))
		if got != want || got == lightPx {
			t.Fatalf("divider inside dynamic dark ui.Themed painted %v, want dark %v (light=%v)", got, want, lightPx)
		}
	})
}
