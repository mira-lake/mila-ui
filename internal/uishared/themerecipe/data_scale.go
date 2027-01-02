package themerecipe

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	progressCustomActivePeak   = .76
	progressCustomActiveTrough = .52
)

// HeatmapDimmedFill attenuates a non-matching heatmap cell fill toward the
// resolved zero-level base color during legend highlighting.
func HeatmapDimmedFill(base, fill s.Color) s.Color {
	return base.Mix(fill, 0.2)
}

// HeatmapInteractiveFill blends a heatmap cell fill toward the resolved focus
// ring on pointer press or hover.
func HeatmapInteractiveFill(tok *theme.Tokens, native *ui.Theme, fill s.Color, hovered, pressed bool) s.Color {
	if tok == nil || (!pressed && !hovered) {
		return fill
	}
	var resolve toggleResolver
	if native != nil {
		resolve = native.Resolve
	} else if tok.Native != nil {
		resolve = tok.Native.Resolve
	}
	focusColor := resolve.ink(tok.Focus.Ring)
	if pressed {
		return fill.Mix(focusColor, 0.4)
	}
	return fill.Mix(focusColor, 0.2)
}

// HeatmapDimmedZeroOutline attenuates a zero-level cell perimeter hairline
// toward the resolved zero-level base color during legend highlighting.
func HeatmapDimmedZeroOutline(base, outline s.Color) s.Color {
	return base.Mix(outline, 0.35)
}

// CapacityGlossFill resolves the capacity bar override color against native
// (falling back to tok.Native and Accent.Blue.Mark) and blends the gloss
// highlight toward Text.Primary.
func CapacityGlossFill(tok *theme.Tokens, native *ui.Theme, rawOverride s.Color) s.Color {
	if tok == nil {
		return s.Color{}
	}
	var resolve toggleResolver
	if native != nil {
		resolve = native.Resolve
	} else if tok.Native != nil {
		resolve = tok.Native.Resolve
	}
	col := resolve.ink(rawOverride)
	if !col.IsSet() || col.A == 0 {
		col = resolve.ink(tok.Accent.Blue.Mark)
	}
	primary := resolve.ink(tok.Text.Primary)
	return col.Mix(primary, .12)
}

// ProgressRingPlan holds the track, completed, active-peak, and active-trough
// colors for a progress ring.
type ProgressRingPlan struct {
	// Track is the unfilled rail stroke color.
	Track s.Color
	// Complete is the completed arc stroke color.
	Complete s.Color
	// Active is the breathing peak stroke color for in-progress arcs.
	Active s.Color
	// ActiveDim is the breathing trough stroke color for in-progress arcs.
	ActiveDim s.Color
}

// ProgressRingColors resolves progress ring track, completed, and breathing
// peak/trough colors for tok and an optional custom color override.
func ProgressRingColors(tok *theme.Tokens, native *ui.Theme, custom s.Color) ProgressRingPlan {
	if tok == nil {
		return ProgressRingPlan{}
	}
	plan := ProgressRingPlan{
		Track:     tok.Progress.Track,
		Complete:  tok.Progress.Active,
		Active:    tok.Progress.ActiveDim,
		ActiveDim: tok.Progress.Complete,
	}
	var resolve toggleResolver
	if native != nil {
		resolve = native.Resolve
	} else if tok.Native != nil {
		resolve = tok.Native.Resolve
	}
	if custom.IsSet() {
		custom = resolve.ink(custom)
	}
	if custom.A != 0 {
		plan.Track = resolve.ink(plan.Track)
		plan.Complete = custom
		plan.Active = plan.Track.Mix(plan.Complete, progressCustomActivePeak)
		plan.ActiveDim = plan.Track.Mix(plan.Complete, progressCustomActiveTrough)
	}
	return plan
}

// StatusSegmentDisabledMix attenuates a resolved status segment color toward
// the resolved disabled-text anchor.
func StatusSegmentDisabledMix(base, disabledAnchor s.Color) s.Color {
	return base.Mix(disabledAnchor, .48)
}

// TableRowBaseSurface returns the resting cell background for table rows.
func TableRowBaseSurface(tok *theme.Tokens) s.Color {
	if tok == nil || tok.Traits.FlatRestingSurfaces {
		return s.Transparent
	}
	return tok.Surface.Base
}

// TableValueBarFill returns the bar fill surface for a neutral or toned table
// value bar.
func TableValueBarFill(tok *theme.Tokens, neutral bool, tone theme.Tone) s.Color {
	if tok == nil {
		return s.Color{}
	}
	if neutral {
		if tok.Traits.FlatRestingSurfaces {
			return tok.Status.Neutral.SurfaceHover
		}
		return tok.Surface.Hover
	}
	if tok.Traits.FlatRestingSurfaces {
		return tone.SurfacePressed
	}
	return tone.SurfaceHover
}

// TerrainFacetEmphasis overlays row/column crosshair and selection emphasis
// onto a shaded terrain facet fill using the resolved selection mark color.
func TerrainFacetEmphasis(fill, mark s.Color, activeLine, selected bool) s.Color {
	if activeLine {
		fill = fill.Mix(mark, .28)
	}
	if selected {
		fill = fill.Mix(mark, .25)
	}
	return fill
}
