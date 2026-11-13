package surface_test

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"testing"
)

func TestPopoverShortEdge(t *testing.T) {
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().AlignItems(ui.End).Justify(ui.End).Padding(12).Children(func() {
			c.Key("anchor")
			b := ui.Button(c, "详细说明").OnClick(func() { open = !open })
			surface.Popover(c, b, &open, func() {
				for i := range 20 {
					ui.Button(c, fmt.Sprintf("操作 %02d", i))
				}
			})
		})
	}, 390, 260)
	if err := tt.Click("详细说明"); err != nil {
		t.Fatal(err)
	}
	for range 21 {
		tt.Key(0, ui.KeyTab)
	}
	r, ok := tt.Find("操作 19")
	if !ok || r.X < 0 || r.Y < 0 || r.X+r.W > 390 || r.Y+r.H > 260 {
		t.Fatalf("last action unreachable: %+v", r)
	}
	tt.Key(0, ui.KeyEscape)
	if open || !tt.Focused("详细说明") {
		t.Fatal("popover failed to dismiss/restore")
	}
}
func TestHeaderImmediateEscape(t *testing.T) {
	open := false
	var scroll ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Button(c, "打开").OnClick(func() { open = true })
		surface.Surface(c, &open, surface.SurfaceOptions{Label: "标题"}, func() {
			surface.PanelHeader(c, surface.PanelHeaderOptions{Title: "完整的较长中文标题", Close: func() { open = false }})
		}, func() { ui.Text(c, "正文") }, nil, &scroll)
	}, 390, 844)
	if err := tt.Click("打开"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	if open {
		t.Fatal("automatic tip consumed Escape")
	}
	if err := tt.Click("打开"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("查看完整标题：完整的较长中文标题"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("完整的较长中文标题") {
		t.Fatal("full title absent")
	}
	tt.Key(0, ui.KeyEscape)
	if !open {
		t.Fatal("title popover closed outer dialog")
	}
	tt.Key(0, ui.KeyEscape)
	if open {
		t.Fatal("outer did not close")
	}
}

func TestTooltipKeyboardAndReducedDisclosure(t *testing.T) {
	open := false
	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Button(c, "短提示").Tooltip("补充说明")
		ui.Collapsible(c, "独立披露", &open, func() { ui.Text(c, "保留内容") })
	}, 390, 844, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Key(0, ui.KeyTab)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("keyboard tip missing")
	}
	tt.Key(0, ui.KeyEscape)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("tip remained after Escape")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if !open || !tt.HasText("保留内容") {
		t.Fatal("reduced-motion disclosure failed")
	}
}
