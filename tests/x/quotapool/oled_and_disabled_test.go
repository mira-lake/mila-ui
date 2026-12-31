package quotapool_test

import (
	"bytes"
	"fmt"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/quotapool"
)

func TestDetailCardOLEDFrameAndFloatingSurface(t *testing.T) {
	pool := samplePools()[0]
	for _, hc := range []bool{false, true} {
		t.Run(fmt.Sprintf("oled/hc=%t", hc), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: hc})
			tok := app.Tokens()
			edge := tok.Border.Floating
			host := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Tokens().Surface.Base

			var element ui.Element
			tt := testkit.New(t, func() {
				ui.Current().SetTheme(app.Theme)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(host), s.Padding(24)).Children(func() {
					element = quotapool.DetailCard(staticPool(pool), quotapool.DetailCardOptions{
						Width: 316,
					})
				})
			}, testkit.WithSize(420, 420), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
			tt.Frame()
			img := tt.Image()

			bounds := element.Bounds()
			midX := int(bounds.X + bounds.W/2)
			topY := int(bounds.Y)
			gotMid := img.RGBAAt(midX, topY)
			wantEdge := color.RGBA{R: edge.R, G: edge.G, B: edge.B, A: edge.A}
			if gotMid != wantEdge {
				t.Fatalf("OLED DetailCard top mid-edge at (%d,%d) = %v, want %v", midX, topY, gotMid, wantEdge)
			}

			// Near-corner edge shares the same uniform OLED hairline without bright brackets.
			cornerX := int(bounds.X) + 13
			gotCorner := img.RGBAAt(cornerX, topY)
			if gotCorner != wantEdge {
				t.Fatalf("OLED DetailCard near-corner edge at (%d,%d) = %v, want %v", cornerX, topY, gotCorner, wantEdge)
			}

			// Interior padding pixel near bottom-right should be pure OLED black.
			faceX, faceY := int(bounds.X+bounds.W)-8, int(bounds.Y+bounds.H)-8
			if gotFace := img.RGBAAt(faceX, faceY); gotFace != (color.RGBA{A: 255}) {
				t.Fatalf("OLED DetailCard face at (%d,%d) = %v, want opaque #000000", faceX, faceY, gotFace)
			}

			// No drop shadow outside card bounds in OLED Pure Black.
			outsideY := int(bounds.Y+bounds.H) + 3
			wantHost := color.RGBA{R: host.R, G: host.G, B: host.B, A: host.A}
			if gotOutside := img.RGBAAt(midX, outsideY); gotOutside != wantHost {
				t.Fatalf("OLED DetailCard painted shadow outside bounds at (%d,%d): got %v, want %v", midX, outsideY, gotOutside, wantHost)
			}
		})
	}
}

func TestQuotaPoolDisabledSettlesIndicatorAndDetailCard(t *testing.T) {
	for _, viaAncestor := range []bool{false, true} {
		mode := "pool-disabled"
		if viaAncestor {
			mode = "ancestor-disabled"
		}

		t.Run("DetailCard/"+mode, func(t *testing.T) {
			pool := samplePools()[0]
			pool.Refreshing = true
			disabled := ui.NewSignal(false)
			reading := ui.NewSignalFunc(pool, nil)
			refreshes := 0
			tt := testkit.New(t, func() {
				read := func() quotapool.Pool {
					p := reading.Get()
					if !viaAncestor {
						p.Disabled = disabled.Get()
					}
					return p
				}
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Disabled(func() bool { return viaAncestor && disabled.Get() }).Children(func() {
					quotapool.DetailCard(read, quotapool.DetailCardOptions{
						OnRefresh: func() { refreshes++ },
					})
				})
			}, testkit.WithSize(400, 420), testkit.WithoutTheme())
			tt.SetLocale("en")
			tt.Frame()
			if !pending(tt) {
				t.Fatal("expected refreshing DetailCard to animate while enabled")
			}

			disabled.Set(true)
			tt.SettleFrames(2)
			if pending(tt) {
				t.Fatalf("DetailCard (%s) kept scheduling frames while disabled", mode)
			}
			if !tt.HasText("Ultra") || !tt.HasText("Refreshing…") {
				t.Fatalf("disabled refreshing DetailCard lost refreshing status text: %v", tt.Texts())
			}
			snap := bytes.Clone(tt.Image().Pix)
			tt.Advance(250 * time.Millisecond)
			if pending(tt) || !bytes.Equal(snap, tt.Image().Pix) {
				t.Fatalf("DetailCard (%s) continued painting while disabled", mode)
			}
			_ = tt.Click("Refresh quota")
			if refreshes != 0 {
				t.Fatalf("disabled DetailCard refresh button fired OnRefresh (%d)", refreshes)
			}
		})

		t.Run("Indicator/"+mode, func(t *testing.T) {
			pool := quotapool.Pool{
				ID:           "aurora",
				Label:        "Aurora",
				Icon:         icons.Sun(),
				Primary:      74,
				HasSecondary: true,
				Secondary:    62,
			}
			disabled := ui.NewSignal(false)
			reading := ui.NewSignalFunc(pool, nil)
			tt := testkit.New(t, func() {
				read := func() quotapool.Pool {
					p := reading.Get()
					if !viaAncestor {
						p.Disabled = disabled.Get()
					}
					return p
				}
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Disabled(func() bool { return viaAncestor && disabled.Get() }).Children(func() {
					quotapool.Indicator(read, quotapool.IndicatorOptions{
						Variant:     quotapool.VariantCornerBadge,
						Size:        44,
						Interactive: true,
					})
				})
			}, testkit.WithSize(140, 140), testkit.WithoutTheme())
			tt.Advance(time.Second)

			// Trigger level + ripple animation.
			pool.Primary = 28
			reading.Set(pool)
			tt.Frame()
			if !pending(tt) {
				t.Fatal("expected Indicator to animate after telemetry change")
			}

			disabled.Set(true)
			tt.SettleFrames(2)
			if pending(tt) {
				t.Fatalf("Indicator (%s) kept scheduling frames while disabled", mode)
			}
			snap := bytes.Clone(tt.Image().Pix)
			tt.Advance(250 * time.Millisecond)
			if pending(tt) || !bytes.Equal(snap, tt.Image().Pix) {
				t.Fatalf("Indicator (%s) continued painting while disabled", mode)
			}

			// Further telemetry updates while disabled also snap without scheduling frames.
			pool.Primary = 52
			reading.Set(pool)
			tt.Frame()
			if pending(tt) {
				t.Fatalf("Indicator (%s) started animating on update while disabled", mode)
			}
		})
	}
}

func TestQuotaPoolDisabledContract(t *testing.T) {
	t.Run("Indicator/non-interactive", func(t *testing.T) {
		level := ui.NewSignal(72.0)
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return quotapool.Indicator(func() quotapool.Pool {
					return quotapool.Pool{ID: "aurora", Label: "Aurora", Primary: level.Get()}
				}, quotapool.IndicatorOptions{
					Variant: quotapool.VariantCornerBadge,
					Size:    36,
					Label:   prop.Str("Aurora"),
				})
			},
			ChurnInternal: func(*testkit.Harness) {
				level.Set(44)
			},
		})
	})

	t.Run("Indicator/interactive", func(t *testing.T) {
		level := ui.NewSignal(68.0)
		clicks := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return quotapool.Indicator(func() quotapool.Pool {
					return quotapool.Pool{ID: "beacon", Label: "Beacon", Primary: level.Get()}
				}, quotapool.IndicatorOptions{
					Variant:     quotapool.VariantSubmergedLogo,
					Size:        36,
					Interactive: true,
					Label:       prop.Str("Beacon"),
					OnClick:     func() { clicks++ },
				})
			},
			ChurnInternal: func(*testkit.Harness) {
				level.Set(35)
			},
			Trigger: func(h *testkit.Harness) {
				if btn, ok := h.AccessByRole(ui.RoleButton, "Beacon"); ok {
					h.ClickAt(btn.Bounds.Center())
				}
			},
			Fires: func() int { return clicks },
		})
	})

	t.Run("DetailCard", func(t *testing.T) {
		refreshing := ui.NewSignal(false)
		refreshes := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return quotapool.DetailCard(func() quotapool.Pool {
					return quotapool.Pool{
						ID:         "aurora",
						Label:      "Aurora",
						Primary:    74,
						Refreshing: refreshing.Get(),
					}
				}, quotapool.DetailCardOptions{
					Width:     280,
					OnRefresh: func() { refreshes++ },
				})
			},
			ChurnInternal: func(*testkit.Harness) {
				refreshing.Set(true)
				refreshing.Set(false)
			},
			Trigger: func(h *testkit.Harness) {
				if btn, ok := h.AccessByRole(ui.RoleButton, ""); ok {
					h.ClickAt(btn.Bounds.Center())
				}
			},
			Fires: func() int { return refreshes },
		})
	})

	t.Run("Rail", func(t *testing.T) {
		level := ui.NewSignal(74.0)
		refreshes := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return quotapool.Rail(nil, func() []quotapool.Pool {
					return []quotapool.Pool{
						{ID: "aurora", Label: "Aurora", Primary: level.Get()},
						{ID: "beacon", Label: "Beacon", Primary: 42},
					}
				}, quotapool.RailOptions{
					OnRefresh: func(quotapool.Pool) { refreshes++ },
				})
			},
			ChurnInternal: func(*testkit.Harness) {
				level.Set(28)
			},
			Trigger: func(h *testkit.Harness) {
				if btn, ok := h.AccessByRole(ui.RoleButton, "Aurora"); ok {
					h.ClickAt(btn.Bounds.Center())
				}
			},
			Fires: func() int { return refreshes },
		})
	})
}

func TestSymbolicPoolColorsOnThemeChange(t *testing.T) {
	light := *theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Theme
	dark := *theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Theme
	black := *theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Theme
	light.Accent = s.RGB(224, 44, 44)
	dark.Accent = s.RGB(35, 215, 48)
	black.Accent = s.RGB(43, 100, 231)
	native := ui.NewSignal(&light)
	p := quotapool.Pool{Label: "Reserve", Primary: 80, Color: s.Palette.Accent, HasSecondary: true, Secondary: 75, SecondaryColor: s.Palette.Accent}
	var symbolic, literal ui.Element
	tt := testkit.New(t, func() {
		ui.Themed(native).Children(func() {
			ui.Row().Style(s.Gap(12)).Children(func() {
				symbolic = quotapool.Indicator(staticPool(p), quotapool.IndicatorOptions{})
				literal = quotapool.Indicator(func() quotapool.Pool {
					next := p
					next.Color = native.Get().Accent
					next.SecondaryColor = next.Color
					return next
				}, quotapool.IndicatorOptions{})
			})
			quotapool.DetailCard(staticPool(p), quotapool.DetailCardOptions{DisplayMode: staticDisplayMode(quotapool.DisplayRemaining)})
		})
	}, testkit.WithSize(380, 350), testkit.WithReduceMotion(true))
	for _, next := range []*ui.Theme{&light, &dark, &black, &light} {
		previous := native.Peek()
		native.Set(next)
		// The capacity bars use WithReducedMotion, which forwards a raw
		// ui.Themed palette on the second frame. The indicators read it directly.
		for frame, barTheme := range []*ui.Theme{previous, next} {
			tt.Frame()
			a, b := motionPixels(tt, symbolic.Bounds()), motionPixels(tt, literal.Bounds())
			// Antialiasing rounds slightly differently at the two positions.
			if len(a) == 0 || len(a) != len(b) {
				t.Fatal("indicator bounds differ")
			}
			for i, v := range a {
				if diff := absByte(v, b[i]); diff > 4 {
					t.Fatalf("symbolic indicator diverged from literal accent %v at byte %d on frame %d, diff=%d", next.Accent, i, frame+1, diff)
				}
			}
			var found bool
			for _, node := range tt.AccessAll() {
				if node.Role != ui.RoleMeter || node.Bounds.W < 100 {
					continue
				}
				found = true
				b := node.Bounds
				pixel := tt.Image().RGBAAt(int(b.X+b.W/4), int(b.Y+b.H/2))
				if delta := absByte(pixel.R, barTheme.Accent.R) + absByte(pixel.G, barTheme.Accent.G) + absByte(pixel.B, barTheme.Accent.B); delta > 20 {
					t.Fatalf("capacity color %v, want %v on frame %d", pixel, barTheme.Accent, frame+1)
				}
			}
			if !found {
				t.Fatal("missing capacity bars")
			}
		}
	}
}

func absByte(x, y uint8) int { return int(max(x, y) - min(x, y)) }

func TestHighContrastQuotaLength(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: true})
		for _, remaining := range []float64{39, 18, 8} {
			h := testkit.New(t, func() {
				ui.Current().SetTheme(app.Theme)
				quotapool.DetailCard(staticPool(quotapool.Pool{Label: "Plan", Groups: []quotapool.Group{{
					Windows: []quotapool.Window{{Label: "Week", Remaining: remaining}},
				}}}), quotapool.DetailCardOptions{})
			}, testkit.WithoutTheme(), testkit.WithReduceMotion(true))
			bar := h.MustAccessByRole(ui.RoleMeter, "").Bounds
			img := h.Image()
			sample := func(fraction float32, y float32) s.Color {
				c := img.RGBAAt(int(bar.X+bar.W*fraction), int(y))
				return s.Color{R: c.R, G: c.G, B: c.B, A: c.A}
			}
			fill, track := sample(.04, bar.Center().Y), sample(.96, bar.Center().Y)
			card := sample(.5, bar.Y+bar.H+1)
			used, empty := theme.ContrastRatio(fill, card), theme.ContrastRatio(track, card)
			if used < theme.ContrastNonText || used <= empty || empty < 1.2 || theme.ContrastRatio(fill, track) < theme.ContrastNonText {
				t.Errorf("%v remaining %.0f: fill %v (%.2f), empty %v (%.2f), card %v, fill/track %.2f", mode, remaining, fill, used, track, empty, card, theme.ContrastRatio(fill, track))
			}
		}
	}
}
