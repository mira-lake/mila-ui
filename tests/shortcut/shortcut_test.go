package shortcut_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestKeycapSlotsStayStableAcrossGlyphsAndPresses(t *testing.T) {
	for _, size := range []shortcut.CapSize{shortcut.CapSmall, shortcut.CapMedium} {
		labels := []string{"H", "I", "N", "W", "⇧", "⌘", "Ctrl", "Space"}
		els := make([]ui.Element, len(labels))
		pressed := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Row().Style(s.Gap(4)).Children(func() {
				for i, label := range labels {
					els[i] = shortcut.Kbd(label, shortcut.KbdOptions{
						Size:    size,
						Pressed: pressed.Get,
					}).Key(label)
				}
			})
		}, testkit.WithSize(480, 80))
		h.Frame()
		readBounds := func() []ui.Rect {
			out := make([]ui.Rect, len(els))
			for i, el := range els {
				out[i] = el.LayoutBounds()
			}
			return out
		}
		initial := readBounds()
		wantW, wantH := float32(28), float32(24)
		if size == shortcut.CapSmall {
			wantW, wantH = 18, 18
		}
		if initial[0].W != wantW || initial[0].H != wantH {
			t.Fatalf("size %v keycap dimensions = %+v, want %v × %v", size, initial[0], wantW, wantH)
		}
		pressed.Set(true)
		h.SettleFrames(2)
		after := readBounds()
		for i, rect := range after {
			if rect.W <= 0 || rect.H <= 0 || rect.W != initial[i].W || rect.H != initial[i].H {
				t.Fatalf("size %v key %s moved on press: before=%+v after=%+v", size, labels[i], initial[i], rect)
			}
			if i < 6 && rect.W != after[0].W {
				t.Fatalf("size %v key %s has inconsistent width: %v vs %v", size, labels[i], rect.W, after[0].W)
			}
			if i >= 6 && rect.W <= after[0].W {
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
		Kind:     ui.InputKeyDown,
		Mods:     ui.Ctrl | ui.Alt,
		Key:      ui.KeyUnknown,
		Physical: ui.KeyS,
	}
	target := shortcut.NewChord(ui.Ctrl|ui.Alt, ui.KeyS)
	if !shortcut.MatchEvent(ev, target) {
		t.Fatal("expected Physical fallback to match Ctrl+Alt+S")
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
	h := testkit.New(t, func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			shortcut.Kbd("⇧", shortcut.KbdOptions{}).Label("Shift")
			shortcut.Keys(chord, shortcut.KeysOptions{Platform: shortcut.PlatformStandard})
			shortcut.Keys(shortcut.Chord{}, shortcut.KeysOptions{ShowEmpty: true})
		})
	}, testkit.WithSize(480, 240), testkit.WithMode(theme.AppearanceDark))
	h.SetLocale("en")

	h.MustAccessByRole(ui.RoleGroup, "Shift")
	h.MustAccessByRole(ui.RoleGroup, "Control + Shift + P")
	h.MustAccessByRole(ui.RoleGroup, "Unassigned")
}

func TestRecorderCaptureSuppressesWindowAndOverlayShortcutsAndRestoresAfter(t *testing.T) {
	bound := ui.NewSignal(shortcut.NewChord(ui.Ctrl, ui.KeyB))
	var state shortcut.RecorderState
	windowShortcutHits := 0
	overlayEscapeHits := 0
	var changes []shortcut.ChangeDetail

	h := testkit.New(t, func() {
		ui.Shortcut(ui.Ctrl, ui.KeyK, func() {
			windowShortcutHits++
		})
		ui.Overlay(func() {
			ui.Column().Style(s.Padding(16), s.Gap(12)).
				OverlayShortcut(0, ui.KeyEscape, func() {
					overlayEscapeHits++
				}).
				Children(func() {
					shortcut.Recorder(bound, &state, shortcut.RecorderOptions{
						BindingID:  prop.Str("nav.palette"),
						Label:      prop.Str("Command Palette"),
						Platform:   shortcut.PlatformStandard,
						Clearable:  true,
						HasReset:   prop.True,
						ResetValue: func() shortcut.Chord { return shortcut.NewChord(ui.Ctrl, ui.KeyB) },
						OnChange: func(d shortcut.ChangeDetail) {
							changes = append(changes, d)
						},
					}).Key("rec")
					button.Button("Other Action", button.Options{}).Key("other")
				})
		})
	}, testkit.WithSize(640, 320), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	h.Key(ui.Ctrl, ui.KeyK)
	if windowShortcutHits != 1 {
		t.Fatalf("expected window shortcut before recording, got %d", windowShortcutHits)
	}

	recBtn := h.MustAccessByRole(ui.RoleButton, "Command Palette: Control + B")
	h.ClickAt(recBtn.Bounds.Center())
	if !state.Recording() {
		t.Fatal("recorder did not enter recording state on click")
	}

	h.Key(ui.Ctrl, ui.KeyK)
	if windowShortcutHits != 1 {
		t.Fatalf("window shortcut leaked during active recording: hits=%d", windowShortcutHits)
	}
	if state.Recording() {
		t.Fatal("recorder should finish capture after recording Ctrl+K")
	}
	if !bound.Peek().Equal(shortcut.NewChord(ui.Ctrl, ui.KeyK)) {
		t.Fatalf("expected bound chord Ctrl+K, got %v", bound.Peek())
	}
	if len(changes) != 1 || changes[0].Reason != shortcut.ChangeRecorded || changes[0].ID != "nav.palette" {
		t.Fatalf("unexpected change detail: %+v", changes)
	}

	recBtn = h.MustAccessByRole(ui.RoleButton, "Command Palette: Control + K")
	h.ClickAt(recBtn.Bounds.Center())
	if !state.Recording() {
		t.Fatal("recorder did not enter recording state")
	}
	h.KeyPress(0, ui.KeyEscape)
	if state.Recording() {
		t.Fatal("Escape did not cancel recording")
	}
	if overlayEscapeHits != 0 {
		t.Fatalf("Escape while recording leaked to enclosing overlay: %d", overlayEscapeHits)
	}
	if !bound.Peek().Equal(shortcut.NewChord(ui.Ctrl, ui.KeyK)) {
		t.Fatalf("Escape modified bound value: %v", bound.Peek())
	}
	h.KeyRepeat(0, ui.KeyEscape)
	if overlayEscapeHits != 0 {
		t.Fatalf("holding the same Escape press dismissed the enclosing overlay: %d", overlayEscapeHits)
	}
	h.KeyRelease(0, ui.KeyEscape)

	h.Key(ui.Ctrl, ui.KeyK)
	if windowShortcutHits != 2 {
		t.Fatalf("window shortcut did not resume after recording ended: %d", windowShortcutHits)
	}
	h.Key(0, ui.KeyEscape)
	if overlayEscapeHits != 1 {
		t.Fatalf("overlay Escape did not resume after recording ended: %d", overlayEscapeHits)
	}
}

func TestRecorderTabBlurModifierClearAndReset(t *testing.T) {
	defaultChord := shortcut.NewChord(ui.Ctrl, ui.KeyP)
	bound := ui.NewSignal(defaultChord)
	var state shortcut.RecorderState
	disabled := ui.NewSignal(false)
	mounted := ui.NewSignal(true)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
			ui.Show(mounted.Get, func() {
				shortcut.Recorder(bound, &state, shortcut.RecorderOptions{
					BindingID:  prop.Str("file.picker"),
					Label:      prop.Str("File Picker"),
					Platform:   shortcut.PlatformStandard,
					Clearable:  true,
					HasReset:   prop.True,
					ResetValue: func() shortcut.Chord { return defaultChord },
				}).Key("rec").Disabled(disabled)
			})
			button.Button("Next Control", button.Options{}).Key("next")
		})
	}, testkit.WithSize(640, 320), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	trigger := h.MustAccessByRole(ui.RoleButton, "File Picker: Control + P")
	h.ClickAt(pt(trigger.Bounds.X+16, trigger.Bounds.Y+12))
	if !state.Recording() {
		t.Fatal("expected recording")
	}

	h.Key(0, ui.KeyK)
	if !state.Recording() || state.Notice() != shortcut.NoticeModifierRequired || !bound.Peek().Equal(defaultChord) {
		t.Fatalf("bare letter should require modifier: recording=%v notice=%v bound=%v", state.Recording(), state.Notice(), bound.Peek())
	}

	h.Key(0, ui.KeyF5)
	if state.Recording() || !bound.Peek().Equal(shortcut.NewChord(0, ui.KeyF5)) {
		t.Fatalf("F5 should commit without modifier: recording=%v bound=%v", state.Recording(), bound.Peek())
	}

	trigger = h.MustAccessByRole(ui.RoleButton, "File Picker: F5")
	h.ClickAt(pt(trigger.Bounds.X+16, trigger.Bounds.Y+12))
	if !state.Recording() {
		t.Fatal("expected recording before Tab")
	}
	h.Key(0, ui.KeyTab)
	h.Frame()
	if state.Recording() || !bound.Peek().Equal(shortcut.NewChord(0, ui.KeyF5)) {
		t.Fatalf("Tab should cancel recording and preserve F5: recording=%v bound=%v", state.Recording(), bound.Peek())
	}

	h.MustClick("Clear shortcut")
	if !bound.Peek().IsZero() {
		t.Fatalf("expected unassigned after Clear, got %v", bound.Peek())
	}

	h.MustClick("Reset shortcut")
	if !bound.Peek().Equal(defaultChord) {
		t.Fatalf("expected ResetValue %v, got %v", defaultChord, bound.Peek())
	}

	trigger = h.MustAccessByRole(ui.RoleButton, "File Picker: Control + P")
	h.ClickAt(pt(trigger.Bounds.X+16, trigger.Bounds.Y+12))
	if !state.Recording() {
		t.Fatal("expected recording before disable")
	}
	disabled.Set(true)
	h.Frame()
	if state.Recording() {
		t.Fatal("disabling control must cancel active recording")
	}

	disabled.Set(false)
	h.Frame()
	trigger = h.MustAccessByRole(ui.RoleButton, "File Picker: Control + P")
	h.ClickAt(pt(trigger.Bounds.X+16, trigger.Bounds.Y+12))
	if !state.Recording() {
		t.Fatal("expected recording before unmount")
	}
	mounted.Set(false)
	h.Frame()
	mounted.Set(true)
	h.Frame()
	if state.Recording() {
		t.Fatal("remounting unfocused recorder must cancel stale recording")
	}
}

func TestRecorderScopeAwareConflictsDoNotSilentlyUnbindOthers(t *testing.T) {
	editorFind := ui.NewSignal(shortcut.NewChord(ui.Ctrl, ui.KeyF))
	terminalFind := ui.NewSignal(shortcut.NewChord(ui.Ctrl, ui.KeyR))
	globalSearch := ui.NewSignal(shortcut.NewChord(ui.Ctrl|ui.Shift, ui.KeyF))

	var terminalState, editorState shortcut.RecorderState
	var lastChange shortcut.ChangeDetail

	h := testkit.New(t, func() {
		readBindings := func() []shortcut.Binding {
			return []shortcut.Binding{
				{ID: "editor.find", Label: "Editor: Find", Scope: "editorFocus", Chord: editorFind.Get()},
				{ID: "terminal.find", Label: "Terminal: Find", Scope: "terminalFocus", Chord: terminalFind.Get()},
				{ID: "global.search", Label: "Global Search", Scope: "Always", Chord: globalSearch.Get()},
			}
		}
		ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
			shortcut.Recorder(terminalFind, &terminalState, shortcut.RecorderOptions{
				BindingID: prop.Str("terminal.find"),
				Label:     prop.Str("Terminal: Find"),
				Scope:     prop.Str("terminalFocus"),
				Platform:  shortcut.PlatformStandard,
				Bindings:  readBindings,
				OnChange:  func(d shortcut.ChangeDetail) { lastChange = d },
			}).Key("terminal")
			shortcut.Recorder(editorFind, &editorState, shortcut.RecorderOptions{
				BindingID: prop.Str("editor.find"),
				Label:     prop.Str("Editor: Find"),
				Scope:     prop.Str("editorFocus"),
				Platform:  shortcut.PlatformStandard,
				Bindings:  readBindings,
				OnChange:  func(d shortcut.ChangeDetail) { lastChange = d },
			}).Key("editor")
		})
	}, testkit.WithSize(720, 420), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	termBtn := h.MustAccessByRole(ui.RoleButton, "Terminal: Find: Control + R")
	h.ClickAt(pt(termBtn.Bounds.X+16, termBtn.Bounds.Y+12))
	h.Key(ui.Ctrl, ui.KeyF)
	if terminalState.HasConflict() || !terminalFind.Peek().Equal(shortcut.NewChord(ui.Ctrl, ui.KeyF)) {
		t.Fatalf("disjoint scope should allow identical shortcut without conflict: conflict=%v chord=%v", terminalState.HasConflict(), terminalFind.Peek())
	}

	edBtn := h.MustAccessByRole(ui.RoleButton, "Editor: Find: Control + F")
	h.ClickAt(pt(edBtn.Bounds.X+16, edBtn.Bounds.Y+12))
	h.Key(ui.Ctrl|ui.Shift, ui.KeyF)
	if !editorState.HasConflict() {
		t.Fatal("expected conflict against Always-scoped Global Search")
	}
	if !editorFind.Peek().Equal(shortcut.NewChord(ui.Ctrl, ui.KeyF)) {
		t.Fatalf("bound value changed before conflict confirmation: %v", editorFind.Peek())
	}
	if !h.HasText("Already used by Global Search") {
		t.Fatal("expected inline conflict message naming Global Search")
	}

	h.MustClick("Keep current")
	if editorState.HasConflict() || !editorFind.Peek().Equal(shortcut.NewChord(ui.Ctrl, ui.KeyF)) {
		t.Fatal("Keep current did not discard conflict candidate cleanly")
	}

	edBtn = h.MustAccessByRole(ui.RoleButton, "Editor: Find: Control + F")
	h.ClickAt(pt(edBtn.Bounds.X+16, edBtn.Bounds.Y+12))
	h.Key(ui.Ctrl|ui.Shift, ui.KeyF)
	h.MustClick("Use anyway")
	if editorState.HasConflict() || !editorFind.Peek().Equal(shortcut.NewChord(ui.Ctrl|ui.Shift, ui.KeyF)) {
		t.Fatalf("Use anyway did not commit candidate: %v", editorFind.Peek())
	}
	if !globalSearch.Peek().Equal(shortcut.NewChord(ui.Ctrl|ui.Shift, ui.KeyF)) {
		t.Fatal("Recorder must never silently mutate other host bindings")
	}
	if lastChange.Reason != shortcut.ChangeUseAnyway || lastChange.Conflict == nil || !strings.EqualFold(lastChange.Conflict.ID, "global.search") {
		t.Fatalf("expected ChangeUseAnyway with conflict metadata, got %+v", lastChange)
	}
}

func TestRecorderConflictEscapeIsolationAndRowFooterBanner(t *testing.T) {
	diffChord := ui.NewSignal(shortcut.NewChord(ui.Ctrl, ui.KeyD))
	closeChord := shortcut.NewChord(ui.Ctrl, ui.KeyW)
	var diffState shortcut.RecorderState
	var overlayDismissed bool
	var titleEl ui.Element

	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyEscape, func() { overlayDismissed = true })
		readBindings := func() []shortcut.Binding {
			return []shortcut.Binding{
				{ID: "nav.diff", Label: "Diff Panel: Toggle", Scope: "rightPanelOpen && !terminalFocus", Chord: diffChord.Get()},
				{ID: "thread.close", Label: "Close Thread / Archive Session", Scope: "Always", Chord: closeChord},
			}
		}
		recOpts := shortcut.RecorderOptions{
			BindingID:          prop.Str("nav.diff"),
			Label:              prop.Str("Diff Panel: Toggle"),
			Scope:              prop.Str("rightPanelOpen && !terminalFocus"),
			Platform:           shortcut.PlatformStandard,
			Compact:            true,
			AutoHideActions:    true,
			HideConflictBanner: true,
			Clearable:          true,
			Bindings:           readBindings,
		}
		ui.Column().Style(s.Width(520), s.Padding(16), s.Gap(8)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Gap(16)).Children(func() {
				titleEl = ui.Text("Diff Panel: Toggle")
				shortcut.Recorder(diffChord, &diffState, recOpts).Key("rec")
			})
			shortcut.ConflictBanner(diffChord, &diffState, recOpts)
		})
	}, testkit.WithSize(560, 260), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	initialTitleW := titleEl.LayoutBounds().W
	trig := h.MustAccessByRole(ui.RoleButton, "Diff Panel: Toggle: Control + D")
	initialRight := trig.Bounds.X + trig.Bounds.W

	h.ClickAt(pt(trig.Bounds.X+8, trig.Bounds.Y+8))
	h.Key(ui.Ctrl, ui.KeyW)
	if !diffState.HasConflict() {
		t.Fatal("expected conflict against Close Thread / Archive Session")
	}
	if !h.HasText("Already used by Close Thread / Archive Session") {
		t.Fatal("expected ConflictBanner footer text")
	}
	trigAfter := h.MustAccessByRole(ui.RoleButton, "Diff Panel: Toggle: Control + D")
	if titleEl.LayoutBounds().W < initialTitleW-1 {
		t.Fatalf("row footer conflict banner crushed command title width from %v to %v", initialTitleW, titleEl.LayoutBounds().W)
	}
	if trigAfter.Bounds.X+trigAfter.Bounds.W != initialRight {
		t.Fatalf("row footer conflict banner shifted trigger right edge from %v to %v", initialRight, trigAfter.Bounds.X+trigAfter.Bounds.W)
	}

	h.Key(0, ui.KeyEscape)
	if diffState.HasConflict() {
		t.Fatal("expected Escape on focused trigger to dismiss conflict candidate")
	}
	if overlayDismissed {
		t.Fatal("Escape dismissing conflict must not leak to outer window shortcut")
	}

	// Narrow 280px container: ConflictBanner must wrap action buttons underneath.
	narrowChord := ui.NewSignal(shortcut.NewChord(ui.Ctrl, ui.KeyD))
	var narrowState shortcut.RecorderState
	narrowH := testkit.New(t, func() {
		opts := shortcut.RecorderOptions{
			BindingID:          prop.Str("nav.diff"),
			Label:              prop.Str("Diff Panel: Toggle"),
			Scope:              prop.Str("rightPanelOpen && !terminalFocus"),
			Platform:           shortcut.PlatformStandard,
			Compact:            true,
			HideConflictBanner: true,
			HideActionButtons:  true,
			Clearable:          true,
			Bindings: func() []shortcut.Binding {
				return []shortcut.Binding{
					{ID: "nav.diff", Label: "Diff Panel: Toggle", Scope: "rightPanelOpen && !terminalFocus", Chord: narrowChord.Get()},
					{ID: "thread.close", Label: "Close Thread / Archive Session", Scope: "Always", Chord: closeChord},
				}
			},
		}
		ui.Column().Style(s.Width(280), s.Padding(8), s.Gap(8)).Children(func() {
			shortcut.Recorder(narrowChord, &narrowState, opts).Key("rec")
			shortcut.ConflictBanner(narrowChord, &narrowState, opts)
		})
	}, testkit.WithSize(300, 260), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	narrowH.SetLocale("en")
	narrowH.Frame()

	ntrig := narrowH.MustAccessByRole(ui.RoleButton, "Diff Panel: Toggle: Control + D")
	narrowH.ClickAt(pt(ntrig.Bounds.X+8, ntrig.Bounds.Y+8))
	narrowH.Key(ui.Ctrl, ui.KeyW)
	useBtn := narrowH.MustAccessByRole(ui.RoleButton, "Use anyway")
	keepBtn := narrowH.MustAccessByRole(ui.RoleButton, "Keep current")
	if keepBtn.Bounds.X > 80 {
		t.Fatalf("expected narrow banner to wrap actions below the warning: %v", keepBtn.Bounds)
	}
	testkit.AssertButtonOrder(t, ui.LeftToRight, keepBtn.Bounds, useBtn.Bounds)
}

func TestRecorderCompactAutoHideActionsKeepsRightEdgeFlush(t *testing.T) {
	rowA := ui.NewSignal(shortcut.NewChord(ui.Ctrl, ui.KeyK))
	rowB := ui.NewSignal(shortcut.NewChord(ui.Ctrl, ui.KeyR))
	defaultB := shortcut.NewChord(ui.Ctrl, ui.KeyF)
	var stateA, stateB shortcut.RecorderState

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(420), s.Padding(16), s.Gap(8)).Children(func() {
			ui.Row().Key("a").Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
				ui.Text("Command Palette")
				shortcut.Recorder(rowA, &stateA, shortcut.RecorderOptions{
					BindingID:       prop.Str("a"),
					Label:           prop.Str("Command Palette"),
					Platform:        shortcut.PlatformStandard,
					Compact:         true,
					AutoHideActions: true,
					Clearable:       true,
					HasReset:        prop.True,
					ResetValue:      func() shortcut.Chord { return shortcut.NewChord(ui.Ctrl, ui.KeyK) },
				})
			})
			ui.Row().Key("b").Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
				ui.Text("Editor Find")
				shortcut.Recorder(rowB, &stateB, shortcut.RecorderOptions{
					BindingID:       prop.Str("b"),
					Label:           prop.Str("Editor Find"),
					Platform:        shortcut.PlatformStandard,
					Compact:         true,
					AutoHideActions: true,
					Clearable:       true,
					HasReset:        prop.True,
					ResetValue:      func() shortcut.Chord { return defaultB },
				})
			})
		})
	}, testkit.WithSize(460, 260), testkit.WithMode(theme.AppearanceDark))
	h.SetLocale("en")

	trigA := h.MustAccessByRole(ui.RoleButton, "Command Palette: Control + K")
	trigB := h.MustAccessByRole(ui.RoleButton, "Editor Find: Control + R")
	rightA := trigA.Bounds.X + trigA.Bounds.W
	rightB := trigB.Bounds.X + trigB.Bounds.W
	if rightA != rightB {
		t.Fatalf("expected flush right trigger edge across unmodified and modified compact rows, got A=%v B=%v", rightA, rightB)
	}
	if _, hasClear := h.AccessByRole(ui.RoleButton, "Clear shortcut"); hasClear {
		t.Fatal("expected idle clear button to hide when AutoHideActions is enabled")
	}
	h.MustAccessByRole(ui.RoleButton, "Reset shortcut")

	h.MoveTo(pt(trigA.Bounds.X+8, trigA.Bounds.Y+8))
	trigAHovered := h.MustAccessByRole(ui.RoleButton, "Command Palette: Control + K")
	if trigAHovered.Bounds.X+trigAHovered.Bounds.W != rightA {
		t.Fatalf("hovering shifted trigger right edge from %v to %v", rightA, trigAHovered.Bounds.X+trigAHovered.Bounds.W)
	}
	h.MustAccessByRole(ui.RoleButton, "Clear shortcut")
}

func TestSmallCompactRecorderKeepsItsWidthAsClearAppears(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			value := ui.NewSignal(shortcut.NewChord(ui.Ctrl|ui.Alt|ui.Shift|ui.Super, ui.KeyForward))
			var state shortcut.RecorderState
			var outer ui.Element
			h := testkit.New(t, func() {
				ui.Row().Style(s.Width(330), s.Justify(s.End)).Children(func() {
					outer = shortcut.Recorder(value, &state, shortcut.RecorderOptions{
						Label: prop.Str("Forward"), Platform: shortcut.PlatformStandard, Size: button.Small, Compact: true,
						AutoHideActions: true, Clearable: true, HasReset: prop.True,
					})
				})
			}, testkit.WithSize(330, 100), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()
			label := "Forward: " + value.Peek().Spoken(shortcut.PlatformStandard)
			trigger := h.MustAccessByRole(ui.RoleButton, label)
			before := outer.LayoutBounds()
			if before.W <= 0 {
				t.Fatal("missing compact recorder bounds before hover")
			}
			if _, ok := h.AccessByRole(ui.RoleButton, "Clear shortcut"); ok {
				t.Fatal("the reserved action slot exposed a clear button while idle")
			}
			h.MoveTo(pt(trigger.Bounds.X+8, trigger.Bounds.Y+8))
			h.Frame()
			clear := h.MustAccessByRole(ui.RoleButton, "Clear shortcut")
			after := outer.LayoutBounds()
			if clear.Bounds.W != 24 || after != before {
				t.Fatalf("clear action or recorder bounds shifted on hover: clear=%+v, before=%+v, after=%+v", clear.Bounds, before, after)
			}
		})
	}
}

func TestRecorderCodeFallbackAndIMESafety(t *testing.T) {
	bound := ui.NewSignal(shortcut.NewChord(ui.Ctrl, ui.KeyP))
	var state shortcut.RecorderState
	h := testkit.New(t, func() {
		shortcut.Recorder(bound, &state, shortcut.RecorderOptions{
			Label:    prop.Str("Capture Fallback"),
			Platform: shortcut.PlatformStandard,
		})
	}, testkit.WithSize(480, 160), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	// 1. Shift-only raw HID digit fallback (Key == KeyUnknown, Code == CodeDigit1).
	trig := h.MustAccessByRole(ui.RoleButton, "Capture Fallback: Control + P")
	h.ClickAt(pt(trig.Bounds.X+8, trig.Bounds.Y+8))
	h.CodeDown(ui.Shift, ui.CodeDigit1)
	h.CodeUp(ui.Shift, ui.CodeDigit1)
	if state.Recording() || !bound.Peek().Equal(shortcut.NewChord(ui.Shift, ui.Key1)) {
		t.Fatalf("Shift-only code fallback failed: recording=%v bound=%v", state.Recording(), bound.Peek())
	}

	// 2. Code-only numpad fallback (CodeNumpadAdd -> KeyEqual).
	trig = h.MustAccessByRole(ui.RoleButton, "Capture Fallback: Shift + 1")
	h.ClickAt(pt(trig.Bounds.X+8, trig.Bounds.Y+8))
	h.CodeDown(ui.Ctrl, ui.CodeNumpadAdd)
	h.CodeUp(ui.Ctrl, ui.CodeNumpadAdd)
	if state.Recording() || !bound.Peek().Equal(shortcut.NewChord(ui.Ctrl, ui.KeyEqual)) {
		t.Fatalf("CodeNumpadAdd fallback failed: recording=%v bound=%v", state.Recording(), bound.Peek())
	}

	// 3. IME composition and TextInput never synthesize fake chords while armed.
	trig = h.MustAccessByRole(ui.RoleButton, "Capture Fallback: Control + Equals")
	h.ClickAt(pt(trig.Bounds.X+8, trig.Bounds.Y+8))
	h.Compose("ni", 2)
	h.CodeDown(ui.Ctrl, ui.CodeKeyK)
	h.CodeUp(ui.Ctrl, ui.CodeKeyK)
	if !state.Recording() || !bound.Peek().Equal(shortcut.NewChord(ui.Ctrl, ui.KeyEqual)) {
		t.Fatalf("raw key during active IME composition should be ignored: recording=%v bound=%v", state.Recording(), bound.Peek())
	}
	h.Key(ui.Ctrl, ui.KeyK)
	if !state.Recording() || !bound.Peek().Equal(shortcut.NewChord(ui.Ctrl, ui.KeyEqual)) {
		t.Fatalf("named key during active IME composition changed capture: recording=%v bound=%v", state.Recording(), bound.Peek())
	}
	h.Compose("", 0)
	h.Type("你")
	if !state.Recording() || !bound.Peek().Equal(shortcut.NewChord(ui.Ctrl, ui.KeyEqual)) {
		t.Fatalf("TextInput completion must not record a chord: recording=%v bound=%v", state.Recording(), bound.Peek())
	}

	// 4. KeyPress(Escape) immediately cancels without blocking subsequent Enter activation.
	h.KeyPress(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	if state.Recording() {
		t.Fatal("Escape did not cancel recording")
	}
	h.Key(0, ui.KeyEnter)
	if !state.Recording() {
		t.Fatal("Enter immediately after Escape did not re-arm recording")
	}
}

func TestRecorderCancelFocusIsolationAndDuplicateMountSafety(t *testing.T) {
	bound := ui.NewSignal(shortcut.NewChord(ui.Ctrl, ui.KeyP))
	var state shortcut.RecorderState
	disabled := ui.NewSignal(true)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			shortcut.Recorder(bound, &state, shortcut.RecorderOptions{
				Label:    prop.Str("Primary"),
				Platform: shortcut.PlatformStandard,
			}).Key("rec").Disabled(disabled)
			button.Button("Other", button.Options{}).Key("other")
		})
	}, testkit.WithSize(480, 200), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	state.Start()
	h.Frame()
	if state.Recording() {
		t.Fatal("disabled recorder must not remain recording")
	}
	h.MustClick("Other")
	disabled.Set(false)
	h.Frame()
	if h.Focused("Primary: Control + P") {
		t.Fatal("cancelled capture leaked focusTrigger and stole focus when re-enabled")
	}

	chordA := ui.NewSignal(shortcut.NewChord(ui.Ctrl, ui.KeyA))
	chordB := ui.NewSignal(shortcut.NewChord(ui.Ctrl, ui.KeyB))
	var shared shortcut.RecorderState
	dupH := testkit.New(t, func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			shortcut.Recorder(chordA, &shared, shortcut.RecorderOptions{
				Label:    prop.Str("First"),
				Platform: shortcut.PlatformStandard,
			}).Key("first")
			shortcut.Recorder(chordB, &shared, shortcut.RecorderOptions{
				Label:    prop.Str("Second"),
				Platform: shortcut.PlatformStandard,
			}).Key("second").Disabled(true)
		})
	}, testkit.WithSize(480, 200), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	dupH.SetLocale("en")

	firstBtn := dupH.MustAccessByRole(ui.RoleButton, "First: Control + A")
	dupH.ClickAt(pt(firstBtn.Bounds.X+8, firstBtn.Bounds.Y+8))
	if !shared.Recording() {
		t.Fatal("duplicate disabled mount cancelled primary owner's active recording")
	}
	dupH.Key(ui.Ctrl, ui.KeyK)
	if shared.Recording() || !chordA.Peek().Equal(shortcut.NewChord(ui.Ctrl, ui.KeyK)) {
		t.Fatalf("primary owner failed to record Ctrl+K when state was shared: recording=%v chordA=%v", shared.Recording(), chordA.Peek())
	}
	if !chordB.Peek().Equal(shortcut.NewChord(ui.Ctrl, ui.KeyB)) {
		t.Fatalf("isolated duplicate mount unexpectedly mutated chordB: %v", chordB.Peek())
	}
}

func TestKbdDefaultSpokenLabelsAndRecorderCheckedState(t *testing.T) {
	bound := ui.NewSignal(shortcut.NewChord(ui.Ctrl, ui.KeyK))
	var state shortcut.RecorderState

	h := testkit.New(t, func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			shortcut.Kbd("⌘", shortcut.KbdOptions{})
			shortcut.Kbd("⌥", shortcut.KbdOptions{})
			shortcut.Kbd("⏎", shortcut.KbdOptions{})
			shortcut.Recorder(bound, &state, shortcut.RecorderOptions{
				Label:    prop.Str("Palette"),
				Platform: shortcut.PlatformStandard,
			}).Key("rec")
		})
	}, testkit.WithSize(480, 240), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	for _, want := range []string{"Command", "Option", "Enter"} {
		h.MustAccessByRole(ui.RoleGroup, want)
	}

	idleInfo := h.MustAccessByRole(ui.RoleButton, "Palette: Control + K")
	if idleInfo.Checked {
		t.Fatalf("expected idle recorder button with Checked=false, got info=%+v", idleInfo)
	}
	h.ClickAt(pt(idleInfo.Bounds.X+8, idleInfo.Bounds.Y+8))
	recInfo := h.MustAccessByRole(ui.RoleButton, "Palette: Press keys…")
	if !recInfo.Checked {
		t.Fatalf("expected active recording button to expose Checked=true, got info=%+v", recInfo)
	}
	h.Key(0, ui.KeyEscape)
	afterInfo := h.MustAccessByRole(ui.RoleButton, "Palette: Control + K")
	if afterInfo.Checked {
		t.Fatalf("expected cancelled recorder button to restore Checked=false, got info=%+v", afterInfo)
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
			palette := ui.NewSignal(shortcut.NewChord(ui.Ctrl, ui.KeyK))
			editorFind := ui.NewSignal(shortcut.NewChord(ui.Ctrl, ui.KeyF))
			var paletteState, editorState shortcut.RecorderState

			h := testkit.New(t, func() {
				readBindings := func() []shortcut.Binding {
					return []shortcut.Binding{
						{ID: "nav.palette", Label: "Command Palette", Scope: "Always", Chord: palette.Get()},
						{ID: "editor.find", Label: "Editor: Find", Scope: "editorFocus", Chord: editorFind.Get()},
					}
				}
				ui.Column().Style(s.Width(560), s.Padding(16), s.Gap(12)).Children(func() {
					optsA := shortcut.RecorderOptions{
						BindingID:          prop.Str("nav.palette"),
						Label:              prop.Str("Command Palette"),
						Scope:              prop.Str("Always"),
						Platform:           shortcut.PlatformStandard,
						Compact:            compact,
						AutoHideActions:    compact,
						HideConflictBanner: compact,
						Clearable:          true,
						Bindings:           readBindings,
					}
					shortcut.Recorder(palette, &paletteState, optsA).Key("palette")
					if compact {
						shortcut.ConflictBanner(palette, &paletteState, optsA)
					}

					optsB := shortcut.RecorderOptions{
						BindingID:          prop.Str("editor.find"),
						Label:              prop.Str("Editor: Find"),
						Scope:              prop.Str("editorFocus"),
						Platform:           shortcut.PlatformStandard,
						Compact:            compact,
						AutoHideActions:    compact,
						HideConflictBanner: compact,
						Clearable:          true,
						Bindings:           readBindings,
					}
					shortcut.Recorder(editorFind, &editorState, optsB).Key("editor")
					if compact {
						shortcut.ConflictBanner(editorFind, &editorState, optsB)
					}
				})
			}, testkit.WithSize(600, 320), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			if _, ok := h.AccessByRole(ui.RoleStatus, "Already used by Editor: Find (editorFocus)"); ok {
				t.Fatal("unexpected conflict badge before any overlap")
			}

			btn := h.MustAccessByRole(ui.RoleButton, "Command Palette: Control + K")
			h.ClickAt(pt(btn.Bounds.X+8, btn.Bounds.Y+8))
			h.Key(ui.Ctrl, ui.KeyF)
			if !paletteState.HasConflict() {
				t.Fatal("expected pending conflict banner")
			}
			h.MustClick("Use anyway")
			if paletteState.HasConflict() {
				t.Fatal("pending conflict banner stayed open after Use anyway")
			}

			h.MustAccessByRole(ui.RoleStatus, "Already used by Editor: Find (editorFocus)")
			h.MustAccessByRole(ui.RoleStatus, "Already used by Command Palette")
			if trigA := h.MustAccessByRole(ui.RoleButton, "Command Palette: Control + F"); trigA.Description != "Already used by Editor: Find (editorFocus)" {
				t.Fatalf("Command Palette trigger description = %q", trigA.Description)
			}
			if trigB := h.MustAccessByRole(ui.RoleButton, "Editor: Find: Control + F"); trigB.Description != "Already used by Command Palette" {
				t.Fatalf("Editor: Find trigger description = %q", trigB.Description)
			}

			trigA := h.MustAccessByRole(ui.RoleButton, "Command Palette: Control + F")
			h.ClickAt(pt(trigA.Bounds.X+8, trigA.Bounds.Y+8))
			h.Key(ui.Ctrl, ui.KeyG)
			if _, ok := h.AccessByRole(ui.RoleStatus, "Already used by Editor: Find (editorFocus)"); ok {
				t.Fatal("Command Palette kept stale conflict badge after rebinding")
			}
			if _, ok := h.AccessByRole(ui.RoleStatus, "Already used by Command Palette"); ok {
				t.Fatal("Editor: Find kept stale conflict badge after peer rebound")
			}

			trigA = h.MustAccessByRole(ui.RoleButton, "Command Palette: Control + G")
			h.ClickAt(pt(trigA.Bounds.X+8, trigA.Bounds.Y+8))
			h.Key(ui.Ctrl, ui.KeyF)
			h.MustClick("Use anyway")
			h.MustAccessByRole(ui.RoleStatus, "Already used by Editor: Find (editorFocus)")
			h.Key(0, ui.KeyBackspace)
			if !palette.Peek().IsZero() {
				t.Fatalf("Backspace did not clear binding: %v", palette.Peek())
			}
			if _, ok := h.AccessByRole(ui.RoleStatus, "Already used by Editor: Find (editorFocus)"); ok {
				t.Fatal("Command Palette kept conflict badge after Backspace clear")
			}
			if _, ok := h.AccessByRole(ui.RoleStatus, "Already used by Command Palette"); ok {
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

	bound := ui.NewSignal(shared)
	var state shortcut.RecorderState
	active := ui.NewSignalFunc([]shortcut.Conflict(nil), slices.Equal)
	exempt := true
	idleCalls := 0
	recordingPhase := false
	h := testkit.New(t, func() {
		shortcut.Recorder(bound, &state, shortcut.RecorderOptions{
			BindingID: prop.Str("a"),
			Label:     prop.Str("Palette"),
			Scope:     prop.Str("Always"),
			Platform:  shortcut.PlatformStandard,
			Compact:   true,
			Bindings: func() []shortcut.Binding {
				return []shortcut.Binding{
					{ID: "a", Label: "Palette", Scope: "Always", Chord: bound.Get()},
					{ID: "b", Label: "Search", Scope: "editorFocus", Chord: shared},
				}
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
			ActiveConflicts: active.Get,
		})
	}, testkit.WithSize(480, 200), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	if idleCalls != 0 {
		t.Fatalf("ConflictFunc was called %d times while idle", idleCalls)
	}
	if _, ok := h.AccessByRole(ui.RoleStatus, "Already used by Search (editorFocus)"); ok {
		t.Fatal("Bindings leaked persistent conflict badge when ConflictFunc owns conflict detection")
	}

	active.Set([]shortcut.Conflict{{ID: "custom", Label: "Custom Action", Scope: "editor"}})
	h.Frame()
	if idleCalls != 0 {
		t.Fatalf("ConflictFunc was called %d times while showing ActiveConflicts", idleCalls)
	}
	h.MustAccessByRole(ui.RoleStatus, "Already used by Custom Action (editor)")
	if trig := h.MustAccessByRole(ui.RoleButton, "Palette: Control + K"); trig.Description != "Already used by Custom Action (editor)" {
		t.Fatalf("trigger description = %q", trig.Description)
	}

	exempt = false
	recordingPhase = true
	trig := h.MustAccessByRole(ui.RoleButton, "Palette: Control + K")
	h.ClickAt(pt(trig.Bounds.X+8, trig.Bounds.Y+8))
	h.Key(ui.Ctrl, ui.KeyL)
	if !state.HasConflict() || !h.HasText("Already used by Custom Action (editor)") {
		t.Fatalf("expected custom conflict confirmation banner, texts=%q", h.Texts())
	}
	h.MustClick("Use anyway")
	recordingPhase = false
	active.Set(nil)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleStatus, "Already used by Custom Action (editor)"); ok {
		t.Fatal("persistent conflict badge did not clear after ActiveConflicts became nil")
	}
}

func TestCompactLeadingConflictBadgeSameFrameTransitions(t *testing.T) {
	chordNone := shortcut.NewChord(ui.Ctrl, ui.KeyJ)
	chordA := shortcut.NewChord(ui.Ctrl, ui.KeyK)
	chordB := shortcut.NewChord(ui.Ctrl, ui.KeyP)

	bound := ui.NewSignal(chordNone)
	resetTo := ui.NewSignal(chordA)
	var state shortcut.RecorderState

	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(420), s.Padding(16), s.Justify(s.End)).Children(func() {
			shortcut.Recorder(bound, &state, shortcut.RecorderOptions{
				BindingID:       prop.Str("self"),
				Label:           prop.Str("Run"),
				Scope:           prop.Str("Always"),
				Platform:        shortcut.PlatformStandard,
				Compact:         true,
				AutoHideActions: true,
				Clearable:       true,
				HasReset:        prop.True,
				ResetValue:      resetTo.Get,
				Bindings: func() []shortcut.Binding {
					return []shortcut.Binding{
						{ID: "self", Label: "Run", Scope: "Always", Chord: bound.Get()},
						{ID: "actA", Label: "Action A", Scope: "Always", Chord: chordA},
						{ID: "actB", Label: "Action B", Scope: "Always", Chord: chordB},
					}
				},
			}).Key("compact")
		})
	}, testkit.WithSize(480, 160), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	t.Cleanup(state.Reset)

	const msgA = "Already used by Action A"
	const msgB = "Already used by Action B"

	if _, ok := h.AccessByRole(ui.RoleStatus, ""); ok {
		t.Fatal("unexpected conflict badge before conflict exists")
	}

	trig0 := h.MustAccessByRole(ui.RoleButton, "Run: Control + J")
	h.MoveTo(trig0.Bounds.Center())

	h.MustClick("Reset shortcut")
	if bound.Peek() != chordA {
		t.Fatalf("Reset did not apply chordA: got %v", bound.Peek())
	}
	badge := h.MustAccessByRole(ui.RoleStatus, msgA)
	if badge.Description != "" {
		t.Fatalf("None -> Conflict A unexpected description = %q", badge.Description)
	}

	resetTo.Set(chordB)
	h.Frame()
	focusedReset := false
	for range 6 {
		h.Key(0, ui.KeyTab)
		if h.Focused("Reset shortcut") {
			focusedReset = true
			break
		}
	}
	if !focusedReset {
		t.Fatal("could not focus Reset shortcut via Tab")
	}
	badge = h.MustAccessByRole(ui.RoleStatus, msgA)
	h.MoveTo(badge.Bounds.Center())
	h.Advance(time.Second)
	h.MustAccessByRole(ui.RoleTooltip, msgA)
	if !h.HasText(msgA) {
		t.Fatalf("tooltip A did not open on badge hover: texts=%q", h.Texts())
	}
	h.Key(0, ui.KeySpace)
	if bound.Peek() != chordB {
		t.Fatalf("Reset did not apply chordB: got %v", bound.Peek())
	}
	if _, stale := h.AccessByRole(ui.RoleStatus, msgA); stale {
		t.Fatal("Conflict A -> Conflict B retained stale Action A badge")
	}
	badge = h.MustAccessByRole(ui.RoleStatus, msgB)
	if badge.Description != "" {
		t.Fatalf("Conflict A -> Conflict B unexpected description = %q", badge.Description)
	}
	h.MustAccessByRole(ui.RoleTooltip, msgB)
	if !h.HasText(msgB) || h.HasText(msgA) {
		t.Fatalf("Conflict A -> Conflict B visible tooltip mismatch: texts=%q", h.Texts())
	}
	tooltips := 0
	for _, a := range h.AccessAll() {
		if a.Role == ui.RoleTooltip {
			tooltips++
		}
	}
	if tooltips != 1 {
		t.Fatalf("expected exactly 1 tooltip overlay after Conflict A -> B, got %d", tooltips)
	}
	h.Frame()
	if h.Animating() || h.FrameRequested() {
		t.Fatal("Conflict A -> Conflict B left frames pending at steady state")
	}

	h.MustClick("Clear shortcut")
	if !bound.Peek().IsZero() {
		t.Fatalf("Clear did not clear chord: got %v", bound.Peek())
	}
	if _, ok := h.AccessByRole(ui.RoleStatus, ""); ok {
		t.Fatalf("Conflict -> Cleared left conflict badge visible: access=%+v", h.AccessAll())
	}
}

func TestShortcutContractsFocusTakesTextNilSourcesThemesRTLAndCallerSlots(t *testing.T) {
	// 1. FocusTakesText non-interference: typing into a sibling TextInput never triggers or gets swallowed by Recorder.
	textVal := ui.NewSignal("")
	bound := ui.NewSignal(shortcut.NewChord(ui.Ctrl, ui.KeyK))
	var state shortcut.RecorderState
	hText := testkit.New(t, func() {
		ui.Column().Style(s.Gap(8), s.Padding(8)).Children(func() {
			ui.TextInput(textVal).Label("Filter")
			shortcut.Recorder(bound, &state, shortcut.RecorderOptions{
				Label:     prop.Str("Palette"),
				Platform:  shortcut.PlatformStandard,
				Clearable: true,
			})
		})
	}, testkit.WithSize(400, 160), testkit.WithReduceMotion(true))
	hText.MustClick("Filter")
	hText.Type("hello")
	hText.Key(0, ui.KeyBackspace)
	if textVal.Peek() != "hell" || !bound.Peek().Equal(shortcut.NewChord(ui.Ctrl, ui.KeyK)) {
		t.Fatalf("TextInput interaction disturbed: text=%q bound=%v", textVal.Peek(), bound.Peek())
	}

	// 2. Nil / typed-nil / constant closures + caller root Draw/DrawOver/OnHover + live theme switch + dynamic ui.Themed(signal) + RTL + mid-flight ReduceMotion.
	var nilStrSig *ui.Signal[string]
	var nilStrFn func() string
	var nilChordSig *ui.Signal[shortcut.Chord]
	var nilChordMemo *ui.Memo[shortcut.Chord]
	var nilChordFn func() shortcut.Chord
	subTheme := ui.NewSignal(theme.Theme(false))
	reduce := ui.NewSignal(false)
	recVal := ui.NewSignal(shortcut.NewChord(ui.Ctrl, ui.KeyK))
	var recState shortcut.RecorderState
	callerDraw, callerDrawOver, callerHover := 0, 0, 0

	h := testkit.New(t, func() {
		ui.Themed(subTheme).Children(func() {
			theme.WithReducedMotion(reduce, func() {
				ui.Column().Style(s.Gap(6), s.Padding(8)).Children(func() {
					shortcut.Kbd(nilStrSig, shortcut.KbdOptions{
						Size:    shortcut.CapSmall,
						Pressed: prop.False,
						Muted:   prop.False,
					}).Label("Empty")
					shortcut.Kbd(nilStrFn, shortcut.KbdOptions{})
					shortcut.Keys(nilChordSig, shortcut.KeysOptions{
						ShowEmpty:   true,
						LivePressed: true,
					})
					shortcut.Keys(nilChordMemo, shortcut.KeysOptions{})
					shortcut.Keys(nilChordFn, shortcut.KeysOptions{})
					shortcut.Recorder(recVal, &recState, shortcut.RecorderOptions{
						Label:    prop.Str("Const"),
						Platform: shortcut.PlatformStandard,
					}).Draw(func(_ *ui.Painter, _ ui.Rect) { callerDraw++ }).
						DrawOver(func(_ *ui.Painter, _ ui.Rect) { callerDrawOver++ }).
						OnHover(func(_ bool) { callerHover++ })
					shortcut.ConflictBanner(nil, nil, shortcut.RecorderOptions{})
				})
			})
		})
	}, testkit.WithSize(480, 260))

	h.MoveTo(pt(40, 140))
	if callerDraw == 0 || callerDrawOver == 0 {
		t.Fatalf("caller root slots clobbered: draw=%d drawOver=%d hover=%d", callerDraw, callerDrawOver, callerHover)
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		h.SetMode(mode)
	}
	subTheme.Set(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: true}).Theme)
	h.SetDirection(ui.RightToLeft)
	h.SettleFrames(2)

	// Start recording, confirm pulse timer runs, then toggle ReduceMotion mid-flight -> zero timers!
	recState.Start()
	h.Frame()
	if h.Timers() == 0 {
		t.Fatal("expected pulse timer while recording")
	}
	reduce.Set(true)
	h.Frame()
	if h.Animating() || h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("mid-flight ReduceMotion toggle left pulse active: anim=%v req=%v timers=%d", h.Animating(), h.FrameRequested(), h.Timers())
	}
}

func TestKeysLivePressedGatedByDisabledAndWindowActiveInsideClickableParent(t *testing.T) {
	disabled := ui.NewSignal(false)
	parentClicks := 0
	callerDraw, callerDrawOver := 0, 0
	liveChord := shortcut.NewChord(ui.Ctrl, ui.KeyK)
	explicitChord := shortcut.NewChord(ui.Ctrl, ui.KeyL)
	var liveEl, explicitEl ui.Element

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Gap(12)).Disabled(disabled).DimDisabled(false).Children(func() {
			ui.ButtonBase().Key("parent-btn").
				Style(s.Padding(8), s.Align(s.Center)).
				Label("Run Command").
				OnClick(func() { parentClicks++ }).
				Children(func() {
					shortcut.Keys(liveChord, shortcut.KeysOptions{
						Platform:    shortcut.PlatformStandard,
						LivePressed: true,
					}).Key("live-keys").
						Ref(&liveEl).
						Draw(func(_ *ui.Painter, _ ui.Rect) { callerDraw++ }).
						DrawOver(func(_ *ui.Painter, _ ui.Rect) { callerDrawOver++ })
				})
			shortcut.Keys(explicitChord, shortcut.KeysOptions{
				Platform: shortcut.PlatformStandard,
				Pressed:  prop.True,
			}).Key("explicit-pressed").Ref(&explicitEl)
		})
	}, testkit.WithSize(360, 160), testkit.WithMode(theme.AppearanceLight))
	h.SetLocale("en")

	// Parent clicks and caller Draw/DrawOver slots stay intact.
	btn := h.MustAccessByRole(ui.RoleButton, "Run Command")
	h.ClickAt(btn.Bounds.Center())
	if parentClicks != 1 || callerDraw == 0 || callerDrawOver == 0 {
		t.Fatalf("parent click or caller draw slots broken: clicks=%d draw=%d drawOver=%d", parentClicks, callerDraw, callerDrawOver)
	}

	// Capture baseline (unpressed) vs explicit-pressed pixels inside the live Keys group.
	liveBounds := liveEl.Bounds()
	expBounds := explicitEl.Bounds()
	sampleX := int(liveBounds.X + 4)
	sampleY := int(liveBounds.Y + 4)
	expX := int(expBounds.X + 4)
	expY := int(expBounds.Y + 4)
	unpressedPx := h.Image().RGBAAt(sampleX, sampleY)
	explicitPx := h.Image().RGBAAt(expX, expY)
	if explicitPx == unpressedPx {
		t.Fatalf("expected explicit Pressed keycap to differ from unpressed: %v", explicitPx)
	}

	// While enabled and active, holding Ctrl highlights the live keycap.
	h.KeyPress(ui.Ctrl, ui.KeyK)
	h.Frame()
	activePressedPx := h.Image().RGBAAt(sampleX, sampleY)
	if activePressedPx == unpressedPx {
		t.Fatalf("expected LivePressed highlight while enabled and active, pixel stayed %v", activePressedPx)
	}

	// Disabling an ancestor turns off LivePressed automatic highlight even while key is held,
	// while explicit Pressed retains its pressed appearance.
	disabled.Set(true)
	h.SettleFrames(2)
	disabledPx := h.Image().RGBAAt(sampleX, sampleY)
	if disabledPx != unpressedPx {
		t.Fatalf("disabled Keys kept LivePressed highlight: got %v, want unpressed %v (pressed=%v)", disabledPx, unpressedPx, activePressedPx)
	}
	if gotExp := h.Image().RGBAAt(expX, expY); gotExp != explicitPx {
		t.Fatalf("explicit Pressed changed unexpectedly when disabled: got %v, want %v", gotExp, explicitPx)
	}

	// Re-enabling restores LivePressed while held; deactivating the window turns it off.
	disabled.Set(false)
	h.SettleFrames(2)
	reenabledPx := h.Image().RGBAAt(sampleX, sampleY)
	if reenabledPx != activePressedPx {
		t.Fatalf("re-enabled Keys did not restore LivePressed: got %v, want %v", reenabledPx, activePressedPx)
	}

	h.SetWindowActive(false)
	h.Frame()
	inactivePx := h.Image().RGBAAt(sampleX, sampleY)
	if inactivePx != unpressedPx {
		t.Fatalf("inactive window Keys kept LivePressed highlight: got %v, want %v", inactivePx, unpressedPx)
	}
	h.KeyRelease(0, ui.KeyK)
}

func TestRecorderDisabledContract(t *testing.T) {
	bound := ui.NewSignal(shortcut.NewChord(ui.Ctrl, ui.KeyK))
	hasReset := ui.NewSignal(false)
	var activeState *shortcut.RecorderState
	starts := 0

	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			st := &shortcut.RecorderState{}
			t.Cleanup(st.Reset)
			activeState = st
			return shortcut.Recorder(bound, st, shortcut.RecorderOptions{
				Label:      prop.Str("Palette"),
				Platform:   shortcut.PlatformStandard,
				Clearable:  true,
				HasReset:   hasReset.Get,
				ResetValue: func() shortcut.Chord { return shortcut.NewChord(ui.Ctrl, ui.KeyP) },
			})
		},
		ChurnInternal: func(h *testkit.Harness) {
			prev := hasReset.Peek()
			hasReset.Set(!prev)
			h.Frame()
			hasReset.Set(prev)
			h.Frame()
		},
		Trigger: func(h *testkit.Harness) {
			h.MustClickAccess("Palette: Control + K")
			if activeState != nil && activeState.Recording() {
				starts++
				activeState.Cancel()
				h.Frame()
			}
		},
		Fires: func() int { return starts },
	})
}

func TestRecorderActionBounds(t *testing.T) {
	var state shortcut.RecorderState
	initial := shortcut.NewChord(ui.Ctrl, ui.KeyK)
	value := ui.NewSignal(initial)
	h := testkit.New(t, func() {
		shortcut.Recorder(value, &state, shortcut.RecorderOptions{Clearable: true, HasReset: prop.True, ResetValue: func() shortcut.Chord { return initial }, Platform: shortcut.PlatformStandard})
	}, testkit.WithSize(240, 200))
	h.SetLocale("en")
	clear := h.MustFind("Clear shortcut")
	h.MustClick("Clear shortcut")
	h.SettleFrames(3)
	if reset := h.MustFind("Reset shortcut"); !reset.Intersect(clear).Empty() {
		t.Errorf("clear %v became reset %v", clear, reset)
	}
	value.Set(shortcut.NewChord(ui.Ctrl|ui.Alt|ui.Shift|ui.Super, ui.KeyHome))
	h.SettleFrames(3)
	key := h.MustFind("Home")
	clear = h.MustFind("Clear shortcut")
	if key.X+key.W > clear.X {
		t.Errorf("last key %v extends past clear %v", key, clear)
	}
	h.ClickAt(key.Center())
	if !state.Recording() {
		t.Fatal("last key did not start recording")
	}
}
