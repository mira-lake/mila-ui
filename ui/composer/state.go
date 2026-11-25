package composer

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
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
// references still intact in Text at submission time; Attachments holds
// zero-copy file summaries (raw bytes remain readable via
// SubmitEvent.AttachmentData or dropzone.State.ItemData); PastedSnippets holds
// a snapshot of active collapsed long-paste cards.
type SubmitEvent struct {
	Text             string
	Mode             SendMode
	PlanMode         bool
	References       []Reference
	Attachments      []dropzone.ItemSummary
	PastedSnippets   []PastedSnippet
	DraftAttachments []QueuedAttachment

	attachmentData func(id string) ([]byte, bool)
}

// AttachmentData returns a cloned copy of the in-memory bytes stored for the
// attachment matching id (such as clipboard PNG screenshots captured in default
// zero-boilerplate attachment mode or caller-owned dropzone state). Call it
// inside OnSubmit before clearing the attachment state.
func (e SubmitEvent) AttachmentData(id string) ([]byte, bool) {
	if e.attachmentData == nil {
		return nil, false
	}
	return e.attachmentData(id)
}

// VoiceOptions configures the in-place voice input button inside the composer
// toolbar. Capture, permissions, sample history, elapsed timing and
// transcription belong to the host.
type VoiceOptions struct {
	Enabled bool
	Phase   recorder.Phase
	Elapsed time.Duration
	// Samples supplies normalized [0, 1] microphone amplitudes for the in-place
	// four-bar equalizer while Recording. When empty or nil, the recorder uses
	// a calm simulated vocal cadence; when supplied with silent values, bars
	// settle to the quiet baseline.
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

type historyEntry struct {
	text string
	refs []composercore.TrackedRef
}

// State holds caller-retained editing and UI state for one composer instance.
// Retain one State per object and window. A zero-value State is ready to use.
// Call Close when discarding a State that used default implicit attachments
// (AttachmentOptions.Enabled with nil Files or ImageViewer) so pending
// background preparation work and decoded thumbnails are released promptly.
type State struct {
	Text          string
	SendMode      SendMode
	PlanMode      bool
	Expanded      bool
	History       []string
	PinnedActions []string

	historyActive      bool
	historyIndex       int
	historyScratch     string
	historyScratchRefs []composercore.TrackedRef
	historyRecalled    string
	historyRefs        map[int]historyEntry
	historyStart       *string
	submittedHistory   historyEntry
	sendMenuOpen       bool
	plusMenuOpen       bool
	execState          ExecutionState
	editorHandle       ui.Handle
	editorLines        ui.TextLines
	hasPendingSel      bool
	pendingSelStart    int
	pendingSelEnd      int
	lastSelStart       int
	lastSelEnd         int

	lastText            string
	chooserKind         TriggerKind
	chooserDraft        string
	chooserQuery        string
	chooserFilterInput  ui.Handle
	chooserAutoFocused  bool
	refs                []composercore.TrackedRef
	selectedCommand     *CompletionItem
	queryCatalog        queryCatalog
	lastVariants        map[composercore.ItemKey]string
	activeVariants      map[composercore.ItemKey]string
	completionOpen      bool
	completionWasOpen   bool
	completionDismissed bool
	dismissedTrigger    triggerSignature
	lastTrigger         triggerSignature
	activeIndex         int
	activeItemKey       composercore.ItemKey
	activeCategory      string
	lastHoveredKey      composercore.ItemKey
	scrollToActive      bool

	pastedSnippets      []PastedSnippet
	nextSnippetID       uint64
	expandedSnippetID   string
	internalFiles       *dropzone.State
	internalViewer      *imageviewer.State
	dragActive          bool
	seenDropAnnounceSeq uint64
	pendingFocusID      string
	pendingFocusEditor  bool
	attachmentViewer    *imageviewer.State
	viewerRequest       imageviewer.Request
	viewerDraftID       string
	viewerThumbnail     *ui.Bitmap
	viewerFiles         *dropzone.State
	viewerEpoch         uint64
	attachmentAnchors   map[string]attachmentAnchor
	knownFileIDs        map[string]struct{}
	knownFilesSynced    bool
	pendingFileAnchors  []pendingFileAnchor
	pendingTextAnchors  []pendingTextAnchor
	nextImageAnchorSeq  int
	nextFileAnchorSeq   int
	nextPasteAnchorSeq  int
	lastEscapeStopAt    time.Time

	orchestration      composercore.OrchestrationQueue
	orchestrationFiles *dropzone.State
	orchMoreOpen       bool
	orchSelectedIDs    map[string]bool
	orchFocusID        string
	orchPreview        orchPreviewState
	orchRemoval        orchRemovalMotion
	orchDrag           orchDragState
	orchScroll         ui.ScrollState
	orchScrollAnchor   orchScrollAnchor
	draftAttachments   []QueuedAttachment
	draftExcludedIDs   map[string]bool
	dockScopeOpen      bool
	dockScroll         ui.ScrollState
	nextDraftAttachSeq uint64
}

// NewState allocates an initialized State ready to pass to Composer.
func NewState() *State {
	return &State{}
}

// DraftEmpty reports whether the composer has no sendable content given
// hasAttachments. Whitespace-only text counts as empty unless attachments or
// collapsed pasted snippets exist.
func (s *State) DraftEmpty(hasAttachments bool) bool {
	if hasAttachments {
		return false
	}
	if s == nil {
		return true
	}
	if len(s.pastedSnippets) > 0 {
		return false
	}
	if len(s.IncludedDraftAttachments()) > 0 {
		return false
	}
	if s.internalFiles != nil && s.internalFiles.Len() > 0 {
		return false
	}
	return strings.TrimSpace(s.Text) == ""
}

// AttachmentData returns a cloned copy of the in-memory bytes stored for the
// internally owned attachment matching id (when AttachmentOptions.Files is nil).
// It returns nil, false when the item is missing or holds no in-memory bytes.
func (s *State) AttachmentData(id string) ([]byte, bool) {
	if s == nil || s.internalFiles == nil {
		return nil, false
	}
	return s.internalFiles.ItemData(id)
}

// FlushAttachments waits for any in-flight background preparation on internally
// owned attachment state (when AttachmentOptions.Files is nil) and applies
// ready batches on the calling UI thread.
func (s *State) FlushAttachments() bool {
	if s == nil || s.internalFiles == nil {
		return false
	}
	return s.internalFiles.FlushAsync()
}

// retireTransientUI releases presentation and input state while retaining the
// draft, active checkout, and queued blocks.
func (s *State) retireTransientUI() {
	s.queryCatalog.keys(nil, s.lastVariants, s.activeVariants)
	s.resetCompletionPopup()
	s.sendMenuOpen = false
	s.plusMenuOpen = false
	s.execState.Close()
	s.dockScopeOpen = false
	s.expandedSnippetID = ""
	s.invalidateAttachmentViewer()
	s.dragActive = false
	s.pendingFocusID = ""
	s.pendingFocusEditor = false
	s.lastEscapeStopAt = time.Time{}
	s.orchMoreOpen = false
	s.orchSelectedIDs = nil
	s.orchFocusID = ""
	s.orchPreview = orchPreviewState{}
	s.orchRemoval = orchRemovalMotion{}
	s.orchDrag.resetActive()
	s.orchScrollAnchor = orchScrollAnchor{}
}

// Close permanently disposes internally owned attachment and viewer resources
// (canceling pending background preparation jobs and releasing owned thumbnails)
// and resets transient UI state on s, including any image opened by s.
// Caller-owned attachment resources remain caller-managed.
func (s *State) Close() {
	if s == nil {
		return
	}
	s.retireTransientUI()
	if s.internalFiles != nil {
		s.internalFiles.Close()
		s.internalFiles = nil
	}
	if s.internalViewer != nil {
		s.internalViewer.Close()
		s.internalViewer = nil
	}
	s.pastedSnippets = nil
	s.attachmentAnchors = nil
	s.knownFileIDs = nil
	s.knownFilesSynced = false
	s.pendingFileAnchors = nil
	s.pendingTextAnchors = nil
	s.nextImageAnchorSeq = 0
	s.nextFileAnchorSeq = 0
	s.nextPasteAnchorSeq = 0
	s.refs = nil
	s.selectedCommand = nil
	s.orchestration = composercore.OrchestrationQueue{}
	s.orchestrationFiles = nil
	s.orchScroll = ui.ScrollState{}
	s.draftAttachments = nil
	s.draftExcludedIDs = nil
	s.dockScroll = ui.ScrollState{}
	s.historyRefs = nil
	s.historyStart = nil
	s.submittedHistory = historyEntry{}
	s.ResetHistoryNavigation()
}

// IsActionPinned reports whether action ID id is currently present in
// PinnedActions.
func (s *State) IsActionPinned(id string) bool {
	if s == nil || id == "" {
		return false
	}
	return slices.Contains(s.PinnedActions, id)
}

// PinAction appends id to PinnedActions if not already pinned and reports
// whether PinnedActions changed.
func (s *State) PinAction(id string) bool {
	if s == nil || id == "" || s.IsActionPinned(id) {
		return false
	}
	s.PinnedActions = append(s.PinnedActions, id)
	return true
}

// UnpinAction removes every occurrence of id from PinnedActions and reports
// whether PinnedActions changed.
func (s *State) UnpinAction(id string) bool {
	if s == nil || id == "" || len(s.PinnedActions) == 0 {
		return false
	}
	before := len(s.PinnedActions)
	s.PinnedActions = slices.DeleteFunc(s.PinnedActions, func(v string) bool {
		return v == id
	})
	return len(s.PinnedActions) != before
}

// TogglePinAction pins id when absent or unpins it when present, returning the
// resulting pinned state.
func (s *State) TogglePinAction(id string) bool {
	if s == nil || id == "" {
		return false
	}
	if s.IsActionPinned(id) {
		s.UnpinAction(id)
		return false
	}
	s.PinAction(id)
	return true
}

func composerHasEnabledFiles(o Options, files *dropzone.State) bool {
	return o.Attachments.Enabled && files != nil && files.Len() > 0
}

func composerAttachmentsPreparing(o Options, files *dropzone.State) bool {
	return o.Attachments.Enabled && files != nil && files.PendingAsync()
}

func composerDraftEmpty(state *State, text string, o Options, files *dropzone.State) bool {
	if strings.TrimSpace(text) != "" || o.HasAttachments || composerHasEnabledFiles(o, files) {
		return false
	}
	if state != nil {
		if len(state.pastedSnippets) > 0 {
			return false
		}
		for _, attachment := range state.draftAttachments {
			if !state.draftExcludedIDs[attachment.ID] {
				return false
			}
		}
	}
	return true
}

// References returns a clean copy of the currently reconciled structured
// references still intact in Text.
func (s *State) References() []Reference {
	if s == nil || len(s.refs) == 0 {
		return nil
	}
	var reconciled []composercore.TrackedRef
	if s.Text == s.lastText {
		reconciled = composercore.ValidateRefs(s.Text, s.refs)
	} else {
		reconciled = composercore.ReconcileRefsAfterEdit(s.lastText, s.Text, -1, s.refs)
	}
	return toPublicReferences(reconciled)
}

func (s *State) reconcileRefsWithCaret(caretRune int) {
	if s == nil {
		return
	}
	if len(s.refs) > 0 {
		if s.Text == s.lastText {
			s.refs = composercore.ValidateRefs(s.Text, s.refs)
		} else {
			s.refs = composercore.ReconcileRefsAfterEdit(s.lastText, s.Text, caretRune, s.refs)
		}
	}
	s.lastText = s.Text
}

// PastedSnippets returns a copy of the active collapsed long-paste cards
// currently attached to the draft.
func (s *State) PastedSnippets() []PastedSnippet {
	if s == nil || len(s.pastedSnippets) == 0 {
		return nil
	}
	out := make([]PastedSnippet, len(s.pastedSnippets))
	copy(out, s.pastedSnippets)
	return out
}

// AddPastedSnippet creates and appends a collapsed pasted-text card for text.
// Empty text returns a zero PastedSnippet without mutating State.
func (s *State) AddPastedSnippet(text string) PastedSnippet {
	if s == nil || text == "" {
		return PastedSnippet{}
	}
	s.nextSnippetID++
	snip := buildPastedSnippet(fmt.Sprintf("paste-%d", s.nextSnippetID), text)
	s.pastedSnippets = append(s.pastedSnippets, snip)
	return snip
}

// RemovePastedSnippet removes the collapsed pasted-text card matching id and
// reports whether an entry was found and removed.
func (s *State) RemovePastedSnippet(id string) bool {
	if s == nil || id == "" {
		return false
	}
	for i := range s.pastedSnippets {
		if s.pastedSnippets[i].ID == id {
			s.pastedSnippets = slices.Delete(s.pastedSnippets, i, i+1)
			if s.expandedSnippetID == id {
				s.expandedSnippetID = ""
			}
			removeAttachmentAnchorsForID(s, id)
			return true
		}
	}
	return false
}

// RestorePastedSnippet removes the collapsed pasted-text card matching id and
// restores its full text into Text, preserving any existing draft text and
// moving the caret to the end of the restored content on the next build.
func (s *State) RestorePastedSnippet(id string) bool {
	if s == nil || id == "" {
		return false
	}
	idx := -1
	for i := range s.pastedSnippets {
		if s.pastedSnippets[i].ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return false
	}
	snip := s.pastedSnippets[idx]
	s.pastedSnippets = slices.Delete(s.pastedSnippets, idx, idx+1)
	if s.expandedSnippetID == id {
		s.expandedSnippetID = ""
	}
	if s.Text != s.lastText {
		s.reconcileRefsWithCaret(-1)
	}
	delete(s.attachmentAnchors, id)
	anchorIdx := -1
	for i, ref := range s.refs {
		if ref.Trigger == composercore.TriggerAttachment && ref.ID == id &&
			ref.ByteStart >= 0 && ref.ByteEnd <= len(s.Text) &&
			s.Text[ref.ByteStart:ref.ByteEnd] == ref.Token {
			anchorIdx = i
			break
		}
	}
	if anchorIdx >= 0 {
		// Strip any duplicate anchors for the same snippet so restoring never leaves dangling tokens.
		for i := len(s.refs) - 1; i > anchorIdx; i-- {
			if s.refs[i].Trigger == composercore.TriggerAttachment && s.refs[i].ID == id {
				removeTrackedReferenceAt(s, i)
			}
		}
	}
	oldText := s.Text
	caretPos := 0
	if anchorIdx >= 0 {
		ref := s.refs[anchorIdx]
		s.Text = oldText[:ref.ByteStart] + snip.Text + oldText[ref.ByteEnd:]
		caretPos = ref.RuneStart + utf8.RuneCountInString(snip.Text)
	} else if s.Text == "" {
		s.Text = snip.Text
		caretPos = utf8.RuneCountInString(s.Text)
	} else {
		sep := ""
		if !strings.HasSuffix(s.Text, "\n") && !strings.HasSuffix(s.Text, " ") && !strings.HasSuffix(s.Text, "\t") {
			if strings.Contains(snip.Text, "\n") {
				sep = "\n"
			} else {
				sep = " "
			}
		}
		s.Text = s.Text + sep + snip.Text
		caretPos = utf8.RuneCountInString(s.Text)
	}
	s.refs = composercore.ReconcileRefsAfterEdit(oldText, s.Text, caretPos, s.refs)
	s.lastText = s.Text
	s.ResetHistoryNavigation()
	s.setPendingCaret(caretPos)
	return true
}

func (s *State) setPendingCaret(pos int) {
	if s == nil {
		return
	}
	s.pendingSelStart = pos
	s.pendingSelEnd = pos
	s.hasPendingSel = true
}

func (s *State) setPendingSelection(start, end int) {
	if s == nil {
		return
	}
	s.pendingSelStart = start
	s.pendingSelEnd = end
	s.hasPendingSel = true
}

// ClearAttachments removes all collapsed pasted snippets, strips inline
// attachment anchors from Text while preserving user prose, clears transient
// drop errors, and clears files (or internal attachment state when owned).
func (s *State) ClearAttachments(files *dropzone.State) {
	if s != nil {
		removeAllAttachmentAnchors(s)
		s.pastedSnippets = nil
		s.expandedSnippetID = ""
		s.attachmentAnchors = nil
		s.knownFileIDs = nil
		s.knownFilesSynced = false
		s.pendingFileAnchors = nil
		s.pendingTextAnchors = nil
		s.nextImageAnchorSeq = 0
		s.nextFileAnchorSeq = 0
		s.nextPasteAnchorSeq = 0
		if s.internalFiles != nil && s.internalFiles != files {
			s.internalFiles.Clear()
		}
	}
	if files != nil {
		files.Clear()
	}
}

// PushHistory appends a non-empty submitted prompt to History, deduplicating
// consecutive identical entries and resetting any active history traversal.
func (s *State) PushHistory(text string) {
	if s == nil || strings.TrimSpace(text) == "" {
		return
	}
	n := len(s.History)
	if n == 0 || s.historyStart != &s.History[0] {
		// The host replaced the public plain-text history.
		s.historyRefs = nil
	}
	duplicate := n > 0 && s.History[n-1] == text
	if !duplicate {
		s.History = append(s.History, text)
		if overflow := len(s.History) - maxHistoryEntries; overflow > 0 {
			s.History = slices.Delete(s.History, 0, overflow)
			if len(s.historyRefs) > 0 {
				retained := make(map[int]historyEntry)
				for idx, entry := range s.historyRefs {
					if idx >= overflow && idx < n {
						retained[idx-overflow] = entry
					}
				}
				s.historyRefs = retained
			}
		}
	}
	idx := len(s.History) - 1
	// Synchronous callers usually push the live draft. Also accept the last
	// submitted snapshot when the host cleared the draft before recording it.
	var entry historyEntry
	switch {
	case s.Text == text:
		if s.Text != s.lastText {
			s.reconcileRefsWithCaret(-1)
		}
		entry = historyEntry{text: text, refs: composercore.CloneTrackedRefs(s.refs)}
	case s.submittedHistory.text == text:
		entry = s.submittedHistory
	case duplicate:
		entry = s.historyRefs[idx]
	}
	s.submittedHistory = historyEntry{}
	if len(entry.refs) > 0 {
		if s.historyRefs == nil {
			s.historyRefs = make(map[int]historyEntry)
		}
		s.historyRefs[idx] = entry
	} else {
		delete(s.historyRefs, idx)
	}
	s.historyStart = nil
	if len(s.historyRefs) != 0 {
		s.historyStart = &s.History[0]
	}
	s.ResetHistoryNavigation()
}

func (s *State) recalledHistoryRefs(idx int) []composercore.TrackedRef {
	entry := s.historyRefs[idx]
	if len(entry.refs) == 0 || s.historyStart != &s.History[0] || entry.text != s.History[idx] {
		return nil
	}
	return composercore.CloneTrackedRefs(entry.refs)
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
	s.historyScratchRefs = nil
	s.historyRecalled = ""
}

// ClearDraft clears Text, drops tracked references and collapsed pasted cards,
// clears any internally owned attachment files, resets completion and history
// navigation state, and moves the caret to the start on the next build.
func (s *State) ClearDraft() {
	if s == nil {
		return
	}
	s.Text = ""
	s.lastText = ""
	s.refs = nil
	s.selectedCommand = nil
	s.pastedSnippets = nil
	s.expandedSnippetID = ""
	s.attachmentAnchors = nil
	s.knownFileIDs = nil
	s.knownFilesSynced = false
	s.pendingFileAnchors = nil
	s.pendingTextAnchors = nil
	s.nextImageAnchorSeq = 0
	s.nextFileAnchorSeq = 0
	s.nextPasteAnchorSeq = 0
	s.lastEscapeStopAt = time.Time{}
	s.ConsumeIncludedDraftAttachments()
	s.dockScopeOpen = false
	if s.internalFiles != nil {
		s.internalFiles.Clear()
	}
	s.resetCompletionPopup()
	s.ResetHistoryNavigation()
	s.setPendingCaret(0)
}

// ReplaceDraft directly overwrites Text with text without empty checks,
// backups or concatenation, clears stale tracked references, exits history
// navigation, and moves the caret to the end of the replacement on the next build.
func (s *State) ReplaceDraft(text string) {
	if s == nil {
		return
	}
	s.Text = text
	s.lastText = text
	s.refs = nil
	s.attachmentAnchors = nil
	s.selectedCommand = nil
	s.resetCompletionPopup()
	s.ResetHistoryNavigation()
	s.setPendingCaret(utf8.RuneCountInString(text))
}

// ReplaceDraftWithReferences atomically overwrites Text with text and restores
// refs as structured references validated against text. Each reference's
// RuneStart/RuneEnd span is clamped to text bounds and checked for an exact
// Token match at valid token boundaries; mismatched, invalid, or overlapping
// references are filtered out. Any active completion popup and history
// navigation are reset, and the caret moves to the end of text on the next build.
func (s *State) ReplaceDraftWithReferences(text string, refs []Reference) {
	if s == nil {
		return
	}
	s.Text = text
	s.lastText = text
	s.refs = restoreTrackedReferences(text, refs)
	reconcileAttachmentAnchorsFromRefs(s)
	s.selectedCommand = nil
	s.resetCompletionPopup()
	s.ResetHistoryNavigation()
	s.setPendingCaret(utf8.RuneCountInString(text))
}

func (s *State) resetCompletionPopup() {
	if s == nil {
		return
	}
	s.completionOpen = false
	s.chooserKind = ""
	s.chooserDraft = ""
	s.chooserQuery = ""
	s.chooserAutoFocused = false
	s.completionWasOpen = false
	s.completionDismissed = false
	s.dismissedTrigger = triggerSignature{}
	s.lastTrigger = triggerSignature{}
	s.activeIndex = 0
	s.activeItemKey = composercore.ItemKey{}
	s.activeCategory = ""
	s.activeVariants = nil
	s.lastHoveredKey = composercore.ItemKey{}
	s.scrollToActive = false
}

const escapeStopDoubleWindow = 700 * time.Millisecond

// EscapeStopArmed reports whether a first Escape press has armed double-Escape
// streaming cancellation within the active 700 ms confirmation window.
func (s *State) EscapeStopArmed(now time.Time) bool {
	if s == nil || s.lastEscapeStopAt.IsZero() {
		return false
	}
	if now.IsZero() {
		now = time.Now()
	}
	delta := now.Sub(s.lastEscapeStopAt)
	return delta >= 0 && delta <= escapeStopDoubleWindow
}

// Options configures one Composer build. All labels have localized defaults.
// MinLines and MaxLines default to 2 and 8 in compact mode; ExpandedHeight
// defaults to 280 DIP when State.Expanded is true. A positive MaxHeight
// budgets the whole composer, including trays, toolbar and footer. The editor
// yields space to that chrome and scrolls internally. Allow room for the
// supplied slots and at least one line of editing. Synchronous slot callbacks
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
	CollapseOnSubmit   bool
	EscapeStop         EscapeStopMode
	Voice              VoiceOptions
	Completion         CompletionOptions
	Attachments        AttachmentOptions
	Toolbar            ToolbarOptions
	Orchestration      OrchestrationOptions
	Disabled           bool
	ReadOnly           bool
	ReduceMotion       bool
	MaxWidth           float32
	MaxHeight          float32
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
