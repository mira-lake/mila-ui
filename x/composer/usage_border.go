package composer

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	// Enabled turns the composer card's outer perimeter into a remaining-usage progress border.
	Enabled bool
	// Remaining supplies the remaining quota percentage on a 0..100 scale (clamped).
	Remaining prop.Float64
	// Unknown marks Remaining as unavailable so the perimeter renders a quiet neutral track instead of an empty arc.
	Unknown prop.Bool
	// Style selects neutral monochrome or semantic warning/danger arc coloring.
	Style UsageBorderStyle
	// WarnAt sets the remaining percentage threshold for UsageBorderSemantic warning tone; invalid values default to DefaultUsageWarnAt.
	WarnAt float64
	// DangerAt sets the remaining percentage threshold for UsageBorderSemantic danger tone; invalid values default to DefaultUsageDangerAt.
	DangerAt float64
}

func readUsageBorder(u UsageBorderOptions) (float64, bool) {
	unknown := prop.ReadBool(u.Unknown)
	var rem float64
	if u.Remaining != nil {
		rem = u.Remaining()
	}
	return rem, unknown
}

func peekUsageBorder(u UsageBorderOptions) (float64, bool) {
	unknown := readers.PeekBool(u.Unknown)
	var rem float64
	if u.Remaining != nil {
		rem = readers.UntrackValue(u.Remaining)
	}
	return rem, unknown
}

type usageBorderTier uint8

const (
	usageTierNormal usageBorderTier = iota
	usageTierWarn
	usageTierDanger
	usageTierUnknown
)

type usageBorderSpec struct {
	trackColor  s.Color
	trackWidth  float32
	activeColor s.Color
	activeWidth float32
}

func resolveUsageThresholds(warnAt, dangerAt float64) (float64, float64) {
	warn := DefaultUsageWarnAt
	if uimath.IsFinite(warnAt) && warnAt > 0 && warnAt <= 100 {
		warn = warnAt
	}
	danger := DefaultUsageDangerAt
	if uimath.IsFinite(dangerAt) && dangerAt > 0 && dangerAt <= 100 {
		danger = dangerAt
	}
	if danger > warn {
		danger = warn
	}
	return warn, danger
}

func classifyUsageBorder(u UsageBorderOptions, rem float64, unknown bool) (frac float32, tier usageBorderTier) {
	if unknown || !uimath.IsFinite(rem) {
		return 0, usageTierUnknown
	}
	clamped := min(100, max(0, rem))
	warn, danger := resolveUsageThresholds(u.WarnAt, u.DangerAt)
	switch {
	case clamped <= danger:
		tier = usageTierDanger
	case clamped <= warn:
		tier = usageTierWarn
	default:
		tier = usageTierNormal
	}
	return float32(clamped / 100), tier
}

func resolveUsageTrack(
	tok theme.Tokens,
	unknown, depleted, isHover, isFocus bool,
	focusWidth float32,
) (s.Color, float32) {
	stroked := tok.Traits.StrokeElevation
	hc := tok.HighContrast
	if unknown {
		if stroked {
			switch {
			case isFocus:
				if hc {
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

	if stroked {
		switch {
		case isFocus:
			if depleted {
				if hc {
					return tok.Text.Primary, focusWidth
				}
				return tok.Border.Control, focusWidth
			}
			if hc {
				return tok.Border.Strong, theme.BorderWidthBase
			}
			return tok.Border.Subtle, theme.BorderWidthBase
		case isHover:
			if hc {
				return tok.Border.Subtle, theme.BorderWidthBase
			}
			return tok.Border.Hairline, theme.BorderWidthBase
		default:
			if hc {
				return tok.Border.Hairline, theme.BorderWidthBase
			}
			return tok.Border.Frame, theme.BorderWidthBase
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

	var activeColor s.Color
	stroked := tok.Traits.StrokeElevation
	switch style {
	case UsageBorderSemantic:
		tone := tok.Status.Success
		switch tier {
		case usageTierWarn:
			tone = tok.Status.Warning
		case usageTierDanger:
			tone = tok.Status.Danger
		}
		if stroked {
			switch {
			case isFocus:
				activeColor = tone.Text
			case isHover:
				activeColor = tone.Mark.Mix(tok.Text.Primary, 0.14)
			default:
				activeColor = tone.Mark
			}
		} else {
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
		switch {
		case stroked:
			switch {
			case isFocus:
				activeColor = tok.Text.Primary
			case isHover:
				activeColor = tok.Border.Strong.Mix(tok.Text.Primary, 0.58)
			default:
				activeColor = tok.Border.Strong.Mix(tok.Text.Primary, 0.12)
			}
		case theme.RelativeLuminance(tok.Surface.Canvas) < 0.5:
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

func styleCard(card ui.Element, view func() *composerFrame, hover *ui.Signal[bool]) {
	fraction := ui.NewAnimated(0, ui.Animation{Duration: theme.DurationNormal, Ease: ui.EaseOut})
	type usageSample struct {
		fracBits uint32
		tier     usageBorderTier
		enabled  bool
		reduced  bool
	}
	var (
		hasPrev bool
		prev    usageSample
	)
	readers.WatchAny(func() any {
		f := view()
		u := f.o.UsageBorder
		var frac float32
		tier := usageTierUnknown
		if u.Enabled {
			rem, unk := readUsageBorder(u)
			frac, tier = classifyUsageBorder(u, rem, unk)
		}
		return usageSample{fracBits: normFloat32(frac), tier: tier, enabled: u.Enabled, reduced: f.reduced}
	}, func(nextRaw, _ any) {
		cur := nextRaw.(usageSample)
		frac := math.Float32frombits(cur.fracBits)
		if hasPrev && prev.enabled && cur.enabled && !cur.reduced && cur.tier != usageTierUnknown && prev.tier != usageTierUnknown {
			fraction.Set(frac)
		} else {
			fraction.Jump(frac)
		}
		prev = cur
		hasPrev = true
	})
	card.Style(s.Dynamic(func() s.Attr {
		f := view()
		tok := f.tok
		tinted := resolvePlanTintAmount(f.plan, f.o.planTint) > 0
		oled := !tinted && tok.Traits.StrokeElevation
		edge, face := f.palette.border, f.palette.surface
		if oled {
			face = tok.Surface.Canvas
			mode := theme.OLEDFrameRest
			if hover.Get() && !f.o.disabled {
				mode = theme.OLEDFrameHover
			}
			edge = tok.OLEDFrameBorder(mode)
		}
		if f.focused && !f.o.disabled {
			edge = tok.Focus.Ring
			if oled {
				edge = tok.OLEDFrameBorder(theme.OLEDFrameFocus)
			}
		}
		if f.o.UsageBorder.Enabled {
			edge = s.Transparent
		}
		if f.state.att.dragActive || f.state.att.fileRefDragActive {
			edge = f.palette.dropVeilBorder
		}
		shadow := tok.Shadow.Card.Attr()
		if tok.Traits.SuppressShadows {
			shadow = s.Shadow(s.BoxShadow{})
		}
		if f.focused && !f.o.disabled && !f.o.UsageBorder.Enabled {
			if w := compactFocusWidth(*tok) - theme.BorderWidthBase; w > 0 {
				shadow = stroke(w, tok.Focus.Ring)
			}
		}
		return s.Of(s.Radius(tok.Radius.Panel), s.Background(face), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(edge), shadow, s.Disabled(s.Opacity(.6)))
	}))
	var path ui.Path
	ui.Effect(func() {
		f := view()
		if f.o.UsageBorder.Enabled {
			_, _ = readUsageBorder(f.o.UsageBorder)
			fraction.Get()
			hover.Get()
		}
		card.Repaint()
	})
	card.DrawOver(func(p *ui.Painter, r ui.Rect) {
		var f *composerFrame
		readers.Untrack(func() { f = view() })
		u := f.o.UsageBorder
		if !u.Enabled || r.W <= 2 || r.H <= 2 || !paintutil.VisibleOverlap(r, p.Visible()) || f.state.att.dragActive || f.state.att.fileRefDragActive {
			return
		}
		tok := composerTokens(p)
		rem, unk := peekUsageBorder(u)
		_, tier := classifyUsageBorder(u, rem, unk)
		v := min(1, max(0, fraction.Peek()))
		known := tier != usageTierUnknown
		spec := resolveUsageBorderSpec(*tok, f.palette, u.Style, tier, known && v <= 0, resolvePlanTintAmount(f.plan, f.o.planTint), hover.Peek() && !p.Disabled(), f.focused, p.Disabled())
		if !known || v < 1 || spec.activeColor.A == 0 {
			strokeRoundedPerimeter(p, &path, r, tok.Radius.Panel, spec.trackWidth, spec.trackColor, 1)
		}
		if known {
			strokeRoundedPerimeter(p, &path, r, tok.Radius.Panel, spec.activeWidth, spec.activeColor, v)
		}
	})
}

// strokeRoundedPerimeter paints either the closed inset-aligned card perimeter
// (frac >= 1) or the remaining clockwise fraction ending at the top-left corner
// tangent (0 < frac < 1), so the depleted opening grows clockwise from top-left.
// Sharing one path builder keeps 99% and 100% corner trajectories identical
// across rounded and sharp radius styles.
func strokeRoundedPerimeter(p *ui.Painter, path *ui.Path, r ui.Rect, radius, width float32, col s.Color, frac float32) {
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
