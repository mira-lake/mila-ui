//go:build !mila_enhanced

package mila

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

const nativeSelectionAvailable = false

type proposalSelection struct{ active uint64 }

func (s *ProposalState) locateAnnotation(r ProposalRange) {
	if s.ValidRange(r) {
		s.Open, s.Raw = true, false
	}
}

func proposalRendered(c *ui.Context, s *ProposalState, o ProposalOptions) {
	c.Key("proposal-rendered")
	ui.Scroll(c).Hidden(s.Raw).TrackScroll(&s.Scroll).Grow(1).MinHeight(0).FillWidth().Padding(SpaceControl).Children(func() {
		if s.document.Markdown == "" {
			ui.Text(c, "尚无方案正文")
			return
		}
		s.md.OnLink = func(url string) {
			if o.OpenLink != nil {
				o.OpenLink(s.document, url)
			}
		}
		markdown.View(c, s.document.Markdown, &s.md)
	})
}
