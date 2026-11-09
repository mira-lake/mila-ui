package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"slices"
	"testing"
	"time"
)

func TestApprovalGallerySizesThemes(t *testing.T) {
	for _, dark := range []bool{true, false} {
		for _, w := range []int{1280, 390} {
			for kind := 0; kind < 3; kind++ {
				t.Run(fmt.Sprintf("%v-%d-%d", dark, w, kind), func(t *testing.T) {
					s := New()
					s.Page = slices.Index(pageNames, "命令、文件与权限审批")
					s.Dark = dark
					s.Approvals.Kind = kind
					h := 900
					if w == 390 {
						h = 844
					}
					tt := ui.NewTester(s.View, w, h)
					shot(t, tt, fmt.Sprintf("approval-%d-%v-%d", kind, dark, w))
					if s.Approvals.Sends != 0 {
						t.Fatal("render acted")
					}
					title := []string{"命令执行确认", "文件修改确认", "权限请求"}[kind]
					b, ok := tt.Find(title)
					if !ok || b.X+b.W > float32(w) {
						t.Fatal("card overflow", b)
					}
					if kind == 1 && tt.HasText("npm run check") {
						t.Fatal("file became command")
					}
					// Scroll the gallery, then explicitly expand its request disclosure.
					for i := 0; i < 8; i++ {
						b, ok := tt.Find("请求详情")
						if ok && b.Y+b.H < float32(h) {
							break
						}
						tt.Scroll(float32(w-15), float32(h-80), 0, 180)
						tt.Frame()
					}
					if err := tt.Click("请求详情"); err != nil {
						t.Fatal(err)
					}
					tt.Advance(250 * time.Millisecond)
					shot(t, tt, fmt.Sprintf("approval-detail-%d-%v-%d", kind, dark, w))
					if s.Approvals.Sends != 0 || s.Approvals.Reads != 0 {
						t.Fatal("local snapshot read caused side effect")
					}
					m := s.Approvals.model()
					m.Card.Observe(m.Card.Request().Ref, mila.ApprovalResult{Status: mila.ApprovalResolved})
					tt.Frame()
					shot(t, tt, fmt.Sprintf("approval-resolved-%d-%v-%d", kind, dark, w))
					_, once := tt.Find("允许本次")
					_, turn := tt.Find("仅本轮允许")
					if once || turn {
						t.Fatal("history editable")
					}
				})
			}
		}
	}
}
func TestApprovalGalleryOldTarget(t *testing.T) {
	s := New()
	d := &s.Approvals
	m := d.model()
	snap, _ := m.Card.Begin(d.ref(), "decision-0")
	d.Target = 1
	if d.model().Card.Accept(snap, mila.ApprovalResult{Status: mila.ApprovalResolved}) {
		t.Fatal("old target accepted")
	}
	d.Target = 0
	d.Window = 1
	if d.model().Card.Accept(snap, mila.ApprovalResult{Status: mila.ApprovalResolved}) {
		t.Fatal("old window accepted")
	}
}
