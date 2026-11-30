package shortcut_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestKeycapSlotsStayStableAcrossGlyphsAndPresses(t *testing.T) {
	for _, size := range []shortcut.CapSize{shortcut.CapSmall, shortcut.CapMedium} {
		labels := []string{"H", "I", "N", "W", "⇧", "⌘", "Ctrl", "Space"}
		handles := make([]ui.Handle, len(labels))
		bounds := make([]ui.Rect, len(labels))
		pressed := false
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Row(c).Gap(4).Children(func() {
				for i, label := range labels {
					c.Key(label)
					shortcut.Kbd(c, label, shortcut.KbdOptions{Size: size, Pressed: pressed}).Bind(&handles[i])
					bounds[i] = handles[i].Bounds(c)
				}
			})
		}, 480, 80)
		tt.Frame()
		wantW, wantH := float32(28), float32(24)
		if size == shortcut.CapSmall {
			wantW, wantH = 18, 18
		}
		if bounds[0].W != wantW || bounds[0].H != wantH {
			t.Fatalf("size %v keycap dimensions = %+v, want %v × %v", size, bounds[0], wantW, wantH)
		}
		initial := slices.Clone(bounds)
		pressed = true
		tt.Frame()
		tt.Frame()
		for i, rect := range bounds {
			if rect.W <= 0 || rect.H <= 0 || rect.W != initial[i].W || rect.H != initial[i].H {
				t.Fatalf("size %v key %s moved on press: before=%+v after=%+v", size, labels[i], initial[i], rect)
			}
			if i < 6 && rect.W != bounds[0].W {
				t.Fatalf("size %v key %s has inconsistent width: %v vs %v", size, labels[i], rect.W, bounds[0].W)
			}
			if i >= 6 && rect.W <= bounds[0].W {
				t.Fatalf("size %v named key %s did not expand: %+v", size, labels[i], rect)
			}
		}
	}
}

func TestChordParseFormatSpokenAndReserved(t *testing.T) {
	empty, ok := shortcut.ParseChord("   ")
	if !ok || !empty.IsZero() || empty.String() != "" {
		t.Fatalf("expected empty chord, got %+v ok=%v", empty, ok)
	}

	std, ok := shortcut.ParseChordFor("mod+shift+f", shortcut.PlatformStandard)
	if !ok || std.Modifiers != (shortcut.PrimaryModifier(shortcut.PlatformStandard)|ui.Shift) || std.Key != ui.KeyF {
		t.Fatalf("unexpected standard mod chord: %+v ok=%v", std, ok)
	}
	if !slices.Equal(std.Parts(shortcut.PlatformStandard), []string{"Ctrl", "Shift", "F"}) {
		t.Fatalf("unexpected standard parts: %v", std.Parts(shortcut.PlatformStandard))
	}
	if got := std.Format(shortcut.PlatformStandard); got != "Ctrl+Shift+F" {
		t.Fatalf("unexpected standard format: %q", got)
	}
	if got := std.Spoken(shortcut.PlatformStandard); got != "Control + Shift + F" {
		t.Fatalf("unexpected standard spoken: %q", got)
	}

	mac, ok := shortcut.ParseChordFor("mod+alt+shift+k", shortcut.PlatformMac)
	if !ok || mac.Modifiers != (shortcut.PrimaryModifier(shortcut.PlatformMac)|ui.Alt|ui.Shift) || mac.Key != ui.KeyK {
		t.Fatalf("unexpected mac mod chord: %+v ok=%v", mac, ok)
	}
	if !slices.Equal(mac.Parts(shortcut.PlatformMac), []string{"⌥", "⇧", "⌘", "K"}) {
		t.Fatalf("unexpected mac parts: %v", mac.Parts(shortcut.PlatformMac))
	}
	if got := mac.Format(shortcut.PlatformMac); got != "⌥⇧⌘K" {
		t.Fatalf("unexpected mac format: %q", got)
	}
	for _, glyphs := range []string{"⌘⇧P", "⌘+⇧P", "⌘+⇧+P"} {
		want := shortcut.NewChord(shortcut.PrimaryModifier(shortcut.PlatformMac)|ui.Shift, ui.KeyP)
		if got, ok := shortcut.ParseChordFor(glyphs, shortcut.PlatformMac); !ok || !got.Equal(want) {
			t.Errorf("ParseChordFor(%q, PlatformMac) = %v, %v; want %v", glyphs, got, ok, want)
		}
	}
	if got := mac.Spoken(shortcut.PlatformMac); got != "Option + Shift + Command + K" {
		t.Fatalf("unexpected mac spoken: %q", got)
	}

	roundTrip, ok := shortcut.ParseChordFor(std.String(), shortcut.PlatformStandard)
	if !ok || !roundTrip.Equal(std) {
		t.Fatalf("canonical round-trip failed: %q -> %+v", std.String(), roundTrip)
	}

	// Plain Tab and Shift+Tab are focus navigation, never recordable chords; Ctrl+Tab is allowed.
	if _, ok := shortcut.ParseChordFor("Tab", shortcut.PlatformStandard); ok {
		t.Fatal("bare Tab should not parse as a shortcut chord")
	}
	if _, ok := shortcut.ParseChordFor("Shift+Tab", shortcut.PlatformStandard); ok {
		t.Fatal("Shift+Tab should not parse as a shortcut chord")
	}
	if ctrlTab, ok := shortcut.ParseChordFor("Ctrl+Tab", shortcut.PlatformStandard); !ok || ctrlTab.Key != ui.KeyTab {
		t.Fatalf("Ctrl+Tab should parse as a valid chord: %+v ok=%v", ctrlTab, ok)
	}
	if unknownTab := shortcut.NewChord(ui.Modifiers(1<<7), ui.KeyTab); unknownTab != (shortcut.Chord{}) {
		t.Errorf("Tab with only an unknown modifier normalized to %#v; want zero Chord", unknownTab)
	}

	for _, bad := range []string{"Ctrl+", "Ctrl+Ctrl+K", "UnknownKey", "Ctrl+K+P"} {
		if _, ok := shortcut.ParseChordFor(bad, shortcut.PlatformStandard); ok {
			t.Fatalf("malformed chord %q unexpectedly succeeded", bad)
		}
	}

	altTab := shortcut.NewChord(ui.Alt, ui.KeyTab)
	if got := altTab.Reserved(shortcut.PlatformStandard); got != shortcut.ReservedSystem {
		t.Fatalf("Alt+Tab expected ReservedSystem, got %v", got)
	}
	ctrlW := shortcut.NewChord(ui.Ctrl, ui.KeyW)
	if got := ctrlW.Reserved(shortcut.PlatformStandard); got != shortcut.ReservedBrowser {
		t.Fatalf("Ctrl+W expected ReservedBrowser, got %v", got)
	}
	ctrlK := shortcut.NewChord(ui.Ctrl, ui.KeyK)
	if got := ctrlK.Reserved(shortcut.PlatformStandard); got != shortcut.ReservedNone {
		t.Fatalf("Ctrl+K expected ReservedNone, got %v", got)
	}
}

func TestEventChordPhysicalFallbackAndIMENonInterference(t *testing.T) {
	ev := ui.InputEvent{
		Kind:        ui.InputKeyDown,
		Mods:        ui.Ctrl | ui.Alt,
		Key:         ui.KeyUnknown,
		PhysicalKey: ui.KeyS,
	}
	target := shortcut.NewChord(ui.Ctrl|ui.Alt, ui.KeyS)
	if !shortcut.MatchEvent(ev, target) {
		t.Fatal("expected PhysicalKey fallback to match Ctrl+Alt+S")
	}

	codeEv := ui.InputEvent{
		Kind: ui.InputKeyDown,
		Mods: ui.Ctrl,
		Code: ui.CodeKeyP,
	}
	if !shortcut.MatchEvent(codeEv, shortcut.NewChord(ui.Ctrl, ui.KeyP)) {
		t.Fatal("expected USB HID Code fallback to match Ctrl+P")
	}

	codeEv.Repeat = true
	if _, ok := shortcut.EventChord(codeEv); ok {
		t.Fatal("repeated raw key produced a chord")
	}
	codeEv.Kind, codeEv.Repeat = ui.InputKeyUp, false
	if _, ok := shortcut.EventChord(codeEv); ok {
		t.Fatal("raw key release produced a chord")
	}

	if shortcut.MatchEvent(ui.InputEvent{Kind: ui.InputKeyDown, Mods: ui.Ctrl, Key: ui.KeyP, Repeat: true}, shortcut.NewChord(ui.Ctrl, ui.KeyP)) {
		t.Fatal("repeated key event should not match")
	}
	if _, ok := shortcut.EventChord(ui.InputEvent{Kind: ui.InputText, Text: "k"}); ok {
		t.Fatal("InputText must never produce a shortcut chord")
	}
	if _, ok := shortcut.EventChord(ui.InputEvent{Kind: ui.InputCompose, Text: "nihao"}); ok {
		t.Fatal("InputCompose must never produce a shortcut chord")
	}
}

func TestKeysAndKbdAccessibilityAndLocalization(t *testing.T) {
	chord := shortcut.NewChord(ui.Ctrl|ui.Shift, ui.KeyP)
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Gap(8).Children(func() {
			shortcut.Kbd(c, "⇧", shortcut.KbdOptions{SpokenLabel: "Shift"})
			shortcut.Keys(c, chord, shortcut.KeysOptions{Platform: shortcut.PlatformStandard})
			shortcut.Keys(c, shortcut.Chord{}, shortcut.KeysOptions{ShowEmpty: true})
		})
	}, 480, 240)
	tt.SetLocale("en")

	if _, ok := tt.AccessByRole(ui.RoleGroup, "Shift"); !ok {
		t.Fatal("expected single Kbd spoken label Shift")
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Control + Shift + P"); !ok {
		t.Fatal("expected Keys spoken group label Control + Shift + P")
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Unassigned"); !ok {
		t.Fatal("expected unassigned Keys fallback label")
	}
}

func TestRecorderCaptureSuppressesWindowAndOverlayShortcutsAndRestoresAfter(t *testing.T) {
	bound := shortcut.NewChord(ui.Ctrl, ui.KeyB)
	var state shortcut.RecorderState
	windowShortcutHits := 0
	overlayEscapeHits := 0
	var changes []shortcut.ChangeDetail

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		c.OnWindowShortcut(ui.Ctrl, ui.KeyK, func() {
			windowShortcutHits++
		})
		panel := ui.Column(c).Padding(16).Gap(12)
		if panel.OverlayShortcut(0, ui.KeyEscape) {
			overlayEscapeHits++
		}
		panel.Children(func() {
			c.Key("rec")
			shortcut.Recorder(c, &bound, &state, shortcut.RecorderOptions{
				BindingID:    "nav.palette",
				Label:        "Command Palette",
				Platform:     shortcut.PlatformStandard,
				Clearable:    true,
				HasReset:     true,
				ResetValue:   shortcut.NewChord(ui.Ctrl, ui.KeyB),
				ReduceMotion: true,
				OnChange: func(d shortcut.ChangeDetail) {
					changes = append(changes, d)
				},
			})
			c.Key("other")
			button.Button(c, "Other Action", button.Options{})
		})
	}, 640, 320)
	tt.SetLocale("en")

	// Before recording, window shortcut Ctrl+K fires normally.
	tt.Key(ui.Ctrl, ui.KeyK)
	if windowShortcutHits != 1 {
		t.Fatalf("expected window shortcut before recording, got %d", windowShortcutHits)
	}

	// Click recorder to start capture, then immediately press Ctrl+K.
	recBtn, ok := tt.AccessByRole(ui.RoleButton, "Command Palette: Control + B")
	if !ok {
		t.Fatal("could not find recorder trigger button")
	}
	tt.ClickAt(recBtn.Bounds.X+recBtn.Bounds.W/2, recBtn.Bounds.Y+recBtn.Bounds.H/2)
	if !state.Recording() {
		t.Fatal("recorder did not enter recording state on click")
	}

	tt.Key(ui.Ctrl, ui.KeyK)
	if windowShortcutHits != 1 {
		t.Fatalf("window shortcut leaked during active recording: hits=%d", windowShortcutHits)
	}
	if state.Recording() {
		t.Fatal("recorder should finish capture after recording Ctrl+K")
	}
	if !bound.Equal(shortcut.NewChord(ui.Ctrl, ui.KeyK)) {
		t.Fatalf("expected bound chord Ctrl+K, got %v", bound)
	}
	if len(changes) != 1 || changes[0].Reason != shortcut.ChangeRecorded || changes[0].ID != "nav.palette" {
		t.Fatalf("unexpected change detail: %+v", changes)
	}

	// Start recording again, then press Escape: must cancel without changing bound or firing overlay Escape.
	recBtn, ok = tt.AccessByRole(ui.RoleButton, "Command Palette: Control + K")
	if !ok {
		t.Fatal("could not find updated recorder trigger button")
	}
	tt.ClickAt(recBtn.Bounds.X+recBtn.Bounds.W/2, recBtn.Bounds.Y+recBtn.Bounds.H/2)
	if !state.Recording() {
		t.Fatal("recorder did not enter recording state")
	}
	tt.KeyDown(ui.KeyEscape)
	if state.Recording() {
		t.Fatal("Escape did not cancel recording")
	}
	if overlayEscapeHits != 0 {
		t.Fatalf("Escape while recording leaked to enclosing overlay: %d", overlayEscapeHits)
	}
	if !bound.Equal(shortcut.NewChord(ui.Ctrl, ui.KeyK)) {
		t.Fatalf("Escape modified bound value: %v", bound)
	}
	tt.KeyRepeat(0, ui.KeyEscape)
	if overlayEscapeHits != 0 {
		t.Fatalf("holding the same Escape press dismissed the enclosing overlay: %d", overlayEscapeHits)
	}
	tt.KeyUp(ui.KeyEscape)

	// After recording ends, window shortcut Ctrl+K fires again and overlay Escape works again.
	tt.Key(ui.Ctrl, ui.KeyK)
	if windowShortcutHits != 2 {
		t.Fatalf("window shortcut did not resume after recording ended: %d", windowShortcutHits)
	}
	tt.Key(0, ui.KeyEscape)
	if overlayEscapeHits != 1 {
		t.Fatalf("overlay Escape did not resume after recording ended: %d", overlayEscapeHits)
	}
}

func TestRecorderTabBlurModifierClearAndReset(t *testing.T) {
	defaultChord := shortcut.NewChord(ui.Ctrl, ui.KeyP)
	bound := defaultChord
	var state shortcut.RecorderState
	disabled := false
	mounted := true

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(16).Gap(12).Children(func() {
			if mounted {
				c.Key("rec")
				shortcut.Recorder(c, &bound, &state, shortcut.RecorderOptions{
					BindingID:  "file.picker",
					Label:      "File Picker",
					Platform:   shortcut.PlatformStandard,
					Clearable:  true,
					HasReset:   true,
					ResetValue: defaultChord,
					Disabled:   disabled,
				})
			}
			c.Key("next")
			button.Button(c, "Next Control", button.Options{})
		})
	}, 640, 320)
	tt.SetLocale("en")

	trigger, ok := tt.AccessByRole(ui.RoleButton, "File Picker: Control + P")
	if !ok {
		t.Fatal("missing File Picker recorder")
	}
	tt.ClickAt(trigger.Bounds.X+16, trigger.Bounds.Y+12)
	if !state.Recording() {
		t.Fatal("expected recording")
	}

	// Bare letter 'k' when AllowSingleKey is false stays in recording and shows modifier guidance.
	tt.Key(0, ui.KeyK)
	if !state.Recording() || state.Notice() != shortcut.NoticeModifierRequired || !bound.Equal(defaultChord) {
		t.Fatalf("bare letter should require modifier: recording=%v notice=%v bound=%v", state.Recording(), state.Notice(), bound)
	}

	// Function key F5 commits without requiring a modifier.
	tt.Key(0, ui.KeyF5)
	if state.Recording() || !bound.Equal(shortcut.NewChord(0, ui.KeyF5)) {
		t.Fatalf("F5 should commit without modifier: recording=%v bound=%v", state.Recording(), bound)
	}

	// Re-enter recording and press Tab: cancels recording without recording Tab and moves focus away.
	trigger, ok = tt.AccessByRole(ui.RoleButton, "File Picker: F5")
	if !ok {
		t.Fatal("missing File Picker F5 trigger")
	}
	tt.ClickAt(trigger.Bounds.X+16, trigger.Bounds.Y+12)
	if !state.Recording() {
		t.Fatal("expected recording before Tab")
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if state.Recording() || !bound.Equal(shortcut.NewChord(0, ui.KeyF5)) {
		t.Fatalf("Tab should cancel recording and preserve F5: recording=%v bound=%v", state.Recording(), bound)
	}

	// Clear button clears directly to unassigned.
	if err := tt.Click("Clear shortcut"); err != nil {
		t.Fatalf("click clear failed: %v", err)
	}
	if !bound.IsZero() {
		t.Fatalf("expected unassigned after Clear, got %v", bound)
	}

	// Reset button restores defaultChord directly.
	if err := tt.Click("Reset shortcut"); err != nil {
		t.Fatalf("click reset failed: %v", err)
	}
	if !bound.Equal(defaultChord) {
		t.Fatalf("expected ResetValue %v, got %v", defaultChord, bound)
	}

	// Disabling while recording immediately cancels capture.
	trigger, _ = tt.AccessByRole(ui.RoleButton, "File Picker: Control + P")
	tt.ClickAt(trigger.Bounds.X+16, trigger.Bounds.Y+12)
	if !state.Recording() {
		t.Fatal("expected recording before disable")
	}
	disabled = true
	tt.Frame()
	if state.Recording() {
		t.Fatal("disabling control must cancel active recording")
	}

	// Unmounting and remounting without focus must not stay in recording mode.
	disabled = false
	tt.Frame()
	trigger, _ = tt.AccessByRole(ui.RoleButton, "File Picker: Control + P")
	tt.ClickAt(trigger.Bounds.X+16, trigger.Bounds.Y+12)
	if !state.Recording() {
		t.Fatal("expected recording before unmount")
	}
	mounted = false
	tt.Frame()
	mounted = true
	tt.Frame()
	if state.Recording() {
		t.Fatal("remounting unfocused recorder must cancel stale recording")
	}
}

func TestRecorderScopeAwareConflictsDoNotSilentlyUnbindOthers(t *testing.T) {
	editorFind := shortcut.NewChord(ui.Ctrl, ui.KeyF)
	terminalFind := shortcut.NewChord(ui.Ctrl, ui.KeyR)
	globalSearch := shortcut.NewChord(ui.Ctrl|ui.Shift, ui.KeyF)

	var terminalState, editorState shortcut.RecorderState
	var lastChange shortcut.ChangeDetail

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		bindings := []shortcut.Binding{
			{ID: "editor.find", Label: "Editor: Find", Scope: "editorFocus", Chord: editorFind},
			{ID: "terminal.find", Label: "Terminal: Find", Scope: "terminalFocus", Chord: terminalFind},
			{ID: "global.search", Label: "Global Search", Scope: "Always", Chord: globalSearch},
		}
		ui.Column(c).Padding(16).Gap(12).Children(func() {
			c.Key("terminal")
			shortcut.Recorder(c, &terminalFind, &terminalState, shortcut.RecorderOptions{
				BindingID: "terminal.find",
				Label:     "Terminal: Find",
				Scope:     "terminalFocus",
				Platform:  shortcut.PlatformStandard,
				Bindings:  bindings,
				OnChange:  func(d shortcut.ChangeDetail) { lastChange = d },
			})
			c.Key("editor")
			shortcut.Recorder(c, &editorFind, &editorState, shortcut.RecorderOptions{
				BindingID: "editor.find",
				Label:     "Editor: Find",
				Scope:     "editorFocus",
				Platform:  shortcut.PlatformStandard,
				Bindings:  bindings,
				OnChange:  func(d shortcut.ChangeDetail) { lastChange = d },
			})
		})
	}, 720, 420)
	tt.SetLocale("en")

	// 1. Disjoint scopes ("terminalFocus" vs "editorFocus"): recording Ctrl+F on terminalFind succeeds without conflict!
	termBtn, ok := tt.AccessByRole(ui.RoleButton, "Terminal: Find: Control + R")
	if !ok {
		t.Fatal("missing terminal recorder")
	}
	tt.ClickAt(termBtn.Bounds.X+16, termBtn.Bounds.Y+12)
	tt.Key(ui.Ctrl, ui.KeyF)
	if terminalState.HasConflict() || !terminalFind.Equal(shortcut.NewChord(ui.Ctrl, ui.KeyF)) {
		t.Fatalf("disjoint scope should allow identical shortcut without conflict: conflict=%v chord=%v", terminalState.HasConflict(), terminalFind)
	}

	// 2. Overlapping global scope ("editorFocus" vs "Always" Ctrl+Shift+F): holds candidate in conflict state!
	edBtn, ok := tt.AccessByRole(ui.RoleButton, "Editor: Find: Control + F")
	if !ok {
		t.Fatal("missing editor recorder")
	}
	tt.ClickAt(edBtn.Bounds.X+16, edBtn.Bounds.Y+12)
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyF)
	if !editorState.HasConflict() {
		t.Fatal("expected conflict against Always-scoped Global Search")
	}
	if !editorFind.Equal(shortcut.NewChord(ui.Ctrl, ui.KeyF)) {
		t.Fatalf("bound value changed before conflict confirmation: %v", editorFind)
	}
	if !tt.HasText("Already used by Global Search") {
		t.Fatal("expected inline conflict message naming Global Search")
	}

	// Keep current preserves original value.
	if err := tt.Click("Keep current"); err != nil {
		t.Fatalf("click Keep current failed: %v", err)
	}
	if editorState.HasConflict() || !editorFind.Equal(shortcut.NewChord(ui.Ctrl, ui.KeyF)) {
		t.Fatal("Keep current did not discard conflict candidate cleanly")
	}

	// Record conflicting chord again and click "Use anyway": adopts candidate and reports Conflict without mutating globalSearch!
	edBtn, _ = tt.AccessByRole(ui.RoleButton, "Editor: Find: Control + F")
	tt.ClickAt(edBtn.Bounds.X+16, edBtn.Bounds.Y+12)
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyF)
	if err := tt.Click("Use anyway"); err != nil {
		t.Fatalf("click Use anyway failed: %v", err)
	}
	if editorState.HasConflict() || !editorFind.Equal(shortcut.NewChord(ui.Ctrl|ui.Shift, ui.KeyF)) {
		t.Fatalf("Use anyway did not commit candidate: %v", editorFind)
	}
	if !globalSearch.Equal(shortcut.NewChord(ui.Ctrl|ui.Shift, ui.KeyF)) {
		t.Fatal("Recorder must never silently mutate other host bindings")
	}
	if lastChange.Reason != shortcut.ChangeUseAnyway || lastChange.Conflict == nil || !strings.EqualFold(lastChange.Conflict.ID, "global.search") {
		t.Fatalf("expected ChangeUseAnyway with conflict metadata, got %+v", lastChange)
	}
}

func TestRecorderConflictEscapeIsolationAndRowFooterBanner(t *testing.T) {
	diffChord := shortcut.NewChord(ui.Ctrl, ui.KeyD)
	closeChord := shortcut.NewChord(ui.Ctrl, ui.KeyW)
	var diffState shortcut.RecorderState
	var overlayDismissed bool
	var titleRect ui.Rect

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		c.OnWindowShortcut(0, ui.KeyEscape, func() { overlayDismissed = true })
		bindings := []shortcut.Binding{
			{ID: "nav.diff", Label: "Diff Panel: Toggle", Scope: "rightPanelOpen && !terminalFocus", Chord: diffChord},
			{ID: "thread.close", Label: "Close Thread / Archive Session", Scope: "Always", Chord: closeChord},
		}
		recOpts := shortcut.RecorderOptions{
			BindingID:          "nav.diff",
			Label:              "Diff Panel: Toggle",
			Scope:              "rightPanelOpen && !terminalFocus",
			Platform:           shortcut.PlatformStandard,
			Compact:            true,
			AutoHideActions:    true,
			HideConflictBanner: true,
			Clearable:          true,
			Bindings:           bindings,
		}
		ui.Column(c).Width(520).Padding(16).Gap(8).Children(func() {
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(16).Children(func() {
				titleEl := ui.Text(c, "Diff Panel: Toggle")
				titleRect = titleEl.Bounds()
				c.Key("rec")
				shortcut.Recorder(c, &diffChord, &diffState, recOpts)
			})
			shortcut.ConflictBanner(c, &diffChord, &diffState, recOpts)
		})
	}, 560, 260)
	tt.SetLocale("en")
	tt.Frame()

	initialTitleW := titleRect.W
	trig, ok := tt.AccessByRole(ui.RoleButton, "Diff Panel: Toggle: Control + D")
	if !ok {
		t.Fatal("missing Diff Panel recorder trigger")
	}
	initialRight := trig.Bounds.X + trig.Bounds.W

	// Record conflicting Ctrl+W: long English conflict notice renders in ConflictBanner footer without crushing title or shifting trigger!
	tt.ClickAt(trig.Bounds.X+8, trig.Bounds.Y+8)
	tt.Key(ui.Ctrl, ui.KeyW)
	if !diffState.HasConflict() {
		t.Fatal("expected conflict against Close Thread / Archive Session")
	}
	if !tt.HasText("Already used by Close Thread / Archive Session") {
		t.Fatal("expected ConflictBanner footer text")
	}
	trigAfter, _ := tt.AccessByRole(ui.RoleButton, "Diff Panel: Toggle: Control + D")
	if titleRect.W < initialTitleW-1 {
		t.Fatalf("row footer conflict banner crushed command title width from %v to %v", initialTitleW, titleRect.W)
	}
	if trigAfter.Bounds.X+trigAfter.Bounds.W != initialRight {
		t.Fatalf("row footer conflict banner shifted trigger right edge from %v to %v", initialRight, trigAfter.Bounds.X+trigAfter.Bounds.W)
	}

	// Pressing Escape while trigger still holds focus dismisses the conflict candidate without firing outer window shortcut!
	tt.Key(0, ui.KeyEscape)
	if diffState.HasConflict() {
		t.Fatal("expected Escape on focused trigger to dismiss conflict candidate")
	}
	if overlayDismissed {
		t.Fatal("Escape dismissing conflict must not leak to outer window shortcut")
	}

	// Narrow 280px container: ConflictBanner must wrap action buttons underneath so conflict text uses full width (>= 220px).
	narrowChord := shortcut.NewChord(ui.Ctrl, ui.KeyD)
	var narrowState shortcut.RecorderState
	narrowTester := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		opts := shortcut.RecorderOptions{
			BindingID:          "nav.diff",
			Label:              "Diff Panel: Toggle",
			Scope:              "rightPanelOpen && !terminalFocus",
			Platform:           shortcut.PlatformStandard,
			Compact:            true,
			HideConflictBanner: true,
			HideActionButtons:  true,
			Clearable:          true,
			Bindings: []shortcut.Binding{
				{ID: "nav.diff", Label: "Diff Panel: Toggle", Scope: "rightPanelOpen && !terminalFocus", Chord: narrowChord},
				{ID: "thread.close", Label: "Close Thread / Archive Session", Scope: "Always", Chord: closeChord},
			},
		}
		ui.Column(c).Width(280).Padding(8).Gap(8).Children(func() {
			c.Key("rec")
			shortcut.Recorder(c, &narrowChord, &narrowState, opts)
			shortcut.ConflictBanner(c, &narrowChord, &narrowState, opts)
		})
	}, 300, 260)
	narrowTester.SetLocale("en")
	narrowTester.Frame()

	ntrig, _ := narrowTester.AccessByRole(ui.RoleButton, "Diff Panel: Toggle: Control + D")
	narrowTester.ClickAt(ntrig.Bounds.X+8, ntrig.Bounds.Y+8)
	narrowTester.Key(ui.Ctrl, ui.KeyW)
	useBtn, ok := narrowTester.AccessByRole(ui.RoleButton, "Use anyway")
	if !ok {
		t.Fatal("missing Use anyway button in narrow ConflictBanner")
	}
	if useBtn.Bounds.X > 80 {
		t.Fatalf("expected narrow 280px ConflictBanner to wrap Use anyway to next row (X <= 80), got X=%v", useBtn.Bounds.X)
	}
}

func TestRecorderCompactAutoHideActionsKeepsRightEdgeFlush(t *testing.T) {
	rowA := shortcut.NewChord(ui.Ctrl, ui.KeyK)
	rowB := shortcut.NewChord(ui.Ctrl, ui.KeyR)
	defaultB := shortcut.NewChord(ui.Ctrl, ui.KeyF)
	var stateA, stateB shortcut.RecorderState

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Width(420).Padding(16).Gap(8).Children(func() {
			c.Key("a")
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "Command Palette")
				shortcut.Recorder(c, &rowA, &stateA, shortcut.RecorderOptions{
					BindingID:       "a",
					Label:           "Command Palette",
					Platform:        shortcut.PlatformStandard,
					Compact:         true,
					AutoHideActions: true,
					Clearable:       true,
					HasReset:        true,
					ResetValue:      shortcut.NewChord(ui.Ctrl, ui.KeyK),
				})
			})
			c.Key("b")
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "Editor Find")
				shortcut.Recorder(c, &rowB, &stateB, shortcut.RecorderOptions{
					BindingID:       "b",
					Label:           "Editor Find",
					Platform:        shortcut.PlatformStandard,
					Compact:         true,
					AutoHideActions: true,
					Clearable:       true,
					HasReset:        true,
					ResetValue:      defaultB,
				})
			})
		})
	}, 460, 260)
	tt.SetLocale("en")

	trigA, ok := tt.AccessByRole(ui.RoleButton, "Command Palette: Control + K")
	if !ok {
		t.Fatal("missing row A trigger")
	}
	trigB, ok := tt.AccessByRole(ui.RoleButton, "Editor Find: Control + R")
	if !ok {
		t.Fatal("missing row B trigger")
	}
	rightA := trigA.Bounds.X + trigA.Bounds.W
	rightB := trigB.Bounds.X + trigB.Bounds.W
	if rightA != rightB {
		t.Fatalf("expected flush right trigger edge across unmodified and modified compact rows, got A=%v B=%v", rightA, rightB)
	}
	// Idle clear button is hidden until hovered/focused, while modified reset button remains visible before trigger.
	if _, hasClear := tt.AccessByRole(ui.RoleButton, "Clear shortcut"); hasClear {
		t.Fatal("expected idle clear button to hide when AutoHideActions is enabled")
	}
	if _, hasReset := tt.AccessByRole(ui.RoleButton, "Reset shortcut"); !hasReset {
		t.Fatal("expected modified row reset button to remain accessible")
	}

	// Hovering row A reveals Clear to the left of the trigger without shifting its right edge!
	tt.Move(trigA.Bounds.X+8, trigA.Bounds.Y+8)
	trigAHovered, _ := tt.AccessByRole(ui.RoleButton, "Command Palette: Control + K")
	if trigAHovered.Bounds.X+trigAHovered.Bounds.W != rightA {
		t.Fatalf("hovering shifted trigger right edge from %v to %v", rightA, trigAHovered.Bounds.X+trigAHovered.Bounds.W)
	}
	if _, hasClear := tt.AccessByRole(ui.RoleButton, "Clear shortcut"); !hasClear {
		t.Fatal("expected hover to reveal Clear shortcut button")
	}
}

func TestSmallCompactRecorderKeepsItsWidthAsClearAppears(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			value := shortcut.NewChord(ui.Ctrl|ui.Alt|ui.Shift|ui.Super, ui.KeyForward)
			var state shortcut.RecorderState
			var outer ui.Handle
			appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			var bounds ui.Rect
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(appearance.Theme)
				bounds = outer.Bounds(c)
				ui.Row(c).Width(330).Justify(ui.End).Children(func() {
					shortcut.Recorder(c, &value, &state, shortcut.RecorderOptions{
						Label: "Forward", Platform: shortcut.PlatformStandard, Size: button.Small, Compact: true,
						AutoHideActions: true, Clearable: true, HasReset: true,
					}).Bind(&outer)
				})
			}, 330, 100)
			tt.SetLocale("en")
			tt.Frame()
			label := "Forward: " + value.Spoken(shortcut.PlatformStandard)
			trigger, ok := tt.AccessByRole(ui.RoleButton, label)
			if !ok || bounds.W <= 0 {
				t.Fatal("missing compact recorder before hover")
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, "Clear shortcut"); ok {
				t.Fatal("the reserved action slot exposed a clear button while idle")
			}
			before := bounds
			tt.Move(trigger.Bounds.X+8, trigger.Bounds.Y+8)
			tt.Frame()
			clear, ok := tt.AccessByRole(ui.RoleButton, "Clear shortcut")
			if !ok || clear.Bounds.W != 24 || bounds != before {
				t.Fatalf("clear action or recorder bounds shifted on hover: clear=%+v, before=%+v, after=%+v", clear.Bounds, before, bounds)
			}
		})
	}
}

func TestRecorderPhysicalAndCodeFallbackAndIMESafety(t *testing.T) {
	bound := shortcut.NewChord(ui.Ctrl, ui.KeyP)
	var state shortcut.RecorderState
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		shortcut.Recorder(c, &bound, &state, shortcut.RecorderOptions{
			Label:    "Capture Fallback",
			Platform: shortcut.PlatformStandard,
		})
	}, 480, 160)
	tt.SetLocale("en")

	// 1. Shift-only non-US physical key fallback (Key == KeyUnknown, PhysicalKey == Key1).
	trig, ok := tt.AccessByRole(ui.RoleButton, "Capture Fallback: Control + P")
	if !ok {
		t.Fatal("missing recorder trigger")
	}
	tt.ClickAt(trig.Bounds.X+8, trig.Bounds.Y+8)
	tt.KeyAt(ui.Shift, ui.Key1)
	if state.Recording() || !bound.Equal(shortcut.NewChord(ui.Shift, ui.Key1)) {
		t.Fatalf("Shift-only physical key fallback failed: recording=%v bound=%v", state.Recording(), bound)
	}

	// 2. Code-only numpad fallback (CodeNumpadAdd -> KeyEqual).
	trig, ok = tt.AccessByRole(ui.RoleButton, "Capture Fallback: Shift + 1")
	if !ok {
		t.Fatal("missing updated Shift+1 trigger")
	}
	tt.ClickAt(trig.Bounds.X+8, trig.Bounds.Y+8)
	tt.CodeDown(ui.Ctrl, ui.CodeNumpadAdd)
	tt.CodeUp(ui.Ctrl, ui.CodeNumpadAdd)
	if state.Recording() || !bound.Equal(shortcut.NewChord(ui.Ctrl, ui.KeyEqual)) {
		t.Fatalf("CodeNumpadAdd fallback failed: recording=%v bound=%v", state.Recording(), bound)
	}

	// 3. IME composition and TextInput never synthesize fake chords while armed.
	trig, _ = tt.AccessByRole(ui.RoleButton, "Capture Fallback: Control + Equals")
	tt.ClickAt(trig.Bounds.X+8, trig.Bounds.Y+8)
	tt.Compose("ni", 2)
	tt.CodeDown(ui.Ctrl, ui.CodeKeyK)
	tt.CodeUp(ui.Ctrl, ui.CodeKeyK)
	if !state.Recording() || !bound.Equal(shortcut.NewChord(ui.Ctrl, ui.KeyEqual)) {
		t.Fatalf("raw key during active IME composition should be ignored: recording=%v bound=%v", state.Recording(), bound)
	}
	tt.Key(ui.Ctrl, ui.KeyK)
	if !state.Recording() || !bound.Equal(shortcut.NewChord(ui.Ctrl, ui.KeyEqual)) {
		t.Fatalf("named key during active IME composition changed capture: recording=%v bound=%v", state.Recording(), bound)
	}
	tt.Compose("", 0)
	tt.Type("你")
	if !state.Recording() || !bound.Equal(shortcut.NewChord(ui.Ctrl, ui.KeyEqual)) {
		t.Fatalf("TextInput completion must not record a chord: recording=%v bound=%v", state.Recording(), bound)
	}

	// 4. KeyDown(Escape) immediately cancels without blocking subsequent Enter activation.
	tt.KeyDown(ui.KeyEscape)
	tt.KeyUp(ui.KeyEscape)
	if state.Recording() {
		t.Fatal("Escape did not cancel recording")
	}
	tt.Key(0, ui.KeyEnter)
	if !state.Recording() {
		t.Fatal("Enter immediately after Escape did not re-arm recording")
	}
}

func TestRecorderCancelFocusIsolationAndDuplicateMountSafety(t *testing.T) {
	bound := shortcut.NewChord(ui.Ctrl, ui.KeyP)
	var state shortcut.RecorderState
	disabled := true

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Gap(8).Children(func() {
			c.Key("rec")
			shortcut.Recorder(c, &bound, &state, shortcut.RecorderOptions{
				Label:    "Primary",
				Platform: shortcut.PlatformStandard,
				Disabled: disabled,
			})
			c.Key("other")
			button.Button(c, "Other", button.Options{})
		})
	}, 480, 200)
	tt.SetLocale("en")

	// Calling Start() while Disabled must cancel cleanly AND clear any pending focus request.
	state.Start()
	tt.Frame()
	if state.Recording() {
		t.Fatal("disabled recorder must not remain recording")
	}
	if err := tt.Click("Other"); err != nil {
		t.Fatal(err)
	}
	disabled = false
	tt.Frame()
	if tt.Focused("Primary: Control + P") {
		t.Fatal("cancelled capture leaked focusTrigger and stole focus when re-enabled")
	}

	// Accidental duplicate mount sharing the same *RecorderState must keep primary owner stable.
	chordA := shortcut.NewChord(ui.Ctrl, ui.KeyA)
	chordB := shortcut.NewChord(ui.Ctrl, ui.KeyB)
	var shared shortcut.RecorderState
	dupTester := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Gap(8).Children(func() {
			c.Key("first")
			shortcut.Recorder(c, &chordA, &shared, shortcut.RecorderOptions{
				Label:    "First",
				Platform: shortcut.PlatformStandard,
			})
			c.Key("second")
			shortcut.Recorder(c, &chordB, &shared, shortcut.RecorderOptions{
				Label:    "Second",
				Platform: shortcut.PlatformStandard,
				Disabled: true,
			})
		})
	}, 480, 200)
	dupTester.SetLocale("en")

	firstBtn, ok := dupTester.AccessByRole(ui.RoleButton, "First: Control + A")
	if !ok {
		t.Fatal("missing First recorder")
	}
	dupTester.ClickAt(firstBtn.Bounds.X+8, firstBtn.Bounds.Y+8)
	if !shared.Recording() {
		t.Fatal("duplicate disabled mount cancelled primary owner's active recording")
	}
	dupTester.Key(ui.Ctrl, ui.KeyK)
	if shared.Recording() || !chordA.Equal(shortcut.NewChord(ui.Ctrl, ui.KeyK)) {
		t.Fatalf("primary owner failed to record Ctrl+K when state was shared: recording=%v chordA=%v", shared.Recording(), chordA)
	}
	if !chordB.Equal(shortcut.NewChord(ui.Ctrl, ui.KeyB)) {
		t.Fatalf("isolated duplicate mount unexpectedly mutated chordB: %v", chordB)
	}
}

func TestKbdDefaultSpokenLabelsAndRecorderCheckedState(t *testing.T) {
	bound := shortcut.NewChord(ui.Ctrl, ui.KeyK)
	var state shortcut.RecorderState

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Gap(8).Children(func() {
			shortcut.Kbd(c, "⌘", shortcut.KbdOptions{})
			shortcut.Kbd(c, "⌥", shortcut.KbdOptions{})
			shortcut.Kbd(c, "⏎", shortcut.KbdOptions{})
			c.Key("rec")
			shortcut.Recorder(c, &bound, &state, shortcut.RecorderOptions{
				Label:    "Palette",
				Platform: shortcut.PlatformStandard,
			})
		})
	}, 480, 240)
	tt.SetLocale("en")

	for _, want := range []string{"Command", "Option", "Enter"} {
		if _, ok := tt.AccessByRole(ui.RoleGroup, want); !ok {
			t.Fatalf("expected default Kbd spoken group label %q without explicit SpokenLabel", want)
		}
	}

	idleInfo, ok := tt.AccessByRole(ui.RoleButton, "Palette: Control + K")
	if !ok || idleInfo.Checked {
		t.Fatalf("expected idle recorder button with Checked=false, got ok=%v info=%+v", ok, idleInfo)
	}
	tt.ClickAt(idleInfo.Bounds.X+8, idleInfo.Bounds.Y+8)
	recInfo, ok := tt.AccessByRole(ui.RoleButton, "Palette: Press keys…")
	if !ok || !recInfo.Checked {
		t.Fatalf("expected active recording button to expose Checked=true, got ok=%v info=%+v", ok, recInfo)
	}
	tt.Key(0, ui.KeyEscape)
	afterInfo, ok := tt.AccessByRole(ui.RoleButton, "Palette: Control + K")
	if !ok || afterInfo.Checked {
		t.Fatalf("expected cancelled recorder button to restore Checked=false, got ok=%v info=%+v", ok, afterInfo)
	}
}

func BenchmarkRecorderArmedFrame(b *testing.B) {
	bound := shortcut.NewChord(ui.Ctrl, ui.KeyK)
	var state shortcut.RecorderState
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		shortcut.Recorder(c, &bound, &state, shortcut.RecorderOptions{
			BindingID:    "nav.palette",
			Label:        "Command Palette",
			Platform:     shortcut.PlatformStandard,
			ReduceMotion: true,
		})
	}, 480, 160)
	tt.SetLocale("en")

	trig, ok := tt.AccessByRole(ui.RoleButton, "Command Palette: Control + K")
	if !ok {
		b.Fatal("missing trigger")
	}
	tt.ClickAt(trig.Bounds.X+8, trig.Bounds.Y+8)
	if !state.Recording() {
		b.Fatal("recorder did not enter recording state")
	}
	tt.Frame()

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		tt.Frame()
	}
}

func TestChordRejectsTrailingSeparatorsAndKeepsPlusKey(t *testing.T) {
	for _, input := range []string{"K+", "Ctrl+K+", "⌘K+", "Ctrl+K+  ", "Ctrl+ +K"} {
		if got, ok := shortcut.ParseChord(input); ok {
			t.Errorf("ParseChord(%q) = %v, want invalid syntax", input, got)
		}
	}
	for _, input := range []string{"Ctrl++", "Ctrl+ +", "Ctrl+Plus"} {
		if got, ok := shortcut.ParseChord(input); !ok || got.String() != "Ctrl+Equal" {
			t.Errorf("ParseChord(%q) = %v, %v, want Ctrl+Equal", input, got, ok)
		}
	}
}

func TestEventChordCodeFallbackForMenuAndKeypadDigits(t *testing.T) {
	for _, pair := range []struct {
		code ui.KeyCode
		key  ui.Key
	}{
		{ui.CodeContextMenu, ui.KeyContextMenu},
		{ui.CodeNumpad0, ui.Key0},
		{ui.CodeNumpad1, ui.Key1},
		{ui.CodeNumpad9, ui.Key9},
	} {
		ev := ui.InputEvent{Kind: ui.InputKeyDown, Mods: ui.Shift, Code: pair.code}
		if got, ok := shortcut.EventChord(ev); !ok || got != shortcut.NewChord(ui.Shift, pair.key) {
			t.Errorf("code %v fallback = %v, %v, want %v", pair.code, got, ok, pair.key)
		}
	}
}

func TestRecorderPersistentConflictBadgeLifecycle(t *testing.T) {
	for _, compact := range []bool{false, true} {
		name := "full"
		if compact {
			name = "compact"
		}
		t.Run(name, func(t *testing.T) {
			palette := shortcut.NewChord(ui.Ctrl, ui.KeyK)
			editorFind := shortcut.NewChord(ui.Ctrl, ui.KeyF)
			var paletteState, editorState shortcut.RecorderState

			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				bindings := []shortcut.Binding{
					{ID: "nav.palette", Label: "Command Palette", Scope: "Always", Chord: palette},
					{ID: "editor.find", Label: "Editor: Find", Scope: "editorFocus", Chord: editorFind},
				}
				ui.Column(c).Width(560).Padding(16).Gap(12).Children(func() {
					c.Key("palette")
					optsA := shortcut.RecorderOptions{
						BindingID:          "nav.palette",
						Label:              "Command Palette",
						Scope:              "Always",
						Platform:           shortcut.PlatformStandard,
						Compact:            compact,
						AutoHideActions:    compact,
						HideConflictBanner: compact,
						Clearable:          true,
						ReduceMotion:       true,
						Bindings:           bindings,
					}
					shortcut.Recorder(c, &palette, &paletteState, optsA)
					if compact && paletteState.HasConflict() {
						shortcut.ConflictBanner(c, &palette, &paletteState, optsA)
					}

					c.Key("editor")
					optsB := shortcut.RecorderOptions{
						BindingID:          "editor.find",
						Label:              "Editor: Find",
						Scope:              "editorFocus",
						Platform:           shortcut.PlatformStandard,
						Compact:            compact,
						AutoHideActions:    compact,
						HideConflictBanner: compact,
						Clearable:          true,
						ReduceMotion:       true,
						Bindings:           bindings,
					}
					shortcut.Recorder(c, &editorFind, &editorState, optsB)
					if compact && editorState.HasConflict() {
						shortcut.ConflictBanner(c, &editorFind, &editorState, optsB)
					}
				})
			}, 600, 320)
			tt.SetLocale("en")

			// Initially no active conflict badge exists.
			if _, ok := tt.AccessByRole(ui.RoleStatus, "Already used by Editor: Find (editorFocus)"); ok {
				t.Fatal("unexpected conflict badge before any overlap")
			}

			// Record conflicting Ctrl+F on Command Palette and confirm with "Use anyway".
			btn, ok := tt.AccessByRole(ui.RoleButton, "Command Palette: Control + K")
			if !ok {
				t.Fatal("missing Command Palette recorder")
			}
			tt.ClickAt(btn.Bounds.X+8, btn.Bounds.Y+8)
			tt.Key(ui.Ctrl, ui.KeyF)
			if !paletteState.HasConflict() {
				t.Fatal("expected pending conflict banner")
			}
			if err := tt.Click("Use anyway"); err != nil {
				t.Fatal(err)
			}
			if paletteState.HasConflict() {
				t.Fatal("pending conflict banner stayed open after Use anyway")
			}

			// Both overlapping rows must retain persistent conflict indicators naming their peer.
			if _, ok := tt.AccessByRole(ui.RoleStatus, "Already used by Editor: Find (editorFocus)"); !ok {
				t.Fatal("Command Palette missing persistent conflict indicator after Use anyway")
			}
			if _, ok := tt.AccessByRole(ui.RoleStatus, "Already used by Command Palette"); !ok {
				t.Fatal("Editor: Find missing persistent conflict indicator after Use anyway")
			}
			if trigA, ok := tt.AccessByRole(ui.RoleButton, "Command Palette: Control + F"); !ok || trigA.Description != "Already used by Editor: Find (editorFocus)" {
				t.Fatalf("Command Palette trigger description = %q (ok=%v)", trigA.Description, ok)
			}
			if trigB, ok := tt.AccessByRole(ui.RoleButton, "Editor: Find: Control + F"); !ok || trigB.Description != "Already used by Command Palette" {
				t.Fatalf("Editor: Find trigger description = %q (ok=%v)", trigB.Description, ok)
			}

			// Rebinding one side resolves the conflict and removes both indicators automatically.
			trigA, _ := tt.AccessByRole(ui.RoleButton, "Command Palette: Control + F")
			tt.ClickAt(trigA.Bounds.X+8, trigA.Bounds.Y+8)
			tt.Key(ui.Ctrl, ui.KeyG)
			if _, ok := tt.AccessByRole(ui.RoleStatus, "Already used by Editor: Find (editorFocus)"); ok {
				t.Fatal("Command Palette kept stale conflict badge after rebinding")
			}
			if _, ok := tt.AccessByRole(ui.RoleStatus, "Already used by Command Palette"); ok {
				t.Fatal("Editor: Find kept stale conflict badge after peer rebound")
			}

			// Reintroduce conflict and clear with Backspace: both indicators must vanish immediately.
			trigA, _ = tt.AccessByRole(ui.RoleButton, "Command Palette: Control + G")
			tt.ClickAt(trigA.Bounds.X+8, trigA.Bounds.Y+8)
			tt.Key(ui.Ctrl, ui.KeyF)
			if err := tt.Click("Use anyway"); err != nil {
				t.Fatal(err)
			}
			if _, ok := tt.AccessByRole(ui.RoleStatus, "Already used by Editor: Find (editorFocus)"); !ok {
				t.Fatal("missing persistent badge on second overlap")
			}
			tt.Key(0, ui.KeyBackspace)
			if !palette.IsZero() {
				t.Fatalf("Backspace did not clear binding: %v", palette)
			}
			if _, ok := tt.AccessByRole(ui.RoleStatus, "Already used by Editor: Find (editorFocus)"); ok {
				t.Fatal("Command Palette kept conflict badge after Backspace clear")
			}
			if _, ok := tt.AccessByRole(ui.RoleStatus, "Already used by Command Palette"); ok {
				t.Fatal("Editor: Find kept conflict badge after peer Backspace clear")
			}
		})
	}
}

func TestRecorderBindingIndexAndCustomConflictRuleConsistency(t *testing.T) {
	shared := shortcut.NewChord(ui.Ctrl, ui.KeyK)
	other := shortcut.NewChord(ui.Ctrl, ui.KeyJ)
	idx := shortcut.IndexBindings([]shortcut.Binding{
		{ID: "a", Label: "Palette", Scope: "Always", Chord: shared},
		{ID: "b", Label: "Search", Scope: "editorFocus", Chord: shared},
		{ID: "c", Label: "Terminal Find", Scope: "terminalFocus", Chord: shared},
		{ID: "empty", Label: "Empty", Scope: "Always"},
	}, nil)
	if first := idx.FirstConflict(shared, "b", "editorFocus"); first == nil || first.ID != "a" {
		t.Fatalf("FirstConflict = %+v, want a", first)
	}
	if conflicts := idx.Conflicts(shared, "a", "Always"); len(conflicts) != 2 || conflicts[0].ID != "b" || conflicts[1].ID != "c" {
		t.Fatalf("Conflicts(a) = %+v, want [b, c]", conflicts)
	}
	if conflicts := idx.Conflicts(shared, "b", "editorFocus"); len(conflicts) != 1 || conflicts[0].ID != "a" {
		t.Fatalf("Conflicts(b) = %+v, want [a]", conflicts)
	}
	if got := idx.Conflicts(other, "a", "Always"); len(got) != 0 {
		t.Fatalf("unexpected conflict on distinct chord: %+v", got)
	}

	// Custom ConflictFunc takes precedence over Bindings: an exempted pair must not
	// show a stale Bindings badge, and explicit ActiveConflicts drives the idle badge
	// without querying ConflictFunc on idle frames.
	bound := shared
	var state shortcut.RecorderState
	var active []shortcut.Conflict
	exempt := true
	idleCalls := 0
	recordingPhase := false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		shortcut.Recorder(c, &bound, &state, shortcut.RecorderOptions{
			BindingID: "a",
			Label:     "Palette",
			Scope:     "Always",
			Platform:  shortcut.PlatformStandard,
			Compact:   true,
			Bindings: []shortcut.Binding{
				{ID: "a", Label: "Palette", Scope: "Always", Chord: bound},
				{ID: "b", Label: "Search", Scope: "editorFocus", Chord: shared},
			},
			ConflictFunc: func(candidate shortcut.Chord, selfID, selfScope string) *shortcut.Conflict {
				if !recordingPhase {
					idleCalls++
				}
				if exempt {
					return nil
				}
				return &shortcut.Conflict{ID: "custom", Label: "Custom Action", Scope: "editor"}
			},
			ActiveConflicts: active,
		})
	}, 480, 200)
	tt.SetLocale("en")
	tt.Frame()

	if idleCalls != 0 {
		t.Fatalf("ConflictFunc was called %d times while idle", idleCalls)
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, "Already used by Search (editorFocus)"); ok {
		t.Fatal("Bindings leaked persistent conflict badge when ConflictFunc owns conflict detection")
	}

	// Supplying explicit ActiveConflicts renders the muted badge and trigger description,
	// then clears dynamically when the host resolves the overlap.
	active = []shortcut.Conflict{{ID: "custom", Label: "Custom Action", Scope: "editor"}}
	tt.Frame()
	if idleCalls != 0 {
		t.Fatalf("ConflictFunc was called %d times while showing ActiveConflicts", idleCalls)
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, "Already used by Custom Action (editor)"); !ok {
		t.Fatal("missing persistent conflict badge for explicit ActiveConflicts")
	}
	if trig, ok := tt.AccessByRole(ui.RoleButton, "Palette: Control + K"); !ok || trig.Description != "Already used by Custom Action (editor)" {
		t.Fatalf("trigger description = %q (ok=%v)", trig.Description, ok)
	}

	// Recording a conflicting chord with custom rule triggers confirmation, then clearing ActiveConflicts clears badge.
	exempt = false
	recordingPhase = true
	trig, _ := tt.AccessByRole(ui.RoleButton, "Palette: Control + K")
	tt.ClickAt(trig.Bounds.X+8, trig.Bounds.Y+8)
	tt.Key(ui.Ctrl, ui.KeyL)
	if !state.HasConflict() || !tt.HasText("Already used by Custom Action (editor)") {
		t.Fatalf("expected custom conflict confirmation banner, texts=%q", tt.Texts())
	}
	if err := tt.Click("Use anyway"); err != nil {
		t.Fatal(err)
	}
	recordingPhase = false
	active = nil
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleStatus, "Already used by Custom Action (editor)"); ok {
		t.Fatal("persistent conflict badge did not clear after ActiveConflicts became nil")
	}
}

func TestCompactLeadingConflictBadgeSameFrameTransitions(t *testing.T) {
	chordNone := shortcut.NewChord(ui.Ctrl, ui.KeyJ)
	chordA := shortcut.NewChord(ui.Ctrl, ui.KeyK)
	chordB := shortcut.NewChord(ui.Ctrl, ui.KeyP)

	bound := chordNone
	resetTo := chordA
	var state shortcut.RecorderState

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Row(c).Width(420).Padding(16).Justify(ui.End).Children(func() {
			shortcut.Recorder(c.Key("compact"), &bound, &state, shortcut.RecorderOptions{
				BindingID:       "self",
				Label:           "Run",
				Scope:           "Always",
				Platform:        shortcut.PlatformStandard,
				Compact:         true,
				AutoHideActions: true,
				Clearable:       true,
				HasReset:        true,
				ResetValue:      resetTo,
				ReduceMotion:    true,
				Bindings: []shortcut.Binding{
					{ID: "self", Label: "Run", Scope: "Always", Chord: bound},
					{ID: "actA", Label: "Action A", Scope: "Always", Chord: chordA},
					{ID: "actB", Label: "Action B", Scope: "Always", Chord: chordB},
				},
			})
		})
	}, 480, 160)
	tt.SetLocale("en")
	t.Cleanup(state.Close)

	const msgA = "Already used by Action A"
	const msgB = "Already used by Action B"

	// Initially bound to chordNone: no conflict badge.
	if _, ok := tt.AccessByRole(ui.RoleStatus, ""); ok {
		t.Fatal("unexpected conflict badge before conflict exists")
	}

	// Hover the row so auto-hidden leading actions settle before clicking Reset.
	trig0, ok := tt.AccessByRole(ui.RoleButton, "Run: Control + J")
	if !ok {
		t.Fatal("missing initial compact trigger")
	}
	tt.Move(trig0.Bounds.X+trig0.Bounds.W/2, trig0.Bounds.Y+trig0.Bounds.H/2)

	// 1. None -> Conflict A: leading Reset runs before trigger and changes bound from
	// chordNone to chordA; Compact mode schedules invalidation on this frame and mounts
	// the leading conflict badge on the invalidated next build.
	if err := tt.Click("Reset shortcut"); err != nil {
		t.Fatal(err)
	}
	if bound != chordA {
		t.Fatalf("Reset did not apply chordA: got %v", bound)
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, msgA); !ok {
		if !tt.FramePending() {
			t.Fatal("None -> Conflict A neither mounted badge nor scheduled invalidation")
		}
		tt.Frame()
	}
	badge, ok := tt.AccessByRole(ui.RoleStatus, msgA)
	if !ok {
		t.Fatalf("None -> Conflict A did not mount leading conflict badge: access=%+v", tt.AccessAll())
	}
	if badge.Description != msgA {
		t.Fatalf("None -> Conflict A description = %q, want %q", badge.Description, msgA)
	}

	// 2. Conflict A -> Conflict B in a single build pass while the leading badge's
	// tooltip is already visible: focus Reset via keyboard while hovering the badge,
	// then activate Reset with Space so label, accessible description, and visible
	// tooltip all update to B with exactly one tooltip overlay and zero pending frames.
	resetTo = chordB
	tt.Frame()
	// Focus Reset button via keyboard Tab, then hover the badge until tooltip A opens.
	focusedReset := false
	for range 6 {
		tt.Key(0, ui.KeyTab)
		if tt.Focused("Reset shortcut") {
			focusedReset = true
			break
		}
	}
	if !focusedReset {
		t.Fatal("could not focus Reset shortcut via Tab")
	}
	badge, _ = tt.AccessByRole(ui.RoleStatus, msgA)
	tt.Move(badge.Bounds.X+badge.Bounds.W/2, badge.Bounds.Y+badge.Bounds.H/2)
	tt.Advance(time.Second)
	if !tt.HasText(msgA) {
		t.Fatalf("tooltip A did not open on badge hover: texts=%q", tt.Texts())
	}
	// Trigger Reset in a single build pass while badge tooltip A is open.
	tt.Key(0, ui.KeySpace)
	if bound != chordB {
		t.Fatalf("Reset did not apply chordB: got %v", bound)
	}
	if _, stale := tt.AccessByRole(ui.RoleStatus, msgA); stale {
		t.Fatal("Conflict A -> Conflict B retained stale Action A badge")
	}
	badge, ok = tt.AccessByRole(ui.RoleStatus, msgB)
	if !ok {
		t.Fatalf("Conflict A -> Conflict B did not update leading badge to Action B: access=%+v", tt.AccessAll())
	}
	if badge.Description != msgB {
		t.Fatalf("Conflict A -> Conflict B description = %q, want %q", badge.Description, msgB)
	}
	if !tt.HasText(msgB) || tt.HasText(msgA) {
		t.Fatalf("Conflict A -> Conflict B visible tooltip mismatch: texts=%q", tt.Texts())
	}
	tooltips := 0
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleTooltip {
			tooltips++
		}
	}
	if tooltips != 1 {
		t.Fatalf("expected exactly 1 tooltip overlay after Conflict A -> B, got %d", tooltips)
	}
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("Conflict A -> Conflict B left frames pending at steady state")
	}

	// 3. Conflict B -> Cleared in the same frame via leading Clear button.
	if err := tt.Click("Clear shortcut"); err != nil {
		t.Fatal(err)
	}
	if !bound.IsZero() {
		t.Fatalf("Clear did not clear chord: got %v", bound)
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, ""); ok {
		t.Fatalf("Conflict -> Cleared left conflict badge visible: access=%+v", tt.AccessAll())
	}
	if tt.FramePending() {
		tt.Frame()
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, ""); ok {
		t.Fatal("Conflict -> Cleared badge reappeared on settled frame")
	}
}
