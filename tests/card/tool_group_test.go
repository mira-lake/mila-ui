package card_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
)

func TestToolGroupFoldsOnlyAtAnUnprotectedProseBoundary(t *testing.T) {
	for _, mode := range []string{"automatic", "reader", "permission", "reopened"} {
		t.Run(mode, func(t *testing.T) {
			var state card.ToolGroupState
			o := card.ToolGroupOptions{Header: card.ToolCallOptions{Name: "Process", Summary: "Four calls", Status: "Recorded"}}
			tt := ui.NewTester(func(c *ui.Context) {
				o.Rows = func() { ui.Text(c, "Recorded child") }
				card.ToolGroup(c, &state, o)
			}, 400, 160)
			const label = "Process Four calls Recorded"
			if !tt.HasText("Recorded child") {
				t.Fatal("live group started folded")
			}
			if mode == "reopened" {
				for range 2 {
					if err := tt.Click(label); err != nil {
						t.Fatal(err)
					}
				}
			}
			o.Reading, o.Reveal = mode == "reader", mode == "permission"
			o.FollowingText = true
			tt.Frame()
			if tt.HasText("Recorded child") != (mode != "automatic") {
				t.Fatal("wrong disclosure at prose boundary")
			}
			if mode == "automatic" {
				o.Reveal = true
				tt.Frame()
				if !tt.HasText("Recorded child") {
					t.Fatal("late request or recap stayed hidden")
				}
			}
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if tt.HasText("Recorded child") {
				t.Fatal("an unchanged receipt overrode the reader")
			}
		})
	}
}
