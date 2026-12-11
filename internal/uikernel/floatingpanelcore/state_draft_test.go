package floatingpanelcore

import (
	"errors"
	"math"
	"testing"
	"time"
)

func TestTriggerBindingRebindWhileHeld(t *testing.T) {
	type target struct {
		id  int
		gen uint64
	}
	var b TriggerBinding[target]

	if !b.Sync(target{1, 0}, false, false) {
		t.Fatal("initial idle enabled trigger should accept")
	}
	if b.Sync(target{1, 0}, false, true) {
		t.Fatal("disabled trigger must not accept")
	}
	// Press on target 1, then rebind to target 2 while held.
	if !b.Sync(target{1, 0}, true, false) {
		t.Fatal("same target while pressed should accept")
	}
	if b.Sync(target{2, 0}, true, false) {
		t.Fatal("rebound target while pressed must be rejected")
	}
	// Switching back to target 1 before release stays canceled.
	if b.Sync(target{1, 0}, true, false) {
		t.Fatal("switching back before release must stay canceled")
	}
	// Release frame stays rejected and clears cancellation.
	if b.Sync(target{1, 0}, false, false) {
		t.Fatal("release frame after rebind must be rejected")
	}
	// Fresh click succeeds.
	if !b.Sync(target{1, 0}, false, false) {
		t.Fatal("fresh build after release should accept")
	}
}

func TestStateLifecycleCloseFocusAndMotion(t *testing.T) {
	var s State
	tok1 := s.EnsureKeyToken()
	if tok1 == 0 || s.EnsureKeyToken() != tok1 {
		t.Fatalf("EnsureKeyToken not stable: %d", tok1)
	}

	if s.IsOpen() || s.DrainPendingCloses() != 0 || s.MarkEntered() || s.NeedsRelayout(10, 20, Rect{}, Rect{}) {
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
	if !s.NeedsRelayout(220, 210, measured, measured) || !s.NeedsRelayout(210, 210, measured, snap.Bounds) || s.NeedsRelayout(210, 210, measured, measured) {
		t.Fatal("NeedsRelayout mismatch")
	}
	// Consecutive NaN heights or rects must NOT loop invalidation; recovery to a valid value MUST invalidate.
	if s.NeedsRelayout(nan, nan, measured, measured) {
		t.Fatal("consecutive NaN heights must not trigger relayout loop")
	}
	if s.NeedsRelayout(0, -10, measured, measured) {
		t.Fatal("consecutive non-positive heights must not trigger relayout")
	}
	if !s.NeedsRelayout(180, nan, measured, measured) {
		t.Fatal("recovery from NaN height to valid height must request relayout")
	}
	if !s.NeedsRelayout(nan, 180, measured, measured) {
		t.Fatal("transition from valid height to NaN must request one relayout")
	}
	nanRect := Rect{X: nan, Y: 10, W: 80, H: 30}
	if s.NeedsRelayout(210, 210, nanRect, nanRect) {
		t.Fatal("consecutive NaN anchor rects must not trigger relayout loop")
	}
	if !s.NeedsRelayout(210, 210, measured, nanRect) {
		t.Fatal("recovery from NaN anchor rect to valid rect must request relayout")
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
	s.Close()
	s.Close() // second Close must not increment PendingCloses
	if s.IsOpen() || !s.NeedsReturnFocus() || s.DrainPendingCloses() != 1 || s.DrainPendingCloses() != 0 {
		t.Fatal("Close / DrainPendingCloses mismatch")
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
	if s.IsOpen() || !s.AnchorLost() || s.DrainPendingCloses() != 1 {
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

func TestTextSpecKeyRoutingPendingActionAndConfirm(t *testing.T) {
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

	// PendingAction 3-stage pipeline + guards + nil safety.
	var nilAct *PendingAction
	if nilAct.Queue(ActionSubmit, 1, 1, true, false) ||
		nilAct.QueueSubmitText("x", 1, 1, true, false) ||
		nilAct.AdvanceQueuedPaint() ||
		nilAct.AdvanceArmedPaint(true, true, true) {
		t.Fatal("nil PendingAction accepted mutation")
	}
	if _, ok := nilAct.PrepareDispatch(false, 1, 1); ok {
		t.Fatal("nil PendingAction reported active")
	}
	if _, _, _, ok := nilAct.TakeReady(1, 1, true, true, false, true, false); ok {
		t.Fatal("nil PendingAction returned ready")
	}

	var p PendingAction
	if p.Queue(ActionNone, 1, 1, true, false) || p.Queue(ActionSubmit, 1, 1, false, false) || p.Queue(ActionSubmit, 1, 1, true, true) {
		t.Fatal("invalid Queue succeeded")
	}
	if p.QueueSubmitText("x", 1, 1, false, false) || p.QueueSubmitText("x", 1, 1, true, true) {
		t.Fatal("invalid QueueSubmitText succeeded")
	}
	if !p.Queue(ActionSubmit, 1, 2, true, false) || p.Queue(ActionCancel, 1, 2, true, false) || p.QueueSubmitText("x", 1, 2, true, false) {
		t.Fatal("Queue duplicate guard failed")
	}
	// Busy during PrepareDispatch clears queued submit.
	if _, active := p.PrepareDispatch(true, 1, 2); active || p.kind != ActionNone {
		t.Fatalf("PrepareDispatch(busy) did not clear submit: %+v", p)
	}
	// Stale generation/epoch during PrepareDispatch clears queued text and releases retained string.
	if !p.QueueSubmitText("captured", 1, 2, true, false) {
		t.Fatal("QueueSubmitText failed")
	}
	if _, active := p.PrepareDispatch(false, 1, 3); active || p.kind != ActionNone || p.value != "" || p.hasValue {
		t.Fatalf("PrepareDispatch(stale epoch) did not clear value: %+v", p)
	}
	// Cancel survives busy.
	if !p.Queue(ActionCancel, 1, 3, true, true) {
		t.Fatal("Cancel must queue even while busy")
	}
	if stage, active := p.PrepareDispatch(true, 1, 3); !active || stage != StageQueued {
		t.Fatalf("PrepareDispatch(busy cancel) = (%v, %v)", stage, active)
	}
	if !p.AdvanceQueuedPaint() || p.AdvanceQueuedPaint() {
		t.Fatal("AdvanceQueuedPaint stage transition mismatch")
	}
	if !p.AdvanceArmedPaint(true, false, true) || p.kind != ActionNone {
		t.Fatalf("AdvanceArmedPaint unavailable did not clear: %+v", p)
	}

	// Full submit pipeline through TakeReady with key-captured text.
	p.QueueSubmitText("typed-enter", 2, 5, true, false)
	p.AdvanceQueuedPaint()
	p.AdvanceArmedPaint(true, true, true)
	if p.AdvanceArmedPaint(true, true, true) {
		t.Fatal("AdvanceArmedPaint succeeded outside StageArmed")
	}
	// TakeReady rejects when session mismatches and clears retained value.
	if kind, val, hasVal, ok := p.TakeReady(2, 6, true, true, false, true, false); ok || kind != ActionNone || val != "" || hasVal || p.value != "" {
		t.Fatalf("TakeReady(stale epoch) = (%v, %q, %v, %v, p=%+v)", kind, val, hasVal, ok, p)
	}
	// TakeReady rejects when busy becomes true at ready time.
	p.QueueSubmitText("typed-enter", 2, 5, true, false)
	p.AdvanceQueuedPaint()
	p.AdvanceArmedPaint(true, true, true)
	if kind, _, _, ok := p.TakeReady(2, 5, true, true, false, true, true); ok || kind != ActionNone || p.kind != ActionNone || p.value != "" {
		t.Fatalf("TakeReady while busy = (%v, %v, %+v)", kind, ok, p)
	}
	// TakeReady rejects when anchorLost.
	p.Queue(ActionSubmit, 2, 5, true, false)
	p.AdvanceQueuedPaint()
	p.AdvanceArmedPaint(true, true, true)
	if kind, _, _, ok := p.TakeReady(2, 5, true, true, true, true, false); ok || kind != ActionNone {
		t.Fatalf("TakeReady while anchorLost = (%v, %v)", kind, ok)
	}
	// TakeReady succeeds for key-captured text when all live guards hold and clears p.value.
	p.QueueSubmitText("typed-enter", 2, 5, true, false)
	p.AdvanceQueuedPaint()
	p.AdvanceArmedPaint(true, true, true)
	if kind, val, hasVal, ok := p.TakeReady(2, 5, true, true, false, true, false); !ok || kind != ActionSubmit || !hasVal || val != "typed-enter" || p.kind != ActionNone || p.value != "" {
		t.Fatalf("TakeReady key-submit = (%v, %q, %v, %v, p=%+v)", kind, val, hasVal, ok, p)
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
	var pending PendingAction
	var trig TriggerBinding[uint64]
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	anchor := Rect{X: 10, Y: 20, W: 80, H: 30}

	if allocs := testing.AllocsPerRun(200, func() {
		_ = s.MatchesSession(gen, ep)
		_ = s.DraftToken()
		_ = s.NeedsRelayout(196, 196, anchor, anchor)
		_, _ = s.SelectFocusCandidate(candidates, 0)
		_ = trig.Sync(gen, false, false)
		_, _ = s.ClosingRemaining(false, now)
		_ = EvaluateTextKey(TextKeyInput{
			Kind: TextKeyEnter, SessionCurrent: true,
		})
		pending.QueueSubmitText(src.Value, gen, ep, true, false)
		_, _ = pending.PrepareDispatch(false, gen, ep)
		pending.AdvanceQueuedPaint()
		pending.AdvanceArmedPaint(true, true, true)
		_, _, _, _ = pending.TakeReady(gen, ep, true, true, false, true, false)
	}); allocs != 0 {
		t.Errorf("hot state/action loop allocated %.1f times/op, want 0", allocs)
	}
}
