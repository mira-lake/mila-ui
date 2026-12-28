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
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPlotReleaseSources(t *testing.T) {
	var r plotRelease
	r.press()
	if !r.enabled {
		t.Error("accessibility press rejected without raw events")
	}
	r.observe(ui.InputEvent{Kind: ui.InputPointerDown})
	r.press()
	if r.enabled {
		t.Error("physical release without enabled observation accepted")
	}
	r.observe(ui.InputEvent{Kind: ui.InputPointerUp, Canceled: true})
	if r.enabled {
		t.Error("accepted canceled release")
	}
	r.observe(ui.InputEvent{Kind: ui.InputPointerDown})
	r.press()
	r.observe(ui.InputEvent{Kind: ui.InputPointerUp})
	if !r.enabled {
		t.Error("rejected enabled physical release")
	}
}

func TestPlotDisplayFrameWake(t *testing.T) {
	ui.TakeTurn(t)
	wakes := 0
	var guard *plotMotion
	tt := ui.NewTester(func() {
		area := ui.Box().Style(style.Size(100))
		guard = bindPlotMotion(area, ui.NewSignal(false), ui.NewSignal(false), func() {})
		guard.pace = ui.NewSignal(motion.FramePace{})
		guard.onWake = func() { wakes++ }
		area.Draw(func(p *ui.Painter, r ui.Rect) {
			if wakes == 0 {
				guard.next(p)
				guard.next(p)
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
