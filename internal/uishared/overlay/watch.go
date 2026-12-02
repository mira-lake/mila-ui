package overlay

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
)

type anchorWatchKey uint64

type anchorWatchState struct {
	unavailable bool
	open        *bool // owner at the time the paint probe observed unavailability
}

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
	st := ui.Local(probe, anchorWatchKey(0), func() anchorWatchState { return anchorWatchState{} })
	if st.unavailable {
		oldOpen := st.open
		st.unavailable, st.open = false, nil
		// A different, closed owner has already retired its presentation.
		if oldOpen == nil || oldOpen == open || *oldOpen {
			retire()
			return nil
		}
	}
	isOpen := func() bool { return !retired && (open == nil || *open) }
	observeAnchor(c, probe, ref, func(target ui.Element) bool {
		if isOpen() && !st.unavailable && !anchorInView(c, target) {
			st.unavailable, st.open = true, open
			return true
		}
		return false
	})
	return func() bool {
		if !isOpen() {
			return false
		}
		if !anchorInView(c, c.Resolve(*ref)) {
			retire()
			return false
		}
		return true
	}
}

func anchorInView(c *ui.Context, target ui.Element) bool {
	return target.Valid() && !target.IsDisabled() && target.InView() && !c.WindowHidden()
}

type anchorLayoutKey uint64

// WatchAnchorLayout reports whether the source has committed layout and is
// enabled. The owner identifies the watch, which starts ready for a valid
// source and keeps observing while suspended. If bounds is supplied, changes
// to the source's visual bounds also request a rebuild so the caller can size
// its attachment.
func WatchAnchorLayout(c *ui.Context, owner, source ui.Element, bounds *ui.Rect) bool {
	probe := Owner(c, anchorLayoutKey(owner.ID())).AccessHidden(true)
	ref := handlepool.Local(c, probe, anchorLayoutKey(0))
	ready := ui.Local(probe, "anchor-ready", func() bool { return true })
	if !source.Valid() {
		*ready = false
		return false
	}
	source.Bind(ref)
	var tracked ui.Rect
	trackBounds := bounds != nil
	if trackBounds {
		tracked = *bounds
	}
	observeAnchor(c, probe, ref, func(target ui.Element) bool {
		available := false
		if target.Valid() {
			layout := target.LayoutBounds()
			available = (layout.W > 0 || layout.H > 0) && !target.IsDisabled()
		}
		if *ready != available {
			*ready = available
			return true
		}
		return available && trackBounds && target.Bounds() != tracked
	})
	return *ready
}

// The probe lives in the window layer and can observe even a hidden source.
// Resolve the current build's element only when committed layout is available.
func observeAnchor(c *ui.Context, probe ui.Element, ref *ui.Handle, changed func(ui.Element) bool) {
	services := c.Services()
	probe.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
		if changed(c.Resolve(*ref)) {
			services.Invalidate()
		}
	})
}
