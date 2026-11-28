package card_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"testing"
)

func TestNilStateOmitsView(t *testing.T) {
	ui.NewTester(func(c *ui.Context) {
		if card.Recap(c, nil, card.ToolCallOptions{}).Valid() {
			t.Fatal("Recap rendered without state")
		}
		if card.ToolGroup(c, nil, card.ToolGroupOptions{}).Valid() {
			t.Fatal("ToolGroup rendered without state")
		}
	}, 320, 240).Frame()
}
