//go:build !mila_enhanced

package working

import "github.com/egoist/mygo/ui"

func workingStatusText(c *ui.Context, text string, ink ui.Color, _, _, _, _, hasMetrics bool, _ *workingBarClock) ui.Element {
	el := ui.Text(c, text).TextColor(ink)
	if !hasMetrics {
		el.Grow(1)
	}
	return el
}
