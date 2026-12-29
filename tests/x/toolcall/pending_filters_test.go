package toolcall_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

func TestGroupDisclosureBeforeFiltersResolve(t *testing.T) {
	for _, manual := range []bool{false, true} {
		state := toolcall.NewGroupState()
		if !manual {
			state.SetOpen(false)
		}
		ids := ui.NewSignalFunc([]string(nil), nil)
		var source *ui.AsyncSource[[]toolcall.GroupFilter]
		approved := false
		h := testkit.New(t, func() {
			filters, supply := ui.NewAsyncSource[[]toolcall.GroupFilter]()
			source = supply
			ui.OnCleanup(state.Dismiss)
			toolcall.Group(state, toolcall.GroupOptions{
				Header:  toolcall.Options{Name: prop.Str("Stage")},
				Filters: filters.Get, RevealIDs: ids.Get, FollowingText: prop.Flag(manual),
				Rows: func() {
					ui.Show(func() bool { return state.Includes("p", "exec") }, func() {
						ui.Button("Approve").OnClick(func() { approved = true })
					})
				},
			})
		}, testkit.WithSize(600, 200), testkit.WithReduceMotion(true))
		head := h.MustAccessByRole(ui.RoleDisclosure, "")
		if head.Expanded {
			t.Fatal("expected a closed group")
		}
		if manual {
			h.ClickRect(head.Bounds)
		} else {
			ids.Set([]string{"p"})
		}
		h.SettleFrames(4)
		if !state.Open() {
			t.Errorf("group stayed closed while filters pending, manual=%t", manual)
		}
		source.Resolve([]toolcall.GroupFilter{{ID: "exec", Label: "Exec", Count: 1}})
		h.SettleFrames(4)
		if !state.Open() {
			t.Errorf("group closed on filter arrival, manual=%t", manual)
			continue
		}
		h.MustClick("Approve")
		if !approved {
			t.Fatal("approval unreachable")
		}
	}
}
