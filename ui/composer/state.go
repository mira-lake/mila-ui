package composer

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const maxHistoryEntries = 200

// Status describes the caller-reported lifecycle phase of an active session.
// Unsupported values normalize to StatusIdle.
type Status uint8

const (
	// StatusIdle indicates no request is currently in flight.
	StatusIdle Status = iota
	// StatusSubmitting indicates a request is being dispatched and blocks new
	// submissions until the host transitions to StatusStreaming or StatusIdle.
	StatusSubmitting
	// StatusStreaming indicates an active response is running. An empty draft
	// exposes Stop; a non-empty draft keeps Send active using State.SendMode.
	StatusStreaming
)

func normalizeStatus(s Status) Status {
	switch s {
	case StatusIdle, StatusSubmitting, StatusStreaming:
		return s
	default:
		return StatusIdle
	}
}

// SubmitShortcut configures how Enter submits or inserts a newline inside the
// composer editor. The zero value is SubmitModEnter.
type SubmitShortcut uint8

const (
	// SubmitModEnter inserts a newline on plain Enter and submits on
	// Ctrl+Enter or Cmd+Enter (Super+Enter).
	SubmitModEnter SubmitShortcut = iota
	// SubmitEnter submits on plain Enter and inserts a newline on Shift+Enter.
	SubmitEnter
)

// SendMode chooses how a non-empty draft is dispatched while StatusStreaming
// is active. Switching modes never submits the draft on its own.
type SendMode uint8

const (
	// SendModeQueue appends the message to run after the active turn completes.
	SendModeQueue SendMode = iota
	// SendModeSteer injects the message as a follow-up to guide the active turn.
	SendModeSteer
	// SendModeInterrupt requests cancelling the active turn and sending immediately.
	SendModeInterrupt
)

func normalizeSendMode(m SendMode) SendMode {
	switch m {
	case SendModeQueue, SendModeSteer, SendModeInterrupt:
		return m
	default:
		return SendModeQueue
	}
}

// SendModeVisibility controls when the send-mode dropdown appears in the
// bottom toolbar. The zero value is SendModeWhenStreaming.
type SendModeVisibility uint8

const (
	// SendModeWhenStreaming shows the send-mode selector only during StatusStreaming.
	SendModeWhenStreaming SendModeVisibility = iota
	// SendModeAlways keeps the send-mode selector visible in every phase.
	SendModeAlways
	// SendModeHidden omits the send-mode selector from the toolbar.
	SendModeHidden
)

// SubmitEvent reports an explicit user submission from the composer editor or
// send button. The host owns clearing the draft, recording history and
// executing the request. References contains the reconciled structured
// references still intact in Text at submission time.
type SubmitEvent struct {
	Text       string
	Mode       SendMode
	PlanMode   bool
	References []Reference
}

// VoiceOptions configures the embedded sliding voice recorder inside the
// composer toolbar. Capture, permissions, sample history, elapsed timing and
// transcription belong to the host.
type VoiceOptions struct {
	Enabled   bool
	Phase     recorder.Phase
	Elapsed   time.Duration
	Samples   []float32
	OnStart   func()
	OnConfirm func()
	OnCancel  func()
}

type triggerSignature struct {
	kind      composercore.TriggerKind
	runeStart int
	rawQuery  string
}

// State holds caller-retained editing and UI state for one composer instance.
// Retain one State per object and window. A zero-value State is ready to use.
type State struct {
	Text     string
	SendMode SendMode
	PlanMode bool
	Expanded bool
	History  []string

	historyActive   bool
	historyIndex    int
	historyScratch  string
	historyRecalled string
	sendMenuOpen    bool
	editorHandle    ui.Handle
	hasPendingCaret bool
	pendingCaret    int

	refs                []composercore.TrackedRef
	lastVariants        map[string]string
	activeVariants      map[string]string
	completionOpen      bool
	completionWasOpen   bool
	completionDismissed bool
	dismissedTrigger    triggerSignature
	lastTrigger         triggerSignature
	activeIndex         int
	activeItemID        string
	activeCategory      string
	lastHoveredID       string
}

// NewState allocates an initialized State ready to pass to Composer.
func NewState() *State {
	return &State{}
}

// DraftEmpty reports whether the composer has no sendable content given
// hasAttachments. Whitespace-only text counts as empty unless attachments exist.
func (s *State) DraftEmpty(hasAttachments bool) bool {
	if hasAttachments {
		return false
	}
	if s == nil {
		return true
	}
	return strings.TrimSpace(s.Text) == ""
}

// References returns a clean copy of the currently reconciled structured
// references still intact in Text.
func (s *State) References() []Reference {
	if s == nil || len(s.refs) == 0 {
		return nil
	}
	reconciled := composercore.ReconcileRefs(s.Text, s.refs)
	return toPublicReferences(reconciled)
}

// PushHistory appends a non-empty submitted prompt to History, deduplicating
// consecutive identical entries and resetting any active history traversal.
func (s *State) PushHistory(text string) {
	if s == nil || strings.TrimSpace(text) == "" {
		return
	}
	if n := len(s.History); n == 0 || s.History[n-1] != text {
		s.History = append(s.History, text)
		if len(s.History) > maxHistoryEntries {
			s.History = append(s.History[:0], s.History[len(s.History)-maxHistoryEntries:]...)
		}
	}
	s.ResetHistoryNavigation()
}

// ResetHistoryNavigation exits prompt-history traversal and discards the
// temporary scratch copy without modifying Text.
func (s *State) ResetHistoryNavigation() {
	if s == nil {
		return
	}
	s.historyActive = false
	s.historyIndex = 0
	s.historyScratch = ""
	s.historyRecalled = ""
}

// ClearDraft clears Text, drops tracked references, resets completion and
// history navigation state, and moves the caret to the start on the next build.
func (s *State) ClearDraft() {
	if s == nil {
		return
	}
	s.Text = ""
	s.refs = nil
	s.resetCompletionPopup()
	s.ResetHistoryNavigation()
	s.pendingCaret = 0
	s.hasPendingCaret = true
}

// ReplaceDraft directly overwrites Text with text without empty checks,
// backups or concatenation, clears stale tracked references, exits history
// navigation, and moves the caret to the end of the replacement on the next build.
func (s *State) ReplaceDraft(text string) {
	if s == nil {
		return
	}
	s.Text = text
	s.refs = nil
	s.resetCompletionPopup()
	s.ResetHistoryNavigation()
	s.pendingCaret = utf8.RuneCountInString(text)
	s.hasPendingCaret = true
}

func (s *State) resetCompletionPopup() {
	if s == nil {
		return
	}
	s.completionOpen = false
	s.completionWasOpen = false
	s.completionDismissed = false
	s.dismissedTrigger = triggerSignature{}
	s.lastTrigger = triggerSignature{}
	s.activeIndex = 0
	s.activeItemID = ""
	s.activeCategory = ""
	s.activeVariants = nil
	s.lastHoveredID = ""
}

// Options configures one Composer build. All labels have localized defaults.
// MinLines and MaxLines default to 2 and 8 in compact mode; ExpandedHeight
// defaults to 280 DIP when State.Expanded is true. Synchronous slot callbacks
// run during construction and must not retain build-scoped Elements.
type Options struct {
	Label, Placeholder string
	Status             Status
	HasAttachments     bool
	SubmitShortcut     SubmitShortcut
	SendModeVisibility SendModeVisibility
	MinLines, MaxLines int
	ExpandedHeight     float32
	DisableExpand      bool
	Voice              VoiceOptions
	Completion         CompletionOptions
	Disabled           bool
	ReadOnly           bool
	ReduceMotion       bool
	MaxWidth           float32
	Appearance         *theme.Appearance

	TopTray         func(c *ui.Context)
	Header          func(c *ui.Context)
	LeadingToolbar  func(c *ui.Context)
	TrailingToolbar func(c *ui.Context)
	Footer          func(c *ui.Context)

	OnSubmit         func(SubmitEvent)
	OnStop           func()
	OnPlanModeChange func(bool)
	OnSendModeChange func(SendMode)
	OnExpandedChange func(bool)
	OnEditor         func(editor ui.Element)
}
