package shortcutcore

import (
	"fmt"
	"slices"
	"testing"
)

func TestScopesBindingIndexAndConflictLabels(t *testing.T) {
	for _, tc := range []struct {
		scope string
		want  bool
	}{
		{"", true},
		{"   ", true},
		{"*", true},
		{" * ", true},
		{"Always", true},
		{"  always\t", true},
		{"GLOBAL", true},
		{"  global ", true},
		{"editorFocus", false},
		{"terminal", false},
	} {
		if got := IsGlobalScope(tc.scope); got != tc.want {
			t.Fatalf("IsGlobalScope(%q) = %v, want %v", tc.scope, got, tc.want)
		}
	}

	for _, tc := range []struct {
		a, b string
		want bool
	}{
		{"", "editor", true},
		{"editor", "*", true},
		{"Always", "terminal", true},
		{"  GLOBAL ", "editor", true},
		{"editorFocus", "EDITORFOCUS", true},
		{"editorFocus", "terminalFocus", false},
	} {
		if got := ScopesCollide(tc.a, tc.b); got != tc.want {
			t.Fatalf("ScopesCollide(%q, %q) = %v, want %v", tc.a, tc.b, got, tc.want)
		}
	}

	// Nil and empty BindingIndex safety.
	var nilIdx *BindingIndex
	if _, ok := nilIdx.FirstConflict(NewChord(ModCtrl, keyK), "a", "editor"); ok {
		t.Fatal("nil index reported conflict")
	}
	if got := nilIdx.AppendConflicts(nil, NewChord(ModCtrl, keyK), "a", "editor"); len(got) != 0 {
		t.Fatalf("nil index appended conflicts: %+v", got)
	}
	emptyIdx := IndexBindingsFunc(0, nil, nil)
	if _, ok := emptyIdx.FirstConflict(NewChord(ModCtrl, keyK), "a", "editor"); ok {
		t.Fatal("empty index reported conflict")
	}

	shared := NewChord(ModCtrl, keyK)
	bindings := []Binding{
		{ID: "empty", Label: "Empty", Scope: "Always"},
		{ID: "a", Label: "Palette", Scope: "Always", Chord: shared},
		{ID: "b", Label: "Find", Scope: "editorFocus", Chord: shared},
		{ID: "c", Label: "Term Find", Scope: "terminalFocus", Chord: shared},
	}
	idx := IndexBindingsFunc(len(bindings), func(i int) Binding { return bindings[i] }, nil)

	if _, ok := idx.FirstConflict(Chord{}, "b", "editorFocus"); ok {
		t.Fatal("zero chord reported conflict")
	}
	if got := idx.AppendConflicts(nil, Chord{}, "b", "editorFocus"); len(got) != 0 {
		t.Fatal("zero chord appended conflicts")
	}
	first, ok := idx.FirstConflict(shared, "b", "editorFocus")
	if !ok || first.ID != "a" {
		t.Fatalf("FirstConflict(b) = %+v ok=%v, want a", first, ok)
	}
	var scratch [4]Conflict
	all := idx.AppendConflicts(scratch[:0], shared, "a", "Always")
	if len(all) != 2 || all[0].ID != "b" || all[1].ID != "c" {
		t.Fatalf("AppendConflicts(a) = %+v, want [b, c]", all)
	}
	if _, ok := idx.FirstConflict(NewChord(ModCtrl, keyJ), "a", "Always"); ok {
		t.Fatal("distinct chord reported conflict")
	}

	// MatchBindingConflict edge cases.
	if _, ok := MatchBindingConflict(Chord{}, "a", "Always", bindings[1], nil); ok {
		t.Fatal("zero candidate matched")
	}
	if _, ok := MatchBindingConflict(shared, "a", "Always", bindings[1], nil); ok {
		t.Fatal("self binding matched")
	}
	if _, ok := MatchBindingConflict(shared, "b", "editorFocus", bindings[0], nil); ok {
		t.Fatal("zero binding chord matched")
	}
	if _, ok := MatchBindingConflict(shared, "b", "editorFocus", bindings[3], nil); ok {
		t.Fatal("disjoint scopes matched")
	}
	if got, ok := MatchBindingConflict(shared, "b", "editorFocus", bindings[1], nil); !ok || got.ID != "a" {
		t.Fatalf("MatchBindingConflict = %+v ok=%v, want a", got, ok)
	}

	// Labels and summaries.
	if action, scope := ConflictLabel(Conflict{ID: "nav.open", Label: "  ", Scope: "Always"}); action != "nav.open" || scope != "" {
		t.Fatalf("ConflictLabel global fallback = (%q, %q)", action, scope)
	}
	if action, scope := ConflictLabel(Conflict{ID: "ed.find", Label: "Find", Scope: " editorFocus "}); action != "Find" || scope != "editorFocus" {
		t.Fatalf("ConflictLabel scoped = (%q, %q)", action, scope)
	}
	joined := JoinConflictLabels([]Conflict{
		{ID: "ed.find", Label: "Find", Scope: "editorFocus"},
		{ID: "global.search", Label: "", Scope: "Always"},
	})
	if joined != "Find (editorFocus), global.search" {
		t.Fatalf("JoinConflictLabels = %q", joined)
	}

	// Zero-allocation verification on hot conflict lookup paths.
	if allocs := testing.AllocsPerRun(100, func() {
		_, _ = idx.FirstConflict(shared, "b", "editorFocus")
	}); allocs != 0 {
		t.Fatalf("BindingIndex.FirstConflict allocated %.2f times/op, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(100, func() {
		_ = idx.AppendConflicts(scratch[:0], shared, "a", "Always")
	}); allocs != 0 {
		t.Fatalf("BindingIndex.AppendConflicts allocated %.2f times/op, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(100, func() {
		_, _ = MatchBindingConflict(shared, "b", "editorFocus", bindings[1], nil)
	}); allocs != 0 {
		t.Fatalf("MatchBindingConflict allocated %.2f times/op, want 0", allocs)
	}
}

func TestRecorderLifecycleNilSafetyAndCaptureFlow(t *testing.T) {
	stdEnv := HostEnv{}
	darwinEnv := HostEnv{IsMac: true, DarwinEditCommands: true}
	macWeb := HostEnv{IsMac: true, SwapCtrlSuper: true}

	// Nil receiver safety across all methods.
	var nilRec *Recorder
	nilRec.Start()
	nilRec.StartImmediate()
	nilRec.Cancel()
	nilRec.CancelRestoreFocus()
	nilRec.CancelWithEscape(true)
	nilRec.DismissNotice()
	nilRec.SyncReservedNotice(NewChord(ModCtrl, KeyW), PlatformStandard, stdEnv, false)
	nilRec.ObserveInput(InputEvent{Kind: InputKeyDown, Key: keyK}, stdEnv)
	nilRec.DeliverPresses(NewChord(ModCtrl, keyK), false, nil)
	nilRec.RetireUndeliveredEscape(nil)
	if nilRec.Recording() || nilRec.CanCompleteCapture() || nilRec.TakeFocusTrigger(false) ||
		nilRec.EscapeHeld() || nilRec.UpdateEscapeHeld(true) || nilRec.HasConflict() ||
		nilRec.HasPendingGen(1) || nilRec.PendingMatches("", "", Chord{}) ||
		nilRec.DiscardPending(1) || nilRec.Notice() != NoticeNone ||
		nilRec.HandleRawKey(InputEvent{Kind: InputKeyDown, Code: codeKeyK}) ||
		nilRec.SyncHeldModifiers(ModCtrl, stdEnv) != 0 ||
		nilRec.HasPendingEscape() ||
		nilRec.EnterPendingConflict("a", "b", Chord{}, Chord{}, Conflict{}) != 0 {
		t.Fatal("nil Recorder violated zero/false contract")
	}
	if _, ok := nilRec.Pending(); ok {
		t.Fatal("nil Recorder returned Pending")
	}
	if was, req := nilRec.SyncRecordingFocus(true, false, false); was || req {
		t.Fatal("nil Recorder SyncRecordingFocus returned true")
	}
	if res := nilRec.Commit(Chord{}, NewChord(ModCtrl, keyK), ChangeRecorded, PlatformStandard, stdEnv, false, true); !res.Notify {
		t.Fatal("nil Recorder Commit lost Notify calculation")
	}
	if act := nilRec.ClassifyCapture(NewChord(0, keyK), false, false); act != CaptureModifierRequired {
		t.Fatalf("nil Recorder ClassifyCapture = %v", act)
	}

	// Start -> SyncRecordingFocus -> focus loss cancels cleanly.
	var r Recorder
	r.Start()
	if !r.Recording() || r.CanCompleteCapture() {
		t.Fatal("Start should be recording with justStarted=true")
	}
	if !r.TakeFocusTrigger(false) || r.TakeFocusTrigger(false) {
		t.Fatal("TakeFocusTrigger should fire once")
	}
	wasRec, reqFocus := r.SyncRecordingFocus(false, false, false)
	if !wasRec || !reqFocus || !r.CanCompleteCapture() {
		t.Fatalf("first SyncRecordingFocus = (%v, %v), canComplete=%v", wasRec, reqFocus, r.CanCompleteCapture())
	}
	// Steady focused frame.
	if wasRec, reqFocus := r.SyncRecordingFocus(true, false, false); !wasRec || reqFocus {
		t.Fatalf("steady SyncRecordingFocus = (%v, %v)", wasRec, reqFocus)
	}
	// Focus left cancels capture.
	if wasRec, reqFocus := r.SyncRecordingFocus(true, true, false); wasRec || reqFocus || r.Recording() {
		t.Fatalf("focus-left did not cancel: wasRec=%v reqFocus=%v recording=%v", wasRec, reqFocus, r.Recording())
	}

	// Escape hold repeats until released.
	r.StartImmediate()
	if act := r.ClassifyCapture(NewChord(0, KeyEscape), true, false); act != CaptureCanceledEscape {
		t.Fatalf("Escape ClassifyCapture = %v", act)
	}
	if r.Recording() || !r.EscapeHeld() || !r.UpdateEscapeHeld(true) || r.UpdateEscapeHeld(false) || r.EscapeHeld() {
		t.Fatal("Escape repeat suppression did not follow keyDown state")
	}

	// Clear, ModifierRequired, and Candidate classification.
	r.StartImmediate()
	if act := r.ClassifyCapture(NewChord(0, KeyBackspace), true, false); act != CaptureClear {
		t.Fatalf("Backspace clearable ClassifyCapture = %v", act)
	}
	if act := r.ClassifyCapture(NewChord(0, keyK), true, false); act != CaptureModifierRequired || r.Notice() != NoticeModifierRequired {
		t.Fatalf("bare K ClassifyCapture = %v notice=%v", act, r.Notice())
	}
	// Cancel clears NoticeModifierRequired.
	r.Cancel()
	if r.Notice() != NoticeNone {
		t.Fatalf("Cancel did not clear NoticeModifierRequired: %v", r.Notice())
	}
	// Commit sets reserved notice and SyncReservedNotice refreshes it.
	ctrlW := NewChord(ModCtrl, KeyW)
	res := r.Commit(Chord{}, ctrlW, ChangeRecorded, PlatformStandard, stdEnv, false, false)
	if !res.Notify || r.Notice() != NoticeReservedBrowser {
		t.Fatalf("Commit(Ctrl+W) = %+v notice=%v", res, r.Notice())
	}
	r.Cancel()
	if r.Notice() != NoticeReservedBrowser {
		t.Fatalf("Cancel cleared reserved notice: %v", r.Notice())
	}
	r.SyncReservedNotice(ctrlW, PlatformStandard, stdEnv, true)
	if r.Notice() != NoticeNone {
		t.Fatalf("SyncReservedNotice(suppress=true) left %v", r.Notice())
	}
	altF4 := NewChord(ModAlt, KeyF4)
	r.Commit(ctrlW, altF4, ChangeRecorded, PlatformStandard, stdEnv, false, true)
	if r.Notice() != NoticeReservedSystem {
		t.Fatalf("Commit(Alt+F4) notice = %v, want NoticeReservedSystem", r.Notice())
	}
	r.DismissNotice()
	if r.Notice() != NoticeNone {
		t.Fatalf("DismissNotice left %v", r.Notice())
	}
	r.CancelRestoreFocus()
	if !r.TakeFocusTrigger(false) {
		t.Fatal("CancelRestoreFocus did not request focus")
	}

	// Darwin Edit menu commands + IME composition + raw key + drag-Escape deferral.
	r.StartImmediate()
	r.ObserveInput(InputEvent{Kind: InputCommand, Text: "copy"}, stdEnv) // ignored on non-darwin
	r.ObserveInput(InputEvent{Kind: InputCommand, Text: "copy"}, darwinEnv)
	var accepted []Chord
	r.DeliverPresses(NewChord(ModSuper, KeyC), false, func(ch Chord) { accepted = append(accepted, ch) })
	if len(accepted) != 1 || accepted[0] != NewChord(ModSuper, KeyC) {
		t.Fatalf("darwin edit command delivery = %+v", accepted)
	}

	// Raw key during IME composition suppressed, Escape still allowed.
	r.ObserveInput(InputEvent{Kind: InputCompose, Text: "ni"}, stdEnv)
	if r.HandleRawKey(InputEvent{Kind: InputKeyDown, Mods: ModCtrl, Code: codeKeyK}) {
		t.Fatal("raw key accepted during composition")
	}
	r.ObserveInput(InputEvent{Kind: InputText, Text: "你"}, stdEnv)
	if !r.HandleRawKey(InputEvent{Kind: InputKeyDown, Mods: ModCtrl, Code: codeKeyK}) {
		t.Fatal("raw key rejected after text commit")
	}
	accepted = accepted[:0]
	r.DeliverPresses(Chord{}, false, func(ch Chord) { accepted = append(accepted, ch) })
	if len(accepted) != 1 || accepted[0] != NewChord(ModCtrl, keyK) {
		t.Fatalf("raw key after composition = %+v", accepted)
	}

	// Native drag Escape retires and flushes trailing raw press.
	r.ObserveInput(InputEvent{Kind: InputKeyDown, Key: KeyEscape}, stdEnv)
	if !r.HandleRawKey(InputEvent{Kind: InputKeyDown, Mods: ModCtrl, Code: codeKeyP}) {
		t.Fatal("trailing raw key rejected")
	}
	accepted = accepted[:0]
	r.RetireUndeliveredEscape(func(ch Chord) { accepted = append(accepted, ch) })
	if len(accepted) != 1 || accepted[0] != NewChord(ModCtrl, keyP) {
		t.Fatalf("RetireUndeliveredEscape flushed = %+v, want [Ctrl+P]", accepted)
	}

	// Physical left/right modifier tracking & macOS Web reconciliation.
	r.ObserveInput(InputEvent{Kind: InputKeyDown, Code: codeSuperLeft}, macWeb)
	r.ObserveInput(InputEvent{Kind: InputKeyDown, Code: codeAltRight}, macWeb)
	if held := r.SyncHeldModifiers(0, macWeb); held != (ModCtrl | ModAlt) {
		t.Fatalf("macWeb held physical Super+Alt = %v, want ModCtrl|ModAlt", held)
	}
	// Non-modifier key press with Mods=0 clears stale physical modifier codes.
	r.ObserveInput(InputEvent{Kind: InputKeyDown, Key: KeyA, Mods: 0}, macWeb)
	if held := r.SyncHeldModifiers(0, macWeb); held != 0 {
		t.Fatalf("bare keydown did not clear physical mods: %v", held)
	}
	// Left+Right Shift tracking and runtime modifier drop reconciliation.
	r.ObserveInput(InputEvent{Kind: InputKeyDown, Code: codeShiftLeft, Mods: ModShift}, stdEnv)
	r.ObserveInput(InputEvent{Kind: InputKeyDown, Code: codeShiftRight, Mods: ModShift}, stdEnv)
	r.ObserveInput(InputEvent{Kind: InputKeyUp, Code: codeShiftLeft, Mods: ModShift}, stdEnv)
	if held := r.SyncHeldModifiers(ModShift, stdEnv); held != ModShift {
		t.Fatalf("releasing left Shift lost right Shift: %v", held)
	}
	// Runtime drop clears Shift group even without KeyUp.
	if held := r.SyncHeldModifiers(0, stdEnv); held != 0 {
		t.Fatalf("runtime drop did not clear Shift: %v", held)
	}
	// Control/Alt/Super right/left codes reconciled on KeyDown with non-zero mods.
	r.ObserveInput(InputEvent{Kind: InputKeyDown, Code: codeControlRight}, stdEnv)
	r.ObserveInput(InputEvent{Kind: InputKeyDown, Code: codeAltLeft, Mods: ModAlt}, stdEnv)
	r.ObserveInput(InputEvent{Kind: InputKeyDown, Code: codeSuperRight, Mods: ModAlt | ModSuper}, stdEnv)
	r.ObserveInput(InputEvent{Kind: InputKeyDown, Key: keyK, Mods: ModAlt}, stdEnv)
	if held := r.SyncHeldModifiers(ModAlt, stdEnv); held != ModAlt {
		t.Fatalf("reconcile on non-modifier key = %v, want ModAlt", held)
	}
	r.ObserveInput(InputEvent{Kind: InputKeyUp, Code: codeAltLeft}, stdEnv)
	if held := r.SyncHeldModifiers(0, stdEnv); held != 0 {
		t.Fatalf("after AltLeft up = %v, want 0", held)
	}
}

func TestRecorderPendingConflictStateMachineAndScratchBounds(t *testing.T) {
	var r Recorder
	prev := NewChord(ModCtrl, keyK)
	cand := NewChord(ModCtrl, keyP)
	conf1 := Conflict{ID: "print", Label: "Print", Scope: "Always"}
	conf2 := Conflict{ID: "preview", Label: "Preview", Scope: "editor"}

	gen1 := r.EnterPendingConflict("open", "editor", prev, cand, conf1)
	if gen1 == 0 || !r.HasConflict() || !r.HasPendingGen(gen1) || !r.PendingMatches("open", "editor", prev) {
		t.Fatal("EnterPendingConflict did not initialize pending state")
	}
	if r.PendingMatches("save", "editor", prev) || r.PendingMatches("open", "editor", NewChord(ModCtrl, keyS)) {
		t.Fatal("PendingMatches matched wrong binding or changed value")
	}
	// Stale generation is ignored.
	if r.DiscardPending(gen1 + 99) {
		t.Fatal("DiscardPending accepted stale generation")
	}
	if res, _ := r.RefreshPending(gen1+99, prev, conf1, true); res != PendingNoChange {
		t.Fatalf("RefreshPending stale gen = %v", res)
	}
	if res, _ := r.ConfirmPending(gen1+99, prev, conf1, true); res != PendingNoChange {
		t.Fatalf("ConfirmPending stale gen = %v", res)
	}

	// Unchanged refresh keeps generation.
	if res, p := r.RefreshPending(gen1, prev, conf1, true); res != PendingNoChange || p.Gen != gen1 {
		t.Fatalf("unchanged refresh = (%v, %+v)", res, p)
	}

	// Replaced conflict advances generation and refuses confirmation on old gen.
	res, next := r.RefreshPending(gen1, prev, conf2, true)
	if res != PendingReplaced || next.Gen <= gen1 || next.Conflict != conf2 {
		t.Fatalf("replacement refresh = (%v, %+v)", res, next)
	}
	gen2 := next.Gen
	if r.HasPendingGen(gen1) || !r.HasPendingGen(gen2) {
		t.Fatal("generation did not advance on replacement")
	}

	// ConfirmPending with replaced conflict bumps gen again instead of committing.
	conf3 := Conflict{ID: "print.sel", Label: "Print Selection", Scope: "editor"}
	res, next = r.ConfirmPending(gen2, prev, conf3, true)
	if res != PendingReplaced || next.Gen <= gen2 || next.Conflict != conf3 {
		t.Fatalf("ConfirmPending replacement = (%v, %+v)", res, next)
	}
	gen3 := next.Gen

	// ConfirmPending when conflict matches confirms as UseAnyway.
	if res, p := r.ConfirmPending(gen3, prev, conf3, true); res != PendingConfirmUseAnyway || p.Candidate != cand {
		t.Fatalf("ConfirmPending match = (%v, %+v)", res, p)
	}
	// ConfirmPending when conflict disappears confirms as Recorded.
	if res, _ := r.ConfirmPending(gen3, prev, Conflict{}, false); res != PendingConfirmRecorded {
		t.Fatalf("ConfirmPending disappeared = %v", res)
	}
	// ConfirmPending when bound value changed cancels and clears retained strings.
	if res, _ := r.ConfirmPending(gen3, NewChord(ModAlt, keyS), conf3, true); res != PendingCanceled || r.HasConflict() {
		t.Fatalf("ConfirmPending value changed = %v, hasConflict=%v", res, r.HasConflict())
	}
	if r.pending != (PendingConflict{}) {
		t.Fatalf("Cancel retained pending metadata strings: %+v", r.pending)
	}

	// RefreshPending cancels when conflict disappears or value changes.
	gen4 := r.EnterPendingConflict("open", "editor", prev, cand, conf1)
	if res, _ := r.RefreshPending(gen4, prev, Conflict{}, false); res != PendingCanceled || r.HasConflict() {
		t.Fatalf("RefreshPending disappeared = %v", res)
	}
	gen5 := r.EnterPendingConflict("open", "editor", prev, cand, conf1)
	if res, _ := r.RefreshPending(gen5, NewChord(ModCtrl, KeyZ), conf1, true); res != PendingCanceled || r.HasConflict() {
		t.Fatalf("RefreshPending value changed = %v", res)
	}
	gen6 := r.EnterPendingConflict("open", "editor", prev, cand, conf1)
	if !r.DiscardPending(gen6) || r.HasConflict() || r.pending != (PendingConflict{}) {
		t.Fatal("DiscardPending did not clear pending conflict and retained strings")
	}

	// Press queue scratch capacity stays bounded after oversized burst and compaction.
	r.StartImmediate()
	for range 200 {
		r.ObserveInput(InputEvent{Kind: InputKeyDown, Mods: ModCtrl, Key: keyK}, HostEnv{})
	}
	if cap(r.presses) <= maxRetainedPressCap {
		t.Fatalf("expected burst to exceed maxRetainedPressCap, got %d", cap(r.presses))
	}
	// Partial drain triggers compaction without panicking or losing items.
	for range 40 {
		r.DeliverPresses(NewChord(ModCtrl, keyK), false, nil)
	}
	r.ObserveInput(InputEvent{Kind: InputKeyDown, Mods: ModCtrl, Key: keyP}, HostEnv{})
	r.Cancel()
	if cap(r.presses) > maxRetainedPressCap || r.pressHead != 0 || len(r.presses) != 0 {
		t.Fatalf("Cancel retained oversized press scratch: len=%d cap=%d head=%d", len(r.presses), cap(r.presses), r.pressHead)
	}

	// Steady-state press push/pop is 0 allocs/op after warmup.
	r.StartImmediate()
	ev := InputEvent{Kind: InputKeyDown, Mods: ModCtrl, Key: keyK}
	ch := NewChord(ModCtrl, keyK)
	r.ObserveInput(ev, HostEnv{})
	r.DeliverPresses(ch, false, nil)
	if allocs := testing.AllocsPerRun(100, func() {
		r.ObserveInput(ev, HostEnv{})
		r.DeliverPresses(ch, false, nil)
	}); allocs != 0 {
		t.Fatalf("steady-state ObserveInput+DeliverPresses allocated %.2f times/op, want 0", allocs)
	}
}

func BenchmarkBindingIndex1000(b *testing.B) {
	chords := RecordableChords()
	const n = 1000
	bindings := make([]Binding, n)
	for i := range n {
		bindings[i] = Binding{
			ID:    fmt.Sprintf("cmd.%d", i),
			Label: fmt.Sprintf("Command %d", i),
			Scope: fmt.Sprintf("scope.%d", i%16),
			Chord: chords[i%len(chords)],
		}
	}
	idx := IndexBindingsFunc(len(bindings), func(i int) Binding { return bindings[i] }, nil)
	var scratch [8]Conflict

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; b.Loop(); i++ {
		target := bindings[i%n]
		_, _ = idx.FirstConflict(target.Chord, "other", target.Scope)
		_ = idx.AppendConflicts(scratch[:0], target.Chord, "other", target.Scope)
	}
}

func TestZoomCommandGrant(t *testing.T) {
	for cmd, key := range map[string]Key{"zoomIn": KeyEqual, "zoomOut": KeyMinus, "resetZoom": Key0} {
		for _, composing := range []bool{false, true} {
			var r Recorder
			r.StartImmediate()
			env := HostEnv{DarwinEditCommands: true, IsMac: true}
			if composing {
				r.ObserveInput(InputEvent{Kind: InputCompose, Text: "x"}, env)
			}
			r.ObserveInput(InputEvent{Kind: InputCommand, Text: cmd}, env)
			want := NewChord(ModSuper, key)
			count := 0
			for range 2 {
				r.DeliverPresses(want, false, func(ch Chord) {
					if ch != want {
						t.Error(ch)
					}
					count++
				})
			}
			if composing && count != 0 || !composing && count != 1 {
				t.Errorf("%s composing=%t accepted %d", cmd, composing, count)
			}
		}
	}
}

func TestModifiedEscapeRetiresBeforeRaw(t *testing.T) {
	var r Recorder
	r.StartImmediate()
	r.ObserveInput(InputEvent{Kind: InputKeyDown, Mods: ModShift, Key: KeyEscape}, HostEnv{})
	if !r.HandleRawKey(InputEvent{Kind: InputKeyDown, Mods: ModCtrl, Code: codeKeyK}) {
		t.Fatal("raw unclaimed")
	}

	var got Chord
	r.RetireUndeliveredEscape(func(ch Chord) { got = ch })
	if got != NewChord(ModCtrl, KeyA+('K'-'A')) {
		t.Fatal(got)
	}
}

var retainedParts []string

func TestPartsAllocation(t *testing.T) {
	ch := NewChord(knownModifiers, KeyC)
	if n := testing.AllocsPerRun(100, func() { retainedParts = ch.Parts(PlatformStandard, HostEnv{}) }); n > 1 {
		t.Errorf("Parts allocated %v times", n)
	}
}

func BenchmarkScopedRows(b *testing.B) {
	for _, n := range []int{100, 1000, 3000} {
		rows := make([]Binding, n)
		for i := range rows {
			id := fmt.Sprintf("scope-%04d", i)
			rows[i] = Binding{ID: id, Scope: id, Chord: NewChord(ModCtrl, KeyC)}
		}
		idx := IndexBindingsFunc(n, func(i int) Binding { return rows[i] }, nil)
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			for b.Loop() {
				for _, r := range rows {
					if _, ok := idx.FirstConflict(r.Chord, r.ID, r.Scope); ok {
						b.Fatal("unexpected conflict")
					}
				}
			}
		})
	}
}

func TestLargeScopedBucketPreservesFoldAndOrder(t *testing.T) {
	ch := NewChord(ModCtrl, KeyC)
	at := func(i int) Binding {
		return Binding{Chord: ch, ID: fmt.Sprint(i), Scope: []string{"Σ", "Global", "ς", "σ", "K", "K", "*", "x"}[i%8]}
	}
	index := IndexBindingsFunc(64, at, nil)
	scan := IndexBindingsFunc(64, at, ScopesCollide)
	for _, scope := range []string{" σ ", "ς", "k", "K", "global", "*", "X", "none"} {
		got := index.AppendConflicts(nil, ch, "1", scope)
		want := scan.AppendConflicts(nil, ch, "1", scope)
		if !slices.Equal(got, want) {
			t.Fatalf("scope %q: got %v want %v", scope, got, want)
		}
	}
}
