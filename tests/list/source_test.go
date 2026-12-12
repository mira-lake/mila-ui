package list_test

import (
	"context"
	"testing"
	"testing/synctest"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/list"
)

func TestListChecksStateBeforeWindow(t *testing.T) {
	defer func() {
		if got := recover(); got != "list: List requires a non-nil *State" {
			t.Fatalf("List with nil state outside a window panicked with %v, want the missing State diagnostic", got)
		}
	}()
	list.List(nil, []list.Item(nil), list.Options{})
}

func TestListTracksMemoAndAsyncSources(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var local, remote list.State
		var activated []string
		key := ui.NewSignal("Alpha")
		h := testkit.New(t, func() {
			memo := ui.NewMemoFunc(func() []list.Item {
				return []list.Item{{ID: "local", Title: "Local " + key.Get()}}
			}, nil)
			loaded := ui.NewAsync(key.Get, func(_ context.Context, id string) ([]list.Item, error) {
				return []list.Item{{ID: id, Title: "Remote " + id}}, nil
			})
			list.List(&local, memo, list.Options{})
			list.List(&remote, loaded, list.Options{OnActivate: func(id string) { activated = append(activated, id) }})
		}, testkit.WithSize(320, 120))

		synctest.Wait()
		h.Frame()
		h.MustAccessByRole(ui.RoleListItem, "Local Alpha")
		h.MustAccessByRole(ui.RoleListItem, "Remote Alpha")

		key.Set("Beta")
		h.Frame()
		synctest.Wait()
		h.Frame()
		h.MustAccessByRole(ui.RoleListItem, "Local Beta")
		if len(activated) != 0 {
			t.Fatalf("activation before click: %q", activated)
		}
		h.ClickAt(h.MustAccessByRole(ui.RoleButton, "Remote Beta").Bounds.Center())
		if len(activated) != 1 || activated[0] != "Beta" {
			t.Fatalf("activated %q after async replacement, want only Beta", activated)
		}
	})
}
