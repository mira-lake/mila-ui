package imageviewer

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/imagecore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ItemValue is what Thumbnail accepts for its item: a static Item value or a
// reactive getter yielding Item.
type ItemValue interface {
	Item | func() Item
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

func hasValidImage(src ui.ImageSource) bool {
	if src == nil {
		return false
	}
	w, h := ui.ImageSize(src)
	return imagecore.ValidImageSize(w, h)
}
