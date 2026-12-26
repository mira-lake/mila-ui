package mount

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// ObserveHostDisabled mounts a passive layout-and-transform probe on root
// without touching root's own Disabled binding. The returned reader updates
// during layout before paint so active transitions settle on the same frame,
// while the synchronous check reads inherited disabled state immediately inside
// input handlers before layout runs.
func ObserveHostDisabled(root ui.Element) (ui.Reader[bool], func() bool) {
	probe, ok := paintutil.PassiveLeaf(root, paintutil.WatchDisabledStyle)
	if !ok {
		return readers.FlagOf(prop.False), func() bool { return !root.Valid() }
	}
	sz := probe.Size()
	reactive := ui.NewMemo(func() bool {
		return sz.Get().Width > 0
	})
	syncCheck := func() bool {
		if !root.Valid() || !probe.Valid() {
			return true
		}
		if _, _, ok := root.WindowToLocal(0, 0); ok {
			return paintutil.DisabledNow(root, probe)
		}
		return reactive.Peek()
	}
	ui.OnCleanup(func() {
		probe.Remove()
		root = ui.Element{}
		probe = ui.Element{}
	})
	return reactive, syncCheck
}
