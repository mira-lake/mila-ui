package mila

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestG02RecapOriginalAdoption(t *testing.T) {
	ref := RecapRef{Session: "a", Round: "2", Event: "r1", Window: "w", Source: "s", Version: "1"}
	s := NewRecapState(ref)
	body := "已有正文"
	attachments := []string{"甲", "乙"}
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			RecapCard(c, s, RecapSnapshot{Ref: ref, Status: "完成", Body: "原文", Suggestion: "原建议\n保换行"}, func(i RecapAdoption) {
				if i.Ref != ref {
					t.Fatal("identity")
				}
				body = i.Body
				calls++
			})
		})
	}, 390, 844)
	if calls != 0 {
		t.Fatal("render adopted")
	}
	if err := tt.Click("↓ 放入输入框"); err != nil {
		t.Fatal(err)
	}
	if body != "原建议\n保换行" || len(attachments) != 2 || calls != 1 {
		t.Fatal("adoption changed wrong fields")
	}
	ref.Window = "new-window"
	tt.Frame()
	if _, ok := tt.Find("↓ 放入输入框"); ok {
		t.Fatal("stale ref rendered")
	}
}
func TestG02RecapUnsettledBlocksGeneration(t *testing.T) {
	n := 0
	tt := ui.NewTester(func(c *ui.Context) { RecapGenerate(c, true, func() { n++ }) }, 390, 844)
	tt.Click("生成新回顾")
	if n != 0 {
		t.Fatal("duplicate")
	}
}
