package working_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"testing"
	"time"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/working"
)

func TestWorkingActivityPaintClockAndStoppedStates(t *testing.T) {
	for variant := working.ActivityCodex; variant <= working.ActivityParticleRing; variant++ {
		t.Run(fmt.Sprint(variant), func(t *testing.T) {
			active := ui.NewSignal(true)
			policy := ui.NewSignal(motion.Policy{})
			builds, hidden := 0, false
			hiddenValue := ui.NewSignal(hidden)
			tt := newWindow(t, func() {
				builds++
				ui.Current().SetTheme(theme.Theme(true))
				motion.Adopt(policy)
				ui.Column().Style(st.Size(st.Fill), st.Padding(8)).Hidden(hiddenValue).Children(func() {
					working.Activity(active, working.ActivityOptions{Variant: variant})
				})
			}, 80, 50)
			region := ui.Rect{X: 8, Y: 8, W: 28, H: 20}
			if variant == working.ActivityOrb || variant == working.ActivityParticles || variant == working.ActivityParticleRing {
				region.H = 28
			}
			before := encodeSubImage(t, tt.Image(), region)
			count := builds
			changed := false
			for range 10 {
				tt.Advance(240*time.Millisecond - refresh)
				changed = changed || !bytes.Equal(before, encodeSubImage(t, tt.Image(), region))
			}
			if !changed {
				t.Fatal("active marker did not change pixels")
			}
			if builds != count {
				t.Fatalf("paint animation rebuilt the view: before=%d after=%d", count, builds)
			}
			for _, reason := range []string{"paused", "instance-reduced", "system-reduced", "inactive", "hidden"} {
				active.Set(true)
				policy.Set(motion.Policy{})
				hidden = false
				tt.SetWindowActive(true)
				tt.SetPreferences(ui.Preferences{})
				switch reason {
				case "paused":
					active.Set(false)
				case "instance-reduced":
					policy.Set(motion.Policy{ReduceMotion: true})
				case "system-reduced":
					tt.SetPreferences(ui.Preferences{ReduceMotion: true})
				case "inactive":
					tt.SetWindowActive(false)
				case "hidden":
					hidden = true
				}
				hiddenValue.Set(hidden)
				tt.Frame()
				if reason == "paused" {
					tt.Advance(350*time.Millisecond - refresh)
				}
				before = encodeSubImage(t, tt.Image(), region)
				count = builds
				tt.Advance(1100*time.Millisecond - refresh)
				after := encodeSubImage(t, tt.Image(), region)
				if !bytes.Equal(before, after) || builds != count || pending(tt) {
					t.Fatalf("%s did not settle", reason)
				}
				if variant == working.ActivityKimi && reason == "paused" {
					pixel := tt.Image().RGBAAt(22, 18)
					if pixel.R < 210 || pixel.G < 200 || pixel.B < 170 {
						t.Fatalf("static moon lost its light surface: %+v", pixel)
					}
				}
			}
		})
	}
}

func TestActivityBrailleAndStarUseAppearanceAccents(t *testing.T) {
	for _, opts := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight}, {Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack}, {Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		t.Run(fmt.Sprintf("%s/contrast=%t", opts.Mode, opts.HighContrast), func(t *testing.T) {
			app := theme.NewAppearance(opts)
			acc := app.Tokens().Accent
			tt := newWindow(t, func() {
				ui.Current().SetTheme(app.Theme)
				ui.Row().Children(func() {
					working.Activity(false, working.ActivityOptions{Variant: working.ActivityClaude})
					working.Activity(true, working.ActivityOptions{Variant: working.ActivityGemini})
				})
			}, 56, 20)
			assertInk := func(x0, x1 int, ink st.Color) {
				t.Helper()
				img := tt.Image()
				want := color.RGBA{R: ink.R, G: ink.G, B: ink.B, A: 255}
				for y := 0; y < 20; y++ {
					for x := x0; x < x1; x++ {
						if img.RGBAAt(x, y) == want {
							return
						}
					}
				}
				t.Fatalf("no fully painted pixel with accent %v in x=%d..%d", want, x0, x1)
			}
			assertInk(0, 28, acc.Brand.Mark)
			const cycle = 4 * time.Second
			start := tt.Now().Truncate(cycle).Add(cycle)
			for i, ink := range []st.Color{acc.Purple.Mark, acc.Blue.Mark, acc.Teal.Mark, acc.Green.Mark, acc.Amber.Mark, acc.Rose.Mark} {
				target := start.Add(time.Duration(i) * cycle / 6)
				sampleAt(t, tt, target)
				assertInk(28, 56, ink)
			}
		})
	}
}

func TestWorkingBarDetailUpdateHideAndOriginalScope(t *testing.T) {
	ref := working.MetricsRef{Session: "s", Thread: "t", Round: "4", Window: "w"}
	d := working.BarData{Visible: true, Status: "Working", AnimateActivity: true, Slot: ref, Snapshot: working.MetricsSnapshot{Ref: ref, Metrics: []working.Metric{{ID: "total", Label: "Total", Value: "999", Known: true}}}}
	for _, width := range []int{240, 390, 1280} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			var bar ui.Element
			data := ui.NewSignalFunc(d, nil)
			tt := newWindow(t, func() {
				ui.Current().SetTheme(theme.Theme(false))
				ui.Column().Style(st.Size(st.Fill)).Children(func() {
					working.Bar(data.Get, working.BarOptions{}).Ref(&bar)
					ui.Button("Host action")
				})
			}, width, 500)
			detail, ok := tt.Find("详情")
			if !ok || detail.X < 0 || detail.X+detail.W > float32(width) {
				t.Fatalf("detail escaped narrow viewport: %v", detail)
			}
			host, _ := tt.Find("Host action")
			if err := tt.Click("详情"); err != nil {
				t.Fatal(err)
			}
			d.Snapshot.Metrics[0].Value = "1000"
			data.Set(d)
			tt.Frame()
			if !tt.HasText("1000") {
				t.Fatal("value update closed original detail")
			}
			next, _ := tt.Find("详情")
			if next != detail {
				t.Fatal("value update moved detail")
			}
			d.Visible = false
			data.Set(d)
			tt.Frame()
			next, _ = tt.Find("Host action")
			if next != host || tt.HasText("详情") || tt.HasText("第 4 轮") {
				t.Fatal("hidden bar moved surrounding content or retained detail")
			}
			d.Visible = true
			d.Slot.Round = "other"
			data.Set(d)
			tt.Frame()
			if tt.HasText("Working") || tt.HasText("详情") {
				t.Fatal("wrong round showed original readings")
			}
			d.Slot = ref
			data.Set(d)
			tt.Frame()
			if !tt.HasText("Working") {
				t.Fatal("restored original scope did not show bar")
			}
			if tt.HasText("第 4 轮") {
				t.Fatal("hidden detail reopened without user intent")
			}
		})
	}
}

func TestWorkingDetailsCloseWhenWindowHides(t *testing.T) {
	for _, round := range []bool{false, true} {
		ref := working.MetricsRef{Session: "s", Thread: "t", Round: "4", Window: "w"}
		snap := working.MetricsSnapshot{
			Ref: ref, Terminal: true, Metrics: []working.Metric{{ID: "total", Label: "Detail reading", Value: "999", Known: true}},
		}
		tt := newWindow(t, func() {
			if round {
				working.RoundMetrics(snapOf(snap), refOf(ref), working.MetricsOptions{})
			} else {
				working.Bar(barData(working.BarData{Visible: true, Slot: ref, Snapshot: snap}), working.BarOptions{})
			}
		}, 390, 350, testkit.WithReduceMotion(true))
		if err := tt.Click("详情"); err != nil {
			t.Fatal(err)
		}
		if !tt.HasText("第 4 轮") {
			t.Fatal("test did not open Details")
		}
		tt.SetWindowHidden(true)
		tt.SetWindowHidden(false)
		if tt.HasText("第 4 轮") {
			t.Errorf("Details reopened on window show (terminal round = %v)", round)
		}
		if err := tt.Click("详情"); err != nil || !tt.HasText("第 4 轮") {
			t.Errorf("Details did not reopen on request (terminal round = %v): %v", round, err)
		}
	}
}

func TestWorkingBarHiddenRouteSkipsFaceTransition(t *testing.T) {
	for _, hiddenByWindow := range []bool{false, true} {
		hidden, builds := false, 0
		d := working.BarData{Visible: true, Execution: working.ExecutionWorking, AnimateActivity: true}
		hiddenValue := ui.NewSignal(hidden)
		data := ui.NewSignalFunc(d, nil)
		tt := newWindow(t, func() {
			builds++
			ui.Column().Hidden(hiddenValue).Children(func() { working.Bar(data.Get, working.BarOptions{}) })
		}, 240, 100)
		if hiddenByWindow {
			tt.SetWindowHidden(true)
		} else {
			hidden = true
			hiddenValue.Set(hidden)
			tt.Frame()
		}
		d.Execution = working.ExecutionFailed
		data.Set(d)
		tt.Frame()
		if hiddenByWindow {
			tt.SetWindowHidden(false)
		} else {
			hidden = false
			hiddenValue.Set(hidden)
			tt.Frame()
		}
		before := builds
		tt.Advance(32*time.Millisecond - refresh)
		if pending(tt) || builds != before {
			t.Errorf("offscreen stage transition continued after show (window hidden = %v, builds = %d → %d, pending = %v)", hiddenByWindow, before, builds, pending(tt))
		}
	}
}

func encodeSubImage(t *testing.T, img image.Image, r ui.Rect) []byte {
	t.Helper()
	bounds := image.Rect(int(r.X), int(r.Y), int(math.Ceil(float64(r.X+r.W))), int(math.Ceil(float64(r.Y+r.H))))
	rgba := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			rgba.Set(x-bounds.Min.X, y-bounds.Min.Y, img.At(x, y))
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, rgba); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestWorkingClassicAndFluidMarkersStopJustOutsideClip(t *testing.T) {
	const clipWidth = 80
	for variant := working.ActivityCodex; variant <= working.ActivityOrb; variant++ {
		t.Run(fmt.Sprint(variant), func(t *testing.T) {
			offset, builds := float32(0), 0
			offsetValue := ui.NewSignal(offset)
			tt := newWindow(t, func() {
				builds++
				ui.Current().SetTheme(theme.Theme(true))
				ui.Box().Style(st.Size(clipWidth, 40), st.Overflow(st.Clip)).Children(func() {
					working.Activity(true, working.ActivityOptions{Variant: variant}).Style(st.Position(st.Absolute), st.Left(offsetValue), st.Top(0))
				})
			}, 160, 40)
			// Two samples on opposite sides of a breath can have identical
			// pixels. Observe successive scheduled paints through the turn.
			moves := func() bool {
				before := bytes.Clone(tt.Image().Pix)
				for range 8 {
					tt.Advance(100*time.Millisecond - refresh)
					if !bytes.Equal(before, tt.Image().Pix) {
						return true
					}
				}
				return false
			}
			tt.Advance(time.Second - refresh)
			tt.Frame()
			offset = clipWidth - 20
			offsetValue.Set(offset)
			tt.Frame()
			if !moves() {
				t.Fatal("the partially visible marker did not paint a new pose")
			}
			offset = 0
			offsetValue.Set(offset)
			tt.Frame()
			held := append([]byte(nil), tt.Image().Pix...)
			offset = clipWidth + 2
			offsetValue.Set(offset)
			tt.Frame()
			empty := newWindow(t, func() { ui.Current().SetTheme(theme.Theme(true)) }, 160, 40)
			if !bytes.Equal(tt.Image().Pix, empty.Image().Pix) {
				t.Fatal("the parent did not clip the marker")
			}
			count := builds
			tt.Advance(100*time.Millisecond - refresh)
			if pending(tt) || builds != count || !bytes.Equal(tt.Image().Pix, empty.Image().Pix) {
				t.Fatal("the fully clipped marker did not settle")
			}
			offset = 0
			offsetValue.Set(offset)
			tt.Frame()
			if variant == working.ActivityOrb && !bytes.Equal(held, tt.Image().Pix) {
				t.Fatal("the returning fluid orb changed its held pose")
			}
			if !moves() {
				t.Fatal("the visible marker did not resume animation")
			}
		})
	}
}

func TestActivityRasterThinkingSlowerThanWorkingAndReducedMotion(t *testing.T) {
	cropRGBA := func(img *image.RGBA, rect ui.Rect) []byte {
		b := img.Bounds()
		x0, y0 := int(rect.X), int(rect.Y)
		x1, y1 := x0+int(rect.W), y0+int(rect.H)
		out := make([]byte, 0, (x1-x0)*(y1-y0)*4)
		for y := y0; y < y1 && y < b.Max.Y; y++ {
			for x := x0; x < x1 && x < b.Max.X; x++ {
				off := img.PixOffset(x, y)
				out = append(out, img.Pix[off:off+4]...)
			}
		}
		return out
	}

	openActivity := func(phase working.WorkingOrbPhase, reduced bool) *testkit.Harness {
		return newWindow(t, func() {
			ui.Current().SetTheme(theme.Theme(true))
			ui.Column().Style(st.Size(st.Fill), st.Padding(8)).Children(func() {
				working.Activity(true, working.ActivityOptions{
					Variant:  working.ActivityRaster,
					OrbPhase: func() working.WorkingOrbPhase { return phase },
				})
			})
		}, 60, 44, testkit.WithReduceMotion(reduced))
	}

	openBar := func(exec working.ExecutionState, reduced bool) *testkit.Harness {
		tt := newWindow(t, func() {
			ui.Current().SetTheme(theme.Theme(true))
			ui.Column().Style(st.Width(320), st.Padding(8)).Children(func() {
				working.Bar(barData(working.BarData{
					Visible:         true,
					Execution:       exec,
					AnimateActivity: true,
				}), working.BarOptions{
					Activity: working.ActivityRaster,
				})
			})
		}, 340, 80, testkit.WithReduceMotion(reduced))
		tt.SetLocale("en")
		return tt
	}

	actCrop := ui.Rect{X: 8, Y: 8, W: 28, H: 20}
	workTT := openActivity(working.OrbWorking, false)
	thinkTT := openActivity(working.OrbThinking, false)
	if !pending(workTT) || !pending(thinkTT) {
		t.Fatalf("active raster did not schedule ambient animation: working=%v thinking=%v", pending(workTT), pending(thinkTT))
	}
	t0 := workTT.Now().Add(100 * time.Millisecond)
	sampleAt(t, workTT, t0)
	work0 := cropRGBA(workTT.Image(), actCrop)
	sampleAt(t, workTT, t0.Add(1600*time.Millisecond))
	workMid := cropRGBA(workTT.Image(), actCrop)
	sampleAt(t, workTT, t0.Add(4800*time.Millisecond))
	work4800 := cropRGBA(workTT.Image(), actCrop)

	t1 := thinkTT.Now().Add(100 * time.Millisecond)
	sampleAt(t, thinkTT, t1)
	think0 := cropRGBA(thinkTT.Image(), actCrop)
	sampleAt(t, thinkTT, t1.Add(4800*time.Millisecond))
	think4800 := cropRGBA(thinkTT.Image(), actCrop)
	sampleAt(t, thinkTT, t1.Add(6720*time.Millisecond))
	think6720 := cropRGBA(thinkTT.Image(), actCrop)

	if bytes.Equal(work0, workMid) {
		t.Fatal("Working raster did not advance across 1.6s")
	}
	if !bytes.Equal(work0, work4800) {
		t.Fatal("Working raster did not complete one full cycle in 4.8s")
	}
	if bytes.Equal(think0, think4800) {
		t.Fatal("Thinking raster repeated at 4.8s instead of running ~1.4x slower")
	}
	if !bytes.Equal(think0, think6720) {
		t.Fatal("Thinking raster did not complete one full cycle in 6.72s (1.4x)")
	}

	barCrop := ui.Rect{X: 19, Y: 17, W: 26, H: 18}
	barWorkTT := openBar(working.ExecutionWorking, false)
	barThinkTT := openBar(working.ExecutionThinking, false)
	bt0 := barWorkTT.Now().Add(500 * time.Millisecond)
	sampleAt(t, barWorkTT, bt0)
	barWork0 := cropRGBA(barWorkTT.Image(), barCrop)
	sampleAt(t, barWorkTT, bt0.Add(4800*time.Millisecond))
	barWork4800 := cropRGBA(barWorkTT.Image(), barCrop)

	bt1 := barThinkTT.Now().Add(500 * time.Millisecond)
	sampleAt(t, barThinkTT, bt1)
	barThink0 := cropRGBA(barThinkTT.Image(), barCrop)
	sampleAt(t, barThinkTT, bt1.Add(4800*time.Millisecond))
	barThink4800 := cropRGBA(barThinkTT.Image(), barCrop)
	sampleAt(t, barThinkTT, bt1.Add(6720*time.Millisecond))
	barThink6720 := cropRGBA(barThinkTT.Image(), barCrop)

	if !bytes.Equal(barWork0, barWork4800) {
		t.Fatal("Bar ExecutionWorking raster did not repeat at 4.8s")
	}
	if bytes.Equal(barThink0, barThink4800) {
		t.Fatal("Bar ExecutionThinking raster repeated at 4.8s instead of slowing down")
	}
	if !bytes.Equal(barThink0, barThink6720) {
		t.Fatal("Bar ExecutionThinking raster did not repeat at 6.72s (1.4x)")
	}

	// Under reduced motion both Working and Thinking stay static with zero pending frames.
	workRedTT := openBar(working.ExecutionWorking, true)
	thinkRedTT := openBar(working.ExecutionThinking, true)
	if pending(workRedTT) || pending(thinkRedTT) {
		t.Fatalf("reduced motion scheduled frames: working=%v thinking=%v", pending(workRedTT), pending(thinkRedTT))
	}
	workRed0 := cropRGBA(workRedTT.Image(), barCrop)
	workRedTT.Advance(1200 * time.Millisecond)
	workRedLater := cropRGBA(workRedTT.Image(), barCrop)
	thinkRed0 := cropRGBA(thinkRedTT.Image(), barCrop)
	thinkRedTT.Advance(1200 * time.Millisecond)
	thinkRedLater := cropRGBA(thinkRedTT.Image(), barCrop)
	if !bytes.Equal(workRed0, workRedLater) || !bytes.Equal(thinkRed0, thinkRedLater) {
		t.Fatal("reduced motion raster animated across frames")
	}
}
