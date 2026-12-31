package overlay

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
)

func TestRowClickKeepsRepeatsOnTheSameTarget(t *testing.T) {
	ui.TakeTurn(t)
	label := ui.NewSignal("Branch")
	var accepted []string
	var button ui.Element
	tt := ui.NewTester(func() {
		var click RowClick
		panel := ui.Column()
		click.Watch(panel)
		panel.Children(func() {
			button = ui.Button(label).OnClick(func() {
				id := label.Peek()
				if click.Allows(id) {
					accepted = append(accepted, id)
					click.Displace(id)
				}
			})
		})
	}, 180, 120)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})
	tt.Frame()
	point := button.Bounds().Center()
	tt.ClickAt(point)
	tt.ClickCount(point, 2)
	label.Set("Another branch")
	tt.Frame()
	tt.ClickCount(point, 3)
	tt.ClickAt(point)
	if !slices.Equal(accepted, []string{"Branch", "Branch", "Another branch"}) {
		t.Fatalf("accepted clicks: %v", accepted)
	}
}
