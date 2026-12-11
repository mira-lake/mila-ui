package table_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/table"
)

func BenchmarkTableUnadoptedScroll(b *testing.B) {
	const rowCount = 1000
	rows := make([]struct {
		id, name, status, metric string
	}, rowCount)
	for i := range rows {
		rows[i].id = fmt.Sprintf("row-%04d", i)
		rows[i].name = fmt.Sprintf("Service %04d", i)
		rows[i].status = "Healthy"
		rows[i].metric = fmt.Sprintf("%d ms", 12+i%80)
	}
	columns := []ui.TableColumn{
		{ID: "name", Title: "Name", Width: 200},
		{ID: "status", Title: "Status", Width: 110},
		{ID: "metric", Title: "Latency", Width: 110},
	}
	state := ui.ListState{
		Key:   func(i int) any { return rows[i].id },
		Label: func(i int) string { return rows[i].name },
	}
	tt := ui.NewTester(func(c *ui.Context) {
		table.Table(c, &state, columns, len(rows), func(row, col int) {
			switch col {
			case 0:
				ui.Text(c, rows[row].name)
			case 1:
				ui.Text(c, rows[row].status)
			default:
				ui.Text(c, rows[row].metric)
			}
		}, table.Options{Label: "Services", ReduceMotion: true}).Fill()
	}, 480, 260)

	delta := float32(360)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; b.Loop(); i++ {
		if i%64 == 32 {
			delta = -360
		} else if i%64 == 0 {
			delta = 360
		}
		tt.Scroll(200, 140, 0, delta)
	}
}

func BenchmarkPaginationRepeatedRender(b *testing.B) {
	opts := table.PageOptions{
		Page:       3,
		PageSize:   25,
		Loaded:     25,
		Total:      200,
		HasMore:    true,
		OnPrevious: func() {},
		OnNext:     func() {},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(16).Children(func() {
			table.Pagination(c.Key("pagination"), opts)
		})
	}, 640, 120)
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
		Page:         5,
		PageCount:    20,
		ReduceMotion: true,
		OnPageChange: func(int) {},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(16).Children(func() {
			table.PageNav(c.Key("pager"), opts)
		})
	}, 480, 120)
	for range 4 {
		tt.Frame()
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		tt.Frame()
	}
}
