package chartcore

import (
	"math"
	"testing"
)

// Reference projections use complete intermediate stacks and independent
// binary searches to check direct geometry writes and monotonic sampling.

// Segment is a stacked interval from Lo to Hi in data units.
type Segment struct {
	Lo, Hi float64
}

// Stacking selects how multiple series are piled at each observation index.
type Stacking uint8

const (
	// StackingStandard piles positive values up from zero and negative values down.
	StackingStandard Stacking = iota
	// StackingNormalized piles values as shares of the sum of absolute magnitudes.
	StackingNormalized
	// StackingCenter piles values symmetrically around zero.
	StackingCenter
)

// Stack piles series values at each observation index according to how.
// Missing (NaN) or out-of-range values contribute zero height.
func Stack(series [][]float64, how Stacking) [][]Segment {
	n := 0
	for _, s := range series {
		n = max(n, len(s))
	}
	out := make([][]Segment, len(series))
	for s := range series {
		out[s] = make([]Segment, n)
	}
	value := func(s, i int) float64 {
		if i >= len(series[s]) || math.IsNaN(series[s][i]) {
			return 0
		}
		return series[s][i]
	}
	for i := range n {
		up, down, total := 0.0, 0.0, 0.0
		divisor := 0.0
		if how == StackingNormalized {
			for k := range series {
				divisor = max(divisor, math.Abs(value(k, i)))
			}
		}
		for s := range series {
			v := value(s, i)
			if divisor > 0 {
				v /= divisor
				total += math.Abs(v)
			}
			switch {
			case how == StackingCenter:
				out[s][i] = Segment{Lo: up, Hi: up + v}
				up += v
			case v < 0:
				out[s][i] = Segment{Lo: down + v, Hi: down}
				down += v
			default:
				out[s][i] = Segment{Lo: up, Hi: up + v}
				up += v
			}
		}
		if how == StackingStandard {
			continue
		}
		shift, scale := 0.0, 1.0
		switch how {
		case StackingCenter:
			shift = -up / 2
		case StackingNormalized:
			if total > 0 {
				scale = total
			}
		}
		for s := range series {
			seg := &out[s][i]
			seg.Lo, seg.Hi = (seg.Lo+shift)/scale, (seg.Hi+shift)/scale
		}
	}
	return out
}

// SparklineEvalCurve evaluates curve (xs, ys) at horizontal fraction x.
func SparklineEvalCurve(xs, ys, slopes []float32, curve Curve, x float32) float32 {
	n := min(len(xs), len(ys))
	if n == 0 || math.IsNaN(float64(x)) {
		return 0.5
	}
	if x <= xs[0] || n == 1 {
		return ys[0]
	}
	if x >= xs[n-1] {
		return ys[n-1]
	}
	lo, hi := 1, n-1
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if xs[mid] < x {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return sparklineInterval(xs[:n], ys[:n], slopes, curve, x, lo)
}

func TestStackProjectionMatchesReference(t *testing.T) {
	for _, mode := range []AreaMode{AreaStacked, AreaNormalized} {
		data := TrendSnapshot{Points: []TrendPoint{{ID: "x"}, {ID: "y", X: 1}}, Series: []TrendSeries{{ID: "a", Values: []float64{3, 7}}, {ID: "b", Values: []float64{4, 5}}}}
		how := StackingNormalized
		if mode == AreaStacked {
			how = StackingStandard
			data.Series[1].Values[0] = -4
		}
		var s TrendState
		if _, err := s.Replace(data, false); err != nil {
			t.Fatal(err)
		}
		got := s.AreaGeometry(mode)
		want := Stack([][]float64{data.Series[0].Values, data.Series[1].Values}, how)
		for k, row := range want {
			for i, seg := range row {
				a, b := got.Low[k][i], got.High[k][i]
				if math.Abs(min(a, b)-seg.Lo) > 1e-14 || math.Abs(max(a, b)-seg.Hi) > 1e-14 {
					t.Errorf("series %d point %d got [%g,%g], want %v", k, i, a, b, seg)
				}
			}
		}
	}
}
