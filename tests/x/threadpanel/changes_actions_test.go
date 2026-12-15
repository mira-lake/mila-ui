package threadpanel_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/threadpanel"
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

	t.Run("revision-bump-clears-draft", func(t *testing.T) {
		data := threadpanel.ChangesData{
			Scope: threadpanel.ChangeScopeUncommitted,
			Files: []threadpanel.ChangeFile{{
				Path: "pkg/a.go", Revision: "rev-1", Added: 1, Deleted: 1,
				OldText: "package a\nvar v = 1\n", NewText: "package a\nvar v = 2\n",
			}},
		}
		state := &threadpanel.ChangesState{}
		state.ExpandAll(data.Files)
		var added []threadpanel.ChangeReviewNote
		opts := threadpanel.ChangesOptions{
			Width:     760,
			OnAddNote: func(n threadpanel.ChangeReviewNote) { added = append(added, n) },
		}
		tt := newChangesTester(t, state, &data, &opts, 760, 640, theme.AppearanceDark, "en")
		openDraftWithText(t, tt, "var v = 2", "stale draft")

		data.Files[0].Revision = "rev-2"

		state.Refresh()
		tt.Frame()
		if tt.HasText("Add to queue") || tt.HasText("stale draft") {
			t.Fatal("revision bump must clear inline draft immediately")
		}
		if len(added) != 0 {
			t.Fatalf("unexpected submitted notes: %+v", added)
		}
	})

	t.Run("scope-switch-clears-draft", func(t *testing.T) {
		data := threadpanel.ChangesData{
			Scope: threadpanel.ChangeScopeUncommitted,
			Files: []threadpanel.ChangeFile{{
				Path: "pkg/a.go", Revision: "rev-1", Added: 1, Deleted: 1,
				OldText: "package a\nvar v = 1\n", NewText: "package a\nvar v = 2\n",
			}},
		}
		state := &threadpanel.ChangesState{}
		state.ExpandAll(data.Files)
		opts := threadpanel.ChangesOptions{Width: 760, OnAddNote: func(threadpanel.ChangeReviewNote) {}}
		tt := newChangesTester(t, state, &data, &opts, 760, 640, theme.AppearanceDark, "en")
		openDraftWithText(t, tt, "var v = 2", "scope draft")

		data.Scope = threadpanel.ChangeScopeBranch

		state.Refresh()
		tt.Frame()
		if tt.HasText("Add to queue") {
			t.Fatal("scope switch must clear inline draft")
		}
		// Returning to the prior scope must NOT resurrect the cleared draft.
		data.Scope = threadpanel.ChangeScopeUncommitted
		state.Refresh()
		tt.Frame()
		if tt.HasText("Add to queue") || tt.HasText("scope draft") {
			t.Fatal("returning to prior scope resurrected cleared draft")
		}
	})

	t.Run("delete-recreate-clears-draft", func(t *testing.T) {
		orig := threadpanel.ChangeFile{
			Path: "pkg/a.go", Revision: "rev-1", Added: 1, Deleted: 1,
			OldText: "package a\nvar v = 1\n", NewText: "package a\nvar v = 2\n",
		}
		data := threadpanel.ChangesData{
			Scope: threadpanel.ChangeScopeUncommitted,
			Files: []threadpanel.ChangeFile{orig},
		}
		state := &threadpanel.ChangesState{}
		state.ExpandAll(data.Files)
		opts := threadpanel.ChangesOptions{Width: 760, OnAddNote: func(threadpanel.ChangeReviewNote) {}}
		tt := newChangesTester(t, state, &data, &opts, 760, 640, theme.AppearanceDark, "en")
		openDraftWithText(t, tt, "var v = 2", "deleted draft")

		data.Files = nil

		state.Refresh()
		tt.Frame()
		data.Files = []threadpanel.ChangeFile{orig}
		state.Refresh()
		tt.Frame()
		if tt.HasText("Add to queue") || tt.HasText("deleted draft") {
			t.Fatal("file delete followed by recreate resurrected stale draft")
		}
	})

	t.Run("empty-revision-text-change-clears-draft", func(t *testing.T) {
		data := threadpanel.ChangesData{
			Scope: threadpanel.ChangeScopeUncommitted,
			Files: []threadpanel.ChangeFile{{
				Path: "pkg/a.go", Revision: "", Added: 1, Deleted: 1,
				OldText: "package a\nvar v = 1\n", NewText: "package a\nvar v = 2\n",
			}},
		}
		state := &threadpanel.ChangesState{}
		state.ExpandAll(data.Files)
		opts := threadpanel.ChangesOptions{Width: 760, OnAddNote: func(threadpanel.ChangeReviewNote) {}}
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
	data := threadpanel.ChangesData{
		Scope:        threadpanel.ChangeScopeUncommitted,
		AllowStaging: true,
		Files: []threadpanel.ChangeFile{
			{Path: "pkg/shared.go", Revision: "rev-s", Staged: true, Added: 1, Deleted: 1, OldText: stagedOld, NewText: stagedNew},
			{Path: "pkg/shared.go", Revision: "rev-u", Staged: false, Added: 1, Deleted: 1, OldText: unstagedOld, NewText: unstagedNew},
		},
	}
	state := &threadpanel.ChangesState{
		ShowFullFile: map[string]bool{"pkg/shared.go": true},
	}
	state.ExpandAll(data.Files)
	var added []threadpanel.ChangeReviewNote
	opts := threadpanel.ChangesOptions{
		Width: 780,
		OnAddNote: func(n threadpanel.ChangeReviewNote) {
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
	data.Notes = append(data.Notes, threadpanel.ChangeReviewNote{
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
	files := []threadpanel.ChangeFile{
		{Path: "", Revision: "empty", OldText: "x\n", NewText: "y\n"},
		{Path: "pkg/shared.go", Revision: "rev-s1", Staged: true, Added: 1, OldText: "a\n", NewText: "KEPT_STAGED\n"},
		{Path: "pkg/shared.go", Revision: "rev-s2", Staged: true, Added: 1, OldText: "a\n", NewText: "DROPPED_STAGED_DUP\n"},
		{Path: "pkg/shared.go", Revision: "rev-u1", Staged: false, Added: 1, OldText: "b\n", NewText: "KEPT_UNSTAGED\n"},
		{Path: "pkg/shared.go", Revision: "rev-u2", Staged: false, Added: 1, OldText: "b\n", NewText: "DROPPED_UNSTAGED_DUP\n"},
	}

	data := threadpanel.ChangesData{
		Scope:        threadpanel.ChangeScopeUncommitted,
		AllowStaging: true,
		Files:        files,
	}
	state := &threadpanel.ChangesState{}
	state.ExpandAll(data.Files)
	opts := threadpanel.ChangesOptions{Width: 780}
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
	state := &threadpanel.ChangesState{}
	prefs := &threadpanel.ChangesPrefs{}
	opts := threadpanel.ChangesOptions{Prefs: prefs}
	tt := newChangesTester(t, state, &data, &opts, 820, 640, theme.AppearanceDark, "en")

	// Wide (>= 620 DIP): docked index visible with draggable splitter.
	splitter, ok := tt.AccessByRole(ui.RoleSplitter, "File index divider")
	if !ok {
		t.Fatal("missing File index divider splitter in wide ChangesPanel")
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

	// Switch IndexPosition to FilesTreeLeft via ··· menu.
	openOptionsMenu(t, tt)
	if err := tt.Click("Index position"); err != nil {
		t.Fatalf("open Index position submenu: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Left"); err != nil {
		t.Fatalf("select Left index position: %v", err)
	}
	tt.Frame()
	if prefs.IndexPosition != threadpanel.FilesTreeLeft {
		t.Fatalf("IndexPosition = %v, want FilesTreeLeft", prefs.IndexPosition)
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
		t.Fatalf("expected index left of stream under FilesTreeLeft: tree=%+v stream=%+v", treeRow.Bounds, streamHdr.Bounds)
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
	state := &threadpanel.ChangesState{}
	opts := threadpanel.ChangesOptions{Width: 480}
	mounted := ui.NewSignal(true)
	dataSig := ui.NewSignal(&data)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tt := panelTester(t, func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ui.Show(mounted.Get, func() {
				threadpanel.ChangesPanel(state, dataSig, opts).Key("panel")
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
	data.Scope = threadpanel.ChangeScopeBranch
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
	state := &threadpanel.ChangesState{}
	opts := threadpanel.ChangesOptions{Width: 760}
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
	state := &threadpanel.ChangesState{}

	var tabOpened, wsOpened []string
	opts := threadpanel.ChangesOptions{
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
	tt2 := newChangesTester(t, &threadpanel.ChangesState{}, &data, &opts, 760, 640, theme.AppearanceDark, "en")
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
		pos      threadpanel.FilesTreePosition
		wantSeam float32
		dragDX   float32 // physical drag delta that should widen the docked index
		widenKey ui.Key
	}{
		{name: "left-docked", pos: threadpanel.FilesTreeLeft, wantSeam: 220, dragDX: 30, widenKey: ui.KeyRight},
		{name: "right-docked", pos: threadpanel.FilesTreeRight, wantSeam: panelW - 220, dragDX: -30, widenKey: ui.KeyLeft},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := &threadpanel.ChangesState{}
			prefs := threadpanel.ChangesPrefs{
				IndexPosition: tc.pos,
				IndexWidth:    220,
			}
			data := sampleChangesData()
			opts := threadpanel.ChangesOptions{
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
	state := &threadpanel.ChangesState{}
	prefs := threadpanel.ChangesPrefs{}
	data := sampleChangesData()
	builds := 0
	tt := panelTester(t, func() {
		builds++
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		motion.Adopt(motion.Policy{ReduceMotion: true})
		threadpanel.ChangesPanel(state, ui.NewSignal(&data), threadpanel.ChangesOptions{
			Width: 760,
			Prefs: &prefs,
		})
	}, 760, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: false}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	disc, ok := tt.AccessByRole(ui.RoleDisclosure, "Staged")
	if !ok {
		t.Fatal("missing Staged disclosure in ChangesPanel docked index")
	}
	// Toggle Staged closed: must settle immediately without scheduling frames.
	tt.ClickAt(ui.Point{X: disc.Bounds.X + 30, Y: disc.Bounds.Y + disc.Bounds.H/2})
	tt.Frame()
	if state.StagedOpen == nil || *state.StagedOpen {
		t.Fatal("clicking Staged did not collapse group")
	}
	if tt.FrameRequested() {
		t.Fatal("ChangesPanel Staged group toggle scheduled animation frames under explicit ReduceMotion")
	}
	before := builds
	tt.Advance(60 * time.Millisecond)
	if builds != before {
		t.Fatalf("ChangesPanel group toggle ran %d intermediate animation rebuilds under explicit ReduceMotion", builds-before)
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
			state := &threadpanel.ChangesState{}
			opts := threadpanel.ChangesOptions{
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
			viewedRest, ok := tt.AccessByRole(ui.RoleButton, "Mark as viewed: "+firstPath)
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
			viewedHovered, ok := tt.AccessByRole(ui.RoleButton, "Mark as viewed: "+firstPath)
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
			// solid disc must differ distinctly from unviewed hollow disc.
			tt.MoveTo(ui.Point{X: 555, Y: 475})
			tt.Frame()
			beforeImg := tt.Image()
			cx := int(viewedRest.Bounds.X + viewedRest.Bounds.W/2)
			cy := int(viewedRest.Bounds.Y + viewedRest.Bounds.H/2)
			clickCenter(t, tt, ui.RoleButton, "Mark as viewed: "+firstPath)
			tt.MoveTo(ui.Point{X: 555, Y: 475})
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleButton, "Open in main tab: "+firstPath); ok {
				t.Fatal("open-in-tab button must hide again after clicking viewed and moving pointer away")
			}
			if _, ok := tt.AccessByRole(ui.RoleMenuButton, "File actions: "+firstPath); ok {
				t.Fatal("file actions trigger must hide again after clicking viewed and moving pointer away")
			}
			viewedAfter, ok := tt.AccessByRole(ui.RoleButton, "Mark as not viewed: "+firstPath)
			if !ok || !viewedAfter.Checked {
				t.Fatalf("viewed toggle must report Checked=true for assistive technology: ok=%v checked=%v", ok, viewedAfter.Checked)
			}
			afterImg := tt.Image()
			tok := theme.NewAppearance(theme.AppearanceOptions{Mode: m.mode}).Tokens()
			wantDisc := tok.Text.Primary
			var matchedDisc bool
			for dy := -5; dy <= 5; dy++ {
				for dx := -5; dx <= 5; dx++ {
					px := afterImg.RGBAAt(cx+dx, cy+dy)
					if px.R == wantDisc.R && px.G == wantDisc.G && px.B == wantDisc.B {
						matchedDisc = true
						break
					}
				}
				if matchedDisc {
					break
				}
			}
			if !matchedDisc {
				t.Fatalf("viewed solid disc missing primary ink %+v around (%d,%d)", wantDisc, cx, cy)
			}
			if beforeImg.RGBAAt(cx-4, cy) == afterImg.RGBAAt(cx-4, cy) && beforeImg.RGBAAt(cx+4, cy) == afterImg.RGBAAt(cx+4, cy) {
				t.Fatal("viewed toggle pixels did not change visibly between unviewed and viewed states")
			}
		})
	}
}
