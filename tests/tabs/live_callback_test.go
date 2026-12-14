package tabs_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tabs"
)

func TestTabsCloseCallbackRevalidatesLiveItems(t *testing.T) {
	for _, trigger := range []string{"click", "delete"} {
		for _, mutation := range []string{"swap", "remove", "disable", "unclosable"} {
			t.Run(trigger+"/"+mutation, func(t *testing.T) {
				items := []tabs.Item{
					{ID: "alpha", Label: "Alpha", Closable: true},
					{ID: "beta", Label: "Beta", Closable: true},
				}
				selected := ui.NewSignal("alpha")
				var closed []string
				mutate := func() {
					switch mutation {
					case "swap":
						items[0], items[1] = items[1], items[0]
					case "remove":
						items[0] = tabs.Item{ID: "gamma", Label: "Gamma", Closable: true}
					case "disable":
						items[0].Disabled = true
					case "unclosable":
						items[0].Closable = false
					}
				}
				h := testkit.New(t, func() {
					tabs.Tabs(selected, items, tabs.Options{
						OnClose: func(id string) {
							closed = append(closed, id)
						},
					})
				}, testkit.WithSize(480, 200), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()

				if trigger == "click" {
					btn, ok := h.AccessByRole(ui.RoleButton, "Close Alpha")
					if !ok {
						t.Fatal("missing Close Alpha button")
					}
					p := pt(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
					h.Press(p, 0)
					mutate()
					h.Release(p)
				} else {
					h.Key(0, ui.KeyTab)
					if !h.Focused("Alpha") {
						t.Fatal("Alpha tab did not receive focus")
					}
					mutate()
					h.Key(0, ui.KeyDelete)
				}

				switch mutation {
				case "swap":
					if !slices.Equal(closed, []string{"alpha"}) {
						t.Fatalf("swap closed %v, want [alpha]", closed)
					}
				case "remove", "disable", "unclosable":
					if len(closed) != 0 {
						t.Fatalf("%s unexpectedly closed %v", mutation, closed)
					}
				}
			})
		}
	}
}

func TestTabsKeyboardReorderRevalidatesLiveItems(t *testing.T) {
	for _, mutation := range []string{"swap-to-end", "remove", "disable"} {
		t.Run(mutation, func(t *testing.T) {
			items := []tabs.Item{
				{ID: "alpha", Label: "Alpha"},
				{ID: "beta", Label: "Beta"},
			}
			selected := ui.NewSignal("alpha")
			var moves []string
			h := testkit.New(t, func() {
				tabs.Tabs(selected, items, tabs.Options{
					Variant: tabs.Deck,
					OnReorder: func(id string, to int) {
						moves = append(moves, id)
					},
				})
			}, testkit.WithSize(480, 200), testkit.WithReduceMotion(true))
			h.Frame()
			h.Key(0, ui.KeyTab)
			if !h.Focused("Alpha") {
				t.Fatal("Alpha tab did not receive focus")
			}

			switch mutation {
			case "swap-to-end":
				// Alpha is now already at the right edge (index 1); Alt+Shift+Right must be a no-op.
				items[0], items[1] = items[1], items[0]
			case "remove":
				items[0] = tabs.Item{ID: "gamma", Label: "Gamma"}
			case "disable":
				items[0].Disabled = true
			}
			h.Key(ui.Alt|ui.Shift, ui.KeyRight)
			if len(moves) != 0 {
				t.Fatalf("%s unexpectedly emitted OnReorder: %v", mutation, moves)
			}
		})
	}
}

func TestTabsSearchDeferredCallbacksRevalidateLiveItems(t *testing.T) {
	for _, action := range []string{"select-click", "enter", "close-click"} {
		for _, mutation := range []string{"swap", "remove", "disable", "query-mismatch", "unclosable"} {
			if mutation == "unclosable" && action != "close-click" {
				continue
			}
			t.Run(action+"/"+mutation, func(t *testing.T) {
				items := []tabs.Item{
					{ID: "alpha", Label: "Alpha Report", Closable: true},
					{ID: "beta", Label: "Beta Notes", Closable: true},
				}
				selected := ui.NewSignal("beta")
				var activated, closed []string
				mutate := func() {
					switch mutation {
					case "swap":
						items[0], items[1] = items[1], items[0]
					case "remove":
						items[0] = tabs.Item{ID: "gamma", Label: "Gamma", Closable: true}
					case "disable":
						items[0].Disabled = true
					case "query-mismatch":
						items[0].Label = "Zebra"
					case "unclosable":
						items[0].Closable = false
					}
				}
				h := testkit.New(t, func() {
					tabs.Tabs(selected, items, tabs.Options{
						Overflow: tabs.TabOverflowCompress,
						OnSelect: func(id string) { activated = append(activated, id) },
						OnClose:  func(id string) { closed = append(closed, id) },
						Search:   &tabs.TabSearchOptions{Label: prop.Str("Search tabs")},
					})
				}, testkit.WithSize(700, 420), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()

				trigger, ok := h.AccessByRole(ui.RoleButton, "Search tabs")
				if !ok {
					t.Fatal("missing Search tabs trigger")
				}
				clickAccess(h, trigger)
				h.Frame()
				h.Type("alpha")
				h.Frame()

				dlg, ok := h.AccessByRole(ui.RoleDialog, "Search tabs")
				if !ok {
					t.Fatal("search dialog not open")
				}

				switch action {
				case "select-click":
					row, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "Alpha Report")
					if !ok {
						t.Fatal("missing Alpha Report row")
					}
					p := pt(row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2)
					h.Press(p, 0)
					mutate()
					h.Release(p)
				case "enter":
					mutate()
					h.Key(0, ui.KeyEnter)
				case "close-click":
					btn, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "Close Alpha Report")
					if !ok {
						t.Fatal("missing Close Alpha Report button")
					}
					p := pt(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
					h.Press(p, 0)
					mutate()
					h.Release(p)
				}

				switch mutation {
				case "swap":
					if action == "close-click" {
						if !slices.Equal(closed, []string{"alpha"}) {
							t.Fatalf("swap close-click closed %v, want [alpha]", closed)
						}
					} else {
						if selected.Peek() != "alpha" || !slices.Equal(activated, []string{"alpha"}) {
							t.Fatalf("swap %s selected=%q activated=%v, want alpha [alpha]", action, selected.Peek(), activated)
						}
					}
				default:
					if len(activated) != 0 || len(closed) != 0 || selected.Peek() != "beta" {
						t.Fatalf("%s/%s unexpectedly mutated state: selected=%q activated=%v closed=%v", action, mutation, selected.Peek(), activated, closed)
					}
				}
			})
		}
	}
}

func TestTabsSearchRecentRestoreRevalidatesLiveSearchOptions(t *testing.T) {
	for _, action := range []string{"click", "enter"} {
		for _, mutation := range []string{"replace-list", "clear-handler", "swap-handler"} {
			t.Run(action+"/"+mutation, func(t *testing.T) {
				var oldCalls, newCalls []string
				recent := []tabs.TabSearchEntry{
					{ID: "old-1", Label: "Archived Alpha", Subtitle: "archive/alpha"},
				}
				searchOpts := &tabs.TabSearchOptions{
					Label:          prop.Str("Search tabs"),
					RecentlyClosed: func() []tabs.TabSearchEntry { return recent },
					OnRestoreClosed: func(id string) {
						oldCalls = append(oldCalls, id)
					},
				}
				selected := ui.NewSignal("")
				mutate := func() {
					switch mutation {
					case "replace-list":
						recent = []tabs.TabSearchEntry{
							{ID: "live-2", Label: "Fresh Workspace Tab", Subtitle: "new/live"},
						}
					case "clear-handler":
						searchOpts.OnRestoreClosed = nil
					case "swap-handler":
						searchOpts.OnRestoreClosed = func(id string) {
							newCalls = append(newCalls, id)
						}
					}
				}
				h := testkit.New(t, func() {
					tabs.Tabs(selected, []tabs.Item(nil), tabs.Options{
						Overflow: tabs.TabOverflowCompress,
						Search:   searchOpts,
					})
				}, testkit.WithSize(640, 380), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()

				trigger, ok := h.AccessByRole(ui.RoleButton, "Search tabs")
				if !ok {
					t.Fatal("missing Search tabs trigger")
				}
				clickAccess(h, trigger)
				h.Frame()

				dlg, ok := h.AccessByRole(ui.RoleDialog, "Search tabs")
				if !ok {
					t.Fatal("search dialog not open")
				}

				if action == "click" {
					row, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "Archived Alpha")
					if !ok {
						t.Fatal("missing Archived Alpha recent row")
					}
					p := pt(row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2)
					h.Press(p, 0)
					mutate()
					h.Release(p)
				} else {
					mutate()
					h.Key(0, ui.KeyEnter)
				}

				switch mutation {
				case "replace-list":
					if action == "click" {
						if len(oldCalls) != 0 {
							t.Fatalf("click restored removed entry from stale list: %v", oldCalls)
						}
					} else {
						if !slices.Equal(oldCalls, []string{"live-2"}) {
							t.Fatalf("enter on replaced live list restored %v, want [live-2]", oldCalls)
						}
					}
				case "clear-handler":
					if len(oldCalls) != 0 {
						t.Fatalf("cleared OnRestoreClosed still invoked old handler: %v", oldCalls)
					}
				case "swap-handler":
					if len(oldCalls) != 0 || !slices.Equal(newCalls, []string{"old-1"}) {
						t.Fatalf("swapped handler calls old=%v new=%v, want old=[] new=[old-1]", oldCalls, newCalls)
					}
				}
			})
		}
	}
}

func TestTabsSearchEmptyIDRecentlyClosedRestoresOnClickAndEnter(t *testing.T) {
	for _, action := range []string{"click", "enter"} {
		t.Run(action, func(t *testing.T) {
			var restored []string
			selected := ui.NewSignal("")
			h := testkit.New(t, func() {
				tabs.Tabs(selected, []tabs.Item(nil), tabs.Options{
					Overflow: tabs.TabOverflowCompress,
					Search: &tabs.TabSearchOptions{
						Label: prop.Str("Search tabs"),
						RecentlyClosed: func() []tabs.TabSearchEntry {
							return []tabs.TabSearchEntry{
								{ID: "", Label: "Untitled Scratchpad", Subtitle: "scratch"},
							}
						},
						OnRestoreClosed: func(id string) {
							restored = append(restored, id)
						},
					},
				})
			}, testkit.WithSize(640, 380), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			trigger, ok := h.AccessByRole(ui.RoleButton, "Search tabs")
			if !ok {
				t.Fatal("missing Search tabs trigger")
			}
			clickAccess(h, trigger)
			h.Frame()

			dlg, ok := h.AccessByRole(ui.RoleDialog, "Search tabs")
			if !ok {
				t.Fatal("search dialog not open")
			}

			if action == "click" {
				row, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "Untitled Scratchpad")
				if !ok || row.Disabled {
					t.Fatalf("expected enabled Untitled Scratchpad row: ok=%v info=%+v", ok, row)
				}
				clickAccess(h, row)
			} else {
				h.Key(0, ui.KeyEnter)
			}
			h.Frame()

			if !slices.Equal(restored, []string{""}) {
				t.Fatalf("%s on empty-ID recent entry restored %v, want [\"\"]", action, restored)
			}
			if _, ok := h.AccessByRole(ui.RoleDialog, "Search tabs"); ok {
				t.Fatalf("popover remained open after %s restore of empty-ID recent entry", action)
			}
		})
	}
}

func TestTabsSearchRecentRowDisabledWithoutRestoreCallback(t *testing.T) {
	selected := ui.NewSignal("a")
	h := testkit.New(t, func() {
		tabs.Tabs(selected, []tabs.Item{{ID: "a", Label: "Alpha"}}, tabs.Options{
			Overflow: tabs.TabOverflowCompress,
			Search: &tabs.TabSearchOptions{
				Label: prop.Str("Search tabs"),
				RecentlyClosed: func() []tabs.TabSearchEntry {
					return []tabs.TabSearchEntry{
						{ID: "old-1", Label: "Archived Doc", Subtitle: "docs/archive.md"},
					}
				},
			},
		})
	}, testkit.WithSize(640, 380), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	trigger, ok := h.AccessByRole(ui.RoleButton, "Search tabs")
	if !ok {
		t.Fatal("missing Search tabs trigger")
	}
	clickAccess(h, trigger)
	h.Frame()

	dlg, ok := h.AccessByRole(ui.RoleDialog, "Search tabs")
	if !ok {
		t.Fatal("search dialog not open")
	}
	row, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "Archived Doc")
	if !ok {
		t.Fatal("missing Archived Doc recent row")
	}
	if !row.Disabled {
		t.Fatalf("recent row without OnRestoreClosed must be disabled in access tree: %+v", row)
	}
	clickAccess(h, row)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleDialog, "Search tabs"); !ok {
		t.Fatal("clicking disabled recent row without OnRestoreClosed dismissed popover")
	}
}
