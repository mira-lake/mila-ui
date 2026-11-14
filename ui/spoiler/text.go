package spoiler

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Variant selects the concealed text's surface treatment.
type Variant uint8

const (
	// Grain covers text with drifting, twinkling specks cleared by a reveal wave.
	Grain Variant = iota
	// Veil covers text with Gaussian-blurred synthetic shapes and a soft sheen.
	Veil
)

// Options configures a concealed value. Label names the field, never its secret
// value; localized show/hide actions are supplied by the library. Width is the
// preferred total width in DIPs, constrained by the available parent width.
// A nonpositive or nonfinite Width uses 240. Both states retain the same native
// text layout, including wrapping, without truncation. ReduceMotion honors the system
// preference. Clipboard actions and automatic reconcealment belong to the host.
type Options struct {
	Label        string
	Variant      Variant
	Width        float32
	Disabled     bool
	ReduceMotion bool
}

// Text renders a native disclosure button for literal text. Click, Enter and
// Space reveal or conceal; Escape conceals while focused. Concealed text is not
// painted and is absent from accessibility and selection. Native Invisible text
// retains exactly the same measured space as the revealed value.
// Revealed text is read as the control's description; copying is caller-owned.
// A nil State or empty value produces a disabled, concealed control. Returned
// elements expire after the current build; never retain them in State.
func Text(c *ui.Context, s *State, value string, o Options) ui.Element {
	missing := s == nil
	if missing {
		s = &State{}
	}
	if s.seen && value != s.value {
		s.Revealed = false
	}
	s.value, s.seen = value, true
	if value == "" {
		s.Revealed = false
	}
	shown := s.Revealed && !missing
	label := o.Label
	if label == "" {
		label = i18n.Text(c, "spoilerLabel", nil)
	}
	action := "spoilerShow"
	if shown {
		action = "spoilerHide"
	}
	actionLabel := i18n.Text(c, action, map[string]any{"label": label})
	width := o.Width
	if width <= 0 || math.IsNaN(float64(width)) || math.IsInf(float64(width), 0) {
		width = 240
	}
	t := c.Theme()
	p := theme.Colors(t.Dark)
	b := ui.ButtonBase(c).Width(width).MaxWidthPercent(100).MinWidth(0).Shrink(1).
		AlignSelf(ui.Start).AlignItems(ui.Start).Gap(4).Padding(0).Radius(4).MinHeight(28).
		Label(actionLabel).Expanded(shown).
		Disabled(o.Disabled || missing || value == "")
	if shown {
		b.Description(value)
	} else {
		// A revealed control keeps Escape for reconcealment rather than letting
		// a native tooltip consume it as its own dismissal shortcut.
		b.Tooltip(actionLabel)
	}
	ink := t.Text
	eyeBackground := ui.Transparent
	if !b.IsDisabled() {
		b.Cursor(ui.CursorPointer)
		if b.Pressed() {
			eyeBackground = t.SurfacePressed
		} else if b.Hovered() {
			eyeBackground = t.SurfaceHover
		}
	} else {
		ink = theme.ScaleAlpha(ink, .45)
	}
	amount := float32(0)
	if shown {
		amount = 1
	}
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	if !reduced {
		duration := 300 * time.Millisecond
		if shown {
			duration = 880 * time.Millisecond
		}
		amount = b.AnimateTo("spoiler-reveal", amount, ui.Animation{Duration: duration, Ease: ui.Linear})
	}
	origin := s.origin
	rtl := c.Direction() == ui.RightToLeft
	if rtl && origin != (ui.Point{}) {
		origin.X -= 32
	}
	glyph := icons.Eye()
	if shown {
		glyph = icons.EyeOff()
	}
	// Paint-only motion retains values, never the build's Context or elements.
	epoch := *ui.Local(b, "spoiler-epoch", func() time.Time { return c.Now() })
	cover := coverStyle{variant: o.Variant, origin: origin, ink: ink, secondary: p.Secondary,
		rtl: rtl, animate: !reduced && !b.IsDisabled(), epoch: epoch, hovered: b.Hovered()}
	b.Children(func() {
		c.Key("value")
		body := ui.Box(c).FillWidth().MinWidth(0).Shrink(1).Padding(4, 8).
			Radius(4).Clip().Unselectable()
		body.Children(func() {
			c.Key("text")
			text := ui.Text(c, value).FillWidth().MinWidth(0).
				FontSize(theme.FontBody).LineHeight(20.0 / theme.FontBody).TextColor(t.Text).
				AccessHidden(true).Unselectable()
			if shown {
				focus := ui.EaseOut(min(1, amount*880/450))
				text.Opacity(focus).Blur(6 * (1 - focus))
			} else {
				// Invisible preserves native shaping and wrapping while excluding
				// glyph painting, input, accessible content and parent selection.
				text.Invisible()
			}
			if o.Variant == Veil && amount < 1 {
				c.Key("frost")
				ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).
					Blur(3.2).AccessHidden(true).Unselectable().
					Draw(func(painter *ui.Painter, r ui.Rect) { cover.paintFrost(painter, r, amount) })
			}
		})
		body.DrawOver(func(painter *ui.Painter, r ui.Rect) {
			cover.paint(painter, r, amount)
		})
		c.Key("visibility")
		ui.Box(c).Size(28, 28).Shrink(0).Radius(t.Radius).Background(eyeBackground).
			Center().AccessHidden(true).Children(func() {
			ui.Icon(c, glyph).Size(theme.IconSmall, theme.IconSmall).TextColor(ink).AccessHidden(true)
		})
	})
	x, y, over := b.PointerPosition()
	b.OnClick(func() {
		if over {
			s.origin = ui.Point{X: x, Y: y}
		} else {
			s.origin = ui.Point{}
		}
		s.Revealed = !s.Revealed
	})
	b.OnShortcut(0, ui.KeyEscape, func() { s.Revealed = false })
	return b
}
