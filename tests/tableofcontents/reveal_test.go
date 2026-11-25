package tableofcontents_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/tableofcontents"
)

func chapters(prefix string) []tableofcontents.Item {
	items := make([]tableofcontents.Item, 20)
	for i := range items {
		label := fmt.Sprintf("%s %02d", prefix, i)
		items[i] = tableofcontents.Item{ID: label, Label: label, Level: 1, Position: float32(i * 100)}
	}
	return items
}

func TestRevealAfterHeadingLayout(t *testing.T) {
	for _, scenario := range []string{"initial", "replacement", "remount", "reorder"} {
		t.Run(scenario, func(t *testing.T) {
			var state tableofcontents.State
			items := chapters("Old chapter")
			reading := tableofcontents.Reading{Max: 1900, Height: 100}
			if scenario == "initial" {
				reading.ActiveID = items[19].ID
			}
			mounted := true
			tt := ui.NewTester(func(c *ui.Context) {
				c.DisableAnimations()
				if mounted {
					tableofcontents.Navigation(c.Key("directory"), &state, items, reading, tableofcontents.Options{Height: 112})
				} else {
					ui.Text(c.Key("outside"), "Other page")
				}
			}, 280, 250)
			switch scenario {
			case "replacement":
				reading.ActiveID = items[19].ID
				tt.Frame()
				// Moving by hand must be possible even while the last item is current.
				row := directoryButton(t, tt, items[19].Label)
				if !directoryRowVisible(tt, row) {
					t.Fatal("the original active row was never revealed")
				}
				tt.Scroll(row.Bounds.X+10, row.Bounds.Y+5, 0, -1000)
				tt.Advance(3 * time.Second)
				if !directoryRowVisible(tt, directoryButton(t, tt, items[0].Label)) {
					t.Fatal("manual scroll did not return to the start")
				}
				items = chapters("New chapter")
			case "remount":
				mounted = false
				tt.Frame()
				tt.Advance(time.Second)
				if tt.FramePending() || tt.HasText(items[0].Label) {
					t.Fatal("unmounted directory is still active")
				}
				mounted = true
			case "reorder":
				items[0], items[19] = items[19], items[0]
				items[0].Position, items[19].Position = 0, 1900
			}
			reading.ActiveID = items[19].ID
			tt.Frame()
			tt.Advance(time.Second)
			row := directoryButton(t, tt, items[19].Label)
			if !directoryRowVisible(tt, row) || row.Current != ui.CurrentLocation {
				t.Fatalf("active heading was not fully revealed: %+v", row)
			}
			if tt.FramePending() {
				t.Fatal("directory did not settle")
			}
		})
	}
}

func TestManualDirectoryScrollSuppressesRevealAfterIdle(t *testing.T) {
	var state tableofcontents.State
	items := chapters("Chapter")
	reading := tableofcontents.Reading{Max: 1900, Height: 100}
	tt := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		tableofcontents.Navigation(c, &state, items, reading, tableofcontents.Options{Height: 112})
	}, 280, 250)
	row := directoryButton(t, tt, items[0].Label)
	tt.Advance(5 * time.Second)
	reading.Y = 1900
	tt.Scroll(row.Bounds.X+10, row.Bounds.Y+5, 0, 28)
	if top := directoryButton(t, tt, items[1].Label); !directoryRowVisible(tt, top) {
		t.Fatalf("article progress overrode manual directory scroll: %+v", top)
	}
	tt.Advance(3 * time.Second)
	if tt.FramePending() {
		t.Fatal("manual directory scroll scheduled idle frames")
	}
}

func directoryRowVisible(tt *ui.Tester, row ui.AccessInfo) bool {
	dir, ok := tt.AccessByRole(ui.RoleNavigation, "Contents")
	return ok && !row.Offscreen && row.Bounds.H == 28 && row.Bounds.Y >= dir.Bounds.Y &&
		row.Bounds.Y+row.Bounds.H <= dir.Bounds.Y+dir.Bounds.H
}

func directoryButton(t *testing.T, tt *ui.Tester, label string) ui.AccessInfo {
	t.Helper()
	row, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok {
		t.Fatalf("directory button %q missing", label)
	}
	return row
}

func TestHiddenDirectoryWaitsForLayoutWithoutPolling(t *testing.T) {
	var s tableofcontents.State
	items := chapters("Heading")
	r := tableofcontents.Reading{Max: 1900, Height: 100}
	hidden := false
	tt := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		ui.Column(c).Fill().Hidden(hidden).Children(func() {
			tableofcontents.Navigation(c, &s, items, r, tableofcontents.Options{Height: 112})
		})
	}, 280, 250)
	hidden = true
	r.ActiveID = items[19].ID
	tt.Frame()
	for range 4 {
		tt.Advance(time.Second)
	}
	if tt.FramePending() {
		t.Error("hidden directory continues requesting layout frames")
	}
	hidden = false
	tt.Frame()
	tt.Advance(time.Second)
	if row := directoryButton(t, tt, items[19].Label); !directoryRowVisible(tt, row) || row.Current != ui.CurrentLocation {
		t.Fatalf("restored directory did not reveal the active heading: %+v", row)
	}
}
