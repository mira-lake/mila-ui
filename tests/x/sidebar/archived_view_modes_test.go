package sidebar_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func TestArchivedSessionsViewMoveToRecycleBin(t *testing.T) {
	var state sidebar.ArchivedSessionsState
	t.Cleanup(state.Close)
	mounted := ui.NewSignal(true)
	entries := ui.NewSignalFunc([]sidebar.ArchivedSession{
		{ID: "a", Title: "Plan", ProjectLabel: "Notes", ArchivedAtOrder: 2},
		{ID: "b", Title: "Log", ProjectLabel: "Notes", ArchivedAtOrder: 1},
	}, slices.Equal[[]sidebar.ArchivedSession])
	var moves [][]string
	h := testkit.New(t, func() {
		ui.Show(mounted.Get, func() {
			sidebar.ArchivedSessionsView(&state, entries, sidebar.ArchivedSessionsOptions{
				Mode:       sidebar.ArchivedSessionsMoveToRecycleBin,
				DeleteHold: 250 * time.Millisecond,
				OnDelete:   func(ids []string) { moves = append(moves, ids) },
			})
		})
	}, testkit.WithSize(1024, 640), testkit.WithReduceMotion(true))

	h.MustFind("已归档")
	h.MustAccessByRole(ui.RoleColumnHeader, "归档时间")
	h.MustFind("搜索已归档")
	pt := h.MustFind("长按移入回收站").Center()
	h.ClickAt(pt)
	h.Press(pt, 0)
	state.DismissTransient()
	h.Advance(300 * time.Millisecond)
	h.Release(pt)
	if len(moves) != 0 {
		t.Fatalf("short or dismissed hold submitted %v", moves)
	}
	h.Press(pt, 0)
	h.Advance(300 * time.Millisecond)
	h.Release(pt)
	h.MustFind("长按移入回收站")
	if len(moves) != 1 || !slices.Equal(moves[0], []string{"a"}) || !h.HasText("Plan") {
		t.Fatalf("move intent = %v, want one request and unchanged list", moves)
	}
	h.SetLocale("en")
	h.Frame()
	h.MustFind("Hold to move to Recycle Bin")
	h.MustClick("Select")
	h.MustClick("Select Plan")
	h.MustClick("Move to Recycle Bin")
	h.MustAccessByRole(ui.RoleAlertDialog, "Move 1 archived session to the Recycle Bin?")
	h.MustFind("You can restore the selected sessions from the Recycle Bin.")
	h.MustAccessByRole(ui.RoleButton, "Move to Recycle Bin (1)")
	h.MustClick("Cancel")
	h.Frame()
	h.MustClick("Select Log")
	h.MustClick("Move to Recycle Bin")
	h.MustAccessByRole(ui.RoleAlertDialog, "Move 2 archived sessions to the Recycle Bin?")
	h.SetLocale("zh-Hans")
	h.Frame()
	h.MustAccessByRole(ui.RoleAlertDialog, "将 2 条已归档会话移入回收站？")
	h.MustFind("移入后，你可以从回收站恢复这些会话。")
	if len(moves) != 1 || strings.Contains(strings.Join(h.Texts(), " "), "删除") {
		t.Fatal("confirmation submitted prematurely or referred to deletion")
	}
	h.MustClick("移入回收站 (2)")
	h.Frame()
	if len(moves) != 2 {
		t.Fatalf("move calls = %v", moves)
	}
	slices.Sort(moves[1])
	if !slices.Equal(moves[1], []string{"a", "b"}) {
		t.Fatalf("batch move IDs = %v", moves[1])
	}
	entries.Set(nil)
	h.SetLocale("en")
	h.Frame()
	h.MustFind("No archived sessions")
	h.MustFind("Archived sessions appear here.")
	testkit.Settle(t, h, 120)
	h.AssertZeroIdleRepaints(100)
	h.AssertCleanUnmount(mounted)
}

func TestArchivedSessionsViewRecycleBinLocaleAndTitle(t *testing.T) {
	var state sidebar.ArchivedSessionsState
	t.Cleanup(state.Close)
	entries := ui.NewSignalFunc([]sidebar.ArchivedSession{
		{ID: "a", Title: "Plan", ProjectLabel: "Notes", ArchivedAtLabel: "Monday", ArchivedAtOrder: 1},
		{ID: "b", Title: "Log", ProjectLabel: "Notes", ArchivedAtLabel: "Tuesday", ArchivedAtOrder: 2},
	}, slices.Equal[[]sidebar.ArchivedSession])
	title := ui.NewSignal("")
	closed := 0
	h := testkit.New(t, func() {
		sidebar.ArchivedSessionsView(&state, entries, sidebar.ArchivedSessionsOptions{
			Mode: sidebar.ArchivedSessionsRecycleBin, Title: title.Get,
			OnRestore: func([]string, func(error)) { t.Fatal("unexpected restore") },
			OnClose:   func() { closed++ },
		})
	}, testkit.WithSize(1024, 640), testkit.WithReduceMotion(true))

	noArchiveOrDelete := func() {
		t.Helper()
		for _, text := range h.Texts() {
			for _, word := range []string{"归档", "删除", "清空", "archiv", "delet", "empty bin"} {
				if strings.Contains(strings.ToLower(text), word) {
					t.Errorf("unexpected recycle bin text %q", text)
				}
			}
		}
	}
	h.MustFind("回收站")
	h.MustFind("搜索回收站")
	h.MustAccessByRole(ui.RoleButton, "关闭回收站")
	h.MustAccessByRole(ui.RoleColumnHeader, "回收时间")
	h.MustFind("恢复该组全部")
	h.MustFind("恢复")
	noArchiveOrDelete()
	h.SetLocale("en")
	h.Frame()
	h.MustFind("Recycle Bin")
	h.MustFind("Search Recycle Bin")
	h.MustFind("Restore")
	h.MustFind("Restore all in group")
	if h.MustFind("Log").Y >= h.MustFind("Plan").Y {
		t.Fatal("most recent entry was not first")
	}
	h.MustClickRole(ui.RoleColumnHeader, "Moved to bin")
	if h.MustFind("Log").Y <= h.MustFind("Plan").Y {
		t.Fatal("sorting by time did not reverse session order")
	}
	title.Set("Removed sessions")
	h.Frame()
	h.MustFind("Removed sessions")
	h.MustClick("Select")
	h.MustClick("Select Notes")
	h.MustFind("Restore")
	noArchiveOrDelete()
	h.MustClick("Done")
	title.Set("")
	state.Query = "missing"
	state.Invalidate()
	h.Frame()
	h.MustFind("Recycle Bin")
	h.MustFind("No matching sessions in the Recycle Bin")
	noArchiveOrDelete()
	h.SetLocale("zh-Hans")
	h.Frame()
	h.MustFind("回收站中没有匹配的会话")
	noArchiveOrDelete()
	entries.Set(nil)
	h.Frame()
	h.MustFind("回收站为空")
	noArchiveOrDelete()
	h.SetLocale("en")
	h.Frame()
	h.MustFind("The Recycle Bin is empty")
	noArchiveOrDelete()
	h.MustClick("Close Recycle Bin")
	if closed != 1 {
		t.Fatalf("close calls = %d, want 1", closed)
	}
}
