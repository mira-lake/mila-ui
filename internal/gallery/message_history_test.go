package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"testing"
)

func TestMessageHistoryGalleryActions(t *testing.T) {
	d := newMessageHistory()
	tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(mila.Theme(false)); d.View(c) }, 650, 900)
	if err := tt.Click("合成主区上翻至边界"); err != nil {
		t.Fatal(err)
	}
	if d.Pending.Kind != mila.HistoryBefore {
		t.Fatal("direction")
	}
	if err := tt.Click("读取失败"); err != nil {
		t.Fatal(err)
	}
	if d.State.Anchor.ID != "round-2/user" {
		t.Fatal("anchor")
	}
	tt.SetSize(390, 844)
	tt.Frame()
	if d.State.Loading {
		t.Fatal("resize requested work")
	}
	tt.Key(ui.Alt, ui.KeyEnd)
	if d.Pending.Kind != mila.HistoryLatest {
		t.Fatal("shortcut")
	}
}
