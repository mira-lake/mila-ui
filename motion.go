//go:build mila_enhanced

package mila

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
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

// RevealMessageBody consumes accepted append evidence at the existing keyed
// MessageFlow body seam. No source bytes are queued or withheld. Revision must
// identify each accepted update, including same-record repeated appends.
func RevealMessageBody(c *ui.Context, p MessageRecord, o *markdown.Options) {
	if p.Kind != MessageAssistant {
		o.Tail = nil
		markdown.View(c, p.Text, o)
		return
	}
	o.Tail = &markdown.AcceptedTail{Event: p.Reveal.Revision, Append: p.Reveal.AppendTail, Historical: p.Reveal.Historical, Flush: p.Reveal.Flush}
	markdown.View(c, p.Text, o)
}

func clearMessageTail(o *markdown.Options) { o.Tail = nil }
func clearReadAnchor(s *ui.ScrollState)    { s.ReadAnchor = nil }
