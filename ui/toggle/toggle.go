package toggle

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const switchTrackRadius = 12

// SwitchOptions styles a native immediate-setting switch. Label is its caller-
// localized accessible name and tooltip. Text and icons are decoration, never
// the value. Fully transparent OnColor and OffColor select the theme accent
// and inset surface, respectively.
// Custom track colors draw opaque.
// Icons normally sit in the thumb; TrackIcon puts them beside it in the track.
// Busy blocks input and shows progress in the thumb without asserting success.
type SwitchOptions struct {
	Label                                 string
	OnColor, OffColor                     ui.Color
	OnIcon, OffIcon                       *ui.SVG
	OnText, OffText                       string
	TrackIcon                             bool
	Disabled, Invalid, Busy, ReduceMotion bool
}

// Switch edits caller-owned state through native click/Space, focus and switch
// accessibility. Key before construction. Observe OnChange; do not toggle again.
// An immediate value change is an intent, not a receipt of persistence.
func Switch(c *ui.Context, on *bool, o SwitchOptions) ui.Element {
	tok := theme.TokensOf(c)
	e, unavailable := switchInput(c, tok, on, o, o.Label)
	width := switchWidth(c, o)
	e.Width(width).MinHeight(36).AlignSelf(ui.Start).Center()
	e.Children(func() { switchFace(c, e, tok, *on, unavailable, o, width) })
	return e
}

func switchInput(c *ui.Context, tok theme.Tokens, on *bool, o SwitchOptions, tooltip string) (ui.Element, bool) {
	var e ui.Element
	if o.Busy {
		e = ui.Row(c).Role(ui.RoleSwitch).Checked(*on).AccessDisabled(true)
	} else {
		e = choiceinput.Switch(c, on, o.Disabled)
	}
	e.Label(o.Label).Disabled(o.Disabled)
	unavailable := e.IsDisabled()
	// A closing keyboard tooltip can return focus to its opener.
	if tooltip != "" && (!o.Busy || !e.Focused()) {
		e.Tooltip(tooltip)
	}
	if o.Busy {
		lockBusyInput(c, e)
	}
	tok.ConfigureFocusRing(e, o.Invalid)
	return e.DimDisabled(false).
		Invalid(o.Invalid).Busy(o.Busy).Radius(theme.RadiusPill).Shrink(0), unavailable
}

func switchFace(c *ui.Context, owner ui.Element, tok theme.Tokens, on, unavailable bool, o SwitchOptions, width float32) ui.Element {
	active, onInk := tok.Action.Primary, tok.Action.OnPrimary
	onThumb := onInk
	inactive, offInk, offThumb := tok.Surface.Inset, tok.Text.Primary, tok.Border.Control
	if tok.Mode == theme.AppearanceBlack {
		if o.OnColor.A == 0 {
			active, onInk, onThumb = tok.Text.Primary, tok.Surface.Canvas, tok.Surface.Canvas
		}
		if o.OffColor.A == 0 {
			inactive, offThumb = tok.Surface.Canvas, tok.Text.Muted
		}
	}
	if o.OnColor.A != 0 || active.A != 255 {
		if o.OnColor.A != 0 {
			active = o.OnColor
		}
		active, onInk = checkbox.StateColors(c, active)
		onThumb = switchOnThumbColor(tok, active, onInk)
	}
	if o.OffColor.A != 0 {
		inactive, offInk = checkbox.StateColors(c, o.OffColor)
		offThumb = switchOnThumbColor(tok, inactive, offInk)
	}
	target := float32(0)
	if on {
		target = 1
	}
	pos := target
	reduced := motion.Reduced(c, o.ReduceMotion)
	stopThumb := ui.Local(owner, "stop-thumb", func() bool { return false })
	if reduced || unavailable || *stopThumb || c.WindowHidden() || !c.WindowActive() || !owner.InView() {
		owner.Jump("switch-thumb", target)
		*stopThumb = false
	} else {
		pos = owner.AnimateTo("switch-thumb", target, ui.Animation{Duration: 140 * time.Millisecond})
	}
	text, glyph := o.OffText, o.OffIcon
	if on {
		text, glyph = o.OnText, o.OnIcon
	}
	trackColor := inactive.Mix(active, pos)
	backdrop := theme.Composite(trackColor, tok.Surface.Canvas)
	ink, thumb := switchInks(backdrop, offInk, offThumb, onInk, onThumb, pos)
	glyphInk := backdrop
	edge := tok.Border.Control.Alpha(1 - pos)
	if o.OffColor.A != 0 {
		edge = ui.Transparent
	}
	if o.Invalid {
		edge = tok.Status.Danger.Mark
	}
	if unavailable {
		trackColor, ink, thumb, edge = tok.Disabled.Surface, tok.Disabled.Text, tok.Disabled.Icon, tok.Disabled.Border
		glyphInk = trackColor
	}
	track := ui.Box(c).Size(width, 24).Shrink(0).Radius(theme.RadiusPill).Background(trackColor).AccessHidden(true)
	if pos != target && !owner.IsDisabled() {
		watch := paintutil.BindDisabledWatch(c, track)
		track.DrawOver(func(_ *ui.Painter, _ ui.Rect) { watch.Sample(c, stopThumb) })
	}
	if edge.A != 0 {
		// Paint the perimeter without changing the thumb's positioning box.
		track.Draw(func(p *ui.Painter, r ui.Rect) { p.Stroke(r, edge, switchTrackRadius, theme.BorderWidthBase) })
	}
	track.Children(func() {
		if text != "" || o.TrackIcon && glyph != nil {
			start := float32(26)
			if on {
				start = 6
			}
			ui.Row(c).Absolute().Start(start).Top(0).Height(24).Gap(4).AlignItems(ui.Center).Children(func() {
				if o.TrackIcon && glyph != nil {
					ui.Icon(c, glyph).Size(14, 14).TextColor(ink).AccessHidden(true)
				}
				if text != "" {
					ui.Text(c, text).FontSize(tok.Typography.Caption).TextColor(ink).SingleLine().AccessHidden(true)
				}
			})
		}
		ui.Box(c).Absolute().Start(2+pos*(width-24)).Top(2).Size(20, 20).Radius(theme.RadiusPill).
			Background(thumb).Center().Children(func() {
			if o.Busy {
				if reduced {
					ui.Icon(c, icons.LoaderCircle()).Size(14, 14).TextColor(glyphInk).AccessHidden(true)
				} else {
					busyArc(c, glyphInk)
				}
			} else if !o.TrackIcon && glyph != nil {
				ui.Icon(c, glyph).Size(14, 14).TextColor(glyphInk).AccessHidden(true)
			}
		})
	})
	return track
}

func switchOnThumbColor(tok theme.Tokens, track, fallbackInk ui.Color) ui.Color {
	white := tok.Status.Neutral.OnFill
	if theme.ContrastRatio(white, track) >= theme.ContrastNonText {
		return white
	}
	return fallbackInk
}

func switchInks(backdrop, offInk, offThumb, onInk, onThumb ui.Color, pos float32) (ink, thumb ui.Color) {
	switch pos {
	case 0:
		return offInk, paintutil.FitInk(offThumb, backdrop, theme.ContrastNonText, offInk)
	case 1:
		return onInk, paintutil.FitInk(onThumb, backdrop, theme.ContrastNonText, onInk)
	default:
		return theme.ContrastInk(backdrop, offInk, onInk), paintutil.FitAnimatedInk(backdrop, offThumb, onThumb, theme.ContrastNonText)
	}
}

func switchWidth(c *ui.Context, o SwitchOptions) float32 {
	t := c.Theme()
	captionSize := theme.TokensOf(c).Typography.Caption
	textWidth := float32(0)
	for _, label := range [2]string{o.OnText, o.OffText} {
		if label == "" {
			continue
		}
		w, _ := c.MeasureText(0, ui.Span{Text: label, Font: t.Font, Size: captionSize})
		textWidth = max(textWidth, w)
	}
	contentWidth := textWidth
	if o.TrackIcon && (o.OnIcon != nil || o.OffIcon != nil) {
		contentWidth += 14
		if textWidth > 0 {
			contentWidth += 4
		}
	}
	return max(float32(44), 24+contentWidth+12)
}
