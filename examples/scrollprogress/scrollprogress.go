// Package scrollprogressexamples contains canonical, compilable Mila UI scroll progress usage examples.
package scrollprogressexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/scrollprogress"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Model holds host-owned scroll state for scroll progress examples.
type Model struct {
	Scroll *ui.ScrollState
}

// ScrollProgress01 demonstrates a scrollable container with a top scrub bar,
// back-to-top ring, and reduced-motion-aware smooth scrolling.
//
//mila:example ScrollProgress-01
func ScrollProgress01(model *Model, renderArticle func()) {
	// Initialize model.Scroll with ui.NewScrollState() on the owning model.
	reduced := motion.Reduced()
	ui.Watch(reduced.Get, func(still, _ bool) {
		if still && model.Scroll.Scrolling() {
			model.Scroll.ScrollTo(0, model.Scroll.Y())
		}
	})
	scrollprogress.Scroll(model.Scroll, scrollprogress.ScrollOptions{
		HideScrollbar: true,
		Bar: scrollprogress.BarOptions{
			Position: scrollprogress.Top,
			Scrub:    true,
		},
		ShowRing: true,
		Ring: scrollprogress.RingOptions{
			Label: prop.Str("Back to top"),
			OnClick: func() {
				if reduced.Peek() {
					model.Scroll.ScrollTo(0, 0)
				} else {
					model.Scroll.ScrollTo(0, 0, ui.Smooth)
				}
			},
		},
	}, renderArticle).Style(
		style.Width(style.Fill),
		style.Height(336),
		theme.Style((*theme.Tokens).PanelStyle),
	)
}
