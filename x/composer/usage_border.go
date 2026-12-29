package composer

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// UsageBorderStyle selects the color treatment of the composer card's optional
// perimeter remaining-usage border.
type UsageBorderStyle uint8

const (
	// UsageBorderMonochrome (default) renders a quiet neutral stroke at rest
	// whose arc length traces remaining quota without chromatic tinting. When
	// focused, the full perimeter shifts to the theme's focus ring color (a
	// bright remaining segment paired with a subdued used track).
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
// 0 leaves only the quiet base track. When focused, the full perimeter uses a
// uniform focus stroke width: UsageBorderMonochrome shifts both segments to the
// theme focus color (bright remaining arc, subdued used track; monochrome white
// and gray-white in pure black), UsageBorderSemantic and PlanTint keep their
// chromatic hue with a matching subdued used track while Remaining > 0, Unknown
// renders the full perimeter in the focus color, and 0% renders the full
// perimeter in the subdued focus track without flashing red or green. When
// Unknown is true or Remaining is non-finite while unfocused, the card renders
// a quiet full neutral track instead of an empty or tinted border. WarnAt and
// DangerAt apply only to UsageBorderSemantic, falling back to
// DefaultUsageWarnAt (25) and DefaultUsageDangerAt (10) when <= 0, > 100, or
// non-finite, with DangerAt clamped to at most WarnAt.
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
	if prop.ReadBool(u.Unknown) {
		return 0, true
	}
	if u.Remaining == nil {
		return 0, false
	}
	return u.Remaining(), false
}

func resolveUsageTrack(
	tok theme.Tokens,
	unknown, isHover, stroked, darkElevated bool,
) (s.Color, float32) {
	switch {
	case unknown && !stroked:
		if isHover {
			return tok.Border.Control, theme.BorderWidthBase
		}
		return tok.Border.Base, theme.BorderWidthBase
	case !unknown && darkElevated:
		if isHover {
			return tok.Border.Strong, theme.BorderWidthBase
		}
		return tok.Border.Control, theme.BorderWidthBase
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

	hc := tok.HighContrast
	stroked := tok.Traits.StrokeElevation
	unknown := tier == usageUnknown

	if isFocus {
		focusWidth := usageBorderFocusedStroke
		if hc {
			focusWidth = max(focusWidth, compactFocusWidth(tok))
		}
		if unknown {
			return usageSpec{
				TrackColor: tok.Focus.Ring,
				TrackWidth: focusWidth,
			}
		}
		if depleted {
			// Keep exhausted quota quiet instead of flashing semantic red or
			// Plan green while still signaling active focus around the full ring.
			return usageSpec{
				TrackColor:  themerecipe.FocusedPerimeterTrack(&tok, tok.Focus.Ring, palette.surface, true, hc),
				TrackWidth:  focusWidth,
				ActiveColor: tok.Focus.Ring,
				ActiveWidth: focusWidth,
			}
		}

		var activeColor s.Color
		switch style {
		case UsageBorderSemantic:
			tone := tok.Status.Success
			switch tier {
			case usageWarn:
				tone = tok.Status.Warning
			case usageDanger:
				tone = tok.Status.Danger
			}
			if stroked || hc {
				activeColor = tone.Text
			} else {
				activeColor = tone.Mark
			}
		default:
			activeColor = tok.Focus.Ring
		}
		// An explicit Plan tint owns the arc color in every style; the arc length
		// still traces remaining quota.
		if planTintAmount > 0 {
			planArc := palette.plan.Mark
			if stroked || hc {
				planArc = palette.plan.Text
			}
			if planTintAmount < 1 {
				activeColor = activeColor.MixOklab(planArc, planTintAmount)
			} else {
				activeColor = planArc
			}
		}
		monochrome := style != UsageBorderSemantic && planTintAmount == 0
		return usageSpec{
			TrackColor:  themerecipe.FocusedPerimeterTrack(&tok, activeColor, palette.surface, monochrome, hc),
			TrackWidth:  focusWidth,
			ActiveColor: activeColor,
			ActiveWidth: focusWidth,
		}
	}

	// Standard stroked-elevation (pure black) canvases stay quiet while unfocused
	// so focusing produces a clear brightness jump; high contrast keeps control elevation.
	darkElevated := (!stroked || hc) && theme.RelativeLuminance(tok.Surface.Canvas) < 0.5
	track, trackWidth := resolveUsageTrack(tok, unknown, isHover, stroked, darkElevated)
	if unknown {
		return usageSpec{
			TrackColor: track,
			TrackWidth: trackWidth,
		}
	}

	var activeColor s.Color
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
			if isHover {
				activeColor = tone.Mark.Mix(tok.Text.Primary, 0.14)
			} else {
				activeColor = tone.Mark
			}
		} else {
			if isHover {
				activeColor = tone.Border.Mix(tone.Mark, 0.85)
			} else {
				activeColor = tone.Border.Mix(tone.Mark, 0.68)
			}
		}
	default:
		// Keep the track at control contrast on elevated dark canvases while
		// the arc brightens on interaction.
		if darkElevated && !depleted && planTintAmount == 0 {
			track = tok.Border.Control
		}
		switch {
		case darkElevated && isHover:
			activeColor = tok.Border.Strong.Mix(tok.Text.Primary, 0.92)
		case darkElevated:
			activeColor = tok.Border.Strong.Mix(tok.Text.Primary, 0.84)
		case isHover && stroked:
			// Step only partway toward Text.Secondary so hover stays well below Focus.Ring.
			activeColor = tok.Text.Tertiary
		case isHover:
			activeColor = tok.Text.Secondary
		default:
			activeColor = tok.Text.Muted
		}
	}
	// An explicit Plan tint owns the arc color in every style; the arc length
	// still traces remaining quota.
	if planTintAmount > 0 {
		planArc := palette.plan.Border
		if isHover {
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
		ActiveWidth: theme.BorderWidthBase,
	}
}

func styleCard(card ui.Element, view func() *composerFrame, hover *ui.Signal[bool]) {
	c := ui.Current()
	pace := motion.PaceOf(motion.CadenceInteractive)
	var progress usageProgress
	var tier usageTier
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
			var frac float32
			frac, tier = classifyUsage(rem, unk, u.WarnAt, u.DangerAt)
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
		disabled := p.Disabled() || f.o.disabled
		spec := resolveUsageBorderSpec(*tok, f.palette, u.Style, tier, known && v <= 0, resolvePlanTintAmount(f.plan, f.o.planTint), hover.Peek() && !disabled, f.focused, disabled)
		if theme.RelativeLuminance(tok.Surface.Canvas) < 0.5 {
			x0, y0 := float32(math.Round(float64(r.X))), float32(math.Round(float64(r.Y)))
			r = ui.Rect{X: x0, Y: y0, W: float32(math.Round(float64(r.X+r.W))) - x0, H: float32(math.Round(float64(r.Y+r.H))) - y0}
		}
		paintPerimeter(p, &path, r, tok.Radius.Panel, spec, known, v)
	})
}
