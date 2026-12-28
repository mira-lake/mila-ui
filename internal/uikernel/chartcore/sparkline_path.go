package chartcore

func strokeIntersectsPlot(a, b float32) bool {
	return min(a, b) <= 1 && max(a, b) >= 0
}

// Keep complete runs for monotone tangents at the plot edges. Only
// samples with both missing and out-of-range values need this pass.
func (s SparklineSamples) emitVisibleRuns(stroke PathSink, r Rect, curve Curve, scale float32, clip bool) {
	w := newTrendWindow(r, scale)
	clipDefinedRuns(s.Xs, s.Ys, nil, func(from, to int) {
		for i := from + 1; i < to; i++ {
			if !strokeIntersectsPlot(s.Ys[i-1], s.Ys[i]) {
				continue
			}
			if clip {
				run := clipSeries{r: r, xs: s.Xs, ys: s.Ys, wide: s.Wide, from: from, count: to - from}
				w.traceRun(run, curve, stroke, nil)
			} else {
				emitCurveForward(stroke, nil, r, s.Xs, s.Ys, from, to, curve)
			}
			return
		}
	})
}

// BuildPaths emits the area and its visible stroke. A disconnected run
// entirely outside the domain can still contribute fill down to the baseline.
func (s SparklineSamples) BuildPaths(fill, stroke PathSink, r Rect, curve Curve, scale float32) (float32, float32) {
	if !s.StrokeVisible {
		stroke = nil
		if fill == nil {
			return 0, 1
		}
	}
	clip := s.NeedsClip(r.H, scale)
	if s.filterStroke && stroke != nil {
		s.emitVisibleRuns(stroke, r, curve, scale, clip)
		if fill == nil {
			return 0, 1
		}
		stroke = nil
	}
	if fill != nil {
		if clip {
			return ClipAreaPaths(fill, stroke, r, s.Xs, s.Ys, s.Lows, s.Wide, curve, scale)
		}
		BuildAreaAndLinePaths(fill, stroke, r, s.Xs, s.Lows, s.Ys, curve)
	} else if clip {
		ClipLinePath(stroke, r, s.Xs, s.Ys, s.Wide, curve, scale)
	} else {
		BuildLinePath(stroke, r, s.Xs, s.Ys, curve)
	}
	return 0, 1
}
