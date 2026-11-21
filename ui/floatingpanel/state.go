package floatingpanel

import (
	"time"

	"github.com/egoist/mygo/ui"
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
	// PlacementRight prefers the trailing side of the anchor (ideal for narrow
	// sidebar rows), falling back to the leading side or below on tight windows.
	PlacementRight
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
	ID       string
	Revision uint64
	Value    string
}

// Change describes an explicit confirmation request from TextPanel. Value is
// passed verbatim without trimming or normalization; the host validates and
// adopts it.
type Change struct {
	ID       string
	Revision uint64
	Value    string
}

// DraftToken identifies one open editing session for a specific Source ID and
// Revision. Capture a token with State.DraftToken before launching asynchronous
// work (such as an AI rename request), then apply the result on the UI thread
// (for example via Window.Update) with State.ReplaceDraftForToken so late
// responses from closed, reopened, switched, or externally updated sessions are
// safely discarded.
type DraftToken struct {
	owner      *State
	id         string
	revision   uint64
	generation uint64
}

// Valid reports whether the token identifies an active editing session captured
// from an open TextPanel with a nonempty Source ID.
func (t DraftToken) Valid() bool {
	return t.owner != nil && t.id != "" && t.generation != 0
}

// State holds caller-retained presentation, anchor, draft, scroll, and focus
// state for one floating panel instance. Retain State at a stable address per
// panel and window; never copy a State after its first use.
type State struct {
	open             bool
	wasOpen          bool
	closingUntil     time.Time
	anchor           ui.Handle
	activeAnchor     *ui.Handle
	anchorRect       ui.Rect
	anchorRectHandle *ui.Handle
	panelHandle      ui.Handle
	lastPanelH       float32
	bodyScroll       ui.ScrollState
	returnFocus      bool
	pendingFocus     *ui.Handle
	cancelFocus      *ui.Handle
	inputHandle      ui.Handle
	draft            string
	errorText        string
	source           Source
	hasSource        bool
	epoch            uint64
	focusInput       bool
	selectOnOpen     bool
	selectAll        bool
	cursorToEnd      bool
	openGeneration   uint64
	syncedOpenGen    uint64
	enteredGen       uint64
	closeNotifiedGen uint64
	exitDX           float32
	exitDY           float32
}

// Anchor returns the built-in trigger handle bound by Trigger when
// TriggerOptions.Anchor is nil. Callers may pass either this handle or any
// other retained ui.Handle to Open and OpenDraft.
func (s *State) Anchor() *ui.Handle {
	if s == nil {
		return nil
	}
	return &s.anchor
}

// IsOpen reports whether the panel is currently open.
func (s *State) IsOpen() bool {
	return s != nil && s.open
}

// Open opens the floating panel anchored to anchor. Passing nil uses State's
// built-in Trigger handle when bound, or centers the panel gracefully if no
// anchor bounds are available. When paired with TextPanel, opening starts a
// fresh draft session from the current Source unless SetDraft is called before
// the next build.
func (s *State) Open(anchor *ui.Handle) {
	if s == nil {
		return
	}
	nextAnchor := anchor
	if nextAnchor == nil {
		nextAnchor = &s.anchor
	}
	if s.activeAnchor != nextAnchor {
		s.anchorRect = ui.Rect{}
		s.anchorRectHandle = nil
	}
	if s.pendingFocus != nil {
		s.cancelFocus = s.pendingFocus
		s.pendingFocus = nil
	}
	s.activeAnchor = nextAnchor
	s.bodyScroll.X = 0
	s.bodyScroll.Y = 0
	s.open = true
	s.closingUntil = time.Time{}
	s.returnFocus = false
	s.openGeneration++
}

// OpenDraft opens a TextPanel anchored to anchor and initializes its draft from
// source. Single-line editors select all text on activation so typing can
// immediately replace the existing name; multiline editors place the caret at
// the end of the draft.
func (s *State) OpenDraft(anchor *ui.Handle, source Source) {
	if s == nil {
		return
	}
	s.Open(anchor)
	s.source = source
	s.hasSource = true
	s.draft = source.Value
	s.errorText = ""
	s.epoch++
	s.focusInput = true
	s.selectOnOpen = true
	s.selectAll = false
	s.cursorToEnd = false
	s.syncedOpenGen = s.openGeneration
}

// Close closes the panel and schedules immediate focus return to its anchor
// (or fallback handle if the anchor is no longer mounted). Closing never
// submits or mutates host data.
func (s *State) Close() {
	if s == nil {
		return
	}
	if s.open {
		s.open = false
		s.returnFocus = true
	}
	s.focusInput = false
	s.selectOnOpen = false
	s.selectAll = false
	s.cursorToEnd = false
}

// Draft returns the panel's current unconfirmed text draft.
func (s *State) Draft() string {
	if s == nil {
		return ""
	}
	return s.draft
}

// SetDraft updates the current unconfirmed text draft, clears any stale error,
// and moves focus back to the text input with the caret at the end.
func (s *State) SetDraft(text string) {
	if s == nil {
		return
	}
	s.draft = text
	s.errorText = ""
	s.epoch++
	if s.open {
		s.syncedOpenGen = s.openGeneration
		s.focusInput = true
		s.selectOnOpen = false
		s.selectAll = false
		s.cursorToEnd = true
	}
}

// DraftToken returns a token capturing the open editing session's Source ID,
// Source Revision, and open generation. Capture this token before launching
// asynchronous work, then pass it to ReplaceDraftForToken on the UI thread
// (e.g. inside Window.Update). Returns a zero token when closed or unbound.
func (s *State) DraftToken() DraftToken {
	if s == nil || !s.open || !s.hasSource || s.source.ID == "" {
		return DraftToken{}
	}
	return DraftToken{
		owner:      s,
		id:         s.source.ID,
		revision:   s.source.Revision,
		generation: s.openGeneration,
	}
}

// ReplaceDraft updates the current draft when the panel is open and editing the
// matching source ID. This is a source-ID check suited to synchronous in-panel
// helper actions (such as inserting a prefix or resetting to the original
// value). Asynchronous helpers (such as AI rename requests) should instead
// capture State.DraftToken before starting work and call
// State.ReplaceDraftForToken on the UI thread so late results for a reopened or
// updated revision of the same item are also rejected.
func (s *State) ReplaceDraft(id, text string) bool {
	if s == nil || !s.open || id == "" || !s.hasSource || s.source.ID != id {
		return false
	}
	s.draft = text
	s.errorText = ""
	s.epoch++
	s.syncedOpenGen = s.openGeneration
	s.focusInput = true
	s.selectOnOpen = false
	s.selectAll = false
	s.cursorToEnd = true
	return true
}

// ReplaceDraftForToken updates the current draft only when the panel is still
// in the exact open editing session captured by token (matching open
// panel instance, open generation, Source ID, and Source Revision). Call on the UI thread (for
// background goroutines, dispatch through Window.Update). Returns true when the
// replacement was applied.
func (s *State) ReplaceDraftForToken(token DraftToken, text string) bool {
	if s == nil || !s.open || !s.hasSource || !token.Valid() {
		return false
	}
	if s != token.owner || s.openGeneration != token.generation || s.source.ID != token.id || s.source.Revision != token.revision {
		return false
	}
	s.draft = text
	s.errorText = ""
	s.epoch++
	s.syncedOpenGen = s.openGeneration
	s.focusInput = true
	s.selectOnOpen = false
	s.selectAll = false
	s.cursorToEnd = true
	return true
}

// SelectDraft selects the entire current draft on the next build and focuses
// the text input, in both single-line and multiline modes.
func (s *State) SelectDraft() {
	if s == nil || !s.open {
		return
	}
	s.focusInput = true
	s.selectOnOpen = false
	s.selectAll = true
	s.cursorToEnd = false
}

// Error returns the current inline validation message, if any.
func (s *State) Error() string {
	if s == nil {
		return ""
	}
	return s.errorText
}

// SetError displays an inline validation message inside an open TextPanel and
// returns focus to its input.
func (s *State) SetError(message string) {
	if s == nil {
		return
	}
	s.errorText = message
	if s.open && message != "" {
		s.focusInput = true
	}
}

// ClearError clears any displayed inline validation message.
func (s *State) ClearError() {
	if s == nil {
		return
	}
	s.errorText = ""
}

// Source returns the currently bound Source value for an active TextPanel.
func (s *State) Source() Source {
	if s == nil {
		return Source{}
	}
	return s.source
}

func (s *State) syncSource(source Source) {
	if s.open && s.syncedOpenGen != s.openGeneration {
		s.source = source
		s.hasSource = true
		s.draft = source.Value
		s.errorText = ""
		s.epoch++
		s.focusInput = true
		s.selectOnOpen = true
		s.selectAll = false
		s.cursorToEnd = false
		s.syncedOpenGen = s.openGeneration
		return
	}
	if !s.hasSource {
		s.source = source
		s.hasSource = true
		s.draft = source.Value
		return
	}
	if s.source.ID != source.ID {
		s.source = source
		s.draft = source.Value
		s.errorText = ""
		s.epoch++
		if s.open {
			s.Close()
		}
		return
	}
	if s.source.Revision != source.Revision || (!s.open && s.source.Value != source.Value) {
		s.source = source
		s.draft = source.Value
		s.errorText = ""
		s.epoch++
		if s.open {
			s.focusInput = true
			s.selectOnOpen = true
			s.selectAll = false
			s.cursorToEnd = false
		}
	}
}
