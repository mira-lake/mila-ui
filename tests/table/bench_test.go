package table_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type tableBenchRow struct {
	id, name, status, metric string
}

func benchmarkTableRows(rowCount int) []tableBenchRow {
	rows := make([]tableBenchRow, rowCount)
	for i := range rows {
		rows[i] = tableBenchRow{
			id:     fmt.Sprintf("row-%04d", i),
			name:   fmt.Sprintf("Service %04d", i),
			status: "Healthy",
			metric: fmt.Sprintf("%d ms", 12+i%80),
		}
	}
	return rows
}

func benchmarkTableColumns() []ui.TableColumn {
	return []ui.TableColumn{
		{ID: "name", Title: "Name", Width: 200},
		{ID: "status", Title: "Status", Width: 110},
		{ID: "metric", Title: "Latency", Width: 110},
	}
}

func renderTableBenchCell(r tableBenchRow, col int) {
	switch col {
	case 0:
		ui.Text(r.name)
	case 1:
		ui.Text(r.status)
	default:
		ui.Text(r.metric)
	}
}

func tableButtonCenter(b *testing.B, tt *ui.Tester, label string) ui.Point {
	b.Helper()
	info, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok {
		b.Fatalf("button %q not found", label)
	}
	if info.Disabled {
		b.Fatalf("button %q is unexpectedly disabled", label)
	}
	return info.Bounds.Center()
}

func BenchmarkTableUnadoptedScroll(b *testing.B) {
	const rowCount = 1000
	rows := benchmarkTableRows(rowCount)
	columns := benchmarkTableColumns()
	tt := ui.NewTester(func() {
		table.Table(rows, func(r tableBenchRow) string { return r.id }, columns, renderTableBenchCell, table.Options{Label: prop.Str("Services")}).
			RowLabel(func(r tableBenchRow) string { return r.name }).
			Style(s.Size(s.Fill))
	}, 480, 260)
	defer tt.Close()

	delta := float32(360)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; b.Loop(); i++ {
		if i%64 == 32 {
			delta = -360
		} else if i%64 == 0 {
			delta = 360
		}
		tt.Scroll(pt(200, 140), 0, delta)
	}
}

func BenchmarkPaginationRepeatedRender(b *testing.B) {
	opts := table.PageOptions{
		Page:       func() int { return 3 },
		PageSize:   func() int { return 25 },
		Loaded:     func() int { return 25 },
		Total:      func() int { return 200 },
		HasMore:    prop.True,
		OnPrevious: func() {},
		OnNext:     func() {},
	}
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			table.Pagination(opts)
		})
	}, 640, 120)
	defer tt.Close()
	for range 4 {
		tt.Frame()
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		tt.Frame()
	}
}

func BenchmarkPageNavRepeatedRender(b *testing.B) {
	opts := table.PageNavOptions{
		OnPageChange: func(int) {},
	}
	reduced := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			theme.WithReducedMotion(reduced, func() {
				table.PageNav(5, 20, opts)
			})
		})
	}, 480, 120)
	defer tt.Close()
	for range 4 {
		tt.Frame()
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		tt.Frame()
	}
}

func benchmarkPageOptions(page *ui.Signal[int], pageSize, total int) table.PageOptions {
	totalPages := total / pageSize
	return table.PageOptions{
		Page:     page.Get,
		PageSize: func() int { return pageSize },
		Loaded:   func() int { return pageSize },
		Total:    func() int { return total },
		HasMore:  func() bool { return page.Get() < totalPages },
		OnPrevious: func() {
			if p := page.Peek(); p > 1 {
				page.Set(p - 1)
			}
		},
		OnNext: func() {
			if p := page.Peek(); p < totalPages {
				page.Set(p + 1)
			}
		},
	}
}

func runPageTurnBench(b *testing.B, tt *ui.Tester, page *ui.Signal[int], basePage int, check func(stepped bool) bool) {
	b.Helper()
	tt.SetLocale("en")
	tt.Frame()

	prevPt := tableButtonCenter(b, tt, "Previous page")
	nextPt := tableButtonCenter(b, tt, "Next page")

	verify := func(stepped bool) {
		b.Helper()
		want := basePage
		if stepped {
			want++
		}
		if page.Peek() != want || !check(stepped) {
			b.Fatalf("page=%d (want %d), stepped=%t check failed (texts=%v)", page.Peek(), want, stepped, tt.Texts())
		}
	}

	verify(false)
	tt.ClickAt(nextPt)
	verify(true)
	tt.ClickAt(prevPt)
	verify(false)

	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		if i&1 == 0 {
			tt.ClickAt(nextPt)
		} else {
			tt.ClickAt(prevPt)
		}
	}
	verify(b.N&1 == 1)
}

// BenchmarkPaginationPageTurn times alternating Next/Previous clicks within
// valid page bounds for Pagination, PageNav, and a paginated 1000-row Table.
func BenchmarkPaginationPageTurn(b *testing.B) {
	b.Run("Pagination", func(b *testing.B) {
		page := ui.NewSignal(3)
		opts := benchmarkPageOptions(page, 25, 200)
		tt := ui.NewTester(func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
				table.Pagination(opts)
			})
		}, 640, 120)
		defer tt.Close()

		runPageTurnBench(b, tt, page, 3, func(stepped bool) bool {
			if stepped {
				return tt.HasText("Page 4 · 25 per page · 25 loaded · 200 total")
			}
			return tt.HasText("Page 3 · 25 per page · 25 loaded · 200 total")
		})
	})

	b.Run("PageNav", func(b *testing.B) {
		const totalPages = 20
		page := ui.NewSignal(5)
		reduced := ui.NewSignal(true)
		tt := ui.NewTester(func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
				theme.WithReducedMotion(reduced, func() {
					table.PageNav(page.Get, totalPages, table.PageNavOptions{
						OnPageChange: func(next int) {
							if next >= 1 && next <= totalPages {
								page.Set(next)
							}
						},
					})
				})
			})
		}, 480, 120)
		defer tt.Close()

		// Pages 5 <-> 6 shift the 5-page window between 3..7 and 4..8.
		runPageTurnBench(b, tt, page, 5, func(stepped bool) bool {
			return tt.HasExactText("3") == !stepped && tt.HasExactText("8") == stepped
		})
	})

	b.Run("TableWithPagination", func(b *testing.B) {
		const (
			rowCount   = 1000
			pageSize   = 25
			totalPages = rowCount / pageSize
		)
		allRows := benchmarkTableRows(rowCount)
		columns := benchmarkTableColumns()
		page := ui.NewSignal(3)
		pageRows := func() []tableBenchRow {
			p := min(max(page.Get(), 1), totalPages)
			start := (p - 1) * pageSize
			return allRows[start : start+pageSize]
		}
		pageOpts := benchmarkPageOptions(page, pageSize, rowCount)
		tt := ui.NewTester(func() {
			ui.Column().Style(s.Size(s.Fill), s.Gap(8)).Children(func() {
				table.Table(pageRows, func(r tableBenchRow) string { return r.id }, columns, renderTableBenchCell, table.Options{Label: prop.Str("Services")}).
					RowLabel(func(r tableBenchRow) string { return r.name }).
					Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
				table.Pagination(pageOpts)
			})
		}, 640, 340)
		defer tt.Close()

		// Pages 3 <-> 4 (of 40) switch visible rows between Service 0050.. and Service 0075..
		runPageTurnBench(b, tt, page, 3, func(stepped bool) bool {
			return tt.HasText("Service 0050") == !stepped && tt.HasText("Service 0075") == stepped
		})
	})
}

func TestTableLayoutNotifyRefreshZeroAllocs(t *testing.T) {
	rows := benchmarkTableRows(50)
	columns := benchmarkTableColumns()
	layout := ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal)
	h := testkit.New(t, func() {
		table.Table(rows, func(r tableBenchRow) string { return r.id }, columns, renderTableBenchCell, table.Options{
			Label:  prop.Str("Services"),
			Layout: layout,
		}).
			RowLabel(func(r tableBenchRow) string { return r.name }).
			Style(s.Size(s.Fill))
	}, testkit.WithSize(480, 260))
	for range 3 {
		h.Frame()
	}
	beforeBindings := h.Stats().Bindings
	const runs = 50
	allocs := testing.AllocsPerRun(runs, func() {
		layout.Notify()
		h.Frame()
	})
	if got := h.Stats().Bindings - beforeBindings; got < runs+1 {
		t.Fatalf("layout.Notify() triggered %d reactive bindings, want >= %d", got, runs+1)
	}
	if allocs != 0 {
		t.Fatalf("table layout notification refresh allocated %.1f times per frame, want 0", allocs)
	}
}

func BenchmarkPageNavBeltMotionFrame(b *testing.B) {
	page := ui.NewSignal(5)
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			table.PageNav(page.Get, 20, table.PageNavOptions{
				OnPageChange: func(int) {},
			})
		})
	}, 480, 120)
	defer tt.Close()
	tt.Frame()

	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		if i%2 == 0 {
			page.Set(7)
		} else {
			page.Set(5)
		}
		tt.Frame()
	}
}

func BenchmarkValueBarBatchScaleUpdate(b *testing.B) {
	const rowsN = 64
	rows := make([]int, rowsN)
	for i := range rows {
		rows[i] = i
	}
	scale := ui.NewSignal(100.0)
	cols := []ui.TableColumn{{ID: "val", Title: "Value", Width: 180}}
	tt := ui.NewTester(func() {
		table.Table(rows, func(r int) string { return fmt.Sprintf("r%d", r) }, cols, func(r, _ int) {
			table.ValueBarCell(float64(r+1), table.ValueBarOptions{
				Scale:   scale.Get,
				Unknown: prop.True,
			})
		}, table.Options{SkipEntrance: true}).Style(s.Height(2000))
	}, 260, 2000)
	defer tt.Close()
	tt.Frame()

	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		if i%2 == 0 {
			scale.Set(200)
		} else {
			scale.Set(100)
		}
		tt.Frame()
	}
}
