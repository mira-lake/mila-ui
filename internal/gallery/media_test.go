package gallery

import (
	"github.com/egoist/mygo/ui"
	"slices"
	"testing"
)

func TestMediaManualReplyAndOriginalModels(t *testing.T) {
	s := New()
	mediaPage := slices.Index(pageNames, "附件与图片预览")
	archivePage := slices.Index(pageNames, "归档、导出与分项结果")
	if mediaPage < 0 || archivePage < 0 {
		t.Fatal("original directory removed")
	}
	s.Page = mediaPage
	d := s.ensureMedia()
	first := d.Items[0].Picture
	if first == d.Items[1].Picture || first != d.Items[2].Picture {
		t.Fatal("fixture does not distinguish shared reference and other object")
	}
	d.item(4).Preview(d.item(4).Ref)
	tt := ui.NewTester(s.View, 390, 844)
	if err := tt.Click("手动回包：失败"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("读取失败 · 合成读取失败，未当空文件") || d.Items[0].Picture != first {
		t.Fatal("failure lost status or other success")
	}
	pending := d.Pending
	if err := tt.Click("手动回包：图片"); err != nil {
		t.Fatal(err)
	}
	if d.Items[4].Picture == nil {
		t.Fatal("success did not render actual bitmap")
	}
	if err := tt.Click("下载原对象"); err != nil {
		t.Fatal(err)
	}
	if d.Downloads != 1 || d.Last != "4" || d.Previews != 1 {
		t.Fatal("manual reply dropped original callbacks")
	}
	if err := tt.Click("失效原目标／窗口"); err != nil {
		t.Fatal(err)
	}
	if d.Preview.IsOpen() || d.Preview.Apply(pending, d.item(4)) {
		t.Fatal("obsolete reply resurrected")
	}
	d.item(1).Preview(d.item(1).Ref)
	tt.Frame()
	if d.Preview.Request().Ref.Position != "1" {
		t.Fatal("same name rebound to wrong object")
	}
	if d.Preview.Apply(pending, d.item(4)) {
		t.Fatal("old target hit new same-name preview")
	}
	tt.Key(0, ui.KeyEscape)
	s.Page = archivePage
	tt.Frame()
	s.Page = mediaPage
	tt.Frame()
	if d.Items[0].Picture != first || d.Downloads != 1 {
		t.Fatal("page switch lost independent media model")
	}
}
