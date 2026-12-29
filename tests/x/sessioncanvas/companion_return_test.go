package sessioncanvas_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/sessioncanvas"
)

func TestCompanionReturnsFocusAfterChildRemoval(t *testing.T) {
	const peek = "Open companion panel overlay"
	const config = "Companion panel settings"
	for _, tc := range []struct {
		open, child, target string
		dock                bool
	}{
		{peek, "Task", peek, false},
		{config, "First, item 1 of 2", config, false},
		{peek, "Task", "Collapse companion panel", true},
		{config, "First, item 1 of 2", config, true},
	} {
		t.Run(tc.target, func(t *testing.T) {
			var st sessioncanvas.CompanionState
			var c *ui.Context
			cards := []sessioncanvas.CompanionCard{
				{
					ID: "a", Title: "First",
					Render: func() { ui.Button("Task") },
				},
				{
					ID: "b", Title: "Second",
					Render: func() { ui.Text("Second") },
				},
			}
			tt := panelTester(t, func() {
				c = ui.Current()
				sessioncanvas.CompanionPane(&st, sessioncanvas.CompanionOptions{
					Cards: cards,
				})
			}, 700, 620)
			tt.SetLocale("en")
			tt.Frame()
			if err := tt.Click(tc.open); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if err := tt.Focus(tc.child); err != nil {
				t.Fatal(err)
			}
			cards[0] = sessioncanvas.CompanionCard{
				ID: "c", Title: "New",
				Render: func() { ui.Text("New") },
			}
			st.Refresh()
			tt.Frame()
			tt.Frame()
			if !st.ConfigOpen && !st.OverlayOpen {
				t.Fatal("closed early")
			}
			if c.FocusInOverlay() || c.Root().FocusWithin() {
				t.Fatal("unexpected focus owner")
			}
			if tc.dock {
				tt.Resize(1100, 620)
			} else {
				tt.Key(0, ui.KeyEscape)
			}
			tt.Frame()
			tt.Frame()
			if st.ConfigOpen || st.OverlayOpen ||
				!tt.Focused(tc.target) {
				t.Fatalf("open=%t root=%t overlay=%t",
					st.ConfigOpen || st.OverlayOpen,
					c.Root().FocusWithin(),
					c.FocusInOverlay())
			}
		})
	}
}
