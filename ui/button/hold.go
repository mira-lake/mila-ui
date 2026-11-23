package button

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/hold"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const holdRetractDuration = 180 * time.Millisecond

type holdButtonMotion struct {
	active       bool
	start        time.Time
	duration     time.Duration
	retractStart time.Time
	retractFrom  float32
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
	b := StyleButton(c, ui.ButtonBase(c), style).AlignSelf(ui.Start).Role(ui.RoleButton)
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
	if start := hold.Start(b); !start.IsZero() {
		fill, edge := holdButtonFill(c, b, start, duration, style)
		m.active, m.start, m.duration, m.retractStart = true, start, duration, time.Time{}
		m.fill, m.edge = fill, edge
	} else {
		if fired || done || reduced || b.IsDisabled() || !b.InView() || c.WindowHidden() {
			m.active, m.retractStart = false, time.Time{}
		} else if m.active {
			m.active = false
			if m.duration > 0 {
				if reached := min(max(float32(c.Now().Sub(m.start))/float32(m.duration), 0), 1); reached > 0.01 {
					m.retractStart, m.retractFrom = c.Now(), reached
				}
			}
		} else if !m.retractStart.IsZero() && c.Now().Sub(m.retractStart) >= holdRetractDuration {
			m.retractStart = time.Time{}
		}
		if !m.retractStart.IsZero() {
			holdButtonRetract(c, b, m, style)
		}
	}
	return b
}

func drawHoldFill(p *ui.Painter, bounds ui.Rect, radius, fraction float32, color, edge ui.Color, showEdge bool) {
	if fraction <= 0 || bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	p.Clip(bounds, radius, func() {
		const edgeWidth = float32(2)
		dx := -bounds.W * (1 - fraction)
		// Translate the full-size fill and leading edge together by continuous
		// floating-point dx so GPU/CPU OpFill applies subpixel antialiasing
		// without Painter.snap integer stepping or 1px seam shimmer.
		p.Transform(ui.Translation(dx, 0), 0, 0, func() {
			if color.A > 0 {
				fillRect := bounds
				if showEdge && edge.A == 255 && fillRect.W > 1 {
					fillRect.W -= 1
				}
				p.Fill(fillRect, color, 0)
			}
			if showEdge && edge.A > 0 {
				p.Fill(ui.Rect{X: bounds.X + bounds.W - edgeWidth, Y: bounds.Y, W: edgeWidth, H: bounds.H}, edge, 0)
			}
		})
	})
}

// Paint schedules redraws, with only one view wake-up at the hold deadline.
func holdButtonFill(c *ui.Context, b ui.Element, start time.Time, duration time.Duration, style Style) (ui.Color, ui.Color) {
	tok := theme.TokensFor(c.Theme())
	radius := c.Theme().Radius
	color := tok.Selection.SurfacePressed
	edge := ui.Color{}
	switch style.Variant {
	case Danger:
		// Keep pointer and keyboard danger holds on the same calm unfilled base
		// (DangerSurface) and advance a restrained danger wash + Danger.Mark edge.
		b.Background(tok.Action.DangerSurface)
		color = tok.Action.DangerSurfaceHover
		if tok.Mode == theme.AppearanceBlack {
			color = tok.Action.DangerSurfacePressed
			b.DrawOver(func(p *ui.Painter, bounds ui.Rect) {
				p.Stroke(bounds, tok.Action.DangerBorder, radius, theme.BorderWidthBase)
			})
		}
		edge = tok.Status.Danger.Mark
	case Primary:
		color = tok.Action.PrimaryHover
	}
	b.Draw(func(p *ui.Painter, bounds ui.Rect) {
		fraction := min(max(float32(p.Now().Sub(start))/float32(duration), 0), 1)
		drawHoldFill(p, bounds, radius, fraction, color, edge, fraction < 1)
		if fraction < 1 {
			p.AnimationFrame()
		}
	})
	return color, edge
}

func holdButtonRetract(c *ui.Context, b ui.Element, m *holdButtonMotion, style Style) {
	tok := theme.TokensFor(c.Theme())
	radius := c.Theme().Radius
	if style.Variant == Danger && tok.Mode == theme.AppearanceBlack {
		b.DrawOver(func(p *ui.Painter, bounds ui.Rect) {
			p.Stroke(bounds, tok.Action.DangerBorder, radius, theme.BorderWidthBase)
		})
	}
	retractStart, retractFrom, fill, edge := m.retractStart, m.retractFrom, m.fill, m.edge
	b.Draw(func(p *ui.Painter, bounds ui.Rect) {
		t := min(max(float32(p.Now().Sub(retractStart))/float32(holdRetractDuration), 0), 1)
		if t >= 1 {
			return
		}
		inv := 1 - t
		fraction := retractFrom * inv * inv * inv
		fade := inv * inv
		drawHoldFill(p, bounds, radius, fraction, theme.ScaleAlpha(fill, fade), theme.ScaleAlpha(edge, fade), true)
		p.AnimationFrame()
	})
}
