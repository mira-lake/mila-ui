package themerecipe

import (
	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SegmentedRecess returns the track wash and the opaque backing for the thumb.
func SegmentedRecess(tok *theme.Tokens, base s.Color) (wash, backing s.Color) {
	// Scale the wash inversely with luminance, capping it on dark cards.
	luminance := theme.RelativeLuminance(base)
	alpha := uint8(min(92, 10/max(.1, luminance)) + .5)
	wash = tok.RestingSurface(theme.WithAlpha8(tok.Surface.Scrim, alpha))
	return wash, theme.Composite(wash, base)
}
