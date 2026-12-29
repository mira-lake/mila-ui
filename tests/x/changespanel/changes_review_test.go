package changespanel_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/changespanel"
)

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
	data.Files = append(data.Files, changespanel.File{
		Path:     "ws.go",
		Revision: "rev-ws-1",
		Added:    1,
		Deleted:  1,
		OldText:  strings.Join(longOld, "\n") + "\n",
		NewText:  strings.Join(longNew, "\n") + "\n",
		Language: "go",
	})
	state := &changespanel.State{}
	state.SetExpanded("ws.go", true)
	prefs := &changespanel.Prefs{}
	var staged, unstaged, reverted, opened, external []string
	var attached []changespanel.SelectionRef
	opts := changespanel.Options{
		Prefs:             prefs,
		Width:             960,
		OnStageFile:       func(p string) { staged = append(staged, p) },
		OnUnstageFile:     func(p string) { unstaged = append(unstaged, p) },
		OnRevertFile:      func(p string) { reverted = append(reverted, p) },
		OnOpenInWorkspace: func(p string) { opened = append(opened, p) },
		OnOpenExternal:    func(p string) { external = append(external, p) },
		OnAttachToChat:    func(ref changespanel.SelectionRef) { attached = append(attached, ref) },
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
	state.SelectedPath = "internal/core/engine.go"
	state.Refresh()
	tt.Frame()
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
	data := changespanel.Data{
		Scope: changespanel.ScopeUncommitted,
		Files: []changespanel.File{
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
	state := &changespanel.State{}
	prefs := &changespanel.Prefs{SplitMode: changespanel.DiffSplitUnified}
	state.ExpandAll(data.Files)
	var attached []changespanel.SelectionRef
	var addedNotes, sentNow, sentBatch []changespanel.ReviewNote
	var deletedIDs []string
	var selected []string
	noteSeq := 0
	opts := changespanel.Options{
		Prefs:        prefs,
		Width:        600,
		OnSelectFile: func(p string) { selected = append(selected, p) },
		OnAttachToChat: func(ref changespanel.SelectionRef) {
			attached = append(attached, ref)
		},
		OnAddNote: func(note changespanel.ReviewNote) {
			noteSeq++
			note.ID = fmt.Sprintf("added-%d", noteSeq)
			addedNotes = append(addedNotes, note)
			data.Notes = append(data.Notes, note)
		},
		OnSendNoteNow: func(note changespanel.ReviewNote) {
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
		OnSendNotes: func(notes []changespanel.ReviewNote) {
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
	if len(addedNotes) != 1 || !addedNotes[0].OldSide || addedNotes[0].Line != 4 || addedNotes[0].Body != "Keep fallback behavior" || addedNotes[0].Revision != "r1" || addedNotes[0].Snippet != "\treturn 1" {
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
	if len(sentNow) != 1 || sentNow[0].Body != "Send immediately" || sentNow[0].Revision != "r1" || sentNow[0].Snippet != "\treturn 2" {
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
	// The inline annotations also have delete buttons. Target the second tray row.
	_, noteY := findLineCenterY("ui/app/panel.go:2-3")
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton && a.Name == "Delete note" && noteY >= a.Bounds.Y && noteY < a.Bounds.Y+a.Bounds.H {
			tt.ClickAt(a.Bounds.Center())
			tt.Frame()
			break
		}
	}
	if len(deletedIDs) != 1 || deletedIDs[0] != "n2" || len(data.Notes) != 2 {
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
	noNoteState := &changespanel.State{}
	noNoteState.SetExpanded("internal/core/engine.go", true)
	noNoteOpts := changespanel.Options{Width: 680}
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
	data := changespanel.Data{
		Scope:        changespanel.ScopeUncommitted,
		AllowStaging: true,
		Files: []changespanel.File{
			{Path: "pkg/shared.go", Revision: "rev-staged", Staged: true, Added: 4, Deleted: 1, OldText: "a\n", NewText: "b\n"},
			{Path: "pkg/shared.go", Revision: "rev-unstaged", Staged: false, Added: 2, Deleted: 0, OldText: "b\n", NewText: "c\n"},
		},
	}
	state := &changespanel.State{}
	opts := changespanel.Options{Width: 780}
	tt := newChangesTester(t, state, &data, &opts, 780, 640, theme.AppearanceDark, "en")

	var btns []ui.AccessInfo
	for _, n := range tt.AccessAll() {
		if n.Role == ui.RoleToggleButton && n.Name == "Mark as viewed: pkg/shared.go" {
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
	clickCenter(t, tt, ui.RoleToggleButton, "Mark as viewed: pkg/shared.go")
	if state.ReviewedCount(data.Files) != 2 || !tt.HasText("2/2") {
		t.Fatalf("marking unstaged entry viewed gave count=%d, want 2", state.ReviewedCount(data.Files))
	}
	clickCenter(t, tt, ui.RoleToggleButton, "Mark as not viewed: pkg/shared.go")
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
					data.Scope = changespanel.ScopeBranch
					data.HeadLabel = ""
					data.Notes = sampleNotes()
					data.Files = append(data.Files,
						changespanel.File{Path: "", Revision: "empty"},
						data.Files[0], // duplicate path in same group
					)
					state := &changespanel.State{
						SelectedPath: "internal/core/engine.go",
						NotesOpen:    true,
					}
					opts := changespanel.Options{Width: float32(width)}
					tt := newChangesTester(t, state, &data, &opts, width, 720, m.mode, locale)
					_ = tt.Image()

					// Empty scope renders cleanly without panic.
					empty := changespanel.Data{Scope: changespanel.ScopeTurn}
					emptyState := &changespanel.State{}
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
			t.Fatal("expected panic when Panel is called with nil state")
		}
	}()
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	_ = panelTester(t, func() {
		theme.AdoptAppearance(app)
		changespanel.Panel(nil, ui.NewSignal(&changespanel.Data{}), changespanel.Options{Width: 600})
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
	files := make([]changespanel.File, 0, 26)
	files = append(files, changespanel.File{
		Path:     "pkg/f00_large.go",
		Revision: "rev-00",
		Added:    1,
		Deleted:  1,
		OldText:  largeOld,
		NewText:  largeNew,
	})
	for i := 1; i < 26; i++ {
		files = append(files, changespanel.File{
			Path:     fmt.Sprintf("pkg/f%02d.go", i),
			Revision: fmt.Sprintf("rev-%02d", i),
			Added:    1,
			Deleted:  1,
			OldText:  fmt.Sprintf("package p\nconst v%02d = 1\n", i),
			NewText:  fmt.Sprintf("package p\nconst v%02d = 2\n", i),
		})
	}
	data := changespanel.Data{
		Scope: changespanel.ScopeUncommitted,
		Files: files,
		Notes: []changespanel.ReviewNote{
			{ID: "jump-250", Path: "pkg/f00_large.go", Line: 250, Body: "anchor note"},
		},
	}
	state := &changespanel.State{NotesOpen: true}
	state.ExpandAll(files)
	state.ShowFullFile = map[string]bool{"pkg/f00_large.go": true}
	opts := changespanel.Options{
		Width:          760,
		OnAttachToChat: func(changespanel.SelectionRef) {},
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
	data := changespanel.Data{
		Scope: changespanel.ScopeUncommitted,
		Files: []changespanel.File{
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
				Kind:     changespanel.FileAdded,
				Revision: "rev-1",
				Added:    1,
				OldText:  "",
				NewText:  "package added\n",
			},
		},
		Notes: []changespanel.ReviewNote{
			{ID: "n-file", Path: "pkg/a.go", Line: 0, Body: "FILE_LEVEL_NOTE"},
			{ID: "n-neg", Path: "pkg/a.go", Line: -5, Body: "NEGATIVE_LINE_NOTE"},
			{ID: "n-empty", Path: "pkg/added.go", Line: 1, OldSide: true, Body: "EMPTY_BUFFER_NOTE"},
			{ID: "n-eof", Path: "pkg/a.go", Line: 99, Body: "PAST_EOF_NOTE"},
		},
	}
	state := &changespanel.State{NotesOpen: false}
	state.ExpandAll(data.Files)
	var sent []changespanel.ReviewNote
	opts := changespanel.Options{
		Width:       760,
		OnSendNotes: func(notes []changespanel.ReviewNote) { sent = notes },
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

func TestChangesPanelViewedHostRefresh(t *testing.T) {
	data := changespanel.Data{Files: []changespanel.File{{Path: "app.go", Revision: "first", OldText: "a\n", NewText: "b\n"}}}
	state := &changespanel.State{}
	opts := changespanel.Options{Width: 780}
	tt := newChangesTester(t, state, &data, &opts, 780, 640, theme.AppearanceLight, "en")
	clickCenter(t, tt, ui.RoleToggleButton, "Mark as viewed: app.go")
	data.Files[0].Revision = "second"
	state.SetViewed("app.go", "second", true)
	tt.Frame()
	if !state.IsViewed("app.go", "second") || state.ReviewedCount(data.Files) != 1 || !tt.HasText("1/1") {
		t.Fatal("viewed counter did not follow the host revision")
	}
	for _, n := range tt.AccessAll() {
		if n.Role == ui.RoleToggleButton && n.Name == "Mark as not viewed: app.go" {
			return
		}
	}
	t.Fatal("row did not reflect the host revision")
}
