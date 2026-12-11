package card_test

import (
	"testing"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/card"
)

func TestNilStateOmitsView(t *testing.T) {
	h := testkit.New(t, func() {
		if card.Recap(nil, card.ToolCallOptions{}).Valid() {
			t.Fatal("Recap rendered without state")
		}
		if card.ToolGroup(nil, card.ToolGroupOptions{}).Valid() {
			t.Fatal("ToolGroup rendered without state")
		}
	}, testkit.WithSize(320, 240))
	h.Frame()
}
