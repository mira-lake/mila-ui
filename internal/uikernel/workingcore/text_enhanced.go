//go:build mila_enhanced

package workingcore

import (
	"github.com/egoist/mygo/ui"
	"time"
)

type workingTextFrame = ui.TextSweepFrame

const workingTextAnimated = true

func workingText(c *ui.Context, text string, frame *workingTextFrame) ui.Element {
	light := ui.RGB(0, 0, 0)
	if c.Theme().Dark {
		light = ui.RGB(255, 255, 255)
	}
	return ui.RichText(c, ui.Span{Text: text, Sweep: &ui.TextSweep{Target: light, Strength: .35, Frame: frame}})
}

func motionText(c *ui.Context, text string, animate bool) ui.Element {
	if !animate {
		return ui.Text(c, text)
	}
	light := ui.RGB(0, 0, 0)
	if c.Theme().Dark {
		light = ui.RGB(255, 255, 255)
	}
	return ui.RichText(c, ui.Span{Text: text, Sweep: &ui.TextSweep{Period: 3800 * time.Millisecond, Target: light, Strength: 0.35}})
}
