package overlay

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
)

type anchorWatchKey uint64

// WatchAnchor tracks the availability of one open overlay per anchor. Call it
// in each build while presenting the overlay. A nil return means the caller
// should omit the overlay. Check the returned guard in deferred actions so a
// late ancestor disable can block an action in the current build.
//
// If open is supplied, a closed overlay skips the watch and retirement clears
// the flag before calling discard. With nil open, the caller tracks whether to
// keep presenting the overlay. Discard is optional and may clear draft state.
func WatchAnchor(c *ui.Context, anchor ui.Element, open *bool, discard func()) func() bool {
	if open != nil && !*open {
		return nil
	}
	retired := false
	retire := func() {
		retired = true
		if open != nil {
			*open = false
		}
		if discard != nil {
			discard()
		}
	}
	if c.WindowHidden() || !anchor.Valid() || anchor.IsDisabled() {
		retire()
		return nil
	}
	ref := handlepool.Local(c, anchor, anchorWatchKey(0))
	anchor.Bind(ref)
	// A window overlay still paints when the anchor's route is hidden. At
	// paint time InView reflects committed layout, including a first mount.
	probe := Owner(c, anchorWatchKey(anchor.ID())).AccessHidden(true)
	unavailable := ui.Local(probe, anchorWatchKey(0), func() bool { return false })
	if *unavailable {
		*unavailable = false
		retire()
		return nil
	}
	available := func() bool {
		target := c.Resolve(*ref)
		return target.Valid() && !target.IsDisabled() && target.InView() && !c.WindowHidden()
	}
	isOpen := func() bool { return !retired && (open == nil || *open) }
	services := c.Services()
	probe.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
		if isOpen() && !*unavailable && !available() {
			*unavailable = true
			services.Invalidate()
		}
	})
	return func() bool {
		if !isOpen() {
			return false
		}
		if !available() {
			retire()
			return false
		}
		return true
	}
}
