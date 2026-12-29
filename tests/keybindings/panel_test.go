package keybindings_test

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/keybindings"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type testHost struct {
	state            keybindings.State
	groups           []keybindings.Group
	scopes           []keybindings.ScopeOption
	items            []keybindings.Item
	dataSig          *ui.Signal[keybindings.Data]
	replaceSig       *ui.Signal[bool]
	narrowSig        *ui.Signal[float32]
	platformSig      *ui.Signal[shortcut.Platform]
	addErr           error
	lastConflictItem string
	lastConflictHit  keybindings.Item
	lastAddReq       keybindings.AddRequest
	addCalls         int
	resetAllCalls    int
	nextCustom       int
}

func newTestHost() *testHost {
	h := &testHost{
		replaceSig:  ui.NewSignal(true),
		narrowSig:   ui.NewSignal[float32](0),
		platformSig: ui.NewSignal(shortcut.PlatformAuto),
		nextCustom:  1,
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
	h.dataSig = ui.NewSignalFunc(h.data(), nil)
	return h
}

func (h *testHost) sync() {
	h.dataSig.Set(h.data())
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
		Groups: slices.Clone(h.groups),
		Scopes: slices.Clone(h.scopes),
		Items:  slices.Clone(h.items),
	}
}

func (h *testHost) options() keybindings.Options {
	return keybindings.Options{
		Platform:          h.platformSig.Peek(),
		NarrowWidth:       h.narrowSig.Peek(),
		ReplaceOnConflict: h.replaceSig.Peek(),
		ScopesOverlap:     testScopesOverlap,
		OnChordChange: func(id string, detail shortcut.ChangeDetail) {
			idx := h.indexOf(id)
			if idx < 0 {
				return
			}
			if h.replaceSig.Peek() && (detail.Reason == shortcut.ChangeUseAnyway || detail.Reason == shortcut.ChangeReset) {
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
			h.sync()
		},
		OnScopeChange: func(id, scope string) {
			if idx := h.indexOf(id); idx >= 0 {
				h.items[idx].Scope = scope
				h.sync()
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
			if h.replaceSig.Peek() && !req.Chord.IsZero() {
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
			h.sync()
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
			h.sync()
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

func (h *testHost) view() func() {
	return func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			keybindings.Panel(&h.state, h.dataSig, h.options())
		})
	}
}

func clickControl(t *testing.T, tt *testkit.Harness, role ui.AccessRole, label string) {
	t.Helper()
	node, ok := tt.AccessByRole(role, label)
	if !ok || node.Bounds.W <= 0 || node.Bounds.H <= 0 {
		t.Fatalf("missing visible control %q (%v)", label, role)
	}
	tt.ClickAt(testkit.AccessCenter(node))
	tt.Frame()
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
			host := newTestHost()
			defer host.state.Reset()
			tt := testkit.New(t, host.view(), testkit.WithSize(1000, 800), testkit.WithMode(tc.mode), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.SettleFrames(2)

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
	host := newTestHost()
	defer host.state.Reset()
	tt := testkit.New(t, host.view(), testkit.WithSize(1000, 800), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.SettleFrames(2)

	// Arm recording on nav.palette, then filter it out via bilingual SearchTerms.
	host.state.Recorder("nav.palette").Start()
	tt.Frame()
	if !host.state.Recorder("nav.palette").Recording() {
		t.Fatal("expected nav.palette to start recording")
	}

	host.state.SetQuery("编辑器")
	tt.SettleFrames(2)
	if host.state.Recorder("nav.palette").Recording() {
		t.Fatal("unmounted recording row must cancel capture")
	}
	if !tt.HasText("Editor: Find") || !tt.HasText("1 of 4 bindings") {
		t.Fatal("bilingual group SearchTerms query did not filter to Editor: Find")
	}

	// Non-matching query displays empty state and Clear search returns focus to SearchInput.
	host.state.SetQuery("no-match-xyz")
	tt.SettleFrames(2)
	if !tt.HasText("No matching keybindings") {
		t.Fatal("missing empty search state")
	}
	clickControl(t, tt, ui.RoleButton, "Clear search")
	if host.state.Query() != "" {
		t.Fatal("Clear search did not clear query")
	}
	if search, ok := tt.AccessByRole(ui.RoleTextField, "Search keybindings"); !ok || !search.Focused {
		t.Fatal("Clear search did not restore focus to SearchInput")
	}
}

func TestConflictPolicyAndScopeRejection(t *testing.T) {
	// 1. Sharing a default requires confirmation.
	h2 := newTestHost()
	defer h2.state.Reset()
	h2.replaceSig.Set(false)
	h2.items[0].Chord = shortcut.Chord{}                   // nav.palette cleared (default Cmd+K)
	h2.items[2].Chord = shortcut.NewChord(ui.Cmd, ui.KeyK) // editor.find holds Cmd+K
	h2.sync()
	h2.narrowSig.Set(360) // expose touch Reset button without hover
	h2.state.SetQuery("Command Palette")
	tt2 := testkit.New(t, func() {
		ui.DynamicOn(h2.replaceSig.Get, func(replace bool) {
			opts := h2.options()
			opts.ReplaceOnConflict = replace
			opts.OnResetAll = nil
			keybindings.Panel(&h2.state, h2.dataSig, opts)
		})
	}, testkit.WithSize(400, 800), testkit.WithReduceMotion(true))
	tt2.SetLocale("en")
	tt2.SettleFrames(2)

	clickControl(t, tt2, ui.RoleButton, "Reset modified")
	if !h2.items[0].Chord.IsZero() {
		t.Fatal("reset changed a binding before confirmation")
	}
	clickControl(t, tt2, ui.RoleButton, "Keep current")

	// 2. Replacing reset adopts default and unbinds overlapping item.
	h2.replaceSig.Set(true)
	tt2.Frame()
	clickControl(t, tt2, ui.RoleButton, "Reset modified")
	clickControl(t, tt2, ui.RoleButton, "Transfer")
	if !h2.items[0].Chord.Equal(h2.items[0].Default) || !h2.items[2].Chord.IsZero() {
		t.Fatal("replacing reset should restore default and unbind overlapping row")
	}

	// 3. Scope edit creating a new overlap is rejected; valid scope edit cancels stale pending conflict.
	h3 := newTestHost()
	defer h3.state.Reset()
	h3.state.SetQuery("Editor: Find")
	tt3 := testkit.New(t, h3.view(), testkit.WithSize(1000, 800), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	tt3.SetLocale("en")
	tt3.SettleFrames(2)

	clickControl(t, tt3, ui.RolePopUpButton, "Editor: Find When")
	clickControl(t, tt3, ui.RoleListItem, "terminalFocus")
	if h3.items[2].Scope != "editorFocus" || h3.lastConflictItem != "editor.find" || h3.lastConflictHit.ID != "terminal.find" {
		t.Fatalf("scope edit should reject overlap with terminal.find: scope=%q item=%q hit=%+v", h3.items[2].Scope, h3.lastConflictItem, h3.lastConflictHit)
	}

	// Trigger pending conflict with Command Palette (Cmd+K), then switch scope to diffFocus -> cancels stale conflict.
	recLabel := "Editor: Find: " + h3.items[2].Chord.Spoken(shortcut.PlatformAuto)
	clickControl(t, tt3, ui.RoleButton, recLabel)
	tt3.Key(ui.Cmd, ui.KeyK)
	tt3.Frame()
	if !h3.state.Recorder("editor.find").HasConflict() {
		t.Fatal("expected pending conflict with nav.palette")
	}
	clickControl(t, tt3, ui.RolePopUpButton, "Editor: Find When")
	clickControl(t, tt3, ui.RoleListItem, "diffFocus")
	if h3.items[2].Scope != "diffFocus" || h3.state.Recorder("editor.find").HasConflict() {
		t.Fatalf("valid scope edit failed to adopt diffFocus or cancel stale conflict: scope=%q conflict=%v", h3.items[2].Scope, h3.state.Recorder("editor.find").HasConflict())
	}
}

func TestAddDialogValidationEscapeIsolationAndErrorHandling(t *testing.T) {
	host := newTestHost()
	defer host.state.Reset()
	tt := testkit.New(t, host.view(), testkit.WithSize(1000, 800), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.SettleFrames(2)

	clickControl(t, tt, ui.RoleButton, "Add keybinding")
	if !host.state.AddOpen() {
		t.Fatal("Add dialog did not open")
	}

	// Empty title rejected on Enter.
	clickControl(t, tt, ui.RoleTextField, "Command")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !host.state.AddOpen() || host.state.AddError() == "" || host.addCalls != 0 {
		t.Fatal("empty title should fail validation and stay open")
	}

	// Recording + Escape cancels capture without closing dialog.
	clickControl(t, tt, ui.RoleButton, "Shortcut: Record shortcut")
	if !host.state.AddRecorder.Recording() {
		t.Fatal("AddRecorder did not enter recording state")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if host.state.AddRecorder.Recording() || !host.state.AddOpen() {
		t.Fatal("Escape during recording should cancel capture without dismissing dialog")
	}

	// Pending conflict + Escape dismisses conflict without closing dialog.
	clickControl(t, tt, ui.RoleButton, "Shortcut: Record shortcut")
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	if !host.state.AddRecorder.HasConflict() {
		t.Fatal("expected Cmd+K conflict inside Add dialog")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if host.state.AddRecorder.HasConflict() || !host.state.AddOpen() {
		t.Fatal("Escape during pending conflict should dismiss conflict without closing dialog")
	}

	// Pending conflict blocks saving until resolved.
	host.state.SetAddTitle("Workflow: Run")
	tt.Frame()
	clickControl(t, tt, ui.RoleButton, "Shortcut: Record shortcut")
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	if !host.state.AddRecorder.HasConflict() {
		t.Fatal("expected Cmd+K conflict inside Add dialog")
	}
	// Click the dialog's Save button ("Add keybinding" — the second button with that label, inside the modal).
	allBtns := tt.AccessAll()
	var saveBounds ui.Rect
	for _, a := range allBtns {
		if a.Role == ui.RoleButton && a.Name == "Add keybinding" && a.Bounds.W > 0 {
			saveBounds = a.Bounds
		}
	}
	if saveBounds.W <= 0 {
		t.Fatal("missing Save button in Add dialog")
	}
	tt.ClickAt(testkit.RectCenter(saveBounds))
	tt.Frame()
	if !host.state.AddOpen() || host.addCalls != 0 || !tt.HasText("Resolve the active shortcut conflict") {
		t.Fatalf("pending conflict must block saving: open=%v addCalls=%d hasConflict=%v err=%q", host.state.AddOpen(), host.addCalls, host.state.AddRecorder.HasConflict(), host.state.AddError())
	}
	clickControl(t, tt, ui.RoleButton, "Transfer")
	if host.state.AddRecorder.HasConflict() {
		t.Fatal("Transfer did not clear pending conflict")
	}

	// OnAdd error displays inline error and keeps dialog open.
	host.addErr = errors.New("duplicate command name")
	clickControl(t, tt, ui.RoleTextField, "Command")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !host.state.AddOpen() || host.state.AddError() != "duplicate command name" || !tt.HasText("duplicate command name") {
		t.Fatalf("OnAdd error should keep dialog open with message, open=%v err=%q", host.state.AddOpen(), host.state.AddError())
	}
	if !host.lastAddReq.ConfirmedConflict {
		t.Fatal("expected ConfirmedConflict=true after Transfer")
	}

	// Clear error and save cleanly.
	host.addErr = nil
	clickControl(t, tt, ui.RoleTextField, "Command")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if host.state.AddOpen() || len(host.items) != 5 || !host.items[4].Custom || host.items[4].Title != "Workflow: Run" {
		t.Fatalf("custom binding save failed: open=%v len=%d", host.state.AddOpen(), len(host.items))
	}
}

func TestJSONDialogResetAndFormatEdgeCases(t *testing.T) {
	host := newTestHost()
	defer host.state.Reset()
	host.items[0].Chord = shortcut.NewChord(ui.Cmd, ui.KeyU)
	host.sync()
	tt := testkit.New(t, host.view(), testkit.WithSize(1000, 800), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.SettleFrames(2)

	clickControl(t, tt, ui.RoleButton, "Open keybindings JSON")
	if !host.state.JSONOpen() {
		t.Fatal("JSON dialog did not open")
	}
	tt.Key(ui.Shift, ui.KeyTab) // Copy JSON
	tt.Key(ui.Shift, ui.KeyTab) // Reset modified
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !host.state.JSONOpen() || host.resetAllCalls != 1 || keybindings.ModifiedCount(host.items) != 0 {
		t.Fatal("Reset modified in JSON dialog failed")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if host.state.JSONOpen() {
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

func TestPanelRecorderAcrossBreakpoint(t *testing.T) {
	for _, recordFirst := range []bool{false, true} {
		name := "start after resize"
		if recordFirst {
			name = "resize while recording"
		}
		t.Run(name, func(t *testing.T) {
			host := newTestHost()
			defer host.state.Reset()
			item := host.items[0]
			host.state.SetQuery(item.Title)
			tt := testkit.New(t, func() {
				keybindings.Panel(&host.state, host.dataSig, host.options())
			}, testkit.WithSize(800, 600), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()

			rec := host.state.Recorder(item.ID)
			label := item.Title + ": " + item.Chord.Spoken(shortcut.PlatformAuto)
			start := func() {
				t.Helper()
				node, ok := tt.AccessByRole(ui.RoleButton, label)
				if !ok || node.Disabled || !node.Focusable {
					t.Fatalf("recorder present=%v disabled=%v focusable=%v", ok, node.Disabled, node.Focusable)
				}
				clickControl(t, tt, ui.RoleButton, label)
				if !rec.Recording() {
					t.Fatal("click did not start recording")
				}
			}
			if recordFirst {
				start()
			}
			for _, width := range []float32{560, 559, 560, 559} {
				tt.Resize(width, 600)
				tt.Frame()
				if host.state.Recorder(item.ID) != rec || rec.Recording() != recordFirst {
					t.Fatalf("recorder changed at width %v, recording=%v", width, rec.Recording())
				}
				if !recordFirst {
					start()
					tt.Key(0, ui.KeyEscape)
				}
			}
			if !recordFirst {
				start()
			}
			tt.Key(ui.Cmd, ui.KeyU)
			tt.Frame()
			if rec.Recording() || !host.items[0].Chord.Equal(shortcut.NewChord(ui.Cmd, ui.KeyU)) {
				t.Fatalf("failed to update %s after resizing, got %v", item.ID, host.items[0].Chord)
			}
		})
	}
}

func TestNarrowLayoutTouchActionsCloseAndIdleSettle(t *testing.T) {
	host := newTestHost()
	defer host.state.Reset()
	tt := testkit.New(t, func() {
		keybindings.Panel(&host.state, host.dataSig, host.options())
	}, testkit.WithSize(390, 844), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.SettleFrames(2)

	// Narrow layout exposes Clear shortcut without hover.
	clickControl(t, tt, ui.RoleButton, "Clear shortcut")
	if !host.items[0].Chord.IsZero() {
		t.Fatal("narrow touch Clear shortcut did not clear first binding")
	}

	// Removing an item prunes and closes its retained recorder on the next update.
	removedID := host.items[3].ID
	rec := host.state.Recorder(removedID)
	rec.Start()
	tt.Frame()
	if !rec.Recording() {
		t.Fatal("expected removed item recorder to be active before prune")
	}
	host.items = host.items[:3]
	host.sync()
	tt.Frame()
	if rec.Recording() {
		t.Fatal("removing an item must close its pruned recorder")
	}

	// Close releases remaining recorders (capture row pointer before Close so the check
	// exercises the actual retired recorder instead of allocating a fresh one).
	host.state.AddRecorder.Start()
	rowRec := host.state.Recorder("nav.diff")
	rowRec.Start()
	tt.Frame()
	if !host.state.AddRecorder.Recording() || !rowRec.Recording() {
		t.Fatal("expected AddRecorder and nav.diff recorder to be active before Close")
	}
	host.state.Reset()
	if host.state.AddRecorder.Recording() || rowRec.Recording() {
		t.Fatal("State.Close did not cancel active recorders")
	}

	// Idle panel must not keep scheduling frames once settled.
	tt.SettleFrames(2)
	tt.Advance(time.Second)
	tt.AssertBudget("idle-panel", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		tt.Advance(time.Second)
	})
	if tt.FrameRequested() || tt.Animating() || tt.Timers() != 0 {
		t.Fatalf("idle Panel kept scheduling frames: frame=%v anim=%v timers=%d", tt.FrameRequested(), tt.Animating(), tt.Timers())
	}
}

func TestInvalidRowIDsNoCollisionAndReadOnly(t *testing.T) {
	var chordChanges []string
	var scopeChanges []string
	var state keybindings.State
	defer state.Reset()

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
	dataSig := ui.NewSignalFunc(data, nil)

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
			dataSig.Set(data)
		},
		OnScopeChange: func(id, scope string) {
			scopeChanges = append(scopeChanges, id)
		},
	}

	tt := testkit.New(t, func() {
		keybindings.Panel(&state, dataSig, opts)
	}, testkit.WithSize(400, 900), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.SettleFrames(2)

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
	tt.ClickAt(testkit.AccessCenter(rowZeroTrig))
	tt.Frame()
	if !state.Recorder("__row_0").Recording() {
		t.Fatal("literal __row_0 failed to enter recording mode")
	}
	tt.Key(ui.Cmd, ui.Key9)
	tt.Frame()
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
	host := newTestHost()
	defer host.state.Reset()
	sentinelChord := shortcut.NewChord(ui.Cmd|ui.Alt, ui.KeyB)
	host.items = append(host.items, keybindings.Item{
		ID:           "__new_custom_binding__",
		Group:        "nav",
		Title:        "Sentinel Existing Command",
		DefaultScope: "Always",
		Scope:        "Always",
		Default:      sentinelChord,
		Chord:        sentinelChord,
	})
	host.sync()
	tt := testkit.New(t, host.view(), testkit.WithSize(1000, 800), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.SettleFrames(2)

	clickControl(t, tt, ui.RoleButton, "Add keybinding")
	host.state.SetAddTitle("Custom Over Sentinel")
	tt.Frame()
	clickControl(t, tt, ui.RoleButton, "Shortcut: Record shortcut")
	tt.Key(ui.Cmd|ui.Alt, ui.KeyB)
	tt.Frame()
	if !host.state.AddRecorder.HasConflict() {
		t.Fatal("Add dialog must detect conflict against an existing item literally named __new_custom_binding__")
	}
	clickControl(t, tt, ui.RoleButton, "Transfer")
	clickControl(t, tt, ui.RoleTextField, "Command")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if host.state.AddOpen() || !host.lastAddReq.ConfirmedConflict || host.lastAddReq.Title != "Custom Over Sentinel" {
		t.Fatalf("expected save after confirming sentinel conflict, open=%v req=%+v", host.state.AddOpen(), host.lastAddReq)
	}
}

func TestNilCallbacksReadOnlyMatrix(t *testing.T) {
	host := newTestHost()
	defer host.state.Reset()
	host.items[0].Chord = shortcut.NewChord(ui.Cmd, ui.KeyU)
	host.sync()
	host.state.SetQuery("Command Palette")

	var nilOpts keybindings.Options
	nilOpts.NarrowWidth = 360

	// 1. Narrow layout with all callbacks nil: recorder disabled, When disabled,
	//    no touch Reset/Clear, no header Reset, no Add button.
	tt := testkit.New(t, func() {
		keybindings.Panel(&host.state, host.dataSig, nilOpts)
	}, testkit.WithSize(400, 800), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.SettleFrames(2)

	recLabel := "Command Palette: " + host.items[0].Chord.Spoken(shortcut.PlatformAuto)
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
	ttDesktop := testkit.New(t, func() {
		keybindings.Panel(&host.state, host.dataSig, nilOpts)
	}, testkit.WithSize(1000, 800), testkit.WithReduceMotion(true))
	ttDesktop.SetLocale("en")
	ttDesktop.SettleFrames(2)
	if rec, ok := ttDesktop.AccessByRole(ui.RoleButton, recLabel); !ok || !rec.Disabled {
		t.Fatalf("desktop recorder must be disabled when OnChordChange is nil: ok=%v disabled=%v", ok, rec.Disabled)
	}

	// 3. JSON dialog hides Reset modified when OnResetAll is nil.
	host.state.OpenJSONDialog()
	ttDesktop.Frame()
	if _, ok := ttDesktop.AccessByRole(ui.RoleButton, "Reset modified"); ok {
		t.Fatal("JSON dialog must hide Reset modified when OnResetAll is nil")
	}
	host.state.SetJSONOpen(false)
	ttDesktop.Frame()

	// 4. Add dialog opened imperatively with OnAdd == nil: Save disabled and SubmitAdd returns false without mutating state.
	host.state.OpenAddDialog("nav", "Always")
	host.state.SetAddTitle("Read Only Attempt")
	host.state.SetAddError("keep-me")
	ttDesktop.Frame()
	if saveBtn, ok := ttDesktop.AccessByRole(ui.RoleButton, "Add keybinding"); !ok || !saveBtn.Disabled {
		t.Fatalf("Add dialog Save button must be disabled when OnAdd is nil: ok=%v disabled=%v", ok, saveBtn.Disabled)
	}
	if host.state.SubmitAdd(host.data(), nilOpts) {
		t.Fatal("SubmitAdd must return false when OnAdd is nil")
	}
	if !host.state.AddOpen() || host.state.AddError() != "keep-me" || host.state.Query() != "Command Palette" {
		t.Fatalf("SubmitAdd with nil OnAdd mutated dialog/query state: open=%v err=%q query=%q", host.state.AddOpen(), host.state.AddError(), host.state.Query())
	}
}

func TestAddConflictConfirmationRevalidatesHostDataSwap(t *testing.T) {
	host := newTestHost()
	defer host.state.Reset()
	tt := testkit.New(t, host.view(), testkit.WithSize(1000, 800), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.SettleFrames(2)

	clickControl(t, tt, ui.RoleButton, "Add keybinding")
	host.state.SetAddTitle("Workflow: Run Palette")
	tt.Frame()

	// Confirm conflict A (nav.palette, Cmd+K) via Transfer.
	clickControl(t, tt, ui.RoleButton, "Shortcut: Record shortcut")
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	if !host.state.AddRecorder.HasConflict() {
		t.Fatal("expected initial Cmd+K conflict with Command Palette")
	}
	clickControl(t, tt, ui.RoleButton, "Transfer")

	// Before saving, host introduces a NEW conflicting binding B on the same chord & scope.
	host.items = append(host.items, keybindings.Item{
		ID:           "host.new_conflict",
		Group:        "nav",
		Title:        "Host Injected Conflict B",
		DefaultScope: "Always",
		Scope:        "Always",
		Default:      shortcut.NewChord(ui.Cmd, ui.KeyK),
		Chord:        shortcut.NewChord(ui.Cmd, ui.KeyK),
	})
	host.sync()
	tt.Frame()

	clickControl(t, tt, ui.RoleTextField, "Command")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !host.state.AddOpen() || host.addCalls != 0 {
		t.Fatalf("SubmitAdd must reject newly introduced conflict B: open=%v addCalls=%d", host.state.AddOpen(), host.addCalls)
	}
	if !strings.Contains(host.state.AddError(), "Host Injected Conflict B") || !tt.HasText(host.state.AddError()) {
		t.Fatalf("expected visible error naming uncovered conflict B, got %q", host.state.AddError())
	}
}

func TestOpenAddDialogEmptyDefaultsConsistent(t *testing.T) {
	host := newTestHost()
	defer host.state.Reset()
	tt := testkit.New(t, host.view(), testkit.WithSize(1000, 800), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.SettleFrames(2)

	// Open with empty group and scope; effective defaults must fall back to first group ("nav") and first scope ("Always").
	host.state.OpenAddDialog("", "")
	host.state.SetAddTitle("Empty Defaults Binding")
	tt.Frame()

	// Group picker and When picker must show effective first options.
	if !tt.HasText("Navigation") || !tt.HasText("Always") {
		t.Fatal("Add dialog pickers did not display effective first group and scope")
	}

	// Recording Cmd+K (held by nav.palette in Always) must detect a conflict using effective scope "Always".
	clickControl(t, tt, ui.RoleButton, "Shortcut: Record shortcut")
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	if !host.state.AddRecorder.HasConflict() {
		t.Fatal("AddRecorder did not use effective default scope for conflict check")
	}
	clickControl(t, tt, ui.RoleButton, "Keep current")

	// Record a free chord and save; AddRequest must carry effective first group and scope.
	clickControl(t, tt, ui.RoleButton, "Shortcut: Record shortcut")
	tt.Key(ui.Cmd|ui.Alt, ui.Key9)
	tt.Frame()
	clickControl(t, tt, ui.RoleTextField, "Command")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if host.state.AddOpen() || host.addCalls != 1 {
		t.Fatalf("save with empty OpenAddDialog defaults failed: open=%v calls=%d err=%q", host.state.AddOpen(), host.addCalls, host.state.AddError())
	}
	if host.lastAddReq.Group != "nav" || host.lastAddReq.Scope != "Always" {
		t.Fatalf("AddRequest defaults = (group=%q, scope=%q), want (nav, Always)", host.lastAddReq.Group, host.lastAddReq.Scope)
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
	if !keybindings.MatchesQuery(base, "Editor", nil, shortcut.PlatformStandard, "") {
		t.Fatal("MatchesQuery empty query should always match")
	}
	if keybindings.MatchesQuery(base, "Editor", nil, shortcut.PlatformStandard, "nonexistent-token") {
		t.Fatal("MatchesQuery should reject unrelated query")
	}
	if !keybindings.MatchesQuery(base, "Editor", nil, shortcut.PlatformMac, "editorFocus") {
		t.Fatal("MatchesQuery should match Item.Scope")
	}
	unbound := base
	unbound.Chord = shortcut.Chord{}
	if keybindings.MatchesQuery(unbound, "Editor", nil, shortcut.PlatformStandard, "ctrl+s") {
		t.Fatal("MatchesQuery should not match chord query when Item.Chord is zero")
	}
	if got := keybindings.FormatOverridesJSON([]keybindings.Item{base}); got != "[]" {
		t.Fatalf("FormatOverridesJSON unmodified items = %q, want []", got)
	}
}

func TestAddDialogPickersScopeConflictAndCancel(t *testing.T) {
	host := newTestHost()
	defer host.state.Reset()
	tt := testkit.New(t, host.view(), testkit.WithSize(1000, 800), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.SettleFrames(2)

	// Verify State group/scope getters and setters reactively and directly.
	host.state.SetAddGroup("editor")
	host.state.SetAddScope("diffFocus")
	if host.state.AddGroup() != "editor" || host.state.AddScope() != "diffFocus" {
		t.Fatalf("AddGroup/AddScope = (%q,%q), want (editor,diffFocus)", host.state.AddGroup(), host.state.AddScope())
	}

	clickControl(t, tt, ui.RoleButton, "Add keybinding")
	host.state.SetAddTitle("Scoped Command")
	tt.Frame()

	// Pick Group = Terminal via picker.
	clickControl(t, tt, ui.RolePopUpButton, "Group")
	clickControl(t, tt, ui.RoleListItem, "Terminal")
	if host.state.AddGroup() != "terminal" {
		t.Fatalf("Group picker did not update AddGroup: got %q", host.state.AddGroup())
	}

	// Pick When = diffFocus (no conflict yet), record Cmd+F (held in editorFocus & terminalFocus, free in diffFocus).
	clickControl(t, tt, ui.RolePopUpButton, "When")
	clickControl(t, tt, ui.RoleListItem, "diffFocus")
	if host.state.AddScope() != "diffFocus" {
		t.Fatalf("When picker did not adopt diffFocus: got %q", host.state.AddScope())
	}
	clickControl(t, tt, ui.RoleButton, "Shortcut: Record shortcut")
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Frame()
	if host.state.AddRecorder.HasConflict() || !host.state.AddChord().Equal(shortcut.NewChord(ui.Cmd, ui.KeyF)) {
		t.Fatalf("Cmd+F in diffFocus should succeed cleanly: conflict=%v chord=%v", host.state.AddRecorder.HasConflict(), host.state.AddChord())
	}

	// Changing When to editorFocus conflicts with Editor: Find -> rejected and rolled back to diffFocus.
	clickControl(t, tt, ui.RolePopUpButton, "When")
	clickControl(t, tt, ui.RoleListItem, "editorFocus")
	if host.state.AddScope() != "diffFocus" || !strings.Contains(host.state.AddError(), "Editor: Find") {
		t.Fatalf("conflicting scope change in Add dialog must reject and preserve diffFocus: scope=%q err=%q", host.state.AddScope(), host.state.AddError())
	}

	// Start recording then click Cancel -> cancels AddRecorder and closes dialog.
	recLabel := "Shortcut: " + host.state.AddChord().Spoken(shortcut.PlatformAuto)
	clickControl(t, tt, ui.RoleButton, recLabel)
	if !host.state.AddRecorder.Recording() {
		t.Fatal("AddRecorder did not enter recording before Cancel")
	}
	clickControl(t, tt, ui.RoleButton, "Cancel")
	if host.state.AddOpen() || host.state.AddRecorder.Recording() {
		t.Fatalf("Cancel button must close dialog and stop recording: open=%v recording=%v", host.state.AddOpen(), host.state.AddRecorder.Recording())
	}

	// Empty groups/scopes with zero chord submits cleanly.
	var emptySt keybindings.State
	defer emptySt.Reset()
	var gotReq keybindings.AddRequest
	emptyData := keybindings.Data{}
	emptyOpts := keybindings.Options{
		OnAdd: func(req keybindings.AddRequest) error {
			gotReq = req
			return nil
		},
	}
	emptySt.OpenAddDialog("", "")
	emptySt.SetAddTitle("Unbound Action")
	if !emptySt.SubmitAdd(emptyData, emptyOpts) {
		t.Fatalf("SubmitAdd with empty groups/scopes and zero chord failed: err=%q", emptySt.AddError())
	}
	if gotReq.Title != "Unbound Action" || gotReq.Group != "" || gotReq.Scope != "" || !gotReq.Chord.IsZero() {
		t.Fatalf("unexpected AddRequest for unbound action: %+v", gotReq)
	}
}

func TestHeaderResetOptionsFormattingAndStaticScopePill(t *testing.T) {
	// 1. Header "Reset modified" in desktop and narrow layouts invokes OnResetAll and focuses SearchInput.
	for _, tc := range []struct {
		name  string
		width float32
	}{
		{"desktop", 1000},
		{"narrow", 400},
	} {
		t.Run("header-reset/"+tc.name, func(t *testing.T) {
			host := newTestHost()
			defer host.state.Reset()
			host.items[0].Chord = shortcut.NewChord(ui.Cmd, ui.KeyU)
			host.sync()
			tt := testkit.New(t, host.view(), testkit.WithSize(tc.width, 700), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.SettleFrames(2)

			clickControl(t, tt, ui.RoleButton, "Reset modified")
			if host.resetAllCalls != 1 || keybindings.ModifiedCount(host.items) != 0 {
				t.Fatalf("%s header Reset modified failed: calls=%d modified=%d", tc.name, host.resetAllCalls, keybindings.ModifiedCount(host.items))
			}
			if search, ok := tt.AccessByRole(ui.RoleTextField, "Search keybindings"); !ok || !search.Focused {
				t.Fatalf("%s header Reset modified did not focus SearchInput: ok=%v focused=%v", tc.name, ok, search.Focused)
			}
		})
	}

	// 2. HideAddButton, HideJSONButton, FormatJSON, MaxListHeight < 0, and empty Data.Scopes static pill.
	host := newTestHost()
	defer host.state.Reset()
	host.scopes = nil
	for i := range 14 {
		host.items = append(host.items, keybindings.Item{
			ID:           "extra.cmd_" + string(rune('a'+i)),
			Group:        "nav",
			Title:        "Extra Command " + string(rune('A'+i)),
			DefaultScope: "Always",
			Scope:        "Always",
		})
	}
	host.sync()

	var boundedPanel ui.Element
	var boundedState keybindings.State
	defer boundedState.Reset()
	ttBounded := testkit.New(t, func() {
		opts := host.options()
		opts.HideAddButton = true
		opts.HideJSONButton = true
		boundedPanel = keybindings.Panel(&boundedState, host.dataSig, opts)
	}, testkit.WithSize(900, 1400), testkit.WithReduceMotion(true))
	ttBounded.SetLocale("en")
	ttBounded.SettleFrames(2)

	var unboundedPanel ui.Element
	tt := testkit.New(t, func() {
		opts := host.options()
		opts.HideAddButton = true
		opts.HideJSONButton = true
		opts.MaxListHeight = -1
		opts.FormatJSON = func(items []keybindings.Item) string {
			return `[{"custom":"formatted"}]`
		}
		unboundedPanel = keybindings.Panel(&host.state, host.dataSig, opts)
	}, testkit.WithSize(900, 1400), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.SettleFrames(2)

	firstRow := tt.MustAccessByRole(ui.RoleText, "Command Palette").Bounds
	lastRow := tt.MustAccessByRole(ui.RoleText, "Terminal: Find").Bounds
	listSpan := lastRow.Y + lastRow.H - firstRow.Y
	if listSpan <= 520 {
		t.Fatalf("MaxListHeight < 0 list span = %.1f DIP, want > 520 DIP", listSpan)
	}
	if unboundedPanel.Bounds().H <= boundedPanel.Bounds().H+100 {
		t.Fatalf("MaxListHeight < 0 did not lift 520 DIP cap: bounded=%.1f unbounded=%.1f", boundedPanel.Bounds().H, unboundedPanel.Bounds().H)
	}

	if _, ok := tt.AccessByRole(ui.RoleButton, "Add keybinding"); ok {
		t.Fatal("HideAddButton did not hide toolbar Add button")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Open keybindings JSON"); ok {
		t.Fatal("HideJSONButton did not hide toolbar JSON button")
	}
	if _, ok := tt.AccessByRole(ui.RolePopUpButton, "Command Palette When"); ok {
		t.Fatal("empty Data.Scopes should render static scope pill rather than popup selector")
	}
	if !tt.HasText("Always") {
		t.Fatal("empty Data.Scopes missing static scope text pill")
	}

	host.state.OpenJSONDialog()
	tt.SettleFrames(2)
	if !tt.HasText(`[{"custom":"formatted"}]`) {
		t.Fatal("custom Options.FormatJSON output not rendered in JSON dialog")
	}
}

func TestResetAllReleaseAfterReplacement(t *testing.T) {
	for _, entry := range []string{"toolbar", "dialog"} {
		t.Run(entry, func(t *testing.T) {
			host := newTestHost()
			defer host.state.Reset()
			host.items[0].Chord = shortcut.NewChord(ui.Cmd, ui.KeyU)
			host.sync()
			h := testkit.New(t, host.view(), testkit.WithSize(1000, 800), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(2)
			if entry == "dialog" {
				clickControl(t, h, ui.RoleButton, "Open keybindings JSON")
			}
			p := h.MustAccessByRole(ui.RoleButton, "Reset modified").Bounds.Center()
			h.Press(p, 0)
			host.items[0].Chord = shortcut.NewChord(ui.Cmd, ui.KeyL)
			host.sync()
			h.Frame()
			h.Release(p)
			if host.resetAllCalls != 0 {
				t.Fatal("reset applied to replacement")
			}
			h.Press(p, 0)
			host.sync()
			h.Frame()
			h.Release(p)
			if host.resetAllCalls != 1 {
				t.Fatal("equivalent publication blocked reset")
			}
		})
	}
}

func TestAddActionsStayWithPressedDraft(t *testing.T) {
	for _, label := range []string{"Add keybinding", "Cancel", "Clear shortcut"} {
		t.Run(label, func(t *testing.T) {
			host := newTestHost()
			st := &host.state
			h := panelHarness(t, host)
			st.OpenAddDialog("nav", "Always")
			st.SetAddTitle("First")
			st.SetAddChord(shortcut.NewChord(ui.Ctrl, ui.Key9))
			h.SettleFrames(2)
			p := h.MustAccessByRole(ui.RoleButton, label).Bounds.Center()
			h.Press(p, 0)
			if label != "Clear shortcut" {
				st.OpenAddDialog("nav", "Always")
				st.SetAddTitle("Second")
			}
			next := shortcut.NewChord(ui.Ctrl, ui.Key8)
			st.SetAddChord(next)
			h.Frame()
			h.Release(p)
			h.Frame()
			if host.addCalls != 0 || !st.AddOpen() || st.AddChord() != next {
				t.Fatalf("calls %d, open %v, chord %v", host.addCalls, st.AddOpen(), st.AddChord())
			}
		})
	}
}

func TestSubmitAddPreservesNextDraft(t *testing.T) {
	for _, err := range []error{nil, errors.New("failed")} {
		host := newTestHost()
		st := &host.state
		st.OpenAddDialog("nav", "Always")
		st.SetAddTitle("First")
		o := host.options()
		o.OnAdd = func(keybindings.AddRequest) error {
			st.Reset()
			st.SetQuery("Next")
			st.OpenAddDialog("nav", "Always")
			st.SetAddTitle("Second")
			return err
		}
		if st.SubmitAdd(host.data(), o) != (err == nil) || !st.AddOpen() || st.Query() != "Next" || st.AddError() != "" {
			t.Errorf("open %v, query %q, error %q", st.AddOpen(), st.Query(), st.AddError())
		}
	}
}

func TestFormatterCannotRetargetReset(t *testing.T) {
	host := newTestHost()
	host.items[0].Chord = shortcut.NewChord(ui.Cmd, ui.KeyU)
	host.sync()
	o := host.options()
	o.FormatJSON = func(items []keybindings.Item) string { items[0], items[1] = items[1], items[0]; return "[]" }
	h := testkit.New(t, func() { keybindings.Panel(&host.state, host.dataSig, o) }, testkit.WithSize(1000, 800), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	host.state.OpenJSONDialog()
	h.SettleFrames(2)
	host.state.SetJSONOpen(false)
	h.SettleFrames(2)
	clickControl(t, h, ui.RoleButton, "Reset shortcut")
	if host.items[0].Chord != host.items[0].Default {
		t.Error("reset missed original row")
	}
}

func TestSubmitAddOncePerCallback(t *testing.T) {
	host := newTestHost()
	st := &host.state
	st.OpenAddDialog("nav", "Always")
	st.SetAddTitle("First")
	o := host.options()
	calls := 0
	o.OnAdd = func(keybindings.AddRequest) error {
		calls++
		if calls == 1 {
			st.SubmitAdd(host.data(), o)
		}
		return nil
	}
	if !st.SubmitAdd(host.data(), o) || calls != 1 {
		t.Errorf("calls %d", calls)
	}
}

func TestAddActionsCommitComposingTitle(t *testing.T) {
	for _, label := range []string{"Cancel", "Clear shortcut"} {
		t.Run(label, func(t *testing.T) {
			host := newTestHost()
			h := panelHarness(t, host)
			st := &host.state
			st.OpenAddDialog("nav", "Always")
			st.SetAddChord(shortcut.NewChord(ui.Ctrl, ui.Key9))
			h.SettleFrames(2)
			clickControl(t, h, ui.RoleTextField, "Command")
			h.Compose("zhong", 5)
			if st.AddTitle() != "" {
				t.Fatal("preedit already committed")
			}
			clickControl(t, h, ui.RoleButton, label)
			if label == "Cancel" {
				if st.AddOpen() {
					t.Error("first click did not cancel")
				}
			} else if !st.AddOpen() || !st.AddChord().IsZero() || st.AddTitle() != "zhong" {
				t.Errorf("open %v, chord %v, title %q", st.AddOpen(), st.AddChord(), st.AddTitle())
			}
		})
	}
}

func TestCustomResetIgnoresUnusedDefaults(t *testing.T) {
	host := newTestHost()
	defer host.state.Reset()
	host.items[0].Custom = true
	host.sync()
	h := panelHarness(t, host)
	p := h.MustAccessByRole(ui.RoleButton, "Reset modified").Bounds.Center()
	h.Press(p, 0)
	host.items[0].DefaultScope = ""
	host.items[0].Default = shortcut.Chord{}
	host.sync()
	h.Frame()
	h.Release(p)
	if host.resetAllCalls != 1 {
		t.Error("normalization blocked deletion")
	}
}

func TestExplicitEmptyScopeSignal(t *testing.T) {
	host := newTestHost()
	defer host.state.Reset()
	host.state.OpenAddDialog("nav", "")
	host.state.SetAddTitle("Action")
	scope := host.state.AddScopeSignal()
	scope.Set("editorFocus")
	scope.Set("")
	if !host.state.SubmitAdd(host.data(), host.options()) || host.lastAddReq.Scope != "" {
		t.Errorf("submitted scope=%q", host.lastAddReq.Scope)
	}
}

func TestAddNormalizedTitleError(t *testing.T) {
	var st keybindings.State
	st.OpenAddDialog("", "")
	st.SetAddTitle("  Build  ")
	o := keybindings.Options{
		OnAdd: func(r keybindings.AddRequest) error {
			st.SetAddTitle(r.Title)
			return errors.New("duplicate title")
		},
	}
	if st.SubmitAdd(keybindings.Data{}, o) ||
		!st.AddOpen() ||
		st.AddTitle() != "Build" ||
		st.AddError() != "duplicate title" {
		t.Fatalf("open=%v title=%q error=%q",
			st.AddOpen(), st.AddTitle(), st.AddError())
	}
}
