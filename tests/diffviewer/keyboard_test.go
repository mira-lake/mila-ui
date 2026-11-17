package diffviewer_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
)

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
