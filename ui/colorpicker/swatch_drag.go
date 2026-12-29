package colorpicker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

const (
	swatchSize             float32 = 28
	swatchGap              float32 = 6
	swatchDragThreshold    float32 = 4
	swatchDragVerticalSlop float32 = 24
)

type swatchDrag struct {
	active                       bool
	captured, source, lastTarget swatchItemKey
	start                        ui.Point
	moved                        bool
	cancelTile                   func(suppressClick bool)
}

func (d *swatchDrag) begin(key swatchItemKey, start ui.Point, cancelTile func(bool)) {
	if d.active {
		d.cancel(false)
	}
	d.active = true
	d.captured = key
	d.source = key
	d.lastTarget = key
	d.start = start
	d.moved = false
	d.cancelTile = cancelTile
}

func (d *swatchDrag) cancel(suppressClick bool) {
	if !d.active {
		return
	}
	cb := d.cancelTile
	*d = swatchDrag{}
	if cb != nil {
		cb(suppressClick)
	}
}

func (d *swatchDrag) reset() {
	*d = swatchDrag{}
}

func (d *swatchDrag) trackMove(pt ui.Point, shown ui.Rect, layout *swatchLayoutSnapshot) swatchAction {
	if !d.active || layout == nil {
		return swatchAction{}
	}
	dx := pt.X - d.start.X
	dy := pt.Y - d.start.Y
	if dx*dx+dy*dy >= swatchDragThreshold*swatchDragThreshold {
		d.moved = true
	}
	if !d.moved {
		return swatchAction{}
	}
	target, ok := layout.hitTest2D(pt, shown)
	if !ok {
		d.lastTarget = d.source
		return swatchAction{}
	}
	var action swatchAction
	if target != d.source && target != d.lastTarget {
		action = swatchAction{kind: swatchDrop, source: d.source, target: target}
	}
	d.lastTarget = target
	return action
}

type swatchTileGesture struct {
	clearSuppress func()
}

func bindSwatchTileGesture(
	c *ui.Context,
	btn ui.Element,
	key swatchItemKey,
	store *swatchStore,
	drag *swatchDrag,
	alive *bool,
	pressedSig *ui.Signal[bool],
	editableFn func() bool,
	canMutateFn func() bool,
	canEdit func() bool,
	peekSwatches func() []s.Color,
	runAction func(swatchAction),
) swatchTileGesture {
	guardBlocked := mount.GuardSelfRelease(btn)
	var (
		suppressClick bool
		suppressSeq   uint64
	)
	clearSuppress := func() {
		suppressSeq++
		suppressClick = false
	}
	scheduleSuppress := func() {
		suppressSeq++
		seq := suppressSeq
		suppressClick = true
		c.Post(func() {
			if *alive && suppressSeq == seq {
				suppressClick = false
			}
		})
	}
	cancelTile := func(suppress bool) {
		pressedSig.Set(false)
		if suppress {
			suppressSeq++
			suppressClick = true
		} else {
			clearSuppress()
		}
	}
	cancelOwnDrag := func() {
		clearSuppress()
		pressedSig.Set(false)
		if drag.active && drag.captured == key {
			drag.reset()
		}
	}

	btn.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			clearSuppress()
			if ev.Button != 0 {
				cancelOwnDrag()
				return
			}
			if !ui.Untrack(editableFn) || !canEdit() {
				return
			}
			pressedSig.Set(true)
			if ui.Untrack(canMutateFn) {
				pt, ok := paintutil.PointerLocal(store.row, ev)
				if !ok {
					return
				}
				if len(store.layout.slots) == 0 {
					store.refreshLayout(peekSwatches(), nil)
				}
				drag.begin(key, pt, cancelTile)
			}
		case ui.PointerMove:
			if !drag.active || drag.captured != key || !ui.Untrack(canMutateFn) {
				return
			}
			if !canEdit() {
				cancelOwnDrag()
				return
			}
			pt, ok := paintutil.PointerLocal(store.row, ev)
			if !ok {
				return
			}
			if act := drag.trackMove(pt, store.row.Shown(), &store.layout); act.kind != swatchIdle {
				runAction(act)
			}
		case ui.PointerRelease:
			pressedSig.Set(false)
			if drag.active && drag.captured == key {
				wasMoved := drag.moved
				drag.reset()
				if ev.Button == 0 && wasMoved {
					scheduleSuppress()
				} else {
					clearSuppress()
				}
			} else if ev.Button == 0 && suppressClick {
				// Release completing an externally interrupted press: suppress
				// the upcoming click for this release only, then clear.
				scheduleSuppress()
			} else if ev.Button != 0 {
				clearSuppress()
			}
		case ui.PointerCancel:
			cancelOwnDrag()
		}
	})

	btn.OnPressOutside(cancelOwnDrag)
	btn.OnFocus(func(focused bool) {
		if !focused && !store.transferringDragFocus {
			cancelOwnDrag()
		}
	})
	ui.OnCleanup(func() {
		if drag.active && drag.captured == key {
			drag.reset()
		}
	})

	btn.OnClick(func() {
		blocked := guardBlocked()
		if suppressClick {
			clearSuppress()
			return
		}
		if blocked || !ui.Untrack(editableFn) {
			return
		}
		runAction(swatchAction{kind: swatchSelect, source: key})
	})

	return swatchTileGesture{clearSuppress: clearSuppress}
}
