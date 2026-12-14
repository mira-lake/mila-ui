package threadpanel_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

func sampleChangesData() threadpanel.ChangesData {
	return threadpanel.ChangesData{
		Scope:        threadpanel.ChangeScopeUncommitted,
		BaseLabel:    "main",
		HeadLabel:    "worktree",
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
	}
}

func sampleNotes() []threadpanel.ChangeReviewNote {
	return []threadpanel.ChangeReviewNote{
		{
			ID:   "n1",
			Path: "internal/core/engine.go",
			Line: 4,
			Body: "Return named constant instead of magic number.",
		},
		{
			ID:      "n2",
			Path:    "ui/app/panel.go",
			Line:    2,
			EndLine: 3,
			Body:    "Localize the panel title text.",
		},
		{
			ID:      "n3",
			Path:    "internal/core/engine.go",
			Line:    4,
			OldSide: true,
			Body:    "Document removed legacy behavior.",
		},
	}
}

func newChangesTester(t testing.TB,
	state *threadpanel.ChangesState,
	data *threadpanel.ChangesData,
	opts *threadpanel.ChangesOptions,
	width, height int,
	mode theme.AppearanceMode,
	locale string,
) *ui.Tester {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
	dataSig := ui.NewSignal(data)
	tt := panelTester(t, func() {
		theme.AdoptAppearance(app)
		threadpanel.ChangesPanel(state, dataSig, *opts)
	}, float32(width), float32(height), ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale(locale)
	tt.Frame()
	tt.Frame()
	return tt
}

func clickCenter(t *testing.T, tt *ui.Tester, role ui.AccessRole, label string) {
	t.Helper()
	node, ok := tt.AccessByRole(role, label)
	if !ok {
		t.Fatalf("missing role=%v label=%q; access=%+v", role, label, formatAccess(tt))
	}
	tt.ClickAt(ui.Point{X: node.Bounds.X + node.Bounds.W/2, Y: node.Bounds.Y + node.Bounds.H/2})
	tt.Frame()
}

func formatAccess(tt *ui.Tester) []string {
	var out []string
	for _, a := range tt.AccessAll() {
		out = append(out, fmt.Sprintf("(%v %q %v)", a.Role, a.Name, a.Bounds))
	}
	return out
}

func clickNamed(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatalf("click %q: %v; access=%+v", label, err, formatAccess(tt))
	}
	tt.Frame()
}

func openOptionsMenu(t *testing.T, tt *ui.Tester) {
	t.Helper()
	clickNamed(t, tt, "Panel options")
}

func TestChangesPanelContinuousStreamWidthsAndIndexLayout(t *testing.T) {
	data := sampleChangesData()
	state := &threadpanel.ChangesState{}
	prefs := &threadpanel.ChangesPrefs{}
	var selectedPaths []string
	var changedScope threadpanel.ChangeScope
	expandToggles := 0
	// Optional expand button omitted when OnToggleExpand is nil.
	{
		nilState := &threadpanel.ChangesState{}
		nilOpts := threadpanel.ChangesOptions{Prefs: &threadpanel.ChangesPrefs{}}
		ttNoExpand := newChangesTester(t, nilState, &data, &nilOpts, 360, 760, theme.AppearanceDark, "en")
		if _, ok := ttNoExpand.AccessByRole(ui.RoleButton, "Expand panel"); ok {
			t.Fatal("expand panel button must be hidden when OnToggleExpand is nil")
		}
	}

	expanded := ui.NewSignal(false)
	opts := threadpanel.ChangesOptions{
		Prefs:    prefs,
		Expanded: expanded.Get,
		OnToggleExpand: func() {
			expandToggles++
			expanded.Set(!expanded.Peek())
		},
		OnSelectFile: func(path string) {
			selectedPaths = append(selectedPaths, path)
		},
		OnScopeChange: func(sc threadpanel.ChangeScope) {
			changedScope = sc
		},
	}

	tt := newChangesTester(t, state, &data, &opts, 360, 760, theme.AppearanceDark, "en")

	// Zero-value ChangesPrefs enables SeparateNoiseFiles by default.
	if !prefs.SeparateNoiseFiles() {
		t.Fatal("expected zero-value ChangesPrefs SeparateNoiseFiles() == true")
	}
	if state.StagedOpen == nil || !*state.StagedOpen || state.UnstagedOpen == nil || !*state.UnstagedOpen {
		t.Fatal("expected StagedOpen/UnstagedOpen lazily initialized to true")
	}
	// Scope trigger renders BaseLabel -> HeadLabel.
	if _, ok := tt.Find("main → worktree"); !ok {
		t.Fatalf("expected 'main → worktree' scope button, got access: %v", formatAccess(tt))
	}
	if !tt.HasText("0/4") {
		t.Fatalf("expected compact '0/4' reviewed counter, got texts: %v", tt.Texts())
	}
	// OmitZero hides −0 on added-only file engine_test.go (12 added, 0 deleted).
	if !tt.HasText("+12") || tt.HasText("−0") {
		t.Fatalf("expected OmitZero stats without '−0', got texts: %v", tt.Texts())
	}

	// Narrow (360) and medium (540): continuous collapsed list, NO Back bar, NO docked index, and NO [☰] index toggle.
	for _, w := range []int{360, 540} {
		tt.Resize(float32(w), 760)
		tt.Frame()
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, "Back"); ok {
			t.Fatalf("at %d DIP must not render drill-down Back bar", w)
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Toggle file list"); ok {
			t.Fatalf("at %d DIP (< 620) must hide [☰] index toggle button", w)
		}
		hdrEngine, ok := tt.AccessByRole(ui.RoleButton, "internal/core/engine.go")
		if !ok || hdrEngine.Expanded {
			t.Fatalf("at %d DIP expected engine.go header collapsed by default: ok=%v expanded=%v", w, ok, hdrEngine.Expanded)
		}
		hdrPanel, ok := tt.AccessByRole(ui.RoleButton, "ui/app/panel.go")
		if !ok || hdrPanel.Expanded {
			t.Fatalf("at %d DIP expected panel.go header collapsed by default: ok=%v expanded=%v", w, ok, hdrPanel.Expanded)
		}
		if _, ok := tt.AccessByRole(ui.RoleTreeItem, "engine.go · +18 −4"); ok {
			t.Fatalf("at %d DIP docked index should not be mounted", w)
		}
		if state.DiffState.Layout != editor.DiffUnified {
			t.Fatalf("at %d DIP expected DiffUnified, got %v", w, state.DiffState.Layout)
		}
	}

	// At 360 DIP, Split menu item is disabled (streamWidth < 520).
	tt.Resize(360, 760)
	tt.Frame()
	openOptionsMenu(t, tt)
	if splitItem, ok := tt.AccessByRole(ui.RoleMenuItemRadio, "Split"); !ok || !splitItem.Disabled {
		if splitAlt, okAlt := tt.AccessByRole(ui.RoleMenuItem, "Split"); !okAlt || !splitAlt.Disabled {
			t.Fatalf("expected Split disabled at 360 DIP; access=%v", formatAccess(tt))
		}
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()

	// Wide (780 DIP): right-side 220 DIP index docked open by default (Unified by default).
	tt.Resize(780, 760)
	tt.Frame()
	tt.Frame()
	streamHdr, ok := tt.AccessByRole(ui.RoleButton, "internal/core/engine.go")
	if !ok {
		t.Fatal("missing engine.go sticky header at 780 DIP")
	}
	treeRow, ok := tt.AccessByRole(ui.RoleTreeItem, "engine.go · +18 −4")
	if !ok {
		t.Fatal("expected docked right-side file index auto-open at 780 DIP")
	}
	if treeRow.Bounds.X <= streamHdr.Bounds.X+streamHdr.Bounds.W {
		t.Fatalf("expected docked index strictly to the right of stream: stream=%+v index=%+v", streamHdr.Bounds, treeRow.Bounds)
	}
	if state.DiffState.Layout != editor.DiffUnified {
		t.Fatalf("at 780 DIP expected default DiffUnified, got %v", state.DiffState.Layout)
	}

	// Selecting a collapsed file in docked index expands and jumps to it.
	panelRow, ok := tt.AccessByRole(ui.RoleTreeItem, "panel.go · +24 −9")
	if !ok {
		t.Fatalf("missing panel.go tree item in docked index; access=%v", formatAccess(tt))
	}
	tt.ClickAt(ui.Point{X: panelRow.Bounds.X + 12, Y: panelRow.Bounds.Y + panelRow.Bounds.H/2})
	tt.Frame()
	if state.SelectedPath != "ui/app/panel.go" || !state.IsExpanded("ui/app/panel.go") {
		t.Fatalf("expected panel.go selected and expanded, got selected=%q expanded=%v", state.SelectedPath, state.IsExpanded("ui/app/panel.go"))
	}
	if len(selectedPaths) != 1 || selectedPaths[0] != "ui/app/panel.go" {
		t.Fatalf("OnSelectFile = %v, want [ui/app/panel.go]", selectedPaths)
	}

	// Wide (1000 DIP): NO automatic Split when SplitMode is default (stays DiffUnified!).
	tt.Resize(1000, 760)
	tt.Frame()
	tt.Frame()
	if state.DiffState.Layout != editor.DiffUnified {
		t.Fatalf("at 1000 DIP default SplitMode must remain DiffUnified, got %v", state.DiffState.Layout)
	}

	// Explicit manual Split selection switches to DiffSplit; dragging narrower temporarily falls back to Unified without erasing preference!
	openOptionsMenu(t, tt)
	if err := tt.Click("Split"); err != nil {
		t.Fatalf("click Split option: %v", err)
	}
	tt.Frame()
	if state.DiffState.Layout != editor.DiffSplit || prefs.SplitMode != threadpanel.DiffSplitSideBySide {
		t.Fatalf("expected Split preference active, got layout=%v split=%q", state.DiffState.Layout, prefs.SplitMode)
	}
	tt.Resize(420, 760)
	tt.Frame()
	if state.DiffState.Layout != editor.DiffUnified || prefs.SplitMode != threadpanel.DiffSplitSideBySide {
		t.Fatalf("expected temporary Unified fallback preserving DiffSplitSideBySide at 420 DIP, got layout=%v split=%q", state.DiffState.Layout, prefs.SplitMode)
	}
	tt.Resize(1000, 760)
	tt.Frame()
	if state.DiffState.Layout != editor.DiffSplit {
		t.Fatalf("expected Split restored after returning wide, got %v", state.DiffState.Layout)
	}
	prefs.SplitMode = threadpanel.DiffSplitUnified
	state.Refresh()
	tt.Frame()

	// Close and reopen docked right-side index via [☰].
	clickCenter(t, tt, ui.RoleButton, "Toggle file list")
	if !prefs.IndexClosed {
		t.Fatal("expected IndexClosed=true after toggling at 1000 DIP")
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "engine.go · +18 −4"); ok {
		t.Fatal("docked index should be hidden when IndexClosed=true")
	}
	clickCenter(t, tt, ui.RoleButton, "Toggle file list")
	if prefs.IndexClosed {
		t.Fatal("expected IndexClosed=false after second toggle")
	}

	// Optional expand panel toggle button works and flips label.
	clickCenter(t, tt, ui.RoleButton, "Expand panel")
	if expandToggles != 1 {
		t.Fatalf("expandToggles = %d, want 1", expandToggles)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Restore panel size"); !ok {
		t.Fatal("expected Restore panel size button when Expanded=true")
	}

	// Scope dropdown invokes OnScopeChange.
	clickNamed(t, tt, "main → worktree")
	if err := tt.Click("Branch vs base"); err != nil {
		t.Fatalf("select Branch vs base: %v", err)
	}
	tt.Frame()
	if changedScope != threadpanel.ChangeScopeBranch {
		t.Fatalf("OnScopeChange = %q, want %q", changedScope, threadpanel.ChangeScopeBranch)
	}
}

func TestChangesPanelQuickJumpPopover(t *testing.T) {
	data := sampleChangesData()
	data.Files = append(data.Files, threadpanel.ChangeFile{
		Path:     "go.sum",
		Revision: "rev-sum-1",
		Added:    3,
		Deleted:  1,
		OldText:  "mod v1\n",
		NewText:  "mod v2\n",
	})
	state := &threadpanel.ChangesState{}
	state.SetExpanded("ui/app/panel.go", false)
	var selected []string
	opts := threadpanel.ChangesOptions{
		Width:        820,
		OnSelectFile: func(p string) { selected = append(selected, p) },
	}
	tt := newChangesTester(t, state, &data, &opts, 820, 700, theme.AppearanceDark, "en")

	// Open jump popover via [🔍].
	clickCenter(t, tt, ui.RoleButton, "Jump to file")
	if !tt.Focused("Jump to file") {
		t.Fatal("expected quick-jump search input auto-focused on open")
	}
	tt.Type("panel.go")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()

	if state.SelectedPath != "ui/app/panel.go" || !state.IsExpanded("ui/app/panel.go") {
		t.Fatalf("expected Enter in jump popover to select and expand panel.go, got selected=%q expanded=%v", state.SelectedPath, state.IsExpanded("ui/app/panel.go"))
	}
	if len(selected) == 0 || selected[len(selected)-1] != "ui/app/panel.go" {
		t.Fatalf("expected OnSelectFile for panel.go, got %v", selected)
	}

	// Jumping to a noise file auto-opens NoiseGroupOpen and expands the file.
	if state.NoiseGroupOpen {
		t.Fatal("expected NoiseGroupOpen=false initially")
	}
	clickCenter(t, tt, ui.RoleButton, "Jump to file")
	tt.Type("go.sum")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !state.NoiseGroupOpen || state.SelectedPath != "go.sum" || !state.IsExpanded("go.sum") {
		t.Fatalf("expected jump to go.sum to open noise group and expand file, got noiseOpen=%v selected=%q expanded=%v", state.NoiseGroupOpen, state.SelectedPath, state.IsExpanded("go.sum"))
	}
}

func TestChangesPanelOrthogonalViewedAndRevisionLifecycle(t *testing.T) {
	// Nil-receiver safety and empty-revision sentinel checks.
	var nilState *threadpanel.ChangesState
	if nilState.IsViewed("a.go", "r1") || nilState.ReviewedCount(nil) != 0 || nilState.IsExpanded("a.go") {
		t.Fatal("nil ChangesState should return false/0")
	}
	nilState.SetViewed("a.go", "r1", true)
	nilState.SetExpanded("a.go", true)
	nilState.ExpandAll(nil)
	nilState.CollapseAll(nil)

	unit := &threadpanel.ChangesState{
		ViewedRevisions: map[string]string{"manual.go": ""},
	}
	if unit.IsViewed("manual.go", "") {
		t.Fatal("empty map value must not match empty revision without '*' sentinel")
	}
	unit.SetViewed("norev.go", "", true)
	if unit.ViewedRevisions["norev.go"] != "*" || !unit.IsViewed("norev.go", "") || unit.IsViewed("norev.go", "sha-1") {
		t.Fatalf("unexpected sentinel behavior: %q", unit.ViewedRevisions["norev.go"])
	}

	data := sampleChangesData()
	state := &threadpanel.ChangesState{}
	type viewedEvent struct {
		path, rev string
		viewed    bool
	}
	var events []viewedEvent
	opts := threadpanel.ChangesOptions{
		Width: 900,
		OnViewedChange: func(path, rev string, viewed bool) {
			events = append(events, viewedEvent{path, rev, viewed})
		},
	}
	tt := newChangesTester(t, state, &data, &opts, 900, 720, theme.AppearanceLight, "en")

	// Changed files start collapsed by default; expanding/collapsing header does NOT mark file Viewed.
	hdr, ok := tt.AccessByRole(ui.RoleButton, "internal/core/engine.go")
	if !ok || hdr.Expanded {
		t.Fatalf("expected engine.go collapsed by default, got ok=%v expanded=%v", ok, hdr.Expanded)
	}
	clickCenter(t, tt, ui.RoleButton, "internal/core/engine.go")
	if !state.IsExpanded("internal/core/engine.go") {
		t.Fatal("expected header toggle to expand engine.go")
	}
	clickCenter(t, tt, ui.RoleButton, "internal/core/engine.go")
	if state.IsExpanded("internal/core/engine.go") {
		t.Fatal("expected header toggle to collapse engine.go")
	}
	if state.IsViewed("internal/core/engine.go", "rev-engine-1") || state.ReviewedCount(data.Files) != 0 {
		t.Fatal("collapsing header must NEVER change Viewed state")
	}

	// Re-expand header, then click ✓ Viewed -> marks Viewed AND auto-collapses.
	clickCenter(t, tt, ui.RoleButton, "internal/core/engine.go")
	if !state.IsExpanded("internal/core/engine.go") {
		t.Fatal("expected header toggle to re-expand engine.go")
	}
	clickCenter(t, tt, ui.RoleButton, "Mark as viewed: internal/core/engine.go")
	if !state.IsViewed("internal/core/engine.go", "rev-engine-1") {
		t.Fatal("expected engine.go marked viewed")
	}
	if state.IsExpanded("internal/core/engine.go") {
		t.Fatal("marking a file viewed must auto-collapse it")
	}
	if !tt.HasText("1/4") {
		t.Fatalf("expected '1/4' counter, got %v", tt.Texts())
	}

	// Manually re-expanding a viewed file keeps Viewed=true.
	clickCenter(t, tt, ui.RoleButton, "internal/core/engine.go")
	if !state.IsExpanded("internal/core/engine.go") || !state.IsViewed("internal/core/engine.go", "rev-engine-1") {
		t.Fatal("manually expanding a viewed file must keep Viewed=true")
	}

	// Unmark Viewed -> clears Viewed and keeps expanded; re-mark -> auto-collapses.
	clickCenter(t, tt, ui.RoleButton, "Mark as not viewed: internal/core/engine.go")
	if state.IsViewed("internal/core/engine.go", "rev-engine-1") || !state.IsExpanded("internal/core/engine.go") {
		t.Fatal("unmarking viewed should clear Viewed and expand")
	}
	clickCenter(t, tt, ui.RoleButton, "Mark as viewed: internal/core/engine.go")
	if state.IsExpanded("internal/core/engine.go") {
		t.Fatal("re-marking viewed should auto-collapse")
	}

	// Revision bump resets Viewed AND auto-re-expands the file!
	data.Files[0].Revision = "rev-engine-2"
	state.Refresh()
	tt.Frame()
	if state.IsViewed("internal/core/engine.go", "rev-engine-2") {
		t.Fatal("revision bump must invalidate Viewed")
	}
	if !state.IsExpanded("internal/core/engine.go") {
		t.Fatal("revision bump on viewed auto-collapsed file must re-expand it")
	}
	if !tt.HasText("0/4") {
		t.Fatalf("expected '0/4' after revision bump, got %v", tt.Texts())
	}
	if len(events) != 3 || events[0] != (viewedEvent{"internal/core/engine.go", "rev-engine-1", true}) {
		t.Fatalf("unexpected OnViewedChange events: %+v", events)
	}
}

func TestChangesPanelNoiseGroupLargeAndBinaryFiles(t *testing.T) {
	var bigLines []string
	for i := range 520 {
		bigLines = append(bigLines, fmt.Sprintf("line_%03d := %d", i, i))
	}
	bigOld := strings.Join(bigLines, "\n") + "\n"
	bigLines[10] = "line_010 := 999"
	bigNew := strings.Join(bigLines, "\n") + "\n"

	var files []threadpanel.ChangeFile
	for i := range 11 {
		files = append(files, threadpanel.ChangeFile{
			Path:     fmt.Sprintf("pkg/file_%02d.go", i),
			Revision: "r1",
			Added:    1,
			Deleted:  1,
			OldText:  "package pkg\nvar x = 1\n",
			NewText:  "package pkg\nvar x = 2\n",
			Language: "go",
		})
	}
	files = append(files,
		threadpanel.ChangeFile{
			Path:     "pkg/huge.go",
			Revision: "r1",
			Added:    1,
			Deleted:  1,
			OldText:  bigOld,
			NewText:  bigNew,
			Language: "go",
		},
		threadpanel.ChangeFile{
			Path:     "assets/logo.png",
			Kind:     threadpanel.ChangeFileBinary,
			Revision: "r1",
		},
		threadpanel.ChangeFile{
			Path:     "pkg/empty_change.go",
			Revision: "r1",
		},
		threadpanel.ChangeFile{
			Path:     "go.sum",
			Revision: "r1",
			Added:    2,
			Deleted:  0,
			OldText:  "a\n",
			NewText:  "a\nb\nc\n",
		},
		threadpanel.ChangeFile{
			Path:     "api/service.pb.go",
			Revision: "r1",
			Added:    10,
			Deleted:  2,
			OldText:  "old\n",
			NewText:  "new\n",
		},
		threadpanel.ChangeFile{
			Path:        "custom/schema.json",
			IsGenerated: true,
			Revision:    "r1",
			Added:       4,
			Deleted:     0,
			OldText:     "{}\n",
			NewText:     "{\"a\":1}\n",
		},
	)

	data := threadpanel.ChangesData{
		Scope: threadpanel.ChangeScopeUncommitted,
		Files: files,
	}
	state := &threadpanel.ChangesState{}
	prefs := &threadpanel.ChangesPrefs{}
	var opened []string
	opts := threadpanel.ChangesOptions{
		Prefs:             prefs,
		Width:             860,
		OnOpenInWorkspace: func(p string) { opened = append(opened, p) },
	}
	tt := newChangesTester(t, state, &data, &opts, 860, 1200, theme.AppearanceDark, "en")

	// All normal and large files start collapsed by default.
	if btn, ok := tt.AccessByRole(ui.RoleButton, "pkg/file_00.go"); !ok || btn.Expanded {
		t.Fatalf("expected pkg/file_00.go collapsed by default: ok=%v expanded=%v", ok, btn.Expanded)
	}
	if btn, ok := tt.AccessByRole(ui.RoleButton, "pkg/file_10.go"); !ok || btn.Expanded {
		t.Fatalf("expected pkg/file_10.go collapsed by default: ok=%v expanded=%v", ok, btn.Expanded)
	}
	// Large file (> 500 lines) defaults to collapsed; expanding renders cleanly without panic.
	if btn, ok := tt.AccessByRole(ui.RoleButton, "pkg/huge.go"); !ok || btn.Expanded {
		t.Fatalf("expected large file pkg/huge.go collapsed by default: ok=%v expanded=%v", ok, btn.Expanded)
	}
	state.SetExpanded("pkg/huge.go", true)
	state.SetExpanded("assets/logo.png", true)
	state.SetExpanded("pkg/empty_change.go", true)
	tt.Frame()
	_ = tt.Image()
	if !tt.HasText("Binary file — diff preview unavailable") {
		t.Fatal("expected binary file notice row when assets/logo.png is expanded")
	}
	if !tt.HasText("No textual changes") {
		t.Fatal("expected empty textual diff notice row for pkg/empty_change.go")
	}

	// Collapse normal files and huge.go so the bottom noise group header sits inside the visible viewport.
	state.CollapseAll(files)
	tt.Frame()
	if !tt.HasText("Generated & lock files (3)") {
		t.Fatalf("expected collapsed noise group header for 3 files, got texts: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "go.sum"); ok {
		t.Fatal("go.sum header must stay hidden while noise group is collapsed")
	}
	clickCenter(t, tt, ui.RoleButton, "Generated & lock files (3)")
	if !state.NoiseGroupOpen {
		t.Fatal("expected NoiseGroupOpen=true after expanding noise group")
	}
	if btn, ok := tt.AccessByRole(ui.RoleButton, "go.sum"); !ok || btn.Expanded {
		t.Fatalf("expected go.sum header visible and collapsed by default inside noise group: ok=%v expanded=%v", ok, btn.Expanded)
	}

	// Disable SeparateNoiseFiles via [···] options menu -> noise group header disappears and go.sum sits directly in stream.
	openOptionsMenu(t, tt)
	if err := tt.Click("Separate generated & lock files"); err != nil {
		t.Fatalf("toggle SeparateNoiseFiles: %v", err)
	}
	tt.Frame()
	if prefs.SeparateNoiseFiles() || !prefs.DisableNoiseGrouping {
		t.Fatal("expected SeparateNoiseFiles=false after toggling off")
	}
	if tt.HasText("Generated & lock files (3)") {
		t.Fatal("noise group header should disappear when SeparateNoiseFiles is false")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "go.sum"); !ok {
		t.Fatal("expected go.sum visible in main stream when SeparateNoiseFiles is false")
	}
	_ = opened
}

func TestChangesPanelOptionsAndFileMenuActions(t *testing.T) {
	// Include a multi-hunk whitespace-only file and a normal file with > 10 unchanged lines for ShowWholeFile.
	var longOld, longNew []string
	longOld = append(longOld, "package ws", "func f() {", "\treturn")
	longNew = append(longNew, "package ws", "func f() {", "    return  ")
	for i := range 16 {
		line := fmt.Sprintf("\t_ = %d", i)
		longOld = append(longOld, line)
		longNew = append(longNew, line)
	}
	longOld = append(longOld, "}")
	longNew = append(longNew, "}")

	data := sampleChangesData()
	data.RootPath = "/workspace/atlas"
	data.Files = append(data.Files, threadpanel.ChangeFile{
		Path:     "ws.go",
		Revision: "rev-ws-1",
		Added:    1,
		Deleted:  1,
		OldText:  strings.Join(longOld, "\n") + "\n",
		NewText:  strings.Join(longNew, "\n") + "\n",
		Language: "go",
	})
	state := &threadpanel.ChangesState{}
	state.SetExpanded("ws.go", true)
	prefs := &threadpanel.ChangesPrefs{}
	var staged, unstaged, reverted, opened, external []string
	var attached []threadpanel.ChangeSelectionRef
	opts := threadpanel.ChangesOptions{
		Prefs:             prefs,
		Width:             960,
		OnStageFile:       func(p string) { staged = append(staged, p) },
		OnUnstageFile:     func(p string) { unstaged = append(unstaged, p) },
		OnRevertFile:      func(p string) { reverted = append(reverted, p) },
		OnOpenInWorkspace: func(p string) { opened = append(opened, p) },
		OnOpenExternal:    func(p string) { external = append(external, p) },
		OnAttachToChat:    func(ref threadpanel.ChangeSelectionRef) { attached = append(attached, ref) },
	}
	tt := newChangesTester(t, state, &data, &opts, 960, 1100, theme.AppearanceDark, "en")

	// Before IgnoreWhitespace, ws.go folds trailing unmodified lines ("14 unmodified lines" or similar).
	if !tt.HasText("unmodified lines") {
		t.Fatalf("expected folded unmodified-lines separator in ws.go before IgnoreWhitespace/ShowWholeFile, got %v", tt.Texts())
	}

	// Panel options switches: IgnoreWhitespace, WrapLines, HideTests, Group by folder (toggling off sets ListMode=true).
	openOptionsMenu(t, tt)
	for _, item := range []string{"Ignore whitespace", "Wrap lines", "Hide tests", "Group by folder"} {
		if err := tt.Click(item); err != nil {
			t.Fatalf("toggle option %q: %v", item, err)
		}
		tt.Frame()
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)

	if !prefs.IgnoreWhitespace || !prefs.WrapLines || !prefs.HideTests || !prefs.ListMode {
		t.Fatalf("options mismatch: ws=%v wrap=%v hideTests=%v list=%v", prefs.IgnoreWhitespace, prefs.WrapLines, prefs.HideTests, prefs.ListMode)
	}
	if tt.HasText("engine_test.go") || tt.HasText("panel_test.go") {
		t.Fatal("expected test files hidden when HideTests=true")
	}
	// With IgnoreWhitespace enabled via textdiffcore.AlignIgnoreWhitespace, ws.go has zero diff hunks so no collapsed gap separator appears.
	if tt.HasText("unmodified lines") {
		t.Fatalf("expected IgnoreWhitespace to eliminate ws.go diff hunks and separator, got %v", tt.Texts())
	}

	// Disable IgnoreWhitespace, then enable ShowWholeFile on ws.go -> separator disappears because ContextLines covers full buffer.
	prefs.IgnoreWhitespace = false
	state.Refresh()
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	if !tt.HasText("unmodified lines") {
		t.Fatal("expected ws.go separator restored after disabling IgnoreWhitespace")
	}
	hoverChangeRow(t, tt, "ws.go")
	clickNamed(t, tt, "File actions: ws.go")
	if err := tt.Click("Show whole file"); err != nil {
		t.Fatalf("click Show whole file: %v", err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !state.ShowFullFile["ws.go"] {
		t.Fatal("expected ShowFullFile[ws.go]=true")
	}
	if tt.HasText("unmodified lines") {
		t.Fatal("expected Show whole file to unfold all context lines")
	}

	// ExpandAll / CollapseAll from [···] menu.
	openOptionsMenu(t, tt)
	if err := tt.Click("Collapse all"); err != nil {
		t.Fatalf("click Collapse all: %v", err)
	}
	tt.Frame()
	if state.IsExpanded("internal/core/engine.go") || state.IsExpanded("ui/app/panel.go") {
		t.Fatal("expected Collapse all to fold all visible files")
	}
	openOptionsMenu(t, tt)
	if err := tt.Click("Expand all"); err != nil {
		t.Fatalf("click Expand all: %v", err)
	}
	tt.Frame()
	if !state.IsExpanded("internal/core/engine.go") || !state.IsExpanded("ui/app/panel.go") {
		t.Fatal("expected Expand all to unfold all visible files")
	}

	// Header ↗ Open file button (revealed on row hover).
	hoverChangeRow(t, tt, "internal/core/engine.go")
	clickCenter(t, tt, ui.RoleButton, "Open in main tab: internal/core/engine.go")
	if len(opened) != 1 || opened[0] != "internal/core/engine.go" {
		t.Fatalf("OnOpenInWorkspace = %v", opened)
	}

	// Per-file ··· menu actions: Attach to chat (file-level), Copy path, Reveal in file manager, Unstage, Stage, Revert.
	runFileAction := func(path, action string) {
		t.Helper()
		hoverChangeRow(t, tt, path)
		clickNamed(t, tt, "File actions: "+path)
		if err := tt.Click(action); err != nil {
			t.Fatalf("click %q in menu for %s: %v", action, path, err)
		}
		tt.Frame()
	}
	runFileAction("internal/core/engine.go", "Attach to chat")
	if len(attached) != 1 || attached[0].Path != "internal/core/engine.go" || attached[0].StartLine != 0 || attached[0].EndLine != 0 {
		t.Fatalf("file-level attach = %+v", attached)
	}
	runCopySubmenu := func(path, sub string) string {
		t.Helper()
		hoverChangeRow(t, tt, path)
		clickNamed(t, tt, "File actions: "+path)
		if err := tt.Click("Copy"); err != nil {
			t.Fatalf("open Copy submenu for %s: %v", path, err)
		}
		tt.Frame()
		if err := tt.Click(sub); err != nil {
			t.Fatalf("click %q in Copy submenu for %s: %v", sub, path, err)
		}
		tt.Frame()
		return tt.Clipboard()
	}
	if got := runCopySubmenu("internal/core/engine.go", "Absolute Path"); got != "/workspace/atlas/internal/core/engine.go" {
		t.Fatalf("abs clipboard = %q", got)
	}
	if got := runCopySubmenu("internal/core/engine.go", "Relative Path"); got != "internal/core/engine.go" {
		t.Fatalf("rel clipboard = %q", got)
	}
	if got := runCopySubmenu("internal/core/engine.go", "File Name"); got != "engine.go" {
		t.Fatalf("name clipboard = %q", got)
	}
	runFileAction("internal/core/engine.go", "Reveal in file manager")
	if len(external) != 1 || external[0] != "internal/core/engine.go" {
		t.Fatalf("OnOpenExternal = %v", external)
	}
	runFileAction("internal/core/engine.go", "Unstage file")
	if len(unstaged) != 1 || unstaged[0] != "internal/core/engine.go" {
		t.Fatalf("OnUnstageFile = %v", unstaged)
	}
	runFileAction("ui/app/panel.go", "Stage file")
	if len(staged) != 1 || staged[0] != "ui/app/panel.go" {
		t.Fatalf("OnStageFile = %v", staged)
	}
	runFileAction("ui/app/panel.go", "Revert file")
	if len(reverted) != 1 || reverted[0] != "ui/app/panel.go" {
		t.Fatalf("OnRevertFile = %v", reverted)
	}

	// Disabling AllowStaging hides Stage/Unstage actions and Staged group.
	data.AllowStaging = false
	state.Refresh()
	tt.Frame()
	hoverChangeRow(t, tt, "ui/app/panel.go")
	clickNamed(t, tt, "File actions: ui/app/panel.go")
	if tt.HasText("Stage file") || tt.HasText("Unstage file") {
		t.Fatal("Stage/Unstage actions must be omitted when AllowStaging=false")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()

	// Toggle back from flat List mode to Tree mode via index header icon button.
	clickCenter(t, tt, ui.RoleButton, "Tree view")
	if prefs.ListMode {
		t.Fatal("expected ListMode=false after clicking index header Tree view toggle")
	}
}

func TestChangesPanelDualTrackAnnotations(t *testing.T) {
	data := threadpanel.ChangesData{
		Scope: threadpanel.ChangeScopeUncommitted,
		Files: []threadpanel.ChangeFile{
			{
				Path:     "internal/core/engine.go",
				Revision: "r1",
				Added:    1,
				Deleted:  1,
				OldText:  "package core\n\nfunc Run() int {\n\treturn 1\n}\n",
				NewText:  "package core\n\nfunc Run() int {\n\treturn 2\n}\n",
				Language: "go",
			},
			{
				Path:     "ui/app/panel.go",
				Revision: "r1",
				Added:    1,
				Deleted:  1,
				OldText:  "package app\n\nvar title = \"old\"\n",
				NewText:  "package app\n\nvar title = \"new\"\n",
				Language: "go",
			},
		},
	}
	state := &threadpanel.ChangesState{}
	prefs := &threadpanel.ChangesPrefs{SplitMode: threadpanel.DiffSplitUnified}
	state.ExpandAll(data.Files)
	var attached []threadpanel.ChangeSelectionRef
	var addedNotes, sentNow, sentBatch []threadpanel.ChangeReviewNote
	var deletedIDs []string
	var selected []string
	noteSeq := 0
	opts := threadpanel.ChangesOptions{
		Prefs:        prefs,
		Width:        600,
		OnSelectFile: func(p string) { selected = append(selected, p) },
		OnAttachToChat: func(ref threadpanel.ChangeSelectionRef) {
			attached = append(attached, ref)
		},
		OnAddNote: func(note threadpanel.ChangeReviewNote) {
			noteSeq++
			note.ID = fmt.Sprintf("added-%d", noteSeq)
			addedNotes = append(addedNotes, note)
			data.Notes = append(data.Notes, note)
		},
		OnSendNoteNow: func(note threadpanel.ChangeReviewNote) {
			sentNow = append(sentNow, note)
		},
		OnDeleteNote: func(id string) {
			deletedIDs = append(deletedIDs, id)
			kept := data.Notes[:0]
			for _, n := range data.Notes {
				if n.ID != id {
					kept = append(kept, n)
				}
			}
			data.Notes = kept
		},
		OnSendNotes: func(notes []threadpanel.ChangeReviewNote) {
			sentBatch = notes
		},
	}
	tt := newChangesTester(t, state, &data, &opts, 600, 760, theme.AppearanceDark, "en")

	// Zero-footprint: 0 notes => NO bottom tray rendered.
	if tt.HasText("Review notes") || tt.HasText("Send to chat") {
		t.Fatalf("expected zero-footprint (no bottom tray) when Notes is empty, got %v", tt.Texts())
	}

	hdr, ok := tt.AccessByRole(ui.RoleButton, "internal/core/engine.go")
	if !ok {
		t.Fatal("missing engine.go sticky header")
	}
	diffTop := hdr.Bounds.Y + hdr.Bounds.H + 4

	findLineCenterY := func(text string) (float32, float32) {
		t.Helper()
		for _, a := range tt.AccessAll() {
			if a.Name == text && a.Bounds.H > 0 {
				return a.Bounds.X, a.Bounds.Y + a.Bounds.H/2
			}
		}
		t.Fatalf("missing diff line %q; access=%v", text, formatAccess(tt))
		return 0, 0
	}
	selectDeletedOldL4 := func() {
		t.Helper()
		textX, y := findLineCenterY("\treturn 1")
		// Click the line-number gutter directly (to the right of the hover '+' area if needed).
		gutterX := max(float32(4), textX-12)
		tt.MoveTo(ui.Point{X: textX + 40, Y: y})
		tt.Frame()
		tt.ClickAt(ui.Point{X: gutterX, Y: y})
		tt.Frame()
		if !tt.HasText("old L4") {
			t.Fatalf("expected unified deleted line selection 'old L4' at (%.1f, %.1f); texts=%v", gutterX, y, tt.Texts())
		}
	}

	// Select deleted line (old line 4: "\treturn 1") in Unified diff.
	selectDeletedOldL4()

	// Track A: 1-click Attach to chat from line-selection bar extracts snippet and clears selection.
	clickCenter(t, tt, ui.RoleButton, "Attach to chat")
	if len(attached) != 1 || attached[0].Path != "internal/core/engine.go" || attached[0].Side != editor.DiffOld || attached[0].StartLine != 4 || attached[0].EndLine != 4 || !strings.Contains(attached[0].Snippet, "return 1") {
		t.Fatalf("unexpected line-selection attach ref: %+v", attached)
	}
	if tt.HasText("old L4") {
		t.Fatal("selection bar should clear after Attach to chat")
	}

	// Select deleted line again and click "Add note" -> opens inline draft card for DiffOld!
	selectDeletedOldL4()
	clickCenter(t, tt, ui.RoleButton, "Add note")
	if _, ok := tt.AccessByRole(ui.RoleTextField, "Add note"); !ok {
		t.Fatalf("expected inline draft textarea mounted; access=%v", formatAccess(tt))
	}

	// IME guard: while composing, Escape and Ctrl+Enter must NOT cancel or submit the draft.
	tt.Compose("zhong", len("zhong"))
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTextField, "Add note"); !ok {
		t.Fatal("Escape during active IME composition must not cancel inline draft")
	}
	tt.Key(ui.Ctrl, ui.KeyEnter)
	tt.Frame()
	if len(addedNotes) != 0 {
		t.Fatal("Ctrl+Enter during active IME composition must not submit inline draft")
	}
	// Clear composition, then Escape cancels cleanly.
	tt.Compose("", 0)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTextField, "Add note"); ok {
		t.Fatal("unmodified Escape outside IME composition should cancel inline draft")
	}

	// Re-open inline draft via line selection and submit with Ctrl+Enter (Add to queue).
	selectDeletedOldL4()
	clickCenter(t, tt, ui.RoleButton, "Add note")
	tt.Type("Keep fallback behavior")
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyEnter)
	tt.Frame()
	if len(addedNotes) != 1 || !addedNotes[0].OldSide || addedNotes[0].Line != 4 || addedNotes[0].Body != "Keep fallback behavior" {
		t.Fatalf("Ctrl+Enter submitted note = %+v", addedNotes)
	}
	// Saved inline note card appears and bottom tray is now visible.
	if !tt.HasText("Keep fallback behavior") || !tt.HasText("Review notes (1)") || !tt.HasText("Send to chat (1)") {
		t.Fatalf("expected saved note inline and in bottom tray, got texts: %v", tt.Texts())
	}

	// Track B: Gutter '+' button opens inline draft card; test "Send now".
	_, newLineY := findLineCenterY("\treturn 2")
	tt.MoveTo(ui.Point{X: 14, Y: newLineY})
	tt.Frame()
	openedViaGutter := false
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton && strings.HasPrefix(a.Name, "Line ") {
			tt.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
			tt.Frame()
			openedViaGutter = true
			break
		}
	}
	if !openedViaGutter {
		t.Fatalf("expected hovering gutter to reveal '+' button; access=%v", formatAccess(tt))
	}
	tt.Type("Send immediately")
	tt.Frame()
	clickCenter(t, tt, ui.RoleButton, "Send now")
	if len(sentNow) != 1 || sentNow[0].Body != "Send immediately" {
		t.Fatalf("OnSendNoteNow = %+v", sentNow)
	}

	// Bottom tray: seed 3 notes across two files, collapse panel.go, test prev/next wrap & auto-expand, copy, delete, send clone.
	data.Notes = sampleNotes()
	state.SetExpanded("ui/app/panel.go", false)
	tt.Frame()
	clickCenter(t, tt, ui.RoleButton, "Review notes (3) ↓")
	if state.ActiveNoteIndex != 1 || state.SelectedPath != "ui/app/panel.go" || !state.IsExpanded("ui/app/panel.go") {
		t.Fatalf("next note jump failed: idx=%d selected=%q expanded=%v", state.ActiveNoteIndex, state.SelectedPath, state.IsExpanded("ui/app/panel.go"))
	}
	clickCenter(t, tt, ui.RoleButton, "Review notes (3) ↑")
	clickCenter(t, tt, ui.RoleButton, "Review notes (3) ↑")
	if state.ActiveNoteIndex != 2 {
		t.Fatalf("expected wrap to index 2, got %d", state.ActiveNoteIndex)
	}
	if len(selected) == 0 {
		t.Fatal("expected tray navigation to fire OnSelectFile")
	}

	// Expand tray, verify range formatting ("ui/app/panel.go:2-3"), copy all, send cloned slice, delete note.
	clickCenter(t, tt, ui.RoleButton, "Review notes (3)")
	if !state.NotesOpen || !tt.HasText("ui/app/panel.go:2-3") {
		t.Fatalf("expected expanded notes tray with range link, got texts: %v", tt.Texts())
	}
	clickCenter(t, tt, ui.RoleButton, "Copy all notes")
	if clip := tt.Clipboard(); !strings.Contains(clip, "internal/core/engine.go:4:") || !strings.Contains(clip, "ui/app/panel.go:2-3:") {
		t.Fatalf("unexpected copied notes clipboard: %q", clip)
	}
	clickCenter(t, tt, ui.RoleButton, "Send to chat (3)")
	if len(sentBatch) != 3 || sentBatch[1].ID != "n2" {
		t.Fatalf("OnSendNotes = %+v, want 3 notes", sentBatch)
	}
	sentBatch[0].Body = "mutated"
	if data.Notes[0].Body == "mutated" {
		t.Fatal("OnSendNotes must pass a cloned slice")
	}
	clickCenter(t, tt, ui.RoleButton, "Delete note")
	if len(deletedIDs) != 1 || len(data.Notes) != 2 {
		t.Fatalf("delete note failed: deleted=%v remaining=%d", deletedIDs, len(data.Notes))
	}

	// Clear notes -> tray vanishes (0 px).
	data.Notes = nil
	state.Refresh()
	tt.Frame()
	if tt.HasText("Review notes") {
		t.Fatal("bottom tray must disappear when Notes becomes empty")
	}
	// Without note callbacks, no gutter '+' button mounts.
	noNoteState := &threadpanel.ChangesState{}
	noNoteState.SetExpanded("internal/core/engine.go", true)
	noNoteOpts := threadpanel.ChangesOptions{Width: 680}
	ttNoNote := newChangesTester(t, noNoteState, &data, &noNoteOpts, 680, 760, theme.AppearanceDark, "en")
	ttNoNote.MoveTo(ui.Point{X: 14, Y: diffTop + 12})
	ttNoNote.Frame()
	for _, a := range ttNoNote.AccessAll() {
		if a.Role == ui.RoleButton && strings.HasPrefix(a.Name, "Line ") {
			t.Fatalf("gutter '+' button must not appear when OnAddNote and OnSendNoteNow are nil: %+v", a)
		}
	}
}

func TestChangesPanelStagedUnstagedIndependentViewed(t *testing.T) {
	data := threadpanel.ChangesData{
		Scope:        threadpanel.ChangeScopeUncommitted,
		AllowStaging: true,
		Files: []threadpanel.ChangeFile{
			{Path: "pkg/shared.go", Revision: "rev-staged", Staged: true, Added: 4, Deleted: 1, OldText: "a\n", NewText: "b\n"},
			{Path: "pkg/shared.go", Revision: "rev-unstaged", Staged: false, Added: 2, Deleted: 0, OldText: "b\n", NewText: "c\n"},
		},
	}
	state := &threadpanel.ChangesState{}
	opts := threadpanel.ChangesOptions{Width: 780}
	tt := newChangesTester(t, state, &data, &opts, 780, 640, theme.AppearanceDark, "en")

	var btns []ui.AccessInfo
	for _, n := range tt.AccessAll() {
		if n.Role == ui.RoleButton && n.Name == "Mark as viewed: pkg/shared.go" {
			btns = append(btns, n)
		}
	}
	if len(btns) != 2 {
		t.Fatalf("expected 2 independent Viewed buttons for staged/unstaged pkg/shared.go, got %d", len(btns))
	}
	tt.ClickAt(ui.Point{X: btns[0].Bounds.X + btns[0].Bounds.W/2, Y: btns[0].Bounds.Y + btns[0].Bounds.H/2})
	tt.Frame()
	if state.ReviewedCount(data.Files) != 1 || !tt.HasText("1/2") {
		t.Fatalf("marking staged entry viewed gave count=%d, want 1", state.ReviewedCount(data.Files))
	}
	clickCenter(t, tt, ui.RoleButton, "Mark as viewed: pkg/shared.go")
	if state.ReviewedCount(data.Files) != 2 || !tt.HasText("2/2") {
		t.Fatalf("marking unstaged entry viewed gave count=%d, want 2", state.ReviewedCount(data.Files))
	}
	clickCenter(t, tt, ui.RoleButton, "Mark as not viewed: pkg/shared.go")
	if state.ReviewedCount(data.Files) != 1 || !tt.HasText("1/2") {
		t.Fatalf("unmarking one entry cleared the other: count=%d", state.ReviewedCount(data.Files))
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
			for _, width := range []int{340, 540, 780, 1000} {
				t.Run(fmt.Sprintf("%s-%s-%d", m.name, locale, width), func(t *testing.T) {
					data := sampleChangesData()
					data.Scope = threadpanel.ChangeScopeBranch
					data.HeadLabel = ""
					data.Notes = sampleNotes()
					data.Files = append(data.Files,
						threadpanel.ChangeFile{Path: "", Revision: "empty"},
						data.Files[0], // duplicate path in same group
					)
					state := &threadpanel.ChangesState{
						SelectedPath: "internal/core/engine.go",
						NotesOpen:    true,
					}
					opts := threadpanel.ChangesOptions{Width: float32(width)}
					tt := newChangesTester(t, state, &data, &opts, width, 720, m.mode, locale)
					_ = tt.Image()

					// Empty scope renders cleanly without panic.
					empty := threadpanel.ChangesData{Scope: threadpanel.ChangeScopeTurn}
					emptyState := &threadpanel.ChangesState{}
					ttEmpty := newChangesTester(t, emptyState, &empty, &opts, width, 720, m.mode, locale)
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
	_ = panelTester(t, func() {
		theme.AdoptAppearance(app)
		threadpanel.ChangesPanel(nil, ui.NewSignal(&threadpanel.ChangesData{}), threadpanel.ChangesOptions{Width: 600})
	}, 600, 400)
}

func makeNumberedLines(prefix string, count, changedIdx int) (oldText, newText string) {
	var oldB, newB strings.Builder
	for i := 1; i <= count; i++ {
		if i == changedIdx {
			fmt.Fprintf(&oldB, "%s old line %03d\n", prefix, i)
			fmt.Fprintf(&newB, "%s new line %03d\n", prefix, i)
			continue
		}
		fmt.Fprintf(&oldB, "%s shared line %03d\n", prefix, i)
		fmt.Fprintf(&newB, "%s shared line %03d\n", prefix, i)
	}
	return oldB.String(), newB.String()
}

func hasAccessContaining(tt *ui.Tester, substr string) bool {
	for _, n := range tt.AccessAll() {
		if n.Role != ui.RoleTextField && strings.Contains(n.Name, substr) {
			return true
		}
	}
	return false
}

func countTextsEqual(tt *ui.Tester, target string) int {
	n := 0
	for _, s := range tt.Texts() {
		if s == target {
			n++
		}
	}
	return n
}

func TestChangesPanelTwentySixExpandedFilesNoThrash(t *testing.T) {
	largeOld, largeNew := makeNumberedLines("big", 520, 2)
	files := make([]threadpanel.ChangeFile, 0, 26)
	files = append(files, threadpanel.ChangeFile{
		Path:     "pkg/f00_large.go",
		Revision: "rev-00",
		Added:    1,
		Deleted:  1,
		OldText:  largeOld,
		NewText:  largeNew,
	})
	for i := 1; i < 26; i++ {
		files = append(files, threadpanel.ChangeFile{
			Path:     fmt.Sprintf("pkg/f%02d.go", i),
			Revision: fmt.Sprintf("rev-%02d", i),
			Added:    1,
			Deleted:  1,
			OldText:  fmt.Sprintf("package p\nconst v%02d = 1\n", i),
			NewText:  fmt.Sprintf("package p\nconst v%02d = 2\n", i),
		})
	}
	data := threadpanel.ChangesData{
		Scope: threadpanel.ChangeScopeUncommitted,
		Files: files,
		Notes: []threadpanel.ChangeReviewNote{
			{ID: "jump-250", Path: "pkg/f00_large.go", Line: 250, Body: "anchor note"},
		},
	}
	state := &threadpanel.ChangesState{NotesOpen: true}
	state.ExpandAll(files)
	state.ShowFullFile = map[string]bool{"pkg/f00_large.go": true}
	opts := threadpanel.ChangesOptions{
		Width:          760,
		OnAttachToChat: func(threadpanel.ChangeSelectionRef) {},
	}
	tt := newChangesTester(t, state, &data, &opts, 760, 720, theme.AppearanceDark, "en")

	// Locate line 2 inside large file f00 and click its gutter to set SelectedLines.
	var line2 ui.AccessInfo
	foundLine2 := false
	for _, n := range tt.AccessAll() {
		if strings.Contains(n.Name, "big new line 002") {
			line2 = n
			foundLine2 = true
			break
		}
	}
	if !foundLine2 {
		t.Fatalf("expected big new line 002 in expanded f00_large.go")
	}
	gx := max(float32(4), line2.Bounds.X-12)
	gy := line2.Bounds.Y + line2.Bounds.H/2
	tt.ClickAt(ui.Point{X: gx, Y: gy})
	tt.Frame()
	if !tt.HasText("L2") {
		t.Fatalf("expected selection bar 'L2' on f00_large.go; texts=%v", tt.Texts())
	}

	// Jump to line 250 so f00_large.go scrolls internally deep into its 480-DIP viewport.
	clickCenter(t, tt, ui.RoleButton, "pkg/f00_large.go:250")
	tt.Frame()
	tt.Frame()
	if !hasAccessContaining(tt, "big shared line 250") || hasAccessContaining(tt, "big shared line 001") {
		t.Fatalf("expected f00_large.go internal scroll on line 250 (has250=%v has001=%v)",
			hasAccessContaining(tt, "big shared line 250"), hasAccessContaining(tt, "big shared line 001"))
	}

	// Render multiple subsequent frames with all 26 expanded files mounted:
	// neither SelectedLines nor internal ScrollY (nor DiffState buffers) may reset via eviction!
	for range 5 {
		tt.Frame()
	}
	if !tt.HasText("L2") {
		t.Fatal("26 expanded files evicted f00_large.go and reset SelectedLines")
	}
	if !hasAccessContaining(tt, "big shared line 250") || hasAccessContaining(tt, "big shared line 001") {
		t.Fatalf("26 expanded files evicted f00_large.go and reset ScrollY (has250=%v has001=%v)",
			hasAccessContaining(tt, "big shared line 250"), hasAccessContaining(tt, "big shared line 001"))
	}

	// Collapse 12 files (exceeding collapsed warm pool cap 8), then remove 20 files to verify safe pruning.
	for i := 1; i <= 12; i++ {
		state.SetExpanded(fmt.Sprintf("pkg/f%02d.go", i), false)
	}
	tt.Frame()
	if !tt.HasText("L2") {
		t.Fatal("collapsing sibling files must not disturb pinned expanded entry f00_large.go")
	}
	data.Files = data.Files[:6]
	state.Refresh()
	tt.Frame()
	if !tt.HasText("0/6") {
		t.Fatalf("expected 0/6 after pruning snapshot, got %v", tt.Texts())
	}
}

func TestChangesPanelInlineNotesSkipFileLevelAndEmptyBuffer(t *testing.T) {
	data := threadpanel.ChangesData{
		Scope: threadpanel.ChangeScopeUncommitted,
		Files: []threadpanel.ChangeFile{
			{
				Path:     "pkg/a.go",
				Revision: "rev-1",
				Added:    1,
				Deleted:  1,
				OldText:  "package a\nvar x = 1\nvar y = 2\n",
				NewText:  "package a\nvar x = 10\nvar y = 2\n",
			},
			{
				Path:     "pkg/added.go",
				Kind:     threadpanel.ChangeFileAdded,
				Revision: "rev-1",
				Added:    1,
				OldText:  "",
				NewText:  "package added\n",
			},
		},
		Notes: []threadpanel.ChangeReviewNote{
			{ID: "n-file", Path: "pkg/a.go", Line: 0, Body: "FILE_LEVEL_NOTE"},
			{ID: "n-neg", Path: "pkg/a.go", Line: -5, Body: "NEGATIVE_LINE_NOTE"},
			{ID: "n-empty", Path: "pkg/added.go", Line: 1, OldSide: true, Body: "EMPTY_BUFFER_NOTE"},
			{ID: "n-eof", Path: "pkg/a.go", Line: 99, Body: "PAST_EOF_NOTE"},
		},
	}
	state := &threadpanel.ChangesState{NotesOpen: false}
	state.ExpandAll(data.Files)
	var sent []threadpanel.ChangeReviewNote
	opts := threadpanel.ChangesOptions{
		Width:       760,
		OnSendNotes: func(notes []threadpanel.ChangeReviewNote) { sent = notes },
	}
	tt := newChangesTester(t, state, &data, &opts, 760, 720, theme.AppearanceLight, "en")
	tt.Frame()
	tt.Frame()

	if tt.HasText("FILE_LEVEL_NOTE") {
		t.Fatal("Line==0 file-level note must NOT mount inline inside DiffViewer")
	}
	if tt.HasText("NEGATIVE_LINE_NOTE") {
		t.Fatal("negative Line note must NOT mount inline inside DiffViewer")
	}
	if tt.HasText("EMPTY_BUFFER_NOTE") {
		t.Fatal("note targeting empty Old buffer must NOT mount inline inside DiffViewer")
	}
	if !tt.HasText("PAST_EOF_NOTE") {
		t.Fatal("positive past-EOF note should clamp to last line and render inline")
	}
	if !tt.HasText("Review notes (4)") {
		t.Fatalf("bottom tray should count all 4 notes including file-level; texts=%v", tt.Texts())
	}

	// Expanding the bottom tray shows the file-level note, and Send all preserves all 4 notes.
	clickCenter(t, tt, ui.RoleButton, "Review notes (4)")
	if !tt.HasText("FILE_LEVEL_NOTE") {
		t.Fatal("bottom review-notes tray should display file-level note")
	}
	clickCenter(t, tt, ui.RoleButton, "Send to chat (4)")
	if len(sent) != 4 {
		t.Fatalf("sent notes count = %d, want 4", len(sent))
	}
}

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
