package button

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// A single resolved tone supplies the rail, advancing fill, grip and labels.
type slidePalette struct {
	theme.Tone
	base, light s.Color
	shadow      s.Color
}

func sameSlidePalette(a, b *slidePalette) bool {
	return a != nil && b != nil && *a == *b
}

func resolveSlidePalette(tok *theme.Tokens, native *ui.Theme, variant SlideVariant, disabled, done bool) slidePalette {
	res := func(c s.Color) s.Color { return paintutil.Color(native, c) }
	var t theme.Tone
	switch {
	case disabled:
		t = theme.Tone{
			Text: tok.Disabled.Text, Mark: tok.Disabled.Icon, Border: tok.Disabled.Border,
			Surface: tok.Disabled.Surface, Fill: tok.Disabled.Border, FillPressed: tok.Disabled.Border,
			OnFill: tok.Disabled.Text,
		}
	case done:
		t = tok.Status.Success
	case variant == SlidePrimary:
		// Follow custom accents, including monochrome themes.
		t = tok.ToneFromSeed(res(tok.Action.Primary))
		t.Fill, t.FillPressed, t.OnFill = tok.Action.Primary, tok.Action.PrimaryPressed, tok.Action.OnPrimary
	case variant == SlideNeutral:
		t = theme.Tone{
			Text: tok.Text.Primary, Mark: tok.Text.Secondary, Border: tok.Border.Control,
			Surface: tok.Surface.Inset, Fill: tok.Surface.Inverse, OnFill: tok.Text.OnInverse,
			FillPressed: buttonface.MixResolved(native, tok.Surface.Inverse, tok.Surface.Canvas, .10),
		}
	default:
		t = tok.Status.Danger
	}
	t.Text, t.Mark, t.Border = res(t.Text), res(t.Mark), res(t.Border)
	t.Surface, t.Fill, t.FillPressed, t.OnFill = res(t.Surface), res(t.Fill), res(t.FillPressed), res(t.OnFill)
	base := theme.Composite(t.Surface, res(tok.Surface.Inset))
	raised := res(tok.Surface.Raised)
	light := theme.Composite(t.Surface, raised).Mix(raised, .56)
	if tok.Traits.FlatRestingSurfaces {
		base = res(tok.Surface.Canvas)
		light = base
	}
	var shadow s.Color
	if !disabled {
		t.Text = paintutil.FitInk(t.Text, base.Mix(light, .5), theme.ContrastNormalText, res(tok.Text.Primary))
		t.FillPressed = paintutil.FitInk(t.FillPressed, t.OnFill, theme.ContrastNormalText, t.Fill)
		t.Fill = paintutil.FitInk(t.Fill, t.OnFill, theme.ContrastNormalText, t.FillPressed)
		if !tok.Traits.SuppressShadows {
			shadow = res(tok.Shadow.Card.Color)
		}
	}
	return slidePalette{Tone: t, base: base, light: light, shadow: shadow}
}

// The painter sees inherited disabled state and subtree theme changes in the
// same frame, even before the corresponding bindings have caught up.
func (ctrl *slideController) face(p *ui.Painter) slideFace {
	base := ctrl.tokens.Peek()
	tok := paintutil.PaintTokens(base, p.Theme())
	variant := ctrl.o.Variant
	busy := ui.Untrack(ctrl.readBusy)
	done := !busy && ui.Untrack(ctrl.readDone)
	disabled := ctrl.confirmed == nil || p.Disabled()
	var pal slidePalette
	if cached := ctrl.palette.Peek(); cached != nil {
		pal = *cached
	}
	if tok != base || disabled != ui.Untrack(ctrl.readDisabled) {
		pal = resolveSlidePalette(tok, p.Theme(), variant, disabled, done)
	}
	st := ctrl.st
	return slideFace{
		tok: tok, slidePalette: pal,
		danger: variant == SlideDanger && !done, disabled: disabled, busy: busy, done: done,
		rtl: ctrl.rtlReader.Peek(), adjusting: st.draggingSig.Peek() || st.keyModeSig.Peek(), armed: st.armedSig.Peek(),
		reduced:  ctrl.reduced.Peek() || disabled || !ctrl.winActive.Peek() || ctrl.winHidden.Peek() || ctrl.c.Instant(),
		position: min(max(st.visualAnim.Peek(), 0), 1),
		heat:     st.hoverAnim.Peek(), detent: st.armedAnim.Peek(),
	}
}

type slideFace struct {
	slidePalette
	tok                            *theme.Tokens
	danger, disabled, busy, done   bool
	rtl, adjusting, armed, reduced bool
	position, heat, detent         float32
}
