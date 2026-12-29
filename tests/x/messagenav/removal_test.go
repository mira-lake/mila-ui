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
