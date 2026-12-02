package composer

import (
	"strings"
	"time"
	"unicode"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	defaultDraftBoxSlots             = 2
	maxDraftBoxSlots                 = 32
	maxDraftBoxBarSlots              = 4
	maxDraftBoxPreviewItems          = 4
	draftPreviewHoldDuration         = 10 * theme.DurationFast
	draftIndicatorHeight     float32 = 18
	draftIndicatorGap        float32 = 6
	draftPreviewMaxWidth     float32 = 520
)

// DraftBoxOptions configures the multi-slot draft box inside Composer.
// The zero value enables a two-slot cyclic draft box switched with Alt+Up and
// Alt+Down, displaying a top-right status indicator when another slot holds
// content or a non-primary slot is active, and a brief read-only preview bar on
// each slot switch.
type DraftBoxOptions struct {
	// Disabled turns off multi-slot switching and reverts Composer to single-draft
	// behavior, ignoring slot-switch shortcuts and hiding the indicator and preview.
	Disabled bool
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
	Index           int
	Active          bool
	HasContent      bool
	Preview         string
	ReferenceCount  int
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

type draftBoxState struct {
	active          int
	limit           int
	editorEpoch     uint64
	slots           []composercore.DraftSnapshot
	fileStashes     []draftFileStash
	pendingTexts    [][]pendingTextAnchor
	pendingFiles    [][]pendingFileAnchor
	previewUntil    time.Time
	previewVisible  bool
	pendingAnnounce bool
}

func resolveDraftBoxSlots(opts DraftBoxOptions) int {
	if opts.Disabled {
		return 1
	}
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
	if s != nil && s.draftBox.limit > 0 {
		return min(s.draftBox.limit, maxDraftBoxSlots)
	}
	return defaultDraftBoxSlots
}

// DraftSlotIndex returns the zero-based index of the active draft box slot.
func (s *State) DraftSlotIndex() int {
	if s == nil || s.draftBox.active < 0 {
		return 0
	}
	return s.draftBox.active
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
		if i == s.draftBox.active || (collapsedSingle && i == 0) {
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
	attCount := fileCount + len(s.pastedSnippets) + len(s.draftAttachments)
	hasContent := strings.TrimSpace(s.Text) != "" || len(s.refs) > 0 || attCount > 0
	return DraftSlotSummary{
		Index:           index,
		Active:          true,
		HasContent:      hasContent,
		Preview:         draftFirstLinePreview(s.Text),
		ReferenceCount:  len(s.refs),
		AttachmentCount: attCount,
	}
}

func (s *State) inactiveDraftSlotSummary(index int) DraftSlotSummary {
	var snap composercore.DraftSnapshot
	if index < len(s.draftBox.slots) {
		snap = s.draftBox.slots[index]
	}
	stashedFiles := 0
	if index < len(s.draftBox.fileStashes) {
		stashedFiles = s.draftBox.fileStashes[index].count()
	}
	attCount := len(snap.Attachments) + stashedFiles
	hasContent := snap.HasContent() || stashedFiles > 0
	return DraftSlotSummary{
		Index:           index,
		Active:          false,
		HasContent:      hasContent,
		Preview:         draftFirstLinePreview(snap.Text),
		ReferenceCount:  len(snap.References),
		AttachmentCount: attCount,
	}
}

func (s *State) draftSlotHasContent(index int) bool {
	if s == nil || index < 0 {
		return false
	}
	if index == s.draftBox.active {
		if strings.TrimSpace(s.Text) != "" || len(s.refs) > 0 || len(s.pastedSnippets) > 0 || len(s.draftAttachments) > 0 {
			return true
		}
		if files := s.draftFiles(); files != nil && files.Len() > 0 {
			return true
		}
		return false
	}
	if index < len(s.draftBox.slots) && s.draftBox.slots[index].HasContent() {
		return true
	}
	if index < len(s.draftBox.fileStashes) && s.draftBox.fileStashes[index].count() > 0 {
		return true
	}
	return false
}

// draftFirstLinePreview folds whitespace on the first non-empty line.
func draftFirstLinePreview(text string) string {
	const limit = 48
	for line := range strings.SplitSeq(text, "\n") {
		var preview [limit]rune
		n := 0
		pendingSpace := false
		for _, r := range line {
			if r == '\r' {
				continue
			}
			if unicode.IsSpace(r) {
				pendingSpace = n > 0
				continue
			}
			if n == limit || (pendingSpace && n == limit-1) {
				preview[limit-1] = '…'
				return string(preview[:])
			}
			if pendingSpace {
				preview[n] = ' '
				n++
				pendingSpace = false
			}
			preview[n] = r
			n++
		}
		if n > 0 {
			return string(preview[:n])
		}
	}
	return ""
}

// SelectDraftSlot switches the active editor draft to zero-based slot index,
// isolating text, structured references, pasted snippets, draft attachments,
// pending anchors, and live attachment file selections per slot. It returns
// false when index is already active, out of bounds, an orchestration checkout
// is active, or attachments are preparing.
func (s *State) SelectDraftSlot(index int) bool {
	if s == nil || index < 0 || index >= maxDraftBoxSlots || index == s.draftBox.active || s.HasActiveCheckout() {
		return false
	}
	if files := s.draftFiles(); files != nil && files.PendingAsync() {
		return false
	}
	need := max(s.draftBox.active, index) + 1
	if len(s.draftBox.slots) < need {
		grown := make([]composercore.DraftSnapshot, need)
		copy(grown, s.draftBox.slots)
		s.draftBox.slots = grown
	}
	if len(s.draftBox.fileStashes) < need {
		grown := make([]draftFileStash, need)
		copy(grown, s.draftBox.fileStashes)
		s.draftBox.fileStashes = grown
	}
	if len(s.draftBox.pendingTexts) < need {
		grown := make([][]pendingTextAnchor, need)
		copy(grown, s.draftBox.pendingTexts)
		s.draftBox.pendingTexts = grown
	}
	if len(s.draftBox.pendingFiles) < need {
		grown := make([][]pendingFileAnchor, need)
		copy(grown, s.draftBox.pendingFiles)
		s.draftBox.pendingFiles = grown
	}

	cur := s.draftBox.active
	snap, fileStash, ok := s.captureDraftSnapshot(true)
	if !ok {
		return false
	}
	s.draftBox.slots[cur] = snap
	s.draftBox.fileStashes[cur].discard()
	s.draftBox.fileStashes[cur] = fileStash
	s.draftBox.pendingTexts[cur] = s.pendingTextAnchors
	s.draftBox.pendingFiles[cur] = s.pendingFileAnchors
	s.pendingTextAnchors = nil
	s.pendingFileAnchors = nil

	next := s.draftBox.slots[index]
	nextFileStash := s.draftBox.fileStashes[index]
	nextPendingTexts := s.draftBox.pendingTexts[index]
	nextPendingFiles := s.draftBox.pendingFiles[index]
	s.draftBox.slots[index] = composercore.DraftSnapshot{}
	s.draftBox.fileStashes[index] = draftFileStash{}
	s.draftBox.pendingTexts[index] = nil
	s.draftBox.pendingFiles[index] = nil

	s.draftBox.active = index
	s.draftBox.editorEpoch++
	s.applyDraftSnapshotWithStash(next, nextFileStash)
	s.pendingTextAnchors = nextPendingTexts
	s.pendingFileAnchors = nextPendingFiles
	return true
}

// StepDraftSlot cycles the active draft slot by delta modulo slots (defaulting
// to the last configured slot count or 2 when slots <= 0).
func (s *State) StepDraftSlot(delta, slots int) bool {
	if s == nil || delta == 0 {
		return false
	}
	count := s.effectiveDraftLimit(slots)
	if count < 2 {
		return false
	}
	cur := s.draftBox.active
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
	if s == nil {
		return
	}
	s.discardAllFileStashes()
	if s.orchestration.Checkout != nil {
		s.orchestration.Checkout.StashedDraft = nil
	}
	s.checkoutPendingFile = nil
	s.checkoutPendingText = nil
	s.pendingFileAnchors = nil
	s.pendingTextAnchors = nil
	s.attachmentAnchors = nil
	s.replaceDraft("", nil)
	s.lastEscapeStopAt = time.Time{}
	s.draftAttachments = nil
	s.draftExcludedIDs = nil
	s.dockScopeOpen = false
	s.pastedSnippets = nil
	s.expandedSnippetID = ""
	if files := s.draftFiles(); files != nil {
		files.Clear()
	}
	s.ClearAttachments(nil)
	s.draftBox = draftBoxState{
		limit:       s.draftBox.limit,
		editorEpoch: s.draftBox.editorEpoch + 1,
	}
}

func (s *State) syncDraftBox(opts DraftBoxOptions) {
	if s == nil {
		return
	}
	slots := resolveDraftBoxSlots(opts)
	s.draftBox.limit = slots
	if opts.Disabled || slots < 2 {
		s.dismissDraftPreview()
		return
	}
	if s.draftBox.active >= slots && !s.HasActiveCheckout() {
		s.SelectDraftSlot(0)
	}
}

func (s *State) triggerDraftPreview(now time.Time) {
	if s == nil {
		return
	}
	s.draftBox.previewUntil = now.Add(draftPreviewHoldDuration)
	s.draftBox.previewVisible = true
}

func (s *State) dismissDraftPreview() {
	if s == nil {
		return
	}
	s.draftBox.previewUntil = time.Time{}
}

func (s *State) clearDraftPreviewImmediate() {
	if s == nil {
		return
	}
	s.draftBox.previewUntil = time.Time{}
	s.draftBox.previewVisible = false
	s.draftBox.pendingAnnounce = false
}

func (s *State) hasOtherNonEmptyDraftSlot(slots int) bool {
	if s == nil {
		return false
	}
	for i := range slots {
		if i == s.draftBox.active {
			continue
		}
		if s.draftSlotHasContent(i) {
			return true
		}
	}
	return false
}

func handleDraftBoxKey(k ui.TextKey, now time.Time, state *State, o Options) bool {
	if state == nil || o.Disabled || o.ReadOnly || o.DraftBox.Disabled || state.HasActiveCheckout() {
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
	state.pendingFocusEditor = true
	state.draftBox.pendingAnnounce = true
	if !o.DraftBox.HidePreview {
		state.triggerDraftPreview(now)
	}
	if o.DraftBox.OnSlotChange != nil {
		o.DraftBox.OnSlotChange(state.draftBox.active)
	}
	// Publish the incoming draft after the host has had a chance to edit it.
	commitCanonicalKeyText(k, state, o)
	return true
}

// DraftBoxShortcutRows returns localized shortcut rows describing the active
// draft-box slot switching bindings for settings guides and popovers. It returns
// nil when the draft box is disabled or configured with fewer than 2 slots.
func DraftBoxShortcutRows(c *ui.Context, opts DraftBoxOptions) []ShortcutRow {
	if opts.Disabled || resolveDraftBoxSlots(opts) < 2 {
		return nil
	}
	prev, next := resolveDraftShortcuts(opts)
	keys := prev.Format(shortcut.PlatformAuto) + " / " + next.Format(shortcut.PlatformAuto)
	return []ShortcutRow{{
		Keys:   keys,
		Action: i18n.Text(c, "composerShortcutDraftSlots", nil),
	}}
}
