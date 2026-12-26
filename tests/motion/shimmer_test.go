package motion_test

import (
	"bytes"
	"context"
	"math"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func constColor(c s.Color) func() s.Color { return func() s.Color { return c } }

// shimmerScheduled reports whether TextShimmer has a frame or pacer timer
// scheduled for its next sweep step.
func shimmerScheduled(h *testkit.Harness) bool {
	return h.FrameRequested() || h.Timers() > 0
}

func TestTextShimmerWaitsForFirstLabel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ready := make(chan struct{})
		key := ui.NewSignal(1)
		h := testkit.New(t, func() {
			label := ui.NewAsync(key.Get, func(ctx context.Context, _ int) (string, error) {
				select {
				case <-ready:
					return "Ready", nil
				case <-ctx.Done():
					return "", ctx.Err()
				}
			})
			motion.TextShimmer(label, motion.TextShimmerOptions{Active: prop.True}).Style(s.Width(140), s.Height(36))
		})
		synctest.Wait()
		h.Frame()
		if shimmerScheduled(h) {
			t.Fatal("pending label scheduled a shimmer")
		}
		close(ready)
		synctest.Wait()
		h.Frame()
		if !h.HasText("Ready") || !shimmerScheduled(h) {
			t.Fatal("shimmer did not start when the label arrived")
		}
	})
}

func TestTextShimmerRestsWithoutVisibleText(t *testing.T) {
	label := ui.NewSignal("Ready")
	h := testkit.New(t, func() {
		motion.TextShimmer(label, motion.TextShimmerOptions{Active: prop.True}).Style(s.Width(140), s.Height(36))
	}, testkit.WithSize(160, 40), testkit.WithMode(theme.AppearanceDark))

	for _, txt := range []string{"", " \t\n\u00a0\u3000", "\u200b", "\u200c", "\u200d", "\u2060", "\ufeff", "\u200b \u200d", "\u200e\u200f\u2067\u2069"} {
		label.Set(txt)
		h.Frame()
		if shimmerScheduled(h) {
			t.Fatalf("%q still scheduled at rest", txt)
		}
		before := h.Stats().Painted
		h.Advance(time.Second)
		if got := h.Stats().Painted - before; got != 0 || shimmerScheduled(h) {
			t.Errorf("%q painted %d times, scheduled=%v", txt, got, shimmerScheduled(h))
		}
	}
	for _, txt := range []string{"\u200b 处理中 \u2060", "\u0600"} {
		label.Set(txt)
		h.Frame()
		if !shimmerScheduled(h) {
			t.Errorf("visible text %q did not resume shimmer", txt)
		}
	}
}

func TestTextShimmerAnimatesPaintOnlyAcrossModesAndCJK(t *testing.T) {
	modes := []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"light", theme.AppearanceLight},
		{"dark", theme.AppearanceDark},
		{"oled", theme.AppearanceBlack},
	}
	phrases := []struct {
		name string
		text string
		dir  ui.Direction
	}{
		{"en", "Thinking…", ui.LeftToRight},
		{"zh-short", "思考中…", ui.LeftToRight},
		{"zh-2char", "处理", ui.LeftToRight},
		{"zh-transcribe", "转写中…", ui.LeftToRight},
		{"rtl", "جاري المعالجة…", ui.RightToLeft},
	}

	for _, m := range modes {
		for _, ph := range phrases {
			t.Run(m.name+"/"+ph.name, func(t *testing.T) {
				h := testkit.New(t, func() {
					tok := theme.TokensOf()
					ui.Row().Direction(ph.dir).Style(
						s.Width(s.Fill), s.Height(s.Fill),
						s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
						s.Padding(16), s.Align(s.Center),
					).Children(func() {
						motion.TextShimmer(ph.text, motion.TextShimmerOptions{
							Active:         prop.True,
							Period:         motion.ShimmerPeriodFast,
							BaseColor:      func() s.Color { return tok.Get().Text.Muted },
							HighlightColor: func() s.Color { return tok.Get().Text.Primary },
							FontSize:       14,
							FontWeight:     500,
							SingleLine:     true,
						}).Role(ui.RoleStatus).Busy(true)
					})
				}, testkit.WithSize(240, 64), testkit.WithMode(m.mode))

				status := h.MustAccessByRole(ui.RoleStatus, ph.text)
				if !status.Busy {
					t.Fatalf("missing busy flag on accessible status %q", ph.text)
				}
				if !shimmerScheduled(h) {
					t.Fatal("active TextShimmer did not schedule repaint frames")
				}

				seenDistinct := false
				prev := slices.Clone(h.Image().Pix)
				h.AssertBudget("shimmer-paint-only", testkit.Budget{
					Made:     testkit.Zero,
					Measured: testkit.Zero,
					Arranged: testkit.Zero,
				}, func() {
					for step := 1; step <= 4; step++ {
						h.Advance(220 * time.Millisecond)
						if step == 2 {
							saveInspectPNG(t, h.Tester, "shimmer-"+m.name+"-"+ph.name)
						}
						if !bytes.Equal(prev, h.Image().Pix) {
							seenDistinct = true
						}
						prev = slices.Clone(h.Image().Pix)
					}
				})
				if !seenDistinct {
					t.Fatalf("%s/%s: TextShimmer pixels never changed across sweep cycle", m.name, ph.name)
				}
			})
		}
	}
}

func TestTextShimmerGuardsPauseOffscreenAndLateDisable(t *testing.T) {
	t.Run("inactive-and-reduce-motion", func(t *testing.T) {
		active := ui.NewSignal(false)
		optReduce := ui.NewSignal(false)
		h := testkit.New(t, func() {
			tok := theme.TokensOf()
			ui.Row().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
				s.Padding(16),
			).Children(func() {
				theme.WithReducedMotion(optReduce, func() {
					motion.TextShimmer("Thinking…", motion.TextShimmerOptions{
						Active:   active.Get,
						FontSize: 14,
					})
				})
			})
		}, testkit.WithSize(240, 64), testkit.WithMode(theme.AppearanceDark))

		if shimmerScheduled(h) {
			t.Fatal("inactive TextShimmer scheduled animation frames")
		}
		active.Set(true)
		h.Frame()
		if !shimmerScheduled(h) {
			t.Fatal("activating TextShimmer did not schedule frames")
		}

		// Mid-flight instance ReduceMotion stops immediately.
		optReduce.Set(true)
		h.Frame()
		if shimmerScheduled(h) {
			t.Fatal("instance ReduceMotion did not stop TextShimmer")
		}
		optReduce.Set(false)
		h.Frame()
		if !shimmerScheduled(h) {
			t.Fatal("clearing instance ReduceMotion did not resume TextShimmer")
		}

		// System ReduceMotion stops immediately.
		h.SetReduceMotion(true)
		h.Frame()
		if shimmerScheduled(h) {
			t.Fatal("system ReduceMotion did not stop TextShimmer")
		}
		h.SetReduceMotion(false)
		h.Frame()
		if !shimmerScheduled(h) {
			t.Fatal("clearing system ReduceMotion did not resume TextShimmer")
		}
	})

	t.Run("hidden-inactive-route-offscreen-and-late-disabled", func(t *testing.T) {
		routeHidden := ui.NewSignal(false)
		lateDisabled := ui.NewSignal(false)
		var sc ui.Element
		h := testkit.New(t, func() {
			sc = ui.Box().Scrollbars(false).Style(s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Scroll)).Hidden(routeHidden)
			sc.Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
					motion.TextShimmer("转写中…", motion.TextShimmerOptions{
						Active:     prop.True,
						FontSize:   14,
						SingleLine: true,
					})
					ui.Box().Style(s.Width(s.Fill), s.Height(400))
				})
			})
			sc.Disabled(lateDisabled)
		}, testkit.WithSize(240, 80), testkit.WithMode(theme.AppearanceDark))

		if !shimmerScheduled(h) {
			t.Fatal("visible active TextShimmer did not schedule frames")
		}

		// Window hidden stops ticks.
		h.SetWindowHidden(true)
		if shimmerScheduled(h) {
			t.Fatal("hidden window kept TextShimmer ticking")
		}
		h.SetWindowHidden(false)
		h.Frame()
		if !shimmerScheduled(h) {
			t.Fatal("restoring window did not resume TextShimmer")
		}

		// Window inactive stops ticks.
		h.SetWindowActive(false)
		if shimmerScheduled(h) {
			t.Fatal("inactive window kept TextShimmer ticking")
		}
		h.SetWindowActive(true)
		h.Frame()
		if !shimmerScheduled(h) {
			t.Fatal("activating window did not resume TextShimmer")
		}

		// Hidden(true) route stops ticks.
		routeHidden.Set(true)
		h.Frame()
		if shimmerScheduled(h) {
			t.Fatal("Hidden(true) route kept TextShimmer ticking")
		}
		routeHidden.Set(false)
		h.Frame()
		if !shimmerScheduled(h) {
			t.Fatal("showing route did not resume TextShimmer")
		}

		// Scrolling offscreen stops ticks.
		sc.ScrollTo(0, 260)
		h.Frame()
		if shimmerScheduled(h) {
			t.Fatal("offscreen shimmer did not stop immediately")
		}
		h.Advance(200 * time.Millisecond)
		if shimmerScheduled(h) {
			t.Fatal("offscreen clipped TextShimmer kept scheduling frames")
		}
		sc.ScrollTo(0, 0)
		h.Frame()
		if !shimmerScheduled(h) {
			t.Fatal("scrolling TextShimmer back into view did not resume")
		}

		// Late parent Disabled after Children settles cleanly.
		lateDisabled.Set(true)
		h.Frame()
		if shimmerScheduled(h) {
			t.Fatal("late parent Disabled did not stop TextShimmer")
		}
		lateDisabled.Set(false)
		h.Frame()
		if !shimmerScheduled(h) {
			t.Fatal("clearing late parent Disabled did not resume TextShimmer")
		}
	})
}

func TestTextShimmerExitingTextRemainsVisibleInInactiveWindow(t *testing.T) {
	shown := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Background(s.RGB(0, 0, 0)),
		).Children(func() {
			ui.Show(shown, func() {
				motion.TextShimmer("Loading", motion.TextShimmerOptions{
					Active:         prop.True,
					BaseColor:      constColor(s.RGB(220, 220, 220)),
					HighlightColor: constColor(s.RGB(255, 255, 255)),
				}).Style(
					ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: time.Second}}),
					s.Exit(s.Opacity(0)),
				)
			})
		})
	}, testkit.WithSize(120, 40), testkit.WithMode(theme.AppearanceDark))

	empty := bytes.Clone(h.Image().Pix)
	shown.Set(true)
	h.Frame()
	shown.Set(false)
	h.Frame()
	if h.Timers() != 0 {
		t.Fatalf("exit restarted %d shimmer timers", h.Timers())
	}
	if bytes.Equal(empty, h.Image().Pix) {
		t.Fatal("expected visible text during the exit")
	}
	h.SetWindowActive(false)
	h.Advance(50 * time.Millisecond)
	if bytes.Equal(empty, h.Image().Pix) {
		t.Fatal("visible exiting text disappeared when the window lost activation")
	}
	h.Advance(time.Second)
	if !bytes.Equal(empty, h.Image().Pix) || h.Animating() || h.FrameRequested() {
		t.Fatal("exit did not finish at rest")
	}
}

func TestTextShimmerNonFiniteAndZeroDefaults(t *testing.T) {
	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			motion.TextShimmer("Loading…", motion.TextShimmerOptions{
				Active:   prop.True,
				Period:   -time.Second,
				FontSize: float32(math.NaN()),
				Spread:   float32(math.Inf(1)),
			})
		})
	}, testkit.WithSize(240, 64), testkit.WithMode(theme.AppearanceLight))

	if !h.HasText("Loading…") || !shimmerScheduled(h) {
		t.Fatal("TextShimmer with non-finite options did not fall back cleanly")
	}
}

func TestTextShimmerSingleLineTruncationNewlineAndReduceMotionParity(t *testing.T) {
	cases := []struct {
		name     string
		text     string
		width    float32
		dir      ui.Direction
		ellipsis string
		align    s.Alignment
	}{
		{"narrow-ltr", "Thinking carefully about this", 55, ui.LeftToRight, "", s.Start},
		{"narrow-rtl", "جاري المعالجة والتحقق الآن", 65, ui.RightToLeft, "", s.Start},
		{"explicit-newline", "First line\nSecond line", 220, ui.LeftToRight, "", s.Start},
		{"custom-ellipsis", "Compiling workspace modules", 60, ui.LeftToRight, "...", s.Start},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			active := ui.NewSignal(false)
			reduced := ui.NewSignal(false)
			distinct := ui.NewSignal(false)
			boxW := ui.NewSignal(tc.width)

			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Row().Direction(tc.dir).Style(
					s.Width(s.Fill), s.Height(s.Fill),
					s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
					s.Padding(12),
				).Children(func() {
					var ell prop.Text
					if tc.ellipsis != "" {
						ell = prop.Str(tc.ellipsis)
					}
					theme.WithReducedMotion(reduced, func() {
						motion.TextShimmer(tc.text, motion.TextShimmerOptions{
							Active: active.Get,
							BaseColor: func() s.Color {
								return tok.Get().Text.Primary
							},
							HighlightColor: func() s.Color {
								if distinct.Get() {
									return tok.Get().Text.Muted
								}
								return tok.Get().Text.Primary
							},
							FontSize:   14,
							SingleLine: true,
							Ellipsis:   ell,
							TextAlign:  tc.align,
							Spread:     0.01,
						}).Style(s.Width(boxW))
					})
				})
			}, testkit.WithSize(260, 64), testkit.WithMode(theme.AppearanceDark))

			pausedPix := slices.Clone(h.Image().Pix)

			active.Set(true)
			h.Frame()
			h.Advance(200 * time.Millisecond)
			activePix := slices.Clone(h.Image().Pix)
			if !bytes.Equal(pausedPix, activePix) {
				t.Fatalf("%s: active single-line TextShimmer pixels diverged from paused native text", tc.name)
			}

			reduced.Set(true)
			h.Frame()
			reducedPix := slices.Clone(h.Image().Pix)
			if !bytes.Equal(pausedPix, reducedPix) {
				t.Fatalf("%s: ReduceMotion TextShimmer pixels diverged from paused native text", tc.name)
			}

			// Widening narrow LTR past text width resumes active shimmer cleanly.
			if tc.name == "narrow-ltr" {
				reduced.Set(false)
				boxW.Set(240)
				h.Frame()
				if shimmerScheduled(h) {
					t.Fatal("equal colors scheduled a shimmer frame")
				}
				distinct.Set(true)
				h.Frame()
				if !shimmerScheduled(h) {
					t.Fatal("widening single-line TextShimmer did not resume shimmer")
				}
			}
		})
	}
}

func TestTextShimmerPaddingAndBorderContentInsetParity(t *testing.T) {
	cases := []struct {
		name string
		text string
		dir  ui.Direction
		pad  func(ui.Element, s.Color)
	}{
		{
			name: "ltr-padded-bordered",
			text: "Thinking…",
			dir:  ui.LeftToRight,
			pad: func(e ui.Element, border s.Color) {
				e.Style(s.Width(150), s.Padding(10), s.BorderWidth(1), s.BorderColor(border))
			},
		},
		{
			name: "rtl-asymmetric-padded-bordered",
			text: "جاري المعالجة…",
			dir:  ui.RightToLeft,
			pad: func(e ui.Element, border s.Color) {
				e.Style(s.Width(150), s.Padding(s.Pad(8, 6, 8, 16).Logical()), s.BorderWidth(1), s.BorderColor(border))
			},
		},
		{
			name: "cjk-centered-padded",
			text: "思考中…",
			dir:  ui.LeftToRight,
			pad:  func(e ui.Element, _ s.Color) { e.Style(s.Width(160), s.Padding(12, 18, 6, 8)) },
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			active := ui.NewSignal(false)
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Row().Direction(tc.dir).Style(
					s.Width(s.Fill), s.Height(s.Fill),
					s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
					s.Padding(8),
				).Children(func() {
					el := motion.TextShimmer(tc.text, motion.TextShimmerOptions{
						Active:         active.Get,
						BaseColor:      func() s.Color { return tok.Get().Text.Primary },
						HighlightColor: func() s.Color { return tok.Get().Text.Primary },
						FontSize:       14,
						TextAlign:      s.Start,
						SingleLine:     true,
						Spread:         0.01,
					})
					tc.pad(el, tok.Peek().Border.Base)
				})
			}, testkit.WithSize(220, 72), testkit.WithMode(theme.AppearanceDark))

			pausedPix := slices.Clone(h.Image().Pix)
			active.Set(true)
			h.Frame()
			h.Advance(180 * time.Millisecond)
			if !bytes.Equal(pausedPix, h.Image().Pix) {
				t.Fatalf("%s: active TextShimmer shifted relative to paused native text inside padding/border", tc.name)
			}
		})
	}
}

func TestTextShimmerExactWidthCacheAndTransformedLoop(t *testing.T) {
	t.Run("sub-dip-width-updates-alignment-and-wrap", func(t *testing.T) {
		for _, tc := range []struct {
			name       string
			text       string
			align      s.Alignment
			singleLine bool
			widths     []float32
		}{
			{"aligned-end-subdip", "Thinking…", s.End, true, []float32{120.0, 120.25, 120.45, 119.6, 119.3}},
			{"wrap-threshold-subdip", "Alpha beta gamma", s.Start, false, []float32{82.0, 82.25, 82.45, 81.75, 81.5}},
			{"single-line-fit", "A\u0301 正在处理", s.Start, true, []float32{120, 140.25}},
			{"single-line-bidi", "جاري…", s.Start, true, []float32{120, 140.25}},
			{"explicit-break", "Alpha\n处理", s.Start, false, []float32{40, 140.25}},
			{"mixed-script-wrap", "A\u0301 العربية 正在处理", s.Start, false, []float32{40, 140.25}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				active := ui.NewSignal(false)
				width := ui.NewSignal(tc.widths[0])
				h := testkit.New(t, func() {
					tok := theme.TokensOf()
					ui.Row().Style(
						s.Width(s.Fill), s.Height(s.Fill),
						s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
						s.Padding(8),
					).Children(func() {
						motion.TextShimmer(tc.text, motion.TextShimmerOptions{
							Active:         active.Get,
							BaseColor:      func() s.Color { return tok.Get().Text.Primary },
							HighlightColor: func() s.Color { return tok.Get().Text.Primary },
							FontSize:       14,
							TextAlign:      tc.align,
							SingleLine:     tc.singleLine,
							Spread:         0.01,
						}).Style(s.Width(width))
					})
				}, testkit.WithSize(200, 90), testkit.WithMode(theme.AppearanceDark))

				for _, w := range tc.widths {
					width.Set(w)
					active.Set(false)
					h.Frame()
					pausedPix := slices.Clone(h.Image().Pix)

					active.Set(true)
					h.Frame()
					if !bytes.Equal(pausedPix, h.Image().Pix) {
						t.Fatalf("%s width=%.2f: active shimmer diverged from native text across sub-DIP resize", tc.name, w)
					}
				}
			})
		}
	})

	t.Run("transformed-continuous-loop-paint-only", func(t *testing.T) {
		h := testkit.New(t, func() {
			tok := theme.TokensOf()
			ui.Row().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
				s.Padding(16),
			).Children(func() {
				ui.Box().Style(s.Translate(12, 4), s.Scale(1.05)).Children(func() {
					motion.TextShimmer("思考中…", motion.TextShimmerOptions{
						Active:         prop.True,
						Period:         motion.ShimmerPeriodFast,
						BaseColor:      func() s.Color { return tok.Get().Text.Muted },
						HighlightColor: func() s.Color { return tok.Get().Text.Primary },
						FontSize:       14,
						SingleLine:     true,
					})
				})
			})
		}, testkit.WithSize(240, 80), testkit.WithMode(theme.AppearanceDark))

		prev := slices.Clone(h.Image().Pix)
		changed := false
		h.AssertBudget("transformed-shimmer-paint-only", testkit.Budget{
			Made:     testkit.Zero,
			Measured: testkit.Zero,
			Arranged: testkit.Zero,
		}, func() {
			for range 8 {
				h.Advance(150 * time.Millisecond)
				if !bytes.Equal(prev, h.Image().Pix) {
					changed = true
				}
				prev = slices.Clone(h.Image().Pix)
			}
		})
		if !changed {
			t.Fatal("transformed TextShimmer did not animate")
		}
	})
}

func TestTextShimmerRestsWhenClipMissesText(t *testing.T) {
	width := ui.NewSignal(float32(12))
	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(width), s.Height(40), s.Overflow(s.Clip)).Children(func() {
			motion.TextShimmer("Ready", motion.TextShimmerOptions{
				Active:         prop.True,
				TextAlign:      s.End,
				BaseColor:      constColor(s.RGB(70, 70, 70)),
				HighlightColor: constColor(s.RGB(220, 220, 220)),
			}).Style(s.Width(180), s.NoShrink(true))
		})
	}, testkit.WithSize(200, 40), testkit.WithMode(theme.AppearanceDark))

	if shimmerScheduled(h) {
		t.Fatal("clip outside text scheduled a shimmer frame")
	}
	width.Set(180)
	h.Frame()
	if !shimmerScheduled(h) {
		t.Fatal("revealing the text did not resume shimmer")
	}
}

func TestTextShimmerClampsHugeSpreadAndBoundsSoftwareStrips(t *testing.T) {
	renderAt := func(text string, spread float32, width float32) ([]byte, []byte) {
		start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		h := testkit.New(t, func() {
			ui.Row().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Background(s.RGB(0, 0, 0)), s.Padding(12),
			).Children(func() {
				motion.TextShimmer(text, motion.TextShimmerOptions{
					Active:         prop.True,
					Period:         motion.ShimmerPeriodFast,
					Started:        start,
					BaseColor:      constColor(s.RGB(70, 70, 70)),
					HighlightColor: constColor(s.RGB(255, 255, 255)),
					FontSize:       16,
					Spread:         spread,
					SingleLine:     true,
				})
			})
		}, testkit.WithSize(width, 64), testkit.WithMode(theme.AppearanceDark), testkit.WithNow(start))

		h.Advance(300 * time.Millisecond)
		early := bytes.Clone(h.Image().Pix)
		h.Advance(300 * time.Millisecond)
		mid := bytes.Clone(h.Image().Pix)
		h.Close()
		return early, mid
	}

	// Huge spreads clamp to the same ceiling and still sweep visibly across the text.
	earlyA, midA := renderAt("Thinking carefully about this", 500, 320)
	earlyB, midB := renderAt("Thinking carefully about this", 1e6, 320)
	if !bytes.Equal(earlyA, earlyB) || !bytes.Equal(midA, midB) {
		t.Fatal("huge Spread values did not clamp to the same visual ceiling")
	}
	if bytes.Equal(earlyB, midB) {
		t.Fatal("clamped huge Spread stopped animating across frames")
	}

	// Wide text with a huge spread on the software renderer stays bounded and paint-only.
	h := testkit.New(t, func() {
		ui.Row().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Background(s.RGB(0, 0, 0)), s.Padding(12),
		).Children(func() {
			motion.TextShimmer("A wide status line spanning several hundred DIPs on software rendering", motion.TextShimmerOptions{
				Active:         prop.True,
				Period:         motion.ShimmerPeriodFast,
				BaseColor:      constColor(s.RGB(70, 70, 70)),
				HighlightColor: constColor(s.RGB(255, 255, 255)),
				FontSize:       14,
				Spread:         1e5,
				SingleLine:     true,
			})
		})
	}, testkit.WithSize(760, 64), testkit.WithMode(theme.AppearanceDark))

	if !shimmerScheduled(h) {
		t.Fatal("wide software TextShimmer did not stay active")
	}
	prev := bytes.Clone(h.Image().Pix)
	changed := false
	h.AssertBudget("wide-software-shimmer-paint-only", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
		Arranged: testkit.Zero,
	}, func() {
		for range 4 {
			h.Advance(200 * time.Millisecond)
			if !bytes.Equal(prev, h.Image().Pix) {
				changed = true
			}
			prev = bytes.Clone(h.Image().Pix)
		}
	})
	if !changed {
		t.Fatal("wide software TextShimmer did not animate")
	}
}

func TestTextShimmerNestedOppositeDirectionsAndThemedSubtree(t *testing.T) {
	halfBright := func(h *testkit.Harness, r ui.Rect) (left, right int) {
		img := h.Image()
		midX := int(r.X + r.W/2)
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				c := img.RGBAAt(x, y)
				if c.R > 160 || c.G > 160 || c.B > 160 {
					if x < midX {
						left++
					} else {
						right++
					}
				}
			}
		}
		return left, right
	}

	t.Run("rtl-subtree-in-ltr-window-after-reactive-updates", func(t *testing.T) {
		start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		label := ui.NewSignal("جارٍ تجهيز المهمة الآن")
		active := ui.NewSignal(true)
		var host ui.Element
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(0, 0, 0)), s.Padding(16)).Children(func() {
				ui.Box().Direction(ui.RightToLeft).Children(func() {
					host = motion.TextShimmer(label, motion.TextShimmerOptions{
						Active:         active.Get,
						Period:         1000 * time.Millisecond,
						Started:        start,
						BaseColor:      constColor(s.RGB(70, 70, 70)),
						HighlightColor: constColor(s.RGB(255, 255, 255)),
						FontSize:       18,
						Spread:         26,
						SingleLine:     true,
					})
				})
				// Sibling direction override fires global dirSig after mount.
				ui.Box().Direction(ui.LeftToRight).Children(func() { ui.Text("sibling") })
			})
		}, testkit.WithSize(360, 120), testkit.WithoutTheme(), testkit.WithNow(start))

		// Force reactive memo re-evaluation after mount (when c.parent == 0).
		label.Set("جاري فحص التحديثات الجديدة")
		h.Frame()
		h.Advance(220 * time.Millisecond)
		r := host.Bounds()
		earlyL, earlyR := halfBright(h, r)
		h.Advance(500 * time.Millisecond)
		lateL, lateR := halfBright(h, r)
		if earlyR <= earlyL {
			t.Fatalf("nested RTL shimmer should start bright on right at 220ms: left=%d right=%d", earlyL, earlyR)
		}
		if lateL <= lateR {
			t.Fatalf("nested RTL shimmer should reach left half at 720ms: left=%d right=%d", lateL, lateR)
		}
	})

	t.Run("ltr-subtree-in-rtl-window-after-reactive-updates", func(t *testing.T) {
		start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		label := ui.NewSignal("Initial status line")
		var host ui.Element
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(0, 0, 0)), s.Padding(16)).Children(func() {
				ui.Box().Direction(ui.LeftToRight).Children(func() {
					host = motion.TextShimmer(label, motion.TextShimmerOptions{
						Active:         prop.True,
						Period:         1000 * time.Millisecond,
						Started:        start,
						BaseColor:      constColor(s.RGB(70, 70, 70)),
						HighlightColor: constColor(s.RGB(255, 255, 255)),
						FontSize:       18,
						Spread:         26,
						SingleLine:     true,
					})
				})
			})
		}, testkit.WithSize(360, 100), testkit.WithoutTheme(), testkit.WithNow(start))
		h.SetDirection(ui.RightToLeft)

		// Force reactive memo re-evaluation after window flipped to RTL.
		label.Set("Compiling nested LTR modules")
		h.Frame()
		h.Advance(220 * time.Millisecond)
		r := host.Bounds()
		earlyL, earlyR := halfBright(h, r)
		h.Advance(500 * time.Millisecond)
		lateL, lateR := halfBright(h, r)
		if earlyL <= earlyR {
			t.Fatalf("nested LTR shimmer in RTL window should start bright on left at 220ms: left=%d right=%d", earlyL, earlyR)
		}
		if lateR <= lateL {
			t.Fatalf("nested LTR shimmer in RTL window should reach right half at 720ms: left=%d right=%d", lateL, lateR)
		}
	})

	t.Run("dark-and-light-themed-subtree-after-reactive-updates", func(t *testing.T) {
		subTheme := ui.NewSignal(ui.DarkTheme())
		label := ui.NewSignal("Initial")
		active := ui.NewSignal(false)
		var host ui.Element

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Themed(subTheme).Style(s.Padding(16), s.Width(240), s.Height(64)).Children(func() {
					host = motion.TextShimmer(label, motion.TextShimmerOptions{
						Active:     active.Get,
						FontSize:   18,
						SingleLine: true,
					})
				})
			})
		}, testkit.WithSize(280, 90), testkit.WithMode(theme.AppearanceLight))

		regionMaxMinLuma := func(r ui.Rect) (minL, maxL uint8) {
			img := h.Image()
			minL, maxL = 255, 0
			for y := int(r.Y); y < int(r.Y+r.H); y++ {
				for x := int(r.X); x < int(r.X+r.W); x++ {
					c := img.RGBAAt(x, y)
					l := max(c.R, c.G, c.B)
					minL = min(minL, l)
					maxL = max(maxL, l)
				}
			}
			return minL, maxL
		}

		// Re-evaluate label and activate shimmer inside dark Themed subtree of a light window.
		label.Set("Dark Subtree")
		active.Set(true)
		h.Frame()
		h.Advance(150 * time.Millisecond)
		_, darkMax := regionMaxMinLuma(host.Bounds())
		if darkMax < 140 {
			t.Fatalf("dark Themed subtree painted dark light-theme ink (max luma=%d, want bright text)", darkMax)
		}

		// Switch local Themed subtree to LightTheme -> ink switches to dark text on light background.
		subTheme.Set(ui.LightTheme())
		label.Set("Light Subtree")
		h.Frame()
		h.Advance(150 * time.Millisecond)
		lightMin, _ := regionMaxMinLuma(host.Bounds())
		if lightMin > 130 {
			t.Fatalf("light Themed subtree kept bright dark-theme ink (min luma=%d, want dark text)", lightMin)
		}
	})
}

func TestTextShimmerPauseAndUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	active := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Show(mounted, func() {
			motion.TextShimmer("Working", motion.TextShimmerOptions{Active: active.Get})
		})
	}, testkit.WithSize(152, 44))
	for _, enabled := range []*ui.Signal[bool]{active, mounted} {
		if got, ok := h.NextTimer(); !ok || got != time.Second/30 || h.Timers() != 1 {
			t.Fatalf("ambient timer: count=%d delay=%v", h.Timers(), got)
		}
		start := bytes.Clone(h.Image().Pix)
		h.Advance(500 * time.Millisecond)
		if bytes.Equal(start, h.Image().Pix) || h.Timers() != 1 {
			t.Fatal("expected a moving highlight")
		}
		enabled.Set(false)
		h.Frame()
		if shimmerScheduled(h) {
			t.Fatalf("stopped shimmer left work: timers=%d requested=%t", h.Timers(), h.FrameRequested())
		}
		before := h.Stats().Painted
		h.Advance(time.Second)
		if h.Stats().Painted != before || shimmerScheduled(h) {
			t.Fatal("stopped shimmer woke up")
		}
		enabled.Set(true)
		h.Frame()
		if !shimmerScheduled(h) {
			t.Fatal("shimmer did not resume")
		}
	}
}

func TestShimmerNilSources(t *testing.T) {
	testkit.New(t, func() {
		motion.TextShimmer((*ui.Signal[string])(nil), motion.TextShimmerOptions{})
		motion.TextShimmer((*ui.Memo[string])(nil), motion.TextShimmerOptions{})
		motion.TextShimmer((func() string)(nil), motion.TextShimmerOptions{})
	})
}

func TestShimmerSingleSample(t *testing.T) {
	src := ui.NewSignal("ready")
	n := 0
	h := testkit.New(t, func() { motion.TextShimmer(func() string { n++; return src.Get() }, motion.TextShimmerOptions{}) })
	if n != 1 {
		t.Errorf("initial reads = %d", n)
	}
	n = 0
	src.Set("busy")
	h.Frame()
	if n != 1 || !h.HasText("busy") {
		t.Errorf("update reads = %d", n)
	}
}

func TestShimmerActivationTypography(t *testing.T) {
	for _, tc := range []struct {
		name, label string
		dir         ui.Direction
		align       s.Alignment
		style       s.Attr
	}{
		{"size", "Processing", ui.LeftToRight, s.Start, s.FontSize(22)},
		{"weight", "Processing", ui.LeftToRight, s.Start, s.FontWeight(800)},
		{"alignment", "Busy", ui.LeftToRight, 0, s.TextAlign(s.Center)},
		{"center", "مرحبا بالعالم مرحبا بالعالم", ui.RightToLeft, s.Center, s.Attr{}},
		{"end", "مرحبا بالعالم مرحبا بالعالم", ui.RightToLeft, s.End, s.Attr{}},
		{"newline", "مرحبا\nبالعالم", ui.RightToLeft, s.Start, s.Attr{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			active := ui.NewSignal(false)
			ink := constColor(s.RGB(240, 50, 30))
			h := testkit.New(t, func() {
				ui.Column().Direction(tc.dir).Style(tc.style, s.Width(95)).Children(func() {
					motion.TextShimmer(tc.label, motion.TextShimmerOptions{Active: active.Get, TextAlign: tc.align, SingleLine: true, BaseColor: ink, HighlightColor: ink}).Style(s.Width(95))
				})
			}, testkit.WithSize(160, 64))
			before := h.SnapshotRGBA()
			active.Set(true)
			for i := range 2 {
				h.Frame()
				if !testkit.ImagesEqual(before, h.SnapshotRGBA()) {
					t.Errorf("glyphs moved on activation frame %d", i)
				}
			}
		})
	}
}

func TestShimmerScopedTypography(t *testing.T) {
	local := ui.NewSignal(ui.LightTheme())
	active := ui.NewSignal(false)
	ink := constColor(s.RGB(230, 55, 30))
	h := testkit.New(t, func() {
		ui.Themed(local).Style(s.Size(s.Fill)).Children(func() {
			motion.TextShimmer("Working", motion.TextShimmerOptions{Active: active.Get, BaseColor: ink, HighlightColor: ink, SingleLine: true}).Style(s.Width(220))
		})
	}, testkit.WithSize(260, 70))
	scoped := *local.Peek()
	scoped.FontSize = 26
	local.Set(&scoped)
	h.Frame()
	h.Frame()
	before := h.SnapshotRGBA()
	active.Set(true)
	h.Frame()
	if !testkit.ImagesEqual(before, h.SnapshotRGBA()) {
		t.Error("local font changed on activation")
	}
}
