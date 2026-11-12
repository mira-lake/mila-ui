//go:build !mila_enhanced

package mila

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

func motionText(c *ui.Context, text string, _ bool) ui.Element { return ui.Text(c, text) }

type workingTextFrame struct{ X, Width, Phase, Strength float32 }

const workingTextAnimated = false

func workingText(c *ui.Context, text string, _ *workingTextFrame) ui.Element {
	return ui.Text(c, text)
}

// RevealMessageBody uses immediate official Markdown in ordinary builds. The
// explicit enhanced build adds accepted-tail motion without changing the source.
func RevealMessageBody(c *ui.Context, p MessageRecord, o *markdown.Options) {
	markdown.View(c, p.Text, o)
}
func clearMessageTail(*markdown.Options) {}
func clearReadAnchor(*ui.ScrollState)    {}
