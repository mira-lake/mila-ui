package tabs_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tabs"
)

func TestSearchSwap(t *testing.T) {
	for _, pending := range []string{"recent", "open"} {
		for _, phase := range []string{"old", "empty", "first"} {
			t.Run(pending+"/"+phase, func(t *testing.T) {
				swap := ui.NewSignal(phase == "first")
				selected := ui.NewSignal("a")
				var calls []string
				var resolve func()

				h := testkit.New(t, func() {
					open, os := ui.NewAsyncSource[[]tabs.Item]()
					recent, rs := ui.NewAsyncSource[[]tabs.TabSearchEntry]()
					resolve = func() { os.Resolve(nil); rs.Resolve(nil) }

					items := func() []tabs.Item {
						if !swap.Get() {
							return []tabs.Item{
								{ID: "a", Label: "Alpha"},
							}
						}
						if pending == "open" {
							return open.Get()
						}
						return []tabs.Item{
							{ID: "b", Label: "Bravo"},
						}
					}

					closed := func() []tabs.TabSearchEntry {
						if !swap.Get() {
							return nil
						}
						if pending == "recent" {
							return recent.Get()
						}
						return []tabs.TabSearchEntry{
							{ID: "b", Label: "Bravo"},
						}
					}

					tabs.Tabs(selected, items, tabs.Options{
						OnSelect: func(id string) {
							calls = append(calls, "select/"+id)
						},
						Search: &tabs.TabSearchOptions{
							Label:          prop.Str("Search tabs"),
							RecentlyClosed: closed,
							OnRestoreClosed: func(id string) {
								calls = append(calls, "restore/"+id)
							},
						},
					})
				}, testkit.WithSize(600, 420),
					testkit.WithReduceMotion(true))

				h.SetLocale("en")
				h.Advance(time.Second)
				h.MustClick("Search tabs")
				h.SettleFrames(2)

				if phase != "first" {
					h.MustAccessByRole(ui.RoleButton, "Alpha")

					if phase == "empty" {
						h.Type("Br")
						h.Frame()
						if !h.HasText("No matching tabs") {
							t.Fatal("missing empty state")
						}
					}

					swap.Set(true)
					h.SettleFrames(4)

					if phase == "empty" {
						h.Type("a")
						h.Frame()
					}
				}

				row, a := h.AccessByRole(ui.RoleButton, "Alpha")
				_, b := h.AccessByRole(ui.RoleButton, "Bravo")
				empty := h.HasText("No matching tabs")

				if a != (phase == "old") ||
					(a && row.Offscreen) ||
					b ||
					empty != (phase == "empty") ||
					!h.Focused("Search tabs") ||
					len(calls) != 0 {
					t.Fatalf(
						"precondition Alpha=%v Bravo=%v empty=%v focus=%v calls=%v",
						a, b, empty, h.Focused("Search tabs"), calls,
					)
				}

				h.Key(0, ui.KeyEnter)

				if len(calls) != 0 {
					t.Fatalf(
						"Alpha=%v Bravo=%v empty=%v Enter=%v",
						a, b, empty, calls,
					)
				}
				resolve()
				h.Frame()
				h.MustAccessByRole(ui.RoleButton, "Bravo")
				h.Key(0, ui.KeyEnter)
				if len(calls) != 1 {
					t.Errorf("after resolve, calls=%v", calls)
				}
			})
		}
	}
}

func TestSearchDuringRefresh(t *testing.T) {
	selected := ui.NewSignal("a")
	var src *ui.AsyncSource[[]tabs.TabSearchEntry]
	h := testkit.New(t, func() {
		recent, s := ui.NewAsyncSource[[]tabs.TabSearchEntry]()
		src = s
		tabs.Tabs(selected, gestureItems(), tabs.Options{Search: &tabs.TabSearchOptions{Label: prop.Str("Search tabs"), RecentlyClosed: recent.Get}})
	}, testkit.WithSize(600, 420), testkit.WithReduceMotion(true))
	src.Resolve(nil)
	h.Frame()
	h.MustClick("Search tabs")
	h.Type("Bravo")
	src.SetPending()
	h.MustAccessByRole(ui.RoleButton, "Bravo")
	h.Key(0, ui.KeyEnter)
	if selected.Peek() != "b" {
		t.Errorf("visible result not selected during refresh: %s", selected.Peek())
	}
}
