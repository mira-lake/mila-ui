package theme

import s "github.com/egoist/mygo/style"

// SegmentedRecess returns the track wash, opaque thumb backing, hover
// and press fills, and hover ink for unselected segments. Paint the fills
// over the track so feedback follows the surface underneath it.
func (tok *Tokens) SegmentedRecess() (track, backing, hover, pressed, hoverInk s.Color) {
	if tok == nil {
		return
	}
	if tok.appearanceTraits().FlatRestingSurfaces {
		track = tok.restingSurface(tok.Surface.Base)
		return track, track, tok.Surface.Hover, tok.Surface.Pressed, tok.Text.Secondary
	}
	if tok.Mode == AppearanceDark {
		track = WithAlpha8(rgb000000, 92)
		hover, pressed = rgbFFFFFF.Alpha(.07), rgbFFFFFF.Alpha(.11)
	} else {
		track = WithAlpha8(rgb000000, 12)
		hover, pressed = rgb000000.Alpha(.06), rgb000000.Alpha(.10)
	}
	return track, Composite(track, tok.Surface.Base), hover, pressed, tok.Text.Primary
}
