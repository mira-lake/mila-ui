package progressring_test

import (
	"bytes"
	"fmt"
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/progressring"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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
		tt := ui.NewTester(func(c *ui.Context) {
			progressring.Ring(c, progressring.Options{
				Total: 5, Completed: 3, InProgress: 1,
				Size: tc.size, Center: "3", Label: "Plan progress",
			})
		}, 120, 120)
		n, ok := tt.AccessByRole(ui.RoleMeter, "Plan progress")
		if !ok || n.Bounds.W != tc.want || n.Bounds.H != tc.want {
			t.Fatalf("size %v: bounds=%+v ok=%v want=%v", tc.size, n.Bounds, ok, tc.want)
		}
		if n.Min != 0 || n.Max != 5 || n.Now != 3 || n.Value != "3 / 5" {
			t.Fatalf("unexpected meter range/value: min=%v max=%v now=%v value=%q", n.Min, n.Max, n.Now, n.Value)
		}
		if tt.HasText("3") != (tc.want >= 22) {
			t.Fatalf("size %v (resolved %v): center text visibility mismatch", tc.size, tc.want)
		}
		tt.Key(0, ui.KeyTab)
		if tt.Focused("Plan progress") {
			t.Fatal("progress ring became a keyboard focus stop")
		}
	}

	ttZero := ui.NewTester(func(c *ui.Context) {
		progressring.Ring(c, progressring.Options{Total: 0, Label: "Empty plan"})
	}, 80, 80)
	if _, ok := ttZero.AccessByRole(ui.RoleGroup, "Empty plan"); !ok {
		t.Fatal("empty progress ring missing group semantics")
	}
}

func TestProgressRingCountBoundsAndSegmentThresholds(t *testing.T) {
	o := progressring.Options{
		Size: 18, Total: 7, Completed: -1, InProgress: math.MaxInt,
		StrokeWidth: float32(math.Inf(1)), Label: "Plan", ReduceMotion: true,
	}
	tt := ui.NewTester(func(c *ui.Context) { progressring.Ring(c, o) }, 80, 80)
	tt.SetLocale("en")
	n, ok := tt.AccessByRole(ui.RoleMeter, "Plan")
	if !ok || n.Now != 0 || n.Value != "0 / 7" {
		t.Fatalf("negative completion did not clamp to zero: node=%+v", n)
	}
	smallArc := bytes.Clone(tt.Image().Pix)
	o.MaxSegments, o.InProgress = 1, o.Total
	tt.Frame()
	if !bytes.Equal(smallArc, tt.Image().Pix) {
		t.Fatal("18-DIP ring did not fall back above six segments or clamp the active count")
	}
	o.Size, o.Total, o.MaxSegments = 22, 8, 0
	tt.Frame()
	mediumSegments := bytes.Clone(tt.Image().Pix)
	o.MaxSegments = 1
	tt.Frame()
	if bytes.Equal(mediumSegments, tt.Image().Pix) {
		t.Fatal("22-DIP ring did not retain eight default segments")
	}

	o.Completed, o.Total, o.InProgress = math.MaxInt, math.MaxInt-1, math.MaxInt
	tt.Frame()
	boundedArc := bytes.Clone(tt.Image().Pix)
	o.MaxSegments = math.MaxInt
	tt.Frame()
	n, ok = tt.AccessByRole(ui.RoleMeter, "Plan")
	want := fmt.Sprintf("%d / %d", o.Total, o.Total)
	if !ok || n.Min != 0 || n.Now != float64(o.Total) || n.Max != float64(o.Total) || strings.ReplaceAll(n.Value, ",", "") != want {
		t.Fatalf("out-of-range counts damaged meter semantics: node=%+v, want value %q", n, want)
	}
	if !bytes.Equal(boundedArc, tt.Image().Pix) || tt.FramePending() {
		t.Fatal("an oversized segment request did not fall back to a settled arc")
	}
}

func TestProgressRingDiscreteAndContinuousModes(t *testing.T) {
	render := func(total, done, active int, dark bool) []byte {
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(dark))
			progressring.Ring(c, progressring.Options{
				Total: total, Completed: done, InProgress: active,
				Size: progressring.Large,
			})
		}, 60, 60)
		if want := active > 0; tt.FramePending() != want {
			t.Fatalf("active=%d: initial mount FramePending=%v, want %v", active, tt.FramePending(), want)
		}
		return bytes.Clone(tt.Image().Pix)
	}

	for _, dark := range []bool{false, true} {
		// Single item is unbroken, partially completed multi-step rings have
		// discrete notches, and 100% completion closes seamlessly without gaps.
		one := render(1, 1, 0, dark)
		twoPartial := render(2, 1, 0, dark)
		twoDone := render(2, 2, 0, dark)
		fiveDone := render(5, 5, 0, dark)
		if bytes.Equal(one, twoPartial) {
			t.Fatalf("dark=%v: 1-item solid ring matched partially completed 2-segment ring", dark)
		}
		if !bytes.Equal(one, twoDone) || !bytes.Equal(one, fiveDone) {
			t.Fatalf("dark=%v: 100%% completed segmented ring did not close into a seamless ring", dark)
		}

		// 5 items with 3 done differs from 5 items with 2 done and from 5 items with 3 done + 1 active.
		five2 := render(5, 2, 0, dark)
		five3 := render(5, 3, 0, dark)
		five3Active := render(5, 3, 1, dark)
		if bytes.Equal(five2, five3) || bytes.Equal(five3, five3Active) {
			t.Fatalf("dark=%v: segmented progress did not reflect completed/in-progress counts", dark)
		}

		// > 8 items falls back smoothly to a continuous progress ring.
		twelve0 := render(12, 0, 0, dark)
		twelve6 := render(12, 6, 0, dark)
		twelve12 := render(12, 12, 0, dark)
		if bytes.Equal(twelve0, twelve6) || bytes.Equal(twelve6, twelve12) {
			t.Fatalf("dark=%v: continuous fallback did not reflect ratio", dark)
		}
	}
}

func TestProgressRingTransitionsAndReducedMotion(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		done := 2
		builds := 0
		tt := ui.NewTester(func(c *ui.Context) {
			builds++
			c.SetTheme(theme.Theme(true))
			progressring.Ring(c, progressring.Options{
				Total: 5, Completed: done, InProgress: 0,
				Size: progressring.Large, Center: "2", ReduceMotion: reduced,
			})
		}, 80, 80)
		if tt.FramePending() {
			t.Fatal("initial mount left pending frame")
		}

		done = 3
		tt.Frame()
		if reduced {
			if tt.FramePending() {
				t.Fatal("reduced motion queued animation frames")
			}
			continue
		}
		if !tt.FramePending() {
			t.Fatal("state change did not animate")
		}
		mid := bytes.Clone(tt.Image().Pix)
		tt.Advance(90 * time.Millisecond)
		if bytes.Equal(mid, tt.Image().Pix) {
			t.Fatal("progress ring did not advance mid-transition")
		}
		tt.Advance(250 * time.Millisecond)
		if tt.FramePending() {
			t.Fatal("transition did not settle within 340ms")
		}
		settled := builds
		tt.Advance(time.Second)
		if tt.FramePending() || builds != settled {
			t.Fatalf("settled ring stayed active while idle: pending=%v builds=%d->%d", tt.FramePending(), settled, builds)
		}
	}
}

func TestProgressRingClearsOnEmpty(t *testing.T) {
	o := progressring.Options{Label: "Plan"}
	tt := ui.NewTester(func(c *ui.Context) { progressring.Ring(c, o) }, 80, 80)
	empty := bytes.Clone(tt.Image().Pix)

	o.Total, o.Completed, o.InProgress = 12, 6, 2
	tt.Frame()
	tt.Advance(250 * time.Millisecond)
	if bytes.Equal(empty, tt.Image().Pix) {
		t.Fatal("nonempty ring never showed progress")
	}

	o.Total = -1
	tt.Frame()
	if !bytes.Equal(empty, tt.Image().Pix) || tt.FramePending() {
		t.Fatal("empty ring retained progress paint or scheduled a fade of obsolete progress")
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Plan"); !ok {
		t.Fatal("empty ring did not expose group semantics")
	}
}

func TestProgressRingContinuousReentry(t *testing.T) {
	o := progressring.Options{Size: 24, Total: 12, Completed: 2}
	tt := ui.NewTester(func(c *ui.Context) { progressring.Ring(c, o) }, 80, 80)

	// The two modes have their own geometry. When entering the arc, its
	// first frame should use the progress shown in the preceding split ring.
	o.Total, o.Completed = 6, 4
	tt.Frame()
	tt.Advance(time.Second)
	o.Total, o.Completed = 12, 10
	tt.Frame()

	from := ui.NewTester(func(c *ui.Context) {
		progressring.Ring(c, progressring.Options{Size: 24, Total: 12, Completed: 8})
	}, 80, 80)
	if !bytes.Equal(from.Image().Pix, tt.Image().Pix) || !tt.FramePending() {
		t.Fatal("continuous reentry did not animate from the preceding ring's 4/6 progress")
	}
	tt.Advance(250 * time.Millisecond)
	settled := ui.NewTester(func(c *ui.Context) { progressring.Ring(c, o) }, 80, 80)
	if !bytes.Equal(settled.Image().Pix, tt.Image().Pix) || tt.FramePending() {
		t.Fatal("continuous reentry did not settle at 10/12")
	}
}

func TestProgressRingStrokeGeometry(t *testing.T) {
	o := progressring.Options{Size: 16, Total: 6, Completed: 6, StrokeWidth: 40, Label: "Plan"}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Center().Children(func() { progressring.Ring(c, o) })
	}, 80, 80)
	thick := bytes.Clone(tt.Image().Pix)
	o.MaxSegments = 1
	tt.Frame()
	if !bytes.Equal(thick, tt.Image().Pix) {
		t.Error("thick stroke painted segments whose round caps close the gaps")
	}

	// The partial arc, the track and a solid ring share the same outer edge.
	for _, counts := range [][2]int{{12, 0}, {12, 3}, {12, 12}, {1, 1}} {
		o.Total, o.Completed = counts[0], counts[1]
		o.ReduceMotion = true
		tt.Frame()
		n, _ := tt.AccessByRole(ui.RoleMeter, "Plan")
		x, y := int(n.Bounds.X+n.Bounds.W/2), int(n.Bounds.Y+n.Bounds.H)-1
		img := tt.Image()
		if img.RGBAAt(x, y) == img.RGBAAt(x, y+1) {
			t.Errorf("%d/%d: stroke does not reach the ring's outer edge", o.Completed, o.Total)
		}
	}
}

func TestProgressRingCenterKeepsDirectionDuringBuilds(t *testing.T) {
	o := progressring.Options{Size: 64, Center: "8", Total: 5, Completed: 3}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Center().Children(func() { progressring.Ring(c, o) })
	}, 80, 80)
	ref := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Center().Children(func() {
			ui.Box(c).Size(64, 64).Center().Children(func() {
				ui.Text(c, o.Center).FontSize(16).FontWeight(600).FontFeatures("tnum").SingleLine().
					ContentTransition(ui.ContentTransition{
						Numeric: true, Down: true, Animation: &ui.Animation{Duration: 200 * time.Millisecond},
					})
			})
		})
	}, 80, 80)
	o.Center, o.Completed = "1", 1
	tt.Frame()
	ref.Frame()
	tt.Advance(80 * time.Millisecond)
	ref.Advance(80 * time.Millisecond)
	img, want := tt.Image(), ref.Image()
	for y := 22; y < 58; y++ {
		for x := 28; x < 52; x++ {
			if img.RGBAAt(x, y) != want.RGBAAt(x, y) {
				t.Fatalf("rebuilding the arc changed the center transition at (%d, %d)", x, y)
			}
		}
	}
}

func TestProgressRingUnmountStopsFrames(t *testing.T) {
	show, completed := true, 2
	tt := ui.NewTester(func(c *ui.Context) {
		if show {
			c.Key("changing")
			progressring.Ring(c, progressring.Options{Total: 12, Completed: completed, Label: "Changing"})
		}
		c.Key("neighbor")
		progressring.Ring(c, progressring.Options{Total: 5, Completed: 1, Label: "Neighbor"})
	}, 80, 80)
	completed = 8
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	if !tt.FramePending() {
		t.Fatal("continuous ring did not animate before unmount")
	}
	show = false
	tt.Frame()
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleMeter, "Changing"); ok || tt.FramePending() {
		t.Fatal("unmounted ring retained accessibility or frame requests")
	}
	show = true
	completed = 5
	tt.Frame()
	changing, ok := tt.AccessByRole(ui.RoleMeter, "Changing")
	neighbor, neighborOK := tt.AccessByRole(ui.RoleMeter, "Neighbor")
	if !ok || changing.Now != 5 || !neighborOK || neighbor.Now != 1 || tt.FramePending() {
		t.Fatal("remount resumed old motion or changed the keyed neighbor")
	}
}

func TestProgressRingSingleItemActiveToComplete(t *testing.T) {
	o := progressring.Options{Size: 32, StrokeWidth: 8, Total: 1, InProgress: 1, Color: ui.RGB(255, 0, 0), Label: "Plan"}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		progressring.Ring(c, o)
	}, 80, 80)
	n, _ := tt.AccessByRole(ui.RoleMeter, "Plan")
	x, y := int(n.Bounds.X+n.Bounds.W/2), int(n.Bounds.Y)+6
	initial := tt.Image().RGBAAt(x, y).R
	o.Completed = 1
	tt.Frame()
	tt.Advance(33 * time.Millisecond)
	if got := tt.Image().RGBAAt(x, y).R; got < initial {
		t.Fatalf("ring darkened on completion: red %d -> %d", initial, got)
	}
}

func TestProgressRingCenterTransitionAndReducedMotionReentry(t *testing.T) {
	o := progressring.Options{Center: "3", Size: progressring.XLarge, Total: 5, Completed: 3}
	tt := ui.NewTester(func(c *ui.Context) { progressring.Ring(c, o) }, 80, 80)
	o.Center, o.Completed = "2", 2
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	if !tt.FramePending() {
		t.Fatal("value change did not start a transition")
	}
	o.Center, o.Completed = "1", 1
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	if tt.FramePending() {
		t.Fatal("system reduced motion did not stop an in-flight transition")
	}
	reduced := bytes.Clone(tt.Image().Pix)
	tt.SetPreferences(ui.Preferences{})
	if !bytes.Equal(reduced, tt.Image().Pix) || tt.FramePending() {
		t.Fatal("restoring motion replayed text from before reduced motion")
	}

	o.Center, o.Completed = "2", 2
	tt.Frame()
	tt.Advance(220 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("numeric text animation outlasted the documented 180–200 ms transition")
	}
}

func BenchmarkProgressRingRebuild(b *testing.B) {
	for _, tc := range []struct {
		name  string
		total int
	}{{"eight-segments", 8}, {"continuous", 12}} {
		b.Run(tc.name, func(b *testing.B) {
			tt := ui.NewTester(func(c *ui.Context) {
				progressring.Ring(c, progressring.Options{Total: tc.total, Completed: 4, InProgress: 1})
			}, 80, 80)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}

func TestProgressRingSemanticArcsAcrossAppearances(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/high-contrast=%t", mode, hc), func(t *testing.T) {
				appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: hc})
				tok := appearance.Tokens()
				o := progressring.Options{Size: progressring.Small, StrokeWidth: 3, Total: 1, Label: "Progress", ReduceMotion: true}
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(appearance.Theme)
					ui.Box(c).Fill().Center().Background(tok.Surface.Canvas).Children(func() {
						progressring.Ring(c, o)
					})
				}, 72, 72)
				node, ok := tt.AccessByRole(ui.RoleMeter, "Progress")
				if !ok {
					t.Fatal("missing progress ring")
				}
				b := node.Bounds
				x, y := int(b.X+b.W)-2, int(b.Y+b.H/2)
				minTrackContrast := 2.5
				if hc {
					minTrackContrast = 3.0
				}
				assertPaint := func(state string, want ui.Color) ui.Color {
					t.Helper()
					got := tt.Image().RGBAAt(x, y)
					if got != (color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}) {
						t.Errorf("%d steps, %s paint = %v, want %v", o.Total, state, got, want)
					}
					return ui.RGB(got.R, got.G, got.B)
				}
				for _, total := range []int{1, 3, 12} {
					o.Total, o.Completed, o.InProgress = total, 0, 0
					o.Color = ui.Transparent
					tt.Frame()
					track := assertPaint("empty track", tok.Progress.Track)
					o.InProgress = o.Total
					tt.Frame()
					active := assertPaint("active arc", tok.Progress.Active)
					o.Completed = o.Total
					tt.Frame()
					wantComplete := tok.Progress.Complete
					if !hc {
						switch mode {
						case theme.AppearanceDark:
							wantComplete = wantComplete.Mix(tok.Progress.ActiveDim, .35)
						case theme.AppearanceBlack:
							wantComplete = wantComplete.Mix(tok.Progress.ActiveDim, .42)
						}
					}
					complete := assertPaint("completed arc", wantComplete)
					for _, arc := range []ui.Color{active, complete} {
						if ratio := theme.ContrastRatio(arc, tok.Surface.Canvas); ratio < theme.ContrastNonText {
							t.Errorf("%d steps, arc contrast on canvas = %.2f:1", total, ratio)
						}
						if ratio := theme.ContrastRatio(arc, track); ratio < minTrackContrast {
							t.Errorf("%d steps, arc contrast against track = %.2f:1", total, ratio)
						}
					}
					o.Color = ui.Hex("#bc3276")
					tt.Frame()
					assertPaint("host color", o.Color)
				}
			})
		}
	}
}

func TestProgressRingActiveBreathingAndSettling(t *testing.T) {
	inProgress := 1
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(true))
		progressring.Ring(c, progressring.Options{
			Total: 5, Completed: 2, InProgress: inProgress,
			Size: progressring.Large, Center: "2",
		})
	}, 80, 80)
	if !tt.FramePending() {
		t.Fatal("in-progress ring did not schedule paint-only breathing")
	}
	initialBuilds := builds
	before := bytes.Clone(tt.Image().Pix)
	tt.Advance(550 * time.Millisecond)
	if bytes.Equal(before, tt.Image().Pix) {
		tt.Advance(550 * time.Millisecond)
	}
	if builds != initialBuilds {
		t.Fatalf("breathing rebuilt the view: builds %d -> %d", initialBuilds, builds)
	}
	if bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("in-progress ring pixels stayed static during breathing")
	}

	inProgress = 0
	tt.Frame()
	tt.Advance(350 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("ring kept animating after in-progress items finished")
	}

	for _, system := range []bool{false, true} {
		reduced := ui.NewTesterWith(func(c *ui.Context) {
			progressring.Ring(c, progressring.Options{
				Total: 5, Completed: 2, InProgress: 1, ReduceMotion: !system,
			})
		}, 80, 80, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: system}})
		still := bytes.Clone(reduced.Image().Pix)
		reduced.Advance(time.Second)
		if !bytes.Equal(still, reduced.Image().Pix) || reduced.FramePending() {
			t.Fatalf("system=%v: reduced motion did not suppress breathing", system)
		}
	}

	offscreen := ui.NewTester(func(c *ui.Context) {
		ui.Scroll(c).Size(60, 40).Children(func() {
			ui.Box(c).Height(200).Shrink(0)
			progressring.Ring(c, progressring.Options{Total: 5, Completed: 2, InProgress: 1})
		})
	}, 60, 40)
	offscreen.Advance(time.Second)
	if offscreen.FramePending() {
		t.Fatal("offscreen in-progress ring kept scheduling frames")
	}
}

func TestProgressRingBreathingContrastWindowActiveAndTroughCompletion(t *testing.T) {
	// 1. Rendered peak & trough contrast across all 6 appearances + custom host Color.
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/hc=%t", mode, hc), func(t *testing.T) {
				appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: hc})
				tok := appearance.Tokens()
				o := progressring.Options{Size: progressring.Small, StrokeWidth: 3, Total: 1, InProgress: 1, Label: "Breathing"}
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(appearance.Theme)
					ui.Box(c).Fill().Center().Background(tok.Surface.Raised).Children(func() {
						progressring.Ring(c, o)
					})
				}, 72, 72)
				node, ok := tt.AccessByRole(ui.RoleMeter, "Breathing")
				if !ok {
					t.Fatal("missing breathing ring")
				}
				x, y := int(node.Bounds.X+node.Bounds.W)-2, int(node.Bounds.Y+node.Bounds.H/2)
				minBgCR := 99.0
				minTrackCR := 99.0
				maxBgCR := 0.0
				for step := 0; step < 30; step++ {
					px := tt.Image().RGBAAt(x, y)
					col := ui.RGB(px.R, px.G, px.B)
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
					tt.Advance(50 * time.Millisecond)
				}
				completeBgCR := theme.ContrastRatio(tok.Progress.Complete, tok.Surface.Raised)
				if minBgCR < 3.0 {
					t.Errorf("breathing trough contrast on Raised = %.2f:1, want >= 3.0:1", minBgCR)
				}
				if minBgCR+0.25 < completeBgCR {
					t.Errorf("breathing trough inverted Complete prominence on Raised: trough=%.2f:1 complete=%.2f:1", minBgCR, completeBgCR)
				}
				if hc && minTrackCR < 3.0 {
					t.Errorf("HC breathing trough contrast vs Track = %.2f:1, want >= 3.0:1", minTrackCR)
				}
				if maxBgCR <= minBgCR+0.5 {
					t.Errorf("breathing produced negligible contrast swing: min=%.2f max=%.2f", minBgCR, maxBgCR)
				}

				// Custom host Color retains meaningful caller weight and chroma at trough.
				o.Color = tok.Accent.Rose.Mark
				tt.Frame()
				minCustomBgCR := 99.0
				minChroma := 255
				for step := 0; step < 30; step++ {
					px := tt.Image().RGBAAt(x, y)
					col := ui.RGB(px.R, px.G, px.B)
					if bgCR := theme.ContrastRatio(col, tok.Surface.Raised); bgCR < minCustomBgCR {
						minCustomBgCR = bgCR
					}
					chroma := int(max(px.R, max(px.G, px.B)) - min(px.R, min(px.G, px.B)))
					if chroma < minChroma {
						minChroma = chroma
					}
					tt.Advance(50 * time.Millisecond)
				}
				if minCustomBgCR < 2.2 || minChroma < 24 {
					t.Errorf("custom Color trough washed out: minBgCR=%.2f:1 minChroma=%d", minCustomBgCR, minChroma)
				}
			})
		}
	}

	// 2. Window inactive pauses breathing; active resumes; completing at trough never flashes bright.
	inProgress, completed := 1, 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Box(c).Fill().Center().Background(theme.TokensFor(c.Theme()).Surface.Canvas).Children(func() {
			progressring.Ring(c, progressring.Options{
				Size: progressring.Small, StrokeWidth: 3, Total: 1,
				Completed: completed, InProgress: inProgress, Label: "Lifecycle",
			})
		})
	}, 72, 72)
	node, _ := tt.AccessByRole(ui.RoleMeter, "Lifecycle")
	x, y := int(node.Bounds.X+node.Bounds.W)-2, int(node.Bounds.Y+node.Bounds.H/2)

	tt.SetWindowActive(false)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("inactive window kept scheduling breathing frames")
	}
	inactiveSnap := bytes.Clone(tt.Image().Pix)
	tt.Advance(500 * time.Millisecond)
	if !bytes.Equal(inactiveSnap, tt.Image().Pix) || tt.FramePending() {
		t.Fatal("inactive window mutated pixels or scheduled frames")
	}
	tt.SetWindowActive(true)
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("restoring active window did not resume breathing")
	}

	// Step until we hit the dark-theme breathing trough (near ActiveDim R <= 135).
	darkTok := theme.TokensFor(theme.Theme(true))
	var troughR uint8 = 255
	for step := 0; step < 35; step++ {
		px := tt.Image().RGBAAt(x, y)
		if px.R < troughR {
			troughR = px.R
		}
		if px.R <= darkTok.Progress.ActiveDim.R+6 {
			break
		}
		tt.Advance(50 * time.Millisecond)
	}
	if troughR > darkTok.Progress.ActiveDim.R+10 {
		t.Fatalf("did not reach breathing trough: minR=%d activeDimR=%d", troughR, darkTok.Progress.ActiveDim.R)
	}
	// Complete right at the trough: pixel brightness must move smoothly from the
	// trough toward Complete (#7d7b74, R=125) and never flash up toward Active (#e6e3db, R=230).
	beforeCompleteR := tt.Image().RGBAAt(x, y).R
	completed, inProgress = 1, 0
	tt.Frame()
	for step := 0; step < 8; step++ {
		gotR := tt.Image().RGBAAt(x, y).R
		if gotR > beforeCompleteR+2 {
			t.Fatalf("completing at trough flashed bright at step %d: R=%d > before=%d (Complete=%d, Active=%d)",
				step, gotR, beforeCompleteR, darkTok.Progress.Complete.R, darkTok.Progress.Active.R)
		}
		tt.Advance(40 * time.Millisecond)
	}
}
