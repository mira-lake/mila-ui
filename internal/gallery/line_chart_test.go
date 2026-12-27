package gallery

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func hasGalleryReadoutPair(tt *ui.Tester, label, value string) bool {
	texts := tt.Texts()
	for i := 0; i+1 < len(texts); i++ {
		if texts[i] == label && texts[i+1] == value {
			return true
		}
	}
	return false
}

func TestLineChartGallerySimulationOwnership(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.LineCharts.Previews[5].init(5)
	s.RestoreBrowserLocation("#components/LineChart-06")
	tt := newGalleryTester(t, s.View, 1280, 1000)
	d := &s.LineCharts.Forms[5]
	source := s.lineChartSections(5).resolveCode()
	tt.Advance(2 * time.Second)
	if d.Tick.Peek() != 2 {
		t.Fatal("live chart did not advance", d.Tick.Peek())
	}
	if detail := s.lineChartSections(5); detail.BuildCode != nil || source != compiledExample("LineChart-06") || detail.resolveCode() != source {
		t.Fatal("clock rewrote usage source")
	}
	if err := tt.Click(lineCopy("zh-Hans", "Pause")); err != nil {
		t.Fatal(err)
	}
	tick := d.Tick.Peek()
	tt.Advance(3 * time.Second)
	if d.Tick.Peek() != tick {
		t.Fatal("pause advanced samples")
	}
	if err := tt.Click(lineCopy("zh-Hans", "Pause")); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if d.Tick.Peek() != tick+1 {
		t.Fatal("resume caught up paused time", d.Tick.Peek())
	}
	tt.SetWindowActive(false)
	tick = d.Tick.Peek()
	tt.Advance(5 * time.Second)
	if d.Tick.Peek() != tick {
		t.Fatal("inactive chart advanced")
	}
	tt.SetWindowActive(true)
	tt.Advance(time.Second)
	if d.Tick.Peek() != tick+1 {
		t.Fatal("inactive time was replayed")
	}
	s.RestoreBrowserLocation("#components/Button-01")
	tt.Frame()
	tick = d.Tick.Peek()
	tt.Advance(4 * time.Second)
	if d.Tick.Peek() != tick {
		t.Fatal("hidden chart advanced")
	}
	s.RestoreBrowserLocation("#components/module/line-chart")
	tt.Frame()
	tt.Advance(time.Second)
	if s.LineCharts.Modules[5].Tick.Peek() != 1 || d.Tick.Peek() != tick || s.LineCharts.Previews[5].Tick.Peek() != 0 {
		t.Fatal("independent surfaces shared clocks")
	}
	s.Close()
	tick = s.LineCharts.Modules[5].Tick.Peek()
	tt.Frame()
	tt.Advance(2 * time.Second)
	if s.LineCharts.Modules[5].Tick.Peek() != tick {
		t.Fatal("disposed chart advanced")
	}
}
func TestLineChartGalleryFormsAndNativeLayouts(t *testing.T) {
	output := os.Getenv("MILA_LINE_CAPTURE")
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, width := range []int{390, 1280} {
			for i := range lineChartIDs {
				t.Run(fmt.Sprintf("%s-%d-%d", mode, width, i), func(t *testing.T) {
					s := New()
					defer s.Close()
					s.ComponentsOnly = true
					s.selectAppearance(mode)
					s.RestoreBrowserLocation(fmt.Sprintf("#components/LineChart-%02d", i+1))
					tt := newGalleryTester(t, s.View, float32(width), 1000)
					tt.Advance(400 * time.Millisecond)
					if !tt.HasText(lineCopy("zh-Hans", "ChartLabel")) {
						t.Fatal("real chart missing from detail")
					}
					formCode := fmt.Sprintf("LineChart-%02d", i+1)
					detail := s.lineChartSections(i)
					source := detail.resolveCode()
					if detail.BuildCode != nil || source != compiledExample(formCode) || !strings.Contains(source, "chart.LineChart(") || !strings.Contains(source, "model.Chart.Replace(") {
						t.Fatalf("%s expected static compiled example consuming public chart, dynamic=%v", formCode, detail.BuildCode != nil)
					}
					if output != "" {
						if err := os.MkdirAll(output, 0755); err != nil {
							t.Fatal(err)
						}
						p := filepath.Join(output, fmt.Sprintf("line-%02d-%s-%d.png", i+1, mode, width))
						f, err := os.Create(p)
						if err != nil {
							t.Fatal(err)
						}
						err = png.Encode(f, tt.Image())
						closeErr := f.Close()
						if err != nil {
							t.Fatal(err)
						}
						if closeErr != nil {
							t.Fatal(closeErr)
						}
					}
				})
			}
		}
	}
}

func TestLineChartSharedReadoutFitsAndKeysWinOverRestingPointer(t *testing.T) {
	output := os.Getenv("MILA_LINE_CAPTURE")
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, width := range []int{390, 1280} {
			s := New()
			s.ComponentsOnly = true
			s.selectAppearance(mode)
			s.RestoreBrowserLocation("#components/LineChart-03")
			tt := newGalleryTester(t, s.View, float32(width), 1000)
			tt.Advance(400 * time.Millisecond)
			plot, ok := tt.AccessByRole(ui.RoleGroup, lineCopy("zh-Hans", "ChartLabel"))
			if !ok || plot.Bounds.W <= 0 || plot.Bounds.H <= 0 {
				t.Fatal("native plot role or geometry missing", plot)
			}
			r := plot.Bounds
			tt.ClickAt(ui.Point{X: r.X + 8, Y: r.Y + r.H*.7})
			tt.Key(0, ui.KeyEnd)
			if s.LineCharts.Forms[2].Chart.SelectedID() != "11" {
				t.Fatal("resting pointer stole keyboard inspection")
			}
			plot, _ = tt.AccessByRole(ui.RoleGroup, lineCopy("zh-Hans", "ChartLabel"))
			snapshot := lineFixture(2, 0, 0, false, "zh-Hans")
			for _, series := range snapshot.Series {
				value := fmt.Sprintf("%.0f", series.Values[11])
				if !strings.Contains(plot.Value, series.Label+": "+value+" Token/s") ||
					!hasGalleryReadoutPair(tt, series.Label, value) {
					t.Fatalf("selected point lost %s %s: %q", series.Label, value, plot.Value)
				}
				bounds, ok := tt.Find(value)
				if !ok || bounds.W <= 0 || bounds.H <= 0 || bounds.X < r.X || bounds.X+bounds.W > r.X+r.W+1 ||
					bounds.Y < r.Y || bounds.Y+bounds.H > r.Y+r.H+1 {
					t.Fatalf("%s reading %q at %+v outside plot %+v", series.Label, value, bounds, r)
				}
			}
			if output != "" {
				f, err := os.Create(filepath.Join(output, fmt.Sprintf("shared-%s-%d.png", mode, width)))
				if err != nil {
					t.Fatal(err)
				}
				err = png.Encode(f, tt.Image())
				f.Close()
				if err != nil {
					t.Fatal(err)
				}
			}
			tt.Close()
			s.Close()
		}
	}
}

func TestLineChartGalleryCopiedUsage(t *testing.T) {
	var source strings.Builder
	source.WriteString(`package input_test
import (
	"fmt"
	"testing"
	"github.com/egoist/mygo/ui"
	mygochart "github.com/egoist/mygo/ui/chart"
)
func TestCopiedLineChartUsage(t *testing.T) {
`)
	for i, id := range lineChartIDs {
		formCode := fmt.Sprintf("LineChart-%02d", i+1)
		fmt.Fprintf(&source, "t.Run(%q, func(t *testing.T) {\n", id)
		source.WriteString("var model struct { Chart chart.LineChartState; Initialized bool }\n")
		source.WriteString("tt := ui.NewTester(func() {\n" + compiledExample(formCode) + "\n}, 640, 450)\ntt.Frame()\ntt.Close()\n})\n")
	}
	source.WriteString("}\n")
	testCopiedUsage(t, source.String(), "TestCopiedLineChartUsage")
}

func TestLineChartGalleryUsageRemainsStaticAcrossManualUpdate(t *testing.T) {
	s := New()
	defer s.Close()
	d := &s.LineCharts.Forms[0]
	d.init(0)
	want := compiledExample("LineChart-01")
	if detail := s.lineChartSections(0); detail.BuildCode != nil || detail.resolveCode() != want {
		t.Fatalf("LineChart-01 expected static compiled example, dynamic=%v", detail.BuildCode != nil)
	}
	d.Update.Set(d.Update.Peek() + 1)
	if detail := s.lineChartSections(0); detail.BuildCode != nil || detail.resolveCode() != want {
		t.Fatal("LineChart-01 compiled example drifted after manual update")
	}
}

func TestLineChartScrolledLiveSamplesAndStop(t *testing.T) {
	var d lineChartDemo
	d.init(5)
	var clock lineClock
	scroll := ui.NewScrollState()
	tt := newGalleryTester(t, func() {
		clock.bind(&d, func() bool { return true })
		ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).TrackScroll(scroll).Children(func() {
			ui.Box().Style(style.Height(520), style.NoShrink(true))
			ui.Column().Style(style.Width(style.Fill), style.NoShrink(true)).Children(func() { renderLineChart(5, &d, false) })
		})
	}, 780, 450, ui.TesterOptions{ReduceMotion: true})
	scroll.ScrollTo(0, scroll.MaxY())
	tt.Frame()
	if scroll.Y() <= 0 {
		t.Fatal("chart did not scroll")
	}
	label := lineCopy("zh-Hans", "ChartLabel")
	plot, ok := tt.AccessByRole(ui.RoleGroup, label)
	if !ok || plot.Offscreen || plot.Bounds.H < 200 || plot.Bounds.Y < 0 || plot.Bounds.Y+plot.Bounds.H > 450 {
		t.Fatalf("scrolled plot: %+v", plot)
	}
	r := plot.Bounds
	tt.ClickAt(ui.Point{X: r.X + r.W - 1, Y: r.Center().Y})
	if d.Chart.SelectedID() != "35" {
		t.Fatalf("last sample hit %q", d.Chart.SelectedID())
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyRight)
	tt.Advance(time.Second)
	if d.Tick.Peek() != 1 || d.Chart.SelectedID() != "1" || d.Chart.Inspect("0") || !d.Chart.Inspect("36") {
		t.Fatal("sliding window failed to preserve, expire or append samples")
	}
	tt.Frame()
	plot, _ = tt.AccessByRole(ui.RoleGroup, label)
	sample := lineFixture(5, 1, 0, false, "zh-Hans").Series[0]
	if !strings.Contains(plot.Value, fmt.Sprintf("%s: %.0f Token/s", sample.Label, sample.Values[35])) {
		t.Fatalf("stale readout: %q", plot.Value)
	}
	d.Paused.Set(true)
	stopped := func() {
		t.Helper()
		if tt.Timers() != 0 {
			t.Fatalf("paused clock left %d timers", tt.Timers())
		}
		before := d.Tick.Peek()
		tt.Advance(2 * time.Second)
		if d.Tick.Peek() != before {
			t.Fatal("paused sample advanced")
		}
	}
	stopped()
	d.resetSamples()
	tt.Frame()
	if d.Tick.Peek() != 0 || d.Chart.Inspect("36") || !d.Chart.Inspect("0") {
		t.Fatal("reset did not restore first window")
	}
	d.Missing.Set(true)
	d.Chart.Inspect("5")
	tt.Frame()
	plot, _ = tt.AccessByRole(ui.RoleGroup, label)
	if !strings.Contains(plot.Value, "缺测") {
		t.Fatalf("missing sample readout: %q", plot.Value)
	}
	d.Paused.Set(false)
	d.Disabled.Set(true)
	stopped()
	d.Disabled.Set(false)
	for _, mode := range []int{1, 2, 3} {
		d.Mode.Set(mode)
		stopped()
		if mode == 3 && (!tt.HasText("暂无观测数据") || tt.HasText("缺测")) {
			t.Fatalf("empty view: %v", tt.Texts())
		}
	}
	d.Mode.Set(0)
	tt.SetWindowHidden(true)
	stopped()
	tt.SetWindowHidden(false)
	tt.Advance(time.Second)
	if d.Tick.Peek() != 1 || tt.Timers() != 1 {
		t.Fatalf("resume: tick %d timers %d", d.Tick.Peek(), tt.Timers())
	}
	tt.Close()
	if tt.Timers() != 0 {
		t.Fatal("clock outlived chart")
	}
}

func TestLineChartClockFollowsMountAndReentrantPause(t *testing.T) {
	var d lineChartDemo
	d.init(5)
	mounted := ui.NewSignal(true)
	tt := newGalleryTester(t, func() {
		ui.Show(mounted.Get, func() {
			var clock lineClock
			clock.bind(&d, mounted.Peek)
			renderLineChart(5, &d, false)
			ui.Watch(d.Tick.Get, func(tick, prev int) {
				if tick == 1 && prev == 0 {
					d.Paused.Set(true)
				}
			})
		})
	}, 780, 410, ui.TesterOptions{ReduceMotion: true})
	tt.Advance(time.Second)
	if !d.Paused.Peek() || tt.Timers() != 0 {
		t.Fatalf("pause from sample handler left %d timers", tt.Timers())
	}
	d.Paused.Set(false)
	tt.Advance(500 * time.Millisecond)
	d.resetSamples()
	tt.Advance(500 * time.Millisecond)
	if d.Tick.Peek() != 0 || tt.Timers() != 1 {
		t.Fatal("reset retained old deadline")
	}
	mounted.Set(false)
	tt.Frame()
	if tt.Timers() != 0 {
		t.Fatal("unmount left a scheduled sample")
	}
	tt.Advance(3 * time.Second)
	mounted.Set(true)
	tt.Frame()
	if d.Tick.Peek() != 0 || tt.Timers() != 1 {
		t.Fatal("remount replayed hidden samples")
	}
	tt.Advance(time.Second)
	if d.Tick.Peek() != 1 || tt.Timers() != 0 {
		t.Fatal("remount lost or duplicated the sample handler")
	}
}

func TestLineChartThresholdCrossesTargetAndLivePauseNearTitle(t *testing.T) {
	t.Run("threshold fixture crosses target briefly", func(t *testing.T) {
		base := lineFixture(0, 0, 0, false, "en").Series[0].Values
		thresh := lineFixture(4, 0, 0, false, "en").Series[0].Values
		same := len(base) == len(thresh)
		if same {
			for i := range base {
				if base[i] != thresh[i] {
					same = false
					break
				}
			}
		}
		if same {
			t.Fatal("LineChart-05 still shares LineChart-01 data")
		}
		var d lineChartDemo
		d.init(4)
		opts := d.options(4, func() string { return "en" })
		if opts.Thresholds == nil {
			t.Fatal("missing target")
		}
		thresholds := opts.Thresholds()
		if len(thresholds) != 1 || thresholds[0].Value != 55 {
			t.Fatalf("unexpected target: %v", thresholds)
		}
		target := thresholds[0].Value
		for _, update := range []int{0, 1} {
			vals := lineFixture(4, 0, update, false, "en").Series[0].Values
			if vals[0] >= target || vals[len(vals)-1] >= target {
				t.Fatalf("update=%d expected start/end below %.0f, got %v", update, target, vals)
			}
			var rises, falls int
			for i := 1; i < len(vals); i++ {
				if vals[i-1] < target && vals[i] > target {
					rises++
				}
				if vals[i-1] > target && vals[i] < target {
					falls++
				}
			}
			if rises < 1 || falls < 1 {
				t.Fatalf("update=%d expected brief threshold crossing (rises=%d falls=%d): %v", update, rises, falls, vals)
			}
		}

		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.selectAppearance(theme.AppearanceBlack)
		s.RestoreBrowserLocation("#components/LineChart-05")
		tt := newGalleryTester(t, s.View, 1280, 1000, ui.TesterOptions{ReduceMotion: true})
		tt.SetLocale("en")
		tt.Frame()
		if !s.LineCharts.Forms[4].Chart.Inspect("4") {
			t.Fatal("failed to inspect peak point on LineChart-05")
		}
		tt.Frame()
		if !hasGalleryReadoutPair(tt, "Sol", "64") {
			t.Fatalf("LineChart-05 peak readout missing 64: %v", tt.Texts())
		}
	})

	t.Run("live pause toggle sits near chart title", func(t *testing.T) {
		for _, width := range []float32{390, 1280} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/LineChart-06")
			tt := newGalleryTester(t, s.View, width, 1000, ui.TesterOptions{ReduceMotion: true})
			tt.SetLocale("en")
			tt.Frame()

			pauseText := lineCopy("en", "Pause")
			titleText := lineCopy("en", "ChartLabel")
			resetText := lineCopy("en", "Reset")
			pauseBox, okPause := tt.AccessByRole(ui.RoleCheckBox, pauseText)
			titleBounds, okTitle := tt.Find(titleText)
			plot, okPlot := tt.AccessByRole(ui.RoleGroup, titleText)
			resetBounds, okReset := tt.Find(resetText)
			if !okPause || !okTitle || !okPlot || !okReset {
				t.Fatalf("width=%.0f missing elements: pause=%v title=%v plot=%v reset=%v", width, okPause, okTitle, okPlot, okReset)
			}
			if pauseBox.Bounds.W <= 0 || pauseBox.Bounds.H <= 0 {
				t.Fatalf("width=%.0f invalid pause bounds: %+v", width, pauseBox.Bounds)
			}
			gap := titleBounds.Y - (pauseBox.Bounds.Y + pauseBox.Bounds.H)
			if gap < -1 || gap > 24 {
				t.Fatalf("width=%.0f pause toggle not near chart title: pause=%+v title=%+v gap=%.1f", width, pauseBox.Bounds, titleBounds, gap)
			}
			if pauseBox.Bounds.Y+pauseBox.Bounds.H >= plot.Bounds.Y || pauseBox.Bounds.Y+pauseBox.Bounds.H >= resetBounds.Y {
				t.Fatalf("width=%.0f pause toggle expected above plot and settings: pause=%+v plot=%+v reset=%+v", width, pauseBox.Bounds, plot.Bounds, resetBounds)
			}

			d := &s.LineCharts.Forms[5]
			mustClick(t, tt, pauseText)
			if !d.Paused.Peek() {
				t.Fatalf("width=%.0f clicking pause toggle did not pause", width)
			}
			tick := d.Tick.Peek()
			tt.Advance(2 * time.Second)
			if d.Tick.Peek() != tick {
				t.Fatalf("width=%.0f paused chart still advanced", width)
			}
			mustClick(t, tt, pauseText)
			tt.Advance(time.Second)
			if d.Paused.Peek() || d.Tick.Peek() != tick+1 {
				t.Fatalf("width=%.0f resuming live chart failed: paused=%v tick=%d want=%d", width, d.Paused.Peek(), d.Tick.Peek(), tick+1)
			}
			tt.Close()
			s.Close()
		}
	})
}
