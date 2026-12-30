package chart

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPlotReleaseSources(t *testing.T) {
	var r plotRelease
	r.press()
	if !r.enabled {
		t.Error("accessibility press rejected without raw events")
	}
	r.pressed = true
	r.press()
	if r.enabled {
		t.Error("physical release without enabled observation accepted")
	}
	r.observe(ui.InputEvent{Kind: ui.InputPointerUp, Canceled: true})
	if r.enabled {
		t.Error("accepted canceled release")
	}
	r.pressed = true
	r.press()
	r.observe(ui.InputEvent{Kind: ui.InputPointerUp})
	if !r.enabled {
		t.Error("rejected enabled physical release")
	}
}

func TestPlotDisplayFrameWake(t *testing.T) {
	ui.TakeTurn(t)
	wakes := 0
	var wakeAt time.Time
	var guard *plotMotion
	tt := ui.NewTester(func() {
		area := ui.Box().Style(style.Size(100))
		guard = bindTrendMotion(area, ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(motion.FramePace{}), func() {})
		guard.onWake = func() { wakes++; wakeAt = guard.ctx.Now() }
		area.Draw(func(p *ui.Painter, r ui.Rect) {
			if wakes == 0 {
				guard.next(p)
				guard.next(p)
			} else if !wakeAt.IsZero() {
				if !wakeAt.Equal(p.Now()) {
					t.Errorf("woke %s before paint", p.Now().Sub(wakeAt))
				}
				wakeAt = time.Time{}
			}
		})
	}, 100, 100)
	defer tt.Close()
	for range 4 {
		tt.Frame()
	}
	if wakes != 1 || guard.pacer.Pending() {
		t.Fatalf("display-paced wakes %d, pending timer %t", wakes, guard.pacer.Pending())
	}
}

func trendPaintFixture(t testing.TB) (*lineChartPaint, *LineChartState) {
	d := LineChartSnapshot{Points: []LineChartPoint{{ID: "p"}}}
	for i := range 24 {
		d.Series = append(d.Series, LineChartSeries{ID: fmt.Sprint(i), Values: []float64{1}})
	}
	var s LineChartState
	if err := s.Replace(d); err != nil {
		t.Fatal(err)
	}
	var m lineChartPaint
	m.prepare(time.Unix(1, 0), &s, []float32{.5}, chartcore.NewLinear(0, 2), true, nil)
	for k, v := range m.core.Series {
		v.Hidden = k%2 != 0
	}
	return &m, &s
}

func TestTrendSkipsHiddenTones(t *testing.T) {
	m, s := trendPaintFixture(t)
	tok := theme.Resolve(theme.AppearanceDark, false)
	m.resolveColors(nil, tok, s, paintutil.TokenStamp(tok))
	for k, v := range m.visuals {
		if m.core.Series[k].Hidden && v.tone != (theme.Tone{}) {
			t.Fatalf("computed hidden tone %d", k)
		}
		if !m.core.Series[k].Hidden && v.tone != chartDataTone(tok, v.color) {
			t.Fatalf("missing tone %d", k)
		}
	}
}

func TestTrendToneInvalidation(t *testing.T) {
	m, s := trendPaintFixture(t)
	light := theme.Resolve(theme.AppearanceLight, false)
	dark := theme.Resolve(theme.AppearanceDark, false)
	s.seriesColors[0] = dark.Chart.Series[0]
	for _, tok := range []*theme.Tokens{light, dark} {
		stamp := paintutil.TokenStamp(tok)
		m.resolveColors(nil, tok, s, stamp)
		if m.visuals[0].tone != chartDataTone(tok, s.seriesColors[0]) {
			t.Error("theme switch kept a stale tone")
		}
		s.seriesColors[0] = tok.Chart.Series[1]
		m.resolveColors(nil, tok, s, 0)
		m.resolveColors(nil, tok, s, stamp)
		if m.visuals[0].tone != chartDataTone(tok, s.seriesColors[0]) {
			t.Error("color change between inspections kept a stale tone")
		}
	}
}

func BenchmarkTrendPaintTones(b *testing.B) {
	m, s := trendPaintFixture(b)
	tok := theme.Resolve(theme.AppearanceDark, false)
	stamp := paintutil.TokenStamp(tok)
	for b.Loop() {
		m.resolveColors(nil, tok, s, stamp)
	}
}

func TestPlotReleaseAfterChildPress(t *testing.T) {
	ui.TakeTurn(t)
	var r plotRelease
	var childPress, plotPress bool
	tt := ui.NewTester(func() {
		area := ui.Box().Style(style.Size(100))
		r.bind(area)
		area.OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerPress {
				r.press()
				plotPress = true
			}
		})
		area.Children(func() {
			ui.Box().Style(style.Size(50)).OnPointer(func(ev ui.PointerEvent) {
				if ev.Kind == ui.PointerPress {
					childPress = true
				}
			})
		})
	}, 200, 200)
	defer tt.Close()
	tt.Frame()
	tt.Press(ui.Point{X: 25, Y: 25}, 0)
	tt.Release(ui.Point{X: 150, Y: 150})
	if !childPress || plotPress {
		t.Fatalf("child=%t plot=%t", childPress, plotPress)
	}
	// A subsequent accessibility press has no raw input events.
	r.press()
	if !r.enabled {
		t.Error("child press poisoned the next accessibility action")
	}
	tt.Press(ui.Point{X: 75, Y: 75}, 0)
	if !plotPress || r.enabled {
		t.Error("physical press bypassed release observation")
	}
	tt.Release(ui.Point{X: 75, Y: 75})
	if !r.enabled {
		t.Error("valid release was dropped")
	}
}

func TestTrendDisplayFrameReadout(t *testing.T) {
	ui.TakeTurn(t)
	var s LineChartState
	data := LineChartSnapshot{
		Points: []LineChartPoint{{ID: "a"}, {ID: "b", X: 1}, {ID: "c", X: 10}},
		Series: []LineChartSeries{{ID: "series", Label: "Metric", Values: []float64{50, 50, 50}}},
	}
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	s.Inspect("b")
	tt := ui.NewTester(func() {
		trendChart(&s, LineChartOptions{
			Label: prop.Str("Motion"), HideLegend: true,
			Range: func() *LineChartRange { return &LineChartRange{Max: 100} },
		}, nil, ui.NewSignal(motion.FramePace{}))
	}, 800, 340)
	defer tt.Close()
	tt.Advance(time.Second)
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Motion")
	if !ok {
		t.Fatal("missing plot")
	}
	before, _ := s.core.XPositions()
	from := before[1]
	data.Points[1].X = 9
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	start := tt.Now()
	tt.Frame()
	box, found := tt.AccessByRole(ui.RoleScroll, "")
	progress := chartcore.EaseOutCubic(start, tt.Now(), lineMotionDuration)
	xs, _ := s.core.XPositions()
	x := plot.Bounds.X + plot.Bounds.W*(from+(xs[1]-from)*progress)
	if !found || box.Bounds.X <= x && x <= box.Bounds.X+box.Bounds.W {
		t.Errorf("readout %v overlaps moving marker x=%g at q=%g", box.Bounds, x, progress)
	}
	s.Inspect("")
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("dismissal stopped the data transition")
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Animating() || tt.Timers() != 0 {
		t.Error("settled readout kept scheduling frames")
	}
	s.Inspect("c")
	tt.Frame()
	s.Inspect("b")
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("readout did not start")
	}
	s.Inspect("")
	tt.Frame()
	if tt.FrameRequested() || tt.Animating() || tt.Timers() != 0 {
		t.Fatal("dismissed readout kept scheduling frames")
	}
}

func TestTrendReadoutMotionAllocations(t *testing.T) {
	var m lineReadoutMotion
	avail := chartcore.Rect{X: 4, Y: 4, W: 800, H: 240}
	now := time.Unix(1, 0)
	anchors := []float32{20, 60, 180}
	step := 0
	if n := testing.AllocsPerRun(100, func() {
		step = 1 - step
		now = now.Add(theme.DurationPress / 3)
		m.place(now, step, avail, 184, 112, 320+float32(step)*70, anchors, false)
	}); n != 0 {
		t.Fatalf("retargeting allocated %g times per step", n)
	}
}
