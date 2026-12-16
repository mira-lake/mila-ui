package composer

import (
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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
// send button. The host owns clearing the draft and executing the request.
// References contains the reconciled structured
// references still intact in Text at submission time; Attachments holds
// zero-copy file summaries (raw bytes remain readable via
// SubmitEvent.AttachmentData or dropzone.State.ItemData); PastedSnippets holds
// a snapshot of active collapsed long-paste cards. DraftAttachments contains
// the included lightweight cards in the active draft.
type SubmitEvent struct {
	// Text is the submitted draft text at the moment of submission.
	Text string
	// Mode is the resolved SendMode for this submission (queue, steer, or interrupt).
	Mode SendMode
	// PlanMode reports whether Plan Mode was active when the user submitted.
	PlanMode bool
	// References lists reconciled structured references still intact in Text at submission time.
	References []Reference
	// Attachments holds zero-copy file summaries from the dropzone state.
	Attachments []dropzone.ItemSummary
	// PastedSnippets holds a snapshot of collapsed long-paste cards attached to the draft.
	PastedSnippets []PastedSnippet
	// DraftAttachments contains included lightweight attachment cards in the active draft.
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
	// Enabled displays the in-place voice recording control in the composer toolbar.
	Enabled bool
	// Phase supplies the current host-owned recorder lifecycle phase.
	Phase func() recorder.Phase
	// Elapsed supplies the host-measured recording duration while recording.
	Elapsed func() time.Duration
	// Samples supplies normalized [0, 1] microphone amplitudes for the in-place
	// four-bar equalizer while Recording. When empty or nil, the recorder uses
	// a calm simulated vocal cadence; when supplied with silent values, bars
	// settle to the quiet baseline.
	Samples func() []float32
	// OnStart is invoked when the user activates the microphone button to start voice capture.
	OnStart func()
	// OnConfirm is invoked when the user confirms the active voice recording for transcription.
	OnConfirm func()
	// OnCancel is invoked when the user cancels the active voice recording.
	OnCancel func()
}

type triggerSignature struct {
	kind      composercore.TriggerKind
	runeStart int
	rawQuery  string
}

// DockOptions configures the compact attachment and reference dock inside the
// composer's bottom toolbar. By default, file, image, pasted snippet, and
// lightweight draft attachments stay visible in the dock, duplicated inline
// completion reference chips are omitted, and the dock starts expanded with a
// leading collapse/expand toggle button.
type DockOptions struct {
	// ShowReferences displays bottom dock chips for inline completion references
	// ('@', '#', '$', and '/') alongside attachments. When nil or false (the
	// default), completion references appear only as styled inline pills in the
	// editor.
	ShowReferences prop.Bool
	// DefaultCollapsed starts the dock folded into its compact leading count
	// button when a State mounts for the first time. Use State.SetDockCollapsed
	// to update the live collapsed state at runtime.
	DefaultCollapsed bool
	// DisableCollapse hides the leading collapse/expand toggle button and keeps
	// visible dock items expanded inline.
	DisableCollapse bool
	// OnCollapsedChange runs when the user toggles the dock's collapsed state
	// via the leading toolbar button.
	OnCollapsedChange func(collapsed bool)
}

type editorState struct {
	draftRevision                                     uint64 // Advances on draft replacement, including same-text replacements.
	keyGen                                            uint64 // Generation of the State mounted at this Composer root.
	editorHandle                                      ui.Element
	editorLines                                       ui.TextLines
	editorText                                        string
	lastEditorText                                    string
	lastText                                          string
	pillProj                                          composercore.PillProjection
	pillProjKey                                       pillProjCacheKey
	pillProjValid                                     bool
	pillProjRevision                                  uint64
	highlightRangesRev                                uint64
	highlightRangesPal                                composerPalette
	highlightRangesValid                              bool
	highlightRanges                                   []ui.TextRange
	wasComposing                                      bool
	lastDispCaret                                     int
	keyTextPending, interceptAction, reverseSelection bool

	refArchive           []refArchiveEntry
	inlinePills          inlinePillState
	hasPendingSel        bool
	pendingSelStart      int
	pendingSelEnd        int
	lastSelStart         int
	hasLineBounds        bool
	minLines             int
	maxLines             int
	applyLineBounds      func(int, int)
	lastSelEnd           int
	shortRefsSeen        bool
	lastDisableShortRefs bool
	shortRefSyncNeeded   bool
	cachedMetaValid      bool
	cachedMetaText       string
	cachedMetaRefLen     int
	cachedRuneLen        int
	cachedFullTokens     bool
	refs                 []composercore.TrackedRef
	selectedCommand      *CompletionItem
	pendingFocusID       string
	pendingFocusEditor   bool
}

type completionState struct {
	chooserKind              TriggerKind
	chooserDraft             string
	chooserQuery             string
	chooserFilterInput       ui.Element
	chooserAutoFocused       bool
	queryCatalog             queryCatalog
	lastVariants             map[composercore.ItemKey]string
	activeVariants           map[composercore.ItemKey]string
	completionOpen           bool
	completionWasOpen        bool
	completionDismissed      bool
	dismissedTrigger         triggerSignature
	lastTrigger              triggerSignature
	activeIndex              int
	activeItemKey            composercore.ItemKey
	activeRowManual          bool
	returnFolder             string
	activeCategory           string
	lastHoveredKey           composercore.ItemKey
	scrollToActive           bool
	completionScroll         *ui.ScrollState
	completionViewportHeight float32
	rankCache                completionRankCache
}

type attachmentState struct {
	detachedRules        dropzone.Rules
	onAttachmentsChange  func()
	pastedSnippets       []PastedSnippet
	nextSnippetID        uint64
	expandedSnippetID    string
	internalFiles        *dropzone.State
	internalViewer       *imageviewer.State
	dragActive           bool
	fileRefDragActive    bool
	seenDropAnnounceSeq  uint64
	attachmentViewer     *imageviewer.State
	viewerRequest        imageviewer.Request
	viewerDraftID        string
	viewerThumbnail      *ui.Bitmap
	viewerFiles          *dropzone.State
	viewerEpoch          uint64
	attachmentAnchors    map[string]attachmentAnchor
	knownFileIDs         map[string]struct{}
	knownFilesSynced     bool
	pendingFileAnchors   []pendingFileAnchor
	pendingTextAnchors   []pendingTextAnchor
	nextImageAnchorSeq   int
	nextFileAnchorSeq    int
	nextPasteAnchorSeq   int
	draftAttachments     []QueuedAttachment
	draftExcludedIDs     map[string]bool
	nextDraftAttachSeq   uint64
	attachmentResetEpoch uint64
}

type trayState struct {
	draftBox             draftBoxState
	sendMenuOpen         bool
	plusMenuOpen         bool
	focusPin             string
	execState            ExecutionState
	dockDefaultApplied   bool
	lastDefaultCollapsed bool
	dockScopeOpen        bool
	dockScroll           *ui.ScrollState
	lastEscapeStopAt     time.Time
}

type orchestrationState struct {
	orchestration       composercore.OrchestrationQueue
	activeFiles         *dropzone.State
	mountedFiles        *dropzone.State
	checkoutFileStash   draftFileStash
	checkoutPendingFile []pendingFileAnchor
	checkoutPendingText []pendingTextAnchor
	orchMoreOpen        bool
	orchSelectedIDs     map[string]bool
	orchFocusID         string
	orchPreview         orchPreviewState
	orchRemoval         orchRemovalMotion
	orchDrag            orchDragState
	orchScroll          *ui.ScrollState
	orchScrollAnchor    orchScrollAnchor
}

// State holds caller-retained editing and UI state for one composer instance.
// Retain one State per object and window. A zero-value State is ready to use.
// Call Close when permanently retiring a State so pending background
// preparation work, decoded thumbnails, viewer state, and stashes are disposed
// promptly; a closed State cannot be reused.
type State struct {
	closed       bool
	canInteract  func() bool
	deferAnchors func()
	changes      *ui.Signal[uint64]
	queueChanges *ui.Signal[uint64]

	// Text holds the active draft text synchronized with the mounted multiline editor.
	Text string
	// SendMode stores the active SendMode when SendModeVisibility exposes mode switching.
	SendMode SendMode
	// PlanMode stores whether Plan Mode is active for the current session.
	PlanMode bool
	// Expanded stores whether the editor is toggled into its tall expanded height.
	Expanded bool
	// DockCollapsed stores whether the attachment and reference dock strip is collapsed.
	DockCollapsed bool
	// PinnedActions lists ToolbarAction IDs pinned onto the inner bottom toolbar in display order.
	PinnedActions []string

	ed   editorState
	comp completionState
	att  attachmentState
	tray trayState
	orch orchestrationState
}

func (e *editorState) retireTransient() {
	e.inlinePills.reset()
	e.wasComposing = false

	e.lastDispCaret = -1
	e.pendingFocusID = ""
	e.pendingFocusEditor = false
}

func (e *editorState) close() {
	e.draftRevision++
	e.editorText = ""
	e.lastEditorText = ""
	e.lastText = ""
	e.pillProj = composercore.PillProjection{}
	e.pillProjKey = pillProjCacheKey{}
	e.pillProjValid = false
	e.pillProjRevision++
	e.highlightRangesRev = 0
	e.highlightRangesPal = composerPalette{}
	e.highlightRangesValid = false
	e.highlightRanges = nil
	e.refArchive = nil
	e.hasPendingSel = false
	e.pendingSelStart = 0
	e.pendingSelEnd = 0
	e.lastSelStart = 0
	e.lastSelEnd = 0
	e.shortRefsSeen = false
	e.lastDisableShortRefs = false
	e.shortRefSyncNeeded = false
	e.cachedMetaValid = false
	e.cachedMetaText = ""
	e.cachedMetaRefLen = 0
	e.cachedRuneLen = 0
	e.cachedFullTokens = false
	e.refs = nil
	e.selectedCommand = nil
	e.inlinePills = inlinePillState{}
}

func (c *completionState) resetPopup() {
	c.completionOpen = false
	c.chooserKind = ""
	c.chooserDraft = ""
	c.chooserQuery = ""
	c.chooserAutoFocused = false
	c.completionWasOpen = false
	c.completionDismissed = false
	c.dismissedTrigger = triggerSignature{}
	c.lastTrigger = triggerSignature{}
	c.activeIndex = 0
	c.activeItemKey = composercore.ItemKey{}
	c.activeRowManual = false
	c.returnFolder = ""
	c.activeCategory = ""
	c.activeVariants = nil
	c.lastHoveredKey = composercore.ItemKey{}
	c.scrollToActive = false
	c.completionScroll = ui.NewScrollState()
	c.completionViewportHeight = 0
	c.rankCache.clear()
}

func (c *completionState) retireTransient() {
	c.queryCatalog.keys(nil, c.lastVariants, c.activeVariants)
	c.resetPopup()
}

func (c *completionState) close() {
	c.lastVariants = nil
	c.queryCatalog = queryCatalog{}
}

func (a *attachmentState) retireTransient() {
	a.expandedSnippetID = ""
	a.invalidateViewer()
	a.dragActive = false
	a.fileRefDragActive = false
}

func (a *attachmentState) close() {
	if a.internalFiles != nil {
		a.internalFiles.Close()
		a.internalFiles = nil
	}
	if a.internalViewer != nil {
		a.internalViewer.Dismiss()
		a.internalViewer = nil
	}
	a.pastedSnippets = nil
	a.nextSnippetID = 0
	a.attachmentAnchors = nil
	a.knownFileIDs = nil
	a.knownFilesSynced = false
	a.pendingFileAnchors = nil
	a.pendingTextAnchors = nil
	a.nextImageAnchorSeq = 0
	a.nextFileAnchorSeq = 0
	a.nextPasteAnchorSeq = 0
	a.draftAttachments = nil
	a.draftExcludedIDs = nil
	a.nextDraftAttachSeq = 0
	a.seenDropAnnounceSeq = 0
	a.attachmentResetEpoch++
}

func (t *trayState) retireTransient() {
	t.sendMenuOpen = false
	t.plusMenuOpen = false
	t.execState.Dismiss()
	t.dockScopeOpen = false
	t.lastEscapeStopAt = time.Time{}
	t.draftBox.clearPreviewImmediate()
}

func (t *trayState) close() {
	t.draftBox.discardStashes()
	t.dockDefaultApplied = false
	t.lastDefaultCollapsed = false
	t.dockScroll = ui.NewScrollState()
	t.draftBox = draftBoxState{}
}

func (o *orchestrationState) retireTransient() {
	o.orchMoreOpen = false
	o.orchSelectedIDs = nil
	o.orchFocusID = ""
	o.orchPreview = orchPreviewState{}
	o.orchRemoval = orchRemovalMotion{}
	o.orchDrag.resetActive()
	o.orchScrollAnchor = orchScrollAnchor{}
}

func (o *orchestrationState) close() {
	o.checkoutFileStash.discard()
	o.checkoutPendingFile = nil
	o.checkoutPendingText = nil
	o.orchestration = composercore.OrchestrationQueue{}
	o.activeFiles = nil
	o.mountedFiles = nil
	o.orchScroll = ui.NewScrollState()
}

// NewState allocates an initialized State ready to pass to Composer.
func NewState() *State {
	return &State{}
}

// EditorViewport describes the native multiline editor in DIPs.
type EditorViewport struct {
	// X is the horizontal scroll offset in DIPs.
	X float32
	// Y is the vertical scroll offset in DIPs.
	Y float32
	// MaxY is the maximum vertical scroll offset in DIPs (clamped to >= 0).
	MaxY float32
}

// EditorScroll returns a snapshot of the native text viewport. The native
// text engine owns the offset and keeps the caret visible.
func (s *State) EditorScroll() EditorViewport {
	if s == nil || !s.ed.editorHandle.Valid() {
		return EditorViewport{}
	}
	lines := s.ed.editorLines
	return EditorViewport{X: lines.ScrollX, Y: lines.ScrollY, MaxY: max(0, lines.Height()-s.ed.editorHandle.LayoutBounds().H)}
}

// TextSelection returns the current selection or caret position as canonical
// Unicode rune offsets into State.Text, independent of any visual inline pill
// spacing inside the native editor buffer.
func (s *State) TextSelection() (start, end int) {
	if s == nil {
		return 0, 0
	}
	if s.ed.hasPendingSel {
		if s.ed.pendingSelStart <= s.ed.pendingSelEnd {
			return s.ed.pendingSelStart, s.ed.pendingSelEnd
		}
		return s.ed.pendingSelEnd, s.ed.pendingSelStart
	}
	return s.ed.lastSelStart, s.ed.lastSelEnd
}

// AttachmentData returns a cloned copy of the in-memory bytes stored for the
// internally owned attachment matching id (when AttachmentOptions.Files is nil).
// It returns nil, false when the item is missing or holds no in-memory bytes.
func (s *State) AttachmentData(id string) ([]byte, bool) {
	if s == nil || s.att.internalFiles == nil {
		return nil, false
	}
	return s.att.internalFiles.ItemData(id)
}

// FlushAttachments waits for any in-flight background preparation on internally
// owned attachment state (when AttachmentOptions.Files is nil) and applies
// ready batches on the calling UI thread.
func (s *State) FlushAttachments() bool {
	if s == nil || s.att.internalFiles == nil {
		return false
	}
	return s.att.internalFiles.FlushAsync()
}

// SetDockCollapsed updates DockCollapsed on the window thread and publishes
// once when the value changes without invoking DockOptions.OnCollapsedChange.
func (s *State) SetDockCollapsed(collapsed bool) {
	if s == nil || s.closed || s.DockCollapsed == collapsed {
		return
	}
	s.DockCollapsed = collapsed
	s.Refresh()
}

// SetExpanded updates Expanded on the window thread and publishes once when
// the value changes without invoking Options.OnExpandedChange.
func (s *State) SetExpanded(expanded bool) {
	if s == nil || s.closed || s.Expanded == expanded {
		return
	}
	s.Expanded = expanded
	s.Refresh()
}

// SetPlanMode updates PlanMode on the window thread and publishes once when
// the value changes without invoking Options.OnPlanModeChange.
func (s *State) SetPlanMode(planMode bool) {
	if s == nil || s.closed || s.PlanMode == planMode {
		return
	}
	s.PlanMode = planMode
	s.Refresh()
}

// SetSendMode updates SendMode on the window thread (normalizing unsupported
// values to SendModeQueue) and publishes once when the value changes without
// invoking Options.OnSendModeChange.
func (s *State) SetSendMode(mode SendMode) {
	if s == nil || s.closed {
		return
	}
	mode = normalizeSendMode(mode)
	if s.SendMode == mode {
		return
	}
	s.SendMode = mode
	s.Refresh()
}

func normalizeLineBounds(minLines, maxLines int) (int, int) {
	lo := minLines
	if lo <= 0 {
		lo = composerDefaultMinLines
	}
	hi := maxLines
	if hi <= 0 {
		hi = composerDefaultMaxLines
	}
	if hi < lo {
		hi = lo
	}
	return lo, hi
}

// SetLineBounds updates the live minimum and maximum auto-grow line bounds of
// the mounted composer editor on the window thread so dynamic layout updates
// and expand/collapse transitions share the same bounds. Zero or negative
// values fall back to Composer's default line bounds. Unmounting resets any
// live override so the next mount starts from its Options.MinLines/MaxLines.
func (s *State) SetLineBounds(minLines, maxLines int) {
	if s == nil || s.closed {
		return
	}
	lo, hi := normalizeLineBounds(minLines, maxLines)
	if s.ed.hasLineBounds && s.ed.minLines == lo && s.ed.maxLines == hi {
		return
	}
	s.ed.hasLineBounds = true
	s.ed.minLines, s.ed.maxLines = lo, hi
	if s.ed.applyLineBounds != nil {
		s.ed.applyLineBounds(lo, hi)
	}
}

// detachMount detaches live mount ownership of external attachment containers
// when the composer unmounts, then retires transient UI.
func (s *State) detachMount() {
	if s == nil {
		return
	}
	s.ed.applyLineBounds = nil
	s.ed.hasLineBounds = false
	s.ed.minLines = 0
	s.ed.maxLines = 0
	s.releaseFileSource()
	s.orch.mountedFiles = nil
	s.ed.editorLines = ui.TextLines{}
	s.retireTransientUI()
}

// retireTransientUI releases presentation and input state while retaining the
// draft, active checkout, and queued blocks.
func (s *State) retireTransientUI() {
	s.comp.retireTransient()
	s.tray.retireTransient()
	s.att.retireTransient()
	s.ed.retireTransient()
	s.orch.retireTransient()
}

// Close permanently disposes internally owned attachment and viewer resources
// (canceling pending background preparation jobs and releasing owned thumbnails)
// and clears transient UI state on s, including any image opened by s.
// Close also releases draft-slot and checkout stashes held in caller-owned
// file states; the caller remains responsible for closing those file states.
// A closed State cannot be reused; subsequent mounts and mutations are ignored
// while canonical exported fields remain readable. Safe on a nil receiver and
// idempotent.
func (s *State) Close() {
	if s == nil || s.closed {
		return
	}
	s.closed = true
	s.detachMount()
	s.tray.close()
	s.orch.close()
	s.att.close()
	s.ed.close()
	s.comp.close()
	s.queueChanged()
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
	if s == nil || s.closed || id == "" || s.IsActionPinned(id) {
		return false
	}
	s.PinnedActions = append(s.PinnedActions, id)
	s.Refresh()
	return true
}

// UnpinAction removes every occurrence of id from PinnedActions and reports
// whether PinnedActions changed.
func (s *State) UnpinAction(id string) bool {
	if s == nil || s.closed || id == "" || len(s.PinnedActions) == 0 {
		return false
	}
	n := 0
	for _, v := range s.PinnedActions {
		if v != id {
			s.PinnedActions[n] = v
			n++
		}
	}
	if n == len(s.PinnedActions) {
		return false
	}
	clear(s.PinnedActions[n:])
	s.PinnedActions = s.PinnedActions[:n]
	s.Refresh()
	return true
}

// TogglePinAction pins id when absent or unpins it when present, returning the
// resulting pinned state.
func (s *State) TogglePinAction(id string) bool {
	if s == nil || s.closed || id == "" {
		return false
	}
	if s.IsActionPinned(id) {
		s.UnpinAction(id)
		return false
	}
	s.PinAction(id)
	return true
}

func composerAttachmentsPreparing(o resolvedOptions, files *dropzone.State) bool {
	return o.attEnabled && files != nil && files.PendingAsync()
}

// PastedSnippets returns a copy of the active collapsed long-paste cards
// currently attached to the draft.
func (s *State) PastedSnippets() []PastedSnippet {
	if s == nil || len(s.att.pastedSnippets) == 0 {
		return nil
	}
	out := make([]PastedSnippet, len(s.att.pastedSnippets))
	copy(out, s.att.pastedSnippets)
	return out
}

// AddPastedSnippet creates and appends a collapsed pasted-text card for text.
// Empty text returns a zero PastedSnippet without mutating State.
func (s *State) AddPastedSnippet(text string) PastedSnippet {
	if s == nil || s.closed || text == "" {
		return PastedSnippet{}
	}
	id := s.nextAttachmentID("paste-", &s.att.nextSnippetID)
	snip := buildPastedSnippet(id, text)
	s.att.pastedSnippets = append(s.att.pastedSnippets, snip)
	s.Refresh()
	return snip
}

// RemovePastedSnippet removes the collapsed pasted-text card matching id and
// reports whether an entry was found and removed.
func (s *State) RemovePastedSnippet(id string) bool {
	if s == nil || s.closed || id == "" {
		return false
	}
	for i := range s.att.pastedSnippets {
		if s.att.pastedSnippets[i].ID == id {
			s.att.pastedSnippets = slices.Delete(s.att.pastedSnippets, i, i+1)
			if s.att.expandedSnippetID == id {
				s.att.expandedSnippetID = ""
			}
			removeAttachmentAnchorsForID(s, id)
			s.Refresh()
			return true
		}
	}
	return false
}

// RestorePastedSnippet removes the collapsed pasted-text card matching id and
// restores its full text into Text, preserving any existing draft text and
// moving the caret to the end of the restored content on the next update.
func (s *State) RestorePastedSnippet(id string) bool {
	if s == nil || s.closed || id == "" {
		return false
	}
	idx := -1
	for i := range s.att.pastedSnippets {
		if s.att.pastedSnippets[i].ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return false
	}
	snip := s.att.pastedSnippets[idx]
	s.att.pastedSnippets = slices.Delete(s.att.pastedSnippets, idx, idx+1)
	if s.att.expandedSnippetID == id {
		s.att.expandedSnippetID = ""
	}
	delete(s.att.attachmentAnchors, id)
	if editAttachmentAnchors(s, func(candidate string) bool { return candidate == id }, snip.Text) {
		s.Refresh()
		return true
	}
	oldText := s.Text
	caretPos := 0
	if s.Text == "" {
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
	s.ed.refs = composercore.ReconcileRefsAfterEdit(oldText, s.Text, caretPos, s.ed.refs)
	s.ed.lastText = s.Text
	s.invalidateDisplaySync()
	s.setPendingCaret(caretPos)
	s.Refresh()
	return true
}

func (s *State) setPendingCaret(pos int) {
	if s == nil {
		return
	}
	s.ed.pendingSelStart = pos
	s.ed.pendingSelEnd = pos
	s.ed.hasPendingSel = true
}

func (s *State) setPendingSelection(start, end int) {
	if s == nil {
		return
	}
	s.ed.pendingSelStart = start
	s.ed.pendingSelEnd = end
	s.ed.hasPendingSel = true
}

// ClearAttachments removes all collapsed pasted snippets, strips inline
// attachment anchors from Text while preserving user prose, clears transient
// drop errors, and clears files (or internal attachment state when owned).
func (s *State) ClearAttachments(files *dropzone.State) {
	if s == nil || s.closed {
		return
	}
	s.clearAttachmentsNoRefresh(files)
	s.Refresh()
}

func (s *State) clearAttachmentsNoRefresh(files *dropzone.State) {
	if s != nil {
		s.invalidateAttachmentViewer()
		s.att.attachmentResetEpoch++
		removeAllAttachmentAnchors(s)
		s.att.pastedSnippets = nil
		s.att.expandedSnippetID = ""
		s.att.attachmentAnchors = nil
		s.att.knownFileIDs = nil
		s.att.knownFilesSynced = false
		s.att.pendingFileAnchors = nil
		s.att.pendingTextAnchors = nil
		s.att.nextImageAnchorSeq = 0
		s.att.nextFileAnchorSeq = 0
		s.att.nextPasteAnchorSeq = 0
		if s.att.internalFiles != nil && s.att.internalFiles != files {
			s.att.internalFiles.Clear()
		}
	}
	if files != nil {
		files.Clear()
	}
}

func (s *State) resetCompletionPopup() {
	if s == nil {
		return
	}
	s.comp.resetPopup()
}

const escapeStopDoubleWindow = 700 * time.Millisecond

// EscapeStopArmed reports whether a first Escape press has armed double-Escape
// streaming cancellation within the active 700 ms confirmation window.
func (s *State) EscapeStopArmed(now time.Time) bool {
	if s == nil || s.tray.lastEscapeStopAt.IsZero() {
		return false
	}
	if now.IsZero() {
		now = time.Now()
	}
	delta := now.Sub(s.tray.lastEscapeStopAt)
	return delta >= 0 && delta <= escapeStopDoubleWindow
}

// Options configures a Composer instance. All labels have localized defaults.
// MinLines and MaxLines default to 2 and 8 in compact mode; ExpandedHeight
// defaults to 280 DIP when State.Expanded is true. A positive MaxHeight
// budgets the whole composer, including trays, toolbar and footer. The editor
// yields space to that chrome and scrolls internally. Allow room for the
// supplied slots and at least one line of editing. Disable Composer with native
// Element.Disabled on the returned element or an ancestor container, and
// configure reduced motion via theme.WithReducedMotion or motion.Adopt.
type Options struct {
	// Label sets the accessible label for the multiline composer editor.
	Label prop.Text
	// Placeholder sets the placeholder prompt displayed when the editor is empty.
	Placeholder prop.Text
	// Status supplies the current host-owned send/streaming lifecycle status.
	Status func() Status
	// HasAttachments reports host-owned external attachments that enable submission even when Text is empty.
	HasAttachments prop.Bool
	// SubmitShortcut selects whether Enter or Ctrl/Cmd+Enter submits the draft.
	SubmitShortcut SubmitShortcut
	// AllowEmptySubmit allows the configured submit shortcut and send button to
	// invoke OnSubmit even when the draft has no text or attachments. A nil
	// or false value preserves the default behavior of blocking empty submits.
	// When StatusStreaming is active, an empty draft still exposes Stop and keeps
	// EscapeStop behavior unchanged.
	AllowEmptySubmit prop.Bool
	// SendModeVisibility controls when the send-mode selector menu is exposed beside the send button.
	SendModeVisibility SendModeVisibility
	// MinLines sets the minimum visible editor lines in compact mode; <= 0 defaults to 2.
	MinLines int
	// MaxLines sets the maximum auto-growing editor lines in compact mode before scrolling; <= 0 defaults to 8.
	MaxLines int
	// ExpandedHeight sets the editor height in DIPs while State.Expanded is true; <= 0 defaults to 280 DIP.
	ExpandedHeight prop.Float32
	// DisableExpand hides the top-right expand/collapse editor toggle.
	DisableExpand bool
	// CollapseOnSubmit collapses State.Expanded back to compact height when submitting.
	CollapseOnSubmit bool
	// EscapeStop configures whether pressing Escape once or twice stops active streaming in an empty editor.
	EscapeStop EscapeStopMode
	// DraftBox configures multi-slot draft switching and preview indicators.
	DraftBox DraftBoxOptions
	// Voice configures the in-place voice capture button and equalizer.
	Voice VoiceOptions
	// Completion configures trigger-symbol ('@', '#', '$', '/') completion popups and reference tracking.
	Completion CompletionOptions
	// Attachments configures drag-and-drop files, clipboard paste, image inspection, and long-paste collapsing.
	Attachments AttachmentOptions
	// Dock configures the compact attachment and reference dock strip in the composer chrome.
	Dock DockOptions
	// Toolbar configures the leading "+" action menu, pinned actions, context ring, and execution picker.
	Toolbar ToolbarOptions
	// TagTint scales the semantic color concentration of inline references,
	// commands, skills and attachment anchors from 0% neutral monochrome to
	// 100% full accent saturation. The zero value inherits the appearance tint (40% by default).
	TagTint theme.Tint
	// IconTint overrides TagTint for file and folder icons.
	IconTint theme.Tint
	// UsageBorder optionally turns the composer card's outer perimeter into an
	// ambient remaining-usage progress border. The zero value keeps the default
	// card border.
	UsageBorder UsageBorderOptions
	// PlanTint scales the green card surface wash and border tint while
	// State.PlanMode is active. A nil reader or 0% leaves the card neutral,
	// since the toolbar Plan pill already marks Plan mode; 100% tints fully.
	// With UsageBorder enabled, the arc length still traces quota while the
	// tint takes over its color.
	PlanTint func() theme.Tint
	// Orchestration configures the visual block orchestration queue rail and checkout workflow.
	Orchestration OrchestrationOptions
	// ReadOnly prevents editing, pasting, attachment mutations, and submission while preserving reading and inspection.
	ReadOnly prop.Bool
	// MaxWidth caps the composer card width in DIPs when positive.
	MaxWidth float32
	// MaxHeight budgets the overall composer height in DIPs (including trays, toolbar, and footer) when positive.
	MaxHeight prop.Float32

	// TopTray optionally renders custom host content above the composer card.
	TopTray func()
	// Header optionally renders custom host content inside the top band of the composer card.
	Header func()
	// LeadingToolbar optionally renders custom host controls on the leading side of the bottom toolbar.
	LeadingToolbar func()
	// TrailingToolbar optionally renders custom host controls on the trailing side of the bottom toolbar.
	TrailingToolbar func()
	// Footer optionally renders custom host content below the composer card.
	Footer func()

	// OnSubmit is invoked with the assembled SubmitEvent when the user submits the draft.
	OnSubmit func(SubmitEvent)
	// OnStop is invoked when the user activates the stop button or EscapeStop shortcut during streaming.
	OnStop func()
	// OnPlanModeChange is invoked whenever Plan Mode toggles via toolbar action or keyboard shortcut.
	OnPlanModeChange func(bool)
	// OnSendModeChange is invoked whenever the user changes State.SendMode.
	OnSendModeChange func(SendMode)
	// OnExpandedChange is invoked when the expand button toggles State.Expanded, Escape collapses it, or submission collapses it under CollapseOnSubmit; programmatic State.SetExpanded calls do not invoke it.
	OnExpandedChange func(bool)
	// OnEditor receives the native editor once per mounted draft slot.
	OnEditor func(editor *ui.TextAreaElement)
}
