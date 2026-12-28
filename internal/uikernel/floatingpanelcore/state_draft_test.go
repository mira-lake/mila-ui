package floatingpanelcore

import (
	"errors"
	"math"
	"testing"
	"time"
)

func TestStateLifecycleCloseFocusAndMotion(t *testing.T) {
	var s State
	if s.IsOpen() || s.DrainPendingCloses() != 0 || s.MarkEntered() {
		t.Fatal("closed zero State reported active behavior")
	}

	s.BeginOpen()
	gen1 := s.OpenGeneration()
	if !s.IsOpen() || gen1 != 1 || !s.MatchesGeneration(1) || s.MatchesGeneration(2) {
		t.Fatalf("BeginOpen state invalid: open=%v gen=%d", s.IsOpen(), gen1)
	}
	if !s.MarkEntered() || s.MarkEntered() {
		t.Fatal("MarkEntered must return true exactly once per open generation")
	}

	// Height recording ignores non-finite/non-positive values.
	nan := float32(math.NaN())
	s.RecordPanelHeight(nan)
	s.RecordPanelHeight(-5)
	if s.LastPanelHeight() != 0 {
		t.Fatalf("invalid height recorded: %v", s.LastPanelHeight())
	}
	s.RecordPanelHeight(210)
	if s.LastPanelHeight() != 210 {
		t.Fatalf("height = %v, want 210", s.LastPanelHeight())
	}

	// EffectiveAnchor prefers valid measured rect, else LastAnchor.
	snap := AnchorSnapshot{Bounds: Rect{X: 10, Y: 20, W: 80, H: 30}, WindowW: 600, WindowH: 400}
	s.SetLastAnchor(snap)
	s.SetLastOwner(snap)
	if s.LastAnchor() != snap || s.LastOwner() != snap {
		t.Fatal("snapshot getter/setter mismatch")
	}
	if got := s.EffectiveAnchor(Rect{}); got != snap.Bounds {
		t.Fatalf("EffectiveAnchor(zero) = %+v, want %+v", got, snap.Bounds)
	}
	measured := Rect{X: 50, Y: 60, W: 90, H: 25}
	if got := s.EffectiveAnchor(measured); got != measured {
		t.Fatalf("EffectiveAnchor(valid) = %+v, want %+v", got, measured)
	}

	s.RecordMorphOffset(12, -8)
	ex, ey := s.ExitMorph()
	if math.Abs(float64(ex-5.4)) > 1e-4 || math.Abs(float64(ey+3.6)) > 1e-4 {
		t.Fatalf("ExitMorph = (%v, %v)", ex, ey)
	}

	// Closing starts exit glide when entered and motion is enabled.
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if rem, closing := s.ClosingRemaining(false, base); closing || rem != 0 {
		t.Fatalf("open panel reported closing: rem=%v closing=%v", rem, closing)
	}
	s.Dismiss()
	s.Dismiss() // second Dismiss must not increment PendingCloses
	if s.IsOpen() || !s.NeedsReturnFocus() || s.DrainPendingCloses() != 1 || s.DrainPendingCloses() != 0 {
		t.Fatal("Dismiss / DrainPendingCloses mismatch")
	}
	first := s.BeginClose(false, base, 115*time.Millisecond)
	if first != 0 || s.NeedsReturnFocus() {
		t.Fatalf("BeginClose first=%d needsReturnFocus=%v", first, s.NeedsReturnFocus())
	}
	rem, closing := s.ClosingRemaining(false, base.Add(30*time.Millisecond))
	if !closing || rem != 85*time.Millisecond {
		t.Fatalf("mid-exit = (%v, %v), want (85ms, true)", rem, closing)
	}
	// Enabling reduceMotion mid-exit settles immediately.
	if rem, closing := s.ClosingRemaining(true, base.Add(30*time.Millisecond)); closing || rem != 0 {
		t.Fatalf("reduceMotion settle = (%v, %v), want (0, false)", rem, closing)
	}
	// After settle, ClosingUntil stays cleared even if reduceMotion turns off.
	if rem, closing := s.ClosingRemaining(false, base.Add(40*time.Millisecond)); closing || rem != 0 {
		t.Fatalf("post-settle closing = (%v, %v), want (0, false)", rem, closing)
	}

	// Anchor loss skips slot 0 and suppresses exit glide.
	s.BeginOpen()
	s.MarkEntered()
	s.MarkAnchorLost()
	if s.IsOpen() || !s.anchorLost || s.DrainPendingCloses() != 1 {
		t.Fatal("MarkAnchorLost failed")
	}
	if first := s.BeginClose(false, base, 115*time.Millisecond); first != 1 {
		t.Fatalf("BeginClose after AnchorLost first = %d, want 1", first)
	}
	if _, closing := s.ClosingRemaining(false, base); closing {
		t.Fatal("AnchorLost must suppress exit glide")
	}

	// Owner unavailable closes and suspends focus return.
	s.BeginOpen()
	s.MarkOwnerUnavailable()
	if s.IsOpen() || s.NeedsReturnFocus() || s.DrainPendingCloses() != 1 {
		t.Fatal("MarkOwnerUnavailable mismatch")
	}

	// SuspendHidden preserves open state while marking generation entered.
	s.BeginOpen()
	s.SuspendHidden()
	if !s.IsOpen() || s.MarkEntered() {
		t.Fatal("SuspendHidden must keep open and mark current generation entered")
	}
}

func TestFocusCandidateSelection(t *testing.T) {
	var s State
	candidates := [3]FocusCandidate{
		{Present: true, Resolved: true, Disabled: true},
		{Present: true, Duplicate: true, Resolved: true},
		{Present: true, Resolved: false, Bounds: Rect{W: 100, H: 0}},
	}
	idx, ok := s.SelectFocusCandidate(candidates, -1)
	if !ok || idx != 2 || s.FocusReturnNext() != 3 {
		t.Fatalf("SelectFocusCandidate = (%d, %v), next=%d", idx, ok, s.FocusReturnNext())
	}

	// Starting past end finds no candidate.
	if idx, ok := s.SelectFocusCandidate(candidates, s.FocusReturnNext()); ok || idx != -1 {
		t.Fatalf("exhausted candidates = (%d, %v), want (-1, false)", idx, ok)
	}

	// Unresolved candidate with zero/non-finite bounds is ineligible.
	none := [3]FocusCandidate{
		{Present: false},
		{Present: true, Resolved: false, Bounds: Rect{W: 0, H: 0}},
		{Present: true, Resolved: false, Bounds: Rect{W: float32(math.NaN()), H: -1}},
	}
	if idx, ok := s.SelectFocusCandidate(none, 0); ok || idx != -1 {
		t.Fatalf("ineligible candidates = (%d, %v), want (-1, false)", idx, ok)
	}
}

func TestDraftSourceTokenAndSelection(t *testing.T) {
	var s State
	src1 := Source{ID: "doc-1", Revision: 1, Value: "Hello 你好"}

	// Fresh BeginOpen awaits source; pre-filled SetDraft survives initial SyncSource.
	s.BeginOpen()
	if s.DraftToken().Valid() || s.ActiveSource() != (Source{}) {
		t.Fatal("awaitingSource session must not expose token or source")
	}
	if s.ReplaceDraft("doc-1", "Nope") {
		t.Fatal("awaitingSource must reject ReplaceDraft")
	}
	s.SetDraft("Prefilled")
	s.SyncSource(src1)
	if s.Draft != "Prefilled" || s.ActiveSource() != src1 {
		t.Fatalf("preset draft lost: draft=%q src=%+v", s.Draft, s.ActiveSource())
	}

	// Token matches current session and rejects stale revision/generation/empty.
	tok := s.DraftToken()
	if !tok.Valid() || !s.ReplaceDraftForToken(tok, "Updated") || s.Draft != "Updated" {
		t.Fatalf("valid token replacement failed: tok=%+v draft=%q", tok, s.Draft)
	}
	if s.ReplaceDraftForToken(DraftToken{}, "Zero") {
		t.Fatal("zero token accepted")
	}

	// Revision bump resets draft and invalidates prior token.
	src1Rev2 := Source{ID: "doc-1", Revision: 2, Value: "External"}
	s.SyncSource(src1Rev2)
	if s.Draft != "External" || s.ReplaceDraftForToken(tok, "Stale") {
		t.Fatalf("revision bump did not reset or reject stale token: draft=%q", s.Draft)
	}

	// Selection consumption for single-line vs multiline vs SelectDraft vs SetDraft.
	s.OpenDraft(src1)
	if !s.HasFocusInput() || !s.ConsumeFocusInput() || s.ConsumeFocusInput() {
		t.Fatal("ConsumeFocusInput mismatch")
	}
	start, end, apply := s.ConsumeTextSelection(false)
	if !apply || start != 8 || end != 0 {
		t.Fatalf("single-line SelectionOnOpen = (%d, %d, %v), want (8, 0, true)", start, end, apply)
	}
	if _, _, apply := s.ConsumeTextSelection(false); apply {
		t.Fatal("selection not cleared after consume")
	}

	s.OpenDraft(src1)
	start, end, apply = s.ConsumeTextSelection(true)
	if !apply || start != 8 || end != 8 {
		t.Fatalf("multiline SelectionOnOpen = (%d, %d, %v), want (8, 8, true)", start, end, apply)
	}

	s.SelectDraft()
	start, end, apply = s.ConsumeTextSelection(true)
	if !apply || start != 8 || end != 0 {
		t.Fatalf("multiline SelectDraft = (%d, %d, %v), want (8, 0, true)", start, end, apply)
	}

	// Error helpers.
	s.SetError("Required")
	if s.Error() != "Required" || !s.HasFocusInput() {
		t.Fatalf("SetError failed: err=%q focus=%v", s.Error(), s.HasFocusInput())
	}
	s.ClearErrorForSession(s.OpenGeneration()+1, s.Epoch())
	if s.Error() != "Required" {
		t.Fatal("mismatched session cleared error")
	}
	s.ClearErrorForSession(s.OpenGeneration(), s.Epoch())
	if s.Error() != "" {
		t.Fatal("matching session did not clear error")
	}
	s.SetError("Again")
	s.ClearError()
	if s.Error() != "" {
		t.Fatal("ClearError failed")
	}

	// Source ID switch while open closes session and resets draft.
	s.SyncSource(Source{ID: "doc-2", Revision: 1, Value: "Next"})
	if s.IsOpen() || s.Draft != "Next" || s.DrainPendingCloses() != 1 {
		t.Fatalf("ID switch failed: open=%v draft=%q", s.IsOpen(), s.Draft)
	}

	// Closed SyncSource tracks initial binding and value changes.
	var closed State
	closed.SyncSource(Source{ID: "a", Revision: 1, Value: "v1"})
	if closed.Draft != "v1" {
		t.Fatalf("initial closed sync draft=%q", closed.Draft)
	}
	closed.SyncSource(Source{ID: "a", Revision: 1, Value: "v2"})
	if closed.Draft != "v2" {
		t.Fatalf("closed value change draft=%q", closed.Draft)
	}
	// SelectDraft while closed is a no-op.
	closed.SelectDraft()
	if closed.HasFocusInput() || closed.ConsumeFocusInput() {
		t.Fatal("SelectDraft while closed must be a no-op")
	}
	// ReplaceDraft while closed or with empty ID fails.
	if closed.ReplaceDraft("a", "x") || closed.ReplaceDraft("", "x") {
		t.Fatal("ReplaceDraft while closed must return false")
	}

	// BeginOpen followed by SyncSource without SetDraft resets draft from source.
	closed.BeginOpen()
	closed.SyncSource(Source{ID: "a", Revision: 1, Value: "fresh"})
	if closed.Draft != "fresh" || !closed.ReplaceDraft("a", "replaced") || closed.Draft != "replaced" {
		t.Fatalf("fresh open sync/replace failed: draft=%q", closed.Draft)
	}
}

func TestTextSpecKeyRoutingAndConfirm(t *testing.T) {
	// TextSpec defaults & custom labels.
	single := ResolveTextSpec(TextSpecInput{Title: "Rename", MinLines: 0, MaxLines: 2})
	if single.Label != "Rename" || single.SubmitLocaleKey != "floatingPanelSave" ||
		single.CancelLocaleKey != "floatingPanelCancel" || single.MinLines != 3 || single.MaxLines != 6 {
		t.Fatalf("single spec = %+v", single)
	}
	multi := ResolveTextSpec(TextSpecInput{
		Title: "Note", Label: "Body", SubmitLabel: "Post", CancelLabel: "Discard",
		Multiline: true, MinLines: 8, MaxLines: 4,
	})
	if multi.Label != "Body" || multi.SubmitLocaleKey != "" || multi.CancelLocaleKey != "" ||
		multi.MinLines != 8 || multi.MaxLines != 8 {
		t.Fatalf("multi spec = %+v", multi)
	}
	multiDefaults := ResolveTextSpec(TextSpecInput{Multiline: true, MinLines: 2, MaxLines: 10})
	if multiDefaults.SubmitLocaleKey != "floatingPanelSubmit" || multiDefaults.CancelLocaleKey != "floatingPanelBack" ||
		multiDefaults.MinLines != 2 || multiDefaults.MaxLines != 10 {
		t.Fatalf("multiDefaults spec = %+v", multiDefaults)
	}

	if !ShowShiftedPlaceholder("Hint", "", false, true, false) ||
		ShowShiftedPlaceholder("", "", false, true, false) ||
		ShowShiftedPlaceholder("Hint", "x", false, true, false) ||
		ShowShiftedPlaceholder("Hint", "", true, true, false) ||
		ShowShiftedPlaceholder("Hint", "", false, false, false) ||
		ShowShiftedPlaceholder("Hint", "", false, true, true) {
		t.Fatal("ShowShiftedPlaceholder truth table mismatch")
	}

	// TextKey routing matrix.
	if got := EvaluateTextKey(TextKeyInput{Kind: TextKeyOther}); got != (TextKeyDecision{}) {
		t.Fatalf("TextKeyOther = %+v", got)
	}
	if got := EvaluateTextKey(TextKeyInput{Kind: TextKeyEnter, SessionCurrent: false}); got != (TextKeyDecision{Consumed: true}) {
		t.Fatalf("stale Enter = %+v", got)
	}
	if got := EvaluateTextKey(TextKeyInput{Kind: TextKeyEscape, SessionCurrent: true, Composing: true}); got != (TextKeyDecision{Consumed: true}) {
		t.Fatalf("composing Escape = %+v", got)
	}
	if got := EvaluateTextKey(TextKeyInput{Kind: TextKeyEscape, SessionCurrent: true}); got != (TextKeyDecision{Action: TextKeyClose, Consumed: true}) {
		t.Fatalf("valid Escape = %+v", got)
	}
	if got := EvaluateTextKey(TextKeyInput{Kind: TextKeyEnter, SessionCurrent: true}); got != (TextKeyDecision{Action: TextKeyConfirm, Consumed: true}) {
		t.Fatalf("single-line Enter = %+v", got)
	}
	if got := EvaluateTextKey(TextKeyInput{Kind: TextKeyEnter, SessionCurrent: true, HasAnyMod: true}); got != (TextKeyDecision{}) {
		t.Fatalf("single-line modified Enter = %+v", got)
	}
	if got := EvaluateTextKey(TextKeyInput{Kind: TextKeyEnter, SessionCurrent: true, Busy: true}); got != (TextKeyDecision{Consumed: true}) {
		t.Fatalf("busy Enter = %+v", got)
	}
	if got := EvaluateTextKey(TextKeyInput{Kind: TextKeyEnter, Multiline: true, SessionCurrent: true}); got != (TextKeyDecision{}) {
		t.Fatalf("multiline plain Enter = %+v", got)
	}
	if got := EvaluateTextKey(TextKeyInput{Kind: TextKeyEnter, Multiline: true, HasSubmitMod: true, HasAnyMod: true, SessionCurrent: true}); got != (TextKeyDecision{Action: TextKeyConfirm, Consumed: true}) {
		t.Fatalf("multiline Ctrl+Enter = %+v", got)
	}
	if got := EvaluateTextKey(TextKeyInput{Kind: TextKeyEnter, Multiline: true, HasSubmitMod: true, HasAnyMod: true, SessionCurrent: true, Busy: true}); got != (TextKeyDecision{Consumed: true}) {
		t.Fatalf("multiline busy Ctrl+Enter = %+v", got)
	}

	// PrepareConfirm / FinishConfirm.
	var st State
	src := Source{ID: "id-1", Revision: 2, Value: "Alpha"}
	st.OpenDraft(src)
	if _, invoke := st.PrepareConfirm(src, "Beta", false, false); invoke || st.IsOpen() || st.Draft != "Beta" {
		t.Fatal("PrepareConfirm without OnConfirm must close without invoking")
	}
	st.OpenDraft(src)
	st.SetError("Stale")
	if _, invoke := st.PrepareConfirm(src, "Alpha", true, false); invoke || st.IsOpen() || st.Error() != "" {
		t.Fatal("unchanged PrepareConfirm must clear error and close")
	}
	st.OpenDraft(src)
	ch, invoke := st.PrepareConfirm(src, "Alpha", true, true)
	if !invoke || ch != (Change{ID: "id-1", Revision: 2, Value: "Alpha"}) {
		t.Fatalf("ConfirmUnchanged = (%+v, %v)", ch, invoke)
	}
	if closed := st.FinishConfirm(st.OpenGeneration(), st.Epoch(), errors.New("Bad input")); closed || !st.IsOpen() || st.Error() != "Bad input" || !st.HasFocusInput() {
		t.Fatal("FinishConfirm error handling failed")
	}
	// Empty-string non-nil error still keeps panel open.
	if closed := st.FinishConfirm(st.OpenGeneration(), st.Epoch(), errors.New("")); closed || !st.IsOpen() || st.Error() != "" || !st.HasFocusInput() {
		t.Fatal("FinishConfirm empty error string must still keep panel open")
	}
	// Stale generation/epoch during callback is ignored.
	oldGen, oldEpoch := st.OpenGeneration(), st.Epoch()
	st.SetDraft("Replaced during callback")
	if closed := st.FinishConfirm(oldGen, oldEpoch, nil); closed || !st.IsOpen() || st.Draft != "Replaced during callback" {
		t.Fatal("FinishConfirm did not ignore superseded session")
	}
	if closed := st.FinishConfirm(st.OpenGeneration(), st.Epoch(), nil); !closed || st.IsOpen() || st.Error() != "" {
		t.Fatal("FinishConfirm nil error did not close")
	}
}

func TestHotStateAndActionPathsZeroAllocs(t *testing.T) {
	var s State
	src := Source{ID: "doc-1", Revision: 1, Value: "Draft title"}
	s.OpenDraft(src)
	gen, ep := s.OpenGeneration(), s.Epoch()
	candidates := [3]FocusCandidate{
		{Present: true, Resolved: true, Disabled: true},
		{Present: true, Resolved: true, Disabled: false},
		{Present: true, Duplicate: true},
	}
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	if allocs := testing.AllocsPerRun(200, func() {
		_ = s.MatchesSession(gen, ep)
		_ = s.DraftToken()
		_, _ = s.SelectFocusCandidate(candidates, 0)
		_, _ = s.ClosingRemaining(false, now)
		_ = EvaluateTextKey(TextKeyInput{
			Kind: TextKeyEnter, SessionCurrent: true,
		})
	}); allocs != 0 {
		t.Errorf("hot state/action loop allocated %.1f times/op, want 0", allocs)
	}
}

func TestSelectBeforeFirstSource(t *testing.T) {
	for _, selectAll := range []bool{false, true} {
		var s State
		s.BeginOpen()
		if selectAll {
			s.SelectDraft()
		}
		src := Source{ID: "a", Value: "a文c"}
		s.SyncSource(src)
		wantEnd := 3
		if selectAll {
			wantEnd = 0
		}
		if start, end, ok := s.ConsumeTextSelection(true); !ok || start != 3 || end != wantEnd {
			t.Errorf("selectAll=%v got (%d,%d,%v)", selectAll, start, end, ok)
		}
		s.SelectDraft()
		src.Revision++
		s.SyncSource(src)
		if start, end, ok := s.ConsumeTextSelection(true); !ok || start != 3 || end != 3 {
			t.Errorf("new revision got (%d,%d,%v)", start, end, ok)
		}
	}
}

type confirmError func()

func (f confirmError) Error() string { f(); return "old error" }

func TestConfirmErrorChangesSession(t *testing.T) {
	for _, reopen := range []bool{false, true} {
		var s State
		s.OpenDraft(Source{ID: "old"})
		err := confirmError(func() {
			s.Dismiss()
			if reopen {
				s.OpenDraft(Source{ID: "next"})
				s.ConsumeFocusInput()
			}
		})
		if s.FinishConfirm(s.OpenGeneration(), s.Epoch(), err) || s.Error() != "" || s.HasFocusInput() || s.IsOpen() != reopen {
			t.Errorf("reopen=%v error=%q focus=%v open=%v", reopen, s.Error(), s.HasFocusInput(), s.IsOpen())
		}
	}
}

func TestResolveTextSpecIgnoresWhitespaceOnlyOverrides(t *testing.T) {
	for _, multiline := range []bool{false, true} {
		wantSubmitKey := "floatingPanelSave"
		wantCancelKey := "floatingPanelCancel"
		if multiline {
			wantSubmitKey = "floatingPanelSubmit"
			wantCancelKey = "floatingPanelBack"
		}
		spec := ResolveTextSpec(TextSpecInput{
			Title:       "Rename",
			Label:       "   ",
			SubmitLabel: "\u3000",
			CancelLabel: "\t\n ",
			Multiline:   multiline,
		})
		if spec.Label != "Rename" || spec.SubmitLabel != "" || spec.SubmitLocaleKey != wantSubmitKey ||
			spec.CancelLabel != "" || spec.CancelLocaleKey != wantCancelKey {
			t.Fatalf("multiline=%t: whitespace overrides leaked into spec: %+v", multiline, spec)
		}

		kept := ResolveTextSpec(TextSpecInput{
			Title:       "Rename",
			Label:       "  Field name  ",
			SubmitLabel: "  Save now  ",
			CancelLabel: "  Keep old  ",
			Multiline:   multiline,
		})
		if kept.Label != "  Field name  " || kept.SubmitLabel != "  Save now  " || kept.SubmitLocaleKey != "" ||
			kept.CancelLabel != "  Keep old  " || kept.CancelLocaleKey != "" {
			t.Fatalf("multiline=%t: non-blank overrides altered: %+v", multiline, kept)
		}
	}
}

func TestBeginOpenClearsPriorSessionDraftAndError(t *testing.T) {
	var s State
	s.OpenDraft(Source{ID: "a", Revision: 1, Value: "Alpha"})
	s.SetDraft("Unsaved A")
	s.SetError("Invalid A")
	s.Dismiss()
	if s.Draft != "Unsaved A" {
		t.Fatalf("Dismiss altered draft: %q", s.Draft)
	}

	s.BeginOpen()
	if s.ActiveSource() != (Source{}) || s.Draft != "" || s.Error() != "" || s.DraftToken().Valid() {
		t.Fatalf("BeginOpen leaked prior session state: src=%+v draft=%q err=%q tok=%+v",
			s.ActiveSource(), s.Draft, s.Error(), s.DraftToken())
	}

	// Preset draft after BeginOpen still survives initial SyncSource.
	s.SetDraft("Preset B")
	srcB := Source{ID: "b", Revision: 1, Value: "Beta"}
	s.SyncSource(srcB)
	if s.Draft != "Preset B" || s.Error() != "" || s.ActiveSource() != srcB {
		t.Fatalf("preset after BeginOpen failed: draft=%q err=%q src=%+v", s.Draft, s.Error(), s.ActiveSource())
	}
}

func TestSanitizeResumedSelection(t *testing.T) {
	cases := []struct {
		name             string
		text             string
		start, end       int
		rtl              bool
		wantStart, wantE int
	}{
		{
			name:      "pure LTR selection preserved",
			text:      "abcdef",
			start:     2,
			end:       4,
			wantStart: 2,
			wantE:     4,
		},
		{
			name:      "pure LTR full selection preserved",
			text:      "Hello 世界",
			start:     0,
			end:       8,
			wantStart: 0,
			wantE:     8,
		},
		{
			name:      "collapsed caret in bidi text preserved",
			text:      "abc אבג def",
			start:     6,
			end:       6,
			wantStart: 6,
			wantE:     6,
		},
		{
			name:      "mixed Hebrew selection collapses to caret",
			text:      "abc אבג def",
			start:     4,
			end:       8,
			wantStart: 8,
			wantE:     8,
		},
		{
			name:      "bounding full range with trailing RTL collapses",
			text:      "a אבג",
			start:     0,
			end:       5,
			wantStart: 5,
			wantE:     5,
		},
		{
			name:      "Arabic script collapses",
			text:      "hello مرحبا",
			start:     2,
			end:       9,
			wantStart: 9,
			wantE:     9,
		},
		{
			name:      "explicit bidi override collapses",
			text:      "hello \u202Eworld",
			start:     3,
			end:       10,
			wantStart: 10,
			wantE:     10,
		},
		{
			name:      "multiline pure LTR paragraph preserved when another paragraph has RTL",
			text:      "hello world\nabc אבג def",
			start:     6,
			end:       11,
			wantStart: 6,
			wantE:     11,
		},
		{
			name:      "multiline selection entering RTL paragraph collapses",
			text:      "hello world\nabc אבג def",
			start:     6,
			end:       12,
			wantStart: 12,
			wantE:     12,
		},
		{
			name:      "multiline selection inside RTL paragraph collapses",
			text:      "hello world\nabc אבג def",
			start:     16,
			end:       20,
			wantStart: 20,
			wantE:     20,
		},
		{
			name:      "neutral-only text in LTR direction preserved",
			text:      "123 456",
			start:     1,
			end:       5,
			rtl:       false,
			wantStart: 1,
			wantE:     5,
		},
		{
			name:      "neutral-only text in RTL direction collapses",
			text:      "123 456",
			start:     1,
			end:       5,
			rtl:       true,
			wantStart: 5,
			wantE:     5,
		},
		{
			name:      "strong LTR text in RTL direction preserved",
			text:      "hello 123",
			start:     0,
			end:       5,
			rtl:       true,
			wantStart: 0,
			wantE:     5,
		},
		{
			name:      "strong LTR line with trailing newline in RTL direction preserved",
			text:      "hello\n",
			start:     0,
			end:       6,
			rtl:       true,
			wantStart: 0,
			wantE:     6,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotStart, gotEnd := SanitizeResumedSelection(tc.text, tc.start, tc.end, tc.rtl)
			if gotStart != tc.wantStart || gotEnd != tc.wantE {
				t.Fatalf("SanitizeResumedSelection(%q, %d, %d, %t) = (%d, %d), want (%d, %d)",
					tc.text, tc.start, tc.end, tc.rtl, gotStart, gotEnd, tc.wantStart, tc.wantE)
			}
		})
	}
}
