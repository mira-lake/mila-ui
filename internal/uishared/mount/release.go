package mount

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

var releaseObserverStyle = s.Of(
	s.Position(s.Absolute),
	s.Insets(0),
	s.ZIndex(100),
)

var childObserverStyle = s.Of(s.Position(s.Absolute), s.Insets(0))

func observeReleaseWithLeaf(host ui.Element, observe func(ui.InputEvent)) (ui.Element, bool) {
	return observeReleaseLeaf(ui.Current(), host, func(h ui.Element) (ui.Element, bool) {
		return paintutil.PassiveLeaf(h, releaseObserverStyle)
	}, observe)
}

// ObserveRelease installs a child observer that receives pointer input only
// when the host and its ancestors are enabled. Multiple calls on the same host
// share one passive child leaf so observers never shadow each other and the
// host's own ObserveInput slot remains free for callers.
func ObserveRelease(host ui.Element, observe func(ui.InputEvent)) bool {
	_, ok := observeReleaseWithLeaf(host, observe)
	return ok
}
