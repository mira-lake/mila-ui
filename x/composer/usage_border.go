package composer

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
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

	if stroked || theme.RelativeLuminance(tok.Surface.Canvas) < 0.5 {
		if isFocus && depleted {
			if stroked && hc {
				return tok.Text.Primary, focusWidth
			}
			if stroked {
				return tok.Border.Strong, focusWidth
			}
			return tok.Border.Control, focusWidth
		}
		if (isFocus || isHover) && (!stroked || hc) {
			return tok.Border.Strong, theme.BorderWidthBase
		}
		return tok.Border.Control, theme.BorderWidthBase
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
	tier usageTier,
	depleted bool,
	planTintAmount float32,
	hovered, focused, disabled bool,
) usageSpec {
	active := !disabled
	isHover := active && hovered
	isFocus := active && focused

	focusWidth := usageBorderFocusedStroke
	if tok.HighContrast {
		focusWidth = max(focusWidth, compactFocusWidth(tok))
	}

	unknown := tier == usageUnknown
	track, trackWidth := resolveUsageTrack(tok, unknown, depleted, isHover, isFocus, focusWidth)
	if unknown {
		return usageSpec{
			TrackColor: track,
			TrackWidth: trackWidth,
		}
	}

	activeWidth := theme.BorderWidthBase
	if isFocus {
		activeWidth = focusWidth
	}

	var activeColor s.Color
	stroked := tok.Traits.StrokeElevation
	darkCanvas := stroked || theme.RelativeLuminance(tok.Surface.Canvas) < 0.5
	switch style {
	case UsageBorderSemantic:
		tone := tok.Status.Success
		switch tier {
		case usageNormal:
			tone = tok.Status.Success
		case usageWarn:
			tone = tok.Status.Warning
		case usageDanger:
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
		if darkCanvas {
			hoverMix, restMix := float32(0.52), float32(0.25)
			if stroked {
				hoverMix, restMix = 0.58, 0.20
			}
			switch {
			case isFocus:
				activeColor = tok.Text.Primary
			case isHover:
				activeColor = tok.Border.Strong.Mix(tok.Text.Primary, hoverMix)
			default:
				activeColor = tok.Border.Strong.Mix(tok.Text.Primary, restMix)
			}
		} else {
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

	return usageSpec{
		TrackColor:  track,
		TrackWidth:  trackWidth,
		ActiveColor: activeColor,
		ActiveWidth: activeWidth,
	}
}

func styleCard(card ui.Element, view func() *composerFrame, hover *ui.Signal[bool]) {
	c := ui.Current()
	pace := motion.PaceOf(motion.CadenceInteractive)
	var progress usageProgress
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
			u := f.o.UsageBorder
			rem, unk := readUsageBorder(u)
			frac, tier := classifyUsage(rem, unk, u.WarnAt, u.DangerAt)
			progress.update(c.Now(), frac, tier != usageUnknown, f.reduced)
			pace.Get()
			hover.Get()
		} else {
			progress = usageProgress{}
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
		_, tier := classifyUsage(rem, unk, u.WarnAt, u.DangerAt)
		v, moving := progress.value(p.Now())
		if moving {
			rate := pace.Peek()
			// At automatic speed, request the first visible step on the next
			// display refresh. Pace subsequent paints and honor explicit caps.
			if progress.firstPaint && rate.FPS == motion.FPSAuto {
				rate.SoftwareFPS = 0
			}
			motion.RequestFrame(p, rate)
			progress.firstPaint = false
		}
		known := tier != usageUnknown
		spec := resolveUsageBorderSpec(*tok, f.palette, u.Style, tier, known && v <= 0, resolvePlanTintAmount(f.plan, f.o.planTint), hover.Peek() && !p.Disabled(), f.focused, p.Disabled())
		if theme.RelativeLuminance(tok.Surface.Canvas) < 0.5 {
			x0, y0 := float32(math.Round(float64(r.X))), float32(math.Round(float64(r.Y)))
			r = ui.Rect{X: x0, Y: y0, W: float32(math.Round(float64(r.X+r.W))) - x0, H: float32(math.Round(float64(r.Y+r.H))) - y0}
		}
		paintPerimeter(p, &path, r, tok.Radius.Panel, spec, known, v)
	})
}
