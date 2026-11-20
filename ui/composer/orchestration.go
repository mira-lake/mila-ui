package composer

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	orchRailHeightGhost    float32 = 28
	orchRailHeightCard     float32 = 34
	orchPillHeight         float32 = 24
	orchMicroBtnSize       float32 = 18
	orchDragThreshold      float32 = 5
	orchHoverPreviewWidth  float32 = 340
	orchPopoverWidth       float32 = 320
	orchShortLabelMaxRunes         = 9
	compactDockChipHeight  float32 = 24

	orchPreviewGraceDuration = 135 * time.Millisecond
	orchHintGraceDuration    = 85 * time.Millisecond
)

var (
	orchSnappyEase = ui.CubicBezier(.22, 1, .36, 1)
)

type orchPreviewState struct {
	shownID       string
	lastBlock     composercore.TurnBlock
	lastTurnIdx   int
	lastHint      orchActionHint
	hintLeaving   bool
	hintLeaveAt   time.Time
	lastTargetX   float32
	hasTargetX    bool
	lastRailTop   float32
	lastRailBot   float32
	hasRailY      bool
	open          bool
	leaveAt       time.Time
	leaving       bool
	prevContentID string
}

// OrchestrationPlacement selects where the horizontal visual block
// orchestration rail is anchored relative to TopTray (WorkingBar) and the
// composer card. The zero value is OrchestrationAboveTopTray.
type OrchestrationPlacement uint8

const (
	// OrchestrationAboveTopTray places the rail as a quiet ghost horizontal
	// bar above TopTray (WorkingBar). The composer card height and WorkingBar
	// position stay completely constant.
	OrchestrationAboveTopTray OrchestrationPlacement = iota
	// OrchestrationInsideCardTop embeds the single-row orchestration rail
	// inside the top edge of the composer card.
	OrchestrationInsideCardTop
)

// TurnBlockKind distinguishes an ordinary queued user turn from a hard barrier
// gate (such as /compact) inside the orchestration rail.
type TurnBlockKind uint8

const (
	// TurnBlockMessage holds one or more queued user messages dispatched in a
	// single turn.
	TurnBlockMessage TurnBlockKind = iota
	// TurnBlockBarrier is a hard barrier (such as /compact) that separates
	// adjacent turns and rejects merges across it.
	TurnBlockBarrier
)

// QueuedAttachment describes lightweight metadata for an attachment carried by
// a draft or queued turn block. Raw bytes remain host-owned keyed by ID.
type QueuedAttachment struct {
	ID       string
	Kind     string // "image", "file", "paste", or "ref"
	Name     string
	Subtitle string
}

// QueuedMessage describes one message stored inside a queued TurnBlock.
type QueuedMessage struct {
	ID          string
	Text        string
	References  []Reference
	Attachments []QueuedAttachment
}

// TurnBlock represents one dispatchable turn or hard barrier in the
// orchestration queue.
type TurnBlock struct {
	ID       string
	Kind     TurnBlockKind
	Label    string
	Messages []QueuedMessage
}

// OrchestrationOptions configures the visual block orchestration rail,
// in-place checkout with automatic draft stashing, and Ctrl+Enter immediate
// steer submission.
type OrchestrationOptions struct {
	Enabled   bool
	Placement OrchestrationPlacement

	// OnSteer is called when the user triggers immediate send / compaction
	// directly from a queued block's inline action button.
	OnSteer func(TurnBlock)
	// OnChange is called after user-driven queue mutations (reorder, merge,
	// split, remove, checkout commit/cancel, or clear).
	OnChange func()
	// OnReject is called when the user attempts a disallowed drop merge (for
	// example across a /compact hard barrier) with a machine-readable reason.
	OnReject func(reason string)
}

type orchSlotRect struct {
	id   string
	x, w float32
}

type orchDragState struct {
	pressID      string
	fromIndex    int
	rawDX        float32
	grabOffsetX  float32
	visualX      float32
	lifted       bool
	canceled     bool
	slots        []orchSlotRect
	mergeTarget  string
	mergeAllowed bool
	insertIndex  int
}

func (d *orchDragState) resetActive() {
	d.pressID = ""
	d.fromIndex = -1
	d.rawDX = 0
	d.grabOffsetX = 0
	d.visualX = 0
	d.lifted = false
	d.canceled = false
	d.slots = nil
	d.mergeTarget = ""
	d.mergeAllowed = false
	d.insertIndex = -1
}

func (d *orchDragState) resetAll() {
	*d = orchDragState{fromIndex: -1, insertIndex: -1}
}

func toCoreAttachments(atts []QueuedAttachment) []composercore.QueuedAttachment {
	if len(atts) == 0 {
		return nil
	}
	out := make([]composercore.QueuedAttachment, len(atts))
	for i, a := range atts {
		out[i] = composercore.QueuedAttachment{
			ID:       a.ID,
			Kind:     a.Kind,
			Name:     a.Name,
			Subtitle: a.Subtitle,
		}
	}
	return out
}

func fromCoreAttachments(atts []composercore.QueuedAttachment) []QueuedAttachment {
	if len(atts) == 0 {
		return nil
	}
	out := make([]QueuedAttachment, len(atts))
	for i, a := range atts {
		out[i] = QueuedAttachment{
			ID:       a.ID,
			Kind:     a.Kind,
			Name:     a.Name,
			Subtitle: a.Subtitle,
		}
	}
	return out
}

func fromCoreTurnBlock(b composercore.TurnBlock) TurnBlock {
	kind := TurnBlockMessage
	if b.Kind == composercore.TurnBlockBarrier {
		kind = TurnBlockBarrier
	}
	msgs := make([]QueuedMessage, len(b.Messages))
	for i, m := range b.Messages {
		msgs[i] = QueuedMessage{
			ID:          m.ID,
			Text:        m.Text,
			References:  toPublicReferences(m.References),
			Attachments: fromCoreAttachments(m.Attachments),
		}
	}
	return TurnBlock{
		ID:       b.ID,
		Kind:     kind,
		Label:    b.Label,
		Messages: msgs,
	}
}

// EnqueueBlock appends a single-message turn block to the orchestration queue
// and returns a copy of the created block.
func (s *State) EnqueueBlock(text string, refs []Reference, atts []QueuedAttachment) TurnBlock {
	if s == nil {
		return TurnBlock{}
	}
	tracked := restoreTrackedReferences(text, refs)
	created := s.orchestration.EnqueueMessage(composercore.QueuedMessage{
		Text:        text,
		References:  tracked,
		Attachments: toCoreAttachments(atts),
	})
	return fromCoreTurnBlock(created)
}

// EnqueueBarrier appends a hard barrier block (defaulting blank labels to
// "/compact") to the orchestration queue and returns it.
func (s *State) EnqueueBarrier(label string) TurnBlock {
	if s == nil {
		return TurnBlock{}
	}
	return fromCoreTurnBlock(s.orchestration.EnqueueBarrier(label))
}

// OrchestrationBlocks returns an independent snapshot of every block currently
// in the orchestration rail.
func (s *State) OrchestrationBlocks() []TurnBlock {
	if s == nil || s.orchestration.Len() == 0 {
		return nil
	}
	out := make([]TurnBlock, len(s.orchestration.Blocks))
	for i, b := range s.orchestration.Blocks {
		out[i] = fromCoreTurnBlock(composercore.CloneTurnBlock(b))
	}
	return out
}

// OrchestrationTurnCount returns the number of message turns in the queue.
func (s *State) OrchestrationTurnCount() int {
	if s == nil {
		return 0
	}
	return s.orchestration.TurnCount()
}

// OrchestrationMessageCount returns the total number of individual messages
// across all queued message turns.
func (s *State) OrchestrationMessageCount() int {
	if s == nil {
		return 0
	}
	return s.orchestration.MessageCount()
}

// HasActiveCheckout reports whether a queued turn block is currently checked
// out into the main composer editor for in-place modification.
func (s *State) HasActiveCheckout() bool {
	return s != nil && s.orchestration.Checkout != nil
}

// CheckedOutBlockID returns the ID of the block currently being edited in the
// main composer, or "" when no checkout is active.
func (s *State) CheckedOutBlockID() string {
	if s == nil || s.orchestration.Checkout == nil {
		return ""
	}
	return s.orchestration.Checkout.BlockID
}

// HasStashedDraft reports whether an active checkout automatically stashed an
// unsent main composer draft that will be restored on commit or cancel.
func (s *State) HasStashedDraft() bool {
	return s != nil && s.orchestration.Checkout != nil && s.orchestration.Checkout.StashedDraft != nil
}

// MergeBlocks merges srcID into dstID when both are message turns on the same
// side of any barrier and neither is currently checked out.
func (s *State) MergeBlocks(srcID, dstID string) bool {
	if s == nil {
		return false
	}
	ok := s.orchestration.Merge(srcID, dstID)
	if ok {
		delete(s.orchSelectedIDs, srcID)
	}
	return ok
}

// MergeBlockRange merges two or more selected same-side message turns into the
// earliest selected block in queue order.
func (s *State) MergeBlockRange(ids []string) bool {
	if s == nil {
		return false
	}
	ok := s.orchestration.MergeRange(ids)
	if ok {
		s.orchSelectedIDs = nil
	}
	return ok
}

// SplitBlock unmerges a multi-message turn block into consecutive single-message
// turn blocks in place.
func (s *State) SplitBlock(blockID string) bool {
	if s == nil {
		return false
	}
	_, ok := s.orchestration.Split(blockID)
	return ok
}

// ReorderBlock moves blockID to insertIdx in the pre-move queue.
func (s *State) ReorderBlock(blockID string, insertIdx int) bool {
	if s == nil {
		return false
	}
	return s.orchestration.Reorder(blockID, insertIdx)
}

// RemoveBlock removes blockID from the orchestration queue. If blockID was
// checked out, any stashed main draft is automatically restored first so unsent
// work is never lost.
func (s *State) RemoveBlock(blockID string) (TurnBlock, bool) {
	if s == nil {
		return TurnBlock{}, false
	}
	var stashed *composercore.DraftSnapshot
	if s.orchestration.IsCheckedOut(blockID) && s.orchestration.Checkout != nil {
		stashed = s.orchestration.Checkout.StashedDraft
	}
	removed, ok := s.orchestration.Remove(blockID)
	if !ok {
		return TurnBlock{}, false
	}
	delete(s.orchSelectedIDs, blockID)
	if stashed != nil {
		s.applyDraftSnapshot(*stashed)
	}
	return fromCoreTurnBlock(removed), true
}

// SteerBlock pops blockID for immediate host execution. Checked-out blocks
// cannot be steered while actively edited.
func (s *State) SteerBlock(blockID string) (TurnBlock, bool) {
	if s == nil {
		return TurnBlock{}, false
	}
	popped, ok := s.orchestration.SteerNow(blockID)
	if !ok {
		return TurnBlock{}, false
	}
	delete(s.orchSelectedIDs, blockID)
	return fromCoreTurnBlock(popped), true
}

// CheckoutBlock withdraws blockID into the main composer editor while pinning
// its original queue slot. If the editor already holds unsent text, references,
// or attachments, they are automatically stashed and restored when CommitCheckout
// or CancelCheckout finishes.
func (s *State) CheckoutBlock(blockID string) bool {
	if s == nil {
		return false
	}
	current := s.captureDraftSnapshot()
	block, ok := s.orchestration.BeginCheckout(blockID, current)
	if !ok {
		return false
	}
	s.applyDraftSnapshot(composercore.BlockToDraft(block))
	s.pendingFocusEditor = true
	return true
}

// CommitCheckout writes the current composer draft back into the checked-out
// block's exact original queue slot and restores any automatically stashed main
// draft into the editor.
func (s *State) CommitCheckout() bool {
	if s == nil || s.orchestration.Checkout == nil {
		return false
	}
	edited := s.captureDraftSnapshot()
	restored, ok := s.orchestration.CommitCheckout(edited)
	if !ok {
		return false
	}
	if restored != nil {
		s.applyDraftSnapshot(*restored)
	} else {
		s.ClearDraft()
	}
	s.pendingFocusEditor = true
	return true
}

// CancelCheckout discards edits to the checked-out block, restores the original
// block verbatim in its queue slot, and restores any automatically stashed main
// draft into the editor.
func (s *State) CancelCheckout() bool {
	if s == nil || s.orchestration.Checkout == nil {
		return false
	}
	restored, ok := s.orchestration.CancelCheckout()
	if !ok {
		return false
	}
	if restored != nil {
		s.applyDraftSnapshot(*restored)
	} else {
		s.ClearDraft()
	}
	s.pendingFocusEditor = true
	return true
}

// NextDispatchableBlock returns a copy of the head block when ready to dispatch.
// When the head block is currently checked out, dispatch pauses and returns false.
func (s *State) NextDispatchableBlock() (TurnBlock, bool) {
	if s == nil {
		return TurnBlock{}, false
	}
	b, ok := s.orchestration.NextDispatchable()
	if !ok {
		return TurnBlock{}, false
	}
	return fromCoreTurnBlock(b), true
}

// PopNextBlock pops and returns the head block when ready to dispatch. A
// checked-out head block pauses dispatch and returns false.
func (s *State) PopNextBlock() (TurnBlock, bool) {
	if s == nil {
		return TurnBlock{}, false
	}
	b, ok := s.orchestration.PopNext()
	if !ok {
		return TurnBlock{}, false
	}
	delete(s.orchSelectedIDs, b.ID)
	return fromCoreTurnBlock(b), true
}

// ClearOrchestration removes all queued blocks and ends any active checkout,
// restoring any automatically stashed main draft into the editor.
func (s *State) ClearOrchestration() {
	if s == nil {
		return
	}
	stashed := s.orchestration.Clear()
	s.orchMoreOpen = false
	s.orchSelectedIDs = nil
	s.orchHoveredID = ""
	s.orchPreview = orchPreviewState{}
	s.orchDrag.resetAll()
	if stashed != nil {
		s.applyDraftSnapshot(*stashed)
	}
}

// DraftAttachments returns a copy of the lightweight draft attachments managed
// in the compact toolbar dock.
func (s *State) DraftAttachments() []QueuedAttachment {
	if s == nil || len(s.draftAttachments) == 0 {
		return nil
	}
	return slices.Clone(s.draftAttachments)
}

// AddDraftAttachment appends a lightweight attachment card to the composer's
// draft dock, generating a unique ID if att.ID is empty.
func (s *State) AddDraftAttachment(att QueuedAttachment) QueuedAttachment {
	if s == nil {
		return QueuedAttachment{}
	}
	if att.ID == "" {
		s.nextDraftAttachSeq++
		att.ID = fmt.Sprintf("da-%d", s.nextDraftAttachSeq)
	}
	if att.Kind == "" {
		att.Kind = "file"
	}
	s.draftAttachments = append(s.draftAttachments, att)
	return att
}

// RemoveDraftAttachment removes the draft attachment matching id and reports
// whether one was removed.
func (s *State) RemoveDraftAttachment(id string) bool {
	if s == nil || id == "" {
		return false
	}
	before := len(s.draftAttachments)
	s.draftAttachments = slices.DeleteFunc(s.draftAttachments, func(a QueuedAttachment) bool {
		return a.ID == id
	})
	delete(s.draftExcludedIDs, id)
	return len(s.draftAttachments) != before
}

// IsDraftAttachmentIncluded reports whether draft attachment id is currently
// selected for inclusion in the next submission.
func (s *State) IsDraftAttachmentIncluded(id string) bool {
	if s == nil || id == "" {
		return false
	}
	return !s.draftExcludedIDs[id]
}

// ToggleDraftAttachmentIncluded toggles whether draft attachment id is included
// in the next submission and returns the resulting inclusion state.
func (s *State) ToggleDraftAttachmentIncluded(id string) bool {
	if s == nil || id == "" {
		return false
	}
	if s.draftExcludedIDs == nil {
		s.draftExcludedIDs = make(map[string]bool)
	}
	if s.draftExcludedIDs[id] {
		delete(s.draftExcludedIDs, id)
		return true
	}
	s.draftExcludedIDs[id] = true
	return false
}

// IncludedDraftAttachments returns a copy of draft attachments currently marked
// for inclusion in the next submission.
func (s *State) IncludedDraftAttachments() []QueuedAttachment {
	if s == nil || len(s.draftAttachments) == 0 {
		return nil
	}
	var out []QueuedAttachment
	for _, a := range s.draftAttachments {
		if !s.draftExcludedIDs[a.ID] {
			out = append(out, a)
		}
	}
	return out
}

// ConsumeIncludedDraftAttachments removes all included draft attachments (for
// example after enqueueing or sending them) while keeping unchecked attachments
// intact in the draft dock.
func (s *State) ConsumeIncludedDraftAttachments() []QueuedAttachment {
	if s == nil || len(s.draftAttachments) == 0 {
		return nil
	}
	var consumed, remaining []QueuedAttachment
	for _, a := range s.draftAttachments {
		if !s.draftExcludedIDs[a.ID] {
			consumed = append(consumed, a)
		} else {
			remaining = append(remaining, a)
		}
	}
	s.draftAttachments = remaining
	return consumed
}

// ClearDraftAttachments removes all lightweight draft attachments from the
// compact toolbar dock, including ones currently unchecked in the scope picker.
func (s *State) ClearDraftAttachments() {
	if s == nil {
		return
	}
	s.draftAttachments = nil
	s.draftExcludedIDs = nil
	s.dockScopeOpen = false
}

func (s *State) captureDraftSnapshot() composercore.DraftSnapshot {
	s.reconcileRefsWithCaret(-1)
	return composercore.DraftSnapshot{
		Text:        s.Text,
		References:  composercore.CloneTrackedRefs(s.refs),
		Attachments: toCoreAttachments(s.IncludedDraftAttachments()),
	}
}

func (s *State) applyDraftSnapshot(snap composercore.DraftSnapshot) {
	s.Text = snap.Text
	s.lastText = snap.Text
	s.refs = composercore.ValidateRefs(snap.Text, composercore.CloneTrackedRefs(snap.References))
	s.selectedCommand = nil
	s.draftAttachments = fromCoreAttachments(snap.Attachments)
	s.draftExcludedIDs = nil
	s.dockScopeOpen = false
	s.resetCompletionPopup()
	s.ResetHistoryNavigation()
	s.setPendingCaret(utf8.RuneCountInString(snap.Text))
}

func (s *State) checkoutTurnPosition() int {
	if s == nil || s.orchestration.Checkout == nil {
		return 0
	}
	pos := 0
	for _, b := range s.orchestration.Blocks {
		if b.Kind == composercore.TurnBlockMessage {
			pos++
			if b.ID == s.orchestration.Checkout.BlockID {
				return pos
			}
		}
	}
	return 0
}

// renderOrchestrationRail renders the single-row horizontal visual block rail
// either above TopTray (above-tray placement ghost rail, default) or inside the top edge
// of the composer card (in-card placement).
func renderOrchestrationRail(
	c *ui.Context,
	state *State,
	o Options,
	palette composerPalette,
	inCard bool,
	reduced bool,
) {
	if !o.Orchestration.Enabled || state == nil || state.orchestration.Len() == 0 {
		if state != nil {
			state.orchMoreOpen = false
			state.orchHoveredID = ""
			state.orchPreview = orchPreviewState{}
			state.orchDrag.resetActive()
		}
		return
	}

	t := c.Theme()
	blocks := state.orchestration.Blocks
	d := &state.orchDrag

	c.Key("orchestration-rail")
	railH := orchRailHeightGhost
	if inCard {
		railH = orchRailHeightCard
	}

	rail := ui.Row(c).FillWidth().MinWidth(0).Height(railH).AlignItems(ui.Center).Gap(6)
	if inCard {
		rail.Padding(0, 8, 0, 10).Radius(composerCardRadius-4).
			Background(t.SurfaceHover.Alpha(.38)).
			Border(1, t.Border.Alpha(.48))
	} else {
		rail.Padding(0, 4, 0, 8).Margin(0, 0, 4, 0).Radius(8)
	}

	awake := inCard || rail.Hovered() || rail.FocusWithin() || d.lifted || state.orchMoreOpen || state.HasActiveCheckout()
	if !inCard {
		targetAwake := float32(0)
		if awake {
			targetAwake = 1
		}
		awakeT := targetAwake
		if !reduced {
			awakeT = rail.AnimateTo("orch-awake-t", targetAwake, ui.Animation{Duration: 145 * time.Millisecond, Ease: ui.EaseOut})
		} else {
			rail.Jump("orch-awake-t", targetAwake)
		}
		ghostOpacity := float32(.78)
		if t.Dark {
			ghostOpacity = .76
		}
		railOpacity := ghostOpacity + (1-ghostOpacity)*awakeT
		if railOpacity < 0.999 {
			rail.Opacity(railOpacity)
		}
		if awakeT > 0.01 {
			bg := t.Surface.Alpha(.86 * awakeT)
			if t.Dark {
				bg = t.Surface.Mix(t.SurfaceHover, .28).Alpha(.90 * awakeT)
			}
			rail.Background(bg).Border(1, t.Border.Alpha(.62*awakeT))
		}
	}

	var trackEl ui.Element
	pillEls := make([]ui.Element, len(blocks))
	hoveredIdx := -1
	var hoveredHint orchActionHint

	rail.Children(func() {
		// Leading label + calm neutral turns/messages summary pill
		c.Key("orch-label")
		ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(5).Padding(0, 6, 0, 0).Children(func() {
			ui.Text(c, i18n.Text(c, "composerOrchLabel", nil)).
				FontSize(11).FontWeight(600).TextColor(t.TextMuted).SingleLine().Shrink(0)

			summary := i18n.Text(c, "composerOrchSummary", map[string]any{
				"turns":    state.orchestration.TurnCount(),
				"messages": state.orchestration.MessageCount(),
			})
			ui.Row(c).Height(16).Padding(0, 5).Radius(8).AlignItems(ui.Center).
				Background(t.TextMuted.Alpha(.10)).Shrink(0).Children(func() {
				ui.Text(c, summary).FontSize(10).FontWeight(500).TextColor(t.TextMuted).SingleLine().Shrink(0)
			})
		})

		// Subtle vertical divider
		ui.Box(c).Size(1, 14).Background(t.Border.Alpha(.68)).Shrink(0).AccessHidden(true)

		// Horizontally scrollable single-row block track (strictly constant height!)
		c.Key("orch-scroll")
		scrollView := ui.ScrollHorizontal(c).Grow(1).MinWidth(0).Height(railH).Scrollbars(false)
		scrollView.Children(func() {
			c.Key("orch-track")
			track := ui.Row(c).Height(railH).AlignItems(ui.Center).Gap(4).Padding(0, 4)
			trackEl = track

			turnIdx := 0
			track.Children(func() {
				for i, blk := range blocks {
					if i > 0 {
						c.Key(fmt.Sprintf("orch-sep-%d", i))
						ui.Icon(c, icons.ChevronRight()).Size(10, 10).
							TextColor(t.TextMuted.Alpha(.38)).Shrink(0).AccessHidden(true)
					}

					isBarrier := blk.Kind == composercore.TurnBlockBarrier
					if !isBarrier {
						turnIdx++
					}
					curTurnIdx := turnIdx

					c.Key("orch-blk-" + blk.ID)
					pill, actionHint := renderOrchBlockPill(c, state, o, blk, curTurnIdx, palette, d, reduced)
					pillEls[i] = pill
					if !d.lifted && (pill.Hovered() || pill.FocusWithin()) {
						hoveredIdx = i
						hoveredHint = actionHint
					}
				}
			})

			// Draw vertical accent insertion indicator during drag reorder
			if d.lifted && d.mergeTarget == "" && d.insertIndex >= 0 && len(d.slots) == len(blocks) {
				insertIdx := d.insertIndex
				slots := slices.Clone(d.slots)
				accent := t.Accent
				track.DrawOver(func(p *ui.Painter, r ui.Rect) {
					var lineX float32
					if insertIdx <= 0 {
						lineX = r.X + slots[0].x - 3
					} else if insertIdx >= len(slots) {
						last := slots[len(slots)-1]
						lineX = r.X + last.x + last.w + 2
					} else {
						prev := slots[insertIdx-1]
						next := slots[insertIdx]
						lineX = r.X + (prev.x+prev.w+next.x)/2
					}
					p.Fill(ui.Rect{X: lineX - 1, Y: r.Y + 3, W: 2, H: r.H - 6}, accent, 1)
				})
			}
		})

		// Trailing ··· batch range-merge / overview popover button
		renderOrchMoreButton(c, state, o, palette)
	})

	// Update shared morphing hover preview lens (grace-bridged across gaps, smooth horizontal glide)
	if !d.lifted && !state.orchMoreOpen && hoveredIdx >= 0 && hoveredIdx < len(blocks) {
		state.orchHoveredID = blocks[hoveredIdx].ID
	} else {
		state.orchHoveredID = ""
	}
	stepOrchHoverPreview(c, state, rail, pillEls, blocks, hoveredIdx, hoveredHint, o, reduced)

	// Step native horizontal drag-reorder & block-on-block drag-merge
	stepOrchDrag(c, state, o, trackEl, pillEls, blocks, reduced)
}

type orchActionHint struct {
	icon  *ui.SVG
	label string
	tint  ui.Color
}

func renderOrchBlockPill(
	c *ui.Context,
	state *State,
	o Options,
	blk composercore.TurnBlock,
	turnIdx int,
	palette composerPalette,
	d *orchDragState,
	reduced bool,
) (ui.Element, orchActionHint) {
	t := c.Theme()
	isBarrier := blk.Kind == composercore.TurnBlockBarrier
	isMerged := !isBarrier && len(blk.Messages) > 1
	isCheckedOut := state.orchestration.IsCheckedOut(blk.ID)
	attCount := blockAttachmentCount(blk)
	var activeHint orchActionHint

	pill := ui.Row(c).Height(orchPillHeight).Padding(0, 6).Gap(4).Radius(7).
		AlignItems(ui.Center).Shrink(0)
	if !o.Disabled && !o.ReadOnly && !isCheckedOut {
		pill.Cursor(ui.CursorPointer)
	}
	hovered := !d.lifted && (pill.Hovered() || pill.FocusWithin())

	// Restrained neutral foundation palette: prefixes (+2, ⚡ /compact) carry
	// structural meaning without noisy permanent blue/yellow background washes.
	baseBg := palette.surface
	baseBorder := t.Border.Mix(t.Text, .07)
	textCol := t.Text

	if isCheckedOut {
		baseBg = t.Accent.Alpha(.10)
		baseBorder = t.Accent.Alpha(.54)
		textCol = t.Accent
		if t.Dark {
			baseBg = t.Accent.Alpha(.14)
			textCol = t.Accent.Mix(t.Text, .28)
		}
	}

	hoverTarget := float32(0)
	if hovered {
		hoverTarget = 1
	}
	hoverT := hoverTarget
	if !reduced {
		hoverT = pill.AnimateTo("orch-hover-t", hoverTarget, ui.Animation{Duration: 120 * time.Millisecond, Ease: ui.EaseOut})
	} else {
		pill.Jump("orch-hover-t", hoverTarget)
	}

	hoverBg := t.SurfaceHover
	hoverBorder := t.Border.Mix(t.Text, .22)
	if isCheckedOut {
		hoverBg = t.Accent.Alpha(.16)
		hoverBorder = t.Accent.Alpha(.72)
	}
	bg := baseBg.Mix(hoverBg, hoverT)
	borderCol := baseBorder.Mix(hoverBorder, hoverT)

	// Visual drag states (transient semantic feedback only while dragging)
	isDraggingSelf := d.lifted && d.pressID == blk.ID
	if isDraggingSelf {
		pill.ZIndex(10).Opacity(.90).Shadow(0, 4, 12, 0, ui.RGBA(0, 0, 0, .24))
		borderCol = t.Accent
	} else if d.lifted && d.mergeTarget == blk.ID {
		if d.mergeAllowed {
			bg = t.Accent.Alpha(.16)
			borderCol = t.Accent
		} else {
			bg = t.Danger.Alpha(.14)
			borderCol = t.Danger
		}
	}

	pill.Background(bg).Border(1, borderCol)

	// Subtle neutral stacked-card offset cue for merged multi-message turns
	if isMerged && !isDraggingSelf {
		stackEdge := t.Border.Alpha(.62)
		if t.Dark {
			stackEdge = t.Border.Mix(t.Text, .14).Alpha(.72)
		}
		pill.Shadow(2, 2, 0, 0, stackEdge)
	}

	pill.Children(func() {
		switch {
		case isCheckedOut:
			ui.Icon(c, icons.Pencil()).Size(11, 11).TextColor(textCol).Shrink(0).AccessHidden(true)
			label := i18n.Text(c, "composerOrchEditingPill", map[string]any{"index": turnIdx})
			ui.Text(c, label).FontSize(11).FontWeight(600).TextColor(textCol).SingleLine().Shrink(0)
		case isBarrier:
			ui.Icon(c, icons.Zap()).Size(11, 11).TextColor(t.TextMuted).Shrink(0).AccessHidden(true)
			ui.Text(c, state.orchestration.ShortLabel(blk.ID, 14)).
				FontSize(11).FontWeight(600).TextColor(textCol).SingleLine().Shrink(0)
		default:
			// Neutral turn number badge
			ui.Row(c).Size(16, 16).Radius(4).Background(t.TextMuted.Alpha(.12)).
				AlignItems(ui.Center).Justify(ui.Center).Shrink(0).Children(func() {
				ui.Text(c, fmt.Sprintf("%d", turnIdx)).FontSize(10).FontWeight(600).TextColor(t.TextMuted).SingleLine()
			})

			label := state.orchestration.ShortLabel(blk.ID, orchShortLabelMaxRunes)
			if label == "" {
				label = "…"
			}
			ui.Text(c, label).FontSize(11).FontWeight(500).TextColor(textCol).SingleLine().Shrink(0)

			if attCount > 0 {
				ui.Row(c).AlignItems(ui.Center).Gap(2).Shrink(0).Children(func() {
					ui.Icon(c, icons.Paperclip()).Size(10, 10).TextColor(t.TextMuted).AccessHidden(true)
					ui.Text(c, fmt.Sprintf("%d", attCount)).FontSize(10).FontWeight(600).TextColor(t.TextMuted).SingleLine()
				})
			}

			if isMerged {
				ui.Row(c).Height(16).Padding(0, 4).Radius(4).Background(t.TextMuted.Alpha(.12)).
					AlignItems(ui.Center).Justify(ui.Center).Shrink(0).Children(func() {
					ui.Text(c, fmt.Sprintf("+%d", len(blk.Messages))).
						FontSize(10).FontWeight(600).TextColor(t.TextMuted).SingleLine()
				})
			}
		}

		// Smoothly gliding Zero-Aiming Inline Micro-Actions right inside the pill
		canAct := !o.Disabled && !o.ReadOnly
		openTarget := float32(0)
		if hovered && canAct {
			openTarget = 1
		}
		expandT := openTarget
		if !reduced {
			expandT = pill.AnimateTo("orch-act-open", openTarget, ui.Animation{Duration: 140 * time.Millisecond, Ease: orchSnappyEase})
		} else {
			pill.Jump("orch-act-open", openTarget)
		}

		if canAct && expandT > 0.01 {
			actionCount := 3
			switch {
			case isCheckedOut:
				actionCount = 1
			case isBarrier:
				actionCount = 2
			case isMerged:
				actionCount = 4
			}
			fullW := float32(7) + float32(actionCount)*orchMicroBtnSize + float32(max(0, actionCount-1))*2
			tray := ui.Row(c).Width(fullW * expandT).Height(orchPillHeight).
				AlignItems(ui.Center).Gap(2).Shrink(0).Clip().Opacity(expandT)
			tray.Children(func() {
				ui.Box(c).Size(1, 12).Background(t.Border.Alpha(.7)).Margin(0, 2, 0, 0).Shrink(0).AccessHidden(true)
				if isCheckedOut {
					renderOrchMicroAction(c, "cancel-"+blk.ID, icons.CornerUpLeft(),
						i18n.Text(c, "composerOrchCancelCheckout", nil), t.Accent, &activeHint, func() {
							if state.CancelCheckout() && o.Orchestration.OnChange != nil {
								o.Orchestration.OnChange()
							}
						})
				} else if isBarrier {
					renderOrchMicroAction(c, "steer-"+blk.ID, icons.Zap(),
						i18n.Text(c, "composerOrchSteerBarrier", nil), t.Warning, &activeHint, func() {
							if popped, ok := state.SteerBlock(blk.ID); ok {
								if o.Orchestration.OnSteer != nil {
									o.Orchestration.OnSteer(popped)
								}
								if o.Orchestration.OnChange != nil {
									o.Orchestration.OnChange()
								}
							}
						})
					renderOrchMicroAction(c, "rm-"+blk.ID, icons.X(),
						i18n.Text(c, "composerOrchRemove", nil), t.Danger, &activeHint, func() {
							if _, ok := state.RemoveBlock(blk.ID); ok && o.Orchestration.OnChange != nil {
								o.Orchestration.OnChange()
							}
						})
				} else {
					renderOrchMicroAction(c, "steer-"+blk.ID, icons.Zap(),
						i18n.Text(c, "composerOrchSteer", nil), t.Accent, &activeHint, func() {
							if popped, ok := state.SteerBlock(blk.ID); ok {
								if o.Orchestration.OnSteer != nil {
									o.Orchestration.OnSteer(popped)
								}
								if o.Orchestration.OnChange != nil {
									o.Orchestration.OnChange()
								}
							}
						})
					renderOrchMicroAction(c, "edit-"+blk.ID, icons.CornerUpLeft(),
						i18n.Text(c, "composerOrchCheckout", nil), t.Text, &activeHint, func() {
							if state.CheckoutBlock(blk.ID) && o.Orchestration.OnChange != nil {
								o.Orchestration.OnChange()
							}
						})
					if isMerged {
						renderOrchMicroAction(c, "split-"+blk.ID, icons.Ungroup(),
							i18n.Text(c, "composerOrchSplit", nil), t.Text, &activeHint, func() {
								if state.SplitBlock(blk.ID) && o.Orchestration.OnChange != nil {
									o.Orchestration.OnChange()
								}
							})
					}
					renderOrchMicroAction(c, "rm-"+blk.ID, icons.X(),
						i18n.Text(c, "composerOrchRemove", nil), t.Danger, &activeHint, func() {
							if _, ok := state.RemoveBlock(blk.ID); ok && o.Orchestration.OnChange != nil {
								o.Orchestration.OnChange()
							}
						})
				}
			})
		}
	})

	return pill, activeHint
}

func renderOrchMicroAction(
	c *ui.Context,
	key string,
	icon *ui.SVG,
	label string,
	hoverTint ui.Color,
	activeHint *orchActionHint,
	onClick func(),
) {
	t := c.Theme()
	c.Key(key)
	// Intentionally omit native .Tooltip(label): the block already shows a unified
	// floating hover preview card above this pill, so a second native tooltip would
	// overlap underneath it. Instead, hovered/focused micro-action labels surface
	// cleanly in the preview card's footer while .Label(label) preserves a11y.
	b := ui.ButtonBase(c).Size(orchMicroBtnSize, orchMicroBtnSize).Radius(5).Shrink(0).
		AlignItems(ui.Center).Justify(ui.Center).
		Label(label).KeepFocus()
	hot := b.Hovered() || b.Pressed() || b.Focused()
	iconColor := t.TextMuted
	if hot {
		b.Background(hoverTint.Alpha(.14))
		iconColor = hoverTint
		if activeHint != nil {
			*activeHint = orchActionHint{icon: icon, label: label, tint: hoverTint}
		}
	}
	b.Children(func() {
		ui.Icon(c, icon).Size(11, 11).TextColor(iconColor).AccessHidden(true)
	})
	b.OnClick(onClick)
}

// stepOrchHoverPreview manages a single persistent, smoothly gliding hover
// preview lens across orchestration pills. A brief leave-grace bridges gaps
// between adjacent pills so sweeping horizontally never blinks closed.
func stepOrchHoverPreview(
	c *ui.Context,
	state *State,
	rail ui.Element,
	pillEls []ui.Element,
	blocks []composercore.TurnBlock,
	hoveredIdx int,
	hoveredHint orchActionHint,
	o Options,
	reduced bool,
) {
	pv := &state.orchPreview
	now := time.Now()
	blocked := state.orchDrag.lifted || state.orchMoreOpen

	if blocked {
		pv.open = false
		pv.leaving = false
		pv.shownID = ""
		pv.hasTargetX = false
		return
	}

	winW, winH := c.Size()
	panelW := min(orchHoverPreviewWidth, max(200, winW-32))

	if rail.Valid() {
		rr := rail.Bounds()
		if rr.H > 0 {
			pv.lastRailTop = rr.Y
			pv.lastRailBot = rr.Y + rr.H
			pv.hasRailY = true
		}
	}

	wantOpen := false
	if hoveredIdx >= 0 && hoveredIdx < len(blocks) {
		blk := blocks[hoveredIdx]
		sameBlock := pv.shownID == blk.ID
		pv.shownID = blk.ID
		pv.lastBlock = blk
		pv.lastTurnIdx = turnNumberAt(blocks, hoveredIdx)
		pv.leaving = false
		pv.open = true
		wantOpen = true

		// Bridge the 2px gap between adjacent micro-action icons inside the same
		// pill so the bottom-right status badge switches cleanly without flashing
		// back to the turn badge mid-sweep.
		if !sameBlock {
			pv.lastHint = hoveredHint
			pv.hintLeaving = false
		} else if hoveredHint.label != "" {
			pv.lastHint = hoveredHint
			pv.hintLeaving = false
		} else if pv.lastHint.label != "" {
			if reduced {
				pv.lastHint = orchActionHint{}
				pv.hintLeaving = false
			} else {
				if !pv.hintLeaving {
					pv.hintLeaving = true
					pv.hintLeaveAt = now
				}
				hintElapsed := now.Sub(pv.hintLeaveAt)
				if hintElapsed < orchHintGraceDuration {
					c.After(orchHintGraceDuration - hintElapsed)
				} else {
					pv.lastHint = orchActionHint{}
					pv.hintLeaving = false
				}
			}
		}

		if hoveredIdx < len(pillEls) && pillEls[hoveredIdx].Valid() {
			br := pillEls[hoveredIdx].Bounds()
			if br.W > 0 {
				centered := br.X + br.W/2 - panelW/2
				maxX := max(float32(12), winW-panelW-12)
				pv.lastTargetX = max(12, min(centered, maxX))
				pv.hasTargetX = true
			}
		}
	} else if pv.open {
		// Check whether the previously hovered block still exists in the queue
		stillExists := false
		for i, blk := range blocks {
			if blk.ID == pv.shownID {
				stillExists = true
				pv.lastBlock = blk
				pv.lastTurnIdx = turnNumberAt(blocks, i)
				break
			}
		}
		if !stillExists {
			pv.open = false
			pv.leaving = false
			pv.hintLeaving = false
			pv.lastHint = orchActionHint{}
			pv.shownID = ""
		} else if reduced {
			pv.open = false
			pv.leaving = false
			pv.hintLeaving = false
			pv.lastHint = orchActionHint{}
			pv.shownID = ""
		} else {
			if !pv.leaving {
				pv.leaving = true
				pv.leaveAt = now
			}
			elapsed := now.Sub(pv.leaveAt)
			if elapsed < orchPreviewGraceDuration {
				wantOpen = true
				pv.lastHint = orchActionHint{}
				pv.hintLeaving = false
				c.After(orchPreviewGraceDuration - elapsed)
			} else {
				pv.open = false
				pv.leaving = false
				pv.hintLeaving = false
				pv.lastHint = orchActionHint{}
			}
		}
	}

	if !pv.hasTargetX || !pv.hasRailY || pv.shownID == "" {
		return
	}

	renderOrchHoverPreviewOverlay(c, pv, panelW, winH, wantOpen, o, reduced)
}

// renderOrchHoverPreviewOverlay shows a single persistent, read-only floating
// info lens above the rail using IgnoreInput(true), gliding horizontally as the
// cursor moves between pills instead of snapping or blinking across gaps.
func renderOrchHoverPreviewOverlay(
	c *ui.Context,
	pv *orchPreviewState,
	panelW float32,
	winH float32,
	wantOpen bool,
	o Options,
	reduced bool,
) {
	t := c.Theme()
	ui.Overlay(c.Key("orch-hover-preview"), func() {
		c.Key("orch-hover-preview-panel")
		shadowAlpha := float32(.22)
		if t.Dark {
			shadowAlpha = .42
		}
		panel := ui.Column(c).Absolute().IgnoreInput(true).Role(ui.RoleTooltip).
			Width(panelW).Padding(10, 12).Gap(6).Radius(12).Clip().
			Background(theme.OverlaySurfaceColor(t)).
			Border(1, t.Border).
			Shadow(0, 8, 22, 0, ui.RGBA(0, 0, 0, shadowAlpha))

		// Fade + gentle 3px rise on enter/exit
		targetAlpha := float32(0)
		if wantOpen {
			targetAlpha = 1
		}
		alpha := targetAlpha
		if !reduced {
			dur := 115 * time.Millisecond
			if !wantOpen {
				dur = 95 * time.Millisecond
			}
			alpha = panel.AnimateTo("orch-pv-alpha", targetAlpha, ui.Animation{Duration: dur, Ease: ui.EaseOut})
		} else {
			panel.Jump("orch-pv-alpha", targetAlpha)
		}
		if alpha <= 0.01 && !wantOpen {
			pv.shownID = ""
			pv.prevContentID = ""
			panel.Hidden(true)
			return
		}

		// Smooth horizontal glide across pills; jump cleanly on cold entry so
		// the card never flies in from X=0.
		glidedX := pv.lastTargetX
		if reduced || pv.prevContentID == "" {
			panel.Jump("orch-pv-x", pv.lastTargetX)
		} else {
			glidedX = panel.AnimateTo("orch-pv-x", pv.lastTargetX, ui.Animation{Duration: 165 * time.Millisecond, Ease: orchSnappyEase})
		}

		// Subtle content soften when morphing from one pill to another
		contentAlpha := float32(1)
		if !reduced && pv.prevContentID != "" && pv.prevContentID != pv.shownID {
			panel.Jump("orch-pv-content", 0.55)
		}
		pv.prevContentID = pv.shownID
		if !reduced {
			contentAlpha = panel.AnimateTo("orch-pv-content", 1, ui.Animation{Duration: 105 * time.Millisecond, Ease: ui.EaseOut})
		}

		lift := (1 - alpha) * 4
		panel.Left(glidedX).Opacity(alpha)
		if pv.lastRailTop >= 140 {
			panel.Bottom(max(8, winH-pv.lastRailTop+8-lift))
		} else {
			panel.Top(pv.lastRailBot + 8 + lift)
		}

		blk := pv.lastBlock
		turnIdx := pv.lastTurnIdx
		actionHint := pv.lastHint

		panel.Children(func() {
			body := ui.Column(c).FillWidth().MinWidth(0).Gap(6)
			if contentAlpha < 0.999 {
				body.Opacity(contentAlpha)
			}
			body.Children(func() {
				// 1. Content first: message body / attachments or barrier description
				var footerTitle, defaultBadge string
				if blk.Kind == composercore.TurnBlockBarrier {
					footerTitle = i18n.Text(c, "composerOrchBarrierTitle", nil)
					defaultBadge = i18n.Text(c, "composerOrchBarrierBadge", nil)
					desc := i18n.Text(c, "composerOrchBarrierDesc", map[string]any{"label": blk.Label})
					ui.Text(c, desc).FontSize(12).LineHeight(1.45).TextColor(t.Text).FillWidth().MinWidth(0)
				} else {
					footerTitle = i18n.Text(c, "composerOrchTurnTitle", map[string]any{"index": turnIdx})
					if len(blk.Messages) > 1 {
						defaultBadge = i18n.Text(c, "composerOrchMergedBadge", map[string]any{"count": len(blk.Messages)})
					} else {
						defaultBadge = i18n.Text(c, "composerOrchSingleBadge", nil)
					}

					for idx, msg := range blk.Messages {
						if idx > 0 {
							ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Margin(2, 0).Children(func() {
								ui.Box(c).Grow(1).Height(1).Background(t.Border.Alpha(.7)).AccessHidden(true)
								ui.Row(c).AlignItems(ui.Center).Gap(3).Shrink(0).Children(func() {
									ui.Icon(c, icons.Link2()).Size(10, 10).TextColor(t.TextMuted).AccessHidden(true)
									ui.Text(c, i18n.Text(c, "composerOrchMergedSeam", nil)).
										FontSize(10).TextColor(t.TextMuted).SingleLine()
								})
								ui.Box(c).Grow(1).Height(1).Background(t.Border.Alpha(.7)).AccessHidden(true)
							})
						}
						if strings.TrimSpace(msg.Text) != "" {
							ui.Text(c, msg.Text).FontSize(12.5).LineHeight(1.45).TextColor(t.Text).
								FillWidth().MinWidth(0).MaxLines(4).Ellipsis("…")
						}
						if len(msg.Attachments) > 0 {
							ui.Row(c).FillWidth().Wrap().Gap(4).Margin(2, 0, 0, 0).Children(func() {
								for _, att := range msg.Attachments {
									renderOrchPreviewAttachmentPill(c, att)
								}
							})
						}
					}
				}

				// 2. Constant-height meta/action footer anchored right above the
				// hovered pill: left shows turn/gate title; right swaps in place
				// between the default turn badge and the hovered micro-action hint
				// with zero height change.
				ui.Row(c).FillWidth().MinWidth(0).Padding(6, 0, 0, 0).Margin(2, 0, 0, 0).
					BorderWidth(1, 0, 0, 0).BorderColor(t.Border.Alpha(.50)).
					AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
					ui.Text(c, footerTitle).
						FontSize(11).FontWeight(500).TextColor(t.TextMuted).SingleLine().Ellipsis("…").Shrink(1).MinWidth(0)
					if actionHint.label != "" {
						renderOrchActionBadge(c, actionHint.icon, actionHint.label, actionHint.tint)
					} else {
						renderOrchBadge(c, defaultBadge, t.TextMuted)
					}
				})
			})
		})
	})
	_ = o
}

func renderOrchBadge(c *ui.Context, text string, accent ui.Color) {
	ui.Row(c).Height(18).Padding(0, 7).Radius(9).Background(accent.Alpha(.14)).
		AlignItems(ui.Center).Shrink(0).Children(func() {
		ui.Text(c, text).FontSize(10).FontWeight(600).TextColor(accent).SingleLine()
	})
}

func renderOrchActionBadge(c *ui.Context, icon *ui.SVG, text string, tint ui.Color) {
	ui.Row(c).Height(18).Padding(0, 7).Gap(4).Radius(9).Background(tint.Alpha(.14)).
		AlignItems(ui.Center).Shrink(0).Children(func() {
		if icon != nil {
			ui.Icon(c, icon).Size(10, 10).TextColor(tint).Shrink(0).AccessHidden(true)
		}
		ui.Text(c, text).FontSize(10).FontWeight(600).TextColor(tint).SingleLine()
	})
}

func renderOrchPreviewAttachmentPill(c *ui.Context, att composercore.QueuedAttachment) {
	t := c.Theme()
	icon := icons.FileText()
	if att.Kind == "image" {
		icon = icons.Image()
	} else if att.Kind == "ref" {
		icon = icons.AtSign()
	}
	ui.Row(c).Height(20).Padding(0, 6).Gap(4).Radius(5).
		Background(t.SurfaceHover).Border(1, t.Border.Alpha(.58)).AlignItems(ui.Center).Shrink(0).Children(func() {
		ui.Icon(c, icon).Size(10.5, 10.5).TextColor(t.TextMuted).AccessHidden(true)
		ui.Text(c, att.Name).FontSize(10.5).TextColor(t.Text).SingleLine()
	})
}

func renderOrchMoreButton(c *ui.Context, state *State, o Options, palette composerPalette) {
	t := c.Theme()
	c.Key("orch-more-btn")
	tip := i18n.Text(c, "composerOrchMore", nil)
	btn := ui.ButtonBase(c).Height(orchPillHeight).Padding(0, 6).Radius(7).Shrink(0).
		AlignItems(ui.Center).Justify(ui.Center).
		Label(tip).Tooltip(tip).HasPopup(ui.PopupDialog).Expanded(state.orchMoreOpen).
		Border(1, t.Border.Alpha(.82)).Background(palette.surface).KeepFocus()
	if btn.Hovered() || state.orchMoreOpen {
		btn.Background(t.SurfaceHover).Border(1, t.Border.Mix(t.Text, .22))
	}
	btn.Children(func() {
		ui.Icon(c, icons.Ellipsis()).Size(13, 13).TextColor(t.TextMuted).AccessHidden(true)
	})
	btn.OnClick(func() {
		state.orchMoreOpen = !state.orchMoreOpen
	})

	if !state.orchMoreOpen {
		return
	}

	c.Key("orch-more-popover")
	surface.PopoverWith(c, btn, &state.orchMoreOpen, surface.PopoverOptions{
		Placement:  surface.PopoverAboveEnd,
		Width:      orchPopoverWidth,
		MaxHeight:  260,
		Padding:    10,
		Gap:        6,
		Appearance: o.Appearance,
	}, func() {
		if state.orchSelectedIDs == nil {
			state.orchSelectedIDs = make(map[string]bool)
		}
		selectedCount := 0
		for _, blk := range state.orchestration.Blocks {
			if state.orchSelectedIDs[blk.ID] {
				selectedCount++
			}
		}

		ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
			ui.Text(c, i18n.Text(c, "composerOrchOverviewTitle", nil)).
				FontSize(11.5).FontWeight(600).TextColor(t.TextMuted).SingleLine()
			cntCol := t.Accent
			if t.Dark {
				cntCol = t.Accent.Mix(t.Text, .26)
			}
			ui.Text(c, i18n.Text(c, "composerOrchSelectedCount", map[string]any{"count": selectedCount})).
				FontSize(11).FontWeight(600).TextColor(cntCol).SingleLine()
		})

		turnIdx := 0
		for _, blk := range state.orchestration.Blocks {
			isBarrier := blk.Kind == composercore.TurnBlockBarrier
			if !isBarrier {
				turnIdx++
			}
			curTurnIdx := turnIdx
			blkID := blk.ID
			isCheckedOut := state.orchestration.IsCheckedOut(blkID)
			checked := state.orchSelectedIDs[blkID]

			c.Key("orch-pop-row-" + blkID)
			row := ui.ButtonBase(c).FillWidth().MinWidth(0).Padding(5, 7).Radius(7).Gap(7).
				AlignItems(ui.Center).Border(1, ui.Transparent).Disabled(isBarrier || isCheckedOut).KeepFocus()
			if checked {
				row.Background(t.Accent.Alpha(.10)).Border(1, t.Accent.Alpha(.36))
			} else if row.Hovered() && !isBarrier && !isCheckedOut {
				row.Background(t.SurfaceHover)
			}

			row.Children(func() {
				if isBarrier {
					ui.Icon(c, icons.Zap()).Size(12, 12).TextColor(t.TextMuted).Shrink(0).AccessHidden(true)
					ui.Text(c, blk.Label+" · "+i18n.Text(c, "composerOrchBarrierBadge", nil)).
						FontSize(11.5).TextColor(t.TextMuted).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
					return
				}
				// Checkbox indicator
				boxBg := ui.Transparent
				boxBorder := t.Border
				if checked {
					boxBg = t.Accent
					boxBorder = t.Accent
				}
				ui.Row(c).Size(14, 14).Radius(4).Background(boxBg).Border(1, boxBorder).
					AlignItems(ui.Center).Justify(ui.Center).Shrink(0).Children(func() {
					if checked {
						ui.Icon(c, icons.Check()).Size(10, 10).TextColor(t.AccentText).AccessHidden(true)
					}
				})

				ui.Text(c, fmt.Sprintf("#%d", curTurnIdx)).FontSize(10.5).FontWeight(700).TextColor(t.TextMuted).Shrink(0)
				ui.Text(c, state.orchestration.ShortLabel(blkID, 28)).
					FontSize(12).TextColor(t.Text).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")

				atts := blockAttachmentCount(blk)
				ui.Row(c).AlignItems(ui.Center).Gap(4).Shrink(0).Children(func() {
					ui.Text(c, fmt.Sprintf("%d", len(blk.Messages))).FontSize(10.5).TextColor(t.TextMuted).SingleLine()
					if atts > 0 {
						ui.Text(c, "·").FontSize(10.5).TextColor(t.TextMuted.Alpha(.6)).SingleLine()
						ui.Row(c).AlignItems(ui.Center).Gap(2).Children(func() {
							ui.Icon(c, icons.Paperclip()).Size(10, 10).TextColor(t.TextMuted).AccessHidden(true)
							ui.Text(c, fmt.Sprintf("%d", atts)).FontSize(10.5).TextColor(t.TextMuted).SingleLine()
						})
					}
				})
			})
			row.OnClick(func() {
				if isBarrier || isCheckedOut {
					return
				}
				if state.orchSelectedIDs[blkID] {
					delete(state.orchSelectedIDs, blkID)
				} else {
					state.orchSelectedIDs[blkID] = true
				}
			})
		}

		// Footer actions
		ui.Box(c).FillWidth().Height(1).Background(t.Border.Alpha(.65)).Margin(2, 0).AccessHidden(true)
		ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(6).Children(func() {
			c.Key("orch-clear-all")
			clr := ui.ButtonBase(c).Height(26).Padding(0, 9).Radius(6).
				Border(1, t.Border).AlignItems(ui.Center).KeepFocus()
			if clr.Hovered() {
				clr.Background(t.Danger.Alpha(.10)).Border(1, t.Danger.Alpha(.45))
			}
			clr.Children(func() {
				ui.Text(c, i18n.Text(c, "composerOrchClearAll", nil)).FontSize(11).FontWeight(500).TextColor(t.Danger).SingleLine()
			})
			clr.OnClick(func() {
				state.ClearOrchestration()
				if o.Orchestration.OnChange != nil {
					o.Orchestration.OnChange()
				}
			})

			c.Key("orch-merge-sel")
			mergeBtn := ui.ButtonBase(c).Height(26).Padding(0, 10).Radius(6).
				Background(t.Accent).AlignItems(ui.Center).Disabled(selectedCount < 2).KeepFocus()
			if selectedCount < 2 {
				mergeBtn.Opacity(.45)
			}
			mergeBtn.Children(func() {
				ui.Text(c, i18n.Text(c, "composerOrchMergeSelected", nil)).
					FontSize(11).FontWeight(600).TextColor(t.AccentText).SingleLine()
			})
			mergeBtn.OnClick(func() {
				var ids []string
				for _, blk := range state.orchestration.Blocks {
					if state.orchSelectedIDs[blk.ID] {
						ids = append(ids, blk.ID)
					}
				}
				if state.MergeBlockRange(ids) {
					state.orchMoreOpen = false
					if o.Orchestration.OnChange != nil {
						o.Orchestration.OnChange()
					}
				} else if o.Orchestration.OnReject != nil {
					o.Orchestration.OnReject("crosses_barrier")
				}
			})
		})
	})
}

// stepOrchDrag drives native MyGo horizontal pointer drag for block-to-gap
// reordering and block-on-block merging.
func stepOrchDrag(
	c *ui.Context,
	state *State,
	o Options,
	track ui.Element,
	pills []ui.Element,
	blocks []composercore.TurnBlock,
	reduced bool,
) {
	d := &state.orchDrag
	if o.Disabled || o.ReadOnly || len(blocks) < 2 || !track.Valid() {
		if d.pressID != "" || d.lifted {
			d.resetActive()
		}
		return
	}

	captureSlots := func() []orchSlotRect {
		tr := track.Bounds()
		out := make([]orchSlotRect, len(blocks))
		for i, blk := range blocks {
			br := pills[i].Bounds()
			out[i] = orchSlotRect{id: blk.ID, x: br.X - tr.X, w: br.W}
		}
		return out
	}

	evaluateDropTarget := func(cur int, ptrRelX float32) {
		d.mergeTarget = ""
		d.mergeAllowed = false
		d.insertIndex = -1
		if len(d.slots) != len(blocks) {
			return
		}
		// 1. Check whether pointer falls in the middle 64% core of another block -> MERGE
		for i, sl := range d.slots {
			if i == cur {
				continue
			}
			margin := sl.w * 0.18
			if ptrRelX >= sl.x+margin && ptrRelX <= sl.x+sl.w-margin {
				d.mergeTarget = sl.id
				ok, _ := state.orchestration.CanMerge(blocks[cur].ID, sl.id)
				d.mergeAllowed = ok
				return
			}
		}
		// 2. Otherwise find the nearest insertion boundary -> REORDER
		insert := len(d.slots)
		for i, sl := range d.slots {
			if ptrRelX < sl.x+sl.w*0.5 {
				insert = i
				break
			}
		}
		d.insertIndex = insert
	}

	if d.pressID != "" {
		cur := state.orchestration.IndexOf(d.pressID)
		if cur < 0 || cur >= len(pills) {
			d.resetActive()
			return
		}
		dx, _, dragging := pills[cur].Dragged()
		sysCanceled := pills[cur].PressCanceled()
		if dragging {
			if d.lifted && !d.canceled && track.Shortcut(0, ui.KeyEscape) {
				d.canceled = true
				d.lifted = false
			} else if !d.canceled {
				d.rawDX += dx
				if !d.lifted && float32(math.Abs(float64(d.rawDX))) >= orchDragThreshold {
					d.slots = captureSlots()
					if len(d.slots) == len(blocks) {
						ptrX, _, _ := track.PointerPosition()
						grab := (ptrX - d.rawDX) - d.slots[cur].x
						d.grabOffsetX = max(0, min(grab, d.slots[cur].w))
						d.lifted = true
						d.fromIndex = cur
						state.orchMoreOpen = false
					}
				}
				if d.lifted && len(d.slots) == len(blocks) {
					ptrX, _, _ := track.PointerPosition()
					d.visualX = ptrX - d.grabOffsetX
					evaluateDropTarget(cur, ptrX)
					shift := d.visualX - d.slots[cur].x
					if reduced {
						pills[cur].AnimatePose(ui.Pose{X: shift}, ui.Animation{})
					} else {
						pills[cur].AnimatePose(ui.Pose{X: shift, Scale: 1.03}, ui.Animation{Duration: 40 * time.Millisecond})
					}
				}
			}
		} else {
			wasLifted := d.lifted && !d.canceled && !sysCanceled
			srcID := d.pressID
			mergeTarget := d.mergeTarget
			insertIdx := d.insertIndex
			d.resetActive()

			if wasLifted {
				if mergeTarget != "" {
					if ok, reason := state.orchestration.CanMerge(srcID, mergeTarget); ok {
						if state.MergeBlocks(srcID, mergeTarget) && o.Orchestration.OnChange != nil {
							o.Orchestration.OnChange()
						}
					} else if o.Orchestration.OnReject != nil {
						o.Orchestration.OnReject(reason)
					}
				} else if insertIdx >= 0 {
					if state.ReorderBlock(srcID, insertIdx) && o.Orchestration.OnChange != nil {
						o.Orchestration.OnChange()
					}
				}
			}
		}
		return
	}

	// Scan for newly started drag
	for i, blk := range blocks {
		dx, _, dragging := pills[i].Dragged()
		if !dragging {
			continue
		}
		d.pressID = blk.ID
		d.fromIndex = i
		d.rawDX = dx
		d.lifted = false
		d.canceled = false
		d.slots = captureSlots()
		break
	}
}

// renderCheckoutBanner renders the ultra-slim in-place checkout banner inside
// the top of the composer card whenever a queued block is checked out for
// editing, showing auto-stash status plus Enter Save and Esc Cancel triggers.
func renderCheckoutBanner(c *ui.Context, state *State, o Options) {
	if !o.Orchestration.Enabled || state == nil || !state.HasActiveCheckout() {
		return
	}
	t := c.Theme()
	turnPos := state.checkoutTurnPosition()
	bannerBg := t.Accent.Alpha(.10)
	bannerBorder := t.Accent.Alpha(.34)
	titleCol := t.Accent
	cancelBg := t.Surface.Alpha(.82)
	if t.Dark {
		bannerBg = t.Accent.Alpha(.13)
		bannerBorder = t.Accent.Alpha(.38)
		titleCol = t.Accent.Mix(t.Text, .28)
		cancelBg = t.Surface.Alpha(.55)
	}
	c.Key("orch-checkout-banner")
	ui.Row(c).FillWidth().MinWidth(0).Height(26).Padding(0, 8).Radius(8).Gap(6).
		Background(bannerBg).Border(1, bannerBorder).
		AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
		ui.Row(c).MinWidth(0).Shrink(1).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Icon(c, icons.Pencil()).Size(12, 12).TextColor(titleCol).Shrink(0).AccessHidden(true)
			title := i18n.Text(c, "composerOrchEditingBanner", map[string]any{"index": turnPos})
			ui.Text(c, title).FontSize(11.5).FontWeight(600).TextColor(titleCol).SingleLine().Shrink(0)
			if state.HasStashedDraft() {
				ui.Row(c).Height(18).Padding(0, 6).Radius(9).Background(t.Surface.Alpha(.85)).
					Border(1, t.Accent.Alpha(.28)).AlignItems(ui.Center).Shrink(0).Children(func() {
					ui.Text(c, i18n.Text(c, "composerOrchStashedHint", nil)).
						FontSize(10).FontWeight(500).TextColor(t.TextMuted).SingleLine()
				})
			}
		})

		ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(5).Children(func() {
			c.Key("checkout-cancel-btn")
			cancelBtn := ui.ButtonBase(c).Height(20).Padding(0, 7).Radius(5).
				Background(cancelBg).Border(1, t.Border.Alpha(.85)).AlignItems(ui.Center).KeepFocus()
			if cancelBtn.Hovered() {
				cancelBtn.Background(t.SurfaceHover)
			}
			cancelBtn.Children(func() {
				ui.Text(c, i18n.Text(c, "composerOrchCancelBtn", nil)).
					FontSize(10.5).FontWeight(500).TextColor(t.TextMuted).SingleLine()
			})
			cancelBtn.OnClick(func() {
				if state.CancelCheckout() && o.Orchestration.OnChange != nil {
					o.Orchestration.OnChange()
				}
			})

			c.Key("checkout-commit-btn")
			saveBtn := ui.ButtonBase(c).Height(20).Padding(0, 8).Radius(5).
				Background(t.Accent).AlignItems(ui.Center).KeepFocus()
			saveBtn.Children(func() {
				ui.Text(c, i18n.Text(c, "composerOrchCommitBtn", nil)).
					FontSize(10.5).FontWeight(600).TextColor(t.AccentText).SingleLine()
			})
			saveBtn.OnClick(func() {
				if state.CommitCheckout() && o.Orchestration.OnChange != nil {
					o.Orchestration.OnChange()
				}
			})
		})
	})
}

// renderCompactToolbarDock renders the 4+5 merged draft attachment & reference
// strip inline inside the left side of the bottom toolbar (right after + and
// active mode pills), complete with a ··· scope selector popover.
func renderCompactToolbarDock(
	c *ui.Context,
	state *State,
	files *dropzone.State,
	o Options,
	palette composerPalette,
) {
	if state == nil {
		return
	}
	var fileSummaries []dropzone.ItemSummary
	if o.Attachments.Enabled && files != nil && files.Len() > 0 {
		fileSummaries = files.Summaries()
	}
	snippets := state.pastedSnippets
	draftAtts := state.draftAttachments
	refs := state.refs
	totalCount := len(fileSummaries) + len(snippets) + len(draftAtts) + len(refs)
	if totalCount == 0 {
		state.dockScopeOpen = false
		return
	}

	t := c.Theme()
	c.Key("compact-draft-dock")
	dockRow := ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(5)
	dockRow.Children(func() {
		c.Key("compact-dock-scroll")
		scroll := ui.ScrollHorizontal(c).Grow(1).MinWidth(0).Height(compactDockChipHeight + 2).Scrollbars(false).
			TrackScroll(&state.dockScroll)
		if scrollW := scroll.Bounds().W; scrollW >= 36 && state.dockScroll.MaxX > 2 {
			hasPrev := state.dockScroll.X > 2
			hasNext := state.dockScroll.X < state.dockScroll.MaxX-2
			if hasPrev || hasNext {
				fadeRatio := min(float32(0.18), 12/scrollW)
				opaque := ui.RGB(0, 0, 0)
				stops := make([]ui.GradientStop, 0, 4)
				if hasPrev {
					stops = append(stops,
						ui.GradientStop{Color: ui.Transparent, At: 0},
						ui.GradientStop{Color: opaque, At: fadeRatio},
					)
				} else {
					stops = append(stops, ui.GradientStop{Color: opaque, At: 0})
				}
				if hasNext {
					stops = append(stops,
						ui.GradientStop{Color: opaque, At: 1 - fadeRatio},
						ui.GradientStop{Color: ui.Transparent, At: 1},
					)
				} else {
					stops = append(stops, ui.GradientStop{Color: opaque, At: 1})
				}
				angle := float32(90)
				if c.Direction() == ui.RightToLeft {
					angle = 270
				}
				scroll.MaskLinearGradient(ui.LinearGradient{Angle: angle, Stops: stops})
			}
		}
		scroll.Children(func() {
			ui.Row(c).Height(compactDockChipHeight+2).AlignItems(ui.Center).Gap(4).Padding(0, 2, 0, 0).Children(func() {
				for _, fs := range fileSummaries {
					fsID := fs.ID
					c.Key("dock-file-" + fsID)
					renderCompactDockChip(c, fs.Name, "file", true, t, palette, nil, func() {
						files.Remove(fsID)
					})
				}
				for _, sn := range snippets {
					snID := sn.ID
					c.Key("dock-snip-" + snID)
					renderCompactDockChip(c, fmt.Sprintf("%dL", sn.LineCount), "paste", true, t, palette, nil, func() {
						state.RemovePastedSnippet(snID)
					})
				}
				for _, att := range draftAtts {
					attID := att.ID
					included := state.IsDraftAttachmentIncluded(attID)
					c.Key("dock-att-" + attID)
					renderCompactDockChip(c, att.Name, att.Kind, included, t, palette, func() {
						state.ToggleDraftAttachmentIncluded(attID)
					}, func() {
						state.RemoveDraftAttachment(attID)
					})
				}
				for _, ref := range refs {
					refToken := ref.Token
					c.Key("dock-ref-" + ref.ID + "-" + refToken)
					renderCompactDockChip(c, refToken, "ref", true, t, palette, nil, nil)
				}
			})
		})

		// ··· scope picker when lightweight draft attachments exist
		if len(draftAtts) > 0 {
			includedCount := len(state.IncludedDraftAttachments())
			scrollCollapsed := dockRow.Bounds().W > 0 && scroll.Bounds().W < 36
			c.Key("dock-scope-btn")
			tip := i18n.Text(c, "composerDockScopeTooltip", nil)
			btn := ui.ButtonBase(c).Height(compactDockChipHeight).Padding(0, 6).Radius(6).Shrink(0).
				AlignItems(ui.Center).Gap(3).
				Label(tip).Tooltip(tip).HasPopup(ui.PopupDialog).Expanded(state.dockScopeOpen).
				Border(1, t.Border.Alpha(.82)).Background(palette.surface).KeepFocus()
			if btn.Hovered() || state.dockScopeOpen {
				btn.Background(t.SurfaceHover).Border(1, t.Accent.Alpha(.55))
			}
			btn.Children(func() {
				if includedCount < len(draftAtts) {
					cntCol := t.Accent
					if t.Dark {
						cntCol = t.Accent.Mix(t.Text, .26)
					}
					ui.Text(c, fmt.Sprintf("%d/%d", includedCount, len(draftAtts))).
						FontSize(10).FontWeight(600).TextColor(cntCol).SingleLine()
				} else if scrollCollapsed {
					ui.Icon(c, icons.Paperclip()).Size(10.5, 10.5).TextColor(t.TextMuted).AccessHidden(true)
					ui.Text(c, fmt.Sprintf("%d", len(draftAtts))).
						FontSize(10).FontWeight(600).TextColor(t.TextMuted).SingleLine()
				}
				ui.Icon(c, icons.Ellipsis()).Size(12, 12).TextColor(t.TextMuted).AccessHidden(true)
			})
			btn.OnClick(func() {
				state.dockScopeOpen = !state.dockScopeOpen
			})

			if state.dockScopeOpen {
				c.Key("dock-scope-popover")
				surface.PopoverWith(c, btn, &state.dockScopeOpen, surface.PopoverOptions{
					Placement:  surface.PopoverAboveStart,
					Width:      286,
					MaxHeight:  240,
					Padding:    10,
					Gap:        6,
					Appearance: o.Appearance,
				}, func() {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
						ui.Text(c, i18n.Text(c, "composerDockScopeTitle", nil)).
							FontSize(11.5).FontWeight(600).TextColor(t.TextMuted).SingleLine()
						cntCol := t.Accent
						if t.Dark {
							cntCol = t.Accent.Mix(t.Text, .26)
						}
						ui.Text(c, fmt.Sprintf("%d/%d", includedCount, len(draftAtts))).
							FontSize(11).FontWeight(600).TextColor(cntCol).SingleLine()
					})

					for _, att := range draftAtts {
						attID := att.ID
						inc := state.IsDraftAttachmentIncluded(attID)
						c.Key("dock-scope-row-" + attID)
						row := ui.ButtonBase(c).FillWidth().MinWidth(0).Padding(5, 7).Radius(7).Gap(7).
							AlignItems(ui.Center).Border(1, ui.Transparent).KeepFocus()
						if inc {
							row.Background(t.Accent.Alpha(.09)).Border(1, t.Accent.Alpha(.34))
						} else if row.Hovered() {
							row.Background(t.SurfaceHover)
						}
						row.Children(func() {
							boxBg := ui.Transparent
							boxBorder := t.Border
							if inc {
								boxBg = t.Accent
								boxBorder = t.Accent
							}
							ui.Row(c).Size(14, 14).Radius(4).Background(boxBg).Border(1, boxBorder).
								AlignItems(ui.Center).Justify(ui.Center).Shrink(0).Children(func() {
								if inc {
									ui.Icon(c, icons.Check()).Size(10, 10).TextColor(t.AccentText).AccessHidden(true)
								}
							})
							ui.Text(c, att.Name).FontSize(12).TextColor(t.Text).
								Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
							if att.Subtitle != "" {
								ui.Text(c, att.Subtitle).FontSize(10.5).TextColor(t.TextMuted).Shrink(0)
							}
						})
						row.OnClick(func() {
							state.ToggleDraftAttachmentIncluded(attID)
						})
					}

					ui.Box(c).FillWidth().Height(1).Background(t.Border.Alpha(.65)).Margin(2, 0).AccessHidden(true)
					ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(6).Children(func() {
						c.Key("dock-toggle-all")
						tog := ui.ButtonBase(c).Height(26).Padding(0, 9).Radius(6).
							Border(1, t.Border).AlignItems(ui.Center).KeepFocus()
						if tog.Hovered() {
							tog.Background(t.SurfaceHover)
						}
						tog.Children(func() {
							ui.Text(c, i18n.Text(c, "composerDockToggleAll", nil)).FontSize(11).FontWeight(500).TextColor(t.Text).SingleLine()
						})
						tog.OnClick(func() {
							allIncluded := includedCount == len(draftAtts)
							if state.draftExcludedIDs == nil {
								state.draftExcludedIDs = make(map[string]bool)
							}
							for _, a := range draftAtts {
								if allIncluded {
									state.draftExcludedIDs[a.ID] = true
								} else {
									delete(state.draftExcludedIDs, a.ID)
								}
							}
						})

						c.Key("dock-done")
						done := ui.ButtonBase(c).Height(26).Padding(0, 10).Radius(6).
							Background(t.Accent).AlignItems(ui.Center).KeepFocus()
						done.Children(func() {
							ui.Text(c, i18n.Text(c, "composerDockDone", nil)).
								FontSize(11).FontWeight(600).TextColor(t.AccentText).SingleLine()
						})
						done.OnClick(func() {
							state.dockScopeOpen = false
						})
					})
				})
			}
		}
	})
}

func renderCompactDockChip(
	c *ui.Context,
	name string,
	kind string,
	included bool,
	t *ui.Theme,
	palette composerPalette,
	onToggle func(),
	onRemove func(),
) {
	isRef := kind == "ref"
	bg := palette.chipBg
	borderCol := palette.chipBorder
	textCol := t.Text
	icon := icons.FileText()
	iconCol := t.Warning

	switch kind {
	case "image":
		icon = icons.Image()
		iconCol = t.Accent
	case "paste":
		icon = icons.FileText()
		iconCol = palette.pasteAccent
	case "ref":
		bg = t.Accent.Alpha(.08)
		borderCol = t.Accent.Alpha(.28)
		textCol = t.Accent
		if t.Dark {
			bg = t.Accent.Alpha(.12)
			textCol = t.Accent.Mix(t.Text, .24)
		}
		icon = nil
	}

	padRight := float32(7)
	if onRemove != nil {
		padRight = 4
	}
	chip := ui.Row(c).Height(compactDockChipHeight).MaxWidth(136).Padding(0, padRight, 0, 7).Gap(4).Radius(6).
		Background(bg).Border(1, borderCol).AlignItems(ui.Center).Shrink(0)
	if !included {
		chip.Opacity(.44)
	}
	chip.Children(func() {
		body := ui.ButtonBase(c).MinWidth(0).Shrink(1).AlignItems(ui.Center).Gap(4).KeepFocus()
		if onToggle == nil {
			body.IgnoreInput(true)
		} else {
			body.OnClick(onToggle)
		}
		body.Children(func() {
			if icon != nil {
				ui.Icon(c, icon).Size(11, 11).TextColor(iconCol).Shrink(0).AccessHidden(true)
			}
			label := name
			if isRef && len([]rune(label)) > 18 {
				label = string([]rune(label)[:17]) + "…"
			}
			ui.Text(c, label).FontSize(11).TextColor(textCol).SingleLine().Ellipsis("…").MinWidth(0).Shrink(1)
		})

		if onRemove != nil {
			c.Key("rm")
			rm := ui.ButtonBase(c).Size(16, 16).Radius(4).Shrink(0).
				AlignItems(ui.Center).Justify(ui.Center).KeepFocus()
			if rm.Hovered() {
				rm.Background(t.SurfaceHover)
			}
			rm.Children(func() {
				ui.Icon(c, icons.X()).Size(10, 10).TextColor(t.TextMuted).AccessHidden(true)
			})
			rm.OnClick(onRemove)
		}
	})
}

func blockAttachmentCount(blk composercore.TurnBlock) int {
	n := 0
	for _, m := range blk.Messages {
		n += len(m.Attachments)
	}
	return n
}

func turnNumberAt(blocks []composercore.TurnBlock, targetIdx int) int {
	n := 0
	for i := 0; i <= targetIdx && i < len(blocks); i++ {
		if blocks[i].Kind == composercore.TurnBlockMessage {
			n++
		}
	}
	return n
}

// isSteerShortcutKey reports Ctrl+Enter or Cmd+Enter when orchestration is
// enabled alongside SubmitEnter (plain Enter enqueues, Ctrl+Enter steers).
func isSteerShortcutKey(k ui.TextKey, o Options) bool {
	if !o.Orchestration.Enabled || o.SubmitShortcut != SubmitEnter {
		return false
	}
	if k.Key != ui.KeyEnter {
		return false
	}
	hasMod := k.Mods&(ui.Ctrl|ui.Super) != 0
	noOther := k.Mods&(ui.Shift|ui.Alt) == 0
	return hasMod && noOther
}
