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
	// Grain covers text with quiet, stationary specks which scatter on reveal.
	Grain Variant = iota
	// Veil covers text with a soft inset surface and short tonal strokes.
	Veil
)

// Options configures a concealed value. Label names the field, never its secret
// value; localized show/hide actions are supplied by the library. Width is the
// preferred total width in DIPs, constrained by the available parent width.
// A nonpositive or nonfinite Width uses 240. Hidden controls occupy one line;
// revealed text wraps without truncation. ReduceMotion also honors the system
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
// constructed as a text node and is absent from accessibility and selection.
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
	b := ui.ButtonBase(c).Width(width).MaxWidthPercent(100).MinWidth(0).
		AlignSelf(ui.Start).Padding(5, 8).Radius(6).MinHeight(32).
		Label(actionLabel).Expanded(shown).
		Disabled(o.Disabled || missing || value == "")
	if shown {
		b.Description(value)
	} else {
		// A revealed control keeps Escape for reconcealment rather than letting
		// a native tooltip consume it as its own dismissal shortcut.
		b.Tooltip(actionLabel)
	}
	ink := p.Secondary
	if !b.IsDisabled() {
		b.Cursor(ui.CursorPointer)
		if b.Pressed() {
			b.Background(t.SurfacePressed)
		} else if b.Hovered() {
			b.Background(t.SurfaceHover)
		}
	} else {
		ink = theme.ScaleAlpha(ink, .45)
	}
	amount := float32(0)
	if shown {
		amount = 1
	}
	if !o.ReduceMotion && !c.Preferences().ReduceMotion {
		amount = b.AnimateTo("spoiler-reveal", amount, ui.Animation{Duration: 320 * time.Millisecond})
	}
	b.Children(func() {
		if shown {
			ui.Text(c, value).FillWidth().MinWidth(0).PaddingEnd(22).
				FontSize(theme.FontBody).LineHeight(1.6).TextColor(t.Text).
				Opacity(amount).AccessHidden(true)
		} else {
			ui.Box(c).FillWidth().Height(22).AccessHidden(true)
		}
	})
	origin := s.origin
	rtl := c.Direction() == ui.RightToLeft
	glyph := icons.Eye()
	if shown {
		glyph = icons.EyeOff()
	}
	b.DrawOver(func(painter *ui.Painter, r ui.Rect) {
		paintCover(painter, r, origin, amount, o.Variant, ink, rtl)
		x := r.X + r.W - 22
		if rtl {
			x = r.X + 8
		}
		painter.Icon(glyph, ui.Rect{X: x, Y: r.Y + 9, W: 14, H: 14}, ink)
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
