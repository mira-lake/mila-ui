package skeleton_test

import (
	"bytes"
	"fmt"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/skeleton"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestGroupNamesFocusAndHostReplacement(t *testing.T) {
	for _, locale := range []string{"zh-Hans", "en"} {
		loaded := false
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Width(280).Children(func() {
				ui.Button(c, "Before")
				if loaded {
					ui.Row(c).FillWidth().Height(84).Role(ui.RoleGroup).Label("Report").Children(func() { ui.Text(c, "Accepted content") })
				} else {
					skeleton.Group(c, "", func() {
						ui.Row(c).FillWidth().Height(84).Gap(12).Children(func() {
							skeleton.Circle(c, 40, skeleton.Style{})
							skeleton.Paragraph(c, skeleton.ParagraphOptions{})
							ui.Box(c).Size(8, 8).Role(ui.RoleImage).Label("Decorative label")
						})
					})
				}
				ui.Button(c, "After")
			})
		}, 300, 250)
		tt.SetLocale(locale)
		name := "正在加载内容"
		if locale == "en" {
			name = "Loading content"
		}
		status, ok := tt.AccessByRole(ui.RoleStatus, name)
		if !ok || status.Focusable || status.Busy || status.Bounds.W != 280 || status.Bounds.H != 84 {
			t.Fatalf("invalid loading semantics or slot: %+v", status)
		}
		if _, ok := tt.Access("Decorative label"); ok {
			t.Fatal("loading status exposed a decorative descendant")
		}
		tt.Key(0, ui.KeyTab)
		if !tt.Focused("Before") {
			t.Fatal("missing first focus stop")
		}
		tt.Key(0, ui.KeyTab)
		if !tt.Focused("After") {
			t.Fatal("placeholder inserted a Tab stop")
		}
		tt.Advance(4 * time.Second)
		if loaded || tt.HasText("Accepted content") {
			t.Fatal("animation completed host work")
		}
		loaded = true
		tt.Frame()
		real, ok := tt.AccessByRole(ui.RoleGroup, "Report")
		if !ok || real.Bounds != status.Bounds || !tt.Focused("After") {
			t.Fatalf("replacement moved slot or focus: %+v -> %+v", status.Bounds, real.Bounds)
		}
		if _, ok := tt.AccessByRole(ui.RoleStatus, name); ok {
			t.Fatal("stale loading status after replacement")
		}
		tt.Advance(time.Second)
		if tt.FramePending() {
			t.Fatal("removed skeleton kept rebuilding")
		}
		loaded = false
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleStatus, name); !ok {
			t.Fatal("remounted loading status disappeared")
		}
	}
}

func TestMotionOnlyPaintsAndReducedMotionFreezes(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, animation := range []skeleton.Animation{skeleton.Pulse, skeleton.Shimmer} {
			t.Run(fmt.Sprintf("dark=%t/animation=%d", dark, animation), func(t *testing.T) {
				style, builds := skeleton.Style{Animation: animation}, 0
				hidden, removed := false, false
				tt := ui.NewTester(func(c *ui.Context) {
					builds++
					c.SetTheme(theme.Theme(dark))
					ui.Column(c).Width(240).Hidden(hidden).Children(func() {
						if !removed {
							skeleton.Group(c, "Loading report", func() {
								skeleton.Block(c, skeleton.BlockOptions{Style: style, Height: 18, Radius: 4})
								skeleton.Paragraph(c, skeleton.ParagraphOptions{Style: style})
							})
						}
					})
				}, 260, 140)
				assertMoving(t, tt, &builds)
				style.ReduceMotion = true
				tt.Frame()
				assertStill(t, tt, &builds)
				style.ReduceMotion = false
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
				assertStill(t, tt, &builds)
				tt.SetPreferences(ui.Preferences{})
				hidden = true
				tt.Frame()
				assertStill(t, tt, &builds)
				hidden = false
				tt.Frame()
				assertMoving(t, tt, &builds)
				removed = true
				tt.Frame()
				assertStill(t, tt, &builds)
				removed = false
				tt.Frame()
				assertMoving(t, tt, &builds)
			})
		}
	}
}

func assertMoving(t *testing.T, tt *ui.Tester, builds *int) {
	t.Helper()
	initial, before := bytes.Clone(tt.Image().Pix), *builds
	changed := false
	for range 5 {
		tt.Advance(100 * time.Millisecond)
		changed = changed || !bytes.Equal(initial, tt.Image().Pix)
	}
	if !changed || *builds != before {
		t.Fatalf("motion must change pixels without rebuilding: builds %d -> %d, changed=%t", before, *builds, changed)
	}
}

func assertStill(t *testing.T, tt *ui.Tester, builds *int) {
	t.Helper()
	initial, before := bytes.Clone(tt.Image().Pix), *builds
	tt.Advance(time.Second)
	changed, pending := !bytes.Equal(initial, tt.Image().Pix), tt.FramePending()
	if changed || *builds != before || pending {
		t.Fatalf("placeholder failed to settle: builds %d -> %d, changed=%t, pending=%t", before, *builds, changed, pending)
	}
}

func TestParagraphGeometryReadingDirectionAndNeutralTheme(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, rtl := range []bool{false, true} {
			for _, width := range []int{140, 320} {
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(dark))
					direction := ui.LeftToRight
					if rtl {
						direction = ui.RightToLeft
					}
					ui.Column(c).Width(float32(width)).Direction(direction).Children(func() {
						skeleton.Group(c, "Text", func() {
							skeleton.Paragraph(c, skeleton.ParagraphOptions{Style: skeleton.Style{Animation: skeleton.Static}, Lines: 3, LineHeight: 14, Gap: 10, LastLineWidth: .5})
						})
					})
				}, width, 100)
				status, ok := tt.AccessByRole(ui.RoleStatus, "Text")
				if !ok || status.Bounds.W != float32(width) || status.Bounds.H != 62 {
					t.Fatalf("paragraph geometry: %+v", status.Bounds)
				}
				img := tt.Image()
				background := img.RGBAAt(width/2, 90)
				if img.RGBAAt(width/2, 7) == background || img.RGBAAt(width/2, 19) != background {
					t.Fatal("text line or gap did not paint in its reserved slot")
				}
				left, right := img.RGBAAt(width/4, 55), img.RGBAAt(width*3/4, 55)
				if rtl {
					left, right = right, left
				}
				if left == background || right != background {
					t.Fatal("short final line ignored reading direction")
				}
				if dark && left.R > 100 || !dark && left.R < 180 {
					t.Fatalf("placeholder is too strong for its theme: %v", left)
				}
			}
		}
	}
}

func TestStaticShapesDefaultsAndOffscreenLifetime(t *testing.T) {
	for _, animation := range []skeleton.Animation{skeleton.Static, 255} {
		builds := 0
		tt := ui.NewTester(func(c *ui.Context) {
			builds++
			ui.Column(c).Width(160).Gap(4).Children(func() {
				skeleton.Circle(c, 0, skeleton.Style{Animation: animation})
				skeleton.Block(c, skeleton.BlockOptions{Style: skeleton.Style{Animation: animation}, Radius: 1000})
			})
		}, 180, 140)
		assertStill(t, tt, &builds)
		img := tt.Image()
		if img.RGBAAt(20, 20) == (color.RGBA{}) || img.RGBAAt(0, 0) == img.RGBAAt(20, 20) {
			t.Fatal("circle lost rounded geometry")
		}
	}
	builds, paints := 0, 0
	offscreen := true
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ui.Column(c).Width(200).Children(func() {
			if offscreen {
				ui.Box(c).Height(300).Shrink(0)
			}
			skeleton.Block(c, skeleton.BlockOptions{Height: 30}).Shrink(0).DrawOver(func(*ui.Painter, ui.Rect) { paints++ })
		})
	}, 220, 100)
	assertStill(t, tt, &builds)
	if paints != 0 {
		t.Fatal("offscreen skeleton was painted")
	}
	offscreen = false
	tt.Frame()
	assertMoving(t, tt, &builds)
	// Invalid dimensions fall back before reaching native layout or paint.
	ui.NewTester(func(c *ui.Context) {
		skeleton.Group(c, "Invalid dimensions", func() {
			skeleton.Block(c, skeleton.BlockOptions{Width: float32(math.Inf(1)), Height: float32(math.NaN()), Radius: float32(math.Inf(1)), Style: skeleton.Style{Animation: skeleton.Static}})
			skeleton.Paragraph(c, skeleton.ParagraphOptions{Lines: -1, LastLineWidth: float32(math.NaN()), Style: skeleton.Style{Animation: skeleton.Static}})
		})
	}, 220, 200)
}

func TestZeroWidthPlaceholdersStayIdle(t *testing.T) {
	for _, animation := range []skeleton.Animation{skeleton.Pulse, skeleton.Shimmer} {
		builds := 0
		tt := ui.NewTester(func(c *ui.Context) {
			builds++
			ui.Column(c).Width(0).MinWidth(0).Children(func() {
				skeleton.Group(c, "Collapsed content", func() {
					style := skeleton.Style{Animation: animation}
					skeleton.Block(c, skeleton.BlockOptions{Style: style})
					skeleton.Paragraph(c, skeleton.ParagraphOptions{Style: style, Lines: 64})
				})
			})
		}, 220, 1700)
		status, ok := tt.AccessByRole(ui.RoleStatus, "Collapsed content")
		if !ok || status.Bounds.W != 0 {
			t.Fatalf("fixture did not collapse placeholder width: %+v", status.Bounds)
		}
		assertStill(t, tt, &builds)
	}
}

func TestParagraphPaintStaysWithinResolvedHeight(t *testing.T) {
	for _, height := range []float32{0, 28} {
		t.Run(fmt.Sprint(height), func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Width(160).Children(func() {
					skeleton.Paragraph(c, skeleton.ParagraphOptions{
						Style: skeleton.Style{Animation: skeleton.Static},
					}).Height(height)
					ui.Box(c).Height(62)
				})
			}, 160, 100)
			pixels := tt.Image()
			background := pixels.RGBAAt(80, 99)
			if height > 0 && (pixels.RGBAAt(80, 7) == background || pixels.RGBAAt(80, 26) == background) {
				t.Fatal("visible lines did not fill their reserved slots")
			}
			for y := int(height); y < 100; y++ {
				if pixels.RGBAAt(80, y) != background {
					t.Fatalf("paragraph painted below height %v at y=%d", height, y)
				}
			}
		})
	}
}

func TestParagraphDefaultsWhenCombinedDimensionsOverflow(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		skeleton.Group(c, "Loading report", func() {
			skeleton.Paragraph(c, skeleton.ParagraphOptions{
				Style: skeleton.Style{Animation: skeleton.Static},
				Lines: 4, LineHeight: math.MaxFloat32, Gap: math.MaxFloat32,
			})
		})
	}, 160, 100)
	status, ok := tt.AccessByRole(ui.RoleStatus, "Loading report")
	if !ok || status.Bounds.H != 86 {
		t.Fatalf("overflowed paragraph did not reserve four default-sized lines: %+v", status.Bounds)
	}
	pixels := tt.Image()
	if pixels.RGBAAt(80, 79) == pixels.RGBAAt(80, 99) {
		t.Fatal("last default-sized line did not paint")
	}
}

func TestMotionStopsWhenNoPlaceholderPixelsCanShow(t *testing.T) {
	for _, fixture := range []struct {
		name string
		draw func(*ui.Context)
		y    float32
	}{
		{"block just outside clip", func(c *ui.Context) { skeleton.Block(c, skeleton.BlockOptions{}) }, 101},
		{"paragraph just outside clip", func(c *ui.Context) { skeleton.Paragraph(c, skeleton.ParagraphOptions{}) }, 101},
		// A 7-DIP scroll clip spans only the gap after the first line.
		{"only a paragraph gap in clip", func(c *ui.Context) { skeleton.Paragraph(c, skeleton.ParagraphOptions{}) }, -15},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			builds := 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				height := float32(100)
				if fixture.y < 0 {
					height = 7
				}
				ui.Column(c).Width(160).Height(height).Clip().Children(func() {
					ui.Column(c).Translate(0, fixture.y).Shrink(0).Children(func() { fixture.draw(c) })
				})
			}, 160, 120)
			assertStill(t, tt, &builds)
		})
	}
}

func TestShimmerSharesClockAndFollowsReadingDirection(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Row(c).Children(func() {
			for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
				ui.Column(c).Width(120).Direction(direction).Children(func() {
					style := skeleton.Style{Animation: skeleton.Shimmer}
					skeleton.Block(c, skeleton.BlockOptions{Style: style, Height: 20})
					skeleton.Paragraph(c, skeleton.ParagraphOptions{Style: style, Lines: 1, LineHeight: 20, LastLineWidth: 1})
				})
			}
		})
	}, 240, 50)
	const cycleMillis = 1600
	at := func(phaseMillis int64) {
		delta := (cycleMillis + phaseMillis - tt.Now().UnixMilli()%cycleMillis) % cycleMillis
		tt.Advance(time.Duration(delta) * time.Millisecond)
		tt.Frame()
	}
	check := func(peaks, opposite [2]int) {
		t.Helper()
		img := tt.Image()
		for i, x := range peaks {
			peak := img.RGBAAt(x, 10)
			if peak.R <= img.RGBAAt(opposite[i], 10).R || peak != img.RGBAAt(x, 30) {
				t.Fatalf("block and paragraph did not share the sweep toward x=%d", x)
			}
		}
	}
	early, late := [2]int{30, 210}, [2]int{90, 150}
	at(550)
	check(early, late)
	at(1050)
	check(late, early)
	at(550)
	check(early, late)
}

func TestSkeletonSemanticPaintAcrossAppearances(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/high-contrast=%t", mode, hc), func(t *testing.T) {
				appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: hc})
				tok := appearance.Tokens()
				for _, background := range []ui.Color{tok.Surface.Canvas, tok.Surface.Base, tok.Surface.Inset} {
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(appearance.Theme)
						ui.Column(c).Fill().Padding(8).Background(background).Children(func() {
							skeleton.Block(c, skeleton.BlockOptions{Height: 16, Style: skeleton.Style{Animation: skeleton.Pulse}})
						})
					}, 96, 40)
					base, shine := tok.Border.Hairline, tok.Border.Subtle
					switch mode {
					case theme.AppearanceLight:
						base, shine = shine, base
					case theme.AppearanceBlack:
						if !hc {
							base = tok.Surface.Canvas.Mix(tok.Text.Primary, .13)
							shine = tok.Surface.Canvas.Mix(tok.Text.Primary, .195)
						}
					}
					check := func(phase int64, tone ui.Color) {
						t.Helper()
						const cycleMillis = 1600
						delta := (cycleMillis + phase - tt.Now().UnixMilli()%cycleMillis) % cycleMillis
						tt.Advance(time.Duration(delta) * time.Millisecond)
						tt.Frame()
						paint := theme.Composite(tone, background)
						got := tt.Image().RGBAAt(48, 16)
						// Software compositing can round each channel one step differently.
						diff := max(math.Abs(float64(got.R)-float64(paint.R)),
							math.Abs(float64(got.G)-float64(paint.G)), math.Abs(float64(got.B)-float64(paint.B)))
						if diff > 1 || got == tt.Image().RGBAAt(48, 32) {
							t.Errorf("phase %d on %v: placeholder paint = %v, want visible %v", phase, background, got, paint)
						}
					}
					check(0, base)
					check(800, shine)
				}
			})
		}
	}
}
