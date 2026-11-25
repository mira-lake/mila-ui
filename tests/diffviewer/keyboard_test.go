package diffviewer_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
)

func TestEscapeFromToolPanelPadding(t *testing.T) {
	const old, updated = "original text\n", "updated text\n"
	d := editor.DiffState{Old: editor.NewBuffer(old), New: editor.NewBuffer(updated), Editable: true}
	tt := ui.NewTester(func(c *ui.Context) {
		diffviewer.DiffViewer(c, &d, diffviewer.Options{Controls: true, Height: 240})
	}, 700, 420)
	tt.SetLocale("en")
	tools := []struct {
		name string
		key  ui.Key
	}{
		{"Find in code", ui.KeyF},
		{"Go to line", ui.KeyG},
	}
	for _, name := range []string{"Old text", "New text"} {
		focusNativeCode(t, tt, name)
		for _, tool := range tools {
			tt.Key(ui.Ctrl, tool.key)
			panel, ok := tt.AccessByRole(ui.RoleToolbar, tool.name)
			if !ok {
				t.Fatalf("missing %q panel on %s", tool.name, name)
			}
			side, _ := tt.AccessByRole(ui.RoleTextField, name)
			tt.ClickAt(side.Bounds.X+80, panel.Bounds.Y+panel.Bounds.H+10)
			tt.Key(ui.Ctrl, ui.KeyHome)
			start := d.Cursor()
			tt.Key(0, ui.KeyEnd)
			side, _ = tt.AccessByRole(ui.RoleTextField, name)
			if !side.Focused || d.Cursor() == start {
				t.Fatalf("End outside %s did not navigate %s", tool.name, name)
			}
			tt.Key(0, ui.KeyHome)
			before := d.Cursor()
			tt.ClickAt(panel.Bounds.X+3, panel.Bounds.Y+panel.Bounds.H/2)
			tt.Key(0, ui.KeyEnd)
			tt.Type("marker")
			if d.Cursor() != before || d.Old.String() != old || d.New.String() != updated {
				t.Fatalf("%s padding on %s changed the cursor or a buffer", tool.name, name)
			}
			tt.Key(0, ui.KeyEscape)
			side, _ = tt.AccessByRole(ui.RoleTextField, name)
			if _, open := tt.AccessByRole(ui.RoleToolbar, tool.name); open || !side.Focused {
				t.Fatalf("Escape from %s padding: open=%t, %s focused=%t", tool.name, open, name, side.Focused)
			}
		}
	}
}

func TestStatisticsEnterOwnsActivationInsideNativeList(t *testing.T) {
	selected, submitted := 0, 0
	state := ui.ListState{Selected: &selected}
	focus := true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.List(c, &state, 1, func(int) {
			action := diffviewer.DiffStats(c, diffviewer.DiffStatsOptions{
				Added: 12, Deleted: 3, Status: diffviewer.StatsComplete,
				Variant: diffviewer.StatsCompact, Label: "File statistics",
			})
			if focus {
				action.Focus()
				focus = false
			}
		}).Height(80).OnSubmit(func() { submitted++ })
	}, 320, 120)
	tt.SetLocale("en")
	tt.Key(0, ui.KeyEnter)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Copy exact counts"); !ok || submitted != 0 {
		t.Fatalf("Enter escaped the statistics action: parent submissions=%d", submitted)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if tt.Clipboard() != "+12 −3" || submitted != 0 {
		t.Fatal("popup copying inherited the containing list's Enter action")
	}
	tt.Key(0, ui.KeyEscape)
	trigger, _ := tt.AccessByRole(ui.RoleButton, "File statistics")
	if !trigger.Focused {
		t.Fatal("keyboard dismissal did not return to the statistics trigger")
	}
}
