package gallery

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/keybindings"
	"github.com/mira-lake/mila-ui/ui/shortcut"
)

func TestKeybindingsCatalogAndLazyOwners(t *testing.T) {
	entry, ok := LookupCatalogCode("Keybindings-01")
	if !ok {
		t.Fatal("LookupCatalogCode(Keybindings-01) failed")
	}
	if entry.ID != keybindingsSettingsID || entry.Index != 605 || entry.NavigationGroup != "布局、浮层与设置" || entry.NavigationModule != "快捷键设置" {
		t.Fatalf("unexpected Keybindings-01 metadata: %+v", entry)
	}

	s := New()
	defer s.Close()
	if s.Keybindings.Form != nil || s.Keybindings.Module != nil || s.Keybindings.Preview != nil {
		t.Fatal("expected Keybindings owners to remain nil until visited")
	}

	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Keybindings-01")
	tt := ui.NewTester(s.View, 1440, 1000)
	tt.SetLocale("en")
	tt.Frame()

	if !tt.HasText("Keybindings-01") || !tt.HasText("Keybindings Settings") || !tt.HasText("28 bindings") {
		t.Fatal("Keybindings-01 detail view missing expected header or count")
	}
	if s.Keybindings.Form == nil || s.Keybindings.Module != nil || s.Keybindings.Preview != nil {
		t.Fatal("detail view constructed unrelated module or preview owners")
	}

	// Navigate to module view and verify separate owner.
	modSlug := browserModuleSlug(browserModuleKey("布局、浮层与设置", "快捷键设置"))
	s.RestoreBrowserLocation("#components/module/" + modSlug)
	tt.Frame()
	if s.Keybindings.Module == nil || s.Keybindings.Module == s.Keybindings.Form {
		t.Fatal("module owner was not allocated separately from detail owner")
	}

	// Zero-value State preview card safety.
	var zero State
	previewTester := ui.NewTester(func(c *ui.Context) {
		zero.browserPreview(c, entry)
	}, 640, 480)
	previewTester.Frame()
	if zero.Keybindings.Preview == nil || len(zero.Keybindings.Preview.Items) != 28 {
		t.Fatal("preview owner failed to initialize default 28 items")
	}
}

func clickKeybindingsControl(t *testing.T, tt *ui.Tester, role ui.Role, label string) {
	t.Helper()
	node, ok := tt.AccessByRole(role, label)
	if !ok || node.Bounds.W <= 0 || node.Bounds.H <= 0 {
		t.Fatalf("missing visible control %q (%v)", label, role)
	}
	tt.ClickAt(node.Bounds.X+node.Bounds.W/2, node.Bounds.Y+node.Bounds.H/2)
}

func TestKeybindingsResetKeepsMountedRecorder(t *testing.T) {
	d := newKeybindingsDemo()
	defer d.Panel.Close()
	d.Panel.Query = "Diff Panel: Toggle"
	d.Items[0].Chord = shortcut.NewChord(ui.Cmd, ui.KeyU)
	tt := ui.NewTester(func(c *ui.Context) { renderKeybindingsSettings(c, d, 960) }, 960, 800)
	tt.SetLocale("en")
	tt.Frame()
	clickKeybindingsControl(t, tt, ui.RoleButton, "Reset modified")
	if d.modifiedCount() != 0 {
		t.Fatal("reset did not restore the default bindings")
	}
	if search, ok := tt.AccessByRole(ui.RoleTextField, "Search keybindings"); !ok || !search.Focused {
		t.Fatal("focus did not return to search when the reset action disappeared")
	}
	d.Panel.Query = "not a command"
	tt.Frame()
	d.Panel.Query = "Diff Panel: Toggle"
	tt.Frame()
	label := "Diff Panel: Toggle: " + shortcut.NewChord(ui.Cmd, ui.KeyD).Spoken(shortcut.PlatformAuto)
	clickKeybindingsControl(t, tt, ui.RoleButton, label)
	tt.Key(ui.Cmd, ui.KeyU)
	if !d.Items[0].Chord.Equal(shortcut.NewChord(ui.Cmd, ui.KeyU)) {
		t.Fatal("the same mounted recorder could not record after reset")
	}
	clickKeybindingsControl(t, tt, ui.RoleButton, "Open keybindings JSON")
	tt.Key(ui.Shift, ui.KeyTab) // Copy JSON
	tt.Key(ui.Shift, ui.KeyTab) // Reset modified
	tt.Key(0, ui.KeyEnter)
	if !d.Panel.JSONOpen || d.modifiedCount() != 0 || !tt.HasText("All keybindings currently match their defaults.") {
		t.Fatal("keyboard reset in JSON did not restore the defaults and update the open dialog")
	}
	tt.Key(0, ui.KeyEnter)
	if d.Panel.JSONOpen {
		t.Fatal("focus did not move to Close when the JSON reset action disappeared")
	}
}

func TestKeybindingsAddScopeCannotReplaceWithoutConfirmation(t *testing.T) {
	d := newKeybindingsDemo()
	defer d.Panel.Close()
	tt := ui.NewTester(func(c *ui.Context) { renderKeybindingsSettings(c, d, 960) }, 960, 800)
	tt.SetLocale("en")
	tt.Frame()
	clickKeybindingsControl(t, tt, ui.RoleButton, "Add keybinding")
	d.Panel.AddTitle = "Workflow: Run Current"
	d.Panel.AddScope = "terminalFocus"
	tt.Frame()
	clickKeybindingsControl(t, tt, ui.RoleButton, "Shortcut: Record shortcut")
	tt.Key(ui.Cmd, ui.KeyD)
	if d.Panel.AddChord.IsZero() || d.Panel.AddRecorder.HasConflict() {
		t.Fatal("a Terminal-only chord should coexist with a non-Terminal chord")
	}
	clickKeybindingsControl(t, tt, ui.RolePopUpButton, "When")
	clickKeybindingsControl(t, tt, ui.RoleOption, "Always")
	if d.Panel.AddScope != "terminalFocus" || d.Panel.AddError == "" || !tt.HasText(d.Panel.AddError) {
		t.Error("the overlapping When choice should be rejected with visible feedback")
	}
	// Submit using the command field so the identically named page button is irrelevant.
	clickKeybindingsControl(t, tt, ui.RoleTextField, "Command")
	tt.Key(0, ui.KeyEnter)
	if !d.Items[0].Chord.Equal(d.Items[0].Default) {
		t.Fatal("changing the draft scope silently unbound an existing shortcut")
	}
	if d.Panel.AddOpen || len(d.Items) != 29 || d.Items[28].Scope != "terminalFocus" {
		t.Fatal("the dialog failed to save the retained, disjoint scope")
	}
}

func TestKeybindingsAddConfirmationFollowsHostPolicy(t *testing.T) {
	for _, replace := range []bool{false, true} {
		name := "keep existing"
		if replace {
			name = "replace overlaps"
		}
		t.Run(name, func(t *testing.T) {
			d := newKeybindingsDemo()
			defer d.Panel.Close()
			d.ReplaceOnConflict = replace
			tt := ui.NewTester(func(c *ui.Context) { renderKeybindingsSettings(c, d, 960) }, 960, 800)
			tt.SetLocale("en")
			tt.Frame()
			clickKeybindingsControl(t, tt, ui.RoleButton, "Add keybinding")
			d.Panel.AddTitle = "Workflow: Find"
			tt.Frame()
			record := func() {
				clickKeybindingsControl(t, tt, ui.RoleButton, "Shortcut: Record shortcut")
				tt.Key(ui.Cmd, ui.KeyF)
			}
			record()
			clickKeybindingsControl(t, tt, ui.RoleTextField, "Command")
			tt.Key(0, ui.KeyEnter)
			const pendingError = "Resolve the active shortcut conflict (Use anyway or Keep current) before saving."
			if !d.Panel.AddOpen || !d.Panel.AddRecorder.HasConflict() || !tt.HasText(pendingError) || d.modifiedCount() != 0 {
				t.Fatal("submitting a pending conflict changed the host or closed the dialog")
			}
			clickKeybindingsControl(t, tt, ui.RoleButton, "Keep current")
			if !d.Panel.AddChord.IsZero() || d.Panel.AddRecorder.HasConflict() || tt.HasText(pendingError) || d.modifiedCount() != 0 {
				t.Fatal("rejecting the candidate changed the draft or host bindings")
			}
			record()
			clickKeybindingsControl(t, tt, ui.RoleButton, "Use anyway")
			if d.modifiedCount() != 0 || d.Panel.AddError != "" {
				t.Fatal("draft confirmation should clear the error and leave host bindings untouched until save")
			}
			clickKeybindingsControl(t, tt, ui.RoleTextField, "Command")
			tt.Key(0, ui.KeyEnter)
			chord := shortcut.NewChord(ui.Cmd, ui.KeyF)
			if d.Panel.AddOpen || len(d.Items) != 29 || !d.Items[28].Chord.Equal(chord) {
				t.Fatal("save did not adopt the confirmed custom binding")
			}
			for _, item := range d.Items[:28] {
				want := item.Default
				if replace && want.Equal(chord) {
					want = shortcut.Chord{}
				}
				if !item.Chord.Equal(want) {
					t.Errorf("%s = %v, want %v", item.ID, item.Chord, want)
				}
			}
			d.resetAll()
			if len(d.Items) != 28 || d.modifiedCount() != 0 {
				t.Fatal("reset should remove the custom item and restore changed defaults")
			}
		})
	}
}

func TestKeybindingsScopeEditRejectsNewOverlapAndCancelsStaleCandidate(t *testing.T) {
	d := newKeybindingsDemo()
	defer d.Panel.Close()
	d.Panel.Query = "Editor: Find"
	d.ReplaceOnConflict = false
	tt := ui.NewTester(func(c *ui.Context) { renderKeybindingsSettings(c, d, 960) }, 960, 800)
	tt.SetLocale("en")
	tt.Frame()
	const editorWhen = "Editor: Find When"
	clickKeybindingsControl(t, tt, ui.RolePopUpButton, editorWhen)
	clickKeybindingsControl(t, tt, ui.RoleOption, "terminalFocus")
	editor := keybindingByID(t, d, "editor.find")
	if editor.Scope != "editorFocus" || d.LastChange == "" {
		t.Fatal("a scope edit introduced overlapping default Find bindings")
	}
	record := func() {
		clickKeybindingsControl(t, tt, ui.RoleButton, "Editor: Find: "+editor.Chord.Spoken(shortcut.PlatformAuto))
		tt.Key(ui.Cmd, ui.KeyK)
		if !d.Panel.Recorder(editor.ID).HasConflict() {
			t.Fatal("expected a conflict with the Command Palette, which is outside the filter")
		}
	}
	record()
	clickKeybindingsControl(t, tt, ui.RolePopUpButton, editorWhen)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if editor.Scope != "diffFocus" || d.Panel.Recorder(editor.ID).HasConflict() || !editor.Chord.Equal(editor.Default) {
		t.Fatalf("When edit gave scope %q, pending conflict %v and chord %v, want diffFocus, no conflict and %v", editor.Scope, d.Panel.Recorder(editor.ID).HasConflict(), editor.Chord, editor.Default)
	}
	d.Panel.Query = "diffFocus"
	tt.Frame()
	if !tt.HasText("Editor: Find") || !tt.HasText("3 of 28 bindings") {
		t.Fatal("When filtering did not reflect the adopted scope")
	}
	d.Panel.Query = "Editor: Find"
	tt.Frame()
	record()
	clickKeybindingsControl(t, tt, ui.RoleButton, "Use anyway")
	chord := shortcut.NewChord(ui.Cmd, ui.KeyK)
	if !editor.Chord.Equal(chord) || !keybindingByID(t, d, "chat.palette").Chord.Equal(chord) {
		t.Fatal("confirmation with replacement disabled should retain both bindings")
	}
}

func keybindingByID(t *testing.T, d *keybindingsDemo, id string) *keybindingItem {
	t.Helper()
	for _, item := range d.Items {
		if item.ID == id {
			return item
		}
	}
	t.Fatalf("missing keybinding %s", id)
	return nil
}

func TestKeybindingsEmptySearchClearReturnsFocusAndSettles(t *testing.T) {
	d := newKeybindingsDemo()
	defer d.Panel.Close()
	d.Panel.Query = "no such keybinding"
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		renderKeybindingsSettings(c, d, 960)
	}, 960, 800)
	tt.SetLocale("en")
	tt.Frame()
	clickKeybindingsControl(t, tt, ui.RoleButton, "Open keybindings JSON")
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if d.Panel.Query != "" {
		t.Fatal("keyboard activation did not clear the empty search")
	}
	if search, ok := tt.AccessByRole(ui.RoleTextField, "Search keybindings"); !ok || !search.Focused {
		t.Fatal("clearing the empty state did not return keyboard focus to search")
	}
	// Focused text fields have a caret timer. Blur before measuring quiet time.
	clickKeybindingsControl(t, tt, ui.RoleButton, "Add keybinding")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	settled := builds
	tt.Advance(time.Second)
	if builds != settled || tt.FramePending() {
		t.Fatal("idle keybindings page kept scheduling builds")
	}
}

func TestKeybindingsBooleanWhenScopesOverlap(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"Always", "terminalFocus", true},
		{"editorFocus", "terminalFocus", false},
		{"terminalFocus", "!terminalFocus", false},
		{"editorFocus", "!terminalFocus", true},
		{"rightPanelOpen && !terminalFocus", "terminalFocus", false},
		{"rightPanelOpen && !terminalFocus", "editorFocus", true},
		{"!terminalFocus && !previewFocus", "previewFocus", false},
		{"!terminalFocus && !previewFocus", "chatFocus", true},
		{"diffFocus", "editorFocus", false},
		{"Always && editorFocus", "terminalFocus", false},
		{"Always && editorFocus", "editorFocus", true},
		// Unknown host context identifiers conservatively overlap so conflicts are never missed.
		{"customFocus", "Always && customFocus", true},
		{"customFocusA", "customFocusB", true},
	}
	for _, tc := range cases {
		if got := keybindingsScopesOverlap(tc.a, tc.b); got != tc.want {
			t.Errorf("keybindingsScopesOverlap(%q, %q) = %v, want %v", tc.a, tc.b, got, tc.want)
		}
	}

	for _, bad := range []string{"&&", "!", "! ", "editorFocus &&", "&& editorFocus", "editorFocus && && terminalFocus"} {
		if _, known := evalWhenClause(bad, focusContextState{}); known {
			t.Errorf("malformed When clause %q was unexpectedly accepted as valid", bad)
		}
	}
}

func TestKeybindingsSearchFilteringAndUnmountCancel(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Keybindings-01")
	tt := ui.NewTester(s.View, 1440, 1000)
	tt.SetLocale("en")
	tt.Frame()

	d := s.Keybindings.Form
	// Arm recording on the first item ("nav.diffPanel", Ctrl+D).
	d.Panel.Recorder(d.Items[0].ID).Start()
	tt.Frame()
	if !d.Panel.Recorder(d.Items[0].ID).Recording() {
		t.Fatal("expected nav.diffPanel to start recording")
	}

	// Filter by shortcut "Ctrl+Shift+F" -> excludes "nav.diffPanel" and keeps "nav.projectSearch".
	d.Panel.Query = "Ctrl+Shift+F"
	tt.Frame()
	if d.Panel.Recorder(d.Items[0].ID).Recording() {
		t.Fatal("excluding an actively recording row via search must cancel its capture on unmount")
	}
	if !tt.HasText("Project Search: Toggle") || !tt.HasText("1 of 28 bindings") {
		t.Fatal("expected search query Ctrl+Shift+F to match Project Search: Toggle")
	}
	for i := 1; i < len(d.Items); i++ {
		if d.Panel.Recorder(d.Items[i].ID).Recording() {
			t.Fatalf("recording state leaked onto item %s", d.Items[i].ID)
		}
	}

	// Filter with zero matches shows empty state and Clear search restores list.
	d.Panel.Query = "nonexistent-command-xyz"
	tt.Frame()
	if !tt.HasText("No matching keybindings") {
		t.Fatal("expected empty search state")
	}
	if err := tt.Click("Clear search"); err != nil {
		t.Fatalf("click Clear search failed: %v", err)
	}
	if d.Panel.Query != "" {
		t.Fatal("Clear search did not reset query")
	}
}

func TestKeybindingsConflictReplacementAndJSONOverrides(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Keybindings-01")
	tt := ui.NewTester(s.View, 1440, 1000)
	tt.SetLocale("en")
	tt.Frame()

	d := s.Keybindings.Form
	d.Panel.Query = "Editor: Find"
	tt.Frame()

	var edIdx, paletteIdx int = -1, -1
	for i := range d.Items {
		if d.Items[i].ID == "editor.find" {
			edIdx = i
		}
		if d.Items[i].ID == "chat.palette" {
			paletteIdx = i
		}
	}
	if edIdx < 0 || paletteIdx < 0 {
		t.Fatal("missing editor.find or chat.palette in default items")
	}

	// Record Cmd+K (conflicts with Always-scoped Command Palette: Toggle).
	expectedSpoken := shortcut.NewChord(ui.Cmd, ui.KeyF).Spoken(shortcut.PlatformAuto)
	trig, ok := tt.AccessByRole(ui.RoleButton, "Editor: Find: "+expectedSpoken)
	if !ok {
		t.Fatal("missing Editor: Find recorder trigger")
	}
	tt.ClickAt(trig.Bounds.X+8, trig.Bounds.Y+8)
	tt.Key(ui.Cmd, ui.KeyK)
	if !d.Panel.Recorder(d.Items[edIdx].ID).HasConflict() {
		t.Fatal("expected conflict against Command Palette: Toggle (Always)")
	}
	if err := tt.Click("Use anyway"); err != nil {
		t.Fatalf("click Use anyway failed: %v", err)
	}
	if !d.Items[edIdx].Chord.Equal(shortcut.NewChord(ui.Cmd, ui.KeyK)) {
		t.Fatalf("expected editor.find to adopt Cmd+K, got %v", d.Items[edIdx].Chord)
	}
	if !d.Items[paletteIdx].Chord.IsZero() {
		t.Fatalf("expected ReplaceOnConflict to unbind chat.palette, got %v", d.Items[paletteIdx].Chord)
	}

	jsonOut := keybindings.FormatOverridesJSON(d.panelData("en").Items)
	var gotEntries []keybindings.JSONEntry
	if err := json.Unmarshal([]byte(jsonOut), &gotEntries); err != nil {
		t.Fatalf("unmarshal FormatOverridesJSON failed: %v\n%s", err, jsonOut)
	}
	defaultFind := strings.ToLower(shortcut.NewChord(ui.Cmd, ui.KeyF).String())
	defaultPalette := strings.ToLower(shortcut.NewChord(ui.Cmd, ui.KeyK).String())
	wantEntries := []keybindings.JSONEntry{
		{Command: "chat.palette", Key: "-" + defaultPalette},
		{Command: "editor.find", Key: "-" + defaultFind, When: "editorFocus"},
		{Command: "editor.find", Key: defaultPalette, When: "editorFocus"},
	}
	if !slices.Equal(gotEntries, wantEntries) {
		t.Fatalf("unexpected JSON override entries:\ngot:  %+v\nwant: %+v", gotEntries, wantEntries)
	}

	d.resetAll()
	if d.modifiedCount() != 0 {
		t.Fatalf("expected resetAll to restore 0 modified items, got %d", d.modifiedCount())
	}
}

func TestKeybindingsMultiConflictReplacementJSONEdgeCasesAndSnippet(t *testing.T) {
	// 1. Multi-conflict replacement: Command Palette (Always) recording Cmd+F must unbind ALL
	// overlapping Cmd+F rows (chatFocus, editorFocus, terminalFocus), not just the first match.
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Keybindings-01")
	tt := ui.NewTester(s.View, 1440, 1000)
	tt.SetLocale("en")
	tt.Frame()

	d := s.Keybindings.Form
	d.Panel.Query = "Command Palette: Toggle"
	tt.Frame()

	expectedPalette := shortcut.NewChord(ui.Cmd, ui.KeyK).Spoken(shortcut.PlatformAuto)
	trig, ok := tt.AccessByRole(ui.RoleButton, "Command Palette: Toggle: "+expectedPalette)
	if !ok {
		t.Fatal("missing Command Palette recorder trigger")
	}
	tt.ClickAt(trig.Bounds.X+8, trig.Bounds.Y+8)
	tt.Key(ui.Cmd, ui.KeyF)
	if err := tt.Click("Use anyway"); err != nil {
		t.Fatalf("click Use anyway failed: %v", err)
	}
	for _, id := range []string{"chat.find", "editor.find", "terminal.find"} {
		for i := range d.Items {
			if d.Items[i].ID == id && !d.Items[i].Chord.IsZero() {
				t.Fatalf("expected ReplaceOnConflict to unbind overlapping %s, still has %v", id, d.Items[i].Chord)
			}
		}
	}

	// 2. JSON edge cases: cleared built-in with modified Scope uses DefaultScope for unbind;
	// unassigned custom item never emits invalid `"key": "-"`; swapped built-ins unbind both defaults.
	edgeItems := []keybindings.Item{
		{
			ID: "editor.find", DefaultScope: "editorFocus", Scope: "terminalFocus",
			Default: shortcut.NewChord(ui.Ctrl, ui.KeyF), Chord: shortcut.Chord{},
		},
		{
			ID: "custom.empty", Custom: true, Title: "Empty Custom",
			DefaultScope: "Always", Scope: "Always", Chord: shortcut.Chord{},
		},
		{
			ID: "nav.filePicker", DefaultScope: "Always", Scope: "Always",
			Default: shortcut.NewChord(ui.Ctrl, ui.KeyP), Chord: shortcut.NewChord(ui.Ctrl, ui.KeyK),
		},
		{
			ID: "chat.palette", DefaultScope: "Always", Scope: "Always",
			Default: shortcut.NewChord(ui.Ctrl, ui.KeyK), Chord: shortcut.NewChord(ui.Ctrl, ui.KeyP),
		},
	}
	rawJSON := keybindings.FormatOverridesJSON(edgeItems)
	if strings.Contains(rawJSON, `"key": "-"`) {
		t.Fatalf("unassigned custom item emitted invalid empty negative key:\n%s", rawJSON)
	}
	var gotEdge []keybindings.JSONEntry
	if err := json.Unmarshal([]byte(rawJSON), &gotEdge); err != nil {
		t.Fatalf("unmarshal edge JSON failed: %v", err)
	}
	wantEdge := []keybindings.JSONEntry{
		{Command: "editor.find", Key: "-ctrl+f", When: "editorFocus"},
		{Command: "nav.filePicker", Key: "-ctrl+p"},
		{Command: "nav.filePicker", Key: "ctrl+k"},
		{Command: "chat.palette", Key: "-ctrl+k"},
		{Command: "chat.palette", Key: "ctrl+p"},
	}
	if !slices.Equal(gotEdge, wantEdge) {
		t.Fatalf("unexpected edge JSON entries:\ngot:  %+v\nwant: %+v", gotEdge, wantEdge)
	}

	// 3. ShortcutRecorder-02 generated snippet indexes slice elements (`row := &rows[i]`) rather than range copies.
	sd := newShortcutDemo()
	snippet := shortcutCode(2, &sd, "en")
	if !strings.Contains(snippet, "row := &rows[i]") || strings.Contains(snippet, "for _, row := range rows") {
		t.Fatalf("expected ShortcutRecorder-02 code snippet to index &rows[i], got:\n%s", snippet)
	}
}

func TestKeybindingsAddDialogEscapeIsolationAndNarrowLayout(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Keybindings-01")
	tt := ui.NewTester(s.View, 1440, 1000)
	tt.SetLocale("en")
	tt.Frame()

	d := s.Keybindings.Form
	if err := tt.Click("Add keybinding"); err != nil {
		t.Fatalf("click Add keybinding failed: %v", err)
	}
	if !d.Panel.AddOpen {
		t.Fatal("expected Add keybinding dialog to open")
	}

	// Arm dialog's shortcut recorder and press Escape: must cancel capture WITHOUT closing dialog!
	recBtn, ok := tt.AccessByRole(ui.RoleButton, "Shortcut: Record shortcut")
	if !ok {
		t.Fatal("missing Shortcut recorder inside Add keybinding dialog")
	}
	tt.ClickAt(recBtn.Bounds.X+16, recBtn.Bounds.Y+12)
	if !d.Panel.AddRecorder.Recording() {
		t.Fatal("expected dialog recorder to start recording")
	}
	tt.Key(0, ui.KeyEscape)
	if d.Panel.AddRecorder.Recording() {
		t.Fatal("Escape should cancel active recording inside dialog")
	}
	if !d.Panel.AddOpen {
		t.Fatal("Escape during active recording must NOT dismiss surface.Dialog")
	}

	// Record conflicting Cmd+K inside Add dialog and press Escape: dismisses conflict without closing dialog!
	recBtn, _ = tt.AccessByRole(ui.RoleButton, "Shortcut: Record shortcut")
	tt.ClickAt(recBtn.Bounds.X+16, recBtn.Bounds.Y+12)
	tt.Key(ui.Cmd, ui.KeyK)
	if !d.Panel.AddRecorder.HasConflict() {
		t.Fatal("expected Cmd+K inside Add dialog to conflict with Command Palette: Toggle")
	}
	tt.Key(0, ui.KeyEscape)
	if d.Panel.AddRecorder.HasConflict() {
		t.Fatal("Escape should dismiss active conflict inside Add dialog")
	}
	if !d.Panel.AddOpen {
		t.Fatal("Escape dismissing conflict inside Add dialog must NOT dismiss surface.Dialog")
	}

	// Record Cmd+Alt+R and save custom binding via Enter in command field.
	recBtn, _ = tt.AccessByRole(ui.RoleButton, "Shortcut: Record shortcut")
	tt.ClickAt(recBtn.Bounds.X+16, recBtn.Bounds.Y+12)
	tt.Key(ui.Cmd|ui.Alt, ui.KeyR)
	d.Panel.AddTitle = "Workflow: Run Current"
	tt.Frame()
	clickKeybindingsControl(t, tt, ui.RoleTextField, "Command")
	tt.Key(0, ui.KeyEnter)
	if d.Panel.AddOpen || len(d.Items) != 29 {
		t.Fatalf("expected custom binding added (29 total) and dialog closed, open=%v len=%d", d.Panel.AddOpen, len(d.Items))
	}

	// Verify narrow 390x844 mobile viewport renders compact two-row rows with accessible touch clear actions.
	narrowState := New()
	defer narrowState.Close()
	narrowState.ComponentsOnly = true
	narrowState.RestoreBrowserLocation("#components/Keybindings-01")
	narrowTester := ui.NewTester(narrowState.View, 390, 844)
	narrowTester.SetLocale("en")
	narrowTester.Frame()
	if !narrowTester.HasText("Keybindings-01") {
		t.Fatal("narrow 390x844 Keybindings-01 view failed to render")
	}
	if _, hasClear := narrowTester.AccessByRole(ui.RoleButton, "Clear shortcut"); !hasClear {
		t.Fatal("expected narrow 390x844 rows to keep Clear shortcut touch button accessible without hover")
	}
	clickKeybindingsControl(t, narrowTester, ui.RoleButton, "Clear shortcut")
	if !narrowState.Keybindings.Form.Items[0].Chord.IsZero() {
		t.Fatal("the narrow row clear action did not clear the first binding")
	}
}

func TestKeybindingsDesktopSingleRowInlineWhenSelector(t *testing.T) {
	d := newKeybindingsDemo()
	defer d.Panel.Close()
	d.Panel.Query = "Editor: Find"
	tt := ui.NewTester(func(c *ui.Context) { renderKeybindingsSettings(c, d, 960) }, 1040, 800)
	tt.SetLocale("en")
	tt.Frame()

	titleNode, ok := tt.AccessByRole(ui.RoleText, "Editor: Find")
	if !ok {
		t.Fatal("missing Editor: Find title node")
	}
	whenNode, ok := tt.AccessByRole(ui.RolePopUpButton, "Editor: Find When")
	if !ok {
		t.Fatal("missing Editor: Find When selector")
	}
	titleMidY := titleNode.Bounds.Y + titleNode.Bounds.H/2
	whenMidY := whenNode.Bounds.Y + whenNode.Bounds.H/2
	if dy := titleMidY - whenMidY; dy < -6 || dy > 6 {
		t.Fatalf("desktop When selector should sit inline on the same row as the title: title=%+v when=%+v", titleNode.Bounds, whenNode.Bounds)
	}
	if whenNode.Bounds.X < titleNode.Bounds.X+176 || whenNode.Bounds.X > titleNode.Bounds.X+220 {
		t.Fatalf("desktop When selector should align to the fixed title column baseline, got title=%+v when=%+v", titleNode.Bounds, whenNode.Bounds)
	}
	if _, hasPrefix := tt.AccessByRole(ui.RoleText, "When"); hasPrefix {
		t.Fatal("desktop keybinding row should not render redundant inline When prefix text")
	}

	// Long custom title + Custom badge + long real scope + conflict banner stay within desktop width.
	customItem := &keybindingItem{
		ID:           "custom.long_workflow_command",
		Group:        "navigation",
		CustomTitle:  "Workspace Automation: Toggle Secondary Split Terminal Panel",
		DefaultScope: "rightPanelOpen && !terminalFocus",
		Scope:        "rightPanelOpen && !terminalFocus",
		Chord:        shortcut.NewChord(ui.Cmd, ui.KeyU),
		Custom:       true,
	}
	d.Items = append(d.Items, customItem)
	d.Panel.Query = "Workspace Automation"
	tt.Frame()
	longWhen, ok := tt.AccessByRole(ui.RolePopUpButton, customItem.CustomTitle+" When")
	if !ok || longWhen.Bounds.X < 0 || longWhen.Bounds.X+longWhen.Bounds.W > 1040 {
		t.Fatalf("long custom row When selector escaped bounds: ok=%v bounds=%+v", ok, longWhen.Bounds)
	}
	if !tt.HasText("Custom") {
		t.Fatal("long custom row missing Custom badge")
	}
	// Trigger a conflict banner on the long custom row and verify it renders cleanly without breaking layout.
	recLabel := customItem.CustomTitle + ": " + customItem.Chord.Spoken(shortcut.PlatformAuto)
	clickKeybindingsControl(t, tt, ui.RoleButton, recLabel)
	tt.Key(ui.Cmd, ui.KeyK)
	if !d.Panel.Recorder(customItem.ID).HasConflict() || !tt.HasText("Use anyway") {
		t.Fatal("long custom row failed to display conflict banner")
	}

	// Narrow 390px viewport keeps the inline When selector inside bounds and clickable.
	narrow := newKeybindingsDemo()
	defer narrow.Panel.Close()
	narrow.Panel.Query = "Editor: Find"
	nt := ui.NewTester(func(c *ui.Context) { renderKeybindingsSettings(c, narrow, 360) }, 390, 844)
	nt.SetLocale("en")
	nt.Frame()
	nWhen, ok := nt.AccessByRole(ui.RolePopUpButton, "Editor: Find When")
	if !ok || nWhen.Bounds.X < 0 || nWhen.Bounds.X+nWhen.Bounds.W > 390 {
		t.Fatalf("narrow 390px When selector out of bounds: ok=%v bounds=%+v", ok, nWhen.Bounds)
	}
	nt.ClickAt(nWhen.Bounds.X+nWhen.Bounds.W/2, nWhen.Bounds.Y+nWhen.Bounds.H/2)
	if _, ok := nt.AccessByRole(ui.RoleOption, "diffFocus"); !ok {
		t.Fatal("clicking narrow 390px When selector did not open scope options")
	}
}
