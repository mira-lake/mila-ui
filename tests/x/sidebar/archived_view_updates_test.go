package sidebar_test

import (
	"bytes"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func TestArchivedHoldDeletesOnlyPressedSession(t *testing.T) {
	var state sidebar.ArchivedSessionsState
	t.Cleanup(state.Close)
	entries := []sidebar.ArchivedSession{
		{ID: "a", Title: "First", ProjectLabel: "Notes", ArchivedAtOrder: 2},
		{ID: "b", Title: "Second", ProjectLabel: "Notes", ArchivedAtOrder: 1},
	}
	var deleted []string
	h := testkit.New(t, func() {
		sidebar.ArchivedSessionsView(&state, func() []sidebar.ArchivedSession { return entries }, sidebar.ArchivedSessionsOptions{
			DeleteHold: 400 * time.Millisecond,
			OnDelete:   func(ids []string) { deleted = append(deleted, ids...) },
		})
	}, testkit.WithSize(1024, 640), testkit.WithReduceMotion(true))
	row := h.MustFind("Second")
	for _, button := range h.AccessAll() {
		pt := button.Bounds.Center()
		if button.Role != ui.RoleButton || button.Name != "长按彻底删除" || pt.Y < row.Y || pt.Y > row.Y+row.H {
			continue
		}
		h.Press(pt, 0)
		h.Advance(300 * time.Millisecond)
		h.Release(pt)
		if len(deleted) != 0 {
			t.Fatalf("early release deleted %v", deleted)
		}
		h.Press(pt, 0)
		h.Advance(400 * time.Millisecond)
		h.Release(pt)
		if !slices.Equal(deleted, []string{"b"}) {
			t.Fatalf("deleted %v, want [b]", deleted)
		}
		return
	}
	t.Fatal("missing delete button for second session")
}

func TestArchivedHoldAcrossEqualSources(t *testing.T) {
	for _, tc := range []struct {
		mode  sidebar.ArchivedSessionsMode
		label string
	}{
		{sidebar.ArchivedSessionsDefault, "长按彻底删除"},
		{sidebar.ArchivedSessionsMoveToRecycleBin, "长按移入回收站"},
	} {
		for _, input := range []string{"pointer", "Space"} {
			t.Run(tc.label+"/"+input, func(t *testing.T) {
				var state sidebar.ArchivedSessionsState
				t.Cleanup(state.Close)
				mounted := ui.NewSignal(true)
				entries := []sidebar.ArchivedSession{{ID: "a", Title: "Plan", ProjectLabel: "Notes"}}
				var data hostChanges
				source := "A"
				var calls []string
				h := testkit.New(t, func() {
					ui.Show(mounted.Get, func() {
						sidebar.ArchivedSessionsView(&state, func() []sidebar.ArchivedSession {
							data.track()
							return entries
						}, sidebar.ArchivedSessionsOptions{
							Mode:       tc.mode,
							DeleteHold: 400 * time.Millisecond,
							OnDelete: func(ids []string) {
								if !slices.Equal(ids, []string{"a"}) {
									t.Errorf("unexpected removal IDs %v", ids)
								}
								calls = append(calls, source)
							},
						})
					})
				}, testkit.WithSize(1024, 640), testkit.WithReduceMotion(true))

				start := func() func() {
					t.Helper()
					pt := h.MustAccessByRole(ui.RoleButton, tc.label).Bounds.Center()
					if input == "Space" {
						for i := 0; i < 16 && !h.Focused(tc.label); i++ {
							h.Key(0, ui.KeyTab)
						}
						if !h.Focused(tc.label) {
							t.Fatal("hold button unreachable by Tab")
						}
						h.KeyPress(0, ui.KeySpace)
					} else {
						h.Press(pt, 0)
					}
					h.Advance(100 * time.Millisecond)
					if h.Timers() == 0 {
						t.Fatal("hold did not start")
					}
					return func() {
						if input == "Space" {
							h.KeyRelease(0, ui.KeySpace)
						} else {
							h.Release(pt)
						}
					}
				}
				release := start()
				state.DismissTransient()
				source = "B"
				entries = slices.Clone(entries)
				data.publish()
				h.Frame()
				h.Advance(500 * time.Millisecond)
				release()
				if len(calls) != 0 {
					t.Fatalf("previous hold reached %v", calls)
				}
				release = start()
				h.Advance(500 * time.Millisecond)
				release()
				if !slices.Equal(calls, []string{"B"}) {
					t.Fatalf("fresh hold reached %v", calls)
				}
				release = start()
				h.AssertCleanUnmount(mounted)
				release()
				mounted.Set(true)
				h.Frame()
				if input == "Space" {
					// Do not tab through search here. A pending caret blink is
					// independent of the hold deadline checked below.
					h.MustFocus(tc.label)
				}
				release = start()
				state.Close()
				h.SettleFrames(4)
				if delay, pending := h.NextTimer(); pending {
					_, present := h.AccessByRole(ui.RoleButton, tc.label)
					t.Fatalf("Close left %d timers, next in %v, button present=%v", h.Timers(), delay, present)
				}
				h.Advance(500 * time.Millisecond)
				release()
				if !slices.Equal(calls, []string{"B"}) {
					t.Fatalf("removal survived teardown: %v", calls)
				}
				h.AssertCleanUnmount(mounted)
			})
		}
	}
}

func TestArchivedBatchSourceBoundary(t *testing.T) {
	for _, tc := range []struct {
		selectA, titleB string
	}{
		{"选择 Plan", "Changed"},
		{"选择 Notes", "Plan"},
	} {
		t.Run(tc.selectA, func(t *testing.T) {
			state := sidebar.ArchivedSessionsState{Query: "Notes", BatchMode: true}
			t.Cleanup(state.Close)
			mounted, disabled := ui.NewSignal(true), ui.NewSignal(false)
			entries := []sidebar.ArchivedSession{
				{ID: "a", Title: "Plan", ProjectLabel: "Notes"},
				{ID: "b", Title: "Log", ProjectLabel: "Notes"},
			}
			var data hostChanges
			var restored, removed []string
			h := testkit.New(t, func() {
				ui.Show(mounted.Get, func() {
					sidebar.ArchivedSessionsView(&state, func() []sidebar.ArchivedSession {
						data.track()
						return entries
					}, sidebar.ArchivedSessionsOptions{
						OnRestore: func(ids []string, complete func(error)) { restored = append(restored, ids...); complete(nil) },
						OnDelete:  func(ids []string) { removed = append(removed, ids...) },
					}).Disabled(disabled)
				})
			}, testkit.WithSize(1024, 640), testkit.WithReduceMotion(true))
			h.MustClick(tc.selectA)
			// Ordinary refreshes, temporary disablement and unmount are not source switches.
			data.publish()
			h.Frame()
			state.Query = "note"
			state.Invalidate()
			h.Frame()
			state.Query = "Notes"
			state.Invalidate()
			h.Frame()
			disabled.Set(true)
			h.Frame()
			disabled.Set(false)
			h.Frame()
			h.AssertCleanUnmount(mounted)
			mounted.Set(true)
			h.Frame()
			restore := h.MustFind("恢复")
			remove := h.MustFind("彻底删除")
			state.DismissTransient()
			entries = slices.Clone(entries)
			entries[0].Title = tc.titleB
			data.publish()
			h.SettleFrames(4)
			if state.Query != "Notes" || !state.BatchMode {
				t.Fatal("dismissal changed search or batch mode")
			}
			h.ClickRect(remove)
			if _, ok := h.AccessByRole(ui.RoleAlertDialog, ""); ok {
				t.Fatal("previous selection opened a removal dialog")
			}
			h.ClickRect(restore)
			if len(restored)+len(removed) != 0 {
				t.Fatalf("stale batch restore=%v remove=%v", restored, removed)
			}
			h.MustClick("选择 " + tc.titleB)
			h.MustClick("恢复")
			h.MustClick("选择 Log")
			h.MustClick("彻底删除")
			h.MustClick("彻底删除 (1)")
			if !slices.Equal(restored, []string{"a"}) || !slices.Equal(removed, []string{"b"}) {
				t.Fatalf("new batch restore=%v remove=%v", restored, removed)
			}
			h.AssertCleanUnmount(mounted)
		})
	}
}

func TestArchivedPressKeepsOriginalTargets(t *testing.T) {
	for _, tc := range []struct {
		label, change string
	}{
		{"恢复该组全部", "add"},
		{"恢复该组全部", "replace"},
		{"恢复该组全部", "switch"},
		{"恢复", "single"},
		{"恢复", "add"},
		{"恢复", "replace"},
		{"恢复", "switch"},
		{"彻底删除", "add"},
	} {
		t.Run(tc.label+"/"+tc.change, func(t *testing.T) {
			batch := tc.label != "恢复该组全部" && tc.change != "single"
			state := sidebar.ArchivedSessionsState{BatchMode: batch}
			t.Cleanup(state.Close)
			var data hostChanges
			entries := []sidebar.ArchivedSession{{ID: "a", Title: "Plan", ProjectLabel: "Notes"}}
			var calls [][]string
			h := testkit.New(t, func() {
				sidebar.ArchivedSessionsView(&state, func() []sidebar.ArchivedSession {
					data.track()
					return entries
				}, sidebar.ArchivedSessionsOptions{
					RestoreUndo: 150 * time.Millisecond,
					OnRestore: func(ids []string, done func(error)) {
						calls = append(calls, ids)
						done(nil)
					},
					OnDelete: func(ids []string) { calls = append(calls, ids) },
				})
			}, testkit.WithSize(1024, 640), testkit.WithReduceMotion(true))
			if batch {
				h.MustClick("选择 Notes")
			}
			pt := h.MustAccessByRole(ui.RoleButton, tc.label).Bounds.Center()
			h.Press(pt, 0)
			switch tc.change {
			case "add":
				entries = append(entries, sidebar.ArchivedSession{ID: "b", Title: "Log", ProjectLabel: "Notes"})
			case "replace":
				entries[0].Title = "New"
			case "switch", "single":
				state.DismissTransient()
				entries = slices.Clone(entries)
			}
			data.publish()
			h.Frame()
			h.Release(pt)
			h.Advance(300 * time.Millisecond)
			if _, ok := h.AccessByRole(ui.RoleAlertDialog, ""); ok || len(calls) != 0 {
				t.Fatalf("changed targets accepted a stale press: dialog=%t calls=%v", ok, calls)
			}

			if batch && tc.change == "switch" {
				h.MustClick("选择 Notes")
			}
			pt = h.MustAccessByRole(ui.RoleButton, tc.label).Bounds.Center()
			h.Press(pt, 0)
			// Keep the pressed row in place under the pointer.
			entries = append(entries, sidebar.ArchivedSession{ID: "other", Title: "Unrelated", ProjectLabel: "Other", ArchivedAtOrder: -1})
			data.publish()
			h.Frame()
			h.Release(pt)
			h.Advance(300 * time.Millisecond)
			want := []string{"a"}
			if tc.change == "add" {
				want = append(want, "b")
			}
			if tc.label == "彻底删除" {
				entries = append(entries, sidebar.ArchivedSession{ID: "c", Title: "Later", ProjectLabel: "Notes"})
				data.publish()
				h.Frame()
				h.MustClick("彻底删除 (2)")
			}
			if len(calls) != 1 || !slices.Equal(calls[0], want) {
				t.Fatalf("press across a refresh submitted %v, want %v", calls, want)
			}
		})
	}
}

func TestArchivedRefreshPreservesDisclosure(t *testing.T) {
	var state sidebar.ArchivedSessionsState
	t.Cleanup(state.Close)
	entries := []sidebar.ArchivedSession{{ID: "a", Title: "Plan", ProjectLabel: "Notes"}}
	h := testkit.New(t, func() {
		sidebar.ArchivedSessionsView(&state, func() []sidebar.ArchivedSession { return entries }, sidebar.ArchivedSessionsOptions{})
	}, testkit.WithSize(1024, 640), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	h.MustFind("Plan")
	h.ClickRect(h.MustAccessByRole(ui.RoleDisclosure, "Collapse Notes").Bounds)
	state.DismissTransient()
	entries = append(entries, sidebar.ArchivedSession{ID: "b", Title: "Log", ProjectLabel: "Other"})
	state.Invalidate()
	h.Frame()
	h.MustAccessByRole(ui.RoleDisclosure, "Expand Notes")
	h.MustFind("Log")
	state.Query = "Plan"
	state.Invalidate()
	h.Frame()
	h.MustAccessByRole(ui.RoleDisclosure, "Collapse Notes")
	h.MustFind("Plan")
}

func archivedRefreshView(t testing.TB, hidden int) (*testkit.Harness, *sidebar.ArchivedSessionsState, []sidebar.ArchivedSession) {
	t.Helper()
	state := &sidebar.ArchivedSessionsState{Query: "note"}
	t.Cleanup(state.Close)
	entries := []sidebar.ArchivedSession{
		{ID: "a", Title: "Plan", ProjectLabel: "Notes", Worktree: "main", Node: "Local"},
		{ID: "b", Title: "Log", ProjectLabel: "Notes"},
		{ID: "c", Title: "Draft", ProjectLabel: "Notes"},
	}
	for i := range hidden {
		entries = append(entries, sidebar.ArchivedSession{ID: strconv.Itoa(i), ProjectLabel: "Other"})
	}
	h := testkit.New(t, func() {
		sidebar.ArchivedSessionsView(state, func() []sidebar.ArchivedSession { return entries }, sidebar.ArchivedSessionsOptions{})
	}, testkit.WithSize(1024, 640), testkit.WithReduceMotion(true))
	testkit.Settle(t, h, 120)
	return h, state, entries
}

func TestArchivedRefreshRetainsUnchangedCells(t *testing.T) {
	h, state, entries := archivedRefreshView(t, 1)
	refresh := func(query string) int {
		before := h.Stats().Made
		state.Query = query
		state.Invalidate()
		h.Frame()
		return h.Stats().Made - before
	}
	for _, q := range []string{"note", " NOTE ", "notes"} {
		if made := refresh(q); made != 0 {
			t.Errorf("unchanged visible cells for %q created %d nodes", q, made)
		}
	}
	entries[0].Title = "Updated"
	if made := refresh("notes"); made > 3 {
		t.Errorf("one new session label created %d nodes", made)
	}
	h.MustFind("Updated")
	if h.HasText("Plan") {
		t.Fatal("old title survived an in-place edit")
	}
	before := h.Image()
	entries[0].ProviderIcon = icons.Terminal()
	if made := refresh("notes"); made > 3 || bytes.Equal(before.Pix, h.Image().Pix) {
		t.Errorf("provider icon update created %d nodes or left the image unchanged", made)
	}
	h.SetMode(theme.AppearanceDark)
	if !h.AreaHasColor(h.MustFind("Updated"), h.Tokens().Peek().Text.Primary, 15) {
		t.Error("retained label did not adopt dark theme text")
	}
	refresh("Other")
	h.MustFind("Other")
	if h.HasText("Updated") {
		t.Fatal("filter did not remove the updated session")
	}
	testkit.Settle(t, h, 120)
	h.AssertZeroIdleRepaints(100)
}

func BenchmarkArchivedRefresh(b *testing.B) {
	for _, kind := range []string{"equivalent", "query"} {
		b.Run(kind, func(b *testing.B) {
			h, state, _ := archivedRefreshView(b, 1000)
			before := h.Stats().Made
			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				if kind == "query" {
					state.Query = []string{"notes", "note"}[i%2]
				}
				state.Invalidate()
				h.Frame()
			}
			b.StopTimer()
			b.ReportMetric(float64(h.Stats().Made-before)/float64(b.N), "nodes/op")
		})
	}
}
