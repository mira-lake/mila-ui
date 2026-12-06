package threadpanel_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

func sampleChangesData() threadpanel.ChangesData {
	return threadpanel.ChangesData{
		Scope:        threadpanel.ChangeScopeUncommitted,
		BaseLabel:    "main",
		AllowStaging: true,
		Files: []threadpanel.ChangeFile{
			{
				Path:     "internal/core/engine.go",
				Revision: "rev-engine-1",
				Staged:   true,
				Added:    18,
				Deleted:  4,
				OldText:  "package core\n\nfunc Run() int {\n\treturn 1\n}\n",
				NewText:  "package core\n\nfunc Run() int {\n\treturn 2\n}\n",
				Language: "go",
			},
			{
				Path:     "internal/core/engine_test.go",
				Revision: "rev-engtest-1",
				Staged:   true,
				IsTest:   true,
				Added:    12,
				Deleted:  0,
				OldText:  "package core\n",
				NewText:  "package core\n\nfunc TestRun() {}\n",
				Language: "go",
			},
			{
				Path:     "ui/app/panel.go",
				Revision: "rev-panel-1",
				Staged:   false,
				Added:    24,
				Deleted:  9,
				OldText:  "package app\n\nvar title = \"old\"\n",
				NewText:  "package app\n\nvar title = \"new\"\n",
				Language: "go",
			},
			{
				Path:     "ui/app/panel_test.go",
				Revision: "rev-paneltest-1",
				Staged:   false,
				IsTest:   true,
				Added:    6,
				Deleted:  2,
				OldText:  "package app\n",
				NewText:  "package app\n\nfunc TestPanel() {}\n",
				Language: "go",
			},
		},
		Notes: []threadpanel.ChangeReviewNote{
			{
				ID:   "n1",
				Path: "internal/core/engine.go",
				Line: 4,
				Body: "Return named constant instead of magic number.",
			},
			{
				ID:   "n2",
				Path: "ui/app/panel.go",
				Line: 3,
				Body: "Localize the panel title text.",
			},
			{
				ID:   "n3",
				Path: "internal/core/engine.go",
				Line: 3,
				Body: "Document zero-value behavior.",
			},
		},
	}
}

func newChangesTester(
	state *threadpanel.ChangesState,
	data *threadpanel.ChangesData,
	opts *threadpanel.ChangesOptions,
	width, height int,
	mode theme.AppearanceMode,
	locale string,
) *ui.Tester {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, app)
		o := *opts
		o.ReduceMotion = true
		threadpanel.ChangesPanel(c, state, *data, o)
	}, width, height, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale(locale)
	tt.Frame()
	tt.Frame()
	return tt
}

func hoverAndClickLabel(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("missing control %q", label)
	}
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	tt.Move(cx, cy)
	tt.Frame()
	if err := tt.Click(label); err != nil {
		t.Fatalf("click %q after hover: %v", label, err)
	}
	tt.Frame()
}

func clickLabel(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatalf("click %q: %v", label, err)
	}
	tt.Frame()
}

func clickCenter(t *testing.T, tt *ui.Tester, role ui.Role, label string) {
	t.Helper()
	node, ok := tt.AccessByRole(role, label)
	if !ok {
		t.Fatalf("missing role=%v label=%q; access=%+v", role, label, formatAccess(tt))
	}
	tt.ClickAt(node.Bounds.X+node.Bounds.W/2, node.Bounds.Y+node.Bounds.H/2)
	tt.Frame()
}

func formatAccess(tt *ui.Tester) []string {
	var out []string
	for _, a := range tt.AccessAll() {
		out = append(out, fmt.Sprintf("(%v %q %v)", a.Role, a.Name, a.Bounds))
	}
	return out
}

func TestChangesPanelNarrowDrillDownAndWideSplit(t *testing.T) {
	data := sampleChangesData()
	state := &threadpanel.ChangesState{}
	var selectedPaths []string
	opts := threadpanel.ChangesOptions{
		Width: 340,
		OnSelectFile: func(path string) {
			selectedPaths = append(selectedPaths, path)
		},
	}

	tt := newChangesTester(state, &data, &opts, 340, 720, theme.AppearanceDark, "en")

	// Lazy section flags start open.
	if state.StagedOpen == nil || !*state.StagedOpen || state.UnstagedOpen == nil || !*state.UnstagedOpen {
		t.Fatalf("expected lazy StagedOpen/UnstagedOpen initialized to true, got staged=%v unstaged=%v", state.StagedOpen, state.UnstagedOpen)
	}
	// Narrow starts list-first without Back button.
	if _, ok := tt.AccessByRole(ui.RoleButton, "Back"); ok {
		t.Fatal("expected narrow initial view to be list-first without Back bar")
	}
	// Compact flattening collapses single-child intermediate folders.
	if !tt.HasText("internal / core") || !tt.HasText("ui / app") {
		t.Fatalf("expected compact folder labels, got texts: %v", tt.Texts())
	}
	// Click a file row to drill into single-file Unified diff.
	row, ok := tt.AccessByRole(ui.RoleTreeItem, "panel.go · +24 −9")
	if !ok {
		t.Fatalf("missing panel.go tree item")
	}
	tt.ClickAt(row.Bounds.X+12, row.Bounds.Y+row.Bounds.H/2)
	tt.Frame()

	if !state.DetailOpen || state.SelectedPath != "ui/app/panel.go" {
		t.Fatalf("expected drill-down into ui/app/panel.go, got detailOpen=%v selected=%q", state.DetailOpen, state.SelectedPath)
	}
	if state.DiffState.Layout != editor.DiffUnified {
		t.Fatalf("expected narrow diff layout DiffUnified, got %v", state.DiffState.Layout)
	}
	if len(selectedPaths) != 1 || selectedPaths[0] != "ui/app/panel.go" {
		t.Fatalf("OnSelectFile = %v, want [ui/app/panel.go]", selectedPaths)
	}

	// Click Back returns to list view.
	clickCenter(t, tt, ui.RoleButton, "Back")
	if state.DetailOpen {
		t.Fatal("expected Back button to close narrow detail view")
	}
	if !tt.HasText("engine.go") || !tt.HasText("panel.go") {
		t.Fatalf("expected file list restored after Back, got texts: %v", tt.Texts())
	}

	// Re-clicking the previously inspected file drills in again.
	row, ok = tt.AccessByRole(ui.RoleTreeItem, "panel.go · +24 −9")
	if !ok {
		t.Fatal("missing panel.go tree item after Back")
	}
	tt.ClickAt(row.Bounds.X+12, row.Bounds.Y+row.Bounds.H/2)
	tt.Frame()
	if !state.DetailOpen {
		t.Fatal("expected re-clicking previously inspected file to reopen detail view")
	}

	// Medium-wide (600 DIP, 520..759): side-by-side tree + auto Unified diff.
	opts.Width = 600
	tt.SetSize(600, 720)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Back"); ok {
		t.Fatal("wide layout should not render narrow drill-down Back bar")
	}
	if state.DiffState.Layout != editor.DiffUnified {
		t.Fatalf("at 600 DIP expected auto DiffUnified, got %v", state.DiffState.Layout)
	}
	if !tt.HasText("engine.go") || !tt.HasText("ui/app/panel.go") {
		t.Fatal("at 600 DIP expected both file sidebar and diff header visible")
	}

	// Override to Split at 600 DIP.
	state.SplitModeOverride = 2
	tt.Frame()
	if state.DiffState.Layout != editor.DiffSplit {
		t.Fatalf("with SplitModeOverride=2 expected DiffSplit, got %v", state.DiffState.Layout)
	}
	state.SplitModeOverride = 0

	// Wide (760 DIP & 1000 DIP): side-by-side tree + auto Split diff.
	for _, w := range []int{760, 1000} {
		opts.Width = float32(w)
		tt.SetSize(w, 720)
		tt.Frame()
		tt.Frame()
		if state.DiffState.Layout != editor.DiffSplit {
			t.Fatalf("at %d DIP expected auto DiffSplit, got %v", w, state.DiffState.Layout)
		}
		if _, ok := tt.AccessByRole(ui.RoleTreeItem, "engine.go · +18 −4"); !ok {
			t.Fatalf("at %d DIP expected tree sidebar visible", w)
		}
	}

	// Override to Unified at 1000 DIP.
	state.SplitModeOverride = 1
	tt.Frame()
	if state.DiffState.Layout != editor.DiffUnified {
		t.Fatalf("with SplitModeOverride=1 expected DiffUnified, got %v", state.DiffState.Layout)
	}
	state.SplitModeOverride = 0

	// Collapse and expand left tree sidebar.
	clickCenter(t, tt, ui.RoleButton, "Toggle file list")
	if !state.TreeCollapsed {
		t.Fatal("expected Toggle file list button to collapse sidebar")
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "engine.go · +18 −4"); ok {
		t.Fatal("collapsed sidebar should hide file tree rows")
	}
	clickCenter(t, tt, ui.RoleButton, "Toggle file list")
	if state.TreeCollapsed {
		t.Fatal("expected second Toggle file list click to restore sidebar")
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "engine.go · +18 −4"); !ok {
		t.Fatal("restored sidebar should display file tree rows")
	}

	// Unselected state in wide mode shows select-file prompt.
	state.SelectedPath = ""
	tt.Frame()
	if !tt.HasText("Select a changed file to review its diff") {
		t.Fatal("expected select-file prompt when SelectedPath is empty in wide mode")
	}
}

func TestChangesPanelRevisionBoundViewedState(t *testing.T) {
	// Unit-level revision contract checks including empty revision sentinel and nil receiver.
	var nilState *threadpanel.ChangesState
	if nilState.IsViewed("a.go", "r1") || nilState.ReviewedCount(nil) != 0 {
		t.Fatal("nil ChangesState should report unviewed and zero count")
	}
	nilState.SetViewed("a.go", "r1", true) // must not panic

	unit := &threadpanel.ChangesState{
		ViewedRevisions: map[string]string{"manual.go": ""},
	}
	if unit.IsViewed("manual.go", "") {
		t.Fatal("empty map value must not match empty revision without '*' sentinel")
	}
	unit.SetViewed("norev.go", "", true)
	if unit.ViewedRevisions["norev.go"] != "*" || !unit.IsViewed("norev.go", "") {
		t.Fatalf("expected '*' sentinel for empty revision, got %q", unit.ViewedRevisions["norev.go"])
	}
	if unit.IsViewed("norev.go", "sha-1") {
		t.Fatal("'*' sentinel must not match a non-empty revision")
	}
	unit.SetViewed("norev.go", "sha-1", true)
	if unit.IsViewed("norev.go", "") || !unit.IsViewed("norev.go", "sha-1") || unit.IsViewed("norev.go", "sha-2") {
		t.Fatal("non-empty revision binding mismatch")
	}

	// Live UI checks across row checkbox, header checkbox, and revision bump.
	data := sampleChangesData()
	state := &threadpanel.ChangesState{SelectedPath: "internal/core/engine.go"}
	type viewedEvent struct {
		path, rev string
		viewed    bool
	}
	var events []viewedEvent
	opts := threadpanel.ChangesOptions{
		Width: 960,
		OnViewedChange: func(path, rev string, viewed bool) {
			events = append(events, viewedEvent{path, rev, viewed})
		},
	}
	tt := newChangesTester(state, &data, &opts, 960, 720, theme.AppearanceLight, "en")
	if !tt.HasText("Reviewed 0/4") {
		t.Fatalf("expected initial 'Reviewed 0/4', got texts: %v", tt.Texts())
	}

	// Toggle Viewed via sticky diff header checkbox.
	clickCenter(t, tt, ui.RoleCheckBox, "Viewed")
	if !state.IsViewed("internal/core/engine.go", "rev-engine-1") {
		t.Fatal("expected engine.go marked viewed for rev-engine-1")
	}
	if state.ReviewedCount(data.Files) != 1 || !tt.HasText("Reviewed 1/4") {
		t.Fatalf("expected 'Reviewed 1/4', got count=%d texts=%v", state.ReviewedCount(data.Files), tt.Texts())
	}

	// Toggle Viewed for a second file via its tree row checkbox.
	clickLabel(t, tt, "Viewed: ui/app/panel.go")
	if !state.IsViewed("ui/app/panel.go", "rev-panel-1") || !tt.HasText("Reviewed 2/4") {
		t.Fatalf("expected 'Reviewed 2/4' after checking panel.go row, got count=%d", state.ReviewedCount(data.Files))
	}

	// Toggle panel.go off via keyboard Space while focused.
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if state.IsViewed("ui/app/panel.go", "rev-panel-1") || !tt.HasText("Reviewed 1/4") {
		t.Fatalf("expected Space key to uncheck panel.go, got count=%d", state.ReviewedCount(data.Files))
	}

	// Re-check panel.go, then change engine.go's Revision in the snapshot.
	clickLabel(t, tt, "Viewed: ui/app/panel.go")
	if !tt.HasText("Reviewed 2/4") {
		t.Fatal("expected 'Reviewed 2/4' before revision bump")
	}
	data.Files[0].Revision = "rev-engine-2"
	tt.Frame()

	if state.IsViewed("internal/core/engine.go", "rev-engine-2") {
		t.Fatal("changing file.Revision must immediately invalidate Viewed")
	}
	if state.ReviewedCount(data.Files) != 1 || !tt.HasText("Reviewed 1/4") {
		t.Fatalf("expected 'Reviewed 1/4' after revision bump, got count=%d", state.ReviewedCount(data.Files))
	}
	headerBox, ok := tt.AccessByRole(ui.RoleCheckBox, "Viewed")
	if !ok || headerBox.Checked {
		t.Fatalf("expected header Viewed checkbox unchecked after revision change, got %+v (ok=%v)", headerBox, ok)
	}
	if len(events) != 4 || events[0] != (viewedEvent{"internal/core/engine.go", "rev-engine-1", true}) {
		t.Fatalf("unexpected OnViewedChange events: %+v", events)
	}
}

func TestChangesPanelFiltersAndViewModes(t *testing.T) {
	data := sampleChangesData()
	state := &threadpanel.ChangesState{SelectedPath: "internal/core/engine.go"}
	opts := threadpanel.ChangesOptions{Width: 960}
	tt := newChangesTester(state, &data, &opts, 960, 720, theme.AppearanceDark, "en")

	// Toggle Hide tests on.
	clickCenter(t, tt, ui.RoleButton, "Hide tests")
	if !state.HideTests {
		t.Fatal("expected HideTests=true")
	}
	if tt.HasText("engine_test.go") || tt.HasText("panel_test.go") {
		t.Fatal("expected test files hidden when HideTests=true")
	}
	if !tt.HasText("engine.go") || !tt.HasText("panel.go") {
		t.Fatal("expected non-test files to remain visible when HideTests=true")
	}

	// FilterQuery filters both Staged and Changes groups case-insensitively.
	state.FilterQuery = "PANEL"
	tt.Frame()
	if !tt.HasText("panel.go") {
		t.Fatal("expected panel.go matching case-insensitive query")
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "engine.go · +18 −4"); ok {
		t.Fatal("expected engine.go filtered out by query")
	}

	// Non-matching query displays empty message while retaining search and toggle controls.
	state.FilterQuery = "nonexistent-file-xyz"
	tt.Frame()
	if !tt.HasText("No file changes in this scope") {
		t.Fatal("expected empty filter state text")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Hide tests"); !ok {
		t.Fatal("expected Hide tests toggle to stay reachable during empty filter state")
	}

	// Clear query and switch HideTests off; toggle into flat List view.
	state.FilterQuery = ""
	clickCenter(t, tt, ui.RoleButton, "Hide tests")
	clickCenter(t, tt, ui.RoleButton, "List view")
	if !state.ListMode {
		t.Fatal("expected ListMode=true after clicking List view")
	}
	if !tt.HasText("engine_test.go") || !tt.HasText("panel_test.go") || !tt.HasText("ui/app") {
		t.Fatalf("expected flat list rows with relative dir context, got texts: %v", tt.Texts())
	}
	// Toggle back to Tree view.
	clickCenter(t, tt, ui.RoleButton, "Tree view")
	if state.ListMode {
		t.Fatal("expected ListMode=false after clicking Tree view")
	}
}

func TestChangesPanelActionsWhitespaceAndReviewNotes(t *testing.T) {
	data := sampleChangesData()
	data.Files = append(data.Files, threadpanel.ChangeFile{
		Path:     "ws.go",
		Revision: "rev-ws-1",
		Staged:   false,
		Added:    1,
		Deleted:  1,
		OldText:  "package ws\n\nfunc f() {\n\treturn\n}\n",
		NewText:  "package ws\n\nfunc f() {\n    return  \n}\n",
		Language: "go",
	})
	state := &threadpanel.ChangesState{SelectedPath: "internal/core/engine.go"}
	var staged, unstaged, reverted, opened, selected []string
	var sentNotes []threadpanel.ChangeReviewNote
	var changedScope threadpanel.ChangeScope
	opts := threadpanel.ChangesOptions{
		Width:             980,
		OnScopeChange:     func(s threadpanel.ChangeScope) { changedScope = s },
		OnSelectFile:      func(p string) { selected = append(selected, p) },
		OnStageFile:       func(p string) { staged = append(staged, p) },
		OnUnstageFile:     func(p string) { unstaged = append(unstaged, p) },
		OnRevertFile:      func(p string) { reverted = append(reverted, p) },
		OnOpenInWorkspace: func(p string) { opened = append(opened, p) },
		OnSendNotes:       func(notes []threadpanel.ChangeReviewNote) { sentNotes = notes },
	}
	tt := newChangesTester(state, &data, &opts, 980, 760, theme.AppearanceDark, "en")

	// Hover-revealed Stage, Unstage, and Revert callbacks in wide tree sidebar (240 DIP overlaid slot).
	hoverAndClickLabel(t, tt, "Unstage file: internal/core/engine.go")
	hoverAndClickLabel(t, tt, "Stage file: ui/app/panel.go")
	hoverAndClickLabel(t, tt, "Revert file: ui/app/panel.go")

	if len(unstaged) != 1 || unstaged[0] != "internal/core/engine.go" {
		t.Fatalf("OnUnstageFile = %v, want [internal/core/engine.go]", unstaged)
	}
	if len(staged) != 1 || staged[0] != "ui/app/panel.go" {
		t.Fatalf("OnStageFile = %v, want [ui/app/panel.go]", staged)
	}
	if len(reverted) != 1 || reverted[0] != "ui/app/panel.go" {
		t.Fatalf("OnRevertFile = %v, want [ui/app/panel.go]", reverted)
	}

	// Open in main tab & Copy path.
	clickCenter(t, tt, ui.RoleButton, "Open in main tab")
	if len(opened) != 1 || opened[0] != "internal/core/engine.go" {
		t.Fatalf("OnOpenInWorkspace = %v, want [internal/core/engine.go]", opened)
	}
	clickCenter(t, tt, ui.RoleButton, "Copy path")
	if tt.Clipboard() != "internal/core/engine.go" {
		t.Fatalf("Copy path clipboard = %q, want internal/core/engine.go", tt.Clipboard())
	}

	// Scope picker callback (non-searchable picker.Select exposes a popup button trigger).
	clickLabel(t, tt, "Uncommitted")
	if err := tt.Click("Branch vs base"); err != nil {
		t.Fatalf("select Branch vs base: %v", err)
	}
	tt.Frame()
	if changedScope != threadpanel.ChangeScopeBranch {
		t.Fatalf("OnScopeChange = %q, want %q", changedScope, threadpanel.ChangeScopeBranch)
	}

	// Ignore whitespace suppresses whitespace-only diff hunks.
	state.SelectedPath = "ws.go"
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	if len(state.DiffState.Hunks()) == 0 {
		t.Fatal("expected whitespace diff hunk before enabling IgnoreWhitespace")
	}
	clickCenter(t, tt, ui.RoleButton, "Ignore whitespace")
	tt.Advance(50 * time.Millisecond)
	if !state.IgnoreWhitespace {
		t.Fatal("expected IgnoreWhitespace=true")
	}
	if hunks := state.DiffState.Hunks(); len(hunks) != 0 {
		t.Fatalf("expected zero hunks with IgnoreWhitespace enabled, got %+v", hunks)
	}
	clickCenter(t, tt, ui.RoleButton, "Ignore whitespace")
	tt.Advance(50 * time.Millisecond)
	if len(state.DiffState.Hunks()) == 0 {
		t.Fatal("expected whitespace diff hunk restored after disabling IgnoreWhitespace")
	}

	// Comments i/N prev/next nav updates ActiveNoteIndex, switches SelectedPath, and wraps.
	if !tt.HasText("Comments 1/3") {
		t.Fatalf("expected 'Comments 1/3', got texts: %v", tt.Texts())
	}
	clickCenter(t, tt, ui.RoleButton, "Review notes (3) ↓")
	if state.ActiveNoteIndex != 1 || state.SelectedPath != "ui/app/panel.go" || !tt.HasText("Comments 2/3") {
		t.Fatalf("after next note: idx=%d selected=%q has2of3=%v", state.ActiveNoteIndex, state.SelectedPath, tt.HasText("Comments 2/3"))
	}
	clickCenter(t, tt, ui.RoleButton, "Review notes (3) ↑")
	if state.ActiveNoteIndex != 0 || state.SelectedPath != "internal/core/engine.go" || !tt.HasText("Comments 1/3") {
		t.Fatalf("after prev note: idx=%d selected=%q", state.ActiveNoteIndex, state.SelectedPath)
	}
	clickCenter(t, tt, ui.RoleButton, "Review notes (3) ↑")
	if state.ActiveNoteIndex != 2 || !tt.HasText("Comments 3/3") {
		t.Fatalf("expected wrap to last note (index 2), got idx=%d", state.ActiveNoteIndex)
	}
	if len(selected) == 0 {
		t.Fatal("expected comment navigation to notify OnSelectFile")
	}

	// Review notes shelf: expand, copy all notes, send to chat.
	if state.NotesOpen {
		t.Fatal("expected review notes shelf collapsed initially")
	}
	if err := tt.Click("Review notes (3)"); err != nil {
		t.Fatalf("expand review notes shelf: %v", err)
	}
	tt.Advance(time.Second)
	if !state.NotesOpen || !tt.HasText("Localize the panel title text.") {
		t.Fatal("expected review notes body visible when expanded")
	}
	// Clicking a note location link in the expanded shelf selects its file and updates ActiveNoteIndex.
	clickLabel(t, tt, "ui/app/panel.go:3")
	if state.ActiveNoteIndex != 1 || state.SelectedPath != "ui/app/panel.go" {
		t.Fatalf("note jump failed: idx=%d selected=%q", state.ActiveNoteIndex, state.SelectedPath)
	}
	clickCenter(t, tt, ui.RoleButton, "Copy all notes")
	if clip := tt.Clipboard(); !strings.Contains(clip, "internal/core/engine.go:4: Return named constant") || !strings.Contains(clip, "ui/app/panel.go:3: Localize") {
		t.Fatalf("unexpected copied notes clipboard: %q", clip)
	}
	clickCenter(t, tt, ui.RoleButton, "Send to chat")
	if len(sentNotes) != 3 || sentNotes[1].ID != "n2" {
		t.Fatalf("OnSendNotes = %+v, want 3 notes", sentNotes)
	}
	// Mutating received slice must not mutate caller data.Notes.
	sentNotes[0].Body = "mutated"
	if data.Notes[0].Body == "mutated" {
		t.Fatal("OnSendNotes must pass a cloned slice")
	}

	// Flat list mode row action callback + AllowStaging=false hides stage/unstage.
	state.ListMode = true
	tt.Frame()
	if _, ok := tt.Find("Stage file: ui/app/panel.go"); !ok {
		t.Fatal("expected Stage button in flat list mode when AllowStaging=true")
	}
	hoverAndClickLabel(t, tt, "Stage file: ui/app/panel.go")
	if len(staged) != 2 {
		t.Fatalf("expected flat list Stage click to call OnStageFile, got %v", staged)
	}
	data.AllowStaging = false
	tt.Frame()
	if _, ok := tt.Find("Stage file: ui/app/panel.go"); ok {
		t.Fatal("expected Stage button omitted when AllowStaging=false")
	}
	if _, ok := tt.Find("Unstage file: internal/core/engine.go"); ok {
		t.Fatal("expected Unstage button omitted when AllowStaging=false")
	}

	// Narrow mode (340 DIP) inline row action + drill-down Open in main tab.
	data.AllowStaging = true
	state.ListMode = false
	state.DetailOpen = false
	state.NotesOpen = false
	opts.Width = 340
	tt.SetSize(340, 760)
	tt.Frame()
	tt.Frame()
	hoverAndClickLabel(t, tt, "Revert file: ui/app/panel.go")
	if len(reverted) != 2 {
		t.Fatalf("expected narrow inline Revert click to call OnRevertFile, got %v", reverted)
	}
	state.SelectedPath = "ui/app/panel.go"
	state.DetailOpen = true
	tt.Frame()
	clickCenter(t, tt, ui.RoleButton, "Open in main tab")
	if len(opened) != 2 || opened[1] != "ui/app/panel.go" {
		t.Fatalf("narrow OnOpenInWorkspace = %v, want second entry ui/app/panel.go", opened)
	}
}

func TestChangesPanelModesLocalesAndEmptyScope(t *testing.T) {
	modes := []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"light", theme.AppearanceLight},
		{"dark", theme.AppearanceDark},
		{"oled", theme.AppearanceBlack},
	}
	for _, m := range modes {
		for _, locale := range []string{"en", "zh-Hans"} {
			for _, width := range []int{340, 760, 1000} {
				t.Run(fmt.Sprintf("%s-%s-%d", m.name, locale, width), func(t *testing.T) {
					// Populated snapshot including duplicate and empty paths (must not panic).
					data := sampleChangesData()
					data.Scope = threadpanel.ChangeScopeBranch
					data.Files = append(data.Files,
						threadpanel.ChangeFile{Path: "", Revision: "empty"},
						data.Files[0], // duplicate path in same group
					)
					state := &threadpanel.ChangesState{
						SelectedPath: "internal/core/engine.go",
						NotesOpen:    true,
					}
					opts := threadpanel.ChangesOptions{Width: float32(width)}
					tt := newChangesTester(state, &data, &opts, width, 720, m.mode, locale)
					_ = tt.Image()

					// Empty scope snapshot renders cleanly without panic.
					empty := threadpanel.ChangesData{Scope: threadpanel.ChangeScopeTurn}
					emptyState := &threadpanel.ChangesState{}
					ttEmpty := newChangesTester(emptyState, &empty, &opts, width, 720, m.mode, locale)
					_ = ttEmpty.Image()
					wantEmpty := "No file changes in this scope"
					if locale == "zh-Hans" {
						wantEmpty = "当前范围内暂无文件变更"
					}
					if !ttEmpty.HasText(wantEmpty) {
						t.Fatalf("missing localized empty state %q in %v", wantEmpty, ttEmpty.Texts())
					}
				})
			}
		}
	}
}

func TestChangesPanelPanicsOnNilState(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic when ChangesPanel is called with nil state")
		}
	}()
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	_ = ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		threadpanel.ChangesPanel(c, nil, threadpanel.ChangesData{}, threadpanel.ChangesOptions{Width: 600})
	}, 600, 400)
}

func TestChangesPanelStagedUnstagedIndependentViewedAndStagingHighlight(t *testing.T) {
	data := threadpanel.ChangesData{
		Scope:        threadpanel.ChangeScopeUncommitted,
		AllowStaging: true,
		Files: []threadpanel.ChangeFile{
			{Path: "pkg/shared.go", Revision: "rev-staged", Staged: true, Added: 4, Deleted: 1, OldText: "a\n", NewText: "b\n"},
			{Path: "pkg/shared.go", Revision: "rev-unstaged", Staged: false, Added: 2, Deleted: 0, OldText: "b\n", NewText: "c\n"},
			{Path: "pkg/only_unstaged.go", Revision: "", Staged: false, Added: 3, Deleted: 0, OldText: "x\n", NewText: "y\n"},
		},
	}
	state := &threadpanel.ChangesState{
		SelectedPath: "pkg/only_unstaged.go",
		ListMode:     true,
	}
	opts := threadpanel.ChangesOptions{
		Width: 760,
		OnStageFile: func(p string) {
			for i := range data.Files {
				if data.Files[i].Path == p && !data.Files[i].Staged {
					data.Files[i].Staged = true
				}
			}
		},
	}
	tt := newChangesTester(state, &data, &opts, 760, 640, theme.AppearanceDark, "en")

	// Mark both staged and unstaged entries of pkg/shared.go viewed independently.
	boxes := tt.AccessAll()
	var sharedChecks []ui.AccessInfo
	for _, n := range boxes {
		if n.Role == ui.RoleCheckBox && n.Name == "Viewed: pkg/shared.go" {
			sharedChecks = append(sharedChecks, n)
		}
	}
	if len(sharedChecks) != 2 {
		t.Fatalf("expected 2 independent Viewed checkboxes for pkg/shared.go, got %d", len(sharedChecks))
	}
	tt.ClickAt(sharedChecks[0].Bounds.X+sharedChecks[0].Bounds.W/2, sharedChecks[0].Bounds.Y+sharedChecks[0].Bounds.H/2)
	if state.ReviewedCount(data.Files) != 1 || !tt.HasText("Reviewed 1/3") {
		t.Fatalf("marking staged pkg/shared.go viewed gave ReviewedCount=%d, want 1", state.ReviewedCount(data.Files))
	}
	tt.ClickAt(sharedChecks[1].Bounds.X+sharedChecks[1].Bounds.W/2, sharedChecks[1].Bounds.Y+sharedChecks[1].Bounds.H/2)
	if state.ReviewedCount(data.Files) != 2 || !tt.HasText("Reviewed 2/3") {
		t.Fatalf("marking unstaged pkg/shared.go viewed gave ReviewedCount=%d, want 2", state.ReviewedCount(data.Files))
	}
	// Unchecking one leaves the other viewed.
	tt.ClickAt(sharedChecks[0].Bounds.X+sharedChecks[0].Bounds.W/2, sharedChecks[0].Bounds.Y+sharedChecks[0].Bounds.H/2)
	if state.ReviewedCount(data.Files) != 1 || !tt.HasText("Reviewed 1/3") {
		t.Fatalf("unchecking staged entry cleared unstaged entry: ReviewedCount=%d", state.ReviewedCount(data.Files))
	}

	// Staging the selected unstaged file moves it into Staged and keeps it highlighted.
	data.Files[2].Staged = true
	tt.Frame()
	if row, ok := tt.AccessByRole(ui.RoleListItem, "only_unstaged.go"); !ok || !row.Selected {
		t.Fatalf("staged file lost highlight after moving groups: ok=%v row=%+v", ok, row)
	}

	// Narrow flat list: ArrowDown moves selection without opening detail; Enter opens detail.
	narrowState := &threadpanel.ChangesState{ListMode: true}
	narrowOpts := threadpanel.ChangesOptions{Width: 340}
	narrowTT := newChangesTester(narrowState, &data, &narrowOpts, 340, 640, theme.AppearanceDark, "en")
	if row, ok := narrowTT.AccessByRole(ui.RoleListItem, "shared.go"); ok {
		narrowTT.ClickAt(row.Bounds.X+4, row.Bounds.Y+row.Bounds.H/2)
	}
	narrowTT.Key(0, ui.KeyDown)
	if narrowState.DetailOpen {
		t.Fatal("narrow ArrowDown must move selection without opening detail")
	}
	narrowTT.Key(0, ui.KeyEnter)
	if !narrowState.DetailOpen {
		t.Fatal("narrow Enter must open selected file detail")
	}
}
