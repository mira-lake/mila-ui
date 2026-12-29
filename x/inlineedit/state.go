package inlineedit

import (
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/textdiff"
)

const maxDocumentBytes = 256 << 10

// Phase describes the current interaction, independently of document storage.
type Phase int

const (
	// Idle waits for a text selection.
	Idle Phase = iota
	// Prompt edits the current rewrite instruction.
	Prompt
	// Generating waits for the caller's current request.
	Generating
	// Review presents a completed proposal that can be accepted.
	Review
	// Failed presents the caller's failure and allows another attempt.
	Failed
)

// Selection is a half-open rune range in the exact source document.
type Selection struct {
	// Start is the zero-based inclusive starting rune offset in the source document.
	Start int
	// End is the zero-based exclusive ending rune offset in the source document.
	End int
}

// Request identifies one attempt on one State. Treat it as an immutable value.
// Text is the exact selected source; Attempt starts at zero. Cancellation and
// publishing replies belong to the caller, on the original document/window.
type Request struct {
	// ID uniquely identifies this attempt within its owning State.
	ID uint64
	// Text is the exact selected source text being rewritten.
	Text string
	// Instruction is the non-blank rewrite instruction submitted for this attempt, preserved verbatim without trimming.
	Instruction string
	// Selection is the half-open rune range in the source document captured for this attempt.
	Selection Selection
	// Attempt is the zero-based attempt count for the current selection.
	Attempt int
	owner   *State
}

// Change is an accepted replacement, including its exact before/after document.
// Apply only to the original owner while its current document equals Before;
// persistence is a separate host responsibility, not a prerequisite for editing.
type Change struct {
	// Before is the exact full document snapshot captured when the selection started.
	Before string
	// After is the resulting full document after applying Replacement at Selection.
	After string
	// Selection is the half-open rune range in Before replaced by Replacement.
	Selection Selection
	// Replacement is the accepted replacement text for Selection.
	Replacement string
}

// ErrStaleRequest means an attempt was stopped, replaced or belongs elsewhere.
var ErrStaleRequest = errors.New("inlineedit: stale request")

// ErrDocumentChanged means the selected source snapshot no longer matches.
var ErrDocumentChanged = errors.New("inlineedit: document changed")

// State owns one document's current instruction, selection and proposal.
// Its zero value is ready. Do not copy after use or share between documents or
// windows. All methods run on the original UI thread; publish worker replies
// through Window.Update. Prepare textdiff comparisons outside rendering.
type State struct {
	draft      *ui.Signal[string]
	changed    *ui.Signal[uint64]
	presetsRev *ui.Signal[uint64]
	presets    []Preset
	hasPresets bool
	view       *documentView
	phase      Phase
	source     string
	before     string
	selected   string
	after      string
	selection  Selection
	serial     uint64
	attempt    int
	pending    Request
	cancelJob  func(Request)
	proposal   *textdiff.Comparison
	preview    *textdiff.Comparison
	problem    string

	readRevision bool
	conflict     bool
	focusBar     bool
}

func (s *State) revision() *ui.Signal[uint64] {
	if s.changed == nil {
		s.changed = ui.NewSignal(uint64(0))
	}
	return s.changed
}

func (s *State) presetsRevision() *ui.Signal[uint64] {
	if s.presetsRev == nil {
		s.presetsRev = ui.NewSignal(uint64(0))
	}
	return s.presetsRev
}

func (s *State) notify() {
	if s.changed != nil {
		s.changed.Set(s.changed.Peek() + 1)
	}
}

func (s *State) instruction() *ui.Signal[string] {
	if s.draft == nil {
		s.draft = ui.NewSignal("")
	}
	return s.draft
}

// SetPresets updates the quick-action presets dynamically without remounting
// the view. Passing a non-nil slice overrides Options.Presets (an empty slice
// hides presets); passing nil restores Options.Presets (or the default
// localized actions when Options.Presets is nil).
func (s *State) SetPresets(presets []Preset) {
	if s.hasPresets == (presets != nil) && slices.Equal(s.presets, presets) {
		return
	}
	s.presets = slices.Clone(presets)
	s.hasPresets = presets != nil
	if s.presetsRev != nil {
		s.presetsRev.Set(s.presetsRev.Peek() + 1)
	}
}

// Instruction returns the current draft and tracks edits in bindings.
func (s *State) Instruction() string { s.revision().Get(); return s.instruction().Get() }

// SetInstruction updates the draft for the current selection.
func (s *State) SetInstruction(text string) { s.instruction().Set(text) }

// Phase returns the current interaction phase.
func (s *State) Phase() Phase { s.revision().Get(); return s.phase }

// Error returns the caller-supplied failure message. Preview and Resolve
// return validation errors directly and leave the message empty so the view
// can display a localized fallback.
func (s *State) Error() string { s.revision().Get(); return s.problem }

// Proposal returns the last completed immutable proposal, never a partial one.
func (s *State) Proposal() *textdiff.Comparison { s.revision().Get(); return s.proposal }

// Selection returns the captured exact-source rune range, or false while idle.
func (s *State) Selection() (Selection, bool) {
	s.revision().Get()
	return s.selection, s.phase != Idle
}

// EditInstruction returns to the current prompt without discarding a completed
// proposal. It returns false while idle or while a request is still generating.
func (s *State) EditInstruction() bool {
	if s.phase == Idle || s.phase == Generating {
		return false
	}
	s.phase, s.focusBar = Prompt, true
	s.notify()
	return true
}

// Select captures an exact source range without expanding words or changing
// whitespace. It rejects invalid UTF-8, documents above 256 KiB and empty or
// out-of-bounds ranges. A new selection replaces the current instruction and
// invalidates previous attempts; the caller must also cancel its obsolete work.
func (s *State) Select(document string, selection Selection) error {
	if len(document) > maxDocumentBytes || !utf8.ValidString(document) {
		return errors.New("inlineedit: document must be valid UTF-8 and at most 256 KiB")
	}
	n := utf8.RuneCountInString(document)
	if selection.Start < 0 || selection.End <= selection.Start || selection.End > n {
		return errors.New("inlineedit: selection must be a nonempty rune range within the document")
	}
	start, end, pos := len(document), len(document), 0
	for at := range document {
		if pos == selection.Start {
			start = at
		}
		if pos == selection.End {
			end = at
			break
		}
		pos++
	}
	s.clear()
	s.source, s.selection = document, selection
	s.before, s.selected, s.after = document[:start], document[start:end], document[end:]
	s.phase, s.focusBar = Prompt, true
	s.attempt = -1
	s.notify()
	return nil
}

// Begin snapshots the current instruction and starts another attempt. It keeps
// a completed proposal until a new result arrives, so Stop can return to it.
// Begin performs no external work; pass its Request to the host's provider.
func (s *State) Begin() (Request, error) {
	if s.phase == Idle || s.phase == Generating || strings.TrimSpace(s.instruction().Peek()) == "" {
		return Request{}, errors.New("inlineedit: select text and supply an instruction before starting")
	}
	s.serial++

	s.attempt++
	r := Request{ID: s.serial, Text: s.selected, Instruction: s.instruction().Peek(), Selection: s.selection, Attempt: s.attempt, owner: s}
	s.pending, s.phase, s.preview, s.problem = r, Generating, nil, ""
	s.focusBar = s.focusBar || s.view != nil && s.view.panel.Valid() && ui.Untrack(s.view.panel.FocusWithin)
	s.notify()
	return r, nil
}

func (s *State) current(r Request) bool {
	if s.phase != Generating || r.owner != s || r.ID != s.pending.ID {
		return false
	}
	if s.view == nil {
		return true
	}
	if s.cancelJob != nil {
		ui.Flush()
		if s.phase != Generating || r.ID != s.pending.ID || s.view == nil {
			return false
		}
		return s.view.interactive(true)
	}
	return s.view.current() && !s.view.readOnly()
}

func (s *State) validate(r Request, comparison *textdiff.Comparison, cancelStream func(Request)) error {
	if !s.current(r) {
		return ErrStaleRequest
	}
	var err error
	switch {
	case comparison == nil || comparison.Original() != s.selected:
		err = errors.New("inlineedit: proposal must compare the exact selected source")
	case len(s.before)+len(comparison.Replacement())+len(s.after) > maxDocumentBytes:
		err = errors.New("inlineedit: replacement would exceed the document's 256 KiB limit")
	default:
		return nil
	}
	pending := s.pending
	if s.Fail(r, "") && cancelStream != nil {
		cancelStream(pending)
	}
	return err
}

// Preview publishes a prepared partial comparison for the current attempt.
// View shows its replacement in the bar while keeping the document reference
// stable; only Resolve installs a new inline diff in the document.
// Partial text cannot be accepted; stopping drops it and restores the previous
// completed proposal. The caller owns stream buffering and update frequency.
// An invalid preview stops a view-started stream via its OnCancel callback.
func (s *State) Preview(r Request, comparison *textdiff.Comparison) error {
	if err := s.validate(r, comparison, s.cancelJob); err != nil {
		return err
	}
	s.preview = comparison
	s.notify()
	return nil
}

// Resolve publishes a completed comparison. An empty replacement is a valid
// deletion, and an unchanged replacement remains an explicit review outcome.
// Proposals that would grow the document above 256 KiB fail without editing it.
func (s *State) Resolve(r Request, comparison *textdiff.Comparison) error {
	if err := s.validate(r, comparison, nil); err != nil {
		return err
	}
	s.proposal, s.preview, s.pending, s.phase = comparison, nil, Request{}, Review
	s.readRevision = false
	s.cancelJob = nil
	s.focusBar = s.focusBar || s.view != nil && s.view.panel.Valid() && ui.Untrack(s.view.panel.FocusWithin)
	s.notify()
	return nil
}

// Fail reports a provider failure for the current attempt and preserves the
// instruction and last completed proposal. It returns false for a stale reply.
func (s *State) Fail(r Request, message string) bool {
	if !s.current(r) {
		return false
	}
	s.preview, s.pending, s.phase, s.problem = nil, Request{}, Failed, message
	s.cancelJob = nil
	s.focusBar = s.focusBar || s.view != nil && s.view.panel.Valid() && ui.Untrack(s.view.panel.FocusWithin)
	s.notify()
	return true
}

// Stop invalidates the current attempt and returns it for host cancellation.
// It restores the last completed proposal, or the instruction when none exists.
func (s *State) Stop() (Request, bool) {
	if s.phase != Generating {
		return Request{}, false
	}
	r := s.pending
	s.serial++
	s.preview, s.pending, s.problem = nil, Request{}, ""
	s.cancelJob = nil
	s.phase = Prompt
	if s.proposal != nil {
		s.phase = Review
	}
	s.focusBar = s.view != nil && s.view.panel.Valid() && ui.Untrack(s.view.panel.FocusWithin)
	s.notify()
	return r, true
}

// Discard clears the current interaction without changing the document. Its
// return value identifies any pending work the host should cancel. Request
// identity survives; no old instruction or proposal history is retained.
func (s *State) Discard() (Request, bool) { r, pending := s.clear(); s.notify(); return r, pending }

func (s *State) clear() (Request, bool) {
	r, pending := s.pending, s.phase == Generating
	s.serial++
	s.source, s.before, s.selected, s.after, s.problem = "", "", "", "", ""
	s.draft = nil
	s.phase, s.selection, s.pending = Idle, Selection{}, Request{}
	s.cancelJob = nil
	s.proposal, s.preview = nil, nil
	s.readRevision = false
	s.conflict, s.focusBar = false, false
	return r, pending
}

func (s *State) cancellation(fallback func(Request)) func(Request, bool) {
	notify := s.cancelJob
	if notify == nil {
		notify = fallback
	}
	return func(r Request, pending bool) {
		if pending && notify != nil {
			notify(r)
		}
	}
}

func (s *State) retire() {
	s.focusBar = false
	// A request begun directly by the host may continue across a detach.
	// A request started by this view belongs to its mounted interaction.
	if s.cancelJob != nil {
		s.cancellation(nil)(s.Discard())
	}
}

// Accept prepares the exact selected replacement and clears the interaction.
// It rejects partial results and a changed source document. The caller applies
// Change to its original owner; this method performs no persistence or I/O.
func (s *State) Accept(document string) (Change, error) {
	if document != s.source {
		return Change{}, ErrDocumentChanged
	}
	if s.proposal == nil || s.phase != Review && s.phase != Failed {
		return Change{}, errors.New("inlineedit: no completed proposal to accept")
	}
	c := Change{Before: document, After: s.before + s.proposal.Replacement() + s.after, Selection: s.selection, Replacement: s.proposal.Replacement()}
	s.Discard()
	return c, nil
}
