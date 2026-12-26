package theme

import s "github.com/egoist/mygo/style"

// BackdropPalette holds resolved resting and active colors for interactive
// geometric surface backdrops.
type BackdropPalette struct {
	// RestSeam is the subtle seam stroke color for resting backdrop cells.
	RestSeam s.Color
	// ActiveCore is the illuminated interior fill color for active backdrop cells.
	ActiveCore s.Color
	// ActiveRim is the illuminated rim stroke color for active and exiting backdrop cells.
	ActiveRim s.Color
}

// BackdropPalette returns the semantic resting seam, active core, and active
// rim colors for interactive geometric backdrops in this appearance.
func (tok Tokens) BackdropPalette() BackdropPalette {
	switch {
	case tok.appearanceTraits().FlatRestingSurfaces:
		if tok.HighContrast {
			return BackdropPalette{
				RestSeam:   tok.Surface.Canvas.Mix(tok.Border.Hairline, 0.52),
				ActiveCore: tok.Surface.Canvas.Mix(tok.Selection.Surface, 0.72),
				ActiveRim:  tok.Surface.Canvas.Mix(tok.Border.Subtle, 0.62),
			}
		}
		return BackdropPalette{
			RestSeam:   tok.Surface.Canvas.Mix(tok.Border.Hairline, 0.32),
			ActiveCore: tok.Surface.Canvas.Mix(tok.Selection.Surface, 0.48),
			ActiveRim:  tok.Surface.Canvas.Mix(tok.Border.Subtle, 0.42),
		}
	case tok.Mode.normalized() == AppearanceDark:
		if tok.HighContrast {
			return BackdropPalette{
				RestSeam:   tok.Surface.Canvas.Mix(tok.Text.Primary, 0.070),
				ActiveCore: tok.Surface.Canvas.Mix(tok.Text.Primary, 0.070),
				ActiveRim:  tok.Surface.Canvas.Mix(tok.Text.Primary, 0.19),
			}
		}
		return BackdropPalette{
			RestSeam:   tok.Surface.Canvas.Mix(tok.Text.Primary, 0.022),
			ActiveCore: tok.Surface.Canvas.Mix(tok.Text.Primary, 0.034),
			ActiveRim:  tok.Surface.Canvas.Mix(tok.Text.Primary, 0.090),
		}
	default:
		if tok.HighContrast {
			return BackdropPalette{
				RestSeam:   tok.Surface.Canvas.Mix(tok.Text.Primary, 0.085),
				ActiveCore: tok.Surface.Canvas.Mix(tok.Text.Primary, 0.070),
				ActiveRim:  tok.Surface.Canvas.Mix(tok.Text.Primary, 0.20),
			}
		}
		return BackdropPalette{
			RestSeam:   tok.Surface.Canvas.Mix(tok.Text.Primary, 0.042),
			ActiveCore: tok.Surface.Canvas.Mix(tok.Text.Primary, 0.040),
			ActiveRim:  tok.Surface.Canvas.Mix(tok.Text.Primary, 0.115),
		}
	}
}
