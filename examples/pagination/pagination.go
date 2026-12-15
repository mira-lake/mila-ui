// Package paginationexamples contains canonical, compilable Mila UI pagination usage examples.
package paginationexamples

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/table"
)

// PagesModel holds host-owned state for Pagination01.
type PagesModel struct {
	Page *ui.Signal[int]
}

// LoadMoreModel holds host-owned state for Pagination02.
type LoadMoreModel struct {
	Page   *ui.Signal[int]
	Loaded *ui.Signal[int]
	Busy   *ui.Signal[bool]
}

// Pagination01 demonstrates bounded 1-based page number navigation.
//
//mila:example Pagination-01
func Pagination01(model *PagesModel) {
	// Initialize model.Page with ui.NewSignal(2) on the owning model.
	table.PageNav(model.Page.Get, 6, table.PageNavOptions{
		OnPageChange: func(next int) {
			model.Page.Set(next)
		},
	})
}

// Pagination02 demonstrates collection status and append/load-more pagination for an unknown total.
//
//mila:example Pagination-02
func Pagination02(model *LoadMoreModel) {
	// Initialize model.Page=1, model.Loaded=10, and model.Busy=false on the owning model.
	const pageSize, available = 10, 30
	const appendMode = true

	table.Pagination(table.PageOptions{
		Page:     model.Page.Get,
		PageSize: func() int { return pageSize },
		Loaded:   model.Loaded.Get,
		Total:    func() int { return -1 },
		HasMore: func() bool {
			if appendMode {
				return model.Loaded.Get() < available
			}
			return model.Page.Get()*pageSize < available
		},
		More: appendMode,
		Busy: model.Busy.Get,
		OnPrevious: func() {
			model.Page.Set(max(1, model.Page.Peek()-1))
		},
		OnNext: func() {
			if appendMode {
				count := min(available, model.Loaded.Peek()+pageSize)
				model.Loaded.Set(count)
				model.Page.Set((count + pageSize - 1) / pageSize)
			} else {
				next := model.Page.Peek() + 1
				model.Page.Set(next)
				model.Loaded.Set(max(model.Loaded.Peek(), next*pageSize))
			}
		},
	})
}
