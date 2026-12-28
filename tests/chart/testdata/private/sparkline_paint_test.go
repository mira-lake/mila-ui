package chart

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSparklineWashOnlyWhenUsed(t *testing.T) {
	tok := theme.Resolve(theme.AppearanceLight, false)
	for _, tc := range []struct {
		area     bool
		selected int
		want     bool
	}{{false, -1, false}, {false, 0, true}, {true, -1, true}} {
		wash := sparklineWash(tok, tok.Text.Primary, SparklineOptions{Area: tc.area}, tc.selected)
		if (wash != (style.Color{})) != tc.want {
			t.Errorf("wash %v for %+v", wash, tc)
		}
	}
}

func BenchmarkSparklineRestingWash(b *testing.B) {
	tok := theme.Resolve(theme.AppearanceLight, false)
	for b.Loop() {
		for range 24 {
			sparklineWash(tok, tok.Text.Primary, SparklineOptions{Static: true}, -1)
		}
	}
}

func shrinkPaint(t testing.TB, n int) sparklinePaint {
	var s SparklineState
	points := make([]SparklinePoint, 4096)
	for i := range points {
		points[i] = SparklinePoint{ID: fmt.Sprint(i), Value: float64(i)}
	}
	m := newSparklinePaint()
	for _, count := range []int{len(points), n} {
		if err := s.Replace(SparklineSnapshot{Points: points[:count]}); err != nil {
			t.Fatal(err)
		}
		xs, y, base, _ := m.geometry(&s, SparklineLine, false, chartcore.Range{}, false)
		m.prepare(time.Unix(1, 0), &s, xs, y, base, SparklineLine, chartcore.CurveLinear, true)
		if count == len(points) {
			m.barMarks = make([]chartcore.SparklineBarMark, count)
			m.path.MoveTo(0, 0).LineTo(100, 100)
			m.cachedArea = &m.areaPath
		}
	}
	return m
}

func TestSparklinePaintShrinks(t *testing.T) {
	for _, n := range []int{0, 8} {
		m := shrinkPaint(t, n)
		if cap(m.barMarks) > 512 || m.cachedArea != nil || m.path.Bounds().W > 0 {
			t.Errorf("after shrinking to %d, retained %d marks and path width %g", n, cap(m.barMarks), m.path.Bounds().W)
		}
	}
}

func BenchmarkSparklinePaintShrink(b *testing.B) {
	var m sparklinePaint
	for b.Loop() {
		m = shrinkPaint(b, 8)
	}
	b.ReportMetric(float64(cap(m.barMarks)), "retained-marks")
}
