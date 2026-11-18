package surface_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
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

func TestPopoverFitsShortWindowWithCenteredAnchor(t *testing.T) {
	open := false
	activated := 0
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ui.Column(c).Fill().Center().Children(func() {
			anchor := ui.Button(c.Key("anchor"), "Details").Height(32).OnClick(func() { open = true })
			surface.Popover(c.Key("details"), anchor, &open, func() {
				for _, label := range []string{"First", "Middle", "Last"} {
					ui.Button(c.Key(label), label).Height(28).OnClick(func() { activated++ })
				}
			})
		})
	}, 280, 300)
	if err := tt.Click("Details"); err != nil {
		t.Fatal(err)
	}
	tt.SetSize(240, 140)
	info, ok := tt.AccessByRole(ui.RolePopup, "")
	if r := info.Bounds; !ok || r.Y < 12 || r.Y+r.H > 128 {
		t.Fatalf("popup outside its vertical inset: %+v, found %v", r, ok)
	}
	settled := builds
	tt.Advance(time.Second)
	if builds != settled {
		t.Fatalf("settled popup rebuilt %d times at rest", builds-settled)
	}
	for range 3 {
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused("Last") {
		t.Fatal("last action did not receive focus")
	}
	if err := tt.Click("Last"); err != nil {
		t.Fatal(err)
	}
	if activated != 1 {
		t.Fatalf("last action activations = %d, want 1", activated)
	}
}

func TestPopoverKeepsFocusWhenAnEarlierOverlayMounts(t *testing.T) {
	var open, badge bool
	var draft string
	tt := ui.NewTester(func(c *ui.Context) {
		if badge {
			ui.Overlay(c, func() { ui.Box(c).Absolute().Size(8, 8) })
		}
		anchor := ui.Button(c.Key("anchor"), "Details").OnClick(func() { open = true })
		surface.Popover(c, anchor, &open, func() {
			ui.TextInput(c.Key("draft"), &draft).Label("Details draft")
		})
	}, 480, 360)
	if err := tt.Click("Details"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Details draft") {
		t.Fatal("draft did not receive focus")
	}
	badge = true
	tt.Frame()
	if !open || !tt.Focused("Details draft") {
		t.Fatal("an unrelated overlay displaced the draft's focus")
	}
}

func TestPopoverReturnsFocusAndPassesOutsidePress(t *testing.T) {
	var open bool
	var draft string
	var outsideClicks int
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Justify(ui.SpaceBetween).Children(func() {
			anchor := ui.Button(c.Key("anchor"), "Open details").OnClick(func() { open = true })
			surface.Popover(c, anchor, &open, func() {
				ui.TextInput(c.Key("draft"), &draft).Label("Details draft").AutoFocus()
			})
			ui.Button(c.Key("outside"), "Outside").OnClick(func() { outsideClicks++ })
		})
	}, 480, 360)
	if err := tt.Click("Open details"); err != nil {
		t.Fatal(err)
	}
	if !open || !tt.Focused("Details draft") {
		t.Fatal("popover did not focus the draft")
	}
	tt.Type("Retained notes")
	tt.Key(0, ui.KeyEscape)
	if open || !tt.Focused("Open details") || draft != "Retained notes" {
		t.Errorf("dismissed = %v, launcher focused = %v, draft = %q", !open, tt.Focused("Open details"), draft)
	}
	if err := tt.Click("Open details"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Outside"); err != nil {
		t.Fatal(err)
	}
	if open || outsideClicks != 1 {
		t.Fatalf("outside click left popup open = %v, activations = %d", open, outsideClicks)
	}
}

func TestPanelHeaderAnnouncesTitlePopup(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		surface.PanelHeader(c, surface.PanelHeaderOptions{Title: "Release notes", Close: func() {}})
	}, 260, 180)
	tt.SetLocale("en")
	const label = "Show full title: Release notes"
	trigger, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok || trigger.HasPopup == ui.PopupNone || trigger.Expanded {
		t.Fatalf("closed title trigger = %+v, found %v", trigger, ok)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Close panel"); !ok {
		t.Fatal("English close button missing")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if trigger, ok = tt.AccessByRole(ui.RoleButton, label); !ok || !trigger.Expanded {
		t.Fatalf("open title trigger = %+v, found %v", trigger, ok)
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Release notes"); !ok {
		t.Fatal("title activation did not open a popup")
	}
	tt.Key(0, ui.KeyEscape)
	if trigger, ok = tt.AccessByRole(ui.RoleButton, label); !ok || trigger.Expanded || !trigger.Focused {
		t.Fatalf("title trigger after Escape = %+v, found %v", trigger, ok)
	}
}

func TestSurfaceReturnsFocusFromInitialBodyFocus(t *testing.T) {
	var open bool
	var draft string
	var siblingID uint64
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			ui.Button(c.Key("launch"), "Open notes").OnClick(func() { open = true })
			surface.Surface(c.Key("notes"), &open, surface.SurfaceOptions{Label: "Notes"}, nil, func() {
				ui.TextInput(c.Key("draft"), &draft).Label("Draft").AutoFocus()
			}, nil, nil)
			siblingID = ui.Button(c, "Another action").ID()
		})
	}, 480, 360)
	closedSiblingID := siblingID
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Open notes") {
		t.Fatal("launcher did not receive focus")
	}
	tt.Key(0, ui.KeyEnter)
	if !open || !tt.Focused("Draft") {
		t.Fatal("opening did not focus the draft")
	}
	if siblingID != closedSiblingID {
		t.Error("the sibling's identity changed when the keyed surface opened")
	}
	tt.Type("Retained notes")
	tt.Key(0, ui.KeyEscape)
	if open || !tt.Focused("Open notes") || draft != "Retained notes" {
		t.Errorf("dismissed = %v, launcher focused = %v, draft = %q", !open, tt.Focused("Open notes"), draft)
	}
}
