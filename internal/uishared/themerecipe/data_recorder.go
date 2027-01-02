package themerecipe

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// RecorderPulseStyle resolves the in-place recording breath ring ink and
// alpha envelope [minAlpha, maxAlpha] for tok.
func RecorderPulseStyle(tok *theme.Tokens, native *ui.Theme) (mark s.Color, minAlpha, maxAlpha float32) {
	if tok == nil {
		return s.Color{}, 0, 0
	}
	var resolve toggleResolver
	if native != nil {
		resolve = native.Resolve
	} else if tok.Native != nil {
		resolve = tok.Native.Resolve
	}
	mark = resolve.ink(tok.Accent.Blue.Mark)
	if tok.Traits.StrokeElevation {
		return mark, 0.08, 0.32
	}
	return mark, 0.04, 0.22
}

// InverseActionSurface resolves the interactive inverse surface color for a
// recorder anchor button before blending by activation progress.
func InverseActionSurface(tok *theme.Tokens, native *ui.Theme, hovered, pressed bool) s.Color {
	if tok == nil {
		return s.Color{}
	}
	var resolve toggleResolver
	if native != nil {
		resolve = native.Resolve
	} else if tok.Native != nil {
		resolve = tok.Native.Resolve
	}
	inverse := resolve.ink(tok.Surface.Inverse)
	onInverse := resolve.ink(tok.Text.OnInverse)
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
	var resolve toggleResolver
	if native != nil {
		resolve = native.Resolve
	} else if tok.Native != nil {
		resolve = tok.Native.Resolve
	}
	return resolve.ink(mutedRole), resolve.ink(tok.Text.Primary)
}
