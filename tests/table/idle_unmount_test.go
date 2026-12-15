package table_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/table"
)

func TestTableAndPaginationZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	type item struct {
		ID   string
		Name string
		Role string
	}
	mounted := ui.NewSignal(true)
	rows := ui.NewSignalFunc([]item{
		{ID: "r1", Name: "Atlas", Role: "Primary"},
		{ID: "r2", Name: "Beacon", Role: "Replica"},
		{ID: "r3", Name: "Canyon", Role: "Archive"},
	}, nil)
	page := ui.NewSignal(2)
	pageCount := ui.NewSignal(6)
	cols := []ui.TableColumn{
		{ID: "name", Title: "Name", Width: 200, Sortable: true},
		{ID: "role", Title: "Role", Width: 160},
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(12), s.Padding(12)).Children(func() {
			ui.Show(mounted, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
					table.Table(rows, func(r item) string { return r.ID }, cols, func(r item, col int) {
						if col == 0 {
							ui.Text(r.Name)
						} else {
							ui.Text(r.Role)
						}
					}, table.Options{
						Label:        prop.Str("Services"),
						EmptyMessage: prop.Str("No services"),
					}).Style(s.Height(200)).Key("table-idle")

					table.PageNav(page.Get, pageCount.Get, table.PageNavOptions{
						Label:        prop.Str("Pages"),
						OnPageChange: page.Set,
					}).Key("pagenav-idle")

					table.Pagination(table.PageOptions{
						Page:       page.Get,
						PageSize:   func() int { return 3 },
						Loaded:     func() int { return 3 },
						Total:      func() int { return 18 },
						HasMore:    prop.True,
						OnPrevious: func() {},
						OnNext:     func() {},
					}).Key("pagination-idle")
				})
			})
		})
	}, testkit.WithSize(640, 480))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Trigger PageNav spring window shift and verify it settles back to zero idle repaints.
	page.Set(5)
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}
