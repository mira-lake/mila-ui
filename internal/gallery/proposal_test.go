package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestProposalDemoIsolation(t *testing.T) {
	d := newProposalDemo()
	tt := ui.NewTester(d.View, 1280, 900)
	if err := tt.Click("开始执行"); err != nil {
		t.Fatal(err)
	}
	if d.Sends != 1 {
		t.Fatal("not sent")
	}
	if err := tt.Click("切换甲 / 乙"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("合成回包：成功"); err != nil {
		t.Fatal(err)
	}
	if d.Rejected != 1 || d.model().Outcome != mila.ProposalIdle {
		t.Fatal("crossed target")
	}
	if err := tt.Click("切换甲 / 乙"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("合成回包：失败"); err != nil {
		t.Fatal(err)
	}
	if len(d.model().Annotations) != 1 {
		t.Fatal("lost opinion")
	}
	if err := tt.Click("旧版 / 新版"); err != nil {
		t.Fatal(err)
	}
	if len(d.model().Annotations) != 0 {
		t.Fatal("old marks moved to new body")
	}
}
func TestProposalDemoRepresentative(t *testing.T) {
	for _, dark := range []bool{true, false} {
		for _, width := range []int{1280, 390} {
			t.Run(fmt.Sprint(dark, width), func(t *testing.T) {
				d := newProposalDemo()
				height := 900
				if width == 390 {
					height = 844
				}
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(mila.Theme(dark))
					ui.Column(c).Fill().Padding(mila.SpaceControl).Children(func() { d.View(c) })
				}, width, height)
				if err := tt.Click("打开方案"); err != nil {
					t.Fatal(err)
				}
				if !tt.HasText("阅读与审阅") {
					t.Fatal("reader missing")
				}
				if dir := os.Getenv("PROPOSAL_EVIDENCE"); dir != "" {
					f, err := os.Create(filepath.Join(dir, fmt.Sprintf("tester-reader-%t-%d.png", dark, width)))
					if err != nil {
						t.Fatal(err)
					}
					defer f.Close()
					if err := png.Encode(f, tt.Image()); err != nil {
						t.Fatal(err)
					}
				}
			})
		}
	}
}

// TestProposalGalleryRouting checks the bounded reader inside the real gallery,
// including narrow navigation, rather than only the standalone demo consumer.
func TestProposalGalleryRouting(t *testing.T) {
	for _, width := range []int{1280, 390} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			s := New()
			s.Page = 44
			tt := ui.NewTester(s.View, width, 900)
			if err := tt.Click("打开方案"); err != nil {
				t.Fatal(err)
			}
			if !s.Proposal.model().Open || !tt.HasText("重复同文") {
				t.Fatal("gallery reader missing")
			}
			if err := tt.Click("查看意见"); err != nil {
				t.Fatal(err)
			}
			if !s.Proposal.model().Editing || s.Proposal.model().Open {
				t.Fatal("reader did not return to opinions")
			}
			if len(s.Scroll) != len(pageNames) {
				t.Fatal("gallery scroll state does not cover current entries")
			}
		})
	}
}
