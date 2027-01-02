package floatingpanel

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/floatingpanelcore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
)

// Placement selects the preferred position of a floating panel relative to its
// anchor bounds. The panel flips or clamps within the viewport automatically
// when the preferred side lacks room.
type Placement uint8

const (
	// PlacementAuto places the panel below the anchor aligned to its start edge,
	// flipping above when space below is tight.
	PlacementAuto Placement = iota
	// PlacementBelow prefers below the anchor and flips above if needed.
	PlacementBelow
	// PlacementAbove prefers above the anchor and flips below if needed.
	PlacementAbove
	// PlacementEnd prefers the trailing side of the anchor (ideal for narrow
	// sidebar rows), falling back to the leading side or below on tight windows.
	PlacementEnd
)

// BackdropStyle selects the backdrop appearance behind an open floating panel.
type BackdropStyle uint8

const (
	// BackdropScrim applies a light ambient veil with zero blur readback overhead.
	BackdropScrim BackdropStyle = iota
	// BackdropNone keeps the dismissal layer fully transparent.
	BackdropNone
	// BackdropBlur adds a subtle static frosted blur over the ambient veil.
	BackdropBlur
)

// Source identifies one host-owned text value edited in a TextPanel. ID must be
// stable across renames; advance Revision whenever the host adopts a new value
// or forces a replacement.
type Source struct {
	// ID uniquely identifies the host text item; changing ID closes the active editing session.
	ID string
	// Revision tracks host updates to the same ID; advancing Revision re-seeds the draft and clears stale errors.
	Revision uint64
	// Value holds the authoritative host text used to initialize or re-seed the panel draft.
	Value string
}

func toCoreSource(src Source) floatingpanelcore.Source {
	return floatingpanelcore.Source{ID: src.ID, Revision: src.Revision, Value: src.Value}
}

func fromCoreSource(src floatingpanelcore.Source) Source {
	return Source{ID: src.ID, Revision: src.Revision, Value: src.Value}
}

// Change describes an explicit confirmation request from TextPanel. Value is
// passed verbatim without trimming or normalization; the host validates and
// adopts it.
type Change struct {
	// ID identifies the Source being confirmed.
	ID string
	// Revision is the Source.Revision observed when the editing session began or last re-seeded.
	Revision uint64
	// Value is the verbatim draft text submitted by the user without trimming or normalization.
	Value string
}

// DraftToken identifies one open editing session for a specific Source ID and
// Revision. Capture a token with State.DraftToken before launching asynchronous
// work (such as a rename suggestion request), then apply the result on the UI
// thread with State.ReplaceDraftForToken so late responses from closed,
// reopened, switched, or externally updated sessions are safely discarded.
type DraftToken struct {
	owner *State
	token floatingpanelcore.DraftToken
}

// Valid reports whether the token identifies an active editing session captured
// from an open TextPanel with a nonempty Source ID.
func (t DraftToken) Valid() bool {
	return t.owner != nil && t.token.Valid()
}

type stateSnapshot struct {
	open         bool
	gen          uint64
	epoch        uint64
	draft        string
	errText      string
	source       Source
	activeAnchor *Anchor
	closeSeq     uint64
	focusReqSeq  uint64
	selReqSeq    uint64
}

// State holds caller-retained presentation, anchor, draft, scroll, and focus
// state for one floating panel instance. Its zero value is ready to use both
// off-window and inside mounted views; all methods are nil-safe and reactive
// on their first tracked read. Retain State at a stable address per panel and
// window; never copy a State after its first use.
type State struct {
	core           floatingpanelcore.State
	anchor         Anchor
	activeAnchor   *Anchor
	panelSlot      handlepool.Slot
	inputSlot      handlepool.Slot
	bodyScroll     *ui.ScrollState
	pendingFocus   *Anchor
	cancelFocus    *Anchor
	confirmStart   func() bool
	confirmHandoff func(hadPanelFocus, closedSameGen bool)
	handoffOwnerID uint64

	// Lazily initialized revision signal paired with lastSnap (off-window safe).
	verSig   *ui.Signal[uint64]
	lastSnap stateSnapshot

	closeSeq    uint64
	focusReqSeq uint64
	selReqSeq   uint64
}

func (s *State) snapshot() stateSnapshot {
	return stateSnapshot{
		open:         s.core.IsOpen(),
		gen:          s.core.OpenGeneration(),
		epoch:        s.core.Epoch(),
		draft:        s.core.Draft,
		errText:      s.core.Error(),
		source:       fromCoreSource(s.core.ActiveSource()),
		activeAnchor: s.activeAnchor,
		closeSeq:     s.closeSeq,
		focusReqSeq:  s.focusReqSeq,
		selReqSeq:    s.selReqSeq,
	}
}

func (s *State) verSignal() *ui.Signal[uint64] {
	if s.verSig == nil {
		s.lastSnap = s.snapshot()
		s.verSig = ui.NewSignal(uint64(0))
	}
	return s.verSig
}

func (s *State) scrollState() *ui.ScrollState {
	if s.bodyScroll == nil {
		s.bodyScroll = ui.NewScrollState()
	}
	return s.bodyScroll
}

func (s *State) syncSignals() {
	if s == nil || s.verSig == nil {
		return
	}
	next := s.snapshot()
	if s.lastSnap != next {
		s.lastSnap = next
		s.verSig.Set(s.verSig.Peek() + 1)
	}
}

func (s *State) setDraftFromUser(generation, epoch uint64, text string) {
	if s == nil || !s.core.MatchesSession(generation, epoch) {
		return
	}
	s.core.Draft = text
	s.core.ClearErrorForSession(generation, epoch)
	s.syncSignals()
}

func (s *State) syncSource(source Source) {
	if s == nil {
		return
	}
	wasOpen := s.core.IsOpen()
	s.core.SyncSource(toCoreSource(source))
	if wasOpen && !s.core.IsOpen() {
		s.closeSeq++
	}
	s.syncSignals()
}

// Anchor returns the built-in trigger anchor bound by Trigger when
// TriggerOptions.Anchor is nil. Callers may pass either this anchor or any
// other caller-retained *Anchor to Open and OpenDraft.
func (s *State) Anchor() *Anchor {
	if s == nil {
		return nil
	}
	return &s.anchor
}

// IsOpen reports whether the panel is currently open.
func (s *State) IsOpen() bool {
	if s == nil {
		return false
	}
	_ = s.verSignal().Get()
	return s.core.IsOpen()
}

// Open opens the floating panel anchored to anchor. Passing nil uses State's
// built-in Trigger anchor when bound, or centers the panel gracefully if no
// anchor bounds are available. When paired with TextPanel, opening starts a
// fresh draft session from the current Source unless SetDraft is called before
// mounting.
func (s *State) Open(anchor *Anchor) {
	if s == nil {
		return
	}
	s.prepareOpen(anchor)
	s.core.BeginOpen()
	s.syncSignals()
}

// OpenDraft opens a TextPanel anchored to anchor and initializes its draft from
// source. Single-line editors select all text on activation so typing can
// immediately replace the existing name; multiline editors place the caret at
// the end of the draft.
func (s *State) OpenDraft(anchor *Anchor, source Source) {
	if s == nil {
		return
	}
	s.prepareOpen(anchor)
	s.core.OpenDraft(toCoreSource(source))
	s.syncSignals()
}

func (s *State) prepareOpen(anchor *Anchor) {
	nextAnchor := anchor
	if nextAnchor == nil {
		nextAnchor = &s.anchor
	}
	nextAnchor.ensureSig()
	if s.pendingFocus != nil {
		s.cancelFocus = s.pendingFocus
		s.pendingFocus = nil
	}
	s.activeAnchor = nextAnchor
	if s.bodyScroll != nil {
		s.bodyScroll.ScrollTo(0, 0)
	}
}

// Dismiss closes the floating panel and schedules immediate focus return to its
// anchor (or fallback anchor if the anchor is no longer mounted) while keeping
// the state reusable via Open or OpenDraft. Dismiss never submits or mutates
// host data. Safe on a nil receiver and idempotent.
func (s *State) Dismiss() {
	if s == nil {
		return
	}
	wasOpen := s.core.IsOpen()
	s.core.Dismiss()
	if wasOpen {
		s.closeSeq++
	}
	s.syncSignals()
}

func (s *State) markOwnerUnavailable() {
	if s == nil {
		return
	}
	wasOpen := s.core.IsOpen()
	s.core.MarkOwnerUnavailable()
	if wasOpen {
		s.closeSeq++
	}
	s.cancelFocusSlots()
	s.syncSignals()
}

func (s *State) markAnchorLost() {
	if s == nil {
		return
	}
	wasOpen := s.core.IsOpen()
	s.core.MarkAnchorLost()
	if wasOpen {
		s.closeSeq++
	}
	s.syncSignals()
}

func (s *State) cancelFocusSlots() {
	if s == nil {
		return
	}
	if s.cancelFocus != nil {
		s.cancelFocus.cancelFocus()
		s.cancelFocus = nil
	}
	if s.pendingFocus != nil {
		s.pendingFocus.cancelFocus()
		s.pendingFocus = nil
	}
	s.inputSlot.CancelFocus()
}

// Draft returns the panel's current unconfirmed text draft.
func (s *State) Draft() string {
	if s == nil {
		return ""
	}
	_ = s.verSignal().Get()
	return s.core.Draft
}

// SetDraft updates the current unconfirmed text draft, clears any stale error,
// and moves focus back to the text input with the caret at the end.
func (s *State) SetDraft(text string) {
	if s == nil {
		return
	}
	s.core.SetDraft(text)
	s.focusReqSeq++
	s.selReqSeq++
	s.syncSignals()
}

// DraftToken returns a token capturing the open editing session's Source ID,
// Source Revision, and open generation. Capture this token before launching
// asynchronous work, then pass it to ReplaceDraftForToken on the UI thread.
// Returns a zero token when closed or unbound.
func (s *State) DraftToken() DraftToken {
	if s == nil {
		return DraftToken{}
	}
	_ = s.verSignal().Get()
	tok := s.core.DraftToken()
	if !tok.Valid() {
		return DraftToken{}
	}
	return DraftToken{owner: s, token: tok}
}

// ReplaceDraft updates the current draft when the panel is open and editing the
// matching source ID. This is a source-ID check suited to synchronous in-panel
// helper actions (such as inserting a prefix or resetting to the original
// value). Asynchronous helpers should instead capture State.DraftToken before
// starting work and call State.ReplaceDraftForToken on the UI thread so late
// results for a reopened or updated revision of the same item are also rejected.
func (s *State) ReplaceDraft(id, text string) bool {
	if s == nil {
		return false
	}
	if !s.core.ReplaceDraft(id, text) {
		return false
	}
	s.focusReqSeq++
	s.selReqSeq++
	s.syncSignals()
	return true
}

// ReplaceDraftForToken updates the current draft only when the panel is still
// in the exact open editing session captured by token (matching open panel
// instance, open generation, Source ID, and Source Revision). Returns true when
// the replacement was applied.
func (s *State) ReplaceDraftForToken(token DraftToken, text string) bool {
	if s == nil || token.owner != s || !token.Valid() {
		return false
	}
	if !s.core.ReplaceDraftForToken(token.token, text) {
		return false
	}
	s.focusReqSeq++
	s.selReqSeq++
	s.syncSignals()
	return true
}

// SelectDraft selects the entire current draft and focuses the text input in
// both single-line and multiline modes.
func (s *State) SelectDraft() {
	if s == nil {
		return
	}
	s.core.SelectDraft()
	s.focusReqSeq++
	s.selReqSeq++
	s.syncSignals()
}

// Error returns the current inline validation message, if any.
func (s *State) Error() string {
	if s == nil {
		return ""
	}
	_ = s.verSignal().Get()
	return s.core.Error()
}

// SetError displays an inline validation message inside an open TextPanel and
// returns focus to its input.
func (s *State) SetError(message string) {
	if s == nil {
		return
	}
	s.core.SetError(message)
	if message != "" && s.core.IsOpen() {
		s.focusReqSeq++
	}
	s.syncSignals()
}

// ClearError clears any displayed inline validation message.
func (s *State) ClearError() {
	if s == nil {
		return
	}
	s.core.ClearError()
	s.syncSignals()
}

// Source returns the currently bound Source value for an active TextPanel.
func (s *State) Source() Source {
	if s == nil {
		return Source{}
	}
	_ = s.verSignal().Get()
	return fromCoreSource(s.core.ActiveSource())
}
