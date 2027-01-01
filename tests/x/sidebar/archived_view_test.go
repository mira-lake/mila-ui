package sidebar_test

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func TestArchivedSessionsViewSearchRestoreAndBulkDeleteConfirm(t *testing.T) {
	entries := []sidebar.ArchivedSession{
		{
			ID: "s1", Title: "Focus audit", ProjectID: "p1", ProjectLabel: "studio-app",
			WorktreeID: "w1", Worktree: "main", Node: "node-a", ProviderIcon: icons.Terminal(),
			ArchivedAtLabel: "1h ago", ArchivedAtOrder: 20,
		},
		{
			ID: "s2", Title: "Stream parser", ProjectID: "p2", ProjectLabel: "docs-site",
			WorktreeID: "w2", Worktree: "main", Node: "node-a", ProviderIcon: icons.Bot(),
			ArchivedAtLabel: "2d ago", ArchivedAtOrder: 10,
		},
	}
	var st sidebar.ArchivedSessionsState
	t.Cleanup(st.Close)

	var restored, deleted []string
	var data hostChanges
	tt := testkit.New(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		sidebar.ArchivedSessionsView(&st, func() []sidebar.ArchivedSession {
			data.track()
			return entries
		}, sidebar.ArchivedSessionsOptions{
			RestoreUndo: 300 * time.Millisecond,
			DeleteHold:  250 * time.Millisecond,
			OnRestore: func(ids []string, complete func(error)) {
				defer complete(nil)
				defer data.refresh()
				restored = append(restored, ids...)
				entries = slices.DeleteFunc(entries, func(e sidebar.ArchivedSession) bool {
					return slices.Contains(ids, e.ID)
				})
			},
			OnDelete: func(ids []string) {
				defer data.refresh()
				deleted = append(deleted, ids...)
				entries = slices.DeleteFunc(entries, func(e sidebar.ArchivedSession) bool {
					return slices.Contains(ids, e.ID)
				})
			},
		})
	}, testkit.WithoutTheme(), testkit.WithSize(1024, 640), testkit.WithReduceMotion(true)).Tester

	if !tt.HasText("Focus audit") || !tt.HasText("Stream parser") {
		t.Fatal("expected both archived sessions visible by default")
	}

	// Filtering narrows to matching project/session and clear restores all.
	st.Query = "parser"
	data.publish()
	tt.Frame()
	if tt.HasText("Focus audit") || !tt.HasText("Stream parser") {
		t.Fatal("search did not narrow archived tree to Stream parser")
	}
	st.Query = ""
	data.publish()
	tt.Frame()

	// The undo window allows cancellation before OnRestore updates the list.
	if err := tt.Click("恢复"); err != nil {
		t.Fatalf("start Restore undo: %v", err)
	}
	tt.Frame()
	if len(restored) != 0 {
		t.Fatalf("restore should wait for UndoButton window, restored early: %v", restored)
	}
	if err := tt.Click("撤销恢复 · Focus audit"); err != nil {
		t.Fatalf("cancel Restore undo: %v", err)
	}
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if len(restored) != 0 || len(entries) != 2 {
		t.Fatalf("canceled restore should not mutate entries: restored=%v remaining=%d", restored, len(entries))
	}

	// Start again and let the countdown commit cleanly.
	if err := tt.Click("恢复"); err != nil {
		t.Fatalf("restart Restore undo: %v", err)
	}
	tt.Frame()
	tt.Advance(350 * time.Millisecond)
	tt.Frame()
	if len(restored) != 1 || restored[0] != "s1" || len(entries) != 1 {
		t.Fatalf("after committed Restore undo: restored=%v remaining=%d", restored, len(entries))
	}

	// Batch mode + select remaining item + permanent delete requires AlertDialog confirmation.
	if err := tt.Click("选择 " + entries[0].Title); err == nil {
		t.Fatal("row checkbox should not be clickable before entering batch mode")
	}
	if err := tt.Click("批量管理"); err != nil {
		t.Fatalf("enter batch mode: %v", err)
	}
	tt.Frame()
	if err := tt.Click("选择 " + entries[0].Title); err != nil {
		t.Fatalf("click row checkbox for %q: %v", entries[0].Title, err)
	}
	tt.Frame()

	if err := tt.Click("彻底删除"); err != nil {
		t.Fatalf("click bulk delete: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "彻底删除 1 条已归档会话？"); !ok {
		t.Fatal("bulk permanent delete did not open AlertDialog confirmation")
	}
	if len(deleted) != 0 {
		t.Fatal("bulk delete must not fire before confirmation")
	}

	tt.Key(0, ui.KeyEnter)
	if _, open := tt.AccessByRole(ui.RoleAlertDialog, ""); open || len(deleted) != 0 {
		t.Fatalf("default Enter should cancel deletion: open=%v deleted=%v", open, deleted)
	}
	if err := tt.Click("彻底删除"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("彻底删除 (1)"); err != nil {
		t.Fatalf("confirm bulk delete: %v", err)
	}
	tt.Frame()
	if len(deleted) != 1 || len(entries) != 0 {
		t.Fatalf("after confirm delete: deleted=%v remaining=%d", deleted, len(entries))
	}
	if !tt.HasText("暂无已归档会话") {
		t.Fatal("expected empty archived notice after deleting all sessions")
	}
}

func TestArchivedSessionsViewBulkDeleteInvalidatesOnSwapRemovalOrDisable(t *testing.T) {
	makeEntries := func() []sidebar.ArchivedSession {
		return []sidebar.ArchivedSession{
			{ID: "s1", Title: "Alpha session", ProjectID: "p1", ProjectLabel: "alpha", WorktreeID: "w1", Worktree: "main", ArchivedAtLabel: "1h ago", ArchivedAtOrder: 20},
			{ID: "s2", Title: "Beta session", ProjectID: "p1", ProjectLabel: "alpha", WorktreeID: "w1", Worktree: "main", ArchivedAtLabel: "2h ago", ArchivedAtOrder: 10},
		}
	}

	t.Run("target removed closes dialog", func(t *testing.T) {
		entries := makeEntries()
		var st sidebar.ArchivedSessionsState
		t.Cleanup(st.Close)
		var deleted []string
		var data hostChanges
		tt := testkit.New(t, func() {
			ui.Current().SetTheme(theme.Theme(false))
			sidebar.ArchivedSessionsView(&st, func() []sidebar.ArchivedSession {
				data.track()
				return entries
			}, sidebar.ArchivedSessionsOptions{
				OnDelete: func(ids []string) { defer data.refresh(); deleted = append(deleted, ids...) },
			})
		}, testkit.WithoutTheme(), testkit.WithSize(1024, 640), testkit.WithReduceMotion(true)).Tester

		if err := tt.Click("批量管理"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if err := tt.Click("选择 alpha"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if err := tt.Click("彻底删除"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "彻底删除 2 条已归档会话？"); !ok {
			t.Fatal("expected 2-item bulk delete dialog")
		}

		// Remove one target before confirmation: dialog must close cleanly.
		entries = entries[:1]
		data.publish()
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "彻底删除 2 条已归档会话？"); ok {
			t.Fatal("bulk delete dialog remained open after a pending target was removed")
		}
		if len(deleted) != 0 {
			t.Fatalf("unexpected delete calls: %v", deleted)
		}
	})

	t.Run("swapped source record with same ID closes dialog", func(t *testing.T) {
		entries := makeEntries()[:1]
		var st sidebar.ArchivedSessionsState
		t.Cleanup(st.Close)
		var deleted []string
		var data hostChanges
		tt := testkit.New(t, func() {
			ui.Current().SetTheme(theme.Theme(false))
			sidebar.ArchivedSessionsView(&st, func() []sidebar.ArchivedSession {
				data.track()
				return entries
			}, sidebar.ArchivedSessionsOptions{
				OnDelete: func(ids []string) { defer data.refresh(); deleted = append(deleted, ids...) },
			})
		}, testkit.WithoutTheme(), testkit.WithSize(1024, 640), testkit.WithReduceMotion(true)).Tester

		if err := tt.Click("批量管理"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if err := tt.Click("选择 Alpha session"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if err := tt.Click("彻底删除"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "彻底删除 1 条已归档会话？"); !ok {
			t.Fatal("expected bulk delete dialog")
		}

		// Swap to a different source that reuses ID "s1" for a different session.
		entries = []sidebar.ArchivedSession{
			{ID: "s1", Title: "Unrelated other source session", ProjectID: "p-other", ProjectLabel: "other", ArchivedAtLabel: "5m ago", ArchivedAtOrder: 99},
		}
		data.publish()
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "彻底删除 1 条已归档会话？"); ok {
			t.Fatal("bulk delete dialog remained open after swapping to a different record with the same ID")
		}
		if len(deleted) != 0 {
			t.Fatalf("unexpected delete calls: %v", deleted)
		}
	})

	t.Run("disabling closes dialog and blocks floating bulk actions", func(t *testing.T) {
		entries := makeEntries()[:1]
		var st sidebar.ArchivedSessionsState
		t.Cleanup(st.Close)
		disabled := false
		var restored, deleted []string
		var data hostChanges
		tt := testkit.New(t, func() {
			ui.Current().SetTheme(theme.Theme(false))
			sidebar.ArchivedSessionsView(&st, func() []sidebar.ArchivedSession {
				data.track()
				return entries
			}, sidebar.ArchivedSessionsOptions{
				OnRestore: func(ids []string, complete func(error)) {
					defer complete(nil)
					defer data.refresh()
					restored = append(restored, ids...)
				},
				OnDelete: func(ids []string) { defer data.refresh(); deleted = append(deleted, ids...) },
			}).Disabled(func() bool { data.track(); return disabled })
		}, testkit.WithoutTheme(), testkit.WithSize(1024, 640), testkit.WithReduceMotion(true)).Tester

		if err := tt.Click("批量管理"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if err := tt.Click("选择 Alpha session"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if err := tt.Click("彻底删除"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "彻底删除 1 条已归档会话？"); !ok {
			t.Fatal("expected bulk delete dialog")
		}

		disabled = true
		data.publish()
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "彻底删除 1 条已归档会话？"); ok {
			t.Fatal("bulk delete dialog stayed open when Disabled became true")
		}
		_ = tt.Click("恢复")
		_ = tt.Click("彻底删除")
		tt.Frame()
		if len(restored) != 0 || len(deleted) != 0 {
			t.Fatalf("disabled archived view allowed bulk actions: restored=%v deleted=%v", restored, deleted)
		}
	})
}

func TestArchivedSessionsViewGroupRestoreCancelsWhenMembersChange(t *testing.T) {
	entries := []sidebar.ArchivedSession{
		{ID: "s1", Title: "Alpha task", ProjectID: "p1", ProjectLabel: "core", ArchivedAtLabel: "1h ago", ArchivedAtOrder: 20},
	}
	var st sidebar.ArchivedSessionsState
	t.Cleanup(st.Close)
	var restored []string
	var data hostChanges
	tt := testkit.New(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		sidebar.ArchivedSessionsView(&st, func() []sidebar.ArchivedSession {
			data.track()
			return entries
		}, sidebar.ArchivedSessionsOptions{
			RestoreUndo: 300 * time.Millisecond,
			OnRestore: func(ids []string, complete func(error)) {
				defer complete(nil)
				defer data.refresh()
				restored = append(restored, ids...)
				entries = slices.DeleteFunc(entries, func(e sidebar.ArchivedSession) bool {
					return slices.Contains(ids, e.ID)
				})
			},
		})
	}, testkit.WithoutTheme(), testkit.WithSize(1024, 640), testkit.WithReduceMotion(true)).Tester

	// Start group restore on project "core" while it only contains s1.
	if err := tt.Click("恢复该组全部"); err != nil {
		t.Fatalf("start group restore: %v", err)
	}
	tt.Frame()

	// Mid-countdown, a second session s2 is archived into the same project:
	// group restore must commit ONLY the click-time snapshot [s1] and never restore s2.
	tt.Advance(100 * time.Millisecond)
	entries = append(entries, sidebar.ArchivedSession{
		ID: "s2", Title: "Beta task", ProjectID: "p1", ProjectLabel: "core", ArchivedAtLabel: "just now", ArchivedAtOrder: 30,
	})
	data.publish()
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if !slices.Equal(restored, []string{"s1"}) {
		t.Fatalf("group restore restored %v, want only click-time member [s1]", restored)
	}
	tt.Advance(700 * time.Millisecond)
	tt.Frame()
	restored = nil
	entries = append([]sidebar.ArchivedSession{
		{ID: "s1", Title: "Alpha task", ProjectID: "p1", ProjectLabel: "core", ArchivedAtLabel: "1h ago", ArchivedAtOrder: 20},
	}, entries...)
	data.publish()
	tt.Frame()

	// Start group restore on [s1, s2], then narrow via search query so only s1 matches:
	// filtering does not cancel and commits the click-time members [s1, s2].
	if err := tt.Click("恢复该组全部"); err != nil {
		t.Fatalf("restart group restore: %v", err)
	}
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	st.Query = "Alpha"
	data.publish()
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	slices.Sort(restored)
	if !slices.Equal(restored, []string{"s1", "s2"}) {
		t.Fatalf("group restore after search narrowing = %v, want [s1 s2]", restored)
	}
	tt.Advance(700 * time.Millisecond)
	tt.Frame()

	// Repopulate [s1, s2], start group restore, and delete s2 mid-countdown:
	// removing a captured member invalidates the whole group restore.
	restored = nil
	st.Query = ""
	entries = []sidebar.ArchivedSession{
		{ID: "s1", Title: "Alpha task", ProjectID: "p1", ProjectLabel: "core", ArchivedAtLabel: "1h ago", ArchivedAtOrder: 20},
		{ID: "s2", Title: "Beta task", ProjectID: "p1", ProjectLabel: "core", ArchivedAtLabel: "just now", ArchivedAtOrder: 30},
	}
	data.publish()
	tt.Frame()
	if err := tt.Click("恢复该组全部"); err != nil {
		t.Fatalf("start group restore before member delete: %v", err)
	}
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	entries = entries[:1]
	data.publish()
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if len(restored) != 0 {
		t.Fatalf("group restore fired after a captured member was deleted: %v", restored)
	}

	// Restore [s1, s2], start group restore, and add a session to an UNRELATED project p2:
	// project p1's group restore must still commit ONLY [s1, s2].
	entries = append(entries, sidebar.ArchivedSession{
		ID: "s2", Title: "Beta task", ProjectID: "p1", ProjectLabel: "core", ArchivedAtLabel: "just now", ArchivedAtOrder: 30,
	})
	data.publish()
	tt.Frame()
	if err := tt.Click("恢复该组全部"); err != nil {
		t.Fatalf("start final group restore: %v", err)
	}
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	entries = append(entries, sidebar.ArchivedSession{
		ID: "s3", Title: "Other project", ProjectID: "p2", ProjectLabel: "docs", ArchivedAtLabel: "now", ArchivedAtOrder: 40,
	})
	data.publish()
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	slices.Sort(restored)
	if !slices.Equal(restored, []string{"s1", "s2"}) {
		t.Fatalf("group restore with unrelated project change = %v, want [s1 s2]", restored)
	}
}

func TestArchivedSessionsViewRestoreCommitDoesNotReplayAcrossHostSwap(t *testing.T) {
	entriesA := []sidebar.ArchivedSession{
		{ID: "s1", Title: "Keep visible async", ProjectID: "p1", ProjectLabel: "core", ArchivedAtLabel: "1h ago", ArchivedAtOrder: 20},
	}
	entriesB := []sidebar.ArchivedSession{
		{ID: "s9", Title: "Host B session", ProjectID: "p9", ProjectLabel: "host-b", ArchivedAtLabel: "1h ago", ArchivedAtOrder: 10},
	}
	var st sidebar.ArchivedSessionsState
	t.Cleanup(st.Close)

	mounted := true
	useHostB := false
	var restoredA, restoredB []string
	var completeA func(error)
	var data hostChanges
	tt := testkit.New(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		ui.DynamicOn(func() bool { data.track(); return mounted }, func(mounted bool) {
			if !mounted {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
				return
			}
			if useHostB {
				sidebar.ArchivedSessionsView(&st, func() []sidebar.ArchivedSession {
					data.track()
					return entriesB
				}, sidebar.ArchivedSessionsOptions{
					RestoreUndo: 250 * time.Millisecond,
					OnRestore: func(ids []string, complete func(error)) {
						defer complete(nil)
						defer data.refresh()
						restoredB = append(restoredB, ids...)
					},
				})
				return
			}
			// Keep the row visible while Host A waits for and displays the receipt.
			sidebar.ArchivedSessionsView(&st, func() []sidebar.ArchivedSession {
				data.track()
				return entriesA
			}, sidebar.ArchivedSessionsOptions{
				RestoreUndo: 250 * time.Millisecond,
				OnRestore: func(ids []string, complete func(error)) {
					restoredA = append(restoredA, ids...)
					completeA = complete
				},
			})
		})
	}, testkit.WithoutTheme(), testkit.WithSize(1024, 640), testkit.WithReduceMotion(true))

	if err := tt.Click("恢复"); err != nil {
		t.Fatalf("start restore on Host A: %v", err)
	}
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if !slices.Equal(restoredA, []string{"s1"}) {
		t.Fatalf("Host A restored = %v, want [s1]", restoredA)
	}

	const success = "已恢复 · Keep visible async"
	tt.MustFind("正在恢复 · Keep visible async")
	if completeA == nil || slices.Contains(tt.Announcements(), success) {
		t.Fatal("expected an outstanding Host A request without a success announcement")
	}
	data.window.Post(func() { completeA(nil) })
	tt.Frame()
	tt.MustFind(success)
	if !tt.HasText(entriesA[0].Title) || !slices.Contains(tt.Announcements(), success) || tt.Timers() == 0 {
		t.Fatal("expected Host A's row, success announcement and active feedback timer")
	}

	// Unmount during success feedback, then reuse the state before its deadline.
	mounted = false
	data.publish()
	tt.Frame()
	st.DismissTransient()
	tt.SettleFrames(4)
	tt.AssertIdle("Host A unmounted")
	useHostB = true
	mounted = true
	data.publish()
	tt.Frame()
	data.window.Post(func() { completeA(nil) })
	tt.Frame()
	tt.MustFind("恢复")
	tt.Advance(800 * time.Millisecond)
	tt.Frame()
	tt.MustFind("恢复")
	tt.AssertIdle("Host B after Host A's feedback deadline")
	if !tt.HasText(entriesB[0].Title) || tt.HasText(entriesA[0].Title) || slices.Contains(tt.Announcements(), success) {
		t.Fatal("Host B inherited Host A's row or success announcement")
	}

	if len(restoredB) != 0 {
		t.Fatalf("stale Host A restore replayed into Host B: %v", restoredB)
	}
	if len(restoredA) != 1 {
		t.Fatalf("Host A restore fired more than once: %v", restoredA)
	}
}

func TestArchivedSessionsViewHandlesUnambiguousWorktreeKeysAndDuplicateIDs(t *testing.T) {
	colliding := []sidebar.ArchivedSession{
		{ID: "s1", Title: "Slash project", ProjectID: "a/b", ProjectLabel: "a/b", WorktreeID: "c", Worktree: "c", ArchivedAtLabel: "1h ago", ArchivedAtOrder: 30},
		{ID: "s2", Title: "Slash worktree", ProjectID: "a", ProjectLabel: "a", WorktreeID: "b/c", Worktree: "b/c", ArchivedAtLabel: "2h ago", ArchivedAtOrder: 20},
		{ID: "s1", Title: "Duplicate ignored", ProjectID: "a", ProjectLabel: "a", WorktreeID: "b/c", Worktree: "b/c", ArchivedAtLabel: "3h ago", ArchivedAtOrder: 10},
	}
	clean := []sidebar.ArchivedSession{
		{ID: "s3", Title: "Recovered clean", ProjectID: "p-clean", ProjectLabel: "clean", ArchivedAtLabel: "now", ArchivedAtOrder: 40},
	}
	entries := clean
	var st sidebar.ArchivedSessionsState
	t.Cleanup(st.Close)

	var data hostChanges
	tt := testkit.New(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		sidebar.ArchivedSessionsView(&st, func() []sidebar.ArchivedSession {
			data.track()
			return entries
		}, sidebar.ArchivedSessionsOptions{})
	}, testkit.WithoutTheme(), testkit.WithSize(1024, 640), testkit.WithReduceMotion(true)).Tester

	if !tt.HasText("Recovered clean") {
		t.Fatal("initial clean entry did not render")
	}

	entries = colliding
	data.publish()
	tt.Frame()
	if !tt.HasText("Slash project") || !tt.HasText("Slash worktree") {
		t.Fatal("length-prefixed worktree keys failed to render both colliding (project, worktree) pairs")
	}
	if tt.HasText("Duplicate ignored") {
		t.Fatal("duplicate session ID was not deduplicated to the first entry")
	}

	// Returning to clean entries must update presentation cleanly (no cache divergence).
	entries = clean
	data.publish()
	tt.Frame()
	if !tt.HasText("Recovered clean") || tt.HasText("Slash project") {
		t.Fatal("switching back from colliding/duplicate input diverged cache and presentation")
	}
}

func TestArchivedSessionsViewDynamicEntriesAfterCloseDoesNotPanicOrFireCallbacks(t *testing.T) {
	entriesSig := ui.NewSignalFunc([]sidebar.ArchivedSession{
		{
			ID: "s1", Title: "Focus audit", ProjectID: "p1", ProjectLabel: "studio-app",
			WorktreeID: "w1", Worktree: "main", ArchivedAtLabel: "1h ago", ArchivedAtOrder: 20,
		},
	}, func(a, b []sidebar.ArchivedSession) bool { return false })
	var st sidebar.ArchivedSessionsState
	var restores, deletes, closes int
	tt := testkit.New(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		sidebar.ArchivedSessionsView(&st, entriesSig, sidebar.ArchivedSessionsOptions{
			RestoreUndo: 100 * time.Millisecond,
			OnRestore:   func(_ []string, complete func(error)) { restores++; complete(nil) },
			OnDelete:    func([]string) { deletes++ },
			OnClose:     func() { closes++ },
		})
	}, testkit.WithoutTheme(), testkit.WithSize(1024, 640), testkit.WithReduceMotion(true)).Tester

	if !tt.HasText("Focus audit") {
		t.Fatal("initial archived session did not render")
	}
	if err := tt.Click("恢复"); err != nil {
		t.Fatalf("start restore undo: %v", err)
	}
	tt.Frame()

	st.Close()
	entriesSig.Set([]sidebar.ArchivedSession{
		{
			ID: "s2", Title: "Updated after close", ProjectID: "p2", ProjectLabel: "docs-site",
			WorktreeID: "w2", Worktree: "main", ArchivedAtLabel: "now", ArchivedAtOrder: 30,
		},
	})
	tt.Frame()
	tt.Advance(250 * time.Millisecond)
	tt.Frame()

	if btn, ok := tt.AccessByRole(ui.RoleButton, "关闭"); ok {
		tt.ClickAt(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
		tt.Frame()
	}
	if restores != 0 || deletes != 0 || closes != 0 {
		t.Fatalf("closed ArchivedSessionsView fired callbacks: restores=%d deletes=%d closes=%d", restores, deletes, closes)
	}

	var remounted ui.Element
	h2 := testkit.New(t, func() {
		remounted = sidebar.ArchivedSessionsView(&st, entriesSig, sidebar.ArchivedSessionsOptions{})
	}, testkit.WithSize(320, 200))
	h2.Frame()
	if remounted.Valid() {
		t.Fatal("closed ArchivedSessionsState must not mount a new ArchivedSessionsView")
	}
}
