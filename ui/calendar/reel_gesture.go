package calendar

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var reelSnapSpring = ui.Animation{
	Spring: ui.SpringOptions{
		Duration:  theme.DurationSpring,
		Bounce:    0,
		Precision: 0.001,
	},
}

func (d reelDrum) beginDrag(y float32) {
	d.state.core.BeginDrag(d.index, y, d.domain)
}

func (d reelDrum) trackDrag(e ui.Element) {
	col := d.col
	_, dy, held := e.Dragged()
	if d.unavailable || d.options.ReadOnly {
		return
	}
	if e.PressCanceled() {
		if col.Dragging {
			d.state.core.AbortDrag(d.domain)
		}
		col.WheelAcc = 0
		return
	}
	// Capture follows the native key. Only the owner of the down event
	// consumes its moves, including the last delta delivered after release.
	if !col.Dragging {
		return
	}
	if held {
		if rawSlot, ok := col.UpdateDrag(dy, d.rowH); ok {
			d.applySlot(rawSlot, false)
		}
		return
	}
	col.Dragging = false
	if col.DragMoved {
		d.finishDrag(e)
	}
}

func (d reelDrum) finishDrag(e ui.Element) {
	_, vy, ended := e.DragEnded()
	slot := d.col.ComputeFlingTarget(vy, d.rowH, ended, d.reduced, ui.Project)
	d.applySlot(slot, true)
}

func (d reelDrum) release(ev ui.InputEvent) bool {
	col := d.col
	if ev.Canceled {
		col.WheelAcc = 0
		if col.Dragging {
			d.state.core.AbortDrag(d.domain)
		}
		return false
	}
	if ev.Button != 0 || !col.Dragging || d.unavailable || d.options.ReadOnly {
		return false
	}
	if !col.ShouldTapRelease(ev.Y) {
		return false
	}
	col.Dragging = false
	if slot, ok := calendarcore.TapReelSlot(col.Shown, d.radius, d.rowH, ev.Y-d.height/2, d.spec); ok {
		d.applySlot(slot, true)
		return true
	}
	return false
}

func (d reelDrum) scroll(ev ui.InputEvent) bool {
	// Keep vertical wheel input within the reel, including in read-only mode.
	steps, consumed := d.col.AccumulateWheel(ev.DY, ev.Precise, d.options.ReadOnly, ev.Time, 260*time.Millisecond, d.rowH)
	if steps != 0 {
		d.step(steps)
	}
	return consumed
}

func (d reelDrum) position(elem ui.Element) bool {
	col := d.col

	var shown float32
	switch {
	case col.Dragging && col.DragMoved && !col.ForceJump:
		vis := col.DragRaw
		if d.reduced {
			vis = float32(calendarcore.NearestReelSlot(vis, d.domain.IndexFor(d.state.core.Draft, d.spec.Kind), d.spec))
		} else if !d.spec.Cyclic {
			_, hi := calendarcore.ColumnBoundsRange(d.spec, d.state.core.Draft)
			vis = ui.Rubberband(vis, 0, float32(hi), 2.1)
		}
		shown = elem.Jump("pos", vis)
	case d.reduced || col.ForceJump:
		col.ForceJump = false
		col.UseFlingVel = false
		shown = elem.Jump("pos", col.Target)
	default:
		anim := reelSnapSpring
		if col.UseFlingVel {
			anim.Spring.Velocity = col.FlingVel
			col.UseFlingVel = false
		}
		shown = elem.AnimateTo("pos", col.Target, anim)
		if canon, snapped := calendarcore.CanonicalCyclicTarget(shown, col.Target, d.spec.Count, d.spec.Cyclic, elem.Settled("pos")); snapped {
			col.Target = canon
			shown = elem.Jump("pos", canon)
		}
	}
	col.Shown = shown

	return calendarcore.IsReelColumnMoving(col.Dragging, elem.Settled("pos"), shown, col.Target)
}
