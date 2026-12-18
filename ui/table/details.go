package table

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// DetailOptions pairs ordinary Table options with inline, full-width panels.
// Expanded is a host-owned set of stable row keys. Use an accessible button
// in a cell to toggle membership and bind its Expanded state to the same set.
type DetailOptions[T any] struct {
	// Table configures the native header, sorting and layout.
	Table Options
	// Expanded identifies the records whose detail panels are open.
	Expanded *ui.Set[string]
	// Detail renders one visible panel. Nil leaves every row collapsed.
	Detail func(T)
}

type detailRow[T any] struct {
	item  T
	key   string
	panel bool
}

// DetailTable interleaves expanded panels with the host's ordered data. Each
// panel follows its parent through sorting and filtering, spans the columns,
// measures its own height and scrolls away with the row. Missing keys stay in
// Expanded until the host removes them. Supply a bounded height or grow,
// or use Table.FitContent for a short table within a scrolling page.
func DetailTable[T any, V ui.ListValue[T]](items V, key func(T) string, columns []ui.TableColumn, cell func(T, int), o DetailOptions[T]) ui.Element {
	if o.Expanded == nil || o.Detail == nil {
		return Table(items, key, columns, cell, o.Table).Element
	}
	return mountDetails(readers.ListOf[T](items).Getter(), key, columns, cell, o)
}

func mountDetails[T any](read func() []T, key func(T) string, columns []ui.TableColumn, cell func(T, int), o DetailOptions[T]) ui.Element {
	rows := detailRows(read, key, o.Expanded)
	source, live, initial := readers.InitialList[detailRow[T]](rows)
	spans := func(r detailRow[T]) bool { return r.panel }
	var viewport ui.Reader[ui.Size]
	render := func(r detailRow[T], col int) {
		if !r.panel {
			if cell != nil {
				cell(r.item, col)
			}
			return
		}
		ui.Column().Style(s.Width(func() float32 {
			// The native spanning strip has ten DIP of padding at each edge.
			return max(0, viewport.Get().Width-20)
		}), s.MinWidth(0), s.FontWeight(400), s.NoWrap(false)).Children(func() { o.Detail(r.item) })
	}
	t := buildTable(source, live, initial, func(r detailRow[T]) string { return r.key }, columns, render, o.Table, spans)
	// Table.Header chooses the spanning renderer. Its backing list separately
	// determines which rows stick. Details scroll away with their parents.
	viewport = t.Rows.Size()
	t.RowHeight(0).KeepOffset(true).Header(spans)
	t.Rows.Header(func(detailRow[T]) bool { return false })
	return t.Element
}

// Preserve value equality for the native virtual list. A fresh pointer per
// panel would remount unchanged editors on every sort or sibling expansion.
func detailRows[T any](read func() []T, key func(T) string, expanded *ui.Set[string]) func() []detailRow[T] {
	var flat []detailRow[T]
	parents := readers.MemoFunc(func() []detailRow[T] {
		flat = nil // release any records belonging to the previous source
		items := read()
		out := make([]detailRow[T], len(items))
		for i, item := range items {
			out[i] = detailRow[T]{item: item, key: "r" + key(item)}
		}
		return out
	}, nil)
	return func() []detailRow[T] {
		data := parents.Get()
		// Len follows the whole set, including same-size replacements.
		// PeekHas avoids creating a subscription for every record.
		open := min(len(data), expanded.Len())
		if open == 0 {
			return data
		}
		// The native list accepts in-place updates and retains each mounted
		// row by value. Reuse storage while the source is unchanged.
		flat = slices.Grow(flat[:0], len(data)+open)
		for _, row := range data {
			flat = append(flat, row)
			id := row.key[1:] // strip the row namespace
			if expanded.PeekHas(id) {
				flat = append(flat, detailRow[T]{item: row.item, key: "d" + id, panel: true})
			}
		}
		return flat
	}
}
