package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"testing"
)

func TestG02SidechatDemo(t *testing.T) {
	for _, w := range []int{1280, 390} {
		for _, dark := range []bool{false, true} {
			d := newSidechatDemo()
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(mila.Theme(dark))
				ui.Column(c).Fill().Padding(mila.SpaceControl).Gap(mila.SpaceControl).Children(func() { d.View(c) })
			}, w, 844)
			d.States[0].Draft.Body = "甲稿"
			tt.Frame()
			if e := tt.Click("发送侧聊"); e != nil {
				t.Fatal(e)
			}
			if d.Sent.Body != "甲稿" {
				t.Fatal("snapshot")
			}
			tt.Click("普通 / Kimi")
			if d.Current != 1 {
				t.Fatal("variant")
			}
			tt.Click("合成：明确失败回填")
			if d.States[0].Draft.Body != "甲稿" || d.States[1].Draft.Body != "" {
				t.Fatal("original reply")
			}
		}
	}
}

func TestG02SidechatInGalleryHasReachableActions(t *testing.T) {
	s := New()
	s.Page = 48
	tt := ui.NewTester(s.View, 390, 844)
	r, ok := tt.Find("发送侧聊")
	if !ok || r.Y < 0 || r.Y+r.H > 824 {
		t.Fatalf("sidechat actions outside gallery: %+v", r)
	}
	if err := tt.Click("侧聊输入"); err != nil {
		t.Fatal(err)
	}
	tt.Type("独立新消息")
	if err := tt.Click("发送侧聊"); err != nil {
		t.Fatal(err)
	}
	if s.Sidechat.Sent.Body != "独立新消息" {
		t.Fatal("wrong sidechat payload")
	}
}
