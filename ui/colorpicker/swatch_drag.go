package colorpicker

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	swatchSize  float32 = 28
	swatchGap   float32 = 6
	swatchPitch         = swatchSize + swatchGap
)

type swatchDrag struct {
	active                       bool
	order                        []s.Color // last rendered order during this press
	captured, source, lastTarget swatchItemKey
	startX                       float32
	moved                        bool
}

func (d *swatchDrag) begin(key swatchItemKey, rowX float32, swatches []s.Color) {
	d.active = true
	d.captured = key
	d.source = key
	d.lastTarget = key
	d.order = slices.Clone(swatches)
	d.startX = rowX
	d.moved = false
}

func (d *swatchDrag) reset() {
	*d = swatchDrag{}
}

func (d *swatchDrag) trackMove(row, btn ui.Element, wx, wy, localX float32, rtl bool, liveSwatches []s.Color) swatchAction {
	if !d.active {
		return swatchAction{}
	}
	rowX, _, ok := row.WindowToLocal(wx, wy)
	if !ok {
		rowX = localX + btn.LayoutBounds().X - row.LayoutBounds().X
	}
	if dx := rowX - d.startX; dx > 4 || dx < -4 {
		d.moved = true
	}
	// Resolve target against the rendered order of the last laid-out frame
	// (matching btn.LayoutBounds() and captured), then sync d.order to liveSwatches.
	var action swatchAction
	if index := d.captured.index(d.order); index >= 0 {
		center := btn.LayoutBounds().X - row.LayoutBounds().X + swatchSize/2
		delta := rowX - center
		if rtl {
			delta = -delta
		}
		dst := max(0, min(len(d.order)-1, index+swatchShift(delta)))
		target := swatchKeyAt(d.order, dst)
		if target != d.source && target != d.lastTarget {
			action = swatchAction{kind: swatchDrop, source: d.source, target: target}
			d.moved = true
		}
		d.lastTarget = target
	}
	if !slices.Equal(d.order, liveSwatches) {
		d.order = append(d.order[:0], liveSwatches...)
	}
	return action
}

func swatchShift(delta float32) int {
	shift := int(delta / swatchPitch)
	if shift == 0 {
		if delta > swatchPitch*0.55 {
			return 1
		}
		if delta < -swatchPitch*0.55 {
			return -1
		}
	}
	return shift
}
