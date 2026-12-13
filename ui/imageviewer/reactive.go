package imageviewer

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/imagecore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// OptionsValue is what Viewer accepts: a static Options value, or a function,
// signal, memo, or async value yielding Options.
type OptionsValue interface {
	Options |
		func() Options |
		*ui.Signal[Options] |
		*ui.Memo[Options] |
		*ui.Async[Options]
}

// ItemValue is what Thumbnail accepts for its item: a static Item value, or a
// function, signal, memo, or async value yielding Item.
type ItemValue interface {
	Item |
		func() Item |
		*ui.Signal[Item] |
		*ui.Memo[Item] |
		*ui.Async[Item]
}

// ThumbnailOptionsValue is what Thumbnail accepts: a static ThumbnailOptions
// value, or a function, signal, memo, or async value yielding ThumbnailOptions.
type ThumbnailOptionsValue interface {
	ThumbnailOptions |
		func() ThumbnailOptions |
		*ui.Signal[ThumbnailOptions] |
		*ui.Memo[ThumbnailOptions] |
		*ui.Async[ThumbnailOptions]
}

// Media backing and the over-image badge use dark roles in light windows.
var (
	darkMediaTokens         = theme.Resolve(theme.AppearanceDark, false)
	darkMediaContrastTokens = theme.Resolve(theme.AppearanceDark, true)
)

func mediaTokens(window *theme.Tokens) *theme.Tokens {
	if window == nil {
		return darkMediaTokens
	}
	if window.Mode != theme.AppearanceLight {
		return window
	}
	if window.HighContrast {
		return darkMediaContrastTokens
	}
	return darkMediaTokens
}

func toCoreRect(r ui.Rect) imagecore.Rect {
	return imagecore.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func styleViewerFloating(panel ui.Element, tokReader ui.Reader[*theme.Tokens]) ui.Element {
	panel.Style(s.Dynamic(func() s.Attr {
		t := tokReader.Get()
		if t.HighContrast && !t.Traits.StrokeElevation {
			return s.Of(t.FloatingStyle(), s.BorderColor(t.Border.Control))
		}
		return t.FloatingStyle()
	})).MaterialFunc(func() ui.Material {
		return tokReader.Get().FloatingMaterial()
	})
	return panel
}
