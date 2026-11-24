//go:build !mila_enhanced

package motion

import "github.com/egoist/mygo/ui"

func renderBlurOutUp(c *ui.Context, text string, o BlurOutUpOptions) ui.Element {
	return renderBlurOutUpWhole(c, text, o)
}
