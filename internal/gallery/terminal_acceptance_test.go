package gallery

import (
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

func TestCommandOriginalWindowButtons(t *testing.T) {
	var updates []func()
	d := NewCommandOutputDemo(func(fn func()) { updates = append(updates, fn) })
	defer d.Close()
	tt := ui.NewTester(d.View, 390, 1000)
	original := d.Output.Data.Text
	if err := tt.Click("读取完整原输出"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("错窗回包"); err != nil {
		t.Fatal(err)
	}
	if len(updates) != 1 || d.Output.Data.Text != original {
		t.Fatal("reply escaped original window")
	}
	updates[0]()
	if d.Output.Data.Text != original || !strings.Contains(d.Scene, "false") {
		t.Fatal("wrong window adopted")
	}
	if err := tt.Click("完整回包"); err != nil {
		t.Fatal(err)
	}
	updates[1]()
	if !strings.HasSuffix(d.Output.Data.Text, "FULL-ORIGINAL-END") {
		t.Fatal("original accepted reply lost")
	}
}

func TestTerminalAppearanceSurvivesSourceReconnect(t *testing.T) {
	if os.Getenv("MYGO_GHOSTTY_VT") == "" {
		t.Skip("explicit verified runtime required")
	}
	d := NewTerminalSessionDemo(func(_ mila.TerminalRef, o terminal.Options) (*terminal.Terminal, error) { return terminal.New(o) }, nil)
	defer d.Close()
	appearance := mila.NewAppearance(mila.AppearanceOptions{Mode: mila.AppearanceBlack, HighContrast: true})
	d.SetAppearance(appearance.Theme)
	before := d.panes[0]
	if before.term == nil {
		t.Fatal(before.failure)
	}
	tt := ui.NewTester(d.View, 900, 700)
	tt.Frame()
	if err := tt.Click("收起／显示"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("收起／显示"); err != nil {
		t.Fatal(err)
	}
	if before != d.panes[0] || before.surface.Session.Hidden {
		t.Fatal("hiding replaced original terminal")
	}
	if err := tt.Click("重连"); err != nil {
		t.Fatal(err)
	}
	after := d.panes[0]
	if before == after || after.surface.Session.Ref == before.surface.Session.Ref {
		t.Fatal("reconnect reused source")
	}
	if d.appearance != appearance.Theme || after.term == nil {
		t.Fatal("reconnect lost adopted appearance")
	}
	select {
	case <-before.term.Done():
	default:
		t.Fatal("old engine reader survived")
	}
	if len(after.conn.packets) != 0 {
		t.Fatal("reconnect replayed old input")
	}
}

func TestGalleryTerminalMissingResourceAndParent(t *testing.T) {
	for _, width := range []int{1280, 900, 390} {
		s := New()
		s.Page = 84
		tt := ui.NewTester(s.View, width, 844)
		tt.Frame()
		if !tt.HasText("未提供官方 VT 运行资源") {
			t.Fatal("missing resource hidden")
		}
		s.Terminal.Close()
		s.CommandOutput.Close()
	}
}
