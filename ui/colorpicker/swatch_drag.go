package colorpicker

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

const (
	swatchSize  float32 = 28
	swatchGap   float32 = 6
	swatchPitch         = swatchSize + swatchGap
)

type swatchDrag struct {
	order              []ui.Color // last rendered order during this press
	source, lastTarget swatchItemKey
}

func (d *swatchDrag) track(row, btn ui.Element, captured swatchItemKey, dx float32, rtl bool, swatches []ui.Color) swatchAction {
	if d.order == nil {
		d.source, d.lastTarget = captured, captured
		d.order = slices.Clone(swatches)
	}
	var action swatchAction
	if dx != 0 {
		// Read the pointer in row coordinates so the swatch's hover and press
		// scales do not move the drop slots. Bounds still describe the last frame.
		px, _, _ := row.PointerPosition()
		center := btn.LayoutBounds().X - row.LayoutBounds().X + swatchSize/2
		delta := px - center
		if rtl {
			delta = -delta
		}
		if index := captured.index(d.order); index >= 0 {
			dst := max(0, min(len(d.order)-1, index+swatchShift(delta)))
			target := swatchKeyAt(d.order, dst)
			if target != d.source && target != d.lastTarget {
				action = swatchAction{kind: swatchDrop, source: d.source, target: target}
			}
			d.lastTarget = target
		}
	}
	if !slices.Equal(d.order, swatches) {
		d.order = append(d.order[:0], swatches...)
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
