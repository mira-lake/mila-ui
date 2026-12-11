package table_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/table"
)

func BenchmarkTableUnadoptedScroll(b *testing.B) {
	type benchRow struct {
		id, name, status, metric string
	}
	const rowCount = 1000
	rows := make([]benchRow, rowCount)
	for i := range rows {
		rows[i] = benchRow{
			id:     fmt.Sprintf("row-%04d", i),
			name:   fmt.Sprintf("Service %04d", i),
			status: "Healthy",
			metric: fmt.Sprintf("%d ms", 12+i%80),
		}
	}
	columns := []ui.TableColumn{
		{ID: "name", Title: "Name", Width: 200},
		{ID: "status", Title: "Status", Width: 110},
		{ID: "metric", Title: "Latency", Width: 110},
	}
	tt := ui.NewTester(func() {
		table.Table(rows, func(r benchRow) string { return r.id }, columns, func(r benchRow, col int) {
			switch col {
			case 0:
				ui.Text(r.name)
			case 1:
				ui.Text(r.status)
			default:
				ui.Text(r.metric)
			}
		}, table.Options{Label: "Services", ReduceMotion: true}).
			RowLabel(func(r benchRow) string { return r.name }).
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
		Page:       3,
		PageSize:   25,
		Loaded:     25,
		Total:      200,
		HasMore:    true,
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
		Page:         5,
		PageCount:    20,
		ReduceMotion: true,
		OnPageChange: func(int) {},
	}
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			table.PageNav(opts)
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
