package theme

import s "github.com/egoist/mygo/style"

// MenuRowSurface returns the fill for a selectable row in a floating menu.
// On raised dark panels, lift the neutral states from the panel itself so
// they remain distinct from the panel without tinting the selection.
func (tok *Tokens) MenuRowSurface(selected, highlighted, pressed bool) s.Color {
	if tok.Mode == AppearanceDark && !selected {
		panel := tok.Surface.OverlayOpaque
		if pressed {
			return panel.Mix(tok.Text.Secondary, .15)
		}
		if highlighted {
			return panel.Mix(tok.Text.Secondary, .112)
		}
	}
	return tok.InteractiveSurface(selected, highlighted, pressed)
}
