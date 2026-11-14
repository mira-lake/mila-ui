package list_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/list"
)

func TestFlushListOwnsNoExtraGutterAndKeepsFocus(t *testing.T) {
	var state list.State
	flush, expanded := false, false
	items := []list.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(300).Padding(0, 12).Children(func() {
			list.List(c, &state, items, list.Options{Flush: flush, Limit: 1, Expanded: expanded, MoreLabel: "More", OnExpandedChange: func(v bool) { expanded = v }, OnActivate: func(string) {}})
		})
	}, 320, 120)
	before, _ := tt.AccessByRole(ui.RoleButton, "Alpha")
	tt.ClickAt(before.Bounds.X+10, before.Bounds.Y+10)
	flush = true
	tt.Frame()
	after, _ := tt.AccessByRole(ui.RoleButton, "Alpha")
	if !after.Focused || before.Bounds.X-after.Bounds.X != 6 {
		t.Fatalf("flush changed keyed focus or left repeated padding: before=%+v after=%+v", before, after)
	}
	if err := tt.Click("More"); err != nil {
		t.Fatal(err)
	}
	if !expanded || !tt.HasText("Beta") {
		t.Fatal("flush lost finite-window expansion")
	}
	beta, _ := tt.AccessByRole(ui.RoleButton, "Beta")
	if beta.Bounds.X != after.Bounds.X {
		t.Fatal("flush rows lost their shared leading column")
	}
}
