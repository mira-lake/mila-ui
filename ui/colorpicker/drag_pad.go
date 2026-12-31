package colorpicker

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

type dragPad struct {
	scaleAnim *ui.Animated
	cancel    func()
}

func finiteRect32(r ui.Rect) bool {
	return !math.IsNaN(float64(r.X)) && !math.IsInf(float64(r.X), 0) &&
		!math.IsNaN(float64(r.Y)) && !math.IsInf(float64(r.Y), 0) &&
		!math.IsNaN(float64(r.W)) && !math.IsInf(float64(r.W), 0) &&
		!math.IsNaN(float64(r.H)) && !math.IsInf(float64(r.H), 0)
}

func bindDragPad(
	c *ui.Context,
	el ui.Element,
	readDisabled func() bool,
	editableFn func() bool,
	reduced ui.Reader[bool],
	canEdit func() bool,
	onReset func(),
	thumbCenter func(ui.Rect) ui.Point,
	onPoint func(local ui.Point, bounds ui.Rect),
) dragPad {
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	el.DimDisabled(ui.Untrack(readDisabled))
	ui.Watch(readDisabled, func(d, _ bool) {
		if el.Valid() {
			el.DimDisabled(d)
		}
	})

	inView := el.InView(ui.InViewOptions{})
	draggingSig := ui.NewSignal(false).OwnedWrite()
	scaleAnim := ui.NewAnimated(1, thumbScaleAnimSpec)

	readers.WatchFunc(func() [2]bool {
		canAnim := !reduced.Get() && !winHidden.Get() && winActive.Get() && inView.Get() && !readDisabled()
		return [2]bool{draggingSig.Get(), canAnim}
	}, func(next, _ [2]bool) {
		target := float32(1)
		if next[0] {
			target = 1.12
		}
		if !next[1] {
			paintutil.Snap(scaleAnim, target)
			return
		}
		scaleAnim.Set(target)
	}, func(a, b [2]bool) bool { return a == b })

	dragActive := false
	cancelDrag := func() {
		if !dragActive {
			return
		}
		dragActive = false
		if onReset != nil {
			onReset()
		}
		draggingSig.Set(false)
	}

	var offset, last ui.Point
	applyEvent := func(ev ui.PointerEvent) {
		if ev.Window == last {
			return
		}
		last = ev.Window
		if !canEdit() {
			cancelDrag()
			return
		}
		pt, ok := paintutil.PointerLocal(el, ev)
		if !ok {
			return
		}
		b := el.LayoutBounds()
		if !finiteRect32(b) {
			return
		}
		onPoint(ui.Point{X: pt.X - offset.X, Y: pt.Y - offset.Y}, b)
	}

	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				cancelDrag()
				return
			}
			if !ui.Untrack(editableFn) || !canEdit() {
				cancelDrag()
				return
			}
			pt, ok := paintutil.PointerLocal(el, ev)
			if !ok {
				cancelDrag()
				return
			}
			b := el.LayoutBounds()
			if !finiteRect32(b) {
				cancelDrag()
				return
			}
			dragActive = true
			if onReset != nil {
				onReset()
			}
			draggingSig.Set(true)
			if !ui.Untrack(el.Focused) {
				el.Focus(ui.FocusOptions{PreventScroll: true})
			}
			last = ev.Window
			center := thumbCenter(b)
			offset = ui.Point{X: pt.X - center.X, Y: pt.Y - center.Y}
			if offset.X*offset.X+offset.Y*offset.Y <= railThumbRadius*railThumbRadius {
				return
			}
			offset = ui.Point{}
			onPoint(pt, b)
		case ui.PointerMove:
			if !dragActive {
				return
			}
			applyEvent(ev)
		case ui.PointerRelease:
			if ev.Button != 0 {
				cancelDrag()
				return
			}
			if dragActive {
				applyEvent(ev)
			}
			cancelDrag()
		case ui.PointerCancel:
			cancelDrag()
		}
	})
	el.OnPressOutside(cancelDrag)
	el.OnFocus(func(focused bool) {
		if !focused {
			cancelDrag()
		}
	})
	ui.OnCleanup(func() {
		cancelDrag()
		el = ui.Element{}
	})

	return dragPad{
		scaleAnim: scaleAnim,
		cancel:    cancelDrag,
	}
}
