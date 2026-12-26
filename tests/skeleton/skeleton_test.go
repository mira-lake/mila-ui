package skeleton_test

import (
	"bytes"
	"fmt"
	"image/color"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/skeleton"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func skeletonScheduled(h *testkit.Harness) bool {
	return h.Animating() || h.FrameRequested() || h.Timers() > 0
}

func assertMoving(t *testing.T, h *testkit.Harness) {
	t.Helper()
	initial := bytes.Clone(h.Image().Pix)
	changed := false
	h.AssertBudget("skeleton motion paint-only", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero, Arranged: testkit.Zero}, func() {
		for range 5 {
			h.Advance(100 * time.Millisecond)
			changed = changed || !bytes.Equal(initial, h.Image().Pix)
		}
	})
	if !changed {
		t.Fatal("motion must change pixels without rebuilding or laying out")
	}
}

func assertStill(t *testing.T, h *testkit.Harness) {
	t.Helper()
	if skeletonScheduled(h) {
		t.Fatalf("expected immediate stop: timers=%d animating=%t requested=%t", h.Timers(), h.Animating(), h.FrameRequested())
	}
	initial := bytes.Clone(h.Image().Pix)
	h.AssertBudget("skeleton idle", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero, Arranged: testkit.Zero}, func() {
		h.Advance(time.Second)
	})
	if changed := !bytes.Equal(initial, h.Image().Pix); changed || skeletonScheduled(h) {
		t.Fatalf("placeholder failed to settle: changed=%t, scheduled=%t", changed, skeletonScheduled(h))
	}
}

func TestGroupNamesFocusAndHostReplacement(t *testing.T) {
	for _, locale := range []string{"zh-Hans", "en"} {
		t.Run(locale, func(t *testing.T) {
			loaded := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(280)).Children(func() {
					ui.Button("Before")
					ui.Show(loaded, func() {
						ui.Row().Style(s.Width(s.Fill), s.Height(84)).Role(ui.RoleGroup).Label("Report").Children(func() {
							ui.Text("Accepted content")
						})
					}, func() {
						skeleton.Group("", func() {
							ui.Row().Style(s.Width(s.Fill), s.Height(84), s.Gap(12), s.Align(s.Start)).Children(func() {
								skeleton.Circle(40, skeleton.Style{})
								skeleton.Paragraph(skeleton.ParagraphOptions{})
								ui.Box().Style(s.Width(8), s.Height(8)).Role(ui.RoleImage).Label("Decorative label")
							})
						})
					})
					ui.Button("After")
				})
			}, testkit.WithSize(300, 250))

			h.SetLocale(locale)
			name := "正在加载内容"
			if locale == "en" {
				name = "Loading content"
			}
			status := h.MustAccessByRole(ui.RoleStatus, name)
			if status.Focusable || status.Busy || status.Bounds.W != 280 || status.Bounds.H != 84 {
				t.Fatalf("invalid loading semantics or slot: %+v", status)
			}
			if _, ok := h.AccessNamed("Decorative label"); ok {
				t.Fatal("loading status exposed a decorative descendant")
			}
			h.Key(0, ui.KeyTab)
			if !h.Focused("Before") {
				t.Fatal("missing first focus stop")
			}
			h.Key(0, ui.KeyTab)
			if !h.Focused("After") {
				t.Fatal("placeholder inserted a Tab stop")
			}
			h.Advance(4 * time.Second)
			if loaded.Peek() || h.HasText("Accepted content") {
				t.Fatal("animation completed host work")
			}
			loaded.Set(true)
			h.Frame()
			real := h.MustAccessByRole(ui.RoleGroup, "Report")
			if real.Bounds != status.Bounds || !h.Focused("After") {
				t.Fatalf("replacement moved slot or focus: %+v -> %+v", status.Bounds, real.Bounds)
			}
			if _, ok := h.AccessByRole(ui.RoleStatus, name); ok {
				t.Fatal("stale loading status after replacement")
			}
			if skeletonScheduled(h) {
				t.Fatalf("expected immediate stop: timers=%d animating=%t requested=%t", h.Timers(), h.Animating(), h.FrameRequested())
			}
			h.Advance(time.Second)
			if skeletonScheduled(h) {
				t.Fatal("removed skeleton kept scheduling frames")
			}
			loaded.Set(false)
			h.Frame()
			h.MustAccessByRole(ui.RoleStatus, name)
		})
	}
}

func TestGroupTypedNilAndReactiveLabel(t *testing.T) {
	var nilSig *ui.Signal[string]
	labelSig := ui.NewSignal("Fetching")

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(200)).Children(func() {
			skeleton.Group(nilSig, func() {
				skeleton.Block(skeleton.BlockOptions{Height: 16, Style: skeleton.Style{Animation: skeleton.Static}})
			})
			skeleton.Group(labelSig, func() {
				skeleton.Block(skeleton.BlockOptions{Height: 16, Style: skeleton.Style{Animation: skeleton.Static}})
			})
		})
	}, testkit.WithSize(220, 120))
	h.SetLocale("en")

	h.MustAccessByRole(ui.RoleStatus, "Loading content")
	h.MustAccessByRole(ui.RoleStatus, "Fetching")
	labelSig.Set("Syncing")
	h.Frame()
	h.MustAccessByRole(ui.RoleStatus, "Syncing")
	labelSig.Set("")
	h.Frame()
	// Empty reactive label falls back to localized default.
	if _, ok := h.AccessByRole(ui.RoleStatus, "Syncing"); ok {
		t.Fatal("cleared reactive label did not update")
	}
}

func TestMotionOnlyPaintsAndReducedMotionFreezes(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		for _, animation := range []skeleton.Animation{skeleton.Pulse, skeleton.Shimmer} {
			t.Run(fmt.Sprintf("%s/animation=%d", mode, animation), func(t *testing.T) {
				reduceLocal := ui.NewSignal(false)
				hidden := ui.NewSignal(false)
				mounted := ui.NewSignal(true)
				st := skeleton.Style{Animation: animation}

				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(240)).Hidden(hidden).Children(func() {
						ui.Show(mounted, func() {
							theme.WithReducedMotion(reduceLocal, func() {
								skeleton.Group("Loading report", func() {
									skeleton.Block(skeleton.BlockOptions{Style: st, Height: 18, Radius: 4})
									skeleton.Paragraph(skeleton.ParagraphOptions{Style: st})
								})
							})
						})
					})
				}, testkit.WithSize(260, 140), testkit.WithMode(mode))

				assertMoving(t, h)
				reduceLocal.Set(true)
				h.Frame()
				assertStill(t, h)
				reduceLocal.Set(false)
				h.Frame()
				assertMoving(t, h)
				h.SetReduceMotion(true)
				h.Frame()
				assertStill(t, h)
				h.SetReduceMotion(false)
				h.Frame()
				assertMoving(t, h)
				hidden.Set(true)
				h.Frame()
				assertStill(t, h)
				hidden.Set(false)
				h.Frame()
				assertMoving(t, h)
				mounted.Set(false)
				h.Frame()
				assertStill(t, h)
				mounted.Set(true)
				h.Frame()
				assertMoving(t, h)
			})
		}
	}
}

func TestParagraphGeometryReadingDirectionAndNeutralTheme(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		for _, rtl := range []bool{false, true} {
			for _, width := range []int{140, 320} {
				t.Run(fmt.Sprintf("%s/rtl=%t/w=%d", mode, rtl, width), func(t *testing.T) {
					direction := ui.LeftToRight
					if rtl {
						direction = ui.RightToLeft
					}
					h := testkit.New(t, func() {
						ui.Column().Direction(direction).Style(s.Width(float32(width))).Children(func() {
							skeleton.Group("Text", func() {
								skeleton.Paragraph(skeleton.ParagraphOptions{
									Style:         skeleton.Style{Animation: skeleton.Static},
									Lines:         3,
									LineHeight:    14,
									Gap:           10,
									LastLineWidth: .5,
								})
							})
						})
					}, testkit.WithSize(float32(width), 100), testkit.WithMode(mode))

					status := h.MustAccessByRole(ui.RoleStatus, "Text")
					if status.Bounds.W != float32(width) || status.Bounds.H != 62 {
						t.Fatalf("paragraph geometry: %+v", status.Bounds)
					}
					img := h.Image()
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
					if mode == theme.AppearanceDark && left.R > 100 || mode == theme.AppearanceLight && left.R < 180 {
						t.Fatalf("placeholder is too strong for its theme: %v", left)
					}
				})
			}
		}
	}
}

func TestParagraphSubtreeDirectionOverridesAndLiveToggle(t *testing.T) {
	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(280), s.Height(80), s.Align(s.Start)).Children(func() {
			ui.Column().Style(s.Width(140)).Children(func() {
				skeleton.Paragraph(skeleton.ParagraphOptions{
					Style:         skeleton.Style{Animation: skeleton.Static},
					Lines:         2,
					LineHeight:    14,
					Gap:           10,
					LastLineWidth: .5,
				})
			})
			ui.Column().Direction(ui.LeftToRight).Style(s.Width(140)).Children(func() {
				skeleton.Paragraph(skeleton.ParagraphOptions{
					Style:         skeleton.Style{Animation: skeleton.Static},
					Lines:         2,
					LineHeight:    14,
					Gap:           10,
					LastLineWidth: .5,
				})
			})
		})
	}, testkit.WithSize(280, 80))

	// Flip window direction to RTL: inherited paragraph flips to RTL while
	// explicit LTR subtree stays LTR (note: in RTL, Row puts child 0 on right!).
	h.SetDirection(ui.RightToLeft)
	img := h.Image()
	bg := img.RGBAAt(140, 70)
	// Explicit LTR subtree is now at X in [0..140]; short 2nd line is on left half.
	if img.RGBAAt(35, 31) == bg || img.RGBAAt(105, 31) != bg {
		t.Fatalf("explicit LTR subtree did not keep LTR short line: left=%v right=%v bg=%v", img.RGBAAt(35, 31), img.RGBAAt(105, 31), bg)
	}
	// Inherited subtree is at X in [140..280]; short 2nd line flipped to right half.
	if img.RGBAAt(245, 31) == bg || img.RGBAAt(175, 31) != bg {
		t.Fatalf("inherited subtree did not follow window RTL: left=%v right=%v bg=%v", img.RGBAAt(175, 31), img.RGBAAt(245, 31), bg)
	}
}

func TestStaticShapesDefaultsAndOffscreenLifetime(t *testing.T) {
	for _, animation := range []skeleton.Animation{skeleton.Static, 255} {
		t.Run(fmt.Sprintf("anim=%d", animation), func(t *testing.T) {
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(160), s.Gap(4)).Children(func() {
					skeleton.Circle(0, skeleton.Style{Animation: animation})
					skeleton.Block(skeleton.BlockOptions{Style: skeleton.Style{Animation: animation}, Radius: 1000})
				})
			}, testkit.WithSize(180, 140))

			assertStill(t, h)
			img := h.Image()
			if img.RGBAAt(20, 20) == (color.RGBA{}) || img.RGBAAt(0, 0) == img.RGBAAt(20, 20) {
				t.Fatal("circle lost rounded geometry")
			}
		})
	}

	paints := 0
	offscreen := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(200), s.Height(100), s.Overflow(s.Clip)).Children(func() {
			ui.Show(offscreen, func() {
				ui.Box().Style(s.Height(300), s.NoShrink(true))
			})
			skeleton.Block(skeleton.BlockOptions{Height: 30}).Style(s.NoShrink(true)).DrawOver(func(*ui.Painter, ui.Rect) {
				paints++
			})
		})
	}, testkit.WithSize(220, 100))

	assertStill(t, h)
	if paints != 0 {
		t.Fatal("offscreen skeleton was painted")
	}
	offscreen.Set(false)
	h.Frame()
	assertMoving(t, h)

	// Invalid dimensions fall back before reaching native layout or paint.
	testkit.New(t, func() {
		skeleton.Group("Invalid dimensions", func() {
			skeleton.Block(skeleton.BlockOptions{
				Width:  float32(math.Inf(1)),
				Height: float32(math.NaN()),
				Radius: float32(math.Inf(1)),
				Style:  skeleton.Style{Animation: skeleton.Static},
			})
			skeleton.Paragraph(skeleton.ParagraphOptions{
				Lines:         -1,
				LastLineWidth: float32(math.NaN()),
				Style:         skeleton.Style{Animation: skeleton.Static},
			})
		})
	}, testkit.WithSize(220, 200))
}

func TestZeroWidthPlaceholdersStayIdle(t *testing.T) {
	for _, animation := range []skeleton.Animation{skeleton.Pulse, skeleton.Shimmer} {
		t.Run(fmt.Sprintf("anim=%d", animation), func(t *testing.T) {
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(0), s.MinWidth(0)).Children(func() {
					skeleton.Group("Collapsed content", func() {
						st := skeleton.Style{Animation: animation}
						skeleton.Block(skeleton.BlockOptions{Style: st})
						skeleton.Paragraph(skeleton.ParagraphOptions{Style: st, Lines: 64})
					})
				})
			}, testkit.WithSize(220, 1700))

			status := h.MustAccessByRole(ui.RoleStatus, "Collapsed content")
			if status.Bounds.W != 0 {
				t.Fatalf("fixture did not collapse placeholder width: %+v", status.Bounds)
			}
			assertStill(t, h)
		})
	}
}

func TestParagraphPaintStaysWithinResolvedHeight(t *testing.T) {
	for _, height := range []float32{0, 28} {
		t.Run(fmt.Sprint(height), func(t *testing.T) {
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(160)).Children(func() {
					skeleton.Paragraph(skeleton.ParagraphOptions{
						Style: skeleton.Style{Animation: skeleton.Static},
					}).Style(s.Height(height))
					ui.Box().Style(s.Height(62))
				})
			}, testkit.WithSize(160, 100))

			pixels := h.Image()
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
	h := testkit.New(t, func() {
		skeleton.Group("Loading report", func() {
			skeleton.Paragraph(skeleton.ParagraphOptions{
				Style:      skeleton.Style{Animation: skeleton.Static},
				Lines:      4,
				LineHeight: math.MaxFloat32,
				Gap:        math.MaxFloat32,
			})
		})
	}, testkit.WithSize(160, 100))

	status := h.MustAccessByRole(ui.RoleStatus, "Loading report")
	if status.Bounds.H != 86 {
		t.Fatalf("overflowed paragraph did not reserve four default-sized lines: %+v", status.Bounds)
	}
	pixels := h.Image()
	if pixels.RGBAAt(80, 79) == pixels.RGBAAt(80, 99) {
		t.Fatal("last default-sized line did not paint")
	}
}

func TestMotionStopsWhenNoPlaceholderPixelsCanShow(t *testing.T) {
	for _, fixture := range []struct {
		name string
		draw func()
		y    float32
	}{
		{"block just outside clip", func() { skeleton.Block(skeleton.BlockOptions{}) }, 101},
		{"paragraph just outside clip", func() { skeleton.Paragraph(skeleton.ParagraphOptions{}) }, 101},
		// A 7-DIP scroll clip spans only the gap after the first line.
		{"only a paragraph gap in clip", func() { skeleton.Paragraph(skeleton.ParagraphOptions{}) }, -15},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			height := float32(100)
			if fixture.y < 0 {
				height = 7
			}
			y := ui.NewSignal(float32(0))
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(160), s.Height(height), s.Overflow(s.Clip)).Children(func() {
					ui.Column().Style(s.Y(y), s.NoShrink(true)).Children(fixture.draw)
				})
			}, testkit.WithSize(160, 120))
			assertMoving(t, h)
			y.Set(fixture.y)
			h.Frame()
			assertStill(t, h)
			y.Set(0)
			h.Frame()
			assertMoving(t, h)
		})
	}
}

func TestShimmerSharesClockAndFollowsReadingDirection(t *testing.T) {
	h := testkit.New(t, func() {
		ui.Row().Children(func() {
			for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
				ui.Column().Direction(direction).Style(s.Width(120)).Children(func() {
					st := skeleton.Style{Animation: skeleton.Shimmer}
					skeleton.Block(skeleton.BlockOptions{Style: st, Height: 20})
					skeleton.Paragraph(skeleton.ParagraphOptions{Style: st, Lines: 1, LineHeight: 20, LastLineWidth: 1})
				})
			}
		})
	}, testkit.WithSize(240, 50), testkit.WithMode(theme.AppearanceLight))

	const cycleMillis = 1600
	at := func(phaseMillis int64) {
		delta := (cycleMillis + phaseMillis - h.Now().UnixMilli()%cycleMillis) % cycleMillis
		if delta >= 16 {
			h.Advance(time.Duration(delta-16) * time.Millisecond)
		} else {
			h.Advance(time.Duration(cycleMillis+delta-16) * time.Millisecond)
		}
	}
	check := func(peaks, opposite [2]int) {
		t.Helper()
		img := h.Image()
		for i, x := range peaks {
			peak := img.RGBAAt(x, 10)
			if peak.R <= img.RGBAAt(opposite[i], 10).R || peak != img.RGBAAt(x, 30) {
				t.Fatalf("block and paragraph did not share the sweep toward x=%d (peak=%v opp=%v para=%v)",
					x, peak, img.RGBAAt(opposite[i], 10), img.RGBAAt(x, 30))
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

func TestSkeletonSemanticPaintAcrossAppearancesAndLiveSwitch(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/high-contrast=%t", mode, hc), func(t *testing.T) {
				tok := theme.Resolve(mode, hc)
				for _, background := range []s.Color{tok.Surface.Canvas, tok.Surface.Base, tok.Surface.Inset} {
					h := testkit.New(t, func() {
						ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(8), s.Background(background)).Children(func() {
							skeleton.Block(skeleton.BlockOptions{Height: 16, Style: skeleton.Style{Animation: skeleton.Pulse}})
						})
					}, testkit.WithSize(96, 40), testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: mode, HighContrast: hc}), testkit.WithNow(time.Unix(0, 0)))

					base, shine := tok.Surface.Well, tok.Surface.WellHighlight
					check := func(phase int64, tone s.Color) {
						t.Helper()
						const cycleMillis = 1600
						cur := h.Now().UnixMilli() % cycleMillis
						delta := (cycleMillis + phase - cur) % cycleMillis
						if delta > 0 {
							if delta >= 16 {
								h.Advance(time.Duration(delta-16) * time.Millisecond)
							} else {
								h.Advance(time.Duration(cycleMillis+delta-16) * time.Millisecond)
							}
						}
						paint := theme.Composite(tone, background)
						got := h.Image().RGBAAt(48, 16)
						diff := max(math.Abs(float64(got.R)-float64(paint.R)),
							math.Abs(float64(got.G)-float64(paint.G)), math.Abs(float64(got.B)-float64(paint.B)))
						if diff > 1 || got == h.Image().RGBAAt(48, 32) {
							t.Errorf("phase %d on %v: placeholder paint = %v, want visible %v", phase, background, got, paint)
						}
					}
					check(0, base)
					check(800, shine)
				}
			})
		}
	}

	// Live theme switch updates static placeholder paint immediately.
	h := testkit.New(t, func() {
		tks := theme.TokensOf()
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Padding(8),
			s.Background(func() s.Color { return tks.Get().Surface.Canvas }),
		).Children(func() {
			skeleton.Block(skeleton.BlockOptions{Height: 16, Style: skeleton.Style{Animation: skeleton.Static}})
		})
	}, testkit.WithSize(96, 40), testkit.WithMode(theme.AppearanceLight))

	lightPx := h.Image().RGBAAt(48, 16)
	h.SetMode(theme.AppearanceBlack)
	oledPx := h.Image().RGBAAt(48, 16)
	oledTok := theme.Resolve(theme.AppearanceBlack, false)
	wantOLED := oledTok.Surface.Canvas.Mix(oledTok.Text.Primary, .13)
	if oledPx == lightPx || oledPx != (color.RGBA{R: wantOLED.R, G: wantOLED.G, B: wantOLED.B, A: 255}) {
		t.Fatalf("live switch Light -> OLED: light=%v oled=%v want=%v", lightPx, oledPx, wantOLED)
	}
}

func TestPaintBeforeUnixEpoch(t *testing.T) {
	view := func() {
		st := skeleton.Style{Animation: skeleton.Shimmer}
		ui.Column().Children(func() {
			skeleton.Block(skeleton.BlockOptions{Style: st, Width: 96, Height: 12})
			skeleton.Circle(16, skeleton.Style{Animation: skeleton.Pulse})
			skeleton.Paragraph(skeleton.ParagraphOptions{Style: st, Lines: 2, LineHeight: 8})
		})
	}
	// Start clocks 72 seconds (45 exact 1.6s cycles) apart across the Unix epoch.
	before := testkit.New(t, view, testkit.WithSize(120, 70), testkit.WithNow(time.Unix(-1, 0)))
	after := testkit.New(t, view, testkit.WithSize(120, 70), testkit.WithNow(time.Unix(71, 0)))

	initial := bytes.Clone(before.Image().Pix)
	for _, delta := range []time.Duration{0, 317 * time.Millisecond, 683 * time.Millisecond, 137 * time.Millisecond} {
		before.Advance(delta)
		after.Advance(delta)
		if !bytes.Equal(before.Image().Pix, after.Image().Pix) {
			t.Fatalf("paint differs at equivalent phases %v and %v", before.Now(), after.Now())
		}
	}
	if bytes.Equal(initial, before.Image().Pix) {
		t.Fatal("indicator did not advance across the epoch")
	}
}

func TestSkeletonStaticWindowActiveZeroRepaintCallerDrawAndDynamicThemed(t *testing.T) {
	// Static skeletons must not subscribe to PaceOf or window-active repaints.
	{
		st := skeleton.Style{Animation: skeleton.Static}
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(120), s.Gap(8)).Children(func() {
				skeleton.Block(skeleton.BlockOptions{Height: 16, Style: st})
				skeleton.Paragraph(skeleton.ParagraphOptions{Style: st, Lines: 2})
			})
		}, testkit.WithSize(140, 100))

		if got := motion.ActiveScopeCount(); got != 0 {
			t.Fatalf("static skeleton opened %d motion pace scope(s), want 0", got)
		}
		h.AssertBudget("static skeleton ignores window-active toggle", testkit.Budget{
			Made:     testkit.Zero,
			Measured: testkit.Zero,
			Bindings: testkit.Zero,
		}, func() {
			h.SetWindowActive(false)
			h.SetWindowActive(true)
		})
	}

	// Chaining Draw on Block/Paragraph must not clobber internal placeholder paint,
	// and dynamic ui.Themed(signal) Light -> Dark must update colors live.
	subTheme := ui.NewSignal(ui.LightTheme())
	blockDraws, paraDraws := 0, 0
	h := testkit.New(t, func() {
		ui.Themed(subTheme).Style(s.Width(120), s.Padding(8), s.Gap(8)).Children(func() {
			skeleton.Block(skeleton.BlockOptions{Height: 16, Style: skeleton.Style{Animation: skeleton.Static}}).Draw(func(*ui.Painter, ui.Rect) {
				blockDraws++
			})
			skeleton.Paragraph(skeleton.ParagraphOptions{
				Lines: 2, LineHeight: 12, Gap: 6,
				Style: skeleton.Style{Animation: skeleton.Static},
			}).Draw(func(*ui.Painter, ui.Rect) {
				paraDraws++
			})
		})
	}, testkit.WithSize(120, 100), testkit.WithMode(theme.AppearanceLight))

	if blockDraws == 0 || paraDraws == 0 {
		t.Fatalf("caller Draw did not run: block=%d para=%d", blockDraws, paraDraws)
	}
	bgLight := h.Image().RGBAAt(2, 2)
	blockLight := h.Image().RGBAAt(40, 16)
	paraLight := h.Image().RGBAAt(40, 38)
	if blockLight == bgLight || paraLight == bgLight {
		t.Fatalf("chaining Draw erased placeholder paint: bg=%v block=%v para=%v", bgLight, blockLight, paraLight)
	}

	subTheme.Set(ui.DarkTheme())
	h.Frame()
	bgDark := h.Image().RGBAAt(2, 2)
	blockDark := h.Image().RGBAAt(40, 16)
	paraDark := h.Image().RGBAAt(40, 38)
	if blockDark == blockLight || paraDark == paraLight || blockDark == bgDark || paraDark == bgDark {
		t.Fatalf("dynamic ui.Themed Light -> Dark failed to update skeleton paint: bg=%v block=%v->%v para=%v->%v",
			bgDark, blockLight, blockDark, paraLight, paraDark)
	}
}

func TestPlaceholderSwitchToStatic(t *testing.T) {
	animation := ui.NewSignal(skeleton.Shimmer)
	h := testkit.New(t, func() {
		ui.DynamicOn(animation.Get, func(anim skeleton.Animation) {
			skeleton.Circle(40, skeleton.Style{Animation: anim})
		})
	}, testkit.WithSize(50, 50))
	if got, ok := h.NextTimer(); !ok || got != time.Second/30 || h.Timers() != 1 {
		t.Fatalf("ambient timer: count=%d delay=%v", h.Timers(), got)
	}
	assertMoving(t, h)
	animation.Set(skeleton.Static)
	h.Frame()
	assertStill(t, h)
	animation.Set(skeleton.Pulse)
	h.Frame()
	assertMoving(t, h)
}

func TestSkeletonExtremeFiniteDimensionsBounded(t *testing.T) {
	const maxReasonable float32 = 1e6
	for _, tc := range []struct {
		name string
		view func()
	}{
		{
			name: "block_max_float32",
			view: func() {
				skeleton.Group("Loading block", func() {
					skeleton.Block(skeleton.BlockOptions{
						Style:  skeleton.Style{Animation: skeleton.Static},
						Width:  math.MaxFloat32,
						Height: math.MaxFloat32,
					})
				})
			},
		},
		{
			name: "circle_max_float32",
			view: func() {
				skeleton.Group("Loading circle", func() {
					skeleton.Circle(math.MaxFloat32, skeleton.Style{Animation: skeleton.Static})
				})
			},
		},
		{
			name: "paragraph_single_line_max_float32",
			view: func() {
				skeleton.Group("Loading para1", func() {
					skeleton.Paragraph(skeleton.ParagraphOptions{
						Style:      skeleton.Style{Animation: skeleton.Static},
						Lines:      1,
						LineHeight: math.MaxFloat32,
					})
				})
			},
		},
		{
			name: "paragraph_huge_finite_combined",
			view: func() {
				skeleton.Group("Loading para2", func() {
					skeleton.Paragraph(skeleton.ParagraphOptions{
						Style:      skeleton.Style{Animation: skeleton.Static},
						Lines:      2,
						LineHeight: 1e30,
						Gap:        1e30,
					})
				})
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var after ui.Element
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(200)).Children(func() {
					tc.view()
					after = ui.Box().Style(s.Width(40), s.Height(20))
				})
			}, testkit.WithSize(220, 200))

			nodes := h.AccessAll()
			var statusBounds ui.Rect
			found := false
			for _, n := range nodes {
				if n.Role == ui.RoleStatus {
					statusBounds = n.Bounds
					found = true
					break
				}
			}
			if !found {
				t.Fatal("missing status node")
			}
			if statusBounds.W > maxReasonable || statusBounds.H > maxReasonable || math.IsInf(float64(statusBounds.H), 0) || math.IsNaN(float64(statusBounds.H)) {
				t.Fatalf("extreme finite dimension produced runaway bounds: %+v (sibling after=%+v)", statusBounds, after.Bounds())
			}
			if after.Bounds().Y > maxReasonable {
				t.Fatalf("extreme finite dimension pushed sibling to runaway Y: %+v", after.Bounds())
			}
		})
	}
}
