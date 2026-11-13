package table_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
	"strings"
	"testing"
)

func TestPaginationIntentsAndAvailability(t *testing.T) {
	next, previous := 0, 0
	o := table.PageOptions{Page: 1, PageSize: 5, Loaded: 5, Total: -1, HasMore: true, Next: func() { next++ }, Previous: func() { previous++ }}
	status := table.CollectionStatus{Count: 5, Error: "offline"}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Children(func() { table.Pagination(c, o); table.CollectionNotice(c, status); ui.Text(c, "retained row") })
	}, 390, 844)
	_ = tt.Click("上一页")
	if previous != 0 {
		t.Fatal("previous on first page")
	}
	if err := tt.Click("下一页"); err != nil {
		t.Fatal(err)
	}
	if next != 1 {
		t.Fatal("no next intent")
	}
	found := false
	for _, x := range tt.Texts() {
		if strings.Contains(x, "已载入 5 · 总量未知") {
			found = true
		}
	}
	if !found {
		t.Fatal("positive unknown rendered as zero")
	}
	o.Busy = true
	tt.Frame()
	_ = tt.Click("下一页")
	if next != 1 {
		t.Fatal("busy executed")
	}
	o.Busy = false
	o.More = true
	tt.Frame()
	if err := tt.Click("加载更多"); err != nil {
		t.Fatal(err)
	}
	o.HasMore = false
	tt.Frame()
	_ = tt.Click("加载更多")
	if next != 2 {
		t.Fatal("exhausted executed")
	}
	for _, s := range []table.CollectionStatus{{Unknown: true}, {Loading: true}, {Count: 0}} {
		status = s
		tt.Frame()
		if _, ok := tt.Find("retained row"); !ok {
			t.Fatal("notice hid retained content")
		}
	}
}
