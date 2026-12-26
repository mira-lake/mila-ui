package motion

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

var rowSettleTime = SpringRow.Spring.SettleTime()

var instantRowMoveAnimation = ui.Animation{
	Duration: time.Nanosecond,
	Ease:     func(float32) float32 { return 1 },
}

// RowMoveAnimation returns the shared finite spring used for retained row
// position transitions in native List, Table, and Tree elements.
func RowMoveAnimation() ui.Animation {
	return SpringRow
}

// ApplyRowMotion configures native row move transitions on list and reactively
// follows local, window-policy, and system ReduceMotion changes without
// remounting list or disturbing scroll offset or focus, returning list for
// chaining. Scrolling and newly materialized virtual rows remain immediate.
// Apply to a fresh list before configuring any other move animation. An
// already running glide jumps to its target on the next animation tick.
// Native tracks may keep ticking until their configured duration expires.
// A reorder during a glide restarts the curve from the current position
// without carrying over the previous velocity.
// Passing a nil list is a safe no-op.
func ApplyRowMotion[T any, K comparable, V ui.BoolValue](list *ui.ListElement[T, K], reduce V) *ui.ListElement[T, K] {
	if list == nil {
		return nil
	}
	reduced := reducedReader(readers.Bool(reduce))
	if reduced != &alwaysReduced {
		watchRowMotion(reduced, list.Valid, func(a ui.Animation) { list.MoveAnimation(a) })
	}
	return list
}

func watchRowMotion(reduced ui.Reader[bool], valid func() bool, move func(ui.Animation)) {
	var cancel func()
	ui.Watch(reduced.Get, func(off, _ bool) {
		if !valid() {
			return
		}
		if !off {
			// The native list copies each animation onto the moving rows.
			// Give each enabled period its own cancellation latch so a quick
			// re-enable cannot revive a previous glide.
			spring := SpringRow.Spring
			// Rows moving together sample the same position and the two
			// adjacent points used for velocity. Share those exact samples.
			var samples [3]struct{ at, value float32 }
			next := 0
			stopped := false
			cancel = func() { stopped = true }
			move(ui.Animation{Duration: rowSettleTime, Ease: func(p float32) float32 {
				if stopped {
					return 1
				}
				for _, sample := range samples {
					if sample.at == p {
						return sample.value
					}
				}
				v := float32(spring.Progress(time.Duration(float64(p) * float64(rowSettleTime))))
				samples[next].at, samples[next].value = p, v
				next = (next + 1) % len(samples)
				return v
			}})
			return
		}
		if cancel != nil {
			cancel()
			cancel = nil
			move(instantRowMoveAnimation)
		}
	})
}

// ApplyTableRowMotion configures native row move transitions on table.Rows and
// reactively follows local, window-policy, and system ReduceMotion changes
// without remounting table or disturbing scroll offset or focus, returning
// table for chaining. Passing a nil table is a safe no-op.
func ApplyTableRowMotion[T any, K comparable, V ui.BoolValue](table *ui.TableElement[T, K], reduce V) *ui.TableElement[T, K] {
	if table == nil {
		return nil
	}
	ApplyRowMotion(table.Rows, reduce)
	return table
}

// ApplyListSelectionColors configures native selected-row background and text
// colors on list, returning list for chaining. A zero-alpha color restores the
// corresponding native default. Passing a nil list is a safe no-op.
func ApplyListSelectionColors[T any, K comparable](list *ui.ListElement[T, K], fill, ink s.Color) *ui.ListElement[T, K] {
	if list == nil {
		return nil
	}
	if fill.A == 0 {
		fill = s.Color{}
	}
	if ink.A == 0 {
		ink = s.Color{}
	}
	return list.SelectionColor(fill).SelectionTextColor(ink)
}

// ApplyTableRowSurface configures the unselected row background fill on
// table.Rows while keeping native selected-row highlighting above it, returning
// table for chaining. Both static and reactive ColorValue inputs are supported
// regardless of call order relative to ApplyListSelectionColors. Passing a nil
// table is a safe no-op.
func ApplyTableRowSurface[T any, K comparable, C s.ColorValue](table *ui.TableElement[T, K], surface C) *ui.TableElement[T, K] {
	if table == nil || table.Rows == nil {
		return table
	}
	table.Rows.Style(s.Background(surface))
	return table
}

// TableCellSurface mounts a full-bleed, input-inert underlay inside the current
// table cell, filling it edge-to-edge with sortedFill whenever sorted is true
// and selected is false. Call it before cell content so content paints over the
// column tint while selected rows keep their selection fill unobstructed.
func TableCellSurface[S, R ui.BoolValue, C s.ColorValue](sorted S, selected R, sortedFill C) ui.Element {
	sortedRead, sortedDyn, _ := readers.Bool(sorted)
	selectedRead, selectedDyn, _ := readers.Bool(selected)
	fillRead, fillDyn, _ := colorSource(sortedFill)
	return tableCellSurface(sortedRead, selectedRead, fillRead, sortedDyn || selectedDyn || fillDyn)
}

func tableCellSurface(readSorted, readSelected func() bool, readFill func() s.Color, dynamic bool) ui.Element {
	attrs := []s.Attr{
		s.Position(s.Absolute),
		s.Top(0), s.Bottom(0), s.Left(0), s.Right(0),
	}
	if !dynamic {
		if initFill := readFill(); readSorted() && !readSelected() && initFill.IsSet() {
			attrs = append(attrs, s.Background(initFill))
		}
	} else {
		attrs = append(attrs, s.Background(func() s.Color {
			if readSorted() && !readSelected() {
				if c := readFill(); c.IsSet() {
					return c
				}
			}
			return s.Transparent
		}))
	}
	return ui.Box().Style(attrs...).PassThrough(true).IgnoreInput(true).AccessHidden(true)
}

// RowSelectionBorderStyle returns a style attribute drawing an inset border
// outline while selected is true. A zero-alpha color or non-positive or
// non-finite width returns an empty attribute.
func RowSelectionBorderStyle[V ui.BoolValue](selected V, border s.Color, width float32) s.Attr {
	stroke := paintutil.InsideStrokeStyle(width, border)
	if stroke == (s.Attr{}) {
		return s.Attr{}
	}
	readSel, dynamic, initSel := readers.Bool(selected)
	return selectionBorder(stroke, readSel, dynamic, initSel)
}

func selectionBorder(stroke s.Attr, readSel func() bool, dynamic, initSel bool) s.Attr {
	if !dynamic {
		if initSel {
			return stroke
		}
		return s.Attr{}
	}
	return s.Dynamic(func() s.Attr {
		if readSel() {
			return stroke
		}
		return s.Attr{}
	})
}
