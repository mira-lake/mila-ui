package gallery

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/shortcut"
)

func TestKeybindingsCatalogAndLazyOwners(t *testing.T) {
	entry, ok := LookupCatalogCode("Keybindings-01")
	if !ok {
		t.Fatal("LookupCatalogCode(Keybindings-01) failed")
	}
	if entry.ID != keybindingsSettingsID || entry.Index != 605 || entry.NavigationGroup != "场景组合" || entry.NavigationModule != "表单与设置" {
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
	modSlug := browserModuleSlug(browserModuleKey("场景组合", "表单与设置"))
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
	d.Items[0].State.Start()
	tt.Frame()
	if !d.Items[0].State.Recording() {
		t.Fatal("expected nav.diffPanel to start recording")
	}

	// Filter by shortcut "Ctrl+Shift+F" -> excludes "nav.diffPanel" and keeps "nav.projectSearch".
	d.Query = "Ctrl+Shift+F"
	tt.Frame()
	if d.Items[0].State.Recording() {
		t.Fatal("excluding an actively recording row via search must cancel its capture on unmount")
	}
	if !tt.HasText("Project Search: Toggle") || !tt.HasText("1 of 28 bindings") {
		t.Fatal("expected search query Ctrl+Shift+F to match Project Search: Toggle")
	}
	for i := 1; i < len(d.Items); i++ {
		if d.Items[i].State.Recording() {
			t.Fatalf("recording state leaked onto item %s", d.Items[i].ID)
		}
	}

	// Filter with zero matches shows empty state and Clear search restores list.
	d.Query = "nonexistent-command-xyz"
	tt.Frame()
	if !tt.HasText("No matching keybindings") {
		t.Fatal("expected empty search state")
	}
	if err := tt.Click("Clear search"); err != nil {
		t.Fatalf("click Clear search failed: %v", err)
	}
	if d.Query != "" {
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
	d.Query = "Editor: Find"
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
	if !d.Items[edIdx].State.HasConflict() {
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

	jsonOut := formatKeybindingsJSON(d.Items)
	var gotEntries []keybindingJSONEntry
	if err := json.Unmarshal([]byte(jsonOut), &gotEntries); err != nil {
		t.Fatalf("unmarshal formatKeybindingsJSON failed: %v\n%s", err, jsonOut)
	}
	defaultFind := strings.ToLower(shortcut.NewChord(ui.Cmd, ui.KeyF).String())
	defaultPalette := strings.ToLower(shortcut.NewChord(ui.Cmd, ui.KeyK).String())
	wantEntries := []keybindingJSONEntry{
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
	d.Query = "Command Palette: Toggle"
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
	edgeItems := []keybindingItem{
		{
			ID: "editor.find", DefaultScope: "editorFocus", Scope: "terminalFocus",
			Default: shortcut.NewChord(ui.Ctrl, ui.KeyF), Chord: shortcut.Chord{},
		},
		{
			ID: "custom.empty", Custom: true, CustomTitle: "Empty Custom",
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
	rawJSON := formatKeybindingsJSON(edgeItems)
	if strings.Contains(rawJSON, `"key": "-"`) {
		t.Fatalf("unassigned custom item emitted invalid empty negative key:\n%s", rawJSON)
	}
	var gotEdge []keybindingJSONEntry
	if err := json.Unmarshal([]byte(rawJSON), &gotEdge); err != nil {
		t.Fatalf("unmarshal edge JSON failed: %v", err)
	}
	wantEdge := []keybindingJSONEntry{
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
	if !d.AddOpen {
		t.Fatal("expected Add keybinding dialog to open")
	}

	// Arm dialog's shortcut recorder and press Escape: must cancel capture WITHOUT closing dialog!
	recBtn, ok := tt.AccessByRole(ui.RoleButton, "Shortcut: Record shortcut")
	if !ok {
		t.Fatal("missing Shortcut recorder inside Add keybinding dialog")
	}
	tt.ClickAt(recBtn.Bounds.X+16, recBtn.Bounds.Y+12)
	if !d.AddRecorder.Recording() {
		t.Fatal("expected dialog recorder to start recording")
	}
	tt.Key(0, ui.KeyEscape)
	if d.AddRecorder.Recording() {
		t.Fatal("Escape should cancel active recording inside dialog")
	}
	if !d.AddOpen {
		t.Fatal("Escape during active recording must NOT dismiss surface.Dialog")
	}

	// Record conflicting Cmd+K inside Add dialog and press Escape: dismisses conflict without closing dialog!
	recBtn, _ = tt.AccessByRole(ui.RoleButton, "Shortcut: Record shortcut")
	tt.ClickAt(recBtn.Bounds.X+16, recBtn.Bounds.Y+12)
	tt.Key(ui.Cmd, ui.KeyK)
	if !d.AddRecorder.HasConflict() {
		t.Fatal("expected Cmd+K inside Add dialog to conflict with Command Palette: Toggle")
	}
	tt.Key(0, ui.KeyEscape)
	if d.AddRecorder.HasConflict() {
		t.Fatal("Escape should dismiss active conflict inside Add dialog")
	}
	if !d.AddOpen {
		t.Fatal("Escape dismissing conflict inside Add dialog must NOT dismiss surface.Dialog")
	}

	// Record Cmd+Alt+R and save custom binding.
	recBtn, _ = tt.AccessByRole(ui.RoleButton, "Shortcut: Record shortcut")
	tt.ClickAt(recBtn.Bounds.X+16, recBtn.Bounds.Y+12)
	tt.Key(ui.Cmd|ui.Alt, ui.KeyR)
	d.AddTitle = "Workflow: Run Current"
	tt.Frame()
	if !d.submitAddDialog("en") {
		t.Fatalf("submitAddDialog failed: %s", d.AddError)
	}
	if d.AddOpen || len(d.Items) != 29 {
		t.Fatalf("expected custom binding added (29 total) and dialog closed, open=%v len=%d", d.AddOpen, len(d.Items))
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
}
