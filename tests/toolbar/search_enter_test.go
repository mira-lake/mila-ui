package toolbar_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	tb "github.com/mira-lake/mila-ui/ui/toolbar"
)

func TestToolbarOverflowSearchEnter(t *testing.T) {
	submitted := 0
	actions := ""
	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyEnter, func() { submitted++ })
		hits := []menu.MenuGroup{{Items: []menu.Entry{{ID: "yes", Label: "Yes"}}}}
		find := menu.Entry{ID: "find", Label: "Find", SearchPlaceholder: "Search", Children: hits}
		tools := tb.Item{ID: "tools", Label: "Tools", Children: []menu.MenuGroup{{Items: []menu.Entry{find}}}}
		tb.Toolbar(nil, []tb.Group{{Items: []tb.Item{tools}}}, tb.Options{Width: 36, OnAction: func(id string) { actions += id }})
	})
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnter)
	h.Key(0, ui.KeyRight)
	h.KeyPress(0, ui.KeyEnter)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	if !h.Focused("Search") || submitted != 0 || actions != "" {
		t.Errorf("held opener: actions=%q submitted=%d", actions, submitted)
	}
	h.Type("yes")
	h.Key(0, ui.KeyEnter)
	if actions != "yes" || submitted != 0 || h.HasText("Tools") {
		t.Fatalf("search: actions=%q submitted=%d texts=%v", actions, submitted, h.Texts())
	}
}
