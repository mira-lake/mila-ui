package messagenav_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/messagenav"
)

func TestClearSearchRequiresOriginalQuery(t *testing.T) {
	var s messagenav.State
	s.SetQuery("zz")
	h := testkit.New(t, func() {
		messagenav.Directory(&s,
			[]messagenav.Entry{{ID: "x", Label: "Item"}},
			messagenav.DirectoryOptions{Search: true})
	}, testkit.WithSize(640, 520), testkit.WithReduceMotion(true))

	h.SetLocale("en")
	p := h.MustFind("Clear search").Center()
	h.Press(p, 0)
	h.Key(ui.Shift, ui.KeyTab)
	h.SetClipboard("more")
	if !h.Focused("Search conversation") ||
		!h.Command("paste") || s.Query() != "more" {
		t.Fatal("paste failed")
	}

	h.Release(p)
	if got := s.Query(); got != "more" {
		t.Fatalf("release changed query to %q", got)
	}
	h.MustClick("Clear search")
	if s.Query() != "" || !h.Focused("Search conversation") {
		t.Fatal("fresh click did not clear and refocus search")
	}
}

func TestEmptyDirectorySkipsList(t *testing.T) {
	var st messagenav.State
	n := 0
	h := navigatorKeyboard(t, func() {
		messagenav.Directory(&st, []messagenav.Entry{{ID: "a", Label: "one"}},
			messagenav.DirectoryOptions{
				Search: true,
				Options: messagenav.Options{
					ActiveID:   func() string { return "a" },
					OnNavigate: func(string) { n++ },
				},
			})
	})
	h.Type("zz")
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyTab)
	if !h.Focused("after") {
		t.Fatal("Tab stopped on empty list")
	}
	h.Key(ui.Shift, ui.KeyTab)
	h.Key(0, ui.KeyEnter)
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnter)
	if n != 1 {
		t.Fatalf("list activations after clearing = %d", n)
	}
}
