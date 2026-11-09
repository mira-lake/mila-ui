package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestIntegratedFileRuntimeViewports(t *testing.T) {
	if PageCount() < 62 {
		t.Fatal("missing accepted entries")
	}
	for _, width := range []int{1280, 1024, 390} {
		for page := 58; page <= 61; page++ {
			t.Run(fmt.Sprintf("%d-%v", page, width), func(t *testing.T) {
				s := New()
				s.Page = page
				tt := ui.NewTester(s.View, width, 844)
				tt.Frame()
				titles := []string{"任务", "运行总览", "异常收件箱", "后台操作与本窗反馈"}
				r, ok := tt.Find("查看完整标题：" + titles[page-58])
				if !ok || r.Y < 0 || r.Y+r.H > 844 || r.W < 1 {
					t.Fatalf("panel header unbounded: %v %v", ok, r)
				}
				if page == 58 && width == 1024 {
					s.TaskPanel.Panel.Detail = true
					s.TaskPanel.Panel.Selected = s.TaskPanel.Tasks.Rows[0][0].Inputs[0].Ref
					tt.Frame()
					if _, ok := tt.Find("返回任务列表"); !ok {
						t.Fatal("detail unavailable")
					}
				}
			})
		}
	}
}
