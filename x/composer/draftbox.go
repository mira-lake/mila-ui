package composer

import (
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
	"weak"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/shortcut"
)

const (
	defaultDraftBoxSlots             = 2
	maxDraftBoxSlots                 = 32
	maxDraftBoxBarSlots              = 4
	maxDraftBoxPreviewItems          = 4
	draftPreviewHoldDuration         = 1200 * time.Millisecond
	draftIndicatorHeight     float32 = 18
	draftIndicatorGap        float32 = 6
	draftPreviewMaxWidth     float32 = 520
)

// DraftBoxOptions configures the multi-slot draft box inside Composer.
// The zero value enables a two-slot cyclic draft box switched with Alt+Up and
// Alt+Down, displaying a top-right status indicator when another slot holds
// content or a non-primary slot is active, and a brief read-only preview bar on
// each slot switch. Set Slots to 1 to disable multi-slot cycling.
type DraftBoxOptions struct {
	// Slots sets the number of cyclic draft slots. Values <= 0 default to 2;
	// a value of 1 disables multi-slot cycling. Values above 32 use 32 slots.
	Slots int
	// PrevShortcut overrides the keyboard shortcut that switches to the previous
	// draft slot. The zero value defaults to Alt+Up.
	PrevShortcut shortcut.Chord
	// NextShortcut overrides the keyboard shortcut that switches to the next
	// draft slot. The zero value defaults to Alt+Down.
	NextShortcut shortcut.Chord
	// HidePreview suppresses the temporary floating slot preview shown above
	// Composer when switching between draft slots.
	HidePreview bool
	// OnSlotChange runs after the active draft slot changes via keyboard shortcut,
	// receiving the newly active zero-based slot index.
	OnSlotChange func(index int)
}

// DraftSlotSummary describes the current contents of one draft box slot.
type DraftSlotSummary struct {
	// Index is the zero-based position of this draft slot.
	Index int
	// Active reports whether this slot is currently loaded into the editor.
	Active bool
	// HasContent reports whether the slot contains non-empty text, references, or attachments.
	HasContent bool
	// Preview is a concise single-line text excerpt of the slot's draft text.
	Preview string
	// ReferenceCount reports the number of structured references stored in this slot.
	ReferenceCount int
	// AttachmentCount reports the number of attachments and pasted snippets stored in this slot.
	AttachmentCount int
}

// DefaultDraftPrevShortcut returns the default shortcut (Alt+Up) for switching
// to the previous draft slot.
func DefaultDraftPrevShortcut() shortcut.Chord {
	return shortcut.NewChord(ui.Alt, ui.KeyUp)
}

// DefaultDraftNextShortcut returns the default shortcut (Alt+Down) for
// switching to the next draft slot.
func DefaultDraftNextShortcut() shortcut.Chord {
	return shortcut.NewChord(ui.Alt, ui.KeyDown)
}

type editorSlotKey struct {
	slot  int
	epoch uint64
}

func (k editorSlotKey) key() string {
	return "editor-slot-" + strconv.Itoa(k.slot) + "-" + strconv.FormatUint(k.epoch, 10)
}

type draftSlotRecord struct {
	selection          composercore.DraftSelection
	text               string
	hasText            bool
	runeLen            int
	hasFullTokenRefs   bool
	metaValid          bool
	refs               []composercore.TrackedRef
	draftAttachments   []QueuedAttachment
	draftExcludedIDs   map[string]bool
	pastedSnippets     []PastedSnippet
	attachmentAnchors  map[string]attachmentAnchor
	nextImageAnchorSeq int
	nextFileAnchorSeq  int
	nextPasteAnchorSeq int
	fileStash          draftFileStash
	pendingTextAnchors []pendingTextAnchor
	pendingFileAnchors []*pendingFileAnchor
}

func (r draftSlotRecord) attachmentCount() int {
	return len(r.draftAttachments) + len(r.pastedSnippets) + r.fileStash.count()
}

func (r draftSlotRecord) hasContent() bool {
	return r.hasText || len(r.refs) > 0 || r.attachmentCount() > 0
}

type draftBoxState struct {
	cardRevision    uint64
	fileTakeover    uint64
	fileEpoch       uint64
	fileSource      weak.Pointer[dropzone.State]
	detachedFiles   bool
	indicatorSlots  int
	indicatorFont   float32
	indicatorWidth  float32
	active          int
	limit           int
	editorEpoch     uint64
	slots           []draftSlotRecord
	previewUntil    time.Time
	previewVisible  bool
	pendingAnnounce bool
	slotKey         editorSlotKey
	slotKeyVal      string
}

func (s *State) editorSlotKey() string {
	k := editorSlotKey{slot: s.tray.draftBox.active, epoch: s.tray.draftBox.editorEpoch + s.ed.historyEpoch}
	if s.tray.draftBox.slotKeyVal == "" || s.tray.draftBox.slotKey != k {
		s.tray.draftBox.slotKey = k
		s.tray.draftBox.slotKeyVal = k.key()
	}
	return s.tray.draftBox.slotKeyVal
}

func resolveDraftBoxSlots(opts DraftBoxOptions) int {
	if opts.Slots <= 0 {
		return defaultDraftBoxSlots
	}
	return min(opts.Slots, maxDraftBoxSlots)
}

func resolveDraftShortcuts(opts DraftBoxOptions) (prev, next shortcut.Chord) {
	prev = opts.PrevShortcut.Normalized()
	if prev.IsZero() {
		prev = DefaultDraftPrevShortcut()
	}
	next = opts.NextShortcut.Normalized()
	if next.IsZero() {
		next = DefaultDraftNextShortcut()
	}
	return prev, next
}

func (s *State) effectiveDraftLimit(limit int) int {
	if limit > 0 {
		return min(limit, maxDraftBoxSlots)
	}
	if s != nil && s.tray.draftBox.limit > 0 {
		return min(s.tray.draftBox.limit, maxDraftBoxSlots)
	}
	return defaultDraftBoxSlots
}

// DraftSlotIndex returns the zero-based index of the active draft box slot.
func (s *State) DraftSlotIndex() int {
	if s == nil || s.tray.draftBox.active < 0 {
		return 0
	}
	return s.tray.draftBox.active
}

// DraftSlotSummaries returns a snapshot of the first slots draft box entries.
// When slots <= 0, the last configured slot count (or default 2) is used.
func (s *State) DraftSlotSummaries(slots int) []DraftSlotSummary {
	if s == nil {
		return nil
	}
	count := s.effectiveDraftLimit(slots)
	return s.draftSlotSummariesRange(0, count, count)
}

func (s *State) draftSlotSummariesRange(start, end, total int) []DraftSlotSummary {
	if s == nil || start >= end {
		return nil
	}
	out := make([]DraftSlotSummary, 0, end-start)
	// When the configured view shrinks to 1 slot (for example while disabled or
	// Slots=1), index 0 always reflects the currently active draft even if a
	// higher active slot index is remembered for re-enabling.
	collapsedSingle := total == 1
	for i := start; i < end; i++ {
		if i == s.tray.draftBox.active || (collapsedSingle && i == 0) {
			out = append(out, s.activeDraftSlotSummary(i))
			continue
		}
		out = append(out, s.inactiveDraftSlotSummary(i))
	}
	return out
}

func (s *State) activeDraftSlotSummary(index int) DraftSlotSummary {
	fileCount := 0
	if files := s.draftFiles(); files != nil {
		fileCount = files.Len()
	}
	attCount := fileCount + len(s.att.pastedSnippets) + len(s.att.draftAttachments)
	hasContent := strings.TrimSpace(s.Text) != "" || len(s.ed.refs) > 0 || attCount > 0
	return DraftSlotSummary{
		Index:           index,
		Active:          true,
		HasContent:      hasContent,
		Preview:         draftFirstLinePreview(s.Text),
		ReferenceCount:  len(s.ed.refs),
		AttachmentCount: attCount,
	}
}

func (s *State) inactiveDraftSlotSummary(index int) DraftSlotSummary {
	var rec draftSlotRecord
	if index < len(s.tray.draftBox.slots) {
		rec = s.tray.draftBox.slots[index]
	}
	return DraftSlotSummary{
		Index:           index,
		Active:          false,
		HasContent:      rec.hasContent(),
		Preview:         draftFirstLinePreview(rec.text),
		ReferenceCount:  len(rec.refs),
		AttachmentCount: rec.attachmentCount(),
	}
}

func (s *State) draftSlotHasContent(index int) bool {
	if s == nil || index < 0 {
		return false
	}
	if index == s.tray.draftBox.active {
		if strings.TrimSpace(s.Text) != "" || len(s.ed.refs) > 0 || len(s.att.pastedSnippets) > 0 || len(s.att.draftAttachments) > 0 {
			return true
		}
		if files := s.draftFiles(); files != nil && files.Len() > 0 {
			return true
		}
		return false
	}
	if index < len(s.tray.draftBox.slots) {
		return s.tray.draftBox.slots[index].hasContent()
	}
	return false
}

// draftFirstLinePreview folds whitespace on the first non-empty line.
func draftFirstLinePreview(text string) string {
	return firstLinePreview(text, 48)
}

// SelectDraftSlot switches the active editor draft to zero-based slot index,
// isolating text, structured references, pasted snippets, draft attachments,
// pending anchors, and live attachment file selections per slot. It returns
// false when index is already active, out of bounds, an orchestration checkout
// is active, attachments are preparing, or the required file source is unavailable.
func (s *State) SelectDraftSlot(index int) bool {
	if s == nil || s.closed || index < 0 || index >= maxDraftBoxSlots || index == s.tray.draftBox.active || s.HasActiveCheckout() {
		return false
	}
	files := s.draftFiles()
	box := &s.tray.draftBox
	if box.detachedFiles {
		return false
	}
	if index < len(box.slots) {
		target := box.slots[index].fileStash
		if target.stashID != 0 && (target.files != files || target.count() == 0) {
			return false
		}
	}
	if files != nil && files.PendingAsync() {
		return false
	}
	if !s.syncActionDraft(s.Text, files) {
		return false
	}
	if files != s.draftFiles() || files != nil && files.PendingAsync() {
		return false
	}
	if index == s.tray.draftBox.active || s.HasActiveCheckout() {
		return false
	}

	cur := s.tray.draftBox.active
	// Dropzone still publishes each transfer to its own observers. Composer
	// reports the combined change once both sides of the switch have settled.
	s.att.switchingSlot = true
	curFileStash, ok := s.stashActiveFiles(files, false)
	s.att.switchingSlot = false
	if !ok {
		return false
	}

	s.invalidateAttachmentViewer()

	need := max(cur, index) + 1
	if len(s.tray.draftBox.slots) < need {
		grown := make([]draftSlotRecord, need)
		copy(grown, s.tray.draftBox.slots)
		s.tray.draftBox.slots = grown
	}

	var curRuneLen int
	var curHasFull bool
	if s.ed.cachedMetaValid && s.ed.lastText == s.Text && s.ed.cachedMetaRefLen == len(s.ed.refs) {
		curRuneLen = s.ed.cachedRuneLen
		curHasFull = s.ed.cachedFullTokens
	} else {
		curRuneLen = utf8.RuneCountInString(s.Text)
		curHasFull = hasCanonicalFullTokens(s.ed.refs)
	}

	s.tray.draftBox.slots[cur].fileStash.discard()
	s.tray.draftBox.slots[cur] = draftSlotRecord{
		selection:          s.draftSelection(),
		text:               s.Text,
		hasText:            strings.TrimSpace(s.Text) != "",
		runeLen:            curRuneLen,
		hasFullTokenRefs:   curHasFull,
		metaValid:          true,
		refs:               s.ed.refs,
		draftAttachments:   s.att.draftAttachments,
		draftExcludedIDs:   s.att.draftExcludedIDs,
		pastedSnippets:     s.att.pastedSnippets,
		attachmentAnchors:  s.att.attachmentAnchors,
		nextImageAnchorSeq: s.att.nextImageAnchorSeq,
		nextFileAnchorSeq:  s.att.nextFileAnchorSeq,
		nextPasteAnchorSeq: s.att.nextPasteAnchorSeq,
		fileStash:          curFileStash,
		pendingTextAnchors: s.att.pendingTextAnchors,
		pendingFileAnchors: s.att.pendingFileAnchors,
	}

	next := s.tray.draftBox.slots[index]
	attachmentsChanged := curFileStash.stashID != 0 || next.fileStash.stashID != 0 ||
		!slices.Equal(s.att.draftAttachments, next.draftAttachments) ||
		!slices.Equal(s.att.pastedSnippets, next.pastedSnippets) ||
		!maps.Equal(s.att.draftExcludedIDs, next.draftExcludedIDs)
	s.tray.draftBox.slots[index] = draftSlotRecord{}

	s.tray.draftBox.active = index
	s.tray.draftBox.editorEpoch++
	nextRuneLen, nextHasFull := next.runeLen, next.hasFullTokenRefs
	if !next.metaValid {
		nextRuneLen = utf8.RuneCountInString(next.text)
		nextHasFull = hasCanonicalFullTokens(next.refs)
	}
	s.setEditorDraftKnown(next.text, next.refs, nextRuneLen, nextHasFull)
	s.restoreSelection(next.selection)
	s.ed.selectedCommand = nil
	s.comp.resetPopup()
	s.att.attachmentAnchors = next.attachmentAnchors
	s.att.nextImageAnchorSeq = next.nextImageAnchorSeq
	s.att.nextFileAnchorSeq = next.nextFileAnchorSeq
	s.att.nextPasteAnchorSeq = next.nextPasteAnchorSeq
	s.att.knownFileIDs = nil
	s.att.knownFilesSynced = false
	s.att.draftAttachments = next.draftAttachments
	s.att.draftExcludedIDs = next.draftExcludedIDs
	s.att.pastedSnippets = next.pastedSnippets
	s.att.expandedSnippetID = ""
	s.att.pendingTextAnchors = next.pendingTextAnchors
	s.att.pendingFileAnchors = next.pendingFileAnchors
	s.tray.dockScopeOpen = false

	epoch := box.editorEpoch
	s.att.switchingSlot = true
	s.restoreStashedFiles(files, next.fileStash, nil)
	s.att.switchingSlot = false
	if attachmentsChanged && !s.closed && box.editorEpoch == epoch && s.att.onAttachmentsChange != nil {
		s.att.onAttachmentsChange()
	}
	if s.closed || box.editorEpoch != epoch {
		return false
	}
	s.Refresh()
	return true
}

// StepDraftSlot cycles the active draft slot by delta modulo slots (defaulting
// to the last configured slot count or 2 when slots <= 0).
func (s *State) StepDraftSlot(delta, slots int) bool {
	if s == nil || s.closed || delta == 0 {
		return false
	}
	count := s.effectiveDraftLimit(slots)
	if count < 2 {
		return false
	}
	cur := s.tray.draftBox.active
	if cur < 0 || cur >= count {
		cur = 0
	}
	step := delta % count
	target := (cur + step + count) % count
	return s.SelectDraftSlot(target)
}

// ClearAllDraftSlots completely resets the active draft (including unchecked
// lightweight attachments and currently bound files), discards every inactive
// draft slot and any checkout-stashed main draft (while preserving queued
// orchestration blocks), and returns the active slot index to 0.
func (s *State) ClearAllDraftSlots() {
	if s == nil || s.closed || s.HasActiveCheckout() && !s.canDiscardCheckoutEdits() {
		return
	}
	defer s.Refresh()
	s.invalidateAttachmentViewer()
	checkoutStash := s.orch.checkoutFileStash
	if s.HasActiveCheckout() {
		// Preserve file-source ownership for the still-active checkout while
		// discarding any stashed main draft selection below.
		s.orch.checkoutFileStash = draftFileStash{files: checkoutStash.files}
	} else {
		s.orch.checkoutFileStash = draftFileStash{}
		s.orch.detachedSelection = nil
	}
	s.orch.checkoutFiles = nil
	slots := s.tray.draftBox.slots
	s.tray.draftBox.slots = nil

	if s.orch.orchestration.Checkout != nil {
		s.orch.orchestration.Checkout.StashedDraft = nil
	}
	s.orch.checkoutPendingFile = nil
	s.orch.checkoutPendingText = nil
	s.replaceDraft("", nil)
	s.tray.lastEscapeStopAt = time.Time{}
	s.att.draftAttachments = nil
	s.att.draftExcludedIDs = nil
	files := s.draftFiles()
	s.tray.draftBox = draftBoxState{
		fileSource:  s.tray.draftBox.fileSource,
		fileEpoch:   s.tray.draftBox.fileEpoch,
		limit:       s.tray.draftBox.limit,
		editorEpoch: s.tray.draftBox.editorEpoch + 1,
	}
	s.clearAttachmentsNoRefresh(files)

	checkoutStash.discard()
	discardSlotStashes(slots)
}

func (s *State) syncDraftBox(opts DraftBoxOptions) {
	if s == nil {
		return
	}
	slots := resolveDraftBoxSlots(opts)
	s.tray.draftBox.limit = slots
	if slots < 2 {
		s.dismissDraftPreview()
		return
	}
	if s.tray.draftBox.active >= slots && !s.HasActiveCheckout() {
		s.SelectDraftSlot(0)
	}
}

func (s *State) triggerDraftPreview(now time.Time) {
	if s == nil {
		return
	}
	s.tray.draftBox.previewUntil = now.Add(draftPreviewHoldDuration)
	s.tray.draftBox.previewVisible = true
}

func (s *State) dismissDraftPreview() {
	if s == nil {
		return
	}
	s.tray.draftBox.previewUntil = time.Time{}
}

func (d *draftBoxState) clearPreviewImmediate() {
	d.previewUntil = time.Time{}
	d.previewVisible = false
	d.pendingAnnounce = false
}

func discardSlotStashes(slots []draftSlotRecord) {
	for i := range slots {
		slots[i].fileStash.discard()
		slots[i] = draftSlotRecord{}
	}
}

func (s *State) clearDraftPreviewImmediate() {
	if s == nil {
		return
	}
	s.tray.draftBox.clearPreviewImmediate()
}

func (s *State) hasOtherNonEmptyDraftSlot(slots int) bool {
	if s == nil {
		return false
	}
	for i := range slots {
		if i == s.tray.draftBox.active {
			continue
		}
		if s.draftSlotHasContent(i) {
			return true
		}
	}
	return false
}

func handleDraftBoxKey(k ui.TextKey, now time.Time, state *State, o resolvedOptions) bool {
	if state == nil || o.disabled || o.readOnly || state.HasActiveCheckout() {
		return false
	}
	slots := resolveDraftBoxSlots(o.DraftBox)
	if slots < 2 {
		return false
	}
	pressed := shortcut.NewChord(k.Mods, k.Key)
	if pressed.IsZero() {
		return false
	}
	prev, next := resolveDraftShortcuts(o.DraftBox)
	delta := 0
	switch {
	case pressed.Equal(next):
		delta = 1
	case pressed.Equal(prev):
		delta = -1
	default:
		return false
	}

	// Preserve any same-frame edits in the native editor before snapshotting.
	if !state.syncActionDraft(liveCanonicalKeyText(k, state), state.draftFiles()) {
		commitCanonicalKeyText(k, state, o)
		return true
	}
	if !state.StepDraftSlot(delta, slots) {
		return false
	}
	// Each slot mounts its own keyed native editor so undo histories stay
	// strictly isolated; request focus restoration onto the incoming slot.
	state.ed.pendingFocusEditor = true
	state.tray.draftBox.pendingAnnounce = true
	if !o.DraftBox.HidePreview {
		state.triggerDraftPreview(now)
	}
	if o.DraftBox.OnSlotChange != nil {
		epoch := state.tray.draftBox.editorEpoch
		o.DraftBox.OnSlotChange(state.tray.draftBox.active)
		if state.closed || state.tray.draftBox.editorEpoch != epoch {
			return true
		}
	}
	// Publish the incoming draft after the host has had a chance to edit it.
	commitCanonicalKeyText(k, state, o)
	return true
}

// DraftBoxShortcutRows returns localized shortcut rows describing the active
// draft-box slot switching bindings for settings guides and popovers. It returns
// nil when configured with fewer than 2 slots.
func DraftBoxShortcutRows(opts DraftBoxOptions) []ShortcutRow {
	if resolveDraftBoxSlots(opts) < 2 {
		return nil
	}
	prev, next := resolveDraftShortcuts(opts)
	keys := prev.Format(shortcut.PlatformAuto) + " / " + next.Format(shortcut.PlatformAuto)
	return []ShortcutRow{{
		Keys:   keys,
		Action: i18n.TextFor(i18n.ResolveLocaleIn(mount.CurrentOrNil()), "composerShortcutDraftSlots", nil),
	}}
}
