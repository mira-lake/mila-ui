package surface_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDialogInputDismissalAndFocus(t *testing.T) {
	open := false
	value := ""
	var scroll ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Button(c, "Open").OnClick(func() { open = true })
		c.Key("dialog")
		surface.Dialog(c, &open, surface.DialogOptions{Title: "Title", Description: "Description"}, func() {
			input.Input(c, &value, input.InputOptions{Label: "Value"}).AutoFocus()
		}, func() { ui.Button(c, "Cancel").OnClick(func() { open = false }) }, &scroll)
	}, 390, 420)
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("Value") {
		t.Fatal("input did not take initial focus")
	}
	tt.Type("中文 content")
	for range 9 {
		tt.Key(0, ui.KeyTab)
		if tt.Focused("Open") {
			t.Fatal("focus escaped modal")
		}
	}
	tt.Key(0, ui.KeyEscape)
	if open || !tt.Focused("Open") || value != "中文 content" {
		t.Fatalf("dismissal: open=%t focus=%t value=%q", open, tt.Focused("Open"), value)
	}
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("Value") || value != "中文 content" {
		t.Fatal("reopening discarded original input")
	}
	tt.ClickAt(2, 2)
	if open {
		t.Fatal("ordinary backdrop did not dismiss")
	}
}

func TestDialogContentSizingAndScrollBounds(t *testing.T) {
	for _, size := range [][2]int{{320, 360}, {390, 620}, {1280, 900}} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			open, long := true, false
			var scroll ui.ScrollState
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				surface.Dialog(c, &open, surface.DialogOptions{Title: "Content", Width: 640}, func() {
					count := 1
					if long {
						count = 30
					}
					for i := range count {
						c.Key(i)
						ui.Button(c, fmt.Sprintf("Row %02d", i)).FillWidth()
					}
				}, func() { button.StyleButton(c, ui.Button(c, "Done"), button.ButtonStyle{Variant: button.Primary}) }, &scroll)
			}, size[0], size[1])
			short, _ := tt.AccessByRole(ui.RoleDialog, "Content")
			if short.Bounds.H >= float32(size[1])-24 {
				t.Fatalf("short dialog filled viewport: %+v", short.Bounds)
			}
			long = true
			tt.Frame()
			panel, _ := tt.AccessByRole(ui.RoleDialog, "Content")
			done, _ := tt.Find("Done")
			if panel.Bounds.X < 11 || panel.Bounds.Y < 11 || panel.Bounds.X+panel.Bounds.W > float32(size[0])-11 || panel.Bounds.Y+panel.Bounds.H > float32(size[1])-11 || done.Y+done.H > float32(size[1])-11 {
				t.Fatalf("unbounded dialog/footer: panel=%+v done=%+v", panel.Bounds, done)
			}
			for range 31 {
				tt.Key(0, ui.KeyTab)
			}
			row, _ := tt.Find("Row 29")
			if row.Y < panel.Bounds.Y || row.Y+row.H > done.Y {
				t.Fatalf("last row not scroll reachable: %+v", row)
			}
		})
	}
}

func TestAlertDialogRequiresExplicitAction(t *testing.T) {
	open, confirmed := false, false
	var scroll ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Button(c, "Open").OnClick(func() { open = true })
		surface.AlertDialog(c, &open, surface.DialogOptions{Title: "Confirm"}, func() { ui.Text(c, "Review the impact") }, func() {
			ui.Button(c, "Cancel").AutoFocus().OnClick(func() { open = false })
			ui.Button(c, "Confirm action").OnClick(func() { confirmed = true; open = false })
		}, &scroll)
	}, 390, 420)
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "Confirm"); !ok {
		t.Fatal("missing alert role")
	}
	if !tt.Focused("Cancel") {
		t.Fatal("cancel not initially focused")
	}
	tt.ClickAt(2, 2)
	if !open || confirmed {
		t.Fatal("backdrop performed a choice")
	}
	tt.Key(0, ui.KeyEscape)
	if open || confirmed || !tt.Focused("Open") {
		t.Fatalf("escape: open=%t confirmed=%t focus=%t", open, confirmed, tt.Focused("Open"))
	}
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Confirm action"); err != nil {
		t.Fatal(err)
	}
	if open || !confirmed {
		t.Fatal("explicit confirmation failed")
	}
}
