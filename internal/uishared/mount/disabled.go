package mount

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

// ObserveHostDisabled mounts a passive layout-and-transform probe on root
// without touching root's own Disabled binding. The returned reader updates
// during layout before paint so active transitions settle on the same frame,
// while the synchronous check reads inherited disabled state immediately inside
// input handlers before layout runs.
func ObserveHostDisabled(root ui.Element) (ui.Reader[bool], func() bool) {
	return paintutil.ObserveDisabled(root)
}
