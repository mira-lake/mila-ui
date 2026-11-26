//go:build mila_enhanced

package markdown

import "github.com/egoist/mygo/ui"

const previewNativeVertical = true

// The SDK reports vertical scrollbar motion with a window-owned sequence.
// Give those captured presses their own native scrollbar. Wheel and keyboard
// input still route through the image viewport and its actual caller binding.
type previewNativeScroll struct {
	input ui.ScrollState
}

func (s *previewNativeScroll) bind(c *ui.Context, viewport ui.Element, p *ImagePreview, owner *previewViewport, width, height float32) {
	viewport.ScrollbarAxes(true, false)
	s.input.X, s.input.Y = p.Scroll.X, p.Scroll.Y
	s.input.UserScroll = func(ev ui.ConsumedScroll) {
		if p.viewport != owner || !p.open || p.item.Picture == nil {
			return
		}
		p.Scroll.X, p.Scroll.Y = s.input.X, s.input.Y
		if notify := p.Scroll.UserScroll; notify != nil {
			p.Scroll.ReadAnchor = nil
			notify(ev)
		}
	}
	bar := ui.ScrollBoth(c.Key("picture-vertical-scrollbar")).Absolute().Fill().MinWidth(0).
		KeepScrollbars(true).ScrollbarAxes(false, true).TrackScroll(&s.input).AccessHidden(true)
	bar.HitTest(func(_, _ float32, _ ui.Rect) bool {
		// The viewport's input observer runs before native press hit testing.
		// Only that press needs the bar. Its native thumb keeps the capture.
		press := owner.nativePress && p.viewport == owner && p.open
		owner.nativePress = false
		return press
	}).Children(func() {
		ui.Box(c).Size(width, height).Shrink(0).IgnoreInput(true)
	})
	ui.AfterLayout(c, func() {
		// A late host write or a running ScrollTo can move the image in
		// this very layout. Align the bar before it paints or takes input.
		if p.viewport == owner && (s.input.X != p.Scroll.X || s.input.Y != p.Scroll.Y) {
			s.input.X, s.input.Y = p.Scroll.X, p.Scroll.Y
			c.Resolve(s.input.Handle).TrackScroll(&s.input)
		}
	})
}

func stopPreviewScroll(s *ui.ScrollState) {
	if s.Scrolling() {
		*s = ui.ScrollState{
			Handle: s.Handle, X: s.X, Y: s.Y, MaxX: s.MaxX, MaxY: s.MaxY,
			UserScroll: s.UserScroll, ReadAnchor: s.ReadAnchor,
		}
	}
}
