//go:build !mila_enhanced

package workingcore

import (
	"github.com/egoist/mygo/ui"
)

func motionText(c *ui.Context, text string, _ bool) ui.Element { return ui.Text(c, text) }

type workingTextFrame struct{ X, Width, Phase, Strength float32 }

const workingTextAnimated = false

func workingText(c *ui.Context, text string, _ *workingTextFrame) ui.Element {
	return ui.Text(c, text)
}
