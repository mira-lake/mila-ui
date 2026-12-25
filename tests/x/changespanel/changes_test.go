package changespanel_test

import (
	"fmt"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/changespanel"
)

func sampleChangesData() changespanel.Data {
	return changespanel.Data{
		Scope:        changespanel.ScopeUncommitted,
		BaseLabel:    "main",
		HeadLabel:    "worktree",
		AllowStaging: true,
		Files: []changespanel.File{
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

func sampleNotes() []changespanel.ReviewNote {
	return []changespanel.ReviewNote{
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
	state *changespanel.State,
	data *changespanel.Data,
	opts *changespanel.Options,
	width, height int,
	mode theme.AppearanceMode,
	locale string,
) *ui.Tester {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
	dataSig := ui.NewSignal(data)
	tt := panelTester(t, func() {
		theme.AdoptAppearance(app)
		changespanel.Panel(state, dataSig, *opts)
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
	state := &changespanel.State{}
	prefs := &changespanel.Prefs{}
	var selectedPaths []string
	var changedScope changespanel.Scope
	expandToggles := 0
	// Optional expand button omitted when OnToggleExpand is nil.
	{
		nilState := &changespanel.State{}
		nilOpts := changespanel.Options{Prefs: &changespanel.Prefs{}}
		ttNoExpand := newChangesTester(t, nilState, &data, &nilOpts, 360, 760, theme.AppearanceDark, "en")
		if _, ok := ttNoExpand.AccessByRole(ui.RoleButton, "Expand panel"); ok {
			t.Fatal("expand panel button must be hidden when OnToggleExpand is nil")
		}
	}

	expanded := ui.NewSignal(false)
	opts := changespanel.Options{
		Prefs:    prefs,
		Expanded: expanded.Get,
		OnToggleExpand: func() {
			expandToggles++
			expanded.Set(!expanded.Peek())
		},
		OnSelectFile: func(path string) {
			selectedPaths = append(selectedPaths, path)
		},
		OnScopeChange: func(sc changespanel.Scope) {
			changedScope = sc
		},
	}

	tt := newChangesTester(t, state, &data, &opts, 360, 760, theme.AppearanceDark, "en")

	// Zero-value ChangesPrefs enables SeparateNoiseFiles by default.
	if !prefs.SeparateNoiseFiles() {
		t.Fatal("expected zero-value Prefs SeparateNoiseFiles() == true")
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
	if state.DiffState.Layout != editor.DiffSplit || prefs.SplitMode != changespanel.DiffSplitSideBySide {
		t.Fatalf("expected Split preference active, got layout=%v split=%q", state.DiffState.Layout, prefs.SplitMode)
	}
	tt.Resize(420, 760)
	tt.Frame()
	if state.DiffState.Layout != editor.DiffUnified || prefs.SplitMode != changespanel.DiffSplitSideBySide {
		t.Fatalf("expected temporary Unified fallback preserving DiffSplitSideBySide at 420 DIP, got layout=%v split=%q", state.DiffState.Layout, prefs.SplitMode)
	}
	tt.Resize(1000, 760)
	tt.Frame()
	if state.DiffState.Layout != editor.DiffSplit {
		t.Fatalf("expected Split restored after returning wide, got %v", state.DiffState.Layout)
	}
	prefs.SplitMode = changespanel.DiffSplitUnified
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
	if changedScope != changespanel.ScopeBranch {
		t.Fatalf("OnScopeChange = %q, want %q", changedScope, changespanel.ScopeBranch)
	}
}

func TestChangesPanelQuickJumpPopover(t *testing.T) {
	data := sampleChangesData()
	data.Files = append(data.Files, changespanel.File{
		Path:     "go.sum",
		Revision: "rev-sum-1",
		Added:    3,
		Deleted:  1,
		OldText:  "mod v1\n",
		NewText:  "mod v2\n",
	})
	state := &changespanel.State{}
	state.SetExpanded("ui/app/panel.go", false)
	var selected []string
	opts := changespanel.Options{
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
	var nilState *changespanel.State
	if nilState.IsViewed("a.go", "r1") || nilState.ReviewedCount(nil) != 0 || nilState.IsExpanded("a.go") {
		t.Fatal("nil State should return false/0")
	}
	nilState.SetViewed("a.go", "r1", true)
	nilState.SetExpanded("a.go", true)
	nilState.ExpandAll(nil)
	nilState.CollapseAll(nil)

	unit := &changespanel.State{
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
	state := &changespanel.State{}
	type viewedEvent struct {
		path, rev string
		viewed    bool
	}
	var events []viewedEvent
	opts := changespanel.Options{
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
	clickCenter(t, tt, ui.RoleToggleButton, "Mark as viewed: internal/core/engine.go")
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
	clickCenter(t, tt, ui.RoleToggleButton, "Mark as not viewed: internal/core/engine.go")
	if state.IsViewed("internal/core/engine.go", "rev-engine-1") || !state.IsExpanded("internal/core/engine.go") {
		t.Fatal("unmarking viewed should clear Viewed and expand")
	}
	clickCenter(t, tt, ui.RoleToggleButton, "Mark as viewed: internal/core/engine.go")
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

	var files []changespanel.File
	for i := range 11 {
		files = append(files, changespanel.File{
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
		changespanel.File{
			Path:     "pkg/huge.go",
			Revision: "r1",
			Added:    1,
			Deleted:  1,
			OldText:  bigOld,
			NewText:  bigNew,
			Language: "go",
		},
		changespanel.File{
			Path:     "assets/logo.png",
			Kind:     changespanel.FileBinary,
			Revision: "r1",
		},
		changespanel.File{
			Path:     "pkg/empty_change.go",
			Revision: "r1",
		},
		changespanel.File{
			Path:     "go.sum",
			Revision: "r1",
			Added:    2,
			Deleted:  0,
			OldText:  "a\n",
			NewText:  "a\nb\nc\n",
		},
		changespanel.File{
			Path:     "api/service.pb.go",
			Revision: "r1",
			Added:    10,
			Deleted:  2,
			OldText:  "old\n",
			NewText:  "new\n",
		},
		changespanel.File{
			Path:        "custom/schema.json",
			IsGenerated: true,
			Revision:    "r1",
			Added:       4,
			Deleted:     0,
			OldText:     "{}\n",
			NewText:     "{\"a\":1}\n",
		},
	)

	data := changespanel.Data{
		Scope: changespanel.ScopeUncommitted,
		Files: files,
	}
	state := &changespanel.State{}
	prefs := &changespanel.Prefs{}
	var opened []string
	opts := changespanel.Options{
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

func TestChangesPanelOpenFileInTabHook(t *testing.T) {
	var promotedDiff string
	cs := &changespanel.State{}
	cData := changespanel.Data{
		Scope: changespanel.ScopeUncommitted,
		Files: []changespanel.File{
			{Path: "src/main.go", Revision: "r1", Added: 2, Deleted: 1, OldText: "a\n", NewText: "b\nc\n"},
		},
	}
	cTT := panelTester(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			changespanel.Panel(cs, ui.NewSignal(&cData), changespanel.Options{
				Width:           760,
				OnOpenFileInTab: func(p string) { promotedDiff = p },
			}).Key("changes")
		})
	}, 760, 480)
	cTT.SetLocale("en")
	cTT.Frame()
	rowBtn, ok := cTT.AccessByRole(ui.RoleButton, "src/main.go")
	if !ok {
		t.Fatal("missing Panel row src/main.go")
	}
	cTT.MoveTo(ui.Point{X: rowBtn.Bounds.X + rowBtn.Bounds.W/2, Y: rowBtn.Bounds.Y + rowBtn.Bounds.H/2})
	cTT.Frame()
	if err := cTT.Click("Open in main tab: src/main.go"); err != nil {
		t.Fatalf("click Panel OnOpenFileInTab button: %v", err)
	}
	cTT.Frame()
	if promotedDiff != "src/main.go" {
		t.Fatalf("Panel OnOpenFileInTab = %q, want src/main.go", promotedDiff)
	}
}
