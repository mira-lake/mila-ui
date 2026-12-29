package tabs_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tabs"
)

func searchFromBefore(t *testing.T, body func()) *testkit.Harness {
	t.Helper()
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(12)).Children(func() {
			ui.Button("before").AutoFocus()
			body()
			ui.Button("after")
		})
	}, testkit.WithSize(720, 480))
	h.SetLocale("en")
	h.Advance(500 * time.Millisecond)
	h.Key(0, ui.KeyTab)
	return h
}

func TestSearchFocusSurvivesResultRemoval(t *testing.T) {
	sel := ui.NewSignal("b")
	rows := ui.NewSignalFunc([]tabs.Item{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
	}, nil)

	sent := 0
	var c *ui.Context

	h := searchFromBefore(t, func() {
		c = ui.Current()
		ui.Shortcut(0, ui.KeyEnter, func() { sent++ })

		tabs.Tabs(sel, rows, tabs.Options{
			Search: &tabs.TabSearchOptions{
				Label: prop.Str("Find"),
			},
		})
	})

	h.Key(0, ui.KeyEnter)
	h.Key(0, ui.KeyTab)

	if !h.MustAccessByRole(ui.RoleButton, "Alpha").Focused {
		t.Fatal("row")
	}

	rows.Set(rows.Peek()[1:])
	h.Advance(500 * time.Millisecond)

	_, open := h.AccessByRole(ui.RoleDialog, "Find")
	empty := !c.FocusInOverlay() && !ui.Untrack(c.Root().FocusWithin)

	h.Key(0, ui.KeyEnter)
	if sent != 0 || empty || !open {
		t.Fatal("open", open, "empty", empty, "sent", sent)
	}
}
