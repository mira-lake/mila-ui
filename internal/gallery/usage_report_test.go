package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"testing"
)

func TestUsageHostScopeAndLeap(t *testing.T) {
	d := NewUsageReportDemo()
	ref := d.Sources[0].Ref
	snap := usageSample(ref)
	if len(snap.Calendar) != 366 {
		t.Fatal(len(snap.Calendar))
	}
	if snap.Calendar[59].ID != "2024-02-29" {
		t.Fatal("leap day lost")
	}
	d.read(ref, "hold")
	ref.Version = "new"
	d.read(ref, "hold")
	d.reply("")
	if d.Sources[0].Loaded {
		t.Fatal("stale accepted")
	}
	d.reply("")
	if !d.Sources[0].Loaded {
		t.Fatal("new rejected")
	}
	d.detail(ref, mila.UsageDetailQuery{Day: "2024-02-29", Page: 1, PageSize: 3})
	st := d.Details[d.Current]
	if len(st.Snapshot.Rows) != 3 {
		t.Fatal("missing detail")
	}
	d.Close()
}
func TestUsageHostNativeStates(t *testing.T) {
	for _, width := range []int{1280, 390} {
		d := NewUsageReportDemo()
		tt := ui.NewTester(d.View, width, 900)
		for _, label := range []string{"失败保旧", "成功真空", "切换两源 / 两会话", "报告 / 明细", "查询明细", "切换Token排序", "下一页", "返回原层"} {
			if err := tt.Click(label); err != nil {
				t.Fatalf("%d %s: %v", width, label, err)
			}
		}
		tt.Frame()
		tt.Frame()
		d.Close()
	}
}
