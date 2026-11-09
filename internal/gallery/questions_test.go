package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"slices"
	"testing"
)

func questionGallery(t *testing.T, width, height int, dark bool) (*State, *ui.Tester) {
	t.Helper()
	s := New()
	s.Page = slices.Index(pageNames, "问题待答卡")
	if s.Page < 0 {
		t.Fatal("missing page")
	}
	s.Dark = dark
	return s, ui.NewTester(s.View, width, height)
}
func questionClick(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err == nil {
		return
	}
	tt.Scroll(300, 400, 0, -4000)
	for i := 0; i < 25; i++ {
		if err := tt.Click(label); err == nil {
			return
		}
		tt.Scroll(300, 400, 0, 150)
	}
	t.Fatalf("cannot click %s: %v", label, tt.Click(label))
}
func TestQuestionDemoIsolation(t *testing.T) {
	s, tt := questionGallery(t, 1280, 900, true)
	d := &s.Questions
	questionClick(t, tt, "运行统计放在哪里更合适？ · 自填")
	tt.Type("问题A窗口0稿")
	questionClick(t, tt, "折叠 / 展开")
	questionClick(t, tt, "折叠 / 展开")
	if d.model().Draft.Values["position"].Text != "问题A窗口0稿" {
		t.Fatal("collapse lost draft")
	}
	questionClick(t, tt, "稍后发送")
	if d.Laters != 1 || d.Answers != 0 || d.Sent.Intent != mila.QuestionLater {
		t.Fatal("later is answer")
	}
	questionClick(t, tt, "回包：失败")
	if d.model().Draft.Values["position"].Text != "问题A窗口0稿" {
		t.Fatal("failure cleared")
	}
	questionClick(t, tt, "重试原回答")
	if d.Laters != 2 {
		t.Fatal("retry did not use later")
	}
	questionClick(t, tt, "切同名问题")
	questionClick(t, tt, "旧问题 / 窗口回包")
	if d.Rejected != 1 || d.model().State.Result.Status != mila.QuestionWaiting || d.model().Draft.Values["position"].Text != "" {
		t.Fatal("cross target")
	}
	questionClick(t, tt, "切同名问题")
	questionClick(t, tt, "切窗口")
	questionClick(t, tt, "旧问题 / 窗口回包")
	if d.Rejected != 2 || d.model().Draft.Values["position"].Text != "" {
		t.Fatal("cross window")
	}
	questionClick(t, tt, "切窗口")
	questionClick(t, tt, "回包：未知")
	questionClick(t, tt, "核原请求")
	if d.Checks != 1 || d.Laters != 2 {
		t.Fatal("unknown resent")
	}
	questionClick(t, tt, "回包：完成")
	if d.model().State.Result.Answers["position"].Text != "问题A窗口0稿" {
		t.Fatal("historical answer missing")
	}
}
func TestQuestionRepresentativeLayouts(t *testing.T) {
	for _, dark := range []bool{true, false} {
		for _, width := range []int{1280, 390} {
			t.Run(fmt.Sprint(dark, width), func(t *testing.T) {
				height := 900
				if width == 390 {
					height = 844
				}
				s, tt := questionGallery(t, width, height, dark)
				questionClick(t, tt, "运行统计放在哪里更合适？ · 自填")
				tt.Type("保留独立的中文自填答案与 English context")
				s.Questions.model().Draft.Values["keep"].Selected = []string{"card", "speed"}
				tt.Frame()
				shot(t, tt, fmt.Sprintf("question-filled-%v-%d", dark, width))
				questionClick(t, tt, "回答")
				questionClick(t, tt, "回包：未知")
				shot(t, tt, fmt.Sprintf("question-unknown-%v-%d", dark, width))
				questionClick(t, tt, "回包：完成")
				shot(t, tt, fmt.Sprintf("question-history-%v-%d", dark, width))
				if s.Questions.Answers != 1 {
					t.Fatal("answer missing")
				}
			})
		}
	}
}
