package composer

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// UsageBorderStyle selects the color treatment of the composer card's optional
// perimeter remaining-usage border.
type UsageBorderStyle uint8

const (
	// UsageBorderMonochrome (default) renders a quiet neutral stroke whose arc
	// length traces remaining quota without chromatic tinting. Its resting
	// gray stays below the keyboard focus ring.
	UsageBorderMonochrome UsageBorderStyle = iota
	// UsageBorderSemantic colors the remaining arc green above WarnAt, amber at
	// or below WarnAt, and red at or below DangerAt.
	UsageBorderSemantic
)

const (
	// DefaultUsageWarnAt is the default remaining percentage threshold (25%) at
	// or below which UsageBorderSemantic switches to warning amber.
	DefaultUsageWarnAt float64 = 25
	// DefaultUsageDangerAt is the default remaining percentage threshold (10%)
	// at or below which UsageBorderSemantic switches to danger red.
	DefaultUsageDangerAt float64 = 10

	usageBorderCubicKappa    float32 = 0.55228475
	usageBorderFocusedStroke float32 = 1.5
)

// UsageBorderOptions configures the optional perimeter remaining-usage border
// drawn along the composer card outline. Remaining is the subscription quota
// left, not context-window occupancy, which the toolbar context ring reports.
// The border is purely ambient visual feedback and intercepts no pointer input.
// In Plan mode with an explicit Options.PlanTint, the tint colors the arc in
// either Style.
//
// When Enabled is false (the zero value), the composer card keeps its ordinary
// border. When Enabled is true and Unknown is false, Remaining (0..100, clamped)
// keeps that fraction of the card perimeter lit while opening the depleted gap
// clockwise from the top-left corner tangent; 100 closes the full perimeter and
// 0 leaves only the quiet base track. When Unknown is true or Remaining is
// non-finite, the card renders a quiet full neutral track instead of an empty
// or tinted border. WarnAt and DangerAt apply only to UsageBorderSemantic,
// falling back to DefaultUsageWarnAt (25) and DefaultUsageDangerAt (10) when
// <= 0, > 100, or non-finite, with DangerAt clamped to at most WarnAt.
type UsageBorderOptions struct {
	Enabled   bool
	Remaining float64
	Unknown   bool
	Style     UsageBorderStyle
	WarnAt    float64
	DangerAt  float64
}

type usageBorderLocal struct {
	owner       *State
	initialized bool
	lastKnown   bool
	path        ui.Path
}

type usageBorderTier uint8

const (
	usageTierNormal usageBorderTier = iota
	usageTierWarn
	usageTierDanger
	usageTierUnknown
)

type usageBorderSpec struct {
	trackColor  ui.Color
	trackWidth  float32
	activeColor ui.Color
	activeWidth float32
}

func usageFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func resolveUsageThresholds(warnAt, dangerAt float64) (float64, float64) {
	warn := DefaultUsageWarnAt
	if usageFinite(warnAt) && warnAt > 0 && warnAt <= 100 {
		warn = warnAt
	}
	danger := DefaultUsageDangerAt
	if usageFinite(dangerAt) && dangerAt > 0 && dangerAt <= 100 {
		danger = dangerAt
	}
	if danger > warn {
		danger = warn
	}
	return warn, danger
}

func classifyUsageBorder(u UsageBorderOptions) (frac float32, tier usageBorderTier) {
	if u.Unknown || !usageFinite(u.Remaining) {
		return 0, usageTierUnknown
	}
	rem := min(100, max(0, u.Remaining))
	warn, danger := resolveUsageThresholds(u.WarnAt, u.DangerAt)
	switch {
	case rem <= danger:
		tier = usageTierDanger
	case rem <= warn:
		tier = usageTierWarn
	default:
		tier = usageTierNormal
	}
	return float32(rem / 100), tier
}

func resolveUsageTrack(
	tok theme.Tokens,
	unknown, depleted, isHover, isFocus bool,
	focusWidth float32,
) (ui.Color, float32) {
	if unknown {
		if tok.Mode == theme.AppearanceBlack {
			switch {
			case isFocus:
				if tok.HighContrast {
					return tok.Text.Primary, focusWidth
				}
				return tok.Border.Strong, focusWidth
			case isHover:
				return tok.Border.Subtle, theme.BorderWidthBase
			default:
				return tok.Border.Hairline, theme.BorderWidthBase
			}
		}
		switch {
		case isFocus:
			return tok.Border.Control, focusWidth
		case isHover:
			return tok.Border.Control, theme.BorderWidthBase
		default:
			return tok.Border.Base, theme.BorderWidthBase
		}
	}

	if tok.Mode == theme.AppearanceBlack {
		switch {
		case isFocus:
			if depleted {
				if tok.HighContrast {
					return tok.Text.Primary, focusWidth
				}
				return tok.Border.Control, focusWidth
			}
			if tok.HighContrast {
				return tok.Border.Strong, theme.BorderWidthBase
			}
			return tok.Border.Subtle, theme.BorderWidthBase
		case isHover:
			if tok.HighContrast {
				return tok.Border.Subtle, theme.BorderWidthBase
			}
			return tok.Border.Hairline, theme.BorderWidthBase
		default:
			if tok.HighContrast {
				return tok.Border.Hairline, theme.BorderWidthBase
			}
			return tok.Border.Hairline.Mix(tok.Surface.Canvas, 0.35), theme.BorderWidthBase
		}
	}

	switch {
	case isFocus:
		if depleted {
			return tok.Border.Control, focusWidth
		}
		return tok.Border.Base, theme.BorderWidthBase
	case isHover:
		return tok.Border.Subtle, theme.BorderWidthBase
	default:
		return tok.Border.Hairline, theme.BorderWidthBase
	}
}

func resolveUsageBorderSpec(
	tok theme.Tokens,
	palette composerPalette,
	style UsageBorderStyle,
	tier usageBorderTier,
	depleted bool,
	planTintAmount float32,
	hovered, focused, disabled bool,
) usageBorderSpec {
	active := !disabled
	isHover := active && hovered
	isFocus := active && focused

	focusWidth := usageBorderFocusedStroke
	if tok.HighContrast {
		focusWidth = max(focusWidth, compactFocusWidth(tok))
	}

	unknown := tier == usageTierUnknown
	track, trackWidth := resolveUsageTrack(tok, unknown, depleted, isHover, isFocus, focusWidth)
	if unknown {
		return usageBorderSpec{
			trackColor: track,
			trackWidth: trackWidth,
		}
	}

	activeWidth := theme.BorderWidthBase
	if isFocus {
		activeWidth = focusWidth
	}

	var activeColor ui.Color
	switch style {
	case UsageBorderSemantic:
		tone := tok.Status.Success
		switch tier {
		case usageTierWarn:
			tone = tok.Status.Warning
		case usageTierDanger:
			tone = tok.Status.Danger
		}
		switch tok.Mode {
		case theme.AppearanceBlack:
			switch {
			case isFocus:
				activeColor = tone.Text
			case isHover:
				activeColor = tone.Mark.Mix(tok.Text.Primary, 0.14)
			default:
				activeColor = tone.Mark
			}
		default:
			switch {
			case isFocus:
				activeColor = tone.Mark
			case isHover:
				activeColor = tone.Border.Mix(tone.Mark, 0.85)
			default:
				activeColor = tone.Border.Mix(tone.Mark, 0.68)
			}
		}
	default:
		switch tok.Mode {
		case theme.AppearanceBlack:
			switch {
			case isFocus:
				activeColor = tok.Text.Primary
			case isHover:
				activeColor = tok.Border.Strong.Mix(tok.Text.Primary, 0.58)
			default:
				activeColor = tok.Border.Strong.Mix(tok.Text.Primary, 0.12)
			}
		case theme.AppearanceDark:
			switch {
			case isFocus:
				activeColor = tok.Border.Strong.Mix(tok.Text.Primary, 0.56)
			case isHover:
				activeColor = tok.Border.Strong.Mix(tok.Text.Primary, 0.28)
			default:
				activeColor = tok.Border.Control.Mix(tok.Border.Strong, 0.72)
			}
		default:
			switch {
			case isFocus:
				activeColor = tok.Border.Strong.Mix(tok.Text.Primary, 0.36)
			case isHover:
				activeColor = tok.Border.Strong
			default:
				activeColor = tok.Border.Control.Mix(tok.Border.Strong, 0.42)
			}
		}
	}
	// An explicit Plan tint owns the arc color in every style; the arc length
	// still traces remaining quota.
	if planTintAmount > 0 {
		planArc := palette.plan.Border
		switch {
		case isFocus:
			planArc = palette.plan.Mark
		case isHover:
			planArc = palette.plan.Border.Mix(palette.plan.Mark, 0.65)
		}
		if planTintAmount < 1 {
			activeColor = activeColor.MixOklab(planArc, planTintAmount)
		} else {
			activeColor = planArc
		}
	}

	return usageBorderSpec{
		trackColor:  track,
		trackWidth:  trackWidth,
		activeColor: activeColor,
		activeWidth: activeWidth,
	}
}

func applyComposerUsageBorder(
	card ui.Element,
	state *State,
	wasEnabled bool,
	tok theme.Tokens,
	palette composerPalette,
	u UsageBorderOptions,
	planTintAmount float32,
	focused, disabled, reduced bool,
) {
	local := ui.Local(card, "composer-usage-border", func() usageBorderLocal { return usageBorderLocal{} })
	if local.owner != state {
		local.owner = state
		local.initialized = false
	}

	targetFrac, tier := classifyUsageBorder(u)
	known := tier != usageTierUnknown
	if !local.initialized || !wasEnabled || local.lastKnown != known || reduced {
		card.Jump("composer-usage-frac", targetFrac)
	}
	local.initialized = true
	local.lastKnown = known

	displayFrac := targetFrac
	if known && !reduced {
		displayFrac = card.AnimateTo("composer-usage-frac", targetFrac, ui.Animation{
			Duration: theme.DurationNormal,
			Ease:     ui.EaseOut,
		})
	}
	displayFrac = min(1, max(0, displayFrac))

	hovered := !disabled && card.Hovered()
	depleted := known && displayFrac <= 0
	spec := resolveUsageBorderSpec(tok, palette, u.Style, tier, depleted, planTintAmount, hovered, focused, disabled)

	radius := tok.Radius.Panel
	// Keep 1 DIP layout border transparent so the card box model never shifts
	// while the quiet base track and active arc share one exact path geometry.
	if tok.Mode == theme.AppearanceBlack {
		face := tok.Surface.Canvas
		if planTintAmount > 0 {
			face = palette.surface
		}
		card.Radius(radius).Background(face).Border(theme.BorderWidthBase, ui.Transparent).NoShadow()
	} else {
		card.Radius(radius).Background(palette.surface).Border(theme.BorderWidthBase, ui.Transparent)
		tok.Shadow.Card.Apply(card)
	}

	// Capture only plain geometry/color values so theme.Tokens never escapes into DrawOver.
	trackColor := spec.trackColor
	trackWidth := spec.trackWidth
	arcColor := spec.activeColor
	arcWidth := spec.activeWidth
	arcFrac := displayFrac
	drawArc := known && arcFrac > 0 && arcColor.A != 0
	pathBuf := &local.path
	card.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 2 || r.H <= 2 || !paintutil.VisibleOverlap(r, p.Visible()) {
			return
		}
		if !drawArc || arcFrac < 1 {
			strokeRoundedPerimeter(p, pathBuf, r, radius, trackWidth, trackColor, 1)
		}
		if drawArc {
			strokeRoundedPerimeter(p, pathBuf, r, radius, arcWidth, arcColor, arcFrac)
		}
	})
}

// strokeRoundedPerimeter paints either the closed inset-aligned card perimeter
// (frac >= 1) or the remaining clockwise fraction ending at the top-left corner
// tangent (0 < frac < 1), so the depleted opening grows clockwise from top-left.
// Sharing one path builder keeps 99% and 100% corner trajectories identical
// across rounded and sharp radius styles.
func strokeRoundedPerimeter(p *ui.Painter, path *ui.Path, r ui.Rect, radius, width float32, col ui.Color, frac float32) {
	if p == nil || path == nil || width <= 0 || col.A == 0 || frac <= 0 {
		return
	}
	half := width * 0.5
	x0, y0 := r.X+half, r.Y+half
	x1, y1 := r.X+r.W-half, r.Y+r.H-half
	if x1 <= x0 || y1 <= y0 {
		return
	}
	cr := max(float32(0), radius-half)
	cr = min(cr, min((x1-x0)*0.5, (y1-y0)*0.5))

	path.Reset()
	if cr <= 0 {
		path.Cap(ui.ButtCap).Join(ui.MiterJoin)
		path.MoveTo(x0, y0).LineTo(x1, y0).LineTo(x1, y1).LineTo(x0, y1).Close()
	} else {
		path.Cap(ui.RoundCap).Join(ui.RoundJoin)
		k := cr * usageBorderCubicKappa
		path.MoveTo(x0+cr, y0)
		path.LineTo(x1-cr, y0)
		path.CubeTo(x1-cr+k, y0, x1, y0+cr-k, x1, y0+cr)
		path.LineTo(x1, y1-cr)
		path.CubeTo(x1, y1-cr+k, x1-cr+k, y1, x1-cr, y1)
		path.LineTo(x0+cr, y1)
		path.CubeTo(x0+cr-k, y1, x0, y1-cr+k, x0, y1-cr)
		path.LineTo(x0, y0+cr)
		path.CubeTo(x0, y0+cr-k, x0+cr-k, y0, x0+cr, y0)
		path.Close()
	}
	if frac < 1 {
		path.Trim(1-frac, 1)
	}
	p.StrokePath(path, width, col)
}
