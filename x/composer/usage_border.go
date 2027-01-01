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
// The border provides visual feedback and intercepts no pointer input.
// In Plan mode with an explicit Options.PlanTint, the tint colors the arc in
// either Style.
//
// When Enabled is false (the zero value), the composer card keeps its ordinary
// border. When Enabled is true and Unknown is false, Remaining (0..100, clamped)
// keeps that fraction of the card perimeter lit while opening the depleted gap
// clockwise from the top-left corner tangent; 100 closes the full perimeter and
// 0 leaves only the base track and shows 0% in the toolbar. When focused, the
// perimeter uses a uniform stroke width and lifts the used track at 15% or
// less. UsageBorderMonochrome shifts both segments to the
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
	// Unknown marks Remaining as unavailable.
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

func semanticUsageTone(tok *theme.Tokens, tier usageTier) theme.Tone {
	switch tier {
	case usageWarn:
		return tok.Status.Warning
	case usageDanger:
		return tok.Status.Danger
	default:
		return tok.Status.Success
	}
}

func resolveUsageBorderSpec(
	tok *theme.Tokens,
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
			focusWidth = max(focusWidth, compactFocusWidth(*tok))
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
				TrackColor:  themerecipe.FocusedPerimeterTrack(tok, tok.Focus.Ring, palette.surface),
				TrackWidth:  focusWidth,
				ActiveColor: tok.Focus.Ring,
				ActiveWidth: focusWidth,
			}
		}

		var activeColor s.Color
		switch style {
		case UsageBorderSemantic:
			tone := semanticUsageTone(tok, tier)
			if stroked || hc {
				activeColor = tone.Text
			} else {
				activeColor = tone.Mark
			}
		default:
			activeColor = tok.Focus.Ring
		}
		activeColor = themerecipe.FocusedPlanArc(tok, activeColor, planTintAmount)
		return usageSpec{
			TrackColor:  themerecipe.FocusedPerimeterTrack(tok, activeColor, palette.surface),
			TrackWidth:  focusWidth,
			ActiveColor: activeColor,
			ActiveWidth: focusWidth,
		}
	}

	track, activeColor := themerecipe.UsagePerimeter(tok, semanticUsageTone(tok, tier),
		style == UsageBorderSemantic, unknown, depleted, isHover, planTintAmount)
	if unknown {
		return usageSpec{TrackColor: track, TrackWidth: theme.BorderWidthBase}
	}
	return usageSpec{
		TrackColor:  track,
		TrackWidth:  theme.BorderWidthBase,
		ActiveColor: activeColor,
		ActiveWidth: theme.BorderWidthBase,
	}
}

// Lift the focused track at low quota without changing the palette or
// arc length at normal levels. Preserve separation for semantic and Plan arcs.
func (spec *usageSpec) liftLowQuota(tok *theme.Tokens, style UsageBorderStyle, tier usageTier, tint, remaining float32) {
	rest, _ := themerecipe.UsagePerimeter(tok, semanticUsageTone(tok, tier), style == UsageBorderSemantic, false, false, false, tint)
	canvas := tok.Surface.Canvas
	floor := max(theme.ContrastNonText, theme.ContrastRatio(rest, canvas))
	normalTrack := spec.TrackColor
	spec.TrackColor = themerecipe.FitInk(normalTrack, canvas, floor, spec.ActiveColor)
	if remaining > 0 && (style == UsageBorderSemantic || tint > 0) && spec.TrackColor != normalTrack {
		separation := min(2.0, theme.ContrastRatio(spec.ActiveColor, normalTrack))
		spec.ActiveColor = themerecipe.FitInk(spec.ActiveColor, canvas, separation*theme.ContrastRatio(spec.TrackColor, canvas), tok.Text.Primary)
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
		tint := resolvePlanTintAmount(f.plan, f.o.planTint)
		oled := tint == 0 && tok.Traits.StrokeElevation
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
			edge = themerecipe.FocusedPlanArc(tok, tok.Focus.Ring, tint)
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
				shadow = stroke(w, edge)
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
	card.Draw(func(p *ui.Painter, r ui.Rect) {
		var f *composerFrame
		readers.Untrack(func() { f = view() })
		u := f.o.UsageBorder
		if !u.Enabled || r.W <= 2 || r.H <= 2 || !paintutil.VisibleOverlap(r, p.Visible()) || f.state.att.dragActive || f.state.att.fileRefDragActive {
			return
		}
		tok := composerTokens(p, f.tok)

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
		// Judge depletion from the target quota so animated transitions to 0%
		// never flash semantic red or Plan green while v shrinks the arc length.
		tint := resolvePlanTintAmount(f.plan, f.o.planTint)
		spec := resolveUsageBorderSpec(tok, f.palette, u.Style, tier, known && progress.target <= 0, tint, hover.Peek(), f.focused, disabled)
		if known && progress.target <= 0.15 && f.focused && !disabled {
			spec.liftLowQuota(tok, u.Style, tier, tint, progress.target)
		}
		if theme.RelativeLuminance(tok.Surface.Canvas) < 0.5 {
			x0, y0 := float32(math.Round(float64(r.X))), float32(math.Round(float64(r.Y)))
			r = ui.Rect{X: x0, Y: y0, W: float32(math.Round(float64(r.X+r.W))) - x0, H: float32(math.Round(float64(r.Y+r.H))) - y0}
		}
		paintPerimeter(p, &path, r, tok.Radius.Panel, spec, known, v)
	})
}
