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
	"github.com/mira-lake/mila-ui/ui/working"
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
					working.WorkingActivity(active, working.ActivityOptions{Variant: variant})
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
					working.WorkingActivity(false, working.ActivityOptions{Variant: working.ActivityClaude})
					working.WorkingActivity(true, working.ActivityOptions{Variant: working.ActivityGemini})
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
					working.WorkingBar(data.Get, working.BarOptions{}).Ref(&bar)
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
				working.WorkingBar(barData(working.BarData{Visible: true, Slot: ref, Snapshot: snap}), working.BarOptions{})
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
			ui.Column().Hidden(hiddenValue).Children(func() { working.WorkingBar(data.Get, working.BarOptions{}) })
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
					working.WorkingActivity(true, working.ActivityOptions{Variant: variant}).Style(st.Position(st.Absolute), st.Left(offsetValue), st.Top(0))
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
