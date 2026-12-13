package segmented

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var passiveOverlayStyle = s.Of(
	s.Position(s.Absolute),
	s.Insets(0),
	s.ZIndex(10),
)

func segmentOptionsEqual(a, b []SegmentOption) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].ID != b[i].ID ||
			a[i].Label != b[i].Label ||
			a[i].Description != b[i].Description ||
			a[i].Icon != b[i].Icon ||
			a[i].Disabled != b[i].Disabled ||
			a[i].Width != b[i].Width ||
			a[i].MenuOpen != b[i].MenuOpen ||
			a[i].MenuLabel != b[i].MenuLabel ||
			(a[i].RenderMenu == nil) != (b[i].RenderMenu == nil) {
			return false
		}
		// RenderMenu closures are not comparable in Go; treat options carrying
		// a RenderMenu callback as unequal when their upstream memo recomputes
		// so refreshed closures take effect cleanly.
		if a[i].RenderMenu != nil {
			return false
		}
	}
	return true
}

func attachOverlayProbe(host ui.Element, draw func(*ui.Painter, ui.Rect, *theme.Tokens)) (*paintutil.HostProbe, ui.Element) {
	probe := paintutil.NewHostProbe(false, nil, nil)
	probe.Attach(host)
	tokens := probe.Tokens()
	active := ui.Current().WindowActive()
	canvas, ok := paintutil.PassiveCanvas(host, passiveOverlayStyle)
	if ok {
		canvas.Draw(func(p *ui.Painter, r ui.Rect) {
			draw(p, r, paintutil.WindowTokens(p, tokens.Peek(), active.Peek()))
		})
	}
	return probe, canvas
}

func snapAnimated(a *ui.Animated, v float32) {
	if a == nil {
		return
	}
	a.Jump(v)
	a.Stop()
}
