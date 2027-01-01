package sidebar_test

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func TestArchivedRestoreDuringTemporaryDisable(t *testing.T) {
	for _, tc := range []struct {
		button, name string
	}{
		{"恢复", "Plan"},
		{"恢复该组全部", "Notes"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state sidebar.ArchivedSessionsState
			t.Cleanup(state.Close)
			disabled, mounted := ui.NewSignal(false), ui.NewSignal(true)
			var receipts []func(error)
			h := testkit.New(t, func() {
				ui.Show(mounted.Get, func() {
					sidebar.ArchivedSessionsView(&state, []sidebar.ArchivedSession{
						{ID: "a", Title: "Plan", ProjectLabel: "Notes"},
					}, sidebar.ArchivedSessionsOptions{
						RestoreUndo: 200 * time.Millisecond,
						DeleteHold:  400 * time.Millisecond,
						OnDelete:    func([]string) { t.Error("disabled hold submitted") },
						OnRestore: func(ids []string, done func(error)) {
							if !slices.Equal(ids, []string{"a"}) {
								t.Errorf("restore IDs = %v", ids)
							}
							receipts = append(receipts, done)
						},
					}).Disabled(disabled)
				})
			}, testkit.WithSize(1024, 640), testkit.WithReduceMotion(true))
			setDisabled := func(on bool) {
				disabled.Set(on)
				h.SettleFrames(3)
			}
			pt := h.MustAccessByRole(ui.RoleButton, "长按彻底删除").Bounds.Center()
			h.Press(pt, 0)
			h.Advance(100 * time.Millisecond)
			setDisabled(true)
			setDisabled(false)
			h.Advance(500 * time.Millisecond)
			h.Release(pt)
			h.MustClick(tc.button)
			h.MustFind("撤销恢复 · " + tc.name)
			setDisabled(true)
			setDisabled(false)
			h.Advance(300 * time.Millisecond)
			if len(receipts) != 1 {
				t.Fatalf("temporary disable must not cancel pending restore: receipts=%d", len(receipts))
			}
			// Finish that first receipt and settle back to Idle before testing busy/failure receipts.
			receipts[0](nil)
			h.Advance(time.Second)
			h.MustFind(tc.button)
			receipts = nil

			busy := "正在恢复 · " + tc.name
			failure := "恢复失败，重试 · " + tc.name
			start := func(label string) func(error) {
				t.Helper()
				before := len(receipts)
				h.MustClick(label)
				h.Advance(300 * time.Millisecond)
				h.MustFind(busy)
				if len(receipts) != before+1 {
					t.Fatalf("restore requests = %d, want %d", len(receipts), before+1)
				}
				return receipts[before]
			}
			first := start(tc.button)
			setDisabled(true)
			h.MustFind(busy)
			setDisabled(false)
			h.ClickRect(h.MustFind(busy))
			h.Advance(300 * time.Millisecond)
			if len(receipts) != 1 {
				t.Fatal("re-enabling allowed a second pending restore")
			}
			rejected := errors.New("rejected")
			first(rejected)
			h.Frame()
			h.MustFind(failure)
			setDisabled(true)
			setDisabled(false)
			first(nil)
			h.Frame()
			retry := start(failure)
			setDisabled(true)
			retry(rejected)
			h.Frame()
			h.MustFind(failure)
			setDisabled(false)
			last := start(failure)
			first(nil)
			retry(nil)
			h.Frame()
			h.MustFind(busy)
			setDisabled(true)
			last(nil)
			last(rejected)
			h.Frame()
			h.MustFind("已恢复 · " + tc.name)
			setDisabled(false)
			h.MustFind("已恢复 · " + tc.name)
			h.Advance(time.Second)
			h.MustFind(tc.button)
			h.AssertCleanUnmount(mounted)
		})
	}
}

func TestArchivedRetiringMountCannotRepublish(t *testing.T) {
	for _, firstOut := range []string{"old", "new"} {
		t.Run(firstOut, func(t *testing.T) {
			var state sidebar.ArchivedSessionsState
			t.Cleanup(state.Close)
			old, current := ui.NewSignal(true), ui.NewSignal(false)
			title := ui.NewSignal("Old")
			h := testkit.New(t, func() {
				ui.Row().Style(style.Size(style.Fill, style.Fill)).Children(func() {
					ui.Box().Style(style.Width(720), style.Height(style.Fill)).Children(func() {
						ui.Show(old.Get, func() {
							sidebar.ArchivedSessionsView(&state, func() []sidebar.ArchivedSession {
								return []sidebar.ArchivedSession{{ID: "a", Title: title.Get(), ProjectLabel: "Notes"}}
							}, sidebar.ArchivedSessionsOptions{OnDelete: func([]string) { t.Error("retired removal") }})
						})
					})
					ui.Box().Style(style.Width(720), style.Height(style.Fill)).Children(func() {
						ui.Show(current.Get, func() {
							sidebar.ArchivedSessionsView(&state, []sidebar.ArchivedSession{
								{ID: "a", Title: "New", ProjectLabel: "Notes"},
							}, sidebar.ArchivedSessionsOptions{})
						})
					})
				})
			}, testkit.WithSize(1440, 540), testkit.WithReduceMotion(true))
			h.MustFind("Old")
			current.Set(true)
			h.Frame()
			h.MustFind("New")
			if firstOut == "new" {
				current.Set(false)
				h.Frame()
			}
			title.Set("Late update")
			h.Frame()
			if h.HasText("Late update") {
				t.Fatal("retiring mount replaced the current projection")
			}
			old.Set(false)
			h.Frame()
			if firstOut == "old" {
				h.MustFind("New")
			}
			h.AssertCleanUnmount(current)
		})
	}
}

func TestArchivedSessionsViewRejectedRestoreStaysRetryable(t *testing.T) {
	var state sidebar.ArchivedSessionsState
	t.Cleanup(state.Close)
	calls := 0
	h := testkit.New(t, func() {
		sidebar.ArchivedSessionsView(&state, []sidebar.ArchivedSession{
			{ID: "a", Title: "Plan", ProjectLabel: "Notes"},
		}, sidebar.ArchivedSessionsOptions{
			RestoreUndo: 100 * time.Millisecond,
			OnRestore:   func(_ []string, complete func(error)) { calls++; complete(errors.New("rejected")) },
		})
	}, testkit.WithSize(960, 540), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	for attempt := 1; attempt <= 2; attempt++ {
		if attempt == 1 {
			h.MustClick("Restore")
		} else {
			h.MustClick("Restore failed, retry · Plan")
		}
		h.Advance(150 * time.Millisecond)
		h.Frame()
		if calls != attempt {
			t.Fatalf("restore calls = %d, want %d", calls, attempt)
		}
		if _, ok := h.Find("Restored · Plan"); ok {
			t.Fatal("a rejected restore showed success")
		}
	}
}

func TestArchivedSessionsViewRestoreReceipts(t *testing.T) {
	var state sidebar.ArchivedSessionsState
	t.Cleanup(state.Close)
	mounted := ui.NewSignal(true)
	entries := ui.NewSignalFunc([]sidebar.ArchivedSession{
		{ID: "a", Title: "Plan", ProjectLabel: "Notes"},
	}, slices.Equal[[]sidebar.ArchivedSession])
	var receipts []func(error)
	h := testkit.New(t, func() {
		ui.Show(mounted.Get, func() {
			sidebar.ArchivedSessionsView(&state, entries, sidebar.ArchivedSessionsOptions{
				Mode:        sidebar.ArchivedSessionsRecycleBin,
				RestoreUndo: 150 * time.Millisecond,
				OnRestore: func(ids []string, complete func(error)) {
					if !slices.Equal(ids, []string{"a"}) {
						t.Errorf("restore IDs = %v", ids)
					}
					receipts = append(receipts, complete)
				},
			})
		})
	}, testkit.WithSize(960, 540), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	start := func(label string) func(error) {
		t.Helper()
		before := len(receipts)
		h.MustClick(label)
		h.MustFind("Undo restore · Plan")
		h.Advance(200 * time.Millisecond)
		h.Frame()
		if len(receipts) != before+1 {
			t.Fatalf("restore attempts = %d, want %d", len(receipts), before+1)
		}
		h.MustFind("Restoring · Plan")
		return receipts[before]
	}

	// Escape does not cancel a pending restore; only a second activation cancels it.
	h.MustClick("Restore")
	h.Key(0, ui.KeyEscape)
	h.MustFind("Undo restore · Plan")
	h.MustClick("Undo restore · Plan")
	h.Advance(time.Second)
	if len(receipts) != 0 {
		t.Fatal("second activation did not cancel restore")
	}
	h.MustClick("Restore")
	h.Key(0, ui.KeyEscape)
	h.Advance(200 * time.Millisecond)
	if len(receipts) != 1 {
		t.Fatalf("Escape canceled pending restore: receipts=%d", len(receipts))
	}
	receipts[0](nil)
	h.Advance(time.Second)
	h.MustFind("Restore")
	_ = h.Announcements()
	receipts = nil

	first := start("Restore")
	h.ClickRect(h.MustFind("Restoring · Plan"))
	h.Advance(5 * time.Second)
	if len(receipts) != 1 || slices.Contains(h.Announcements(), "Restored · Plan") {
		t.Fatal("time or repeated activation completed or repeated a pending request")
	}
	h.MustFind("Restoring · Plan")
	rejected := errors.New("rejected")
	first(rejected)
	first(nil)
	h.Frame()
	retry := start("Restore failed, retry · Plan")
	first(nil)
	h.Frame()
	h.MustFind("Restoring · Plan")
	retry(nil)
	retry(rejected)
	h.Frame()
	h.MustFind("Restored · Plan")
	if !slices.Contains(h.Announcements(), "Restored · Plan") {
		t.Fatal("missing success announcement")
	}
	h.Advance(time.Second)
	h.MustFind("Restore")
	testkit.Settle(t, h, 120)
	h.AssertZeroIdleRepaints(100)

	dismissed := start("Restore")
	state.DismissTransient()
	h.Frame()
	replaced := start("Restore")
	dismissed(nil)
	h.Frame()
	h.MustFind("Restoring · Plan")
	original := entries.Peek()
	entries.Set([]sidebar.ArchivedSession{{ID: "a", Title: "New", ProjectLabel: "Notes"}})
	h.Frame()
	replaced(nil)
	h.Frame()
	h.MustFind("Restore")
	if _, ok := h.Find("Restored · New"); ok {
		t.Fatal("a replacement inherited a receipt")
	}
	entries.Set(original)
	h.Frame()
	unmounted := start("Restore")
	h.AssertCleanUnmount(mounted)
	mounted.Set(true)
	h.Frame()
	// Same-source unmount preserves the in-flight restore until explicit dismissal.
	h.MustFind("Restoring · Plan")
	state.DismissTransient()
	h.Frame()
	current := start("Restore")
	unmounted(nil)
	h.Frame()
	h.MustFind("Restoring · Plan")
	state.Close()
	current(nil)
	h.Frame()
	if slices.Contains(h.Announcements(), "Restored · Plan") {
		t.Fatal("stale success announced after dismissal or close")
	}
	h.AssertCleanUnmount(mounted)
}

func TestArchivedSessionsViewAsyncGroupAndBatchRestore(t *testing.T) {
	var state sidebar.ArchivedSessionsState
	t.Cleanup(state.Close)
	entries := ui.NewSignalFunc([]sidebar.ArchivedSession{
		{ID: "a", Title: "Plan", ProjectLabel: "Notes"},
		{ID: "b", Title: "Log", ProjectLabel: "Notes"},
	}, slices.Equal[[]sidebar.ArchivedSession])
	var calls [][]string
	var complete func(error)
	h := testkit.New(t, func() {
		sidebar.ArchivedSessionsView(&state, entries, sidebar.ArchivedSessionsOptions{
			Mode:        sidebar.ArchivedSessionsMoveToRecycleBin,
			RestoreUndo: 100 * time.Millisecond,
			OnRestore: func(ids []string, done func(error)) {
				slices.Sort(ids)
				calls = append(calls, ids)
				complete = done
			},
		})
	}, testkit.WithSize(960, 540), testkit.WithReduceMotion(true))

	group := func(label string) func(error) {
		t.Helper()
		before := len(calls)
		h.MustClick(label)
		h.Advance(150 * time.Millisecond)
		h.Frame()
		h.MustFind("正在恢复 · Notes")
		if len(calls) != before+1 || !slices.Equal(calls[before], []string{"a", "b"}) {
			t.Fatalf("group restore calls = %v", calls)
		}
		return complete
	}
	partial := errors.New("one session failed")
	group("恢复该组全部")(partial)
	h.Frame()
	filtered := group("恢复失败，重试 · Notes")
	state.Query = "Plan"
	state.Invalidate()
	h.Frame()
	filtered(nil)
	h.Frame()
	h.MustFind("已恢复 · Notes")
	h.Advance(700 * time.Millisecond)
	h.MustFind("恢复该组全部")
	state.Query = ""
	state.Invalidate()
	h.Frame()
	_ = h.Announcements()
	changed := group("恢复该组全部")
	all := entries.Peek()
	entries.Set(all[1:])
	h.Frame()
	changed(partial)
	h.Frame()
	h.MustFind("恢复该组全部")
	if slices.Contains(h.Announcements(), "已恢复 · Notes") {
		t.Fatal("group announced stale or partial success")
	}
	entries.Set(all)
	h.Frame()
	h.MustClick("批量管理")
	h.MustClick("选择 Notes")
	h.MustClick("恢复")
	if len(calls) != 4 || !slices.Equal(calls[3], []string{"a", "b"}) {
		t.Fatalf("batch restore calls = %v", calls)
	}
	entries.Set(all[1:])
	h.Frame()
	_ = h.Announcements()
	complete(partial)
	complete(partial)
	h.Frame()
	if got := h.Announcements(); !slices.Equal(got, []string{"恢复失败，重试"}) {
		t.Errorf("batch failure announcements = %v", got)
	}
	if h.HasText("Plan") || !h.HasText("Log") {
		t.Fatal("batch feedback did not follow the host list")
	}
	h.MustClick("选择 Log")
	h.MustClick("恢复")
	if len(calls) != 5 || !slices.Equal(calls[4], []string{"b"}) {
		t.Fatalf("batch retry calls = %v", calls)
	}
	state.DismissTransient()
	complete(partial)
	h.Frame()
	if slices.Contains(h.Announcements(), "恢复失败，重试") {
		t.Fatal("dismissed batch announced failure")
	}
	h.MustClick("选择 Log")
	h.MustClick("恢复")
	complete(nil)
	entries.Set(nil)
	h.Frame()
	h.MustFind("暂无已归档会话")
	h.MustFind("归档的会话会显示在这里。")
}

func TestArchivedGroupIdentityRestore(t *testing.T) {
	for _, tc := range []struct {
		group   string
		entries []sidebar.ArchivedSession
	}{
		{"Team", []sidebar.ArchivedSession{
			{ID: "a", Title: "Plan", ProjectID: "default", ProjectLabel: "Team"},
			{ID: "b", Title: "Log", ProjectLabel: "default"},
			{ID: "c", Title: "Draft"},
		}},
		{"Studio", []sidebar.ArchivedSession{
			{ID: "a", Title: "Plan", ProjectID: "core", ProjectLabel: "Studio"},
			{ID: "b", Title: "Log", ProjectLabel: "core"},
		}},
		{"dev", []sidebar.ArchivedSession{
			{ID: "a", Title: "Plan", ProjectID: "core", WorktreeID: "main", Worktree: "dev"},
			{ID: "b", Title: "Log", ProjectID: "core", Worktree: "main"},
		}},
	} {
		t.Run(tc.group, func(t *testing.T) {
			var state sidebar.ArchivedSessionsState
			t.Cleanup(state.Close)
			entries := ui.NewSignalFunc(tc.entries, slices.Equal[[]sidebar.ArchivedSession])
			var receipts []func(error)
			h := testkit.New(t, func() {
				sidebar.ArchivedSessionsView(&state, entries, sidebar.ArchivedSessionsOptions{
					Mode:        sidebar.ArchivedSessionsRecycleBin,
					RestoreUndo: 150 * time.Millisecond,
					OnRestore: func(ids []string, done func(error)) {
						if !slices.Equal(ids, []string{"a"}) {
							t.Fatalf("restoring %q submitted %v, want only [a]", tc.group, ids)
						}
						receipts = append(receipts, done)
					},
				})
			}, testkit.WithSize(1024, 640), testkit.WithReduceMotion(true))
			start := func() func(error) {
				t.Helper()
				before := len(receipts)
				pt := h.MustFind("恢复该组全部").Center()
				pt.Y = h.MustFind(tc.group).Center().Y
				h.ClickAt(pt)
				h.Advance(200 * time.Millisecond)
				h.Frame()
				h.MustFind("正在恢复 · " + tc.group)
				if len(receipts) != before+1 {
					t.Fatalf("group callbacks = %d, want %d", len(receipts), before+1)
				}
				return receipts[before]
			}
			old := start()
			// Filtering does not cancel or reset an active group restore.
			state.Query = "Log"
			state.Invalidate()
			h.Frame()
			state.Query = ""
			state.Invalidate()
			h.Frame()
			h.MustFind("正在恢复 · " + tc.group)
			// DismissTransient invalidates the in-flight attempt so a fresh attempt isolates stale receipts.
			state.DismissTransient()
			h.Frame()
			replaced := start()
			old(nil)
			h.Frame()
			h.MustFind("正在恢复 · " + tc.group)
			// Removing the captured member invalidates the active group restore.
			entries.Set(tc.entries[1:])
			h.Frame()
			entries.Set(tc.entries)
			h.Frame()
			current := start()
			replaced(nil)
			h.Frame()
			h.MustFind("正在恢复 · " + tc.group)
			current(nil)
			h.Frame()
			h.MustFind("已恢复 · " + tc.group)
		})
	}
}

func TestArchivedRowRestoreSurvivesCollapseFilterAndRemountUndo(t *testing.T) {
	t.Run("collapse-and-filter-still-commit", func(t *testing.T) {
		for _, mode := range []string{"collapse", "filter"} {
			t.Run(mode, func(t *testing.T) {
				var state sidebar.ArchivedSessionsState
				t.Cleanup(state.Close)
				entries := ui.NewSignalFunc([]sidebar.ArchivedSession{
					{ID: "a", Title: "Plan", ProjectID: "p1", ProjectLabel: "Notes", ArchivedAtOrder: 2},
					{ID: "b", Title: "Log", ProjectID: "p2", ProjectLabel: "Other", ArchivedAtOrder: 1},
				}, slices.Equal[[]sidebar.ArchivedSession])
				var restored []string
				h := testkit.New(t, func() {
					sidebar.ArchivedSessionsView(&state, entries, sidebar.ArchivedSessionsOptions{
						RestoreUndo: 200 * time.Millisecond,
						OnRestore: func(ids []string, complete func(error)) {
							restored = append(restored, ids...)
							entries.Set(slices.DeleteFunc(slices.Clone(entries.Peek()), func(e sidebar.ArchivedSession) bool {
								return slices.Contains(ids, e.ID)
							}))
							complete(nil)
						},
					})
				}, testkit.WithSize(1024, 640), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()

				h.MustClick("Restore")
				if mode == "collapse" {
					h.ClickRect(h.MustAccessByRole(ui.RoleDisclosure, "Collapse Notes").Bounds)
				} else {
					state.Query = "Other"
					state.Invalidate()
					h.Frame()
				}
				h.Advance(250 * time.Millisecond)
				if !slices.Equal(restored, []string{"a"}) {
					t.Fatalf("%s canceled single-row restore: restored=%v", mode, restored)
				}
				h.Advance(700 * time.Millisecond)
				if mode == "collapse" {
					if _, ok := h.AccessByRole(ui.RoleDisclosure, "Expand Notes"); ok {
						t.Fatal("empty collapsed project remained after restore")
					}
				} else {
					state.Query = ""
					state.Invalidate()
					h.Frame()
					if h.HasText("Plan") || !h.HasText("Log") {
						t.Fatal("clearing filter showed restored session again")
					}
				}
				h.AssertClean()
				h.AssertIdle()
			})
		}
	})

	t.Run("collapse-and-reexpand-allows-undo", func(t *testing.T) {
		var state sidebar.ArchivedSessionsState
		t.Cleanup(state.Close)
		entries := []sidebar.ArchivedSession{
			{ID: "a", Title: "Plan", ProjectID: "p1", ProjectLabel: "Notes", ArchivedAtOrder: 2},
		}
		var restored []string
		h := testkit.New(t, func() {
			sidebar.ArchivedSessionsView(&state, entries, sidebar.ArchivedSessionsOptions{
				RestoreUndo: 400 * time.Millisecond,
				OnRestore:   func(ids []string, complete func(error)) { restored = append(restored, ids...); complete(nil) },
			})
		}, testkit.WithSize(1024, 640), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		h.MustClick("Restore")
		h.Advance(100 * time.Millisecond)
		h.ClickRect(h.MustAccessByRole(ui.RoleDisclosure, "Collapse Notes").Bounds)
		h.Advance(100 * time.Millisecond)
		h.ClickRect(h.MustAccessByRole(ui.RoleDisclosure, "Expand Notes").Bounds)
		h.MustClick("Undo restore · Plan")
		h.Advance(600 * time.Millisecond)
		if len(restored) != 0 {
			t.Fatalf("undone restore after collapse/re-expand still fired: %v", restored)
		}
		h.AssertClean()
		h.AssertIdle()
	})
}

func TestArchivedViewWholeUnmountAndRemountCommit(t *testing.T) {
	for _, kind := range []string{"single", "group"} {
		t.Run(kind+"/unmount-commits", func(t *testing.T) {
			var state sidebar.ArchivedSessionsState
			t.Cleanup(state.Close)
			mounted := ui.NewSignal(true)
			entries := ui.NewSignalFunc([]sidebar.ArchivedSession{
				{ID: "a", Title: "Plan", ProjectID: "p1", ProjectLabel: "Notes", ArchivedAtOrder: 2},
				{ID: "b", Title: "Log", ProjectID: "p1", ProjectLabel: "Notes", ArchivedAtOrder: 1},
			}, slices.Equal[[]sidebar.ArchivedSession])
			var restored [][]string
			h := testkit.New(t, func() {
				ui.Show(mounted, func() {
					sidebar.ArchivedSessionsView(&state, entries, sidebar.ArchivedSessionsOptions{
						RestoreUndo: 300 * time.Millisecond,
						OnRestore: func(ids []string, complete func(error)) {
							restored = append(restored, slices.Clone(ids))
							entries.Set(slices.DeleteFunc(slices.Clone(entries.Peek()), func(e sidebar.ArchivedSession) bool {
								return slices.Contains(ids, e.ID)
							}))
							complete(nil)
						},
					})
				})
			}, testkit.WithSize(1024, 640), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			if kind == "single" {
				h.MustClick("Restore")
			} else {
				h.MustClick("Restore all in group")
			}
			h.MoveTo(ui.Point{X: 10, Y: 10})
			mounted.Set(false)
			h.Frame()
			h.Advance(350 * time.Millisecond)
			want := []string{"a"}
			if kind == "group" {
				want = []string{"a", "b"}
			}
			if len(restored) != 1 || !slices.Equal(restored[0], want) {
				t.Fatalf("%s whole-view unmount canceled restore: restored=%v want [%v]", kind, restored, want)
			}
			h.Advance(700 * time.Millisecond)
			mounted.Set(true)
			h.SettleFrames(4)
			if h.HasText("Plan") {
				t.Fatalf("%s remounted view still showed restored session", kind)
			}
			h.AssertClean()
			h.AssertIdle()
		})

		t.Run(kind+"/unmount-remount-same-source-resumes", func(t *testing.T) {
			var state sidebar.ArchivedSessionsState
			t.Cleanup(state.Close)
			mounted := ui.NewSignal(true)
			entries := []sidebar.ArchivedSession{
				{ID: "a", Title: "Plan", ProjectID: "p1", ProjectLabel: "Notes", ArchivedAtOrder: 2},
			}
			var restored []string
			h := testkit.New(t, func() {
				ui.Show(mounted, func() {
					sidebar.ArchivedSessionsView(&state, entries, sidebar.ArchivedSessionsOptions{
						RestoreUndo: 400 * time.Millisecond,
						OnRestore:   func(ids []string, complete func(error)) { restored = append(restored, ids...); complete(nil) },
					})
				})
			}, testkit.WithSize(1024, 640), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			if kind == "single" {
				h.MustClick("Restore")
			} else {
				h.MustClick("Restore all in group")
			}
			h.Advance(100 * time.Millisecond)
			mounted.Set(false)
			h.Frame()
			h.Advance(100 * time.Millisecond)
			mounted.Set(true)
			h.Frame()
			h.Advance(250 * time.Millisecond)
			if !slices.Equal(restored, []string{"a"}) {
				t.Fatalf("%s same-source remount canceled restore: restored=%v", kind, restored)
			}
			h.Advance(700 * time.Millisecond)
			h.AssertClean()
			h.AssertIdle()
		})
	}

	t.Run("unmount-explicit-source-switch-cancels", func(t *testing.T) {
		var state sidebar.ArchivedSessionsState
		t.Cleanup(state.Close)
		mounted := ui.NewSignal(true)
		entries := ui.NewSignalFunc([]sidebar.ArchivedSession{
			{ID: "a", Title: "Plan A", ProjectID: "p1", ProjectLabel: "Notes", ArchivedAtOrder: 2},
		}, slices.Equal[[]sidebar.ArchivedSession])
		var restored []string
		h := testkit.New(t, func() {
			ui.Show(mounted, func() {
				sidebar.ArchivedSessionsView(&state, entries, sidebar.ArchivedSessionsOptions{
					RestoreUndo: 300 * time.Millisecond,
					OnRestore:   func(ids []string, complete func(error)) { restored = append(restored, ids...); complete(nil) },
				})
			})
		}, testkit.WithSize(1024, 640), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		h.MustClick("Restore")
		h.MoveTo(ui.Point{X: 10, Y: 10})
		mounted.Set(false)
		h.Frame()
		state.DismissTransient()
		entries.Set([]sidebar.ArchivedSession{
			{ID: "a", Title: "Plan A", ProjectID: "p1", ProjectLabel: "Notes", ArchivedAtOrder: 2},
		})
		mounted.Set(true)
		h.Frame()
		h.Advance(400 * time.Millisecond)
		if len(restored) != 0 {
			t.Fatalf("explicit source switch during unmount still restored: %v", restored)
		}
		h.AssertClean()
		h.AssertIdle()
	})
}

func TestArchivedGroupRestoreSurvivesSearchAndReorder(t *testing.T) {
	for _, mode := range []string{"narrow", "empty", "reorder", "add-member", "delete-member", "edit-member"} {
		t.Run(mode, func(t *testing.T) {
			var state sidebar.ArchivedSessionsState
			t.Cleanup(state.Close)
			entries := ui.NewSignalFunc([]sidebar.ArchivedSession{
				{ID: "s1", Title: "Alpha task", ProjectID: "p1", ProjectLabel: "core", ArchivedAtOrder: 20},
				{ID: "s2", Title: "Beta task", ProjectID: "p1", ProjectLabel: "core", ArchivedAtOrder: 10},
			}, slices.Equal[[]sidebar.ArchivedSession])
			var restored [][]string
			h := testkit.New(t, func() {
				sidebar.ArchivedSessionsView(&state, entries, sidebar.ArchivedSessionsOptions{
					RestoreUndo: 300 * time.Millisecond,
					OnRestore: func(ids []string, complete func(error)) {
						restored = append(restored, slices.Clone(ids))
						complete(nil)
					},
				})
			}, testkit.WithSize(1024, 640), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			h.MustClick("Restore all in group")
			h.Advance(100 * time.Millisecond)
			switch mode {
			case "narrow":
				state.Query = "Alpha"
				state.Invalidate()
			case "empty":
				state.Query = "zzz-nomatch"
				state.Invalidate()
			case "reorder":
				entries.Set([]sidebar.ArchivedSession{
					{ID: "s2", Title: "Beta task", ProjectID: "p1", ProjectLabel: "core", ArchivedAtOrder: 10},
					{ID: "s1", Title: "Alpha task", ProjectID: "p1", ProjectLabel: "core", ArchivedAtOrder: 20},
				})
			case "add-member":
				entries.Set(append(slices.Clone(entries.Peek()), sidebar.ArchivedSession{
					ID: "s3", Title: "Gamma task", ProjectID: "p1", ProjectLabel: "core", ArchivedAtOrder: 30,
				}))
			case "delete-member":
				entries.Set(entries.Peek()[:1])
			case "edit-member":
				next := slices.Clone(entries.Peek())
				next[0].Title = "Alpha edited"
				entries.Set(next)
			}
			h.Frame()
			h.Advance(300 * time.Millisecond)

			switch mode {
			case "delete-member", "edit-member":
				if len(restored) != 0 {
					t.Fatalf("%s must cancel group restore, got %v", mode, restored)
				}
			default:
				if len(restored) != 1 || !slices.Equal(restored[0], []string{"s1", "s2"}) {
					t.Fatalf("%s group restore submitted %v, want [[s1 s2]]", mode, restored)
				}
			}
			h.Advance(700 * time.Millisecond)
			h.AssertClean()
			h.AssertIdle()
		})
	}
}

func TestArchivedScrollDoesNotLeakIdleRestoreStates(t *testing.T) {
	var state sidebar.ArchivedSessionsState
	t.Cleanup(state.Close)
	mounted := ui.NewSignal(true)
	entries := make([]sidebar.ArchivedSession, 500)
	for i := range entries {
		entries[i] = sidebar.ArchivedSession{
			ID:              fmt.Sprintf("s%03d", i),
			Title:           fmt.Sprintf("Session %03d", i),
			ProjectID:       "p1",
			ProjectLabel:    "core",
			ArchivedAtLabel: "1h ago",
			ArchivedAtOrder: int64(500 - i),
		}
	}
	h := testkit.New(t, func() {
		ui.Show(mounted, func() {
			sidebar.ArchivedSessionsView(&state, entries, sidebar.ArchivedSessionsOptions{
				RestoreUndo: 200 * time.Millisecond,
				OnRestore:   func(_ []string, complete func(error)) { complete(nil) },
			})
		})
	}, testkit.WithSize(1024, 640), testkit.WithReduceMotion(true))
	h.Frame()

	restoresLen := func() int {
		return reflect.ValueOf(&state).Elem().FieldByName("restores").Len()
	}
	initial := restoresLen()
	for range 50 {
		h.Scroll(ui.Point{X: 512, Y: 320}, 0, 200)
		h.Frame()
	}
	afterScroll := restoresLen()
	if afterScroll > initial*3 {
		t.Fatalf("idle restore states grew unboundedly while scrolling: initial=%d afterScroll=%d", initial, afterScroll)
	}
	mounted.Set(false)
	h.Frame()
	if afterUnmount := restoresLen(); afterUnmount != 0 {
		t.Fatalf("unmounting with no active restores left %d idle restore states", afterUnmount)
	}
	h.AssertClean()
	h.AssertIdle()
}

func TestArchivedCloseAfterRestoreReceipt(t *testing.T) {
	var state sidebar.ArchivedSessionsState
	t.Cleanup(state.Close)
	closed := false
	h := testkit.New(t, func() {
		c := ui.Current()
		sidebar.ArchivedSessionsView(&state, []sidebar.ArchivedSession{{ID: "a", Title: "Plan", ProjectID: "p", ProjectLabel: "Notes"}}, sidebar.ArchivedSessionsOptions{
			RestoreUndo: 200 * time.Millisecond,
			OnRestore: func(_ []string, done func(error)) {
				c.Post(func() {
					done(nil)
					state.Close()
					closed = true
				})
			},
		})
	}, testkit.WithSize(1024, 640), testkit.WithReduceMotion(true))
	h.MustClick("恢复该组全部")
	h.Advance(time.Second)
	h.Frame()
	if !closed {
		t.Fatal("missing posted receipt and close")
	}
	h.AssertClean()
	h.AssertIdle()
}

func TestArchivedGroupRetryPressKeepsOriginalTargets(t *testing.T) {
	for change, want := range map[string][]string{
		"add":     {"a", "b", "c"},
		"reorder": {"b", "a"},
		"filter":  {"a"},
		"edit":    {"a", "b"},
		"delete":  {"a"},
	} {
		t.Run(change, func(t *testing.T) {
			var state sidebar.ArchivedSessionsState
			t.Cleanup(state.Close)
			entries := ui.NewSignalFunc([]sidebar.ArchivedSession{
				{ID: "a", Title: "Plan", ProjectID: "p", ProjectLabel: "Notes"},
				{ID: "b", Title: "Log", ProjectID: "p", ProjectLabel: "Notes"},
			}, slices.Equal[[]sidebar.ArchivedSession])
			var calls [][]string
			h := testkit.New(t, func() {
				sidebar.ArchivedSessionsView(&state, entries, sidebar.ArchivedSessionsOptions{
					RestoreUndo: 200 * time.Millisecond,
					OnRestore: func(ids []string, done func(error)) {
						calls = append(calls, ids)
						done(errors.New("try again"))
					},
				})
			}, testkit.WithSize(1024, 640), testkit.WithReduceMotion(true))
			h.MustClick("恢复该组全部")
			h.Advance(300 * time.Millisecond)
			pt := h.MustAccessByRole(ui.RoleButton, "恢复失败，重试 · Notes").Bounds.Center()
			h.Press(pt, 0)
			next := slices.Clone(entries.Peek())
			switch change {
			case "add":
				next = append(next, sidebar.ArchivedSession{ID: "c", Title: "New", ProjectID: "p", ProjectLabel: "Notes"})
			case "reorder":
				next[0], next[1] = next[1], next[0]
			case "filter":
				state.Query = "Plan"
				state.Invalidate()
			case "edit":
				next[0].Title = "Updated"
			case "delete":
				next = next[:1]
			}
			entries.Set(next)
			h.Frame()
			h.Release(pt)
			h.Advance(300 * time.Millisecond)
			if len(calls) != 1 {
				t.Fatalf("retry released on different records: %v", calls)
			}
			h.MustClick("恢复该组全部")
			h.Advance(300 * time.Millisecond)
			if len(calls) != 2 || !slices.Equal(calls[1], want) {
				t.Fatalf("fresh activation did not target the new group: %v", calls)
			}
			h.AssertClean()
		})
	}
}

func TestArchivedRetryAfterHiddenFailure(t *testing.T) {
	for _, tc := range []struct {
		name, button, target string
		add                  bool
	}{
		{"row", "恢复", "Plan", false},
		{"group", "恢复该组全部", "Notes", false},
		{"group-grew", "恢复该组全部", "Notes", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state sidebar.ArchivedSessionsState
			t.Cleanup(state.Close)
			entries := ui.NewSignalFunc([]sidebar.ArchivedSession{
				{ID: "a", Title: "Plan", ProjectID: "p", ProjectLabel: "Notes"},
			}, slices.Equal[[]sidebar.ArchivedSession])
			var calls [][]string
			h := testkit.New(t, func() {
				sidebar.ArchivedSessionsView(&state, entries, sidebar.ArchivedSessionsOptions{
					RestoreUndo: 200 * time.Millisecond,
					OnRestore: func(ids []string, done func(error)) {
						calls = append(calls, ids)
						if len(calls) == 1 {
							done(errors.New("try again"))
							return
						}
						done(nil)
					},
				})
			}, testkit.WithSize(1024, 640), testkit.WithReduceMotion(true))
			h.MustClick(tc.button)
			state.Query = "no match"
			state.Invalidate()
			h.Frame()
			if h.HasText("Plan") {
				t.Fatal("search did not hide the target")
			}
			h.Advance(300 * time.Millisecond)
			if len(calls) != 1 || !slices.Equal(calls[0], []string{"a"}) {
				t.Fatalf("hidden restore submitted %v", calls)
			}

			next, want := "恢复失败，重试 · "+tc.target, []string{"a"}
			if tc.add {
				entries.Set(append(slices.Clone(entries.Peek()), sidebar.ArchivedSession{ID: "b", Title: "Log", ProjectID: "p", ProjectLabel: "Notes"}))
				h.Frame()
				next, want = tc.button, []string{"a", "b"}
			}
			state.Query = ""
			state.Invalidate()
			h.Frame()
			h.MustClick(next)
			h.Advance(300 * time.Millisecond)
			if len(calls) != 2 || !slices.Equal(calls[1], want) {
				t.Fatalf("next restore submitted %v, want %v", calls, want)
			}
			h.MustFind("已恢复 · " + tc.target)
			h.Advance(time.Second)
			h.AssertClean()
			h.AssertIdle()
		})
	}
}

func TestArchivedOffPageRestoreHostRejection(t *testing.T) {
	for _, change := range []string{"delete", "revise", "remount", "retry"} {
		t.Run(change, func(t *testing.T) {
			var state sidebar.ArchivedSessionsState
			t.Cleanup(state.Close)
			shown := ui.NewSignal(true)
			entries := ui.NewSignalFunc([]sidebar.ArchivedSession{{ID: "a", Title: "Plan"}, {ID: "b", Title: "Log"}}, slices.Equal[[]sidebar.ArchivedSession])
			var calls [][]string
			h := testkit.New(t, func() {
				ui.Show(shown, func() {
					page := ui.NewMemoFunc(entries.Get, slices.Equal[[]sidebar.ArchivedSession])
					sidebar.ArchivedSessionsView(&state, page, sidebar.ArchivedSessionsOptions{
						RestoreUndo: 300 * time.Millisecond,
						OnRestore: func(ids []string, done func(error)) {
							calls = append(calls, ids)
							if entries.Peek()[0].ID != ids[0] || (change == "retry" && len(calls) == 1) {
								done(errors.New("record retired"))
								return
							}
							done(nil)
						},
					})
				})
			}, testkit.WithSize(1024, 640), testkit.WithReduceMotion(true))
			h.MustClick("恢复")
			shown.Set(false)
			h.Frame()
			next := slices.Clone(entries.Peek())
			if change == "delete" {
				next = next[1:]
			} else if change != "retry" {
				next[0].ID, next[0].Title = "a2", "Revised"
			}
			entries.Set(next)
			if change == "remount" {
				shown.Set(true)
				h.Frame()
			}
			h.Advance(400 * time.Millisecond)
			if change == "remount" {
				if len(calls) != 0 {
					t.Fatalf("remounted page submitted a retired record: %v", calls)
				}
			} else if len(calls) != 1 || !slices.Equal(calls[0], []string{"a"}) {
				t.Fatalf("host did not receive the click-time ID: %v", calls)
			}
			shown.Set(true)
			h.Frame()
			button := "恢复"
			if change == "retry" {
				button = "恢复失败，重试 · Plan"
			}
			before := len(calls)
			h.MustClick(button)
			h.Advance(time.Second)
			if len(calls) != before+1 || !slices.Equal(calls[len(calls)-1], []string{next[0].ID}) {
				t.Fatalf("next record stuck after rejection: %v", calls)
			}
			h.AssertClean()
			h.AssertIdle()
		})
	}
}
