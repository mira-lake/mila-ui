package changespanel_test

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/changespanel"
)

func TestChangesPanelDraftBoundToRevisionScopeAndFileLifetime(t *testing.T) {
	openDraftWithText := func(t *testing.T, tt *ui.Tester, lineSubstr, draftBody string) {
		t.Helper()
		var line ui.AccessInfo
		found := false
		for _, n := range tt.AccessAll() {
			if strings.Contains(n.Name, lineSubstr) {
				line = n
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("missing diff line %q", lineSubstr)
		}
		tt.ClickAt(ui.Point{X: max(float32(4), line.Bounds.X-12), Y: line.Bounds.Y + line.Bounds.H/2})
		tt.Frame()
		clickCenter(t, tt, ui.RoleButton, "Add note")
		tt.Type(draftBody)
		tt.Frame()
		if !tt.HasText("Add to queue") {
			t.Fatal("expected inline draft card to be open")
		}
	}

	for _, action := range []string{"Add to queue", "Send now"} {
		t.Run(action, func(t *testing.T) {
			f := changespanel.File{Path: "a", Revision: "one", OldText: "before", NewText: "line\nafter"}
			data := changespanel.Data{Files: []changespanel.File{f}}
			var state changespanel.State
			state.ExpandAll(data.Files)
			var got changespanel.ReviewNote
			submit := func(n changespanel.ReviewNote) { got = n }
			opts := changespanel.Options{Width: 760, OnAddNote: submit, OnSendNoteNow: submit}
			tt := newChangesTester(t, &state, &data, &opts, 760, 640, theme.AppearanceDark, "en")
			openDraftWithText(t, tt, "after", "keep")
			tt.Key(0, ui.KeyLeft)
			tt.Frame()
			before, _ := tt.AccessByRole(ui.RoleTextField, "Add note")
			scroll := state.Scroll.Y()
			data.Files[0].Revision = "two"
			state.Refresh()
			for range 3 {
				tt.Frame()
			}
			after, ok := tt.AccessByRole(ui.RoleTextField, "Add note")
			if !ok || !after.Focused || before.ID != after.ID || before.Bounds != after.Bounds || state.Scroll.Y() != scroll {
				t.Fatalf("active editor before %v after %v scroll %v -> %v", before, after, scroll, state.Scroll.Y())
			}
			tt.Type("!")
			tt.Frame()
			clickCenter(t, tt, ui.RoleButton, action)
			if got.Revision != "two" || got.Body != "kee!p" || got.Line != 2 || got.Snippet != "after" {
				t.Fatalf("submitted %+v", got)
			}
		})
	}
	t.Run("replaced-content-invalidates-draft", func(t *testing.T) {
		data := changespanel.Data{
			Scope: changespanel.ScopeUncommitted,
			Files: []changespanel.File{{
				Path: "pkg/a.go", Revision: "rev-1", Added: 1, Deleted: 1,
				OldText: "package a\nvar v = 1\n", NewText: "package a\nvar v = 2\n",
			}},
		}
		state := &changespanel.State{}
		state.ExpandAll(data.Files)
		var added []changespanel.ReviewNote
		opts := changespanel.Options{
			Width:     760,
			OnAddNote: func(n changespanel.ReviewNote) { added = append(added, n) },
		}
		tt := newChangesTester(t, state, &data, &opts, 760, 640, theme.AppearanceDark, "en")
		openDraftWithText(t, tt, "var v = 2", "stale draft")

		data.Files[0].Revision = "rev-2"
		data.Files[0].NewText = "package a\nvar v = 3\n"

		state.Refresh()
		tt.Frame()
		if tt.HasText("Add to queue") || tt.HasText("stale draft") {
			t.Fatal("content replacement must clear inline draft immediately")
		}
		if len(added) != 0 {
			t.Fatalf("unexpected submitted notes: %+v", added)
		}
	})

	t.Run("scope-switch-clears-draft", func(t *testing.T) {
		data := changespanel.Data{
			Scope: changespanel.ScopeUncommitted,
			Files: []changespanel.File{{
				Path: "pkg/a.go", Revision: "rev-1", Added: 1, Deleted: 1,
				OldText: "package a\nvar v = 1\n", NewText: "package a\nvar v = 2\n",
			}},
		}
		state := &changespanel.State{}
		state.ExpandAll(data.Files)
		opts := changespanel.Options{Width: 760, OnAddNote: func(changespanel.ReviewNote) {}}
		tt := newChangesTester(t, state, &data, &opts, 760, 640, theme.AppearanceDark, "en")
		openDraftWithText(t, tt, "var v = 2", "scope draft")

		data.Scope = changespanel.ScopeBranch

		state.Refresh()
		tt.Frame()
		if tt.HasText("Add to queue") {
			t.Fatal("scope switch must clear inline draft")
		}
		// Returning to the prior scope must NOT resurrect the cleared draft.
		data.Scope = changespanel.ScopeUncommitted
		state.Refresh()
		tt.Frame()
		if tt.HasText("Add to queue") || tt.HasText("scope draft") {
			t.Fatal("returning to prior scope resurrected cleared draft")
		}
	})

	t.Run("delete-recreate-clears-draft", func(t *testing.T) {
		orig := changespanel.File{
			Path: "pkg/a.go", Revision: "rev-1", Added: 1, Deleted: 1,
			OldText: "package a\nvar v = 1\n", NewText: "package a\nvar v = 2\n",
		}
		data := changespanel.Data{
			Scope: changespanel.ScopeUncommitted,
			Files: []changespanel.File{orig},
		}
		state := &changespanel.State{}
		state.ExpandAll(data.Files)
		opts := changespanel.Options{Width: 760, OnAddNote: func(changespanel.ReviewNote) {}}
		tt := newChangesTester(t, state, &data, &opts, 760, 640, theme.AppearanceDark, "en")
		openDraftWithText(t, tt, "var v = 2", "deleted draft")

		data.Files = nil

		state.Refresh()
		tt.Frame()
		data.Files = []changespanel.File{orig}
		state.Refresh()
		tt.Frame()
		if tt.HasText("Add to queue") || tt.HasText("deleted draft") {
			t.Fatal("file delete followed by recreate resurrected stale draft")
		}
	})

	t.Run("empty-revision-text-change-clears-draft", func(t *testing.T) {
		data := changespanel.Data{
			Scope: changespanel.ScopeUncommitted,
			Files: []changespanel.File{{
				Path: "pkg/a.go", Revision: "", Added: 1, Deleted: 1,
				OldText: "package a\nvar v = 1\n", NewText: "package a\nvar v = 2\n",
			}},
		}
		state := &changespanel.State{}
		state.ExpandAll(data.Files)
		opts := changespanel.Options{Width: 760, OnAddNote: func(changespanel.ReviewNote) {}}
		tt := newChangesTester(t, state, &data, &opts, 760, 640, theme.AppearanceDark, "en")
		openDraftWithText(t, tt, "var v = 2", "empty rev draft")

		data.Files[0].NewText = "package a\nvar v = 999\n"

		state.Refresh()
		tt.Frame()
		if tt.HasText("Add to queue") || tt.HasText("empty rev draft") {
			t.Fatal("content change under empty revision must clear inline draft")
		}
	})
}

func TestChangesPanelNoteStagedIdentityAndPendingScroll(t *testing.T) {
	stagedOld, stagedNew := makeNumberedLines("stageA", 520, 2)
	unstagedOld, unstagedNew := makeNumberedLines("stageB", 520, 2)
	data := changespanel.Data{
		Scope:        changespanel.ScopeUncommitted,
		AllowStaging: true,
		Files: []changespanel.File{
			{Path: "pkg/shared.go", Revision: "rev-s", Staged: true, Added: 1, Deleted: 1, OldText: stagedOld, NewText: stagedNew},
			{Path: "pkg/shared.go", Revision: "rev-u", Staged: false, Added: 1, Deleted: 1, OldText: unstagedOld, NewText: unstagedNew},
		},
	}
	state := &changespanel.State{
		ShowFullFile: map[string]bool{"pkg/shared.go": true},
	}
	state.ExpandAll(data.Files)
	var added []changespanel.ReviewNote
	opts := changespanel.Options{
		Width: 780,
		OnAddNote: func(n changespanel.ReviewNote) {
			n.ID = fmt.Sprintf("note-%d", len(added)+1)
			added = append(added, n)
			data.Notes = append(data.Notes, n)
		},
	}
	tt := newChangesTester(t, state, &data, &opts, 780, 1400, theme.AppearanceDark, "en")

	// Select line 2 on the UNSTAGED copy and submit a note.
	var uLine ui.AccessInfo
	found := false
	for _, n := range tt.AccessAll() {
		if strings.Contains(n.Name, "stageB new line 002") {
			uLine = n
			found = true
			break
		}
	}
	if !found {
		t.Fatal("missing stageB new line 002")
	}
	tt.ClickAt(ui.Point{X: max(float32(4), uLine.Bounds.X-12), Y: uLine.Bounds.Y + uLine.Bounds.H/2})
	tt.Frame()
	clickCenter(t, tt, ui.RoleButton, "Add note")
	tt.Type("UNSTAGED_ONLY_COMMENT")
	tt.Frame()
	clickCenter(t, tt, ui.RoleButton, "Add to queue")
	tt.Frame()

	if len(added) != 1 || added[0].Staged == nil || *added[0].Staged != false {
		t.Fatalf("expected emitted note with Staged=false pointer, got %+v", added)
	}
	if count := countTextsEqual(tt, "UNSTAGED_ONLY_COMMENT"); count != 1 {
		t.Fatalf("expected UNSTAGED_ONLY_COMMENT mounted inline once (unstaged only), got %d", count)
	}

	// Add a deep note on unstaged line 250 and jump to it from the notes tray.
	unstagedFlag := false
	data.Notes = append(data.Notes, changespanel.ReviewNote{
		ID:     "note-deep",
		Path:   "pkg/shared.go",
		Line:   250,
		Staged: &unstagedFlag,
		Body:   "DEEP_UNSTAGED_NOTE",
	})
	state.NotesOpen = true
	state.Refresh()
	tt.Frame()
	clickCenter(t, tt, ui.RoleButton, "pkg/shared.go:250")
	tt.Frame()
	tt.Frame()

	// Staged copy (stageA) must stay at line 001 (did NOT consume pendingScrollLine),
	// while unstaged copy (stageB) scrolled down past line 001 onto line 250.
	if !hasAccessContaining(tt, "stageA shared line 001") || hasAccessContaining(tt, "stageA shared line 250") {
		t.Fatalf("staged copy wrongly consumed pending scroll (has001=%v has250=%v)",
			hasAccessContaining(tt, "stageA shared line 001"), hasAccessContaining(tt, "stageA shared line 250"))
	}
	if !hasAccessContaining(tt, "stageB shared line 250") || hasAccessContaining(tt, "stageB shared line 001") {
		t.Fatalf("unstaged copy did not scroll to line 250 (has250=%v has001=%v)",
			hasAccessContaining(tt, "stageB shared line 250"), hasAccessContaining(tt, "stageB shared line 001"))
	}
}

func TestChangesPanelDeduplicatesSameStageDuplicatePaths(t *testing.T) {
	files := []changespanel.File{
		{Path: "", Revision: "empty", OldText: "x\n", NewText: "y\n"},
		{Path: "pkg/shared.go", Revision: "rev-s1", Staged: true, Added: 1, OldText: "a\n", NewText: "KEPT_STAGED\n"},
		{Path: "pkg/shared.go", Revision: "rev-s2", Staged: true, Added: 1, OldText: "a\n", NewText: "DROPPED_STAGED_DUP\n"},
		{Path: "pkg/shared.go", Revision: "rev-u1", Staged: false, Added: 1, OldText: "b\n", NewText: "KEPT_UNSTAGED\n"},
		{Path: "pkg/shared.go", Revision: "rev-u2", Staged: false, Added: 1, OldText: "b\n", NewText: "DROPPED_UNSTAGED_DUP\n"},
	}

	data := changespanel.Data{
		Scope:        changespanel.ScopeUncommitted,
		AllowStaging: true,
		Files:        files,
	}
	state := &changespanel.State{}
	state.ExpandAll(data.Files)
	opts := changespanel.Options{Width: 780}
	tt := newChangesTester(t, state, &data, &opts, 780, 720, theme.AppearanceDark, "en")

	if !tt.HasText("0/2") {
		t.Fatalf("expected 0/2 after deduplicating same-stage duplicates and empty path; texts=%v", tt.Texts())
	}
	if !hasAccessContaining(tt, "KEPT_STAGED") || !hasAccessContaining(tt, "KEPT_UNSTAGED") {
		t.Fatal("first occurrence of staged and unstaged entries should both render")
	}
	if hasAccessContaining(tt, "DROPPED_STAGED_DUP") || hasAccessContaining(tt, "DROPPED_UNSTAGED_DUP") {
		t.Fatal("later same-stage duplicates must be ignored")
	}

	// With AllowStaging=false, all entries sharing the same Path collapse to the first occurrence.
	data.AllowStaging = false
	state.Refresh()
	tt.Frame()
	if !tt.HasText("0/1") {
		t.Fatalf("expected 0/1 when AllowStaging=false; texts=%v", tt.Texts())
	}
	if hasAccessContaining(tt, "KEPT_UNSTAGED") {
		t.Fatal("duplicate Path across stages must collapse when AllowStaging=false")
	}
}

func TestChangesPanelDraggableIndexPositionAndNarrowCleanliness(t *testing.T) {
	data := sampleChangesData()
	state := &changespanel.State{}
	prefs := &changespanel.Prefs{}
	opts := changespanel.Options{Prefs: prefs}
	tt := newChangesTester(t, state, &data, &opts, 820, 640, theme.AppearanceDark, "en")

	// Wide (>= 620 DIP): docked index visible with draggable splitter.
	splitter, ok := tt.AccessByRole(ui.RoleSplitter, "File index divider")
	if !ok {
		t.Fatal("missing File index divider splitter in wide Panel")
	}
	sx := splitter.Bounds.X + splitter.Bounds.W/2
	sy := splitter.Bounds.Y + 120
	tt.Press(ui.Point{X: sx, Y: sy}, 0)
	tt.MoveTo(ui.Point{X: sx - 60, Y: sy})
	tt.Frame()
	tt.Release(ui.Point{X: sx - 60, Y: sy})
	tt.Frame()
	if prefs.IndexWidth < 276 || prefs.IndexWidth > 284 {
		t.Fatalf("IndexWidth after drag = %.1f, want ~280", prefs.IndexWidth)
	}
	// Double-click splitter resets IndexWidth to 220 DIP.
	splitter, _ = tt.AccessByRole(ui.RoleSplitter, "File index divider")
	sx = splitter.Bounds.X + splitter.Bounds.W/2
	tt.ClickCount(ui.Point{X: sx, Y: sy}, 1)
	tt.ClickCount(ui.Point{X: sx, Y: sy}, 2)
	tt.Frame()
	if prefs.IndexWidth < 219 || prefs.IndexWidth > 221 {
		t.Fatalf("IndexWidth after double-click reset = %.1f, want 220", prefs.IndexWidth)
	}

	// Switch IndexPosition to IndexLeft via ··· menu.
	openOptionsMenu(t, tt)
	if err := tt.Click("Index position"); err != nil {
		t.Fatalf("open Index position submenu: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Left"); err != nil {
		t.Fatalf("select Left index position: %v", err)
	}
	tt.Frame()
	if prefs.IndexPosition != changespanel.IndexLeft {
		t.Fatalf("IndexPosition = %v, want IndexLeft", prefs.IndexPosition)
	}
	treeRow, ok := tt.AccessByRole(ui.RoleTreeItem, "engine.go · +18 −4")
	if !ok {
		t.Fatal("missing docked index row on left")
	}
	streamHdr, ok := tt.AccessByRole(ui.RoleButton, "internal/core/engine.go")
	if !ok {
		t.Fatal("missing stream header")
	}
	if treeRow.Bounds.X+treeRow.Bounds.W > streamHdr.Bounds.X+1 {
		t.Fatalf("expected index left of stream under IndexLeft: tree=%+v stream=%+v", treeRow.Bounds, streamHdr.Bounds)
	}

	// Wide (open) -> narrow (480): hides docked index AND hides [☰] button; back wide restores open.
	tt.Resize(480, 640)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Toggle file list"); ok {
		t.Fatal("expected Toggle file list hidden at narrow width (< 620)")
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "engine.go · +18 −4"); ok {
		t.Fatal("expected docked index hidden at narrow width")
	}
	tt.Resize(820, 640)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "engine.go · +18 −4"); !ok {
		t.Fatal("expected docked index restored after narrow -> wide resize")
	}

	// Wide (closed via [☰]) -> narrow -> wide: keeps IndexClosed=true.
	clickCenter(t, tt, ui.RoleButton, "Toggle file list")
	if !prefs.IndexClosed {
		t.Fatal("expected IndexClosed=true")
	}
	tt.Resize(480, 640)
	tt.Frame()
	tt.Resize(820, 640)
	tt.Frame()
	if !prefs.IndexClosed {
		t.Fatal("expected IndexClosed preserved across narrow -> wide resize")
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "engine.go · +18 −4"); ok {
		t.Fatal("docked index must remain closed after returning wide")
	}
}

func TestChangesPanelQuickJumpCleanupLifecycle(t *testing.T) {
	data := sampleChangesData()
	origFiles := data.Files
	state := &changespanel.State{}
	opts := changespanel.Options{Width: 480}
	mounted := ui.NewSignal(true)
	dataSig := ui.NewSignal(&data)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tt := panelTester(t, func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ui.Show(mounted.Get, func() {
				changespanel.Panel(state, dataSig, opts).Key("panel")
			})
		})
	}, 480, 640)
	tt.SetLocale("en")
	tt.Frame()

	openAndCheck := func(step string) {
		t.Helper()
		clickCenter(t, tt, ui.RoleButton, "Jump to file")
		search, ok := tt.AccessByRole(ui.RoleTextField, "Jump to file")
		if !ok || !search.Focused {
			t.Fatalf("%s: expected quick-jump input open & focused, got ok=%v focused=%v", step, ok, search.Focused)
		}
	}

	// 1. Open -> empty files clears jumpOpen; restoring files keeps it closed until reopened.
	openAndCheck("before-empty")
	data.Files = nil
	state.Refresh()
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleTextField, "Jump to file"); open {
		t.Fatal("quick-jump must close when data.Files becomes empty")
	}
	data.Files = origFiles
	state.Refresh()
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleTextField, "Jump to file"); open {
		t.Fatal("quick-jump must stay closed after data.Files repopulates")
	}

	// 2. Reopen autofocuses again -> scope change closes quick-jump.
	openAndCheck("before-scope")
	data.Scope = changespanel.ScopeBranch
	state.Refresh()
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleTextField, "Jump to file"); open {
		t.Fatal("quick-jump must close on scope change")
	}

	// 3. Open -> window hidden closes quick-jump.
	openAndCheck("before-hide")
	tt.SetWindowHidden(true)
	tt.Frame()
	tt.SetWindowHidden(false)
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleTextField, "Jump to file"); open {
		t.Fatal("quick-jump must close when window hides")
	}

	// 4. Open quick-jump -> unmount -> remount resets cleanly.
	openAndCheck("before-unmount")
	mounted.Set(false)
	tt.Frame()
	mounted.Set(true)
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleTextField, "Jump to file"); open {
		t.Fatal("quick-jump must reset on panel unmount")
	}
}

func TestChangesPanelQuickJumpShortcuts(t *testing.T) {
	data := sampleChangesData()
	state := &changespanel.State{}
	opts := changespanel.Options{Width: 760}
	tt := newChangesTester(t, state, &data, &opts, 760, 640, theme.AppearanceDark, "en")

	for _, tc := range []struct {
		name string
		mod  ui.Modifiers
	}{
		{"cmd-p", ui.Cmd},
		{"ctrl-p", ui.Ctrl},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Ensure focus resides inside ChangesPanel (on filter input in docked index).
			clickCenter(t, tt, ui.RoleTextField, "Filter files…")
			// Plain typing and IME composition must NOT open quick-jump.
			tt.Compose("p", 1)
			tt.Compose("", 0)
			if _, open := tt.AccessByRole(ui.RoleTextField, "Jump to file"); open {
				t.Fatal("IME composition opened quick-jump unexpectedly")
			}

			tt.Key(tc.mod, ui.KeyP)
			tt.Frame()
			search, ok := tt.AccessByRole(ui.RoleTextField, "Jump to file")
			if !ok || !search.Focused {
				t.Fatalf("%s did not open and focus quick-jump input (ok=%v focused=%v)", tc.name, ok, search.Focused)
			}
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
		})
	}

	// Empty snapshot ignores shortcut.
	data.Files = nil
	state.Refresh()
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyP)
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleTextField, "Jump to file"); open {
		t.Fatal("shortcut must not open quick-jump when there are no files")
	}
}

func TestChangesPanelFileMenuOpenFilePrecedence(t *testing.T) {
	data := sampleChangesData()
	firstPath := data.Files[0].Path
	state := &changespanel.State{}

	var tabOpened, wsOpened []string
	opts := changespanel.Options{
		Width:             760,
		OnOpenFileInTab:   func(p string) { tabOpened = append(tabOpened, p) },
		OnOpenInWorkspace: func(p string) { wsOpened = append(wsOpened, p) },
	}
	tt := newChangesTester(t, state, &data, &opts, 760, 640, theme.AppearanceDark, "en")

	// When both callbacks are wired, the file menu's open-file action matches header precedence (OnOpenFileInTab).
	hoverChangeRow(t, tt, firstPath)
	clickCenter(t, tt, ui.RoleMenuButton, "File actions: "+firstPath)
	tt.Frame()
	clickCenter(t, tt, ui.RoleMenuItem, "Open in main tab")
	tt.Frame()
	if len(tabOpened) != 1 || tabOpened[0] != firstPath || len(wsOpened) != 0 {
		t.Fatalf("expected OnOpenFileInTab precedence: tab=%v ws=%v", tabOpened, wsOpened)
	}

	// Falling back to OnOpenInWorkspace when OnOpenFileInTab is nil.
	tabOpened = nil
	opts.OnOpenFileInTab = nil
	tt2 := newChangesTester(t, &changespanel.State{}, &data, &opts, 760, 640, theme.AppearanceDark, "en")
	hoverChangeRow(t, tt2, firstPath)
	clickCenter(t, tt2, ui.RoleMenuButton, "File actions: "+firstPath)
	tt2.Frame()
	clickCenter(t, tt2, ui.RoleMenuItem, "Open in main tab")
	tt2.Frame()
	if len(tabOpened) != 0 || len(wsOpened) != 1 || wsOpened[0] != firstPath {
		t.Fatalf("expected fallback to OnOpenInWorkspace: tab=%v ws=%v", tabOpened, wsOpened)
	}

	// Right-clicking the file header row opens the same action menu with Open in main tab.
	wsOpened = nil
	rowBtn, ok := tt2.AccessByRole(ui.RoleButton, firstPath)
	if !ok {
		t.Fatalf("missing file header button %q", firstPath)
	}
	tt2.RightClickAt(ui.Point{X: rowBtn.Bounds.X + 40, Y: rowBtn.Bounds.Y + rowBtn.Bounds.H/2})
	tt2.Frame()
	clickCenter(t, tt2, ui.RoleMenuItem, "Open in main tab")
	tt2.Frame()
	if len(wsOpened) != 1 || wsOpened[0] != firstPath {
		t.Fatalf("expected header right-click Open in main tab: ws=%v", wsOpened)
	}
}

func TestChangesPanelRTLSplitterStaysPhysicallyAligned(t *testing.T) {
	const panelW = float32(760)
	for _, tc := range []struct {
		name     string
		pos      changespanel.IndexPosition
		wantSeam float32
		dragDX   float32 // physical drag delta that should widen the docked index
		widenKey ui.Key
	}{
		{name: "left-docked", pos: changespanel.IndexLeft, wantSeam: 220, dragDX: 30, widenKey: ui.KeyRight},
		{name: "right-docked", pos: changespanel.IndexRight, wantSeam: panelW - 220, dragDX: -30, widenKey: ui.KeyLeft},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := &changespanel.State{}
			prefs := changespanel.Prefs{
				IndexPosition: tc.pos,
				IndexWidth:    220,
			}
			data := sampleChangesData()
			opts := changespanel.Options{
				Width: panelW,
				Prefs: &prefs,
			}
			tt := newChangesTester(t, state, &data, &opts, int(panelW), 600, theme.AppearanceDark, "en")
			tt.SetDirection(ui.RightToLeft)
			tt.Frame()
			tt.Frame()

			splitter, ok := tt.AccessByRole(ui.RoleSplitter, "")
			if !ok {
				t.Fatal("missing docked changes index splitter in RTL")
			}
			cx := splitter.Bounds.X + splitter.Bounds.W/2
			cy := splitter.Bounds.Y + splitter.Bounds.H/2
			if diff := cx - tc.wantSeam; diff < -1.5 || diff > 1.5 {
				t.Fatalf("RTL %s splitter center=%.1f, want %.1f (bounds=%+v)", tc.name, cx, tc.wantSeam, splitter.Bounds)
			}

			// Dragging in the physical widening direction increases IndexWidth.
			tt.Press(ui.Point{X: cx, Y: cy}, 0)
			tt.MoveTo(ui.Point{X: cx + tc.dragDX, Y: cy})
			tt.Release(ui.Point{X: cx + tc.dragDX, Y: cy})
			tt.Frame()
			if diff := prefs.IndexWidth - 250; diff < -1 || diff > 1 {
				t.Fatalf("RTL %s drag width=%.1f, want 250", tc.name, prefs.IndexWidth)
			}

			// Keyboard arrow in the physical widening direction increases IndexWidth further.
			splitter, _ = tt.AccessByRole(ui.RoleSplitter, "")
			beforeKey := prefs.IndexWidth
			tt.ClickAt(ui.Point{X: splitter.Bounds.X + splitter.Bounds.W/2, Y: splitter.Bounds.Y + splitter.Bounds.H/2})
			tt.Frame()
			tt.Key(0, tc.widenKey)
			tt.Frame()
			if prefs.IndexWidth <= beforeKey {
				t.Fatalf("RTL %s widen key did not increase IndexWidth: before=%.1f after=%.1f", tc.name, beforeKey, prefs.IndexWidth)
			}
		})
	}
}

func TestChangesIndexGroupCardExplicitReduceMotionInstant(t *testing.T) {
	state := &changespanel.State{}
	prefs := changespanel.Prefs{}
	data := sampleChangesData()
	builds := 0
	tt := panelTester(t, func() {
		builds++
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		motion.Adopt(motion.Policy{ReduceMotion: true})
		changespanel.Panel(state, ui.NewSignal(&data), changespanel.Options{
			Width: 760,
			Prefs: &prefs,
		})
	}, 760, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: false}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	disc, ok := tt.AccessByRole(ui.RoleDisclosure, "Staged")
	if !ok {
		t.Fatal("missing Staged disclosure in Panel docked index")
	}
	// Toggle Staged closed: must settle immediately without scheduling frames.
	tt.ClickAt(ui.Point{X: disc.Bounds.X + 30, Y: disc.Bounds.Y + disc.Bounds.H/2})
	tt.Frame()
	if state.StagedOpen == nil || *state.StagedOpen {
		t.Fatal("clicking Staged did not collapse group")
	}
	if tt.FrameRequested() {
		t.Fatal("Panel Staged group toggle scheduled animation frames under explicit ReduceMotion")
	}
	before := builds
	tt.Advance(60 * time.Millisecond)
	if builds != before {
		t.Fatalf("Panel group toggle ran %d intermediate animation rebuilds under explicit ReduceMotion", builds-before)
	}
}

func hoverChangeRow(t *testing.T, tt *ui.Tester, path string) {
	t.Helper()
	rowBtn, ok := tt.AccessByRole(ui.RoleButton, path)
	if !ok {
		t.Fatalf("missing change row button %q", path)
	}
	tt.MoveTo(ui.Point{X: rowBtn.Bounds.X + min(float32(40), rowBtn.Bounds.W/2), Y: rowBtn.Bounds.Y + rowBtn.Bounds.H/2})
	tt.Frame()
}

func rgbIs(px color.RGBA, want style.Color) bool {
	return px.R == want.R && px.G == want.G && px.B == want.B
}

func hasRGBNear(img *image.RGBA, cx, cy, r int, want style.Color) bool {
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			if rgbIs(img.RGBAAt(cx+dx, cy+dy), want) {
				return true
			}
		}
	}
	return false
}

// assertHollowRingInk verifies that the interior around (cx, cy) stays purely
// bg (no checkmark or solid fill) while the surrounding ring paints anti-aliased
// ink matching wantInk over bg (neither missing nor over-bright from a stronger token).
func assertHollowRingInk(t *testing.T, img *image.RGBA, cx, cy int, wantInk, bg style.Color, phase string) {
	t.Helper()
	for dy := -2; dy <= 2; dy++ {
		for dx := -2; dx <= 2; dx++ {
			if px := img.RGBAAt(cx+dx, cy+dy); !rgbIs(px, bg) {
				t.Fatalf("%s: hollow circle interior (%d,%d) = %+v, want bg %+v", phase, cx+dx, cy+dy, px, bg)
			}
		}
	}
	dr := float64(wantInk.R) - float64(bg.R)
	dg := float64(wantInk.G) - float64(bg.G)
	db := float64(wantInk.B) - float64(bg.B)
	denom := dr*dr + dg*dg + db*db
	var maxT float64
	for dy := -7; dy <= 7; dy++ {
		for dx := -7; dx <= 7; dx++ {
			if dx*dx+dy*dy < 16 {
				continue
			}
			px := img.RGBAAt(cx+dx, cy+dy)
			if rgbIs(px, bg) {
				continue
			}
			pr := float64(px.R) - float64(bg.R)
			pg := float64(px.G) - float64(bg.G)
			pb := float64(px.B) - float64(bg.B)
			tVal := (pr*dr + pg*dg + pb*db) / denom
			if tVal > 1.08 {
				t.Fatalf("%s: ring pixel (%d,%d) = %+v overshoots target ink %+v over bg %+v (t=%.2f)",
					phase, cx+dx, cy+dy, px, wantInk, bg, tVal)
			}
			clamped := max(0.0, min(1.0, tVal))
			errR := math.Abs(pr - clamped*dr)
			errG := math.Abs(pg - clamped*dg)
			errB := math.Abs(pb - clamped*db)
			if errR <= 4 && errG <= 4 && errB <= 4 && tVal > maxT {
				maxT = tVal
			}
		}
	}
	if maxT < 0.65 {
		t.Fatalf("%s: hollow ring missing target ink %+v over bg %+v around (%d,%d) (peak coverage=%.2f)",
			phase, wantInk, bg, cx, cy, maxT)
	}
}

func TestChangesPanelViewedDiscContrastAndHoverReveal(t *testing.T) {
	modes := []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"light", theme.AppearanceLight},
		{"dark", theme.AppearanceDark},
		{"black", theme.AppearanceBlack},
	}
	for _, m := range modes {
		t.Run(m.name, func(t *testing.T) {
			data := sampleChangesData()
			firstPath := data.Files[0].Path
			state := &changespanel.State{}
			opts := changespanel.Options{
				Width:             560,
				OnOpenFileInTab:   func(string) {},
				OnOpenInWorkspace: func(string) {},
			}
			tt := newChangesTester(t, state, &data, &opts, 560, 480, m.mode, "en")
			tt.MoveTo(ui.Point{X: 555, Y: 475})
			tt.Frame()

			// At rest, secondary row-tail actions hide while the viewed toggle stays visible.
			if _, ok := tt.AccessByRole(ui.RoleButton, "Open in main tab: "+firstPath); ok {
				t.Fatal("open-in-tab button must hide on unhovered row")
			}
			if _, ok := tt.AccessByRole(ui.RoleMenuButton, "File actions: "+firstPath); ok {
				t.Fatal("file actions trigger must hide on unhovered row")
			}
			viewedRest, ok := tt.AccessByRole(ui.RoleToggleButton, "Mark as viewed: "+firstPath)
			if !ok {
				t.Fatal("viewed toggle must stay visible at rest")
			}

			// Hovering reveals open-in-tab and file menu without shifting the viewed button.
			hoverChangeRow(t, tt, firstPath)
			openFirst, ok := tt.AccessByRole(ui.RoleButton, "Open in main tab: "+firstPath)
			if !ok {
				t.Fatal("hovering change row must reveal open-in-tab button")
			}
			menuFirst, ok := tt.AccessByRole(ui.RoleMenuButton, "File actions: "+firstPath)
			if !ok {
				t.Fatal("hovering change row must reveal file actions trigger")
			}
			viewedHovered, ok := tt.AccessByRole(ui.RoleToggleButton, "Mark as viewed: "+firstPath)
			if !ok || viewedHovered.Bounds.X != viewedRest.Bounds.X {
				t.Fatalf("viewed button shifted on hover: rest=%.1f hover=%.1f", viewedRest.Bounds.X, viewedHovered.Bounds.X)
			}

			// Hovering an added-only row (+12 with no deletions) must align its
			// hover-revealed actions on the exact same vertical rail as a +18/-4 row.
			secondPath := data.Files[1].Path
			hoverChangeRow(t, tt, secondPath)
			openSecond, ok := tt.AccessByRole(ui.RoleButton, "Open in main tab: "+secondPath)
			if !ok {
				t.Fatal("hovering second change row must reveal open-in-tab button")
			}
			menuSecond, ok := tt.AccessByRole(ui.RoleMenuButton, "File actions: "+secondPath)
			if !ok {
				t.Fatal("hovering second change row must reveal file actions trigger")
			}
			if openSecond.Bounds.X != openFirst.Bounds.X || menuSecond.Bounds.X != menuFirst.Bounds.X {
				t.Fatalf("hover-revealed row actions misaligned across rows with differing diff stats: row0=(open=%.1f menu=%.1f) row1=(open=%.1f menu=%.1f)",
					openFirst.Bounds.X, menuFirst.Bounds.X, openSecond.Bounds.X, menuSecond.Bounds.X)
			}

			// Toggle viewed on and move pointer away: secondary actions must re-hide
			// (KeepFocus prevents mouse click from pinning FocusWithin on the row) and
			// solid disc must render primary ink over the quiet header surface.
			tt.MoveTo(ui.Point{X: 555, Y: 475})
			tt.Frame()
			cx := int(viewedRest.Bounds.X + viewedRest.Bounds.W/2)
			cy := int(viewedRest.Bounds.Y + viewedRest.Bounds.H/2)
			clickCenter(t, tt, ui.RoleToggleButton, "Mark as viewed: "+firstPath)
			tt.MoveTo(ui.Point{X: 555, Y: 475})
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleButton, "Open in main tab: "+firstPath); ok {
				t.Fatal("open-in-tab button must hide again after clicking viewed and moving pointer away")
			}
			if _, ok := tt.AccessByRole(ui.RoleMenuButton, "File actions: "+firstPath); ok {
				t.Fatal("file actions trigger must hide again after clicking viewed and moving pointer away")
			}
			viewedAfter, ok := tt.AccessByRole(ui.RoleToggleButton, "Mark as not viewed: "+firstPath)
			if !ok || !viewedAfter.Checked {
				t.Fatalf("viewed toggle must report RoleToggleButton with Checked=true: ok=%v checked=%v", ok, viewedAfter.Checked)
			}
			tok := theme.NewAppearance(theme.AppearanceOptions{Mode: m.mode}).Tokens()
			if !hasRGBNear(tt.Image(), cx, cy, 5, tok.Text.Primary) {
				t.Fatalf("viewed solid disc missing primary ink %+v around (%d,%d)", tok.Text.Primary, cx, cy)
			}
		})
	}
}

func TestChangesPanelUnviewedHollowCircleAndReviewedSolidDisc(t *testing.T) {
	modes := []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"light", theme.AppearanceLight},
		{"dark", theme.AppearanceDark},
		{"black", theme.AppearanceBlack},
	}
	for _, m := range modes {
		t.Run(m.name, func(t *testing.T) {
			data := sampleChangesData()
			firstPath := data.Files[0].Path
			state := &changespanel.State{}
			disabledSig := ui.NewSignal(false)
			opts := changespanel.Options{
				Width:             560,
				OnOpenFileInTab:   func(string) {},
				OnOpenInWorkspace: func(string) {},
			}
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: m.mode})
			dataSig := ui.NewSignal(&data)
			tt := panelTester(t, func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Disabled(disabledSig).Children(func() {
					changespanel.Panel(state, dataSig, opts)
				})
			}, 560, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.Frame()
			tt.MoveTo(ui.Point{X: 555, Y: 475})
			tt.Frame()

			viewedRest, ok := tt.AccessByRole(ui.RoleToggleButton, "Mark as viewed: "+firstPath)
			if !ok || viewedRest.Checked {
				t.Fatalf("unviewed toggle must expose RoleToggleButton Checked=false: ok=%v checked=%v", ok, viewedRest.Checked)
			}

			tok := app.Tokens()
			headerBg := theme.Composite(tok.Surface.Subtle, tok.Surface.Canvas)
			hoverBg := theme.Composite(tok.Action.GhostHover, headerBg)
			cx := int(viewedRest.Bounds.X + viewedRest.Bounds.W/2)
			cy := int(viewedRest.Bounds.Y + viewedRest.Bounds.H/2)
			faceX := int(viewedRest.Bounds.X + 3)
			faceY := cy

			// 1. Unviewed at rest: quiet transparent background + muted hollow circle (no checkmark).
			restImg := tt.Image()
			if face := restImg.RGBAAt(faceX, faceY); !rgbIs(face, headerBg) {
				t.Fatalf("unviewed face = %+v, want quiet header bg %+v", face, headerBg)
			}
			assertHollowRingInk(t, restImg, cx, cy, tok.Text.Muted, headerBg, "unviewed-rest")

			// 2. Unviewed hover: native quiet hover feedback + primary hollow circle + concise tooltip, Checked stays false.
			tt.MoveTo(ui.Point{X: float32(cx), Y: float32(cy)})
			tt.Frame()
			hoveredInfo, ok := tt.AccessByRole(ui.RoleToggleButton, "Mark as viewed: "+firstPath)
			if !ok || hoveredInfo.Checked {
				t.Fatalf("hovering unviewed toggle must keep Checked=false: ok=%v checked=%v", ok, hoveredInfo.Checked)
			}
			hoverImg := tt.Image()
			if face := hoverImg.RGBAAt(faceX, faceY); !rgbIs(face, hoverBg) {
				t.Fatalf("unviewed hover face = %+v, want quiet hover bg %+v", face, hoverBg)
			}
			if tok.HighContrast {
				wantEdge := theme.Composite(tok.Action.GhostBorderHover, headerBg)
				if !hasRGBNear(hoverImg, int(viewedRest.Bounds.X), cy, 1, wantEdge) {
					t.Fatalf("unviewed hover missing HC quiet border %+v", wantEdge)
				}
			}
			assertHollowRingInk(t, hoverImg, cx, cy, tok.Text.Primary, hoverBg, "unviewed-hover")

			tt.Advance(700 * time.Millisecond)
			hoveredInfo, _ = tt.AccessByRole(ui.RoleToggleButton, "Mark as viewed: "+firstPath)
			if _, hasTip := tt.AccessByRole(ui.RoleTooltip, ""); !hasTip || hoveredInfo.Description != "Mark as viewed" || !tt.HasText("Mark as viewed") {
				t.Fatalf("unviewed hover missing concise tooltip \"Mark as viewed\": hasTip=%v desc=%q texts=%v", hasTip, hoveredInfo.Description, tt.Texts())
			}
			// Live locale switch must keep the concise tooltip rather than reverting to the full label.
			tt.SetLocale("zh-Hans")
			tt.Frame()
			if zhInfo, ok := tt.AccessByRole(ui.RoleToggleButton, "标记为已审阅: "+firstPath); !ok || zhInfo.Description != "标记为已审阅" {
				t.Fatalf("live locale switch lost concise tooltip: ok=%v desc=%q", ok, zhInfo.Description)
			}
			tt.SetLocale("en")
			tt.Frame()

			// 3. Disabling an ancestor while hovered must drop hover fill and show disabled hollow ink on Frame 1.
			disabledSig.Set(true)
			tt.Frame()
			disHoverInfo, ok := tt.AccessByRole(ui.RoleToggleButton, "Mark as viewed: "+firstPath)
			if !ok || !disHoverInfo.Disabled || disHoverInfo.Checked {
				t.Fatalf("disabled unviewed toggle state mismatch on frame 1: ok=%v dis=%v checked=%v", ok, disHoverInfo.Disabled, disHoverInfo.Checked)
			}
			disHoverImg := tt.Image()
			if face := disHoverImg.RGBAAt(faceX, faceY); !rgbIs(face, headerBg) {
				t.Fatalf("disabled-while-hovered face on frame 1 = %+v, want header bg %+v", face, headerBg)
			}
			assertHollowRingInk(t, disHoverImg, cx, cy, tok.Disabled.Icon, headerBg, "unviewed-disabled-frame1")
			tt.ClickAt(ui.Point{X: float32(cx), Y: float32(cy)})
			tt.Frame()
			if state.IsViewed(firstPath, data.Files[0].Revision) {
				t.Fatal("clicking disabled toggle must not mark file viewed")
			}

			// Re-enable and move pointer away to restore resting state.
			disabledSig.Set(false)
			tt.MoveTo(ui.Point{X: 555, Y: 475})
			tt.Frame()

			// 4. Keyboard Space and Enter toggle reviewed state while retaining keyboard focus.
			if err := tt.Focus("Mark as viewed: " + firstPath); err != nil {
				t.Fatalf("focus unviewed toggle: %v", err)
			}
			tt.Frame()
			tt.Key(0, ui.KeySpace)
			tt.Frame()
			if !state.IsViewed(firstPath, data.Files[0].Revision) || !tt.HasText("1/4") {
				t.Fatalf("Space did not mark file viewed: viewed=%v texts=%v", state.IsViewed(firstPath, data.Files[0].Revision), tt.Texts())
			}
			viewedAfterSpace, ok := tt.AccessByRole(ui.RoleToggleButton, "Mark as not viewed: "+firstPath)
			if !ok || !viewedAfterSpace.Checked || !viewedAfterSpace.Focused {
				t.Fatalf("after Space: ok=%v checked=%v focused=%v", ok, viewedAfterSpace.Checked, viewedAfterSpace.Focused)
			}
			// Enter unmarks and re-marks while retaining focus.
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			unmarked, ok := tt.AccessByRole(ui.RoleToggleButton, "Mark as viewed: "+firstPath)
			if !ok || unmarked.Checked || !unmarked.Focused || state.IsViewed(firstPath, data.Files[0].Revision) {
				t.Fatalf("Enter did not unmark viewed while keeping focus: ok=%v checked=%v focused=%v", ok, unmarked.Checked, unmarked.Focused)
			}
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			remarked, ok := tt.AccessByRole(ui.RoleToggleButton, "Mark as not viewed: "+firstPath)
			if !ok || !remarked.Checked || !remarked.Focused || !state.IsViewed(firstPath, data.Files[0].Revision) {
				t.Fatalf("Enter did not re-mark viewed while keeping focus: ok=%v checked=%v focused=%v", ok, remarked.Checked, remarked.Focused)
			}

			// 5. Reviewed resting state: quiet transparent face (no selection box), solid primary disc + headerBg checkmark cutout, concise tooltip.
			tt.Key(0, ui.KeyTab)
			tt.MoveTo(ui.Point{X: float32(cx), Y: float32(cy)})
			tt.Advance(700 * time.Millisecond)
			reviewedHover, ok := tt.AccessByRole(ui.RoleToggleButton, "Mark as not viewed: "+firstPath)
			if !ok || reviewedHover.Description != "Mark as not viewed" || !tt.HasText("Mark as not viewed") {
				t.Fatalf("reviewed hover missing concise tooltip \"Mark as not viewed\": ok=%v desc=%q", ok, reviewedHover.Description)
			}
			if _, hasTip := tt.AccessByRole(ui.RoleTooltip, ""); !hasTip {
				t.Fatal("reviewed hover did not show tooltip")
			}
			tt.MoveTo(ui.Point{X: 555, Y: 475})
			tt.Frame()
			reviewedImg := tt.Image()
			if face := reviewedImg.RGBAAt(faceX, faceY); !rgbIs(face, headerBg) {
				t.Fatalf("reviewed resting face = %+v, want quiet header bg %+v", face, headerBg)
			}
			if !hasRGBNear(reviewedImg, cx, cy, 5, tok.Text.Primary) {
				t.Fatalf("reviewed solid disc missing primary ink %+v around (%d,%d)", tok.Text.Primary, cx, cy)
			}
			if !hasRGBNear(reviewedImg, cx, cy, 3, headerBg) {
				t.Fatalf("reviewed solid disc missing headerBg checkmark cutout %+v around (%d,%d)", headerBg, cx, cy)
			}

			// 6. Disabling ancestor switches reviewed disc to disabled icon ink on Frame 1.
			disabledSig.Set(true)
			tt.Frame()
			viewedDis, ok := tt.AccessByRole(ui.RoleToggleButton, "Mark as not viewed: "+firstPath)
			if !ok || !viewedDis.Disabled || !viewedDis.Checked {
				t.Fatalf("disabled reviewed toggle mismatch on frame 1: ok=%v dis=%v checked=%v", ok, viewedDis.Disabled, viewedDis.Checked)
			}
			disReviewedImg := tt.Image()
			if face := disReviewedImg.RGBAAt(faceX, faceY); !rgbIs(face, headerBg) {
				t.Fatalf("disabled reviewed face on frame 1 = %+v, want header bg %+v", face, headerBg)
			}
			if !hasRGBNear(disReviewedImg, cx, cy, 5, tok.Disabled.Icon) {
				t.Fatalf("disabled reviewed disc missing disabled icon ink %+v on frame 1", tok.Disabled.Icon)
			}
			if hasRGBNear(disReviewedImg, cx, cy, 5, tok.Text.Primary) {
				t.Fatalf("disabled reviewed disc still painted primary ink %+v on frame 1", tok.Text.Primary)
			}
			if got := tt.OwnedWrites(); len(got) > 0 {
				t.Fatalf("unexpected owned writes: %v", got)
			}
		})
	}
}
