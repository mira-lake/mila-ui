package progressring_test

import (
	"bytes"
	"fmt"
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/progressring"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func ringScheduled(h *testkit.Harness) bool {
	return h.Animating() || h.FrameRequested() || h.Timers() > 0
}

func assertRingSettled(t *testing.T, h *testkit.Harness) {
	t.Helper()
	if ringScheduled(h) {
		t.Fatalf("expected immediate stop: timers=%d animating=%t requested=%t", h.Timers(), h.Animating(), h.FrameRequested())
	}
	snap := bytes.Clone(h.Image().Pix)
	h.AssertBudget("progressring idle", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero, Painted: testkit.Zero}, func() {
		h.Advance(time.Second)
	})
	if ringScheduled(h) || !bytes.Equal(snap, h.Image().Pix) {
		t.Fatalf("progressring stayed active while idle: scheduled=%v changed=%v", ringScheduled(h), !bytes.Equal(snap, h.Image().Pix))
	}
}

func TestProgressRingSizesAndSemantics(t *testing.T) {
	cases := []struct {
		size float32
		want float32
	}{
		{progressring.Small, 20},
		{progressring.Medium, 24},
		{progressring.Large, 28},
		{progressring.XLarge, 36},
		{0, 28},
		{-10, 28},
		{float32(math.NaN()), 28},
		{float32(math.Inf(1)), 28},
		{8, 16},
		{96, 64},
	}
	for _, tc := range cases {
		h := testkit.New(t, func() {
			progressring.Ring(5, 3, progressring.Options{
				InProgress: func() int { return 1 },
				Size:       tc.size,
				Center:     prop.Str("3"),
				Label:      prop.Str("Plan progress"),
			})
		}, testkit.WithSize(120, 120))
		n := h.MustAccessByRole(ui.RoleMeter, "Plan progress")
		if n.Bounds.W != tc.want || n.Bounds.H != tc.want {
			t.Fatalf("size %v: bounds=%+v want=%v", tc.size, n.Bounds, tc.want)
		}
		if n.Min != 0 || n.Max != 5 || n.Now != 3 || n.Value != "3 / 5" {
			t.Fatalf("unexpected meter range/value: min=%v max=%v now=%v value=%q", n.Min, n.Max, n.Now, n.Value)
		}
		if h.HasText("3") != (tc.want >= 22) {
			t.Fatalf("size %v (resolved %v): center text visibility mismatch", tc.size, tc.want)
		}
		h.Key(0, ui.KeyTab)
		if h.Focused("Plan progress") {
			t.Fatal("progress ring became a keyboard focus stop")
		}
	}

	hZero := testkit.New(t, func() {
		progressring.Ring(0, 0, progressring.Options{Label: prop.Str("Empty plan")})
	}, testkit.WithSize(80, 80))
	hZero.MustAccessByRole(ui.RoleGroup, "Empty plan")

	// Default localized label updates cleanly on locale switch.
	hDefault := testkit.New(t, func() {
		progressring.Ring(4, 2, progressring.Options{})
	}, testkit.WithSize(80, 80))
	hDefault.SetLocale("en")
	hDefault.MustAccessByRole(ui.RoleMeter, "Progress")
	hDefault.SetLocale("zh-Hans")
	hDefault.MustAccessByRole(ui.RoleMeter, "进度")
}

func TestProgressRingCountBoundsAndSegmentThresholds(t *testing.T) {
	total := ui.NewSignal(7)
	completed := ui.NewSignal(-1)
	inProgress := ui.NewSignal(math.MaxInt)
	maxSegs := ui.NewSignal(0)

	hSmall := testkit.New(t, func() {
		ui.DynamicOn(maxSegs.Get, func(ms int) {
			progressring.Ring(total.Get, completed.Get, progressring.Options{
				Size:        18,
				InProgress:  inProgress.Get,
				MaxSegments: ms,
				StrokeWidth: float32(math.Inf(1)),
				Label:       prop.Str("Plan"),
			})
		})
	}, testkit.WithSize(80, 80), testkit.WithReduceMotion(true))
	hSmall.SetLocale("en")
	n := hSmall.MustAccessByRole(ui.RoleMeter, "Plan")
	if n.Now != 0 || n.Value != "0 / 7" {
		t.Fatalf("negative completion did not clamp to zero: node=%+v", n)
	}
	smallArc := bytes.Clone(hSmall.Image().Pix)
	maxSegs.Set(1)
	inProgress.Set(7)
	hSmall.Frame()
	if !bytes.Equal(smallArc, hSmall.Image().Pix) {
		t.Fatal("18-DIP ring did not fall back above six segments or clamp the active count")
	}

	medTotal := ui.NewSignal(8)
	medDone := ui.NewSignal(4)
	medMax := ui.NewSignal(0)
	hMed := testkit.New(t, func() {
		ui.DynamicOn(medMax.Get, func(ms int) {
			progressring.Ring(medTotal.Get, medDone.Get, progressring.Options{
				Size:        22,
				MaxSegments: ms,
				Label:       prop.Str("Plan"),
			})
		})
	}, testkit.WithSize(80, 80), testkit.WithReduceMotion(true))
	mediumSegments := bytes.Clone(hMed.Image().Pix)
	medMax.Set(1)
	hMed.Frame()
	if bytes.Equal(mediumSegments, hMed.Image().Pix) {
		t.Fatal("22-DIP ring did not retain eight default segments")
	}

	medDone.Set(math.MaxInt)
	medTotal.Set(math.MaxInt - 1)
	hMed.Frame()
	boundedArc := bytes.Clone(hMed.Image().Pix)
	medMax.Set(math.MaxInt)
	hMed.Frame()
	n = hMed.MustAccessByRole(ui.RoleMeter, "Plan")
	want := fmt.Sprintf("%d / %d", math.MaxInt-1, math.MaxInt-1)
	if n.Min != 0 || n.Now != float64(math.MaxInt-1) || n.Max != float64(math.MaxInt-1) || strings.ReplaceAll(n.Value, ",", "") != want {
		t.Fatalf("out-of-range counts damaged meter semantics: node=%+v, want value %q", n, want)
	}
	if !bytes.Equal(boundedArc, hMed.Image().Pix) || ringScheduled(hMed) {
		t.Fatal("an oversized segment request did not fall back to a settled arc")
	}
}

func TestProgressRingDiscreteAndContinuousModes(t *testing.T) {
	render := func(total, done, active int, mode theme.AppearanceMode) []byte {
		h := testkit.New(t, func() {
			var inProg func() int
			if active != 0 {
				inProg = func() int { return active }
			}
			progressring.Ring(total, done, progressring.Options{
				InProgress: inProg,
				Size:       progressring.Large,
			})
		}, testkit.WithSize(60, 60), testkit.WithMode(mode))
		if want := active > 0; ringScheduled(h) != want {
			t.Fatalf("active=%d: initial mount scheduled=%v, want %v", active, ringScheduled(h), want)
		}
		return bytes.Clone(h.Image().Pix)
	}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		// Single item is unbroken, whereas 2+ items keep discrete notches even at 100%.
		one := render(1, 1, 0, mode)
		twoPartial := render(2, 1, 0, mode)
		twoDone := render(2, 2, 0, mode)
		fiveDone := render(5, 5, 0, mode)
		if bytes.Equal(one, twoPartial) {
			t.Fatalf("%s: 1-item solid ring matched partially completed 2-segment ring", mode)
		}
		if bytes.Equal(one, twoDone) || bytes.Equal(one, fiveDone) {
			t.Fatalf("%s: 100%% completed segmented ring collapsed into unbroken 1-item circle", mode)
		}

		// 5 items with 3 done differs from 5 items with 2 done and from 5 items with 3 done + 1 active.
		five2 := render(5, 2, 0, mode)
		five3 := render(5, 3, 0, mode)
		five3Active := render(5, 3, 1, mode)
		if bytes.Equal(five2, five3) || bytes.Equal(five3, five3Active) {
			t.Fatalf("%s: segmented progress did not reflect completed/in-progress counts", mode)
		}

		// > 8 items falls back smoothly to a continuous progress ring.
		twelve0 := render(12, 0, 0, mode)
		twelve6 := render(12, 6, 0, mode)
		twelve12 := render(12, 12, 0, mode)
		if bytes.Equal(twelve0, twelve6) || bytes.Equal(twelve6, twelve12) {
			t.Fatalf("%s: continuous fallback did not reflect ratio", mode)
		}
	}
}

func TestProgressRingTransitionsAndReducedMotion(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		t.Run(fmt.Sprintf("reduced=%t", reduced), func(t *testing.T) {
			done := ui.NewSignal(2)
			h := testkit.New(t, func() {
				theme.WithReducedMotion(ui.NewSignal(reduced), func() {
					progressring.Ring(5, done.Get, progressring.Options{
						Size:   progressring.Large,
						Center: prop.Str("2"),
					})
				})
			}, testkit.WithSize(80, 80), testkit.WithMode(theme.AppearanceDark))
			if ringScheduled(h) {
				t.Fatal("initial mount left scheduled frames")
			}

			done.Set(3)
			h.Frame()
			if reduced {
				if ringScheduled(h) {
					t.Fatal("reduced motion queued animation frames")
				}
				return
			}
			if !ringScheduled(h) {
				t.Fatal("state change did not animate")
			}
			mid := bytes.Clone(h.Image().Pix)
			h.AssertBudget("progressring transition paint-only", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
				h.Advance(90 * time.Millisecond)
			})
			if bytes.Equal(mid, h.Image().Pix) {
				t.Fatal("progress ring did not advance mid-transition")
			}
			h.Advance(250 * time.Millisecond)
			assertRingSettled(t, h)
		})
	}
}

func TestProgressRingClearsOnEmpty(t *testing.T) {
	total := ui.NewSignal(0)
	completed := ui.NewSignal(0)
	inProgress := ui.NewSignal(0)
	h := testkit.New(t, func() {
		progressring.Ring(total.Get, completed.Get, progressring.Options{
			InProgress: inProgress.Get,
			Label:      prop.Str("Plan"),
		})
	}, testkit.WithSize(80, 80))
	empty := bytes.Clone(h.Image().Pix)

	total.Set(12)
	completed.Set(6)
	inProgress.Set(2)
	h.Frame()
	h.Advance(250 * time.Millisecond)
	if bytes.Equal(empty, h.Image().Pix) {
		t.Fatal("nonempty ring never showed progress")
	}

	total.Set(-1)
	h.Frame()
	if !bytes.Equal(empty, h.Image().Pix) {
		t.Fatal("empty ring retained progress paint")
	}
	assertRingSettled(t, h)
	h.MustAccessByRole(ui.RoleGroup, "Plan")
}

func TestProgressRingContinuousReentry(t *testing.T) {
	total := ui.NewSignal(12)
	completed := ui.NewSignal(2)
	h := testkit.New(t, func() {
		progressring.Ring(total.Get, completed.Get, progressring.Options{
			Size: 24,
		})
	}, testkit.WithSize(80, 80))

	// When entering the continuous arc from a segmented ring, its first frame
	// starts from the progress shown in the preceding split ring.
	total.Set(6)
	completed.Set(4)
	h.Frame()
	h.Advance(time.Second)

	total.Set(12)
	completed.Set(10)
	h.Frame()

	from := testkit.New(t, func() {
		progressring.Ring(12, 8, progressring.Options{Size: 24})
	}, testkit.WithSize(80, 80))
	if !bytes.Equal(from.Image().Pix, h.Image().Pix) || !ringScheduled(h) {
		t.Fatal("continuous reentry did not animate from the preceding ring's 4/6 progress")
	}
	h.Advance(250 * time.Millisecond)
	settled := testkit.New(t, func() {
		progressring.Ring(12, 10, progressring.Options{Size: 24})
	}, testkit.WithSize(80, 80))
	if !bytes.Equal(settled.Image().Pix, h.Image().Pix) {
		t.Fatal("continuous reentry did not settle at 10/12")
	}
	assertRingSettled(t, h)
}

func TestProgressRingStrokeGeometry(t *testing.T) {
	total := ui.NewSignal(6)
	completed := ui.NewSignal(6)
	maxSegs := ui.NewSignal(0)
	reduced := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			theme.WithReducedMotion(reduced, func() {
				ui.DynamicOn(maxSegs.Get, func(ms int) {
					progressring.Ring(total.Get, completed.Get, progressring.Options{
						Size:        16,
						MaxSegments: ms,
						StrokeWidth: 40,
						Label:       prop.Str("Plan"),
					})
				})
			})
		})
	}, testkit.WithSize(80, 80))
	thick := bytes.Clone(h.Image().Pix)
	maxSegs.Set(1)
	h.Frame()
	if !bytes.Equal(thick, h.Image().Pix) {
		t.Error("thick stroke painted segments whose round caps close the gaps")
	}

	// The partial arc, the track and a solid ring share the same outer edge.
	reduced.Set(true)
	for _, counts := range [][2]int{{12, 0}, {12, 3}, {12, 12}, {1, 1}} {
		total.Set(counts[0])
		completed.Set(counts[1])
		h.Frame()
		n := h.MustAccessByRole(ui.RoleMeter, "Plan")
		x, y := int(n.Bounds.X+n.Bounds.W/2), int(n.Bounds.Y+n.Bounds.H)-1
		img := h.Image()
		if img.RGBAAt(x, y) == img.RGBAAt(x, y+1) {
			t.Errorf("%d/%d: stroke does not reach the ring's outer edge", counts[1], counts[0])
		}
	}
}

func TestProgressRingCenterKeepsDirectionAndPurePaint(t *testing.T) {
	center := ui.NewSignal("8")
	completed := ui.NewSignal(3)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			progressring.Ring(5, completed.Get, progressring.Options{
				Size:   64,
				Center: center.Get,
			})
		})
	}, testkit.WithSize(80, 80))

	refCenter := ui.NewSignal("8")
	refVal := ui.NewSignal(3.0)
	refAnim := ui.Animation{Duration: 200 * time.Millisecond}
	ref := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Box().Style(s.Width(64), s.Height(64), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				motion.NumericText(refCenter, refVal, motion.NumericOptions{Animation: &refAnim}).Style(
					s.FontSize(16),
					s.FontWeight(s.Semibold),
					s.TextColor(func() s.Color { return tok.Get().Text.Primary }),
					s.SingleLine(true),
				)
			})
		})
	}, testkit.WithSize(80, 80))

	center.Set("1")
	completed.Set(1)
	refCenter.Set("1")
	refVal.Set(1)
	h.Frame()
	ref.Frame()

	h.AssertBudget("center roll paint-only", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		h.Advance(80 * time.Millisecond)
	})
	ref.Advance(80 * time.Millisecond)

	img, want := h.Image(), ref.Image()
	for y := 22; y < 58; y++ {
		for x := 28; x < 52; x++ {
			if img.RGBAAt(x, y) != want.RGBAAt(x, y) {
				t.Fatalf("center transition diverged from NumericText reference at (%d, %d)", x, y)
			}
		}
	}
}

func TestProgressRingUnmountStopsFrames(t *testing.T) {
	show := ui.NewSignal(true)
	completed := ui.NewSignal(2)
	h := testkit.New(t, func() {
		ui.Row().Children(func() {
			ui.Show(show, func() {
				progressring.Ring(12, completed.Get, progressring.Options{
					Label: prop.Str("Changing"),
				})
			})
			progressring.Ring(5, 1, progressring.Options{Label: prop.Str("Neighbor")})
		})
	}, testkit.WithSize(80, 80))

	completed.Set(8)
	h.Frame()
	h.Advance(60 * time.Millisecond)
	if !ringScheduled(h) {
		t.Fatal("continuous ring did not animate before unmount")
	}
	show.Set(false)
	h.Frame()
	assertRingSettled(t, h)
	if _, ok := h.AccessByRole(ui.RoleMeter, "Changing"); ok {
		t.Fatal("unmounted ring retained accessibility")
	}
	completed.Set(5)
	show.Set(true)
	h.Frame()
	changing := h.MustAccessByRole(ui.RoleMeter, "Changing")
	neighbor := h.MustAccessByRole(ui.RoleMeter, "Neighbor")
	if changing.Now != 5 || neighbor.Now != 1 || ringScheduled(h) {
		t.Fatal("remount resumed old motion or changed neighbor")
	}
}

func TestProgressRingSingleItemActiveToComplete(t *testing.T) {
	completed := ui.NewSignal(0)
	h := testkit.New(t, func() {
		progressring.Ring(1, completed.Get, progressring.Options{
			Size:        32,
			StrokeWidth: 8,
			InProgress:  func() int { return 1 },
			Color:       func() s.Color { return s.RGB(255, 0, 0) },
			Label:       prop.Str("Plan"),
		})
	}, testkit.WithSize(80, 80), testkit.WithMode(theme.AppearanceDark))
	n := h.MustAccessByRole(ui.RoleMeter, "Plan")
	x, y := int(n.Bounds.X+n.Bounds.W/2), int(n.Bounds.Y)+6
	initial := h.Image().RGBAAt(x, y).R
	completed.Set(1)
	h.Frame()
	h.Advance(33 * time.Millisecond)
	if got := h.Image().RGBAAt(x, y).R; got < initial {
		t.Fatalf("ring darkened on completion: red %d -> %d", initial, got)
	}
}

func TestProgressRingCenterTransitionAndReducedMotionReentry(t *testing.T) {
	center := ui.NewSignal("3")
	completed := ui.NewSignal(3)
	h := testkit.New(t, func() {
		progressring.Ring(5, completed.Get, progressring.Options{
			Center: center.Get,
			Size:   progressring.XLarge,
		})
	}, testkit.WithSize(80, 80))

	center.Set("2")
	completed.Set(2)
	h.Frame()
	h.Advance(100 * time.Millisecond)
	if !ringScheduled(h) {
		t.Fatal("value change did not start a transition")
	}
	center.Set("1")
	completed.Set(1)
	h.SetReduceMotion(true)
	h.Frame()
	assertRingSettled(t, h)
	reduced := bytes.Clone(h.Image().Pix)
	h.SetReduceMotion(false)
	h.Frame()
	if !bytes.Equal(reduced, h.Image().Pix) || ringScheduled(h) {
		t.Fatal("restoring motion replayed text from before reduced motion")
	}

	center.Set("2")
	completed.Set(2)
	h.Frame()
	h.Advance(240 * time.Millisecond)
	assertRingSettled(t, h)
}

func TestProgressRingSemanticArcsAcrossAppearancesAndLiveSwitch(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/high-contrast=%t", mode, hc), func(t *testing.T) {
				tok := theme.Resolve(mode, hc)
				total := ui.NewSignal(1)
				completed := ui.NewSignal(0)
				inProgress := ui.NewSignal(0)
				colSig := ui.NewSignal(s.Transparent)

				h := testkit.New(t, func() {
					ui.Box().Style(
						s.Width(s.Fill), s.Height(s.Fill),
						s.Align(s.Center), s.Justify(s.Center),
						s.Background(tok.Surface.Canvas),
					).Children(func() {
						progressring.Ring(total.Get, completed.Get, progressring.Options{
							Size:        progressring.Small,
							StrokeWidth: 3,
							InProgress:  inProgress.Get,
							Color:       colSig.Get,
							Label:       prop.Str("Progress"),
						})
					})
				}, testkit.WithSize(72, 72), testkit.WithMode(mode), testkit.WithHighContrast(hc), testkit.WithReduceMotion(true))

				node := h.MustAccessByRole(ui.RoleMeter, "Progress")
				b := node.Bounds
				x, y := int(b.X+b.W)-2, int(b.Y+b.H/2)
				minTrackContrast := 2.5
				if hc {
					minTrackContrast = 3.0
				}
				assertPaint := func(state string, want s.Color) s.Color {
					t.Helper()
					got := h.Image().RGBAAt(x, y)
					if got != (color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}) {
						t.Errorf("%d steps, %s paint = %v, want %v", total.Peek(), state, got, want)
					}
					return s.RGB(got.R, got.G, got.B)
				}
				for _, steps := range []int{1, 3, 12} {
					total.Set(steps)
					completed.Set(0)
					inProgress.Set(0)
					colSig.Set(s.Transparent)
					h.Frame()
					track := assertPaint("empty track", tok.Progress.Track)

					inProgress.Set(steps)
					h.Frame()
					active := assertPaint("active arc", tok.Progress.ActiveDim)

					completed.Set(steps)
					h.Frame()
					complete := assertPaint("completed arc", tok.Progress.Active)

					trackCR := theme.ContrastRatio(track, tok.Surface.Canvas)
					activeCR := theme.ContrastRatio(active, tok.Surface.Canvas)
					completeCR := theme.ContrastRatio(complete, tok.Surface.Canvas)
					if !(completeCR > activeCR && activeCR > trackCR) {
						t.Errorf("%d steps: expected contrast hierarchy complete > active > track on canvas, got complete=%.2f active=%.2f track=%.2f",
							steps, completeCR, activeCR, trackCR)
					}
					if sep := theme.ContrastRatio(complete, active); sep < 1.3 {
						t.Errorf("%d steps: completed vs active separation too weak = %.2f:1", steps, sep)
					}
					for _, arc := range []s.Color{active, complete} {
						if ratio := theme.ContrastRatio(arc, tok.Surface.Canvas); ratio < theme.ContrastNonText {
							t.Errorf("%d steps, arc contrast on canvas = %.2f:1", steps, ratio)
						}
						if ratio := theme.ContrastRatio(arc, track); ratio < minTrackContrast {
							t.Errorf("%d steps, arc contrast against track = %.2f:1", steps, ratio)
						}
					}
					hostCol := s.Hex("#bc3276")
					colSig.Set(hostCol)
					h.Frame()
					assertPaint("host color", hostCol)

					completed.Set(0)
					inProgress.Set(steps)
					h.Frame()
					assertPaint("custom active arc", track.Mix(hostCol, .76))
				}
			})
		}
	}

	// Live theme switch + scoped WithTokens subtree.
	darkTok := theme.Resolve(theme.AppearanceDark, false)
	h := testkit.New(t, func() {
		ui.Row().Style(s.Gap(8), s.Padding(8)).Children(func() {
			progressring.Ring(1, 0, progressring.Options{
				Size: progressring.Small, StrokeWidth: 3, Label: prop.Str("Root"),
			})
			theme.WithTokens(ui.NewSignal(darkTok), func() {
				progressring.Ring(1, 0, progressring.Options{
					Size: progressring.Small, StrokeWidth: 3, Label: prop.Str("Scoped"),
				})
			})
		})
	}, testkit.WithSize(100, 60), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	rootNode := h.MustAccessByRole(ui.RoleMeter, "Root")
	scopedNode := h.MustAccessByRole(ui.RoleMeter, "Scoped")
	rx, ry := int(rootNode.Bounds.X+rootNode.Bounds.W)-2, int(rootNode.Bounds.Y+rootNode.Bounds.H/2)
	sx, sy := int(scopedNode.Bounds.X+scopedNode.Bounds.W)-2, int(scopedNode.Bounds.Y+scopedNode.Bounds.H/2)
	rootLight := h.Image().RGBAAt(rx, ry)
	scopedInitial := h.Image().RGBAAt(sx, sy)
	if rootLight == scopedInitial {
		t.Fatalf("scoped dark ring matched root light ring: %v", rootLight)
	}
	h.SetMode(theme.AppearanceBlack)
	rootBlack := h.Image().RGBAAt(rx, ry)
	scopedAfter := h.Image().RGBAAt(sx, sy)
	if rootBlack == rootLight {
		t.Fatalf("root ring ignored live theme switch: %v", rootBlack)
	}
	if scopedAfter != scopedInitial {
		t.Fatalf("scoped ring changed on root theme switch: %v -> %v", scopedInitial, scopedAfter)
	}
}

func TestProgressRingActiveBreathingAndSettling(t *testing.T) {
	inProgress := ui.NewSignal(1)
	h := testkit.New(t, func() {
		progressring.Ring(5, 2, progressring.Options{
			InProgress: inProgress.Get,
			Size:       progressring.Large,
			Center:     prop.Str("2"),
		})
	}, testkit.WithSize(80, 80), testkit.WithMode(theme.AppearanceDark))

	if !ringScheduled(h) {
		t.Fatal("in-progress ring did not schedule paint-only breathing")
	}
	before := bytes.Clone(h.Image().Pix)
	h.AssertBudget("progressring breathing paint-only", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		h.Advance(550 * time.Millisecond)
		if bytes.Equal(before, h.Image().Pix) {
			h.Advance(550 * time.Millisecond)
		}
	})
	if bytes.Equal(before, h.Image().Pix) {
		t.Fatal("in-progress ring pixels stayed static during breathing")
	}

	inProgress.Set(0)
	h.Frame()
	h.Advance(350 * time.Millisecond)
	assertRingSettled(t, h)

	for _, system := range []bool{false, true} {
		hReduced := testkit.New(t, func() {
			theme.WithReducedMotion(ui.NewSignal(!system), func() {
				progressring.Ring(5, 2, progressring.Options{
					InProgress: func() int { return 1 },
				})
			})
		}, testkit.WithSize(80, 80), testkit.WithReduceMotion(system))
		assertRingSettled(t, hReduced)
	}

	hOffscreen := testkit.New(t, func() {
		ui.ScrollView().Style(s.Width(60), s.Height(40)).Children(func() {
			ui.Box().Style(s.Height(200), s.NoShrink(true))
			progressring.Ring(5, 2, progressring.Options{
				InProgress: func() int { return 1 },
			})
		})
	}, testkit.WithSize(60, 40))
	assertRingSettled(t, hOffscreen)
}

func TestProgressRingBreathingContrastWindowActiveAndTroughCompletion(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/hc=%t", mode, hc), func(t *testing.T) {
				tok := theme.Resolve(mode, hc)
				colSig := ui.NewSignal(s.Transparent)
				h := testkit.New(t, func() {
					ui.Box().Style(
						s.Width(s.Fill), s.Height(s.Fill),
						s.Align(s.Center), s.Justify(s.Center),
						s.Background(tok.Surface.Raised),
					).Children(func() {
						progressring.Ring(1, 0, progressring.Options{
							Size:        progressring.Small,
							StrokeWidth: 3,
							InProgress:  func() int { return 1 },
							Color:       colSig.Get,
							Label:       prop.Str("Breathing"),
						})
					})
				}, testkit.WithSize(72, 72), testkit.WithMode(mode), testkit.WithHighContrast(hc))

				node := h.MustAccessByRole(ui.RoleMeter, "Breathing")
				x, y := int(node.Bounds.X+node.Bounds.W)-2, int(node.Bounds.Y+node.Bounds.H/2)
				minBgCR := 99.0
				minTrackCR := 99.0
				maxBgCR := 0.0
				for range 30 {
					px := h.Image().RGBAAt(x, y)
					col := s.RGB(px.R, px.G, px.B)
					bgCR := theme.ContrastRatio(col, tok.Surface.Raised)
					if bgCR < minBgCR {
						minBgCR = bgCR
					}
					if bgCR > maxBgCR {
						maxBgCR = bgCR
					}
					if trCR := theme.ContrastRatio(col, tok.Progress.Track); trCR < minTrackCR {
						minTrackCR = trCR
					}
					h.Advance(50 * time.Millisecond)
				}
				completeBgCR := theme.ContrastRatio(tok.Progress.Active, tok.Surface.Raised)
				trackBgCR := theme.ContrastRatio(tok.Progress.Track, tok.Surface.Raised)
				if minBgCR < 3.0 {
					t.Errorf("breathing trough contrast on Raised = %.2f:1, want >= 3.0:1", minBgCR)
				}
				if minBgCR <= trackBgCR {
					t.Errorf("breathing trough fell to track on Raised: trough=%.2f:1 track=%.2f:1", minBgCR, trackBgCR)
				}
				if maxBgCR+0.5 >= completeBgCR {
					t.Errorf("breathing peak encroached on completed prominence on Raised: peak=%.2f:1 complete=%.2f:1", maxBgCR, completeBgCR)
				}
				if hc && minTrackCR < 3.0 {
					t.Errorf("HC breathing trough contrast vs Track = %.2f:1, want >= 3.0:1", minTrackCR)
				}
				if maxBgCR <= minBgCR+0.5 {
					t.Errorf("breathing produced negligible contrast swing: min=%.2f max=%.2f", minBgCR, maxBgCR)
				}

				// Custom host Color retains meaningful caller weight and chroma at trough
				// while staying below the full completed color at peak.
				colSig.Set(tok.Accent.Rose.Mark)
				h.Frame()
				minCustomBgCR := 99.0
				maxCustomBgCR := 0.0
				minChroma := 255
				for range 30 {
					px := h.Image().RGBAAt(x, y)
					col := s.RGB(px.R, px.G, px.B)
					bgCR := theme.ContrastRatio(col, tok.Surface.Raised)
					if bgCR < minCustomBgCR {
						minCustomBgCR = bgCR
					}
					if bgCR > maxCustomBgCR {
						maxCustomBgCR = bgCR
					}
					chroma := int(max(px.R, max(px.G, px.B)) - min(px.R, min(px.G, px.B)))
					if chroma < minChroma {
						minChroma = chroma
					}
					h.Advance(50 * time.Millisecond)
				}
				customDoneBgCR := theme.ContrastRatio(tok.Accent.Rose.Mark, tok.Surface.Raised)
				if minCustomBgCR < 2.2 || minChroma < 24 {
					t.Errorf("custom Color trough washed out: minBgCR=%.2f:1 minChroma=%d", minCustomBgCR, minChroma)
				}
				if maxCustomBgCR <= minCustomBgCR+0.2 || maxCustomBgCR >= customDoneBgCR {
					t.Errorf("custom Color breathing out of bounds: min=%.2f max=%.2f complete=%.2f", minCustomBgCR, maxCustomBgCR, customDoneBgCR)
				}
			})
		}
	}

	// Window inactive pauses breathing; active resumes; settling from trough
	// starts from the visible trough shade on both cancellation and completion.
	inProgress := ui.NewSignal(1)
	completed := ui.NewSignal(0)
	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Box().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Align(s.Center), s.Justify(s.Center),
			s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
		).Children(func() {
			progressring.Ring(1, completed.Get, progressring.Options{
				Size:        progressring.Small,
				StrokeWidth: 3,
				InProgress:  inProgress.Get,
				Label:       prop.Str("Lifecycle"),
			})
		})
	}, testkit.WithSize(72, 72), testkit.WithMode(theme.AppearanceDark))
	node := h.MustAccessByRole(ui.RoleMeter, "Lifecycle")
	x, y := int(node.Bounds.X+node.Bounds.W)-2, int(node.Bounds.Y+node.Bounds.H/2)

	h.SetWindowActive(false)
	assertRingSettled(t, h)
	h.SetWindowActive(true)
	if !ringScheduled(h) {
		t.Fatal("restoring active window did not resume breathing")
	}

	darkTok := theme.Resolve(theme.AppearanceDark, false)
	advanceToTrough := func() uint8 {
		t.Helper()
		var troughR uint8 = 255
		for range 35 {
			px := h.Image().RGBAAt(x, y)
			if px.R < troughR {
				troughR = px.R
			}
			if px.R <= darkTok.Progress.Complete.R+6 {
				break
			}
			h.Advance(50 * time.Millisecond)
		}
		if troughR > darkTok.Progress.Complete.R+10 {
			t.Fatalf("did not reach breathing trough: minR=%d troughTargetR=%d", troughR, darkTok.Progress.Complete.R)
		}
		return h.Image().RGBAAt(x, y).R
	}

	// Cancelling InProgress at trough fades smoothly down to track without flashing bright.
	beforeCancelR := advanceToTrough()
	inProgress.Set(0)
	h.Frame()
	for step := range 8 {
		gotR := h.Image().RGBAAt(x, y).R
		if gotR > beforeCancelR+2 {
			t.Fatalf("cancelling at trough flashed bright at step %d: R=%d > before=%d (trough=%d, peak=%d)",
				step, gotR, beforeCancelR, darkTok.Progress.Complete.R, darkTok.Progress.ActiveDim.R)
		}
		h.Advance(40 * time.Millisecond)
	}
	assertRingSettled(t, h)

	// Completing at trough holds the trough shade on frame 0 and advances monotonically
	// up to the bold completed shade without jumping or dipping.
	inProgress.Set(1)
	h.Frame()
	h.Advance(300 * time.Millisecond)
	beforeCompleteR := advanceToTrough()
	completed.Set(1)
	inProgress.Set(0)
	h.Frame()
	prevR := h.Image().RGBAAt(x, y).R
	if prevR > beforeCompleteR+2 || prevR+2 < beforeCompleteR {
		t.Fatalf("completing at trough jumped on initial frame: frame0R=%d before=%d (peak=%d, complete=%d)",
			prevR, beforeCompleteR, darkTok.Progress.ActiveDim.R, darkTok.Progress.Active.R)
	}
	for step := 1; step <= 8; step++ {
		h.Advance(40 * time.Millisecond)
		gotR := h.Image().RGBAAt(x, y).R
		if gotR+2 < prevR || gotR > darkTok.Progress.Active.R+2 {
			t.Fatalf("completing at trough non-monotonic at step %d: R=%d prev=%d complete=%d",
				step, gotR, prevR, darkTok.Progress.Active.R)
		}
		prevR = gotR
	}
	if prevR != darkTok.Progress.Active.R {
		t.Fatalf("completing at trough settled at R=%d, want %d", prevR, darkTok.Progress.Active.R)
	}
}

func TestProgressRingSegmentedHierarchyCompletedStrongestActiveMiddle(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			tok := theme.Resolve(mode, false)
			h := testkit.New(t, func() {
				ui.Box().Style(
					s.Width(s.Fill), s.Height(s.Fill),
					s.Align(s.Center), s.Justify(s.Center),
					s.Background(tok.Surface.Canvas),
				).Children(func() {
					progressring.Ring(5, 3, progressring.Options{
						InProgress:  func() int { return 1 },
						Size:        progressring.XLarge,
						StrokeWidth: 4,
						Label:       prop.Str("Steps"),
					})
				})
			}, testkit.WithSize(80, 80), testkit.WithMode(mode), testkit.WithReduceMotion(true))

			node := h.MustAccessByRole(ui.RoleMeter, "Steps")
			cx := float64(node.Bounds.X + node.Bounds.W/2)
			cy := float64(node.Bounds.Y + node.Bounds.H/2)
			rad := float64(node.Bounds.W-4) / 2
			img := h.Image()
			sampleSeg := func(i int) s.Color {
				angle := -math.Pi/2 + (float64(i)+0.5)*2*math.Pi/5
				sx := int(math.Round(cx + rad*math.Cos(angle)))
				sy := int(math.Round(cy + rad*math.Sin(angle)))
				px := img.RGBAAt(sx, sy)
				return s.RGB(px.R, px.G, px.B)
			}

			doneCR := theme.ContrastRatio(sampleSeg(0), tok.Surface.Canvas)
			for i := 1; i < 3; i++ {
				if sampleSeg(i) != sampleSeg(0) {
					t.Fatalf("completed segments 0 and %d differed: %v vs %v", i, sampleSeg(0), sampleSeg(i))
				}
			}
			activeCol := sampleSeg(3)
			trackCol := sampleSeg(4)
			activeCR := theme.ContrastRatio(activeCol, tok.Surface.Canvas)
			trackCR := theme.ContrastRatio(trackCol, tok.Surface.Canvas)
			if !(doneCR > activeCR && activeCR > trackCR) {
				t.Fatalf("3/5+1 segment contrast ordering broken: done=%.2f active=%.2f track=%.2f", doneCR, activeCR, trackCR)
			}
		})
	}
}

func TestProgressRingOffscreenHiddenInactiveCenterNumericStaysIdle(t *testing.T) {
	// 1. Initially scrolled offscreen: continuous updates to Completed + Center
	// must NOT wake a window frame loop; scrolling into view later resumes rolling.
	completed := ui.NewSignal(1)
	center := ui.NewSignal("1")
	spacerH := ui.NewSignal(float32(220))
	h := testkit.New(t, func() {
		ui.ScrollView().Style(s.Width(100), s.Height(60)).Children(func() {
			ui.Box().Style(s.Height(func() s.Length { return s.Px(spacerH.Get()) }), s.NoShrink(true))
			progressring.Ring(5, completed.Get, progressring.Options{
				Size:   progressring.Large,
				Center: center.Get,
				Label:  prop.Str("Offscreen"),
			})
		})
	}, testkit.WithSize(100, 60))

	for i := 2; i <= 4; i++ {
		completed.Set(i)
		center.Set(fmt.Sprint(i))
		h.Frame()
		if h.Animating() || h.FrameRequested() {
			t.Fatalf("offscreen update %d started window frame loop: animating=%t requested=%t", i, h.Animating(), h.FrameRequested())
		}
	}
	// Scroll back into view: synced reading shows without replaying stale roll,
	// and a subsequent visible update animates cleanly.
	spacerH.Set(0)
	h.Frame()
	if !h.HasText("4") {
		t.Fatal("re-entered ring did not reflect latest synced numeral")
	}
	completed.Set(5)
	center.Set("5")
	h.Frame()
	if !ringScheduled(h) {
		t.Fatal("visible ring after re-entry did not animate center update")
	}
	h.Advance(300 * time.Millisecond)
	assertRingSettled(t, h)

	// 2. Ancestor Hidden and inactive window also suppress NumericText frame loop.
	hidden := ui.NewSignal(false)
	c2 := ui.NewSignal(1)
	t2 := ui.NewSignal("1")
	h2 := testkit.New(t, func() {
		ui.Column().Hidden(hidden).Children(func() {
			progressring.Ring(5, c2.Get, progressring.Options{
				Size:   progressring.Large,
				Center: t2.Get,
				Label:  prop.Str("Hidden"),
			})
		})
	}, testkit.WithSize(80, 80))

	hidden.Set(true)
	h2.Frame()
	c2.Set(2)
	t2.Set("2")
	h2.Frame()
	if h2.Animating() || h2.FrameRequested() {
		t.Fatalf("hidden ancestor update started frame loop: animating=%t requested=%t", h2.Animating(), h2.FrameRequested())
	}
	hidden.Set(false)
	h2.Frame()

	h2.SetWindowActive(false)
	c2.Set(3)
	t2.Set("3")
	h2.Frame()
	if h2.Animating() || h2.FrameRequested() {
		t.Fatalf("inactive window update started frame loop: animating=%t requested=%t", h2.Animating(), h2.FrameRequested())
	}
	h2.SetWindowActive(true)
	h2.Frame()
	c2.Set(4)
	t2.Set("4")
	h2.Frame()
	if !ringScheduled(h2) {
		t.Fatal("restored active window did not resume center numeric roll")
	}
	h2.Advance(300 * time.Millisecond)
	assertRingSettled(t, h2)
}

func TestProgressRingMeterToGroupClearsRangeSemantics(t *testing.T) {
	fresh := testkit.New(t, func() {
		progressring.Ring(0, 0, progressring.Options{Label: prop.Str("Plan")})
	}, testkit.WithSize(80, 80))
	wantEmpty := fresh.MustAccessByRole(ui.RoleGroup, "Plan")

	total := ui.NewSignal(5)
	completed := ui.NewSignal(3)
	h := testkit.New(t, func() {
		progressring.Ring(total.Get, completed.Get, progressring.Options{
			Label: prop.Str("Plan"),
		})
	}, testkit.WithSize(80, 80), testkit.WithReduceMotion(true))

	meter := h.MustAccessByRole(ui.RoleMeter, "Plan")
	if meter.Min != 0 || meter.Max != 5 || meter.Now != 3 {
		t.Fatalf("initial meter range = (%v, %v, %v)", meter.Min, meter.Max, meter.Now)
	}

	total.Set(0)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleMeter, "Plan"); ok {
		t.Fatal("empty ring retained RoleMeter")
	}
	gotEmpty := h.MustAccessByRole(ui.RoleGroup, "Plan")
	if gotEmpty.Min != wantEmpty.Min || gotEmpty.Max != wantEmpty.Max || gotEmpty.Now != wantEmpty.Now {
		t.Fatalf("meter->group retained stale range: got (%v, %v, %v), want fresh empty (%v, %v, %v)",
			gotEmpty.Min, gotEmpty.Max, gotEmpty.Now, wantEmpty.Min, wantEmpty.Max, wantEmpty.Now)
	}
}

func TestProgressRingUnrelatedUpdatesDoNotRestartActiveInterpolation(t *testing.T) {
	completed := ui.NewSignal(0)
	col := ui.NewSignal(s.Hex("#3366cc"))
	h := testkit.New(t, func() {
		progressring.Ring(5, completed.Get, progressring.Options{
			Size:  progressring.Large,
			Color: col.Get,
			Label: prop.Str("Plan"),
		})
	}, testkit.WithSize(80, 80))

	// Start a 180ms segment transition.
	completed.Set(3)
	h.Frame()
	if !ringScheduled(h) {
		t.Fatal("progress update did not start transition")
	}
	// Trigger unrelated ColorFunc + locale updates repeatedly mid-transition;
	// the interpolation must still finish by its original deadline.
	for i := range 3 {
		h.Advance(45 * time.Millisecond)
		if i%2 == 0 {
			col.Set(s.Hex("#cc4466"))
			h.SetLocale("en")
		} else {
			col.Set(s.Hex("#228855"))
			h.SetLocale("zh-Hans")
		}
		h.Frame()
	}
	// Total elapsed > 200ms (> 180ms segmentDuration); must already be settled!
	if ringScheduled(h) {
		t.Fatal("unrelated color/locale updates restarted active interpolation past its original deadline")
	}
}

func TestProgressRingDynamicNativeThemedAndCallerDraw(t *testing.T) {
	subTheme := ui.NewSignal(ui.LightTheme())
	callerDraws := 0
	h := testkit.New(t, func() {
		ui.Themed(subTheme).Style(s.Width(64), s.Height(64), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			progressring.Ring(1, 0, progressring.Options{
				Size:        progressring.Small,
				StrokeWidth: 3,
				Label:       prop.Str("Themed"),
			}).Draw(func(*ui.Painter, ui.Rect) {
				callerDraws++
			})
		})
	}, testkit.WithSize(72, 72), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	if callerDraws == 0 {
		t.Fatal("caller Draw did not run")
	}
	node := h.MustAccessByRole(ui.RoleMeter, "Themed")
	x, y := int(node.Bounds.X+node.Bounds.W)-2, int(node.Bounds.Y+node.Bounds.H/2)
	bgLight := h.Image().RGBAAt(2, 2)
	lightTrack := h.Image().RGBAAt(x, y)
	if lightTrack == bgLight {
		t.Fatal("chaining Draw on Ring erased the ring graphic")
	}

	subTheme.Set(ui.DarkTheme())
	h.Frame()
	darkTrack := h.Image().RGBAAt(x, y)
	darkTok := theme.TokensFor(ui.DarkTheme())
	wantDark := color.RGBA{R: darkTok.Progress.Track.R, G: darkTok.Progress.Track.G, B: darkTok.Progress.Track.B, A: 255}
	if darkTrack == lightTrack || darkTrack != wantDark {
		t.Fatalf("dynamic ui.Themed Light -> Dark track = %v, want %v (light=%v)", darkTrack, wantDark, lightTrack)
	}
}

func BenchmarkProgressRingPaint(b *testing.B) {
	for _, tc := range []struct {
		name        string
		size        float32
		stroke      float32
		total       int
		maxSegments int
	}{
		{"eight-segments", progressring.Large, 0, 8, 0},
		{"twelve-explicit-segments", 64, 2, 12, 12},
		{"continuous", progressring.Large, 0, 12, 0},
	} {
		b.Run(tc.name, func(b *testing.B) {
			tt := ui.NewTester(func() {
				progressring.Ring(tc.total, 4, progressring.Options{
					Size:        tc.size,
					StrokeWidth: tc.stroke,
					InProgress:  func() int { return 1 },
					MaxSegments: tc.maxSegments,
				})
			}, 80, 80)
			defer tt.Close()
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				tt.Advance(34 * time.Millisecond)
			}
		})
	}
}

func TestProgressRingCenterFollowsPaintTheme(t *testing.T) {
	mount := func(scope *ui.Signal[*ui.Theme]) *testkit.Harness {
		return testkit.New(t, func() {
			ui.Themed(scope).Style(s.Width(64), s.Height(64)).Children(func() {
				progressring.Ring(1, 0, progressring.Options{Size: 64, Center: prop.Str("8")})
			})
		}, testkit.WithSize(64, 64), testkit.WithReduceMotion(true))
	}
	light := ui.LightTheme()
	scope := ui.NewSignal(light)
	h := mount(scope)
	for _, native := range []*ui.Theme{ui.DarkTheme(), theme.Resolve(theme.AppearanceBlack, false).Native, light} {
		ref := mount(ui.NewSignal(native))
		scope.Set(native)
		h.Frame()
		if h.Timers() != 0 || h.Animating() {
			t.Fatal("theme change started an idle animation")
		}
		// Apply the scoped ink posted by the painter.
		h.Frame()
		got, want := h.Image(), ref.Image()
		for y := 20; y < 44; y++ {
			for x := 22; x < 42; x++ {
				if got.RGBAAt(x, y) != want.RGBAAt(x, y) {
					t.Fatalf("center at (%d, %d) = %v, want %v from a fresh mount", x, y, got.RGBAAt(x, y), want.RGBAAt(x, y))
				}
			}
		}
		assertRingSettled(t, h)
	}
}

type paintSamples struct {
	ui.Reader[*theme.Tokens]
	samples []*theme.Tokens
}

func (p *paintSamples) Peek() *theme.Tokens {
	if len(p.samples) == 0 {
		return p.Reader.Peek()
	}
	next := p.samples[0]
	p.samples = p.samples[1:]
	return next
}

func TestProgressRingCenterUsesLastPaintSample(t *testing.T) {
	// Distinguish the scoped primary text from the native theme's ink.
	base := *theme.Resolve(theme.AppearanceLight, false)
	base.Text.Primary = base.Accent.Rose.Mark
	source := &paintSamples{Reader: ui.NewSignal(&base)}
	ink := ui.NewSignal(base.Progress.Complete)
	h := testkit.New(t, func() {
		theme.WithTokens(source, func() {
			progressring.Ring(1, 0, progressring.Options{
				Size: 64, Center: prop.Str("8"), Color: ink.Get,
			}).Drag("ring")
		})
	}, testkit.WithSize(180, 80), testkit.WithReduceMotion(true))
	before := bytes.Clone(h.Image().Pix)
	h.PressButton(ui.Point{X: 8, Y: 8}, 0, 1)
	// Window-level reduced motion keeps the scoped motion reader from
	// consuming the samples intended for the painter.
	// A drag paints the source and its copy before either can run a Post.
	// The first sample requires native ink, the second restores the scope.
	source.samples = []*theme.Tokens{theme.Resolve(theme.AppearanceDark, false), &base}
	ink.Set(base.Progress.Active)
	to := ui.Point{X: 100, Y: 8}
	h.MoveTo(to)
	if len(source.samples) != 0 || !h.FrameRequested() {
		t.Fatalf("expected two paint samples and a pending post, remaining=%d requested=%t", len(source.samples), h.FrameRequested())
	}
	img := h.Image()
	for y := 20; y < 44; y++ {
		start := y*img.Stride + 22*4
		if !bytes.Equal(before[start:start+20*4], img.Pix[start:start+20*4]) {
			t.Fatal("the source center changed during paint")
		}
	}
	h.ReleaseButton(to, 0)
	if !bytes.Equal(before, h.Image().Pix) {
		t.Fatal("an intermediate theme replaced the final scoped center ink")
	}
	assertRingSettled(t, h)
}

func TestProgressRingCountsRecomputeZeroAllocs(t *testing.T) {
	total := ui.NewSignal(4)
	completed := ui.NewSignal(4)
	inProgress := ui.NewSignal(0)

	h := testkit.New(t, func() {
		progressring.Ring(total.Get, completed.Get, progressring.Options{
			Size:       progressring.Small,
			InProgress: inProgress.Get,
		})
	}, testkit.WithSize(64, 64), testkit.WithReduceMotion(true))
	h.Frame()
	assertRingSettled(t, h)

	// Toggle completed across clamped values (4 <-> 5 when total == 4) so the
	// ring's counts memo recomputes every iteration while resolving to equal
	// counts. Typed readers.MemoFunc must not heap-box the snapshot.
	step := 0
	if allocs := testing.AllocsPerRun(50, func() {
		step++
		if step&1 == 0 {
			completed.Set(4)
		} else {
			completed.Set(5)
		}
		h.Frame()
	}); allocs != 0 {
		t.Fatalf("progressring counts memo recompute allocated %.0f times per update, want 0", allocs)
	}
}
