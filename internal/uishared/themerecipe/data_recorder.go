package themerecipe

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/recordercore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// RecorderPulseColor evaluates the in-place recording breath ring color for tok
// at elapsed = now.Sub(started).
func RecorderPulseColor(
	tok *theme.Tokens,
	native *ui.Theme,
	x, y, w, h float32,
	elapsed, period time.Duration,
	signal recordercore.InPlaceSignal,
	animPaused bool,
) s.Color {
	if tok == nil {
		return s.Color{}
	}
	var origin time.Time
	bounds := recordercore.Rect{X: x, Y: y, W: w, H: h}
	pf := recordercore.SampleInPlacePulse(bounds, origin.Add(elapsed), origin, period, signal, animPaused, tok.Traits.StrokeElevation)
	if !pf.Visible {
		return s.Color{}
	}
	mark := tok.Accent.Blue.Mark
	if native != nil && mark.Themed() {
		mark = native.Resolve(mark)
	}
	return mark.Alpha(pf.Alpha)
}

// InverseActionSurface resolves the interactive inverse surface color for a
// recorder anchor button before blending by activation progress.
func InverseActionSurface(tok *theme.Tokens, native *ui.Theme, hovered, pressed bool) s.Color {
	if tok == nil {
		return s.Color{}
	}
	inverse := tok.Surface.Inverse
	onInverse := tok.Text.OnInverse
	if native != nil {
		if inverse.Themed() {
			inverse = native.Resolve(inverse)
		}
		if onInverse.Themed() {
			onInverse = native.Resolve(onInverse)
		}
	}
	switch {
	case pressed:
		return inverse.Mix(onInverse, .18)
	case hovered:
		return inverse.Mix(onInverse, .08)
	default:
		return inverse
	}
}

// RecorderRecordingEdge returns the perimeter border color of an in-place
// recorder button while recording.
func RecorderRecordingEdge(tok *theme.Tokens, hovered, pressed bool) s.Color {
	if tok == nil {
		return s.Color{}
	}
	if tok.HighContrast || hovered || pressed {
		return tok.Accent.Blue.Mark
	}
	return tok.Accent.Blue.Border
}

// RecorderSoftEdge returns the perimeter border color of a soft-appearance
// recorder button or strip on stroke-elevated appearances.
func RecorderSoftEdge(tok *theme.Tokens, disabled, hovered, pressed bool) s.Color {
	if tok == nil || !tok.Traits.StrokeElevation {
		return s.Transparent
	}
	if disabled {
		return tok.Disabled.Border
	}
	switch {
	case pressed:
		return tok.Action.GhostBorderPressed
	case hovered:
		return tok.Border.Strong
	default:
		return tok.Border.Subtle
	}
}

// RecorderWaveformInks returns the resolved muted rail and active bar inks for
// a recorder audio waveform.
func RecorderWaveformInks(tok *theme.Tokens, native *ui.Theme) (muted, ink s.Color) {
	if tok == nil {
		return s.Color{}, s.Color{}
	}
	mutedRole := tok.Chart.Grid
	if tok.HighContrast {
		mutedRole = tok.Chart.Baseline
	}
	muted = mutedRole
	ink = tok.Text.Primary
	if native != nil {
		if muted.Themed() {
			muted = native.Resolve(muted)
		}
		if ink.Themed() {
			ink = native.Resolve(ink)
		}
	}
	return muted, ink
}
