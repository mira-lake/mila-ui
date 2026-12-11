package motion

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
)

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
// Passing a nil list is a safe no-op.
func ApplyRowMotion[T any, K comparable, V ui.BoolValue](list *ui.ListElement[T, K], reduce V) *ui.ListElement[T, K] {
	if list == nil {
		return nil
	}
	_, dynamic, initial := boolSource(reduce)
	if !dynamic && initial {
		return list
	}
	reduced := Reduced(reduce)
	installed := false
	ui.Watch(reduced.Get, func(off, _ bool) {
		if !list.Valid() {
			return
		}
		if !off {
			installed = true
			list.MoveAnimation(SpringRow)
			return
		}
		if installed {
			list.MoveAnimation(instantRowMoveAnimation)
		}
	})
	return list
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
	readSorted, sortedDyn, initSorted := boolSource(sorted)
	readSelected, selDyn, initSel := boolSource(selected)
	readFill, fillDyn, initFill := colorSource(sortedFill)

	attrs := []s.Attr{
		s.Position(s.Absolute),
		s.Top(0), s.Bottom(0), s.Left(0), s.Right(0),
	}
	if !sortedDyn && !selDyn && !fillDyn {
		if initSorted && !initSel && initFill.IsSet() {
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
	if !uimath.FinitePositive(width) {
		return s.Attr{}
	}
	stroke := paintutil.InsideStrokeStyle(width, border)
	if stroke == (s.Attr{}) {
		return s.Attr{}
	}
	readSel, dynamic, initSel := boolSource(selected)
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
