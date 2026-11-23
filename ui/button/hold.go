package button

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/hold"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const holdConfirmSettleDuration = 220 * time.Millisecond

type holdButtonMotion struct {
	active       bool
	start        time.Time
	duration     time.Duration
	retractStart time.Time
	retractDur   time.Duration
	retractFrom  float32
	confirmStart time.Time
	base         ui.Color
	fill         ui.Color
	edge         ui.Color
}

// HoldButtonOptions configures a deliberate, continuous press. Duration defaults
// to 0.6 seconds. ConfirmedLabel describes confirmation, not a business outcome.
// OnConfirm runs once at the threshold, after confirmed has been set to true.
// Like an inline Clicked handler, it runs during construction; defer collection
// mutations to the consuming host. It must not retain build-scoped elements.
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
// Keep confirmed with the original object and window, initially false. Reset it
// after undo/failure or to permit another confirmation. Resetting during a hold
// cannot repeat that hold. Set c.Key before construction and supply a text label.
// Use OnConfirm for the action, never the returned element's OnClick/Clicked.
// The returned element permits layout and focus configuration for this build.
func HoldButton(c *ui.Context, confirmed *bool, label string, o HoldButtonOptions) ui.Element {
	style := o.Style
	style.IconOnly = false
	style.Disabled = style.Disabled || confirmed == nil
	if confirmed != nil && *confirmed {
		style.Disabled = true
	}
	b := ui.ButtonBase(c).AlignSelf(ui.Start).Role(ui.RoleButton)
	if style.Disabled || style.Busy {
		b.Disabled(true)
	}
	duration := o.Duration
	if duration <= 0 {
		duration = 600 * time.Millisecond
	}
	fired := hold.Input(c, b, b, b.Focused(), duration)
	if fired {
		*confirmed = true
		if o.OnConfirm != nil {
			o.OnConfirm()
		}
	}

	done := confirmed != nil && *confirmed
	if done {
		style.Disabled = true
	}
	// Apply the button face and press spring AFTER hold.Input so the threshold
	// confirmation frame immediately enters the settled confirmed face and
	// springs smoothly back to 1.0 without a dimmed-pressed flash frame.
	StyleButton(c, b, style)

	shown, icon := label, o.Icon
	if done {
		shown, icon = o.ConfirmedLabel, icons.Check()
		if shown == "" {
			shown = i18n.Text(c, "holdConfirmed", nil)
		}
		b.Disabled(true)
	}
	b.Label(shown).Description(i18n.Text(c, "holdHint", map[string]any{"seconds": duration.Seconds()}))
	RenderContent(c, b, shown, Options{Style: style, Icon: icon})
	m := ui.Local(b, "mila-hold-motion", func() holdButtonMotion { return holdButtonMotion{} })
	reduced := style.ReduceMotion || c.Preferences().ReduceMotion
	if !done {
		m.confirmStart = time.Time{}
	}
	if start := hold.Start(b); !start.IsZero() {
		base, fill, edge := holdButtonFill(c, b, start, duration, style, reduced)
		m.active, m.start, m.duration = true, start, duration
		m.retractStart, m.confirmStart = time.Time{}, time.Time{}
		m.base, m.fill, m.edge = base, fill, edge
	} else if fired && !reduced && b.InView() && !c.WindowHidden() {
		m.active, m.retractStart = false, time.Time{}
		m.confirmStart = c.Now()
		holdButtonConfirmSettle(c, b, m, style)
	} else if !m.confirmStart.IsZero() {
		if !done || reduced || !b.InView() || c.WindowHidden() || c.Now().Sub(m.confirmStart) >= holdConfirmSettleDuration {
			m.confirmStart = time.Time{}
		} else {
			holdButtonConfirmSettle(c, b, m, style)
		}
	} else {
		if fired || done || reduced || b.IsDisabled() || !b.InView() || c.WindowHidden() {
			m.active, m.retractStart = false, time.Time{}
		} else if m.active {
			m.active = false
			if m.duration > 0 {
				if reached := min(max(float32(c.Now().Sub(m.start))/float32(m.duration), 0), 1); reached > 0.01 {
					m.retractStart, m.retractFrom = c.Now(), reached
					m.retractDur = hold.RetractDuration(reached)
				}
			}
		} else if !m.retractStart.IsZero() && c.Now().Sub(m.retractStart) >= m.retractDur {
			m.retractStart = time.Time{}
		}
		if !m.retractStart.IsZero() {
			holdButtonRetract(c, b, m, style)
		}
	}
	return b
}

// Paint schedules redraws, with only one view wake-up at the hold deadline.
func holdButtonFill(c *ui.Context, b ui.Element, start time.Time, duration time.Duration, style Style, reduced bool) (base, color, edge ui.Color) {
	tok := theme.TokensFor(c.Theme())
	radius := c.Theme().Radius
	base = holdRestingBase(tok, style, b.Hovered() && !b.IsDisabled(), b.Pressed() && !b.IsDisabled())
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
		fraction := min(max(float32(p.Now().Sub(start))/float32(duration), 0), 1)
		hold.PaintFill(p, bounds, radius, fraction, color, edge, ui.Color{}, fraction < 1, !reduced)
		if strokeBorder.A > 0 {
			p.Stroke(bounds, strokeBorder, radius, theme.BorderWidthBase)
		}
		if fraction < 1 {
			p.AnimationFrame()
		}
	})
	return base, color, edge
}

func holdRestingBase(tok theme.Tokens, style Style, hovered, pressed bool) ui.Color {
	a := tok.Action
	switch style.Variant {
	case Primary:
		if pressed {
			return a.PrimaryPressed
		}
		if hovered {
			return a.PrimaryHover
		}
		return a.Primary
	case Quiet:
		if tok.Mode == theme.AppearanceBlack {
			return tok.Surface.Canvas
		}
		if pressed {
			return a.GhostPressed
		}
		if hovered {
			return a.GhostHover
		}
		return ui.Transparent
	case Danger:
		if pressed {
			return a.DangerSurfacePressed
		}
		if hovered {
			return a.DangerSurfaceHover
		}
		return a.DangerSurface
	default:
		if tok.Mode == theme.AppearanceBlack {
			return tok.Surface.Canvas
		}
		if pressed {
			return a.SecondaryPressed
		}
		if hovered {
			return a.SecondaryHover
		}
		return a.Secondary
	}
}

func holdButtonRetract(c *ui.Context, b ui.Element, m *holdButtonMotion, style Style) {
	tok := theme.TokensFor(c.Theme())
	radius := c.Theme().Radius
	strokeBorder := ui.Transparent
	if style.Variant == Danger {
		b.Border(theme.BorderWidthBase, ui.Transparent)
		strokeBorder = tok.Action.DangerBorder
	}
	targetBase := holdRestingBase(tok, style, b.Hovered() && !b.IsDisabled(), false)
	crossfadeBase := m.base != targetBase
	if crossfadeBase {
		// Let Draw paint the single cross-faded base surface so translucent
		// Danger/Neutral faces transition seamlessly from hold base to hover
		// without a double-composited flash on the release frame.
		b.Background(ui.Transparent)
	}
	retractStart, retractDur, retractFrom := m.retractStart, m.retractDur, m.retractFrom
	baseFrom, fill, edge := m.base, m.fill, m.edge
	b.Draw(func(p *ui.Painter, bounds ui.Rect) {
		t := min(max(float32(p.Now().Sub(retractStart))/float32(retractDur), 0), 1)
		if t >= 1 {
			if crossfadeBase && targetBase.A > 0 {
				p.Clip(bounds, radius, func() {
					p.Fill(bounds, targetBase, 0)
				})
			}
			if strokeBorder.A > 0 {
				p.Stroke(bounds, strokeBorder, radius, theme.BorderWidthBase)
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
		p.AnimationFrame()
	})
}

func holdButtonConfirmSettle(c *ui.Context, b ui.Element, m *holdButtonMotion, style Style) {
	tok := theme.TokensFor(c.Theme())
	radius := c.Theme().Radius
	confirmStart, fill := m.confirmStart, m.fill
	if fill.A == 0 {
		return
	}
	danger := style.Variant == Danger
	if danger {
		b.Border(theme.BorderWidthBase, ui.Transparent)
	}
	b.Draw(func(p *ui.Painter, bounds ui.Rect) {
		t := min(max(float32(p.Now().Sub(confirmStart))/float32(holdConfirmSettleDuration), 0), 1)
		if t >= 1 {
			if danger {
				p.Stroke(bounds, tok.Disabled.Border, radius, theme.BorderWidthBase)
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
			p.Stroke(bounds, tok.Action.DangerBorder.Mix(tok.Disabled.Border, t), radius, theme.BorderWidthBase)
		}
		p.AnimationFrame()
	})
}
