//go:build !mila_enhanced

package working

import "github.com/egoist/mygo/ui"

func workingStatusText(c *ui.Context, text string, ink ui.Color, _, _ bool) ui.Element {
	return ui.Text(c, text).TextColor(ink)
}
