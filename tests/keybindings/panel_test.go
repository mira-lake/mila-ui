package keybindings_test

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/keybindings"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type testHost struct {
	state             keybindings.State
	groups            []keybindings.Group
	scopes            []keybindings.ScopeOption
	items             []keybindings.Item
	replaceOnConflict bool
	narrowWidth       float32
	platform          shortcut.Platform
	addErr            error
	lastConflictItem  string
	lastConflictHit   keybindings.Item
	lastAddReq        keybindings.AddRequest
	addCalls          int
	resetAllCalls     int
	nextCustom        int
}

func newTestHost() *testHost {
	return &testHost{
		replaceOnConflict: true,
		nextCustom:        1,
		groups: []keybindings.Group{
			{ID: "nav", Title: "Navigation", SearchTerms: []string{"导航"}},
			{ID: "editor", Title: "Editor", SearchTerms: []string{"编辑器"}},
			{ID: "terminal", Title: "Terminal", SearchTerms: []string{"终端"}},
		},
		scopes: []keybindings.ScopeOption{
			{ID: "Always", Label: "Always", Description: "Active everywhere"},
			{ID: "!terminalFocus", Label: "!terminalFocus", Description: "Outside terminal"},
			{ID: "editorFocus", Label: "editorFocus", Description: "Inside editor"},
			{ID: "terminalFocus", Label: "terminalFocus", Description: "Inside terminal"},
			{ID: "diffFocus", Label: "diffFocus", Description: "Inside diff viewer"},
		},
		items: []keybindings.Item{
			{
				ID: "nav.palette", Group: "nav", Title: "Command Palette",
				DefaultScope: "Always", Scope: "Always",
				Default: shortcut.NewChord(ui.Cmd, ui.KeyK), Chord: shortcut.NewChord(ui.Cmd, ui.KeyK),
				SearchTerms: []string{"命令面板"},
			},
			{
				ID: "nav.diff", Group: "nav", Title: "Toggle Diff",
				DefaultScope: "!terminalFocus", Scope: "!terminalFocus",
				Default: shortcut.NewChord(ui.Cmd, ui.KeyD), Chord: shortcut.NewChord(ui.Cmd, ui.KeyD),
			},
			{
				ID: "editor.find", Group: "editor", Title: "Editor: Find",
				DefaultScope: "editorFocus", Scope: "editorFocus",
				Default: shortcut.NewChord(ui.Cmd, ui.KeyF), Chord: shortcut.NewChord(ui.Cmd, ui.KeyF),
			},
			{
				ID: "terminal.find", Group: "terminal", Title: "Terminal: Find",
				DefaultScope: "terminalFocus", Scope: "terminalFocus",
				Default: shortcut.NewChord(ui.Cmd, ui.KeyF), Chord: shortcut.NewChord(ui.Cmd, ui.KeyF),
			},
		},
	}
}

func testScopesOverlap(a, b string) bool {
	if a == "Always" || b == "Always" || a == "" || b == "" {
		return true
	}
	if a == b {
		return true
	}
	if (a == "!terminalFocus" && b == "terminalFocus") || (b == "!terminalFocus" && a == "terminalFocus") {
		return false
	}
	if a == "!terminalFocus" || b == "!terminalFocus" {
		return true
	}
	return false
}

func (h *testHost) data() keybindings.Data {
	return keybindings.Data{
		Groups: h.groups,
		Scopes: h.scopes,
		Items:  h.items,
	}
}

func (h *testHost) options() keybindings.Options {
	return keybindings.Options{
		Platform:          h.platform,
		NarrowWidth:       h.narrowWidth,
		ReplaceOnConflict: h.replaceOnConflict,
		ScopesOverlap:     testScopesOverlap,
		OnChordChange: func(id string, detail shortcut.ChangeDetail) {
			idx := h.indexOf(id)
			if idx < 0 {
				return
			}
			if h.replaceOnConflict && (detail.Reason == shortcut.ChangeUseAnyway || detail.Reason == shortcut.ChangeReset) {
				for i := range h.items {
					if i != idx && !detail.Current.IsZero() && h.items[i].Chord.Equal(detail.Current) && testScopesOverlap(h.items[idx].Scope, h.items[i].Scope) {
						h.items[i].Chord = shortcut.Chord{}
						if rec := h.state.Recorder(h.items[i].ID); rec != nil {
							rec.Cancel()
							rec.DismissNotice()
						}
					}
				}
			}
			h.items[idx].Chord = detail.Current
		},
		OnScopeChange: func(id, scope string) {
			if idx := h.indexOf(id); idx >= 0 {
				h.items[idx].Scope = scope
			}
		},
		OnConflict: func(itemID string, conflict keybindings.Item) {
			h.lastConflictItem = itemID
			h.lastConflictHit = conflict
		},
		OnAdd: func(req keybindings.AddRequest) error {
			h.addCalls++
			h.lastAddReq = req
			if h.addErr != nil {
				return h.addErr
			}
			if h.replaceOnConflict && !req.Chord.IsZero() {
				for i := range h.items {
					if h.items[i].Chord.Equal(req.Chord) && testScopesOverlap(req.Scope, h.items[i].Scope) {
						h.items[i].Chord = shortcut.Chord{}
					}
				}
			}
			h.items = append(h.items, keybindings.Item{
				ID:           "custom." + string(rune('a'+h.nextCustom)),
				Group:        req.Group,
				Title:        req.Title,
				DefaultScope: req.Scope,
				Scope:        req.Scope,
				Chord:        req.Chord,
				Custom:       true,
			})
			h.nextCustom++
			return nil
		},
		OnResetAll: func() {
			h.resetAllCalls++
			kept := h.items[:0]
			for _, it := range h.items {
				if it.Custom {
					continue
				}
				it.Chord = it.Default
				it.Scope = it.DefaultScope
				kept = append(kept, it)
			}
			h.items = kept
		},
	}
}

func (h *testHost) indexOf(id string) int {
	for i := range h.items {
		if h.items[i].ID == id {
			return i
		}
	}
	return -1
}

func (h *testHost) view(mode theme.AppearanceMode) func(*ui.Context) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
	return func(c *ui.Context) {
		theme.Adopt(c, app)
		ui.Column(c).Fill().Padding(16).Children(func() {
			keybindings.Panel(c.Key("kb"), &h.state, h.data(), h.options())
		})
	}
}

func clickControl(t *testing.T, tt *ui.Tester, role ui.Role, label string) {
	t.Helper()
	node, ok := tt.AccessByRole(role, label)
	if !ok || node.Bounds.W <= 0 || node.Bounds.H <= 0 {
		t.Fatalf("missing visible control %q (%v)", label, role)
	}
	tt.ClickAt(node.Bounds.X+node.Bounds.W/2, node.Bounds.Y+node.Bounds.H/2)
}

func TestPanelThemesRenderCleanly(t *testing.T) {
	modes := []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"light", theme.AppearanceLight},
		{"dark", theme.AppearanceDark},
		{"oled", theme.AppearanceBlack},
	}
	for _, tc := range modes {
		t.Run(tc.name, func(t *testing.T) {
			h := newTestHost()
			defer h.state.Close()
			tt := ui.NewTester(h.view(tc.mode), 1000, 800)
			tt.SetLocale("en")
			tt.Frame()

			for _, text := range []string{"Keybindings", "4 bindings", "Navigation", "Editor", "Terminal", "Command Palette", "Editor: Find"} {
				if !tt.HasText(text) {
					t.Errorf("mode %s missing text %q", tc.name, text)
				}
			}
			if _, ok := tt.AccessByRole(ui.RoleTextField, "Search keybindings"); !ok {
				t.Errorf("mode %s missing search input", tc.name)
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, "Add keybinding"); !ok {
				t.Errorf("mode %s missing Add keybinding button", tc.name)
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, "Open keybindings JSON"); !ok {
				t.Errorf("mode %s missing Open keybindings JSON button", tc.name)
			}
		})
	}
}

func TestSearchFilterUnmountCancelAndEmptyFocus(t *testing.T) {
	h := newTestHost()
	defer h.state.Close()
	tt := ui.NewTester(h.view(theme.AppearanceDark), 1000, 800)
	tt.SetLocale("en")
	tt.Frame()

	// Arm recording on nav.palette, then filter it out via bilingual SearchTerms.
	h.state.Recorder("nav.palette").Start()
	tt.Frame()
	if !h.state.Recorder("nav.palette").Recording() {
		t.Fatal("expected nav.palette to start recording")
	}

	h.state.Query = "编辑器"
	tt.Frame()
	if h.state.Recorder("nav.palette").Recording() {
		t.Fatal("unmounted recording row must cancel capture")
	}
	if !tt.HasText("Editor: Find") || !tt.HasText("1 of 4 bindings") {
		t.Fatal("bilingual group SearchTerms query did not filter to Editor: Find")
	}

	// Non-matching query displays empty state and Clear search returns focus to SearchInput.
	h.state.Query = "no-match-xyz"
	tt.Frame()
	if !tt.HasText("No matching keybindings") {
		t.Fatal("missing empty search state")
	}
	clickControl(t, tt, ui.RoleButton, "Clear search")
	if h.state.Query != "" {
		t.Fatal("Clear search did not clear query")
	}
	if search, ok := tt.AccessByRole(ui.RoleTextField, "Search keybindings"); !ok || !search.Focused {
		t.Fatal("Clear search did not restore focus to SearchInput")
	}
}

func TestConflictPolicyAndScopeRejection(t *testing.T) {
	// 1. Non-replacing reset rejects overlapping default and calls OnConflict.
	h2 := newTestHost()
	defer h2.state.Close()
	h2.replaceOnConflict = false
	h2.items[0].Chord = shortcut.Chord{}                   // nav.palette cleared (default Cmd+K)
	h2.items[2].Chord = shortcut.NewChord(ui.Cmd, ui.KeyK) // editor.find holds Cmd+K
	h2.narrowWidth = 360                                   // expose touch Reset button without hover
	h2.state.Query = "Command Palette"
	tt2 := ui.NewTester(func(c *ui.Context) {
		opts := h2.options()
		opts.OnResetAll = nil
		keybindings.Panel(c.Key("kb"), &h2.state, h2.data(), opts)
	}, 400, 800)
	tt2.SetLocale("en")
	tt2.Frame()
	clickControl(t, tt2, ui.RoleButton, "Reset modified")
	if !h2.items[0].Chord.IsZero() {
		t.Fatal("non-replacing reset should reject restoring conflicting default")
	}
	if h2.lastConflictItem != "nav.palette" || h2.lastConflictHit.ID != "editor.find" {
		t.Fatalf("unexpected OnConflict payload: item=%q conflict=%+v", h2.lastConflictItem, h2.lastConflictHit)
	}

	// 2. Replacing reset adopts default and unbinds overlapping item.
	h2.replaceOnConflict = true
	tt2.Frame()
	clickControl(t, tt2, ui.RoleButton, "Reset modified")
	if !h2.items[0].Chord.Equal(h2.items[0].Default) || !h2.items[2].Chord.IsZero() {
		t.Fatal("replacing reset should restore default and unbind overlapping row")
	}

	// 3. Scope edit creating a new overlap is rejected; valid scope edit cancels stale pending conflict.
	h3 := newTestHost()
	defer h3.state.Close()
	h3.state.Query = "Editor: Find"
	tt3 := ui.NewTester(h3.view(theme.AppearanceDark), 1000, 800)
	tt3.SetLocale("en")
	tt3.Frame()

	clickControl(t, tt3, ui.RolePopUpButton, "Editor: Find When")
	clickControl(t, tt3, ui.RoleOption, "terminalFocus")
	if h3.items[2].Scope != "editorFocus" || h3.lastConflictItem != "editor.find" || h3.lastConflictHit.ID != "terminal.find" {
		t.Fatalf("scope edit should reject overlap with terminal.find: scope=%q item=%q hit=%+v", h3.items[2].Scope, h3.lastConflictItem, h3.lastConflictHit)
	}

	// Trigger pending conflict with Command Palette (Cmd+K), then switch scope to diffFocus -> cancels stale conflict.
	recLabel := "Editor: Find: " + h3.items[2].Chord.Spoken(shortcut.PlatformAuto)
	clickControl(t, tt3, ui.RoleButton, recLabel)
	tt3.Key(ui.Cmd, ui.KeyK)
	if !h3.state.Recorder("editor.find").HasConflict() {
		t.Fatal("expected pending conflict with nav.palette")
	}
	clickControl(t, tt3, ui.RolePopUpButton, "Editor: Find When")
	clickControl(t, tt3, ui.RoleOption, "diffFocus")
	if h3.items[2].Scope != "diffFocus" || h3.state.Recorder("editor.find").HasConflict() {
		t.Fatalf("valid scope edit failed to adopt diffFocus or cancel stale conflict: scope=%q conflict=%v", h3.items[2].Scope, h3.state.Recorder("editor.find").HasConflict())
	}
}

func TestAddDialogValidationEscapeIsolationAndErrorHandling(t *testing.T) {
	h := newTestHost()
	defer h.state.Close()
	tt := ui.NewTester(h.view(theme.AppearanceDark), 1000, 800)
	tt.SetLocale("en")
	tt.Frame()

	clickControl(t, tt, ui.RoleButton, "Add keybinding")
	if !h.state.AddOpen {
		t.Fatal("Add dialog did not open")
	}

	// Empty title rejected on Enter.
	clickControl(t, tt, ui.RoleTextField, "Command")
	tt.Key(0, ui.KeyEnter)
	if !h.state.AddOpen || h.state.AddError == "" || h.addCalls != 0 {
		t.Fatal("empty title should fail validation and stay open")
	}

	// Recording + Escape cancels capture without closing dialog.
	clickControl(t, tt, ui.RoleButton, "Shortcut: Record shortcut")
	if !h.state.AddRecorder.Recording() {
		t.Fatal("AddRecorder did not enter recording state")
	}
	tt.Key(0, ui.KeyEscape)
	if h.state.AddRecorder.Recording() || !h.state.AddOpen {
		t.Fatal("Escape during recording should cancel capture without dismissing dialog")
	}

	// Pending conflict + Escape dismisses conflict without closing dialog.
	clickControl(t, tt, ui.RoleButton, "Shortcut: Record shortcut")
	tt.Key(ui.Cmd, ui.KeyK)
	if !h.state.AddRecorder.HasConflict() {
		t.Fatal("expected Cmd+K conflict inside Add dialog")
	}
	h.state.AddTitle = "Workflow: Run"
	tt.Frame()
	clickControl(t, tt, ui.RoleTextField, "Command")
	tt.Key(0, ui.KeyEnter)
	if !h.state.AddOpen || h.addCalls != 0 || !tt.HasText("Resolve the active shortcut conflict") {
		t.Fatal("pending conflict must block saving")
	}
	clickControl(t, tt, ui.RoleButton, "Use anyway")
	if h.state.AddRecorder.HasConflict() {
		t.Fatal("Use anyway did not clear pending conflict")
	}

	// OnAdd error displays inline error and keeps dialog open.
	h.addErr = errors.New("duplicate command name")
	clickControl(t, tt, ui.RoleTextField, "Command")
	tt.Key(0, ui.KeyEnter)
	if !h.state.AddOpen || h.state.AddError != "duplicate command name" || !tt.HasText("duplicate command name") {
		t.Fatalf("OnAdd error should keep dialog open with message, open=%v err=%q", h.state.AddOpen, h.state.AddError)
	}
	if !h.lastAddReq.ConfirmedConflict {
		t.Fatal("expected ConfirmedConflict=true after Use anyway")
	}

	// Clear error and save cleanly.
	h.addErr = nil
	clickControl(t, tt, ui.RoleTextField, "Command")
	tt.Key(0, ui.KeyEnter)
	if h.state.AddOpen || len(h.items) != 5 || !h.items[4].Custom || h.items[4].Title != "Workflow: Run" {
		t.Fatalf("custom binding save failed: open=%v len=%d", h.state.AddOpen, len(h.items))
	}
}

func TestJSONDialogResetAndFormatEdgeCases(t *testing.T) {
	h := newTestHost()
	defer h.state.Close()
	h.items[0].Chord = shortcut.NewChord(ui.Cmd, ui.KeyU)
	tt := ui.NewTester(h.view(theme.AppearanceLight), 1000, 800)
	tt.SetLocale("en")
	tt.Frame()

	clickControl(t, tt, ui.RoleButton, "Open keybindings JSON")
	if !h.state.JSONOpen {
		t.Fatal("JSON dialog did not open")
	}
	tt.Key(ui.Shift, ui.KeyTab) // Copy JSON
	tt.Key(ui.Shift, ui.KeyTab) // Reset modified
	tt.Key(0, ui.KeyEnter)
	if !h.state.JSONOpen || h.resetAllCalls != 1 || keybindings.ModifiedCount(h.items) != 0 {
		t.Fatal("Reset modified in JSON dialog failed")
	}
	tt.Key(0, ui.KeyEnter)
	if h.state.JSONOpen {
		t.Fatal("focus did not move to Close after Reset modified disappeared")
	}

	// FormatOverridesJSON edge cases.
	edgeItems := []keybindings.Item{
		{
			ID: "editor.find", DefaultScope: "editorFocus", Scope: "terminalFocus",
			Default: shortcut.NewChord(ui.Ctrl, ui.KeyF), Chord: shortcut.Chord{},
		},
		{
			ID: "custom.unassigned", Custom: true, Title: "Unassigned Custom",
			DefaultScope: "Always", Scope: "Always", Chord: shortcut.Chord{},
		},
		{
			ID: "custom.bound", Custom: true, Title: "Bound Custom",
			DefaultScope: "editorFocus", Scope: "editorFocus", Chord: shortcut.NewChord(ui.Ctrl, ui.KeyM),
		},
	}
	raw := keybindings.FormatOverridesJSON(edgeItems)
	if strings.Contains(raw, `"key": "-"`) {
		t.Fatalf("unassigned custom item emitted invalid unbind key:\n%s", raw)
	}
	var got []keybindings.JSONEntry
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("unmarshal JSON failed: %v", err)
	}
	want := []keybindings.JSONEntry{
		{Command: "editor.find", Key: "-ctrl+f", When: "editorFocus"},
		{Command: "custom.bound", Key: "ctrl+m", When: "editorFocus"},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("FormatOverridesJSON mismatch:\ngot:  %+v\nwant: %+v", got, want)
	}
}

func TestNarrowLayoutTouchActionsCloseAndIdleSettle(t *testing.T) {
	h := newTestHost()
	defer h.state.Close()
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		keybindings.Panel(c.Key("kb"), &h.state, h.data(), h.options())
	}, 390, 844)
	tt.SetLocale("en")
	tt.Frame()

	// Narrow layout exposes Clear shortcut without hover.
	clickControl(t, tt, ui.RoleButton, "Clear shortcut")
	if !h.items[0].Chord.IsZero() {
		t.Fatal("narrow touch Clear shortcut did not clear first binding")
	}

	// Removing an item prunes and closes its retained recorder on the next build.
	removedID := h.items[3].ID
	rec := h.state.Recorder(removedID)
	rec.Start()
	if !rec.Recording() {
		t.Fatal("expected removed item recorder to be active before prune")
	}
	h.items = h.items[:3]
	tt.Frame()
	if rec.Recording() {
		t.Fatal("removing an item must close its pruned recorder")
	}

	// Close releases remaining recorders (capture row pointer before Close so the check
	// exercises the actual retired recorder instead of allocating a fresh one).
	h.state.AddRecorder.Start()
	rowRec := h.state.Recorder("nav.diff")
	rowRec.Start()
	if !h.state.AddRecorder.Recording() || !rowRec.Recording() {
		t.Fatal("expected AddRecorder and nav.diff recorder to be active before Close")
	}
	h.state.Close()
	if h.state.AddRecorder.Recording() || rowRec.Recording() {
		t.Fatal("State.Close did not cancel active recorders")
	}

	// Idle panel must not keep scheduling frames once settled.
	tt.Frame()
	tt.Advance(time.Second)
	settled := builds
	tt.Advance(time.Second)
	if builds != settled || tt.FramePending() {
		t.Fatalf("idle Panel kept scheduling frames: builds %d -> %d, framePending=%v", settled, builds, tt.FramePending())
	}
}

func TestInvalidRowIDsNoCollisionAndReadOnly(t *testing.T) {
	var chordChanges []string
	var scopeChanges []string
	var state keybindings.State
	defer state.Close()

	data := keybindings.Data{
		Groups: []keybindings.Group{{ID: "nav", Title: "Navigation"}},
		Scopes: []keybindings.ScopeOption{
			{ID: "Always", Label: "Always"},
			{ID: "editorFocus", Label: "editorFocus"},
		},
		Items: []keybindings.Item{
			{
				ID: "", Group: "nav", Title: "Empty ID Command",
				DefaultScope: "Always", Scope: "Always",
				Default: shortcut.NewChord(ui.Cmd, ui.Key1), Chord: shortcut.NewChord(ui.Cmd, ui.Key2),
			},
			{
				ID: "__row_0", Group: "nav", Title: "Literal Row Zero",
				DefaultScope: "Always", Scope: "Always",
				Default: shortcut.NewChord(ui.Cmd, ui.Key3), Chord: shortcut.NewChord(ui.Cmd, ui.Key3),
			},
			{
				ID: "dup.cmd", Group: "nav", Title: "Duplicate Primary",
				DefaultScope: "Always", Scope: "Always",
				Default: shortcut.NewChord(ui.Cmd, ui.Key4), Chord: shortcut.NewChord(ui.Cmd, ui.Key4),
			},
			{
				ID: "dup.cmd", Group: "nav", Title: "Duplicate Secondary",
				DefaultScope: "Always", Scope: "Always",
				Default: shortcut.NewChord(ui.Cmd, ui.Key5), Chord: shortcut.NewChord(ui.Cmd, ui.Key6),
			},
		},
	}

	opts := keybindings.Options{
		NarrowWidth: 360,
		OnChordChange: func(id string, detail shortcut.ChangeDetail) {
			chordChanges = append(chordChanges, id)
			for i := range data.Items {
				if data.Items[i].ID == id {
					data.Items[i].Chord = detail.Current
					break
				}
			}
		},
		OnScopeChange: func(id, scope string) {
			scopeChanges = append(scopeChanges, id)
		},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		keybindings.Panel(c.Key("kb"), &state, data, opts)
	}, 400, 900)
	tt.SetLocale("en")
	tt.Frame()
	// Second frame must keep empty-ID row stable without panic or churn.
	tt.Frame()

	// Empty-ID row and duplicate secondary row must be read-only (disabled recorder & When picker).
	emptyTrig, ok := tt.AccessByRole(ui.RoleButton, "Empty ID Command: "+data.Items[0].Chord.Spoken(shortcut.PlatformAuto))
	if !ok || !emptyTrig.Disabled {
		t.Fatalf("empty-ID recorder should be disabled: ok=%v disabled=%v", ok, emptyTrig.Disabled)
	}
	emptyWhen, ok := tt.AccessByRole(ui.RolePopUpButton, "Empty ID Command When")
	if !ok || !emptyWhen.Disabled {
		t.Fatalf("empty-ID When picker should be disabled: ok=%v disabled=%v", ok, emptyWhen.Disabled)
	}
	dupSecondTrig, ok := tt.AccessByRole(ui.RoleButton, "Duplicate Secondary: "+data.Items[3].Chord.Spoken(shortcut.PlatformAuto))
	if !ok || !dupSecondTrig.Disabled {
		t.Fatalf("duplicate-ID secondary recorder should be disabled: ok=%v disabled=%v", ok, dupSecondTrig.Disabled)
	}
	dupSecondWhen, ok := tt.AccessByRole(ui.RolePopUpButton, "Duplicate Secondary When")
	if !ok || !dupSecondWhen.Disabled {
		t.Fatalf("duplicate-ID secondary When picker should be disabled: ok=%v disabled=%v", ok, dupSecondWhen.Disabled)
	}

	// Literal "__row_0" must coexist with empty-ID row at index 0 without collision and stay editable.
	rowZeroLabel := "Literal Row Zero: " + data.Items[1].Chord.Spoken(shortcut.PlatformAuto)
	rowZeroTrig, ok := tt.AccessByRole(ui.RoleButton, rowZeroLabel)
	if !ok || rowZeroTrig.Disabled {
		t.Fatalf("literal __row_0 recorder should remain enabled: ok=%v disabled=%v", ok, rowZeroTrig.Disabled)
	}
	tt.ClickAt(rowZeroTrig.Bounds.X+rowZeroTrig.Bounds.W/2, rowZeroTrig.Bounds.Y+rowZeroTrig.Bounds.H/2)
	if !state.Recorder("__row_0").Recording() {
		t.Fatal("literal __row_0 failed to enter recording mode")
	}
	tt.Key(ui.Cmd, ui.Key9)
	if !data.Items[1].Chord.Equal(shortcut.NewChord(ui.Cmd, ui.Key9)) {
		t.Fatalf("literal __row_0 did not adopt Cmd+9, got %v", data.Items[1].Chord)
	}

	// Duplicate primary row stays enabled and isolated from secondary row.
	dupFirstTrig, ok := tt.AccessByRole(ui.RoleButton, "Duplicate Primary: "+data.Items[2].Chord.Spoken(shortcut.PlatformAuto))
	if !ok || dupFirstTrig.Disabled {
		t.Fatalf("duplicate-ID primary recorder should remain enabled: ok=%v disabled=%v", ok, dupFirstTrig.Disabled)
	}
	if len(chordChanges) != 1 || chordChanges[0] != "__row_0" || len(scopeChanges) != 0 {
		t.Fatalf("unexpected callbacks: chordChanges=%v scopeChanges=%v", chordChanges, scopeChanges)
	}
}

func TestAddDialogSentinelBindingIDNotExcluded(t *testing.T) {
	h := newTestHost()
	defer h.state.Close()
	sentinelChord := shortcut.NewChord(ui.Cmd|ui.Alt, ui.KeyB)
	h.items = append(h.items, keybindings.Item{
		ID:           "__new_custom_binding__",
		Group:        "nav",
		Title:        "Sentinel Existing Command",
		DefaultScope: "Always",
		Scope:        "Always",
		Default:      sentinelChord,
		Chord:        sentinelChord,
	})
	tt := ui.NewTester(h.view(theme.AppearanceDark), 1000, 800)
	tt.SetLocale("en")
	tt.Frame()

	clickControl(t, tt, ui.RoleButton, "Add keybinding")
	h.state.AddTitle = "Custom Over Sentinel"
	tt.Frame()
	clickControl(t, tt, ui.RoleButton, "Shortcut: Record shortcut")
	tt.Key(ui.Cmd|ui.Alt, ui.KeyB)
	if !h.state.AddRecorder.HasConflict() {
		t.Fatal("Add dialog must detect conflict against an existing item literally named __new_custom_binding__")
	}
	clickControl(t, tt, ui.RoleButton, "Use anyway")
	clickControl(t, tt, ui.RoleTextField, "Command")
	tt.Key(0, ui.KeyEnter)
	if h.state.AddOpen || !h.lastAddReq.ConfirmedConflict || h.lastAddReq.Title != "Custom Over Sentinel" {
		t.Fatalf("expected save after confirming sentinel conflict, open=%v req=%+v", h.state.AddOpen, h.lastAddReq)
	}
}

func TestNilCallbacksReadOnlyMatrix(t *testing.T) {
	h := newTestHost()
	defer h.state.Close()
	// Make first item modified so Reset buttons would appear if OnResetAll were non-nil.
	h.items[0].Chord = shortcut.NewChord(ui.Cmd, ui.KeyU)
	h.state.Query = "Command Palette"

	var nilOpts keybindings.Options
	nilOpts.NarrowWidth = 360

	// 1. Narrow layout with all callbacks nil: recorder disabled, When disabled,
	//    no touch Reset/Clear, no header Reset, no Add button.
	tt := ui.NewTester(func(c *ui.Context) {
		keybindings.Panel(c.Key("kb"), &h.state, h.data(), nilOpts)
	}, 400, 800)
	tt.SetLocale("en")
	tt.Frame()

	recLabel := "Command Palette: " + h.items[0].Chord.Spoken(shortcut.PlatformAuto)
	if rec, ok := tt.AccessByRole(ui.RoleButton, recLabel); !ok || !rec.Disabled {
		t.Fatalf("recorder must be disabled when OnChordChange is nil: ok=%v disabled=%v", ok, rec.Disabled)
	}
	if when, ok := tt.AccessByRole(ui.RolePopUpButton, "Command Palette When"); !ok || !when.Disabled {
		t.Fatalf("When selector must be disabled when OnScopeChange is nil: ok=%v disabled=%v", ok, when.Disabled)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Clear shortcut"); ok {
		t.Fatal("narrow Clear shortcut button must be hidden when OnChordChange is nil")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Reset modified"); ok {
		t.Fatal("Reset modified buttons must be hidden when OnChordChange and OnResetAll are nil")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Add keybinding"); ok {
		t.Fatal("Add keybinding toolbar button must be hidden when OnAdd is nil")
	}

	// 2. Desktop layout with OnChordChange == nil still disables recorder.
	nilOpts.NarrowWidth = 1000
	ttDesktop := ui.NewTester(func(c *ui.Context) {
		keybindings.Panel(c.Key("kb"), &h.state, h.data(), nilOpts)
	}, 1000, 800)
	ttDesktop.SetLocale("en")
	ttDesktop.Frame()
	if rec, ok := ttDesktop.AccessByRole(ui.RoleButton, recLabel); !ok || !rec.Disabled {
		t.Fatalf("desktop recorder must be disabled when OnChordChange is nil: ok=%v disabled=%v", ok, rec.Disabled)
	}

	// 3. JSON dialog hides Reset modified when OnResetAll is nil.
	h.state.OpenJSONDialog()
	ttDesktop.Frame()
	if _, ok := ttDesktop.AccessByRole(ui.RoleButton, "Reset modified"); ok {
		t.Fatal("JSON dialog must hide Reset modified when OnResetAll is nil")
	}
	h.state.JSONOpen = false

	// 4. Add dialog opened imperatively with OnAdd == nil: Save disabled and SubmitAdd returns false without mutating state.
	h.state.OpenAddDialog("nav", "Always")
	h.state.AddTitle = "Read Only Attempt"
	h.state.AddError = "keep-me"
	ttDesktop.Frame()
	if saveBtn, ok := ttDesktop.AccessByRole(ui.RoleButton, "Add keybinding"); !ok || !saveBtn.Disabled {
		t.Fatalf("Add dialog Save button must be disabled when OnAdd is nil: ok=%v disabled=%v", ok, saveBtn.Disabled)
	}
	if h.state.SubmitAdd(nil, h.data(), nilOpts) {
		t.Fatal("SubmitAdd must return false when OnAdd is nil")
	}
	if !h.state.AddOpen || h.state.AddError != "keep-me" || h.state.Query != "Command Palette" {
		t.Fatalf("SubmitAdd with nil OnAdd mutated dialog/query state: open=%v err=%q query=%q", h.state.AddOpen, h.state.AddError, h.state.Query)
	}
}

func TestAddConflictConfirmationRevalidatesHostDataSwap(t *testing.T) {
	h := newTestHost()
	defer h.state.Close()
	tt := ui.NewTester(h.view(theme.AppearanceDark), 1000, 800)
	tt.SetLocale("en")
	tt.Frame()

	clickControl(t, tt, ui.RoleButton, "Add keybinding")
	h.state.AddTitle = "Workflow: Run Palette"
	tt.Frame()

	// Confirm conflict A (nav.palette, Cmd+K) via Use anyway.
	clickControl(t, tt, ui.RoleButton, "Shortcut: Record shortcut")
	tt.Key(ui.Cmd, ui.KeyK)
	if !h.state.AddRecorder.HasConflict() {
		t.Fatal("expected initial Cmd+K conflict with Command Palette")
	}
	clickControl(t, tt, ui.RoleButton, "Use anyway")

	// Before saving, host introduces a NEW conflicting binding B on the same chord & scope.
	h.items = append(h.items, keybindings.Item{
		ID:           "host.new_conflict",
		Group:        "nav",
		Title:        "Host Injected Conflict B",
		DefaultScope: "Always",
		Scope:        "Always",
		Default:      shortcut.NewChord(ui.Cmd, ui.KeyK),
		Chord:        shortcut.NewChord(ui.Cmd, ui.KeyK),
	})
	tt.Frame()

	clickControl(t, tt, ui.RoleTextField, "Command")
	tt.Key(0, ui.KeyEnter)
	if !h.state.AddOpen || h.addCalls != 0 {
		t.Fatalf("SubmitAdd must reject newly introduced conflict B: open=%v addCalls=%d", h.state.AddOpen, h.addCalls)
	}
	if !strings.Contains(h.state.AddError, "Host Injected Conflict B") || !tt.HasText(h.state.AddError) {
		t.Fatalf("expected visible error naming uncovered conflict B, got %q", h.state.AddError)
	}
}

func TestOpenAddDialogEmptyDefaultsConsistent(t *testing.T) {
	h := newTestHost()
	defer h.state.Close()
	tt := ui.NewTester(h.view(theme.AppearanceLight), 1000, 800)
	tt.SetLocale("en")
	tt.Frame()

	// Open with empty group and scope; effective defaults must fall back to first group ("nav") and first scope ("Always").
	h.state.OpenAddDialog("", "")
	h.state.AddTitle = "Empty Defaults Binding"
	tt.Frame()

	// Group picker and When picker must show effective first options.
	if !tt.HasText("Navigation") || !tt.HasText("Always") {
		t.Fatal("Add dialog pickers did not display effective first group and scope")
	}

	// Recording Cmd+K (held by nav.palette in Always) must detect a conflict using effective scope "Always".
	clickControl(t, tt, ui.RoleButton, "Shortcut: Record shortcut")
	tt.Key(ui.Cmd, ui.KeyK)
	if !h.state.AddRecorder.HasConflict() {
		t.Fatal("AddRecorder did not use effective default scope for conflict check")
	}
	clickControl(t, tt, ui.RoleButton, "Keep current")

	// Record a free chord and save; AddRequest must carry effective first group and scope.
	clickControl(t, tt, ui.RoleButton, "Shortcut: Record shortcut")
	tt.Key(ui.Cmd|ui.Alt, ui.Key9)
	clickControl(t, tt, ui.RoleTextField, "Command")
	tt.Key(0, ui.KeyEnter)
	if h.state.AddOpen || h.addCalls != 1 {
		t.Fatalf("save with empty OpenAddDialog defaults failed: open=%v calls=%d err=%q", h.state.AddOpen, h.addCalls, h.state.AddError)
	}
	if h.lastAddReq.Group != "nav" || h.lastAddReq.Scope != "Always" {
		t.Fatalf("AddRequest defaults = (group=%q, scope=%q), want (nav, Always)", h.lastAddReq.Group, h.lastAddReq.Scope)
	}
}

func TestPureHelpers(t *testing.T) {
	base := keybindings.Item{
		ID: "editor.save", Group: "editor", Title: "Save File",
		DefaultScope: "editorFocus", Scope: "editorFocus",
		Default: shortcut.NewChord(ui.Ctrl, ui.KeyS), Chord: shortcut.NewChord(ui.Ctrl, ui.KeyS),
		SearchTerms: []string{"保存文件"},
	}
	if base.IsModified() {
		t.Fatal("default item should not report IsModified")
	}
	changedScope := base
	changedScope.Scope = "Always"
	if !changedScope.IsModified() {
		t.Fatal("changed scope should report IsModified")
	}
	if got := keybindings.ModifiedCount([]keybindings.Item{base, changedScope}); got != 1 {
		t.Fatalf("ModifiedCount = %d, want 1", got)
	}
	if !keybindings.MatchesQuery(base, "Editor", []string{"编辑器"}, shortcut.PlatformStandard, "ctrl s") {
		t.Fatal("MatchesQuery should match compact chord query")
	}
	if !keybindings.MatchesQuery(base, "Editor", []string{"编辑器"}, shortcut.PlatformStandard, "保存") {
		t.Fatal("MatchesQuery should match Item.SearchTerms")
	}
	if !keybindings.MatchesQuery(base, "Editor", []string{"编辑器"}, shortcut.PlatformStandard, "编辑器") {
		t.Fatal("MatchesQuery should match groupSearchTerms")
	}
	conflicts := keybindings.FindConflicts([]keybindings.Item{base, changedScope}, "other", "editorFocus", shortcut.NewChord(ui.Ctrl, ui.KeyS), nil)
	if len(conflicts) != 2 {
		t.Fatalf("FindConflicts default ScopesCollide = %d, want 2", len(conflicts))
	}
}
