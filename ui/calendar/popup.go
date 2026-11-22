package calendar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

type datePopupKey struct {
	anchor uint64
	owner  any
}

type datePopupWatchKey uint64

// watchDatePopupAnchor follows the committed visibility and final disabled state
// of a date field. An overlay probe still runs when the anchor's route is hidden.
// The returned action guard also checks the current pass because an ancestor
// may set Disabled after building its children.
func watchDatePopupAnchor(c *ui.Context, anchor ui.Element, open *bool, discard func()) func() bool {
	if c.WindowHidden() || anchor.IsDisabled() {
		discard()
		return nil
	}
	ref := handlepool.Local(c, anchor, "date-popup-anchor")
	anchor.Bind(ref)
	probe := overlay.Owner(c, datePopupWatchKey(anchor.ID())).AccessHidden(true)
	unavailable := ui.Local(probe, "unavailable", func() bool { return false })
	if *unavailable {
		*unavailable = false
		discard()
		return nil
	}
	available := func() bool {
		target := c.Resolve(*ref)
		return target.Valid() && !target.IsDisabled() && target.InView() && !c.WindowHidden()
	}
	services := c.Services()
	probe.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
		if !*unavailable && !available() {
			*unavailable = true
			services.Invalidate()
		}
	})
	return func() bool {
		if !*open {
			return false
		}
		if !available() {
			discard()
			return false
		}
		return true
	}
}
