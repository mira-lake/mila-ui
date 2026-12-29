package messagenav_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/messagenav"
)

func TestAsyncMatchesReturnToSearch(t *testing.T) {
	var nav messagenav.State
	nav.SetQuery("new")
	v := ui.NewSignal("old")
	h := testkit.New(t, func() {
		messagenav.Directory(&nav, func() []messagenav.Entry {
			return []messagenav.Entry{{ID: "a", Label: v.Get()}}
		}, messagenav.DirectoryOptions{
			Search: true,
		})
	}, testkit.WithSize(640, 640), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(4)

	h.MustFocus("Clear search")
	v.Set("new")
	h.SettleFrames(4)
	if !h.Focused("Search conversation") {
		t.Fatal("expected focus on Search conversation")
	}
}

func TestSearchRemovalRespectsBlur(t *testing.T) {
	var nav messagenav.State
	nav.SetQuery("new")
	label := ui.NewSignal("old")
	var c *ui.Context

	h := testkit.New(t, func() {
		c = ui.Current()
		messagenav.Directory(&nav, func() []messagenav.Entry {
			return []messagenav.Entry{{ID: "a", Label: label.Get()}}
		}, messagenav.DirectoryOptions{Search: true})
	}, testkit.WithSize(640, 640))

	h.SetLocale("en")
	h.SettleFrames(3)
	h.MustFocus("Clear search")

	label.Set("new")
	ui.Flush()
	c.Blur()

	if ui.Untrack(c.Root().FocusWithin) {
		t.Fatal("host Blur did not clear focus")
	}

	h.SettleFrames(3)
	refocused := h.Focused("Search conversation")
	h.Type("x")

	if refocused || nav.Query() != "new" {
		t.Fatalf("refocused=%v query=%q", refocused, nav.Query())
	}
}
