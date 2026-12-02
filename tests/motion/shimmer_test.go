package motion_test

import (
	"bytes"
	"math"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTextShimmerRestsWithoutVisibleText(t *testing.T) {
	label := "Ready"
	tt := ui.NewTester(func(c *ui.Context) {
		motion.TextShimmer(c, label, motion.TextShimmerOptions{Active: true}).Width(140).Height(36)
	}, 160, 40)
	rt := reflect.ValueOf(tt).Elem().FieldByName("rt").Elem()
	paintCount := func() uint64 {
		return rt.FieldByName("paints").Uint() + uint64(rt.FieldByName("partPaints").Int())
	}
	for _, s := range []string{"", " \t\n\u00a0\u3000", "\u200b", "\u200c", "\u200d", "\u2060", "\ufeff", "\u200b \u200d"} {
		label = s
		tt.Frame()
		before := paintCount()
		tt.Advance(time.Second)
		if got := paintCount() - before; got != 0 || tt.FramePending() {
			t.Errorf("%q repainted %d times, pending=%v", label, got, tt.FramePending())
		}
	}
	for _, s := range []string{"\u200b 处理中 \u2060", "\u0600"} {
		label = s
		tt.Frame()
		if !tt.FramePending() {
			t.Errorf("visible text %q did not resume shimmer", label)
		}
	}
}

func TestTextShimmerAnimatesWithoutRebuildAcrossModesAndCJK(t *testing.T) {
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
				builds := 0
				tt := ui.NewTester(func(c *ui.Context) {
					builds++
					app := theme.NewAppearance(theme.AppearanceOptions{Mode: m.mode})
					c.SetTheme(app.Theme)
					tok := app.Tokens()
					ui.Row(c).Fill().Direction(ph.dir).Background(tok.Surface.Canvas).Padding(16).AlignItems(ui.Center).Children(func() {
						c.Key("shimmer")
						motion.TextShimmer(c, ph.text, motion.TextShimmerOptions{
							Active:         true,
							Period:         motion.ShimmerPeriodFast,
							BaseColor:      tok.Text.Muted,
							HighlightColor: tok.Text.Primary,
							FontSize:       14,
							FontWeight:     500,
							SingleLine:     true,
						}).Role(ui.RoleStatus).Busy(true)
					})
				}, 240, 64)

				status, ok := tt.AccessByRole(ui.RoleStatus, ph.text)
				if !ok || !status.Busy {
					t.Fatalf("missing busy accessible status %q", ph.text)
				}
				if !tt.FramePending() {
					t.Fatal("active TextShimmer did not schedule repaint frames")
				}

				buildsBefore := builds
				seenDistinct := false
				prev := slices.Clone(tt.Image().Pix)
				for step := 1; step <= 4; step++ {
					tt.Advance(220 * time.Millisecond)
					if step == 2 {
						saveInspectPNG(t, tt, "shimmer-"+m.name+"-"+ph.name)
					}
					if !bytes.Equal(prev, tt.Image().Pix) {
						seenDistinct = true
					}
					prev = slices.Clone(tt.Image().Pix)
				}
				if !seenDistinct {
					t.Fatalf("%s/%s: TextShimmer pixels never changed across sweep cycle", m.name, ph.name)
				}
				if builds != buildsBefore {
					t.Fatalf("TextShimmer rebuilt view %d times during paint-only sweep", builds-buildsBefore)
				}
			})
		}
	}
}

func TestTextShimmerGuardsPauseOffscreenAndLateDisable(t *testing.T) {
	t.Run("inactive-and-reduce-motion", func(t *testing.T) {
		active := false
		optReduce := false
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Row(c).Fill().Background(c.Theme().Background).Padding(16).Children(func() {
				c.Key("s")
				motion.TextShimmer(c, "Thinking…", motion.TextShimmerOptions{
					Active:       active,
					ReduceMotion: optReduce,
					FontSize:     14,
				})
			})
		}, 240, 64)

		if tt.FramePending() {
			t.Fatal("inactive TextShimmer scheduled animation frames")
		}
		active = true
		tt.Frame()
		if !tt.FramePending() {
			t.Fatal("activating TextShimmer did not schedule frames")
		}

		// Mid-flight instance ReduceMotion stops immediately.
		optReduce = true
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("instance ReduceMotion did not stop TextShimmer")
		}
		optReduce = false
		tt.Frame()
		if !tt.FramePending() {
			t.Fatal("clearing instance ReduceMotion did not resume TextShimmer")
		}

		// System ReduceMotion stops immediately.
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("system ReduceMotion did not stop TextShimmer")
		}
		tt.SetPreferences(ui.Preferences{})
		tt.Frame()
		if !tt.FramePending() {
			t.Fatal("clearing system ReduceMotion did not resume TextShimmer")
		}
	})

	t.Run("hidden-inactive-route-offscreen-and-late-disabled", func(t *testing.T) {
		routeHidden := false
		lateDisabled := false
		var sv ui.ScrollState
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			root := ui.Scroll(c.Key("sc")).Fill().TrackScroll(&sv).Hidden(routeHidden)
			root.Children(func() {
				ui.Column(c).FillWidth().Padding(16).Children(func() {
					c.Key("shimmer")
					motion.TextShimmer(c, "转写中…", motion.TextShimmerOptions{
						Active:     true,
						FontSize:   14,
						SingleLine: true,
					})
					ui.Box(c).FillWidth().Height(400)
				})
			})
			root.Disabled(lateDisabled)
		}, 240, 80)

		if !tt.FramePending() {
			t.Fatal("visible active TextShimmer did not schedule frames")
		}

		// Window hidden stops ticks.
		tt.SetWindowHidden(true)
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("hidden window kept TextShimmer ticking")
		}
		tt.SetWindowHidden(false)
		tt.Frame()
		if !tt.FramePending() {
			t.Fatal("restoring window did not resume TextShimmer")
		}

		// Window inactive stops ticks.
		tt.SetWindowActive(false)
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("inactive window kept TextShimmer ticking")
		}
		tt.SetWindowActive(true)
		tt.Frame()
		if !tt.FramePending() {
			t.Fatal("activating window did not resume TextShimmer")
		}

		// Hidden(true) route stops ticks.
		routeHidden = true
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("Hidden(true) route kept TextShimmer ticking")
		}
		routeHidden = false
		tt.Frame()
		if !tt.FramePending() {
			t.Fatal("showing route did not resume TextShimmer")
		}

		// Scrolling offscreen stops ticks.
		sv.Y = 260
		tt.Frame()
		tt.Advance(200 * time.Millisecond)
		if tt.FramePending() {
			t.Fatal("offscreen clipped TextShimmer kept scheduling frames")
		}
		sv.Y = 0
		tt.Frame()
		if !tt.FramePending() {
			t.Fatal("scrolling TextShimmer back into view did not resume")
		}

		// Late parent Disabled after Children settles cleanly.
		lateDisabled = true
		tt.Frame()
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("late parent Disabled did not stop TextShimmer")
		}
		lateDisabled = false
		tt.Frame()
		tt.Frame()
		if !tt.FramePending() {
			t.Fatal("clearing late parent Disabled did not resume TextShimmer")
		}
	})
}

func TestTextShimmerExitingTextRemainsVisibleInInactiveWindow(t *testing.T) {
	shown := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Background(ui.RGB(0, 0, 0)).Children(func() {
			if shown {
				motion.TextShimmer(c, "Loading", motion.TextShimmerOptions{
					Active: true, BaseColor: ui.RGB(220, 220, 220), HighlightColor: ui.RGB(255, 255, 255),
				}).Transition(ui.ElementTransition{Exit: &ui.Motion{Opacity: 0}, ExitDuration: time.Second})
			}
		})
	}, 120, 40)
	empty := bytes.Clone(tt.Image().Pix)
	shown = true
	tt.Frame()
	shown = false
	tt.Frame()
	if bytes.Equal(empty, tt.Image().Pix) {
		t.Fatal("expected visible text during the exit")
	}
	tt.SetWindowActive(false)
	tt.Advance(50 * time.Millisecond)
	if bytes.Equal(empty, tt.Image().Pix) {
		t.Fatal("visible exiting text disappeared when the window lost activation")
	}
	tt.Advance(time.Second)
	if !bytes.Equal(empty, tt.Image().Pix) || tt.FramePending() {
		t.Fatal("exit did not finish at rest")
	}
}

func TestTextShimmerNonFiniteAndZeroDefaults(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Row(c).Fill().Padding(12).Children(func() {
			motion.TextShimmer(c, "Loading…", motion.TextShimmerOptions{
				Active:   true,
				Period:   -time.Second,
				FontSize: float32(math.NaN()),
				Spread:   float32(math.Inf(1)),
			})
		})
	}, 240, 64)

	if !tt.HasText("Loading…") || !tt.FramePending() {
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
		align    ui.Align
	}{
		{"narrow-ltr", "Thinking carefully about this", 55, ui.LeftToRight, "", ui.Start},
		{"narrow-rtl", "جاري المعالجة والتحقق الآن", 65, ui.RightToLeft, "", ui.Start},
		{"explicit-newline", "First line\nSecond line", 220, ui.LeftToRight, "", ui.Start},
		{"custom-ellipsis", "Compiling workspace modules", 60, ui.LeftToRight, "...", ui.Start},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			active := false
			reduced := false
			distinct := false
			boxW := tc.width
			tt := ui.NewTester(func(c *ui.Context) {
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
				c.SetTheme(app.Theme)
				tok := app.Tokens()
				ui.Row(c).Fill().Direction(tc.dir).Background(tok.Surface.Canvas).Padding(12).Children(func() {
					highlight := tok.Text.Primary
					if distinct {
						highlight = tok.Text.Muted
					}
					c.Key("shimmer")
					motion.TextShimmer(c, tc.text, motion.TextShimmerOptions{
						Active:         active,
						BaseColor:      tok.Text.Primary,
						HighlightColor: highlight,
						FontSize:       14,
						SingleLine:     true,
						Ellipsis:       tc.ellipsis,
						TextAlign:      tc.align,
						Spread:         0.01,
						ReduceMotion:   reduced,
					}).Width(boxW)
				})
			}, 260, 64)

			pausedPix := slices.Clone(tt.Image().Pix)

			active = true
			tt.Frame()
			tt.Advance(200 * time.Millisecond)
			activePix := slices.Clone(tt.Image().Pix)
			if !bytes.Equal(pausedPix, activePix) {
				t.Fatalf("%s: active single-line TextShimmer pixels diverged from paused native text", tc.name)
			}

			reduced = true
			tt.Frame()
			reducedPix := slices.Clone(tt.Image().Pix)
			if !bytes.Equal(pausedPix, reducedPix) {
				t.Fatalf("%s: ReduceMotion TextShimmer pixels diverged from paused native text", tc.name)
			}

			// Widening narrow LTR past text width resumes active shimmer cleanly.
			if tc.name == "narrow-ltr" {
				reduced = false
				boxW = 240
				tt.Frame()
				if tt.FramePending() {
					t.Fatal("equal colors scheduled a shimmer frame")
				}
				distinct = true
				tt.Frame()
				if !tt.FramePending() {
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
		pad  func(ui.Element, ui.Color)
	}{
		{
			name: "ltr-padded-bordered",
			text: "Thinking…",
			dir:  ui.LeftToRight,
			pad:  func(e ui.Element, border ui.Color) { e.Width(150).Padding(10).Border(1, border) },
		},
		{
			name: "rtl-asymmetric-padded-bordered",
			text: "جاري المعالجة…",
			dir:  ui.RightToLeft,
			pad: func(e ui.Element, border ui.Color) {
				e.Width(150).PaddingStart(16).PaddingEnd(6).PaddingY(8).Border(1, border)
			},
		},
		{
			name: "cjk-centered-padded",
			text: "思考中…",
			dir:  ui.LeftToRight,
			pad:  func(e ui.Element, _ ui.Color) { e.Width(160).Padding(12, 18, 6, 8) },
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			active := false
			tt := ui.NewTester(func(c *ui.Context) {
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
				c.SetTheme(app.Theme)
				tok := app.Tokens()
				ui.Row(c).Fill().Direction(tc.dir).Background(tok.Surface.Canvas).Padding(8).Children(func() {
					c.Key("padded")
					el := motion.TextShimmer(c, tc.text, motion.TextShimmerOptions{
						Active:         active,
						BaseColor:      tok.Text.Primary,
						HighlightColor: tok.Text.Primary,
						FontSize:       14,
						TextAlign:      ui.Start,
						SingleLine:     true,
						Spread:         0.01,
					})
					tc.pad(el, tok.Border.Base)
				})
			}, 220, 72)

			pausedPix := slices.Clone(tt.Image().Pix)
			active = true
			tt.Frame()
			tt.Advance(180 * time.Millisecond)
			if !bytes.Equal(pausedPix, tt.Image().Pix) {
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
			align      ui.Align
			singleLine bool
			widths     []float32
		}{
			{"aligned-end-subdip", "Thinking…", ui.End, true, []float32{120.0, 120.25, 120.45, 119.6, 119.3}},
			{"wrap-threshold-subdip", "Alpha beta gamma", ui.Start, false, []float32{82.0, 82.25, 82.45, 81.75, 81.5}},
			{"single-line-fit", "A\u0301 正在处理", ui.Start, true, []float32{120, 140.25}},
			{"single-line-bidi", "جاري…", ui.Start, true, []float32{120, 140.25}},
			{"explicit-break", "Alpha\n处理", ui.Start, false, []float32{40, 140.25}},
			{"mixed-script-wrap", "A\u0301 العربية 正在处理", ui.Start, false, []float32{40, 140.25}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				active := false
				width := tc.widths[0]
				tt := ui.NewTester(func(c *ui.Context) {
					app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
					c.SetTheme(app.Theme)
					tok := app.Tokens()
					ui.Row(c).Fill().Background(tok.Surface.Canvas).Padding(8).Children(func() {
						c.Key("subdip")
						motion.TextShimmer(c, tc.text, motion.TextShimmerOptions{
							Active:         active,
							BaseColor:      tok.Text.Primary,
							HighlightColor: tok.Text.Primary,
							FontSize:       14,
							TextAlign:      tc.align,
							SingleLine:     tc.singleLine,
							Spread:         0.01,
						}).Width(width)
					})
				}, 200, 90)

				for _, w := range tc.widths {
					width = w
					active = false
					tt.Frame()
					pausedPix := slices.Clone(tt.Image().Pix)

					active = true
					tt.Frame()
					if !bytes.Equal(pausedPix, tt.Image().Pix) {
						t.Fatalf("%s width=%.2f: active shimmer diverged from native text across sub-DIP resize", tc.name, w)
					}
				}
			})
		}
	})

	t.Run("transformed-continuous-loop-paint-only", func(t *testing.T) {
		builds := 0
		tt := ui.NewTester(func(c *ui.Context) {
			builds++
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
			c.SetTheme(app.Theme)
			tok := app.Tokens()
			ui.Row(c).Fill().Background(tok.Surface.Canvas).Padding(16).Children(func() {
				ui.Box(c).Translate(12, 4).Scale(1.05, 1.05).Children(func() {
					c.Key("xform")
					motion.TextShimmer(c, "思考中…", motion.TextShimmerOptions{
						Active:         true,
						Period:         motion.ShimmerPeriodFast,
						BaseColor:      tok.Text.Muted,
						HighlightColor: tok.Text.Primary,
						FontSize:       14,
						SingleLine:     true,
					})
				})
			})
		}, 240, 80)

		buildsBefore := builds
		prev := slices.Clone(tt.Image().Pix)
		changed := false
		for range 8 {
			tt.Advance(150 * time.Millisecond)
			if !bytes.Equal(prev, tt.Image().Pix) {
				changed = true
			}
			prev = slices.Clone(tt.Image().Pix)
		}
		if !changed {
			t.Fatal("transformed TextShimmer did not animate")
		}
		if builds != buildsBefore {
			t.Fatalf("transformed TextShimmer rebuilt view %d times during sweep", builds-buildsBefore)
		}
	})
}

func TestTextShimmerRestsWhenClipMissesText(t *testing.T) {
	width := float32(12)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Width(width).Height(40).Clip().Children(func() {
			motion.TextShimmer(c, "Ready", motion.TextShimmerOptions{Active: true, TextAlign: ui.End, BaseColor: ui.RGB(70, 70, 70), HighlightColor: ui.RGB(220, 220, 220)}).Width(180).Shrink(0)
		})
	}, 200, 40)
	if tt.FramePending() {
		t.Fatal("clip outside text scheduled a shimmer frame")
	}
	width = 180
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("revealing the text did not resume shimmer")
	}
}

func TestTextShimmerClampsHugeSpreadAndBoundsSoftwareStrips(t *testing.T) {
	renderAt := func(text string, spread float32, width int) ([]byte, []byte) {
		var started time.Time
		tt := ui.NewTester(func(c *ui.Context) {
			if started.IsZero() {
				started = c.Now()
			}
			ui.Row(c).Fill().Background(ui.RGB(0, 0, 0)).Padding(12).Children(func() {
				c.Key("spread")
				motion.TextShimmer(c, text, motion.TextShimmerOptions{
					Active:         true,
					Period:         motion.ShimmerPeriodFast,
					Started:        started,
					BaseColor:      ui.RGB(70, 70, 70),
					HighlightColor: ui.RGB(255, 255, 255),
					FontSize:       16,
					Spread:         spread,
					SingleLine:     true,
				})
			})
		}, width, 64)
		tt.Advance(300 * time.Millisecond)
		early := bytes.Clone(tt.Image().Pix)
		tt.Advance(300 * time.Millisecond)
		mid := bytes.Clone(tt.Image().Pix)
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
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ui.Row(c).Fill().Background(ui.RGB(0, 0, 0)).Padding(12).Children(func() {
			c.Key("wide")
			motion.TextShimmer(c, "A wide status line spanning several hundred DIPs on software rendering", motion.TextShimmerOptions{
				Active:         true,
				Period:         motion.ShimmerPeriodFast,
				BaseColor:      ui.RGB(70, 70, 70),
				HighlightColor: ui.RGB(255, 255, 255),
				FontSize:       14,
				Spread:         1e5,
				SingleLine:     true,
			})
		})
	}, 760, 64)
	if !tt.FramePending() {
		t.Fatal("wide software TextShimmer did not stay active")
	}
	buildsBefore := builds
	prev := bytes.Clone(tt.Image().Pix)
	changed := false
	for range 4 {
		tt.Advance(200 * time.Millisecond)
		if !bytes.Equal(prev, tt.Image().Pix) {
			changed = true
		}
		prev = bytes.Clone(tt.Image().Pix)
	}
	if !changed {
		t.Fatal("wide software TextShimmer did not animate")
	}
	if builds != buildsBefore {
		t.Fatalf("wide software TextShimmer rebuilt %d times during sweep", builds-buildsBefore)
	}
}
