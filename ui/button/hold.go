package button

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/hold"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const holdConfirmSettleDuration = 220 * time.Millisecond

type holdButtonMotion struct {
	binding      *bool
	retract      hold.RetractTracker
	confirmStart time.Time
	base         ui.Color
	fill         ui.Color
	edge         ui.Color
}

// HoldButtonOptions configures a deliberate, continuous press. Duration defaults
// to 0.6 seconds. ConfirmedLabel describes confirmation, not a business outcome.
// OnConfirm runs once at the threshold, after confirmed has been set to true.
// It runs after the threshold build has applied the host's availability.
// It must not retain build-scoped elements.
type HoldButtonOptions struct {
	Style          Style
	Icon           *ui.SVG
	Duration       time.Duration
	ConfirmedLabel string
	OnConfirm      func()
}

// HoldButton builds a native button which confirms only after one uninterrupted
// primary-pointer, Space or Enter hold. Early release, leaving the button,
// Escape, blur, hiding or disabling cancels; a new press starts from zero.
// Changing the confirmed pointer cancels an in-flight hold and requires a fresh press.
// Keep confirmed with the original object and window, initially false. Reset it
// after undo/failure or to permit another confirmation. Resetting during a hold
// cannot repeat that hold. Set c.Key before construction and supply a text label
// (used as accessible name and tooltip when Style.IconOnly is true).
// Use OnConfirm for the action, never the returned element's OnClick/Clicked.
// The returned element permits layout and focus configuration for this build.
func HoldButton(c *ui.Context, confirmed *bool, label string, o HoldButtonOptions) ui.Element {
	style := o.Style
	done := confirmed != nil && *confirmed
	explicitDisabled := style.Disabled || confirmed == nil
	style.Disabled = explicitDisabled || done
	b := ui.ButtonBase(c).AlignSelf(ui.Start).Role(ui.RoleButton)
	m := ui.Local(b, "mila-hold-motion", func() holdButtonMotion { return holdButtonMotion{binding: confirmed} })
	if m.binding != confirmed {
		hold.Cancel(b)
		*m = holdButtonMotion{binding: confirmed}
	}
	if style.Disabled || style.Busy {
		b.Disabled(true)
	}
	duration := o.Duration
	if duration <= 0 {
		duration = overlay.HoldConfirmDuration
	}
	availability := watchButton(c, b)
	if availability.disabled {
		hold.Cancel(b)
		m.retract.Clear()
	}
	reduced := motion.Reduced(c, style.ReduceMotion)
	fired := hold.Input(c, b, b, b.Focused(), duration)
	if fired {
		now := c.Now()
		animate := !reduced && b.InView() && !c.WindowHidden() && c.WindowActive()
		onButtonDeadline(c, b, func() {
			if *confirmed {
				return
			}
			*confirmed = true
			if animate {
				m.confirmStart = now
			}
			m.retract.Clear()
			if o.OnConfirm != nil {
				o.OnConfirm()
			}
		})
	}

	StyleButton(c, b, style)
	if done && !explicitDisabled {
		applyHoldDoneFace(c, b, style)
	}

	shown, icon := label, o.Icon
	if done {
		shown, icon = o.ConfirmedLabel, icons.Check()
		if shown == "" {
			shown = i18n.Text(c, "holdConfirmed", nil)
		}
	}
	b.Label(shown).Description(i18n.Text(c, "holdHint", map[string]any{"seconds": duration.Seconds()}))
	if style.IconOnly {
		b.Tooltip(shown)
	}
	RenderContent(c, b, shown, Options{Style: style, Icon: icon})
	if !done {
		m.confirmStart = time.Time{}
		// Rebuild on re-enable as well, so the native focus shortcuts can
		// register against the newly committed enabled control.
		b.DrawOver(func(*ui.Painter, ui.Rect) { availability.disabledAtPaint(c) })
	}
	if start := hold.Start(b); !start.IsZero() {
		base, fill, edge := holdButtonFill(c, b, start, duration, style, reduced, availability)
		m.retract.TrackActive(start, duration)
		m.confirmStart = time.Time{}
		m.base, m.fill, m.edge = base, fill, edge
	} else if !m.confirmStart.IsZero() {
		if !done || reduced || !b.InView() || c.WindowHidden() || !c.WindowActive() || c.Now().Sub(m.confirmStart) >= holdConfirmSettleDuration {
			m.confirmStart = time.Time{}
		} else {
			holdButtonConfirmSettle(c, b, m, style)
		}
	} else {
		allow := !reduced && !b.IsDisabled() && b.InView() && !c.WindowHidden() && c.WindowActive()
		if m.retract.Sync(c.Now(), allow, fired || done, hold.DefaultRetractBase, hold.DefaultRetractExtra) {
			holdButtonRetract(c, b, m, style, availability)
		}
	}
	return b
}

// Paint schedules redraws, with only one view wake-up at the hold deadline.
func holdButtonFill(c *ui.Context, b ui.Element, start time.Time, duration time.Duration, style Style, reduced bool, availability *buttonAvailability) (base, color, edge ui.Color) {
	tok := theme.TokensOf(c)
	radius := buttonRadius(tok, style)
	pace := motion.PaceOf(c, motion.CadenceInteractive)
	base, _, _ = resolveActionFace(tok, style, false, b.Hovered() && !b.IsDisabled(), b.Pressed() && !b.IsDisabled())
	color = tok.Selection.SurfacePressed
	edge = ui.Color{}
	strokeBorder := ui.Transparent
	switch style.Variant {
	case Danger:
		// Keep pointer and keyboard danger holds on the same calm unfilled base
		// (DangerSurface), advance a restrained danger wash + Danger.Mark edge,
		// and draw DangerBorder once on top inside Draw so the advancing leading
		// edge never notches through the perimeter hairline in any theme.
		base = tok.Action.DangerSurface
		b.Background(base).Border(theme.BorderWidthBase, ui.Transparent)
		strokeBorder = tok.Action.DangerBorder
		color = tok.Action.DangerSurfaceHover
		if tok.Mode == theme.AppearanceBlack {
			color = tok.Action.DangerSurfacePressed
		}
		edge = tok.Status.Danger.Mark
	case Primary:
		// Anchor Primary holds on the steady primary face and deepen cleanly
		// toward PrimaryPressed so pointer and keyboard holds match without
		// flashing when released.
		base = tok.Action.Primary
		b.Background(base)
		color = tok.Action.PrimaryPressed
	}
	b.Draw(func(p *ui.Painter, bounds ui.Rect) {
		if !paintutil.VisibleOverlap(bounds, p.Visible()) || availability.disabledAtPaint(c) {
			return
		}
		fraction := min(max(float32(p.Now().Sub(start))/float32(duration), 0), 1)
		hold.PaintFill(p, bounds, radius, fraction, color, edge, ui.Color{}, fraction < 1, !reduced)
		if strokeBorder.A > 0 {
			p.Stroke(bounds, strokeBorder, radius, theme.BorderWidthBase)
		}
		if fraction < 1 && !c.WindowHidden() && c.WindowActive() {
			motion.RequestFrame(p, pace)
		}
	})
	return base, color, edge
}

func holdButtonRetract(c *ui.Context, b ui.Element, m *holdButtonMotion, style Style, availability *buttonAvailability) {
	tok := theme.TokensOf(c)
	radius := buttonRadius(tok, style)
	pace := motion.PaceOf(c, motion.CadenceInteractive)
	strokeBorder := ui.Transparent
	if style.Variant == Danger {
		b.Border(theme.BorderWidthBase, ui.Transparent)
		strokeBorder = tok.Action.DangerBorder
	}
	targetBase, _, targetEdge := resolveActionFace(tok, style, false, b.Hovered() && !b.IsDisabled(), false)
	crossfadeBase := m.base != targetBase
	if crossfadeBase {
		// Let Draw paint the single cross-faded base surface so translucent
		// Danger/Neutral faces transition seamlessly from hold base to hover
		// without a double-composited flash on the release frame.
		b.Background(ui.Transparent)
	}
	retractStart, retractDur, retractFrom := m.retract.RetractTiming()
	baseFrom, fill, edge := m.base, m.fill, m.edge
	b.Draw(func(p *ui.Painter, bounds ui.Rect) {
		if !paintutil.PaintActive(c, bounds, p.Visible()) || availability.disabledAtPaint(c) {
			return
		}
		t := min(max(float32(p.Now().Sub(retractStart))/float32(retractDur), 0), 1)
		if t >= 1 {
			if crossfadeBase && targetBase.A > 0 {
				p.Clip(bounds, radius, func() {
					p.Fill(bounds, targetBase, 0)
				})
			}
			if targetEdge.A > 0 {
				p.Stroke(bounds, targetEdge, radius, theme.BorderWidthBase)
			}
			return
		}
		if crossfadeBase {
			bg := baseFrom.Mix(targetBase, t*t)
			if bg.A > 0 {
				p.Clip(bounds, radius, func() {
					p.Fill(bounds, bg, 0)
				})
			}
		}
		fraction, fillFade, edgeFade := hold.RetractSample(retractFrom, t)
		hold.PaintFill(
			p, bounds, radius, fraction,
			theme.ScaleAlpha(fill, fillFade),
			theme.ScaleAlpha(edge, edgeFade),
			ui.Color{},
			true,
			true,
		)
		if strokeBorder.A > 0 {
			p.Stroke(bounds, strokeBorder, radius, theme.BorderWidthBase)
		}
		motion.RequestFrame(p, pace)
	})
}

func applyHoldDoneFace(c *ui.Context, b ui.Element, style Style) {
	tok := theme.TokensOf(c)
	bg := tok.Status.Success.Surface
	edge := tok.Status.Success.Border
	ink := tok.Status.Success.Text
	if style.Variant == Quiet || style.IconOnly && style.Variant != Primary {
		bg = tok.Status.Success.Surface
	}
	b.Background(bg).TextColor(ink).Border(theme.BorderWidthBase, edge)
}

func holdButtonConfirmSettle(c *ui.Context, b ui.Element, m *holdButtonMotion, style Style) {
	tok := theme.TokensOf(c)
	radius := buttonRadius(tok, style)
	doneBorder, dangerBorder := tok.Status.Success.Border, tok.Action.DangerBorder
	confirmStart, fill := m.confirmStart, m.fill
	if fill.A == 0 {
		return
	}
	pace := motion.PaceOf(c, motion.CadenceInteractive)
	danger := style.Variant == Danger
	if danger {
		b.Border(theme.BorderWidthBase, ui.Transparent)
	}
	b.Draw(func(p *ui.Painter, bounds ui.Rect) {
		if !paintutil.PaintActive(c, bounds, p.Visible()) {
			return
		}
		t := min(max(float32(p.Now().Sub(confirmStart))/float32(holdConfirmSettleDuration), 0), 1)
		if t >= 1 {
			if danger {
				p.Stroke(bounds, doneBorder, radius, theme.BorderWidthBase)
			}
			return
		}
		rem := 1 - t
		wash := theme.ScaleAlpha(fill, rem*rem)
		if wash.A > 0 {
			p.Clip(bounds, radius, func() {
				p.Fill(bounds, wash, 0)
			})
		}
		if danger {
			p.Stroke(bounds, dangerBorder.Mix(doneBorder, t), radius, theme.BorderWidthBase)
		}
		motion.RequestFrame(p, pace)
	})
}
