package segmented

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	passiveOverlayStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.ZIndex(10),
	)
	disabledLayoutStyle = s.Of(
		s.Position(s.Absolute),
		s.Size(0),
		s.Disabled(s.Width(1)),
	)
)

func innerRadiusFor(tok *theme.Tokens, sz theme.ControlSize, round bool) float32 {
	r := tok.Radius.Control
	if sz == button.Compact || sz == button.Mini {
		r = tok.Radius.Small
	}
	if round {
		r = sz.Height() / 2
	}
	return r
}

func observeDisabled(host ui.Element) ui.Reader[bool] {
	if !host.Valid() {
		return paintutil.EffectiveDisabled(host)
	}
	leaf, ok := paintutil.PassiveLeaf(host, disabledLayoutStyle)
	if !ok {
		return paintutil.EffectiveDisabled(host)
	}
	alive := mount.Alive()
	size := leaf.Size()
	return readers.Pair[bool]{
		Read: func() bool {
			sz := size.Get()
			return !*alive || !host.Valid() || !leaf.Valid() || sz.Width > 0
		},
		Sample: func() bool {
			return !*alive || !host.Valid() || !leaf.Valid() || size.Peek().Width > 0
		},
	}
}

func attachOverlayCanvas(host ui.Element, tokens ui.Reader[*theme.Tokens], draw func(*ui.Painter, ui.Rect, *theme.Tokens)) ui.Element {
	active := ui.Current().WindowActive()
	canvas, ok := paintutil.PassiveCanvas(host, passiveOverlayStyle)
	if ok {
		canvas.Draw(func(p *ui.Painter, r ui.Rect) {
			draw(p, r, paintutil.WindowTokens(p, tokens.Peek(), active.Peek()))
		})
	}
	return canvas
}

func bindInsetFocusRing(el ui.Element, tokens ui.Reader[*theme.Tokens]) {
	if !el.Valid() || readers.IsNil(tokens) {
		return
	}
	apply := func() {
		if tok := tokens.Peek(); tok != nil {
			// Match the native ring width when the host leaves it unset.
			width := tok.Focus.Width
			if width <= 0 {
				width = theme.BorderWidthStrong
			}
			// Leave a gap between the moving selection edge and the inset ring.
			tok.ConfigureFocusRing(el, false).FocusRingOffset(-width - theme.SpaceHairline)
		}
	}
	apply()
	readers.WatchUint64(func() uint64 {
		return paintutil.TokenStamp(tokens.Get())
	}, func(_, _ uint64) {
		if el.Valid() {
			apply()
		}
	})
}

func snapAnimated(a *ui.Animated, v float32) {
	if a == nil {
		return
	}
	a.Jump(v)
	a.Stop()
}
