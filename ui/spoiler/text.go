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
	// Pixel covers text with a crisp pixel-cell matrix that flashes and decodes along a diamond wave.
	Pixel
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
	shown, newValue := false, false
	if s != nil {
		newValue = !s.seen || value != s.value
		if s.seen && newValue || value == "" {
			s.Revealed = false
		}
		s.value, s.seen = value, true
		shown = s.Revealed
	}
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
	tok := theme.TokensFor(t)
	const eyeSize, eyeInset = 28, 4
	// Put the eye's clearance at the focus edge without changing the text box.
	b := ui.ButtonBase(c).Width(width).MaxWidthPercent(100).MinWidth(0).Shrink(1).
		AlignSelf(ui.Start).AlignItems(ui.Start).Padding(0).PaddingEnd(eyeInset).Radius(4).MinHeight(eyeSize).
		ClipX().Label(actionLabel).Expanded(shown).
		Disabled(o.Disabled || s == nil || value == "")
	tok.ConfigureFocusRing(b, false)
	if shown {
		b.Description(value)
	} else {
		// A revealed control keeps Escape for reconcealment rather than letting
		// a native tooltip consume it as its own dismissal shortcut.
		b.Tooltip(actionLabel)
	}
	ink := tok.Text.Primary
	eyeBackground := ui.Transparent
	disabled := b.IsDisabled()
	hovered := !disabled && b.Hovered()
	if !disabled {
		b.Cursor(ui.CursorPointer)
		if b.Pressed() {
			eyeBackground = tok.Action.GhostPressed
		} else if hovered {
			eyeBackground = tok.Action.GhostHover
		}
	} else {
		ink = tok.Disabled.Icon
	}
	amount := float32(0)
	if shown {
		amount = 1
	}
	local := ui.Local(b, "spoiler-presentation", func() presentation { return presentation{epoch: c.Now()} })
	rebound := local.owner != s || newValue
	if rebound {
		button, held := b.PressedButton()
		local.owner, local.release, local.stalePress = s, activation{}, held && button == 0
	}
	if rebound || local.shown != shown {
		local.shown, local.origin = shown, activation{}
	}
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	const revealChannel = "spoiler-reveal"
	if rebound || reduced || disabled || !b.InView() || c.WindowHidden() {
		// Discard interrupted motion so remounts and preference changes can
		// start from the host's current visibility.
		b.Jump(revealChannel, amount)
	} else {
		duration := 240 * time.Millisecond
		if shown {
			duration = 480 * time.Millisecond
			switch o.Variant {
			case Veil:
				duration = 380 * time.Millisecond
			case Pixel:
				duration = 460 * time.Millisecond
			}
		}
		amount = b.AnimateTo(revealChannel, amount, ui.Animation{Duration: duration, Ease: ui.Linear})
	}
	origin := local.origin.point
	rtl := c.Direction() == ui.RightToLeft
	if rtl && local.origin.pointer {
		origin.X -= eyeSize + eyeInset
	}
	glyph := icons.Eye()
	if shown {
		glyph = icons.EyeOff()
	}
	px, py, over := b.PointerPosition()
	// Paint-only motion retains values, never the build's Context or elements.
	cover := coverStyle{variant: o.Variant, origin: origin, pointer: ui.Point{X: px, Y: py}, ink: ink,
		secondary: tok.Text.Secondary, surface: tok.Action.GhostHover, rtl: rtl, fromPointer: local.origin.pointer,
		animate: !reduced && !disabled, epoch: local.epoch, hovered: hovered && over}
	b.Children(func() {
		c.Key("value")
		body := ui.Box(c).FillWidth().MinWidth(0).Shrink(1).Padding(4, 8).
			Radius(4).Clip().Unselectable()
		body.Children(func() {
			c.Key("text")
			text := ui.Text(c, value).FillWidth().MinWidth(0).
				FontSize(theme.FontBody).LineHeight(20.0 / theme.FontBody).TextColor(tok.Text.Primary).
				AccessHidden(true).Unselectable()
			if shown {
				// Stagger text sharpening slightly behind the cover's front so
				// dark glyphs do not muddle against dissolving frost bands.
				revealProgress := max(0, (amount-.18)/.82)
				if o.Variant == Grain {
					revealProgress = min(1, amount*1.25)
				}
				focus := ui.EaseOut(min(1, revealProgress))
				text.Opacity(focus).Blur(4 * (1 - focus))
			} else {
				// Invisible preserves native shaping and wrapping while excluding
				// glyph painting, input, accessible content and parent selection.
				text.Invisible()
			}
			if o.Variant == Veil && amount < 1 {
				c.Key("frost")
				ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).
					Blur(8).AccessHidden(true).Unselectable().
					Draw(func(painter *ui.Painter, r ui.Rect) { cover.paintFrost(painter, r, amount) })
			}
		})
		body.DrawOver(func(painter *ui.Painter, r ui.Rect) {
			cover.paint(painter, r, amount)
		})
		c.Key("visibility")
		ui.Box(c).Size(eyeSize, eyeSize).Shrink(0).Radius(t.Radius).Background(eyeBackground).
			Center().AccessHidden(true).Children(func() {
			ui.Icon(c, glyph).Size(theme.IconSmall, theme.IconSmall).TextColor(ink).AccessHidden(true)
		})
	})
	if !disabled {
		release := local.release
		if release.pointer {
			// MyGo may deliver a moved press and its release in separate builds.
			if _, held := b.PressedButton(); !held {
				local.release = activation{}
			}
		}
		b.ObserveInput(local.observe)
		b.OnClick(func() {
			if rebound || release.stale {
				return
			}
			s.Revealed = !s.Revealed
			local.shown, local.origin = s.Revealed, release
		})
		if shown {
			b.OnShortcut(0, ui.KeyEscape, func() { s.Revealed = false })
		}
	}
	return b
}
