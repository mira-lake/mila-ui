package gallery

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestUsageManagedGalleryIntegration(t *testing.T) {
	for page := 71; page <= 73; page++ {
		for _, width := range []int{1280, 390} {
			s := New()
			s.Page = page
			s.Dark = false
			tt := ui.NewTester(func(c *ui.Context) {
				s.View(c)
				if c.Theme() != s.Appearance.Theme {
					t.Fatal("child replaced window appearance", page)
				}
			}, width, 844)
			label := "报告 / 明细"
			if page == 72 {
				label = "新建 Agent"
			}
			if page == 73 {
				label = "从 CLI 提取"
			}
			a, ok := tt.AccessByRole(ui.RoleButton, label)
			if !ok || a.Bounds.W <= 0 || a.Bounds.H <= 0 {
				t.Fatalf("page %d width %d has no actual content", page, width)
			}
			if page == 71 {
				mustClick(t, tt, label)
				if !s.Usage.Detail || s.Usage.Details[s.Usage.Current] == nil {
					t.Fatal("detail route not attached")
				}
				mustClick(t, tt, "查询明细")
			}
			if page == 72 {
				if s.ManagedAgents.Appearance != s.Appearance {
					t.Fatal("agent menu appearance diverged")
				}
			}
		}
	}
}

func TestManagedAgentReceiptRefreshesOriginalRowVersion(t *testing.T) {
	d := NewManagedAgentDemo()
	tt := ui.NewTester(d.View, 1280, 2200)
	mustClick(t, tt, "保存")
	mustClick(t, tt, "合成确认")
	for _, r := range d.Rows {
		if r.Ref.ID == d.Selected && r.Version != r.Operation.Version {
			t.Fatal("confirmed row still has stale write version")
		}
	}
}
