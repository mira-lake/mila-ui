package codechrome

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
)

const quietToolSize = 24

var quietIconStyle = button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true}

// QuietTool builds a compact icon button that retains the current editor focus.
// Checked state, active styling and activation belong to the caller.
func QuietTool(c *ui.Context, label string, glyph *ui.SVG) ui.Element {
	b := quietIconBase(c)
	renderQuietIcon(c, b, label, glyph)
	return b
}

func quietIconBase(c *ui.Context) ui.Element {
	return button.StyleButton(c, ui.ButtonBase(c), quietIconStyle).Size(quietToolSize, quietToolSize).KeepFocus()
}

func renderQuietIcon(c *ui.Context, b ui.Element, label string, glyph *ui.SVG) {
	b.Label(label).Tooltip(label)
	button.RenderContent(c, b, label, button.Options{Style: quietIconStyle, Icon: glyph})
}
