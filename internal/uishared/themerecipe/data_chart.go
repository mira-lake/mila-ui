package themerecipe

import (
	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ChartEmphasisSurface returns the emphasized row or hover band fill for chart
// readouts and sparklines.
func ChartEmphasisSurface(tok *theme.Tokens) s.Color {
	if tok == nil {
		return s.Color{}
	}
	if tok.Traits.FlatRestingSurfaces {
		return tok.Selection.Surface
	}
	return tok.Surface.Hover
}

// ChartBarFill modulates a resolved bar fill toward Canvas for inactive series
// and unselected categories while preserving the original attenuation order.
func ChartBarFill(tok *theme.Tokens, base s.Color, dimSeries, dimCategory bool) s.Color {
	if tok == nil {
		return base
	}
	color := base
	if dimSeries {
		color = color.Mix(tok.Surface.Canvas, .78)
	}
	if dimCategory {
		color = color.Mix(tok.Surface.Canvas, .24)
	}
	return color
}

// ChartAreaFillPlan holds the resolved fill endpoints and paint mode for one
// area-chart series layer.
type ChartAreaFillPlan struct {
	// From is the top gradient stop or solid fill color.
	From s.Color
	// To is the bottom gradient stop when DrawGradient is true.
	To s.Color
	// DrawGradient reports whether to paint with a vertical linear gradient.
	DrawGradient bool
	// DrawSolid reports whether to paint with a flat solid fill.
	DrawSolid bool
}

// ChartAreaFill resolves the area-chart fill endpoints and paint mode for tone.
func ChartAreaFill(tok *theme.Tokens, tone theme.Tone, overlay, gradient, multiSeries, dimmed bool, gradTop, gradBottom float32) ChartAreaFillPlan {
	if !isFinite32(gradTop) {
		gradTop = 0
	} else {
		gradTop = clamp01Finite32(gradTop)
	}
	if !isFinite32(gradBottom) {
		gradBottom = 1
	} else {
		gradBottom = clamp01Finite32(gradBottom)
	}
	oledOverlay := tok != nil && tok.Traits.FlatRestingSurfaces && overlay
	if oledOverlay {
		from := tone.Border.Mix(tone.SurfacePressed, .35)
		if gradient {
			from = tone.Border
		}
		if multiSeries {
			from = tone.SurfacePressed.Mix(tone.Border, .25)
		}
		if dimmed {
			from = tone.Surface
		}
		to := s.Transparent
		if gradTop != 0 || gradBottom != 1 {
			from, to = from.MixOklab(to, gradTop), from.MixOklab(to, gradBottom)
		}
		return ChartAreaFillPlan{From: from, To: to, DrawGradient: true}
	}
	if gradient {
		from, to := tone.SurfacePressed, tone.Surface
		if !overlay {
			from, to = tone.SurfacePressed, tone.SurfaceHover
		}
		if dimmed {
			from, to = tone.Surface, s.Transparent
		}
		if gradTop != 0 || gradBottom != 1 {
			from, to = from.MixOklab(to, gradTop), from.MixOklab(to, gradBottom)
		}
		return ChartAreaFillPlan{From: from, To: to, DrawGradient: true}
	}
	fill := tone.SurfaceHover
	if !overlay {
		fill = tone.SurfacePressed
	}
	if dimmed {
		fill = tone.Surface
	}
	return ChartAreaFillPlan{From: fill, DrawSolid: true}
}

// ChartLineDimColor attenuates an inactive trend line or marker color toward Canvas.
func ChartLineDimColor(tok *theme.Tokens, color s.Color) s.Color {
	if tok == nil {
		return color
	}
	return color.Mix(tok.Surface.Canvas, chartcore.LineDimFactor(tok.Traits.FlatRestingSurfaces))
}

// ChartPieSectorFill attenuates an inactive pie sector color toward Canvas.
func ChartPieSectorFill(tok *theme.Tokens, base s.Color, dimmed, selected bool) s.Color {
	if tok == nil || !dimmed {
		return base
	}
	if selected {
		return base.Mix(tok.Surface.Canvas, .15)
	}
	return base.Mix(tok.Surface.Canvas, .52)
}

// ChartSparklineBarFill attenuates a dimmed sparkline bar color toward Canvas.
func ChartSparklineBarFill(tok *theme.Tokens, base s.Color, dimmed bool) s.Color {
	if tok == nil || !dimmed {
		return base
	}
	dim := float32(.58)
	if tok.Traits.FlatRestingSurfaces {
		dim = .35
	}
	return base.Mix(tok.Surface.Canvas, dim)
}
