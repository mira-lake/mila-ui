package composer

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	orchRailHeightGhost   float32 = 28
	orchRailHeightCard    float32 = 34
	orchRailOutsideGap    float32 = 4
	orchRailBorder        float32 = 1
	orchPillHeight        float32 = 24
	orchPillWidth         float32 = 136
	orchPillInset         float32 = 6
	orchPillBorder        float32 = 1
	orchTrackInset        float32 = 4
	orchTrackGap          float32 = 4
	orchSeparatorWidth    float32 = 10
	orchSummaryWidth      float32 = 84
	orchMicroBtnSize      float32 = 18
	orchMicroBtnGap       float32 = 2
	orchDragThreshold     float32 = 5
	orchHoverPreviewWidth float32 = 340
	orchPopoverWidth      float32 = 320

	orchPreviewGraceDuration = overlay.HoverPreviewCloseDelay
	orchHintGraceDuration    = overlay.HoverPreviewCloseDelay
	orchRemovalDuration      = 150 * time.Millisecond
)

var (
	orchSnappyEase   = ui.CubicBezier(.22, 1, .36, 1)
	orchCheckoutIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M9 10l-5 5 5 5M4 15h10.5a5.5 5.5 0 0 0 0-11H11"/></svg>`))
)

type orchScrollAnchor struct {
	offset, viewportWidth float32
}

type orchRemovalMotion struct {
	started   time.Time
	successor string
	remaining int
}

func (m *orchRemovalMotion) unsettled(c *ui.Context, remaining int, instant bool) float32 {
	if m.started.IsZero() {
		return 0
	}
	elapsed := c.Now().Sub(m.started)
	if instant || m.remaining != remaining || elapsed >= orchRemovalDuration {
		*m = orchRemovalMotion{}
		return 0
	}
	c.AnimationFrame()
	return 1 - ui.EaseOut(float32(max(elapsed, 0))/float32(orchRemovalDuration))
}

type orchPreviewState struct {
	shownID       string
	lastBlock     composercore.TurnBlock
	lastTurnIdx   int
	lastHint      orchActionHint
	hintGrace     overlay.LeaveGrace
	lastTargetX   float32
	hasTargetX    bool
	open          bool
	leaveGrace    overlay.LeaveGrace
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

// QueuedAttachment describes an attachment carried by a draft or queued turn.
// File and PastedSnippet expose native payloads adopted by EnqueueSubmission.
type QueuedAttachment struct {
	ID       string
	Kind     string // "image", "file", "paste", or "ref"
	Name     string
	Subtitle string
	content  any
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
	*d = orchDragState{insertIndex: -1}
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
			Content:  a.content,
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
			content:  a.Content,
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
	checkedOut := s.orchestration.IsCheckedOut(blockID)
	if checkedOut {
		stashed = s.orchestration.Checkout.StashedDraft
	}
	removed, ok := s.orchestration.Remove(blockID)
	if !ok {
		return TurnBlock{}, false
	}
	delete(s.orchSelectedIDs, blockID)
	if checkedOut {
		s.restoreDraftAfterCheckout(stashed)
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
	if s.orchestration.IsCheckedOut(blockID) {
		return true
	}
	if s.orchestrationFiles != nil && s.orchestrationFiles.PendingAsync() {
		return false
	}
	current := s.captureDraftSnapshot(!s.HasActiveCheckout())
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
	if s == nil || s.orchestration.Checkout == nil ||
		(s.orchestrationFiles != nil && s.orchestrationFiles.PendingAsync()) {
		return false
	}
	edited := s.captureDraftSnapshot(false)
	restored, ok := s.orchestration.CommitCheckout(edited)
	if !ok {
		return false
	}
	s.restoreDraftAfterCheckout(restored)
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
	s.restoreDraftAfterCheckout(restored)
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
	checkedOut := s.HasActiveCheckout()
	stashed := s.orchestration.Clear()
	s.orchMoreOpen = false
	s.orchSelectedIDs = nil
	s.orchFocusID = ""
	s.orchPreview = orchPreviewState{}
	s.orchRemoval = orchRemovalMotion{}
	s.orchScrollAnchor = orchScrollAnchor{}
	s.orchDrag.resetAll()
	if checkedOut {
		s.restoreDraftAfterCheckout(stashed)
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
	tok theme.Tokens,
	palette composerPalette,
	inCard bool,
	reduced bool,
) {
	if state == nil {
		return
	}
	railH := orchRailHeightGhost
	if inCard {
		railH = orchRailHeightCard
	}
	blocks := state.orchestration.Blocks
	d := &state.orchDrag
	moving := state.orchRemoval.unsettled(c, len(blocks), reduced || !o.Orchestration.Enabled || o.Disabled || d.lifted)
	if !o.Orchestration.Enabled || len(blocks) == 0 {
		state.orchMoreOpen = false
		state.orchFocusID = ""
		state.orchPreview = orchPreviewState{}
		state.orchScrollAnchor = orchScrollAnchor{}
		d.resetActive()
		if moving > 0 {
			// Collapse the last rail's space along with its contribution to the
			// parent layout's gap or outside inset.
			c.Key("orchestration-exit")
			if inCard {
				ui.Box(c).Height(railH*moving).Margin(0, 0, -composerCardGap*(1-moving), 0)
			} else {
				ui.Box(c).Height((railH + orchRailOutsideGap) * moving)
			}
		}
		return
	}

	firstMoving := len(blocks)
	if moving > 0 && state.orchRemoval.successor != "" {
		if idx := state.orchestration.IndexOf(state.orchRemoval.successor); idx >= 0 {
			firstMoving = idx
		}
	}

	var rail ui.Element
	var trackEl ui.Element
	pillEls := make([]ui.Element, len(blocks))
	hoveredIdx := -1
	pointerOwnsPreview := false
	var hoveredHint orchActionHint

	buildRail := func() {
		c.Key("orchestration-rail")
		rail = ui.Row(c).FillWidth().MinWidth(0).Height(railH).AlignItems(ui.Center).Gap(6)
		if inCard {
			rail.Padding(0, 8, 0, 10).Radius(theme.NestedRadius(composerCardRadius, 4)).
				Background(tok.Surface.Inset).
				Border(orchRailBorder, tok.Border.Subtle)
		} else if o.TopTray != nil {
			rail.Padding(0, 8, 0, 8).Radius(theme.RadiusCard)
		} else {
			rail.Padding(0, 12, 0, 12).Margin(0, 0, orchRailOutsideGap, 0).Radius(theme.RadiusCard)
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
			const ghostOpacity = .92
			rail.Opacity(ghostOpacity + (1-ghostOpacity)*awakeT)
			// Keep the rail's content inset constant as its edge fades in.
			rail.Border(orchRailBorder, theme.ScaleAlpha(tok.Border.Subtle, awakeT))
			if awakeT > 0.01 {
				bg := theme.ScaleAlpha(tok.Surface.Base, awakeT)
				rail.Background(neutralFace(tok, bg))
			}
		}

		rail.Children(func() {
			// Leading label + calm neutral turns/messages summary pill
			c.Key("orch-label")
			ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(5).Padding(0, 6, 0, 0).Children(func() {
				ui.Text(c, i18n.Text(c, "composerOrchLabel", nil)).
					FontSize(theme.FontCaption).FontWeight(600).TextColor(tok.Text.Muted).SingleLine().Shrink(0)

				summary := i18n.Text(c, "composerOrchSummary", map[string]any{
					"turns":    state.orchestration.TurnCount(),
					"messages": state.orchestration.MessageCount(),
				})
				// Count changes must leave the start of the scroll track in place.
				ui.Row(c).Size(orchSummaryWidth, 18).Padding(0, 5).Radius(theme.RadiusPill).AlignItems(ui.Center).Justify(ui.Center).
					Background(tok.Surface.Subtle).Shrink(0).Children(func() {
					ui.Text(c, summary).FontSize(theme.FontMicro).FontWeight(500).FontFeatures("tnum").LineHeight(1).TextColor(tok.Text.Muted).
						MinWidth(0).Shrink(1).SingleLine().Ellipsis("…")
				})
			})

			// Subtle vertical divider
			ui.Box(c).Size(1, 14).Background(tok.Border.Subtle).Shrink(0).AccessHidden(true)

			// Horizontally scrollable single-row block track (strictly constant height!)
			c.Key("orch-scroll")
			scrollView := ui.ScrollHorizontal(c).Grow(1).MinWidth(0).Height(railH).Scrollbars(false).TrackScroll(&state.orchScroll)
			maskDockEdges(c, scrollView, state.orchScroll, tok)
			anchor := &state.orchScrollAnchor
			if anchor.offset > 0 && (!scrollView.Hovered() || d.lifted || o.Disabled || o.ReadOnly ||
				state.orchScroll.X != anchor.offset || scrollView.LayoutBounds().W != anchor.viewportWidth) {
				*anchor = orchScrollAnchor{}
			}
			scrollView.Children(func() {
				c.Key("orch-track")
				track := ui.Row(c).Height(railH).AlignItems(ui.Center).Gap(orchTrackGap).Padding(0, orchTrackInset).Disabled(o.Disabled)
				trackEl = track
				if anchor.offset > 0 {
					// Clamping the offset after a removal can put the preceding
					// block under the pointer. Keep the viewport's current reach
					// until the user leaves it or scrolls.
					track.MinWidth(anchor.offset + anchor.viewportWidth)
				}

				turnIdx := 0
				track.Children(func() {
					for i, blk := range blocks {
						if i > 0 {
							c.Key(fmt.Sprintf("orch-sep-%d", i))
							ui.Icon(c, forwardChevron(c.Direction())).Size(orchSeparatorWidth, orchSeparatorWidth).
								TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
						}

						isBarrier := blk.Kind == composercore.TurnBlockBarrier
						if !isBarrier {
							turnIdx++
						}
						curTurnIdx := turnIdx

						c.Key("orch-blk-" + blk.ID)
						var settle float32
						if i >= firstMoving {
							settle = moving
						}
						pill, actionHint := renderOrchBlockPill(c, state, o, blk, i, len(blocks), curTurnIdx, tok, palette, d, reduced, settle, i == firstMoving)
						pillEls[i] = pill
						underPointer := pill.Hovered()
						if !d.lifted && (underPointer || (!pointerOwnsPreview && pill.FocusWithin() && pill.InView())) {
							hoveredIdx = i
							hoveredHint = actionHint
							pointerOwnsPreview = underPointer
						}
					}
					if moving > 0 {
						// The unused tail slot folds away without reserving scroll space.
						const slotPitch = orchPillWidth + orchSeparatorWidth + 2*orchTrackGap
						c.Key("orch-removal-tail")
						ui.Box(c).Absolute().Start(orchTrackInset+float32(len(blocks))*slotPitch).
							Top((railH-orchPillHeight)/2).Size(orchPillWidth, orchPillHeight).
							Radius(theme.RadiusControl).Background(neutralFace(tok, tok.Surface.Raised)).Border(orchPillBorder, tok.Border.Subtle).
							Scale(.94+.06*moving, .92+.08*moving).Opacity(.6 * moving).IgnoreInput(true).AccessHidden(true)
					}
				})

				// Draw vertical accent insertion indicator during drag reorder
				if d.lifted && d.mergeTarget == "" && d.insertIndex >= 0 && len(d.slots) == len(blocks) {
					accent := tok.Action.InlineText
					x := orchInsertionX(d.slots, d.insertIndex, c.Direction() == ui.RightToLeft)
					track.DrawOver(func(p *ui.Painter, r ui.Rect) {
						lineX := r.X + x
						p.Fill(ui.Rect{X: lineX - 1, Y: r.Y + 3, W: 2, H: r.H - 6}, accent, 1)
					})
				}
			})

			// Trailing ··· batch range-merge / overview popover button
			renderOrchMoreButton(c, state, o, tok, palette)
		})
	}

	if !inCard && o.TopTray != nil {
		// Match WorkingBar's 12-DIP horizontal inset via outer padding so the 3-layer stack aligns symmetrically.
		c.Key("orchestration-rail-inset")
		ui.Box(c).FillWidth().MinWidth(0).Padding(0, 12, orchRailOutsideGap, 12).Children(buildRail)
	} else {
		buildRail()
	}
	state.orchFocusID = ""

	// Update shared morphing hover preview lens (grace-bridged across gaps, smooth horizontal glide)
	stepOrchHoverPreview(c, state, rail, pillEls, blocks, hoveredIdx, hoveredHint, o, tok, reduced)

	// Step native horizontal drag-reorder & block-on-block drag-merge
	stepOrchDrag(c, state, o, trackEl, pillEls, blocks, reduced)
}

type orchActionHint struct {
	icon         *ui.SVG
	label        string
	tone         theme.Tone
	underPointer bool
}

func renderOrchBlockPill(
	c *ui.Context,
	state *State,
	o Options,
	blk composercore.TurnBlock,
	blockIdx, totalBlocks int,
	turnIdx int,
	tok theme.Tokens,
	palette composerPalette,
	d *orchDragState,
	reduced bool,
	settle float32,
	replacement bool,
) (ui.Element, orchActionHint) {
	isBarrier := blk.Kind == composercore.TurnBlockBarrier
	isMerged := !isBarrier && len(blk.Messages) > 1
	isCheckedOut := state.orchestration.IsCheckedOut(blk.ID)
	attCount := blockAttachmentCount(blk)
	var activeHint orchActionHint

	pillAccLabel := blk.ShortLabel(24)
	if isBarrier {
		pillAccLabel = blk.Label + " · " + i18n.Text(c, "composerOrchBarrierBadge", nil)
	} else {
		pillAccLabel = fmt.Sprintf("#%d %s", turnIdx, pillAccLabel)
	}

	pill := ui.Row(c).Size(orchPillWidth, orchPillHeight).Padding(0, orchPillInset).Radius(theme.RadiusControl).
		AlignItems(ui.Center).Shrink(0).Role(ui.RoleGroup).Label(pillAccLabel)
	if !o.Disabled {
		pill.Focusable()
		if state.orchFocusID == blk.ID {
			pill.Focus()
		}
	}
	if !o.Disabled && !o.ReadOnly && !isCheckedOut {
		pill.Cursor(ui.CursorPointer)
	}
	if pill.Focused() && !o.Disabled && !o.ReadOnly {
		if !isBarrier && !isCheckedOut {
			checkout := func() {
				if state.CheckoutBlock(blk.ID) && o.Orchestration.OnChange != nil {
					o.Orchestration.OnChange()
				}
			}
			pill.OnShortcut(0, ui.KeyEnter, checkout).OnShortcut(0, ui.KeySpace, checkout)
		}
		move := func(insertIdx int) {
			if state.ReorderBlock(blk.ID, insertIdx) && o.Orchestration.OnChange != nil {
				o.Orchestration.OnChange()
			}
		}
		previous, next := ui.KeyLeft, ui.KeyRight
		if c.Direction() == ui.RightToLeft {
			previous, next = next, previous
		}
		if blockIdx > 0 {
			pill.OnShortcut(ui.Alt, previous, func() { move(blockIdx - 1) })
		}
		if blockIdx+1 < totalBlocks {
			pill.OnShortcut(ui.Alt, next, func() { move(blockIdx + 2) })
		}
	}
	focusWithin := pill.FocusWithin()
	underPointer := pill.Hovered()
	hovered := !d.lifted && (underPointer || focusWithin)

	// Restrained neutral foundation palette: prefixes (+2, ⚡ /compact) carry
	// structural meaning without noisy permanent blue/yellow background washes.
	baseBg, baseBorder, textCol := tok.Surface.Raised, tok.Border.Subtle, tok.Text.Primary
	if isCheckedOut {
		baseBg, baseBorder, textCol = tok.Selection.Surface, tok.Selection.Border, tok.Selection.Text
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

	hoverBg, hoverBorder := tok.Surface.Hover, tok.Border.Strong
	if isCheckedOut {
		hoverBg, hoverBorder = tok.Selection.SurfaceHover, tok.Selection.Border
	}
	bg := baseBg.Mix(hoverBg, hoverT)
	borderCol := baseBorder.Mix(hoverBorder, hoverT)

	// Visual drag states (transient semantic feedback only while dragging)
	isDraggingSelf := d.lifted && d.pressID == blk.ID
	if isDraggingSelf {
		tok.Shadow.Floating.Apply(pill.ZIndex(10).Opacity(.90))
		borderCol = tok.Selection.Border
	} else if d.lifted && d.mergeTarget == blk.ID {
		if d.mergeAllowed {
			bg = tok.Selection.Surface
			borderCol = tok.Selection.Border
		} else {
			bg = tok.Status.Danger.Surface
			borderCol = tok.Status.Danger.Border
		}
	}

	pill.Background(neutralFace(tok, bg)).Border(orchPillBorder, borderCol)

	// Crisp stacked-card offset cue for merged multi-message turns. Uses an
	// explicit clipped offset perimeter instead of .Shadow() so OLED Pure Black
	// stays strictly zero-shadow and zero gray elevation fill while remaining
	// crisp across Light, Dark, OLED, High Contrast, and RTL.
	if isMerged && !isDraggingSelf {
		stackEdge := tok.Border.Subtle
		if isCheckedOut || (d.lifted && d.mergeTarget == blk.ID) {
			stackEdge = borderCol
		}
		rtl := c.Direction() == ui.RightToLeft
		pill.DrawOver(func(p *ui.Painter, r ui.Rect) {
			paintOrchMergedStack(p, r, tok, stackEdge, rtl)
		})
	}

	canAct := !o.Disabled && !o.ReadOnly
	openTarget := float32(0)
	if hovered && canAct {
		openTarget = 1
	}
	expandT := openTarget
	if !reduced && !(replacement && hovered) {
		expandT = pill.AnimateTo("orch-act-open", openTarget, ui.Animation{Duration: 140 * time.Millisecond, Ease: orchSnappyEase})
	} else {
		pill.Jump("orch-act-open", openTarget)
	}
	pill.Children(func() {
		content := ui.Row(c.Key("content")).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(4).Children(func() {
			switch {
			case isCheckedOut:
				ui.Icon(c, icons.Pencil()).Size(11, 11).TextColor(textCol).Shrink(0).AccessHidden(true)
				label := i18n.Text(c, "composerOrchEditingPill", map[string]any{"index": turnIdx})
				ui.Text(c, label).FontSize(theme.FontCaption).FontWeight(600).TextColor(textCol).
					MinWidth(0).Shrink(1).SingleLine().Ellipsis("…")
			case isBarrier:
				ui.Icon(c, icons.Zap()).Size(11, 11).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
				ui.Text(c, blk.ShortLabel(0)).
					FontSize(theme.FontCaption).FontWeight(600).TextColor(textCol).
					MinWidth(0).Shrink(1).SingleLine().Ellipsis("…")
			default:
				// Neutral turn number badge
				ui.Row(c).Size(16, 16).Radius(theme.RadiusSmall).Background(tok.Surface.Subtle).
					AlignItems(ui.Center).Justify(ui.Center).Shrink(0).Children(func() {
					ui.Text(c, fmt.Sprintf("%d", turnIdx)).FontSize(theme.FontMicro).FontWeight(600).FontFeatures("tnum").LineHeight(1).TextColor(tok.Text.Muted).SingleLine()
				})

				label := blk.ShortLabel(0)
				if label == "" {
					label = "…"
				}
				ui.Text(c, label).FontSize(theme.FontCaption).FontWeight(500).TextColor(textCol).
					MinWidth(0).Shrink(1).SingleLine().Ellipsis("…")

				if attCount > 0 {
					ui.Row(c).AlignItems(ui.Center).Gap(2).Shrink(0).Children(func() {
						ui.Icon(c, icons.Paperclip()).Size(10, 10).TextColor(tok.Text.Muted).AccessHidden(true)
						ui.Text(c, fmt.Sprintf("%d", attCount)).FontSize(theme.FontMicro).FontWeight(600).FontFeatures("tnum").TextColor(tok.Text.Muted).SingleLine()
					})
				}

				if isMerged {
					ui.Row(c).Height(16).Padding(0, 4).Radius(theme.RadiusSmall).Background(tok.Surface.Subtle).
						AlignItems(ui.Center).Justify(ui.Center).Shrink(0).Children(func() {
						ui.Text(c, fmt.Sprintf("+%d", len(blk.Messages))).
							FontSize(theme.FontMicro).FontWeight(600).FontFeatures("tnum").LineHeight(1).TextColor(tok.Text.Muted).SingleLine()
					})
				}
			}
		})
		// Only the content glides. The pill and its native action hit targets
		// take their new slot immediately, including during rapid deletion.
		shift := 6 * settle
		rtl := c.Direction() == ui.RightToLeft
		if shift > 0 {
			dx := shift
			if rtl {
				dx = -dx
			}
			content.Translate(dx, 0).Opacity(1 - .55*settle)
		}

		if canAct {
			// Keep the hovered slot actionable while the replacement tray fades in.
			if !hovered && expandT <= 0.01 {
				return
			}
			// The tray overlays the title so the resting block can use its full width.
			tray := ui.Row(c.Key("actions")).Absolute().Start(0).End(0).Top(0).Bottom(0).
				Padding(0, orchPillInset).AlignItems(ui.Center).Justify(ui.End).Gap(orchMicroBtnGap).
				PassThrough().Opacity(expandT).Disabled(!hovered)
			actionCount := 0
			tray.Children(func() {
				action := func(key string, icon *ui.SVG, label string, tone theme.Tone, onClick func()) {
					actionCount++
					renderOrchMicroAction(c, tok, key+blk.ID, icon, label, tone, &activeHint, onClick)
				}
				if isCheckedOut {
					action("cancel-", icons.CornerUpLeft(),
						i18n.Text(c, "composerOrchCancelCheckout", nil), tok.Status.Info, func() {
							if state.CancelCheckout() && o.Orchestration.OnChange != nil {
								o.Orchestration.OnChange()
							}
						})
					return
				}
				if o.Status != StatusSubmitting {
					steerLabel, steerTone := "composerOrchSteer", tok.Status.Info
					if isBarrier {
						steerLabel, steerTone = "composerOrchSteerBarrier", tok.Status.Warning
					}
					action("steer-", icons.Zap(),
						i18n.Text(c, steerLabel, nil), steerTone, func() {
							if popped, ok := state.SteerBlock(blk.ID); ok {
								if o.Orchestration.OnSteer != nil {
									o.Orchestration.OnSteer(popped)
								}
								if o.Orchestration.OnChange != nil {
									o.Orchestration.OnChange()
								}
							}
						})
				}
				if !isBarrier {
					neutralAction := tok.Status.Neutral
					neutralAction.SurfaceHover = tok.Surface.Pressed
					neutralAction.Text = tok.Text.Primary
					action("edit-", orchCheckoutIcon,
						i18n.Text(c, "composerOrchCheckout", nil), neutralAction, func() {
							if state.CheckoutBlock(blk.ID) && o.Orchestration.OnChange != nil {
								o.Orchestration.OnChange()
							}
						})
					if isMerged {
						action("split-", icons.Ungroup(),
							i18n.Text(c, "composerOrchSplit", nil), neutralAction, func() {
								if state.SplitBlock(blk.ID) && o.Orchestration.OnChange != nil {
									o.Orchestration.OnChange()
								}
							})
					}
				}
				action("rm-", icons.X(),
					i18n.Text(c, "composerOrchRemove", nil), tok.Status.Danger, func() {
						idx := state.orchestration.IndexOf(blk.ID)
						if _, ok := state.RemoveBlock(blk.ID); !ok {
							return
						}
						remaining := state.orchestration.Blocks
						if underPointer && state.orchScroll.X > 0 {
							state.orchScrollAnchor = orchScrollAnchor{
								offset: state.orchScroll.X, viewportWidth: state.orchScroll.Bounds(c).W,
							}
						}
						if !reduced {
							motion := orchRemovalMotion{started: c.Now(), remaining: len(remaining)}
							if idx < len(remaining) {
								motion.successor = remaining[idx].ID
							}
							state.orchRemoval = motion
						}
						if focusWithin {
							if len(remaining) == 0 {
								state.pendingFocusEditor = true
							} else {
								state.orchFocusID = remaining[min(idx, len(remaining)-1)].ID
							}
						}
						if o.Orchestration.OnChange != nil {
							o.Orchestration.OnChange()
						}
					})
			})
			if expandT > 0 {
				// Fade the last few DIPs of the visible title, then clear
				// only the content underneath the rendered buttons.
				const contentWidth = orchPillWidth - 2*(orchPillInset+orchPillBorder)
				const fadeWidth float32 = 6
				actionWidth := float32(actionCount)*(orchMicroBtnSize+orchMicroBtnGap) - orchMicroBtnGap
				edge := contentWidth - actionWidth - shift
				angle := float32(90)
				if rtl {
					angle = 270
				}
				opaque := tok.Text.Primary
				opaque.A = 255
				content.MaskLinearGradient(ui.LinearGradient{
					From:  opaque,
					To:    opaque.Alpha(1 - expandT),
					Angle: angle,
					Start: (edge - fadeWidth) / contentWidth,
					End:   edge / contentWidth,
				})
			}
		}
	})

	return pill, activeHint
}

func renderOrchMicroAction(
	c *ui.Context,
	tok theme.Tokens,
	key string,
	icon *ui.SVG,
	label string,
	tone theme.Tone,
	activeHint *orchActionHint,
	onClick func(),
) {
	c.Key(key)
	// Intentionally omit native .Tooltip(label): the block already shows a unified
	// floating hover preview card above this pill, so a second native tooltip would
	// overlap underneath it. Instead, hovered/focused micro-action labels surface
	// cleanly in the preview card's footer while .Label(label) preserves a11y.
	b := ui.ButtonBase(c).Size(orchMicroBtnSize, orchMicroBtnSize).Radius(theme.RadiusSmall).Shrink(0).
		AlignItems(ui.Center).Justify(ui.Center).
		Label(label).KeepFocus()
	underPointer := b.Hovered() || b.Pressed()
	hot := underPointer || b.Focused()
	iconColor := tok.Text.Muted
	if hot {
		b.Background(tone.SurfaceHover)
		iconColor = tone.Text
		if activeHint != nil && (underPointer || !activeHint.underPointer) {
			*activeHint = orchActionHint{icon: icon, label: label, tone: tone, underPointer: underPointer}
		}
	}
	oledControl(tok, b, false, false)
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
	tok theme.Tokens,
	reduced bool,
) {
	pv := &state.orchPreview
	if c.WindowHidden() || o.Disabled || rail.IsDisabled() || !rail.InView() {
		*pv = orchPreviewState{}
		return
	}
	now := c.Now()
	blocked := state.orchDrag.lifted || state.orchMoreOpen

	if blocked {
		pv.open = false
		pv.leaveGrace.Reset()
		pv.hintGrace.Reset()
		pv.shownID = ""
		pv.hasTargetX = false
		return
	}

	winW, _ := c.Size()
	panelW := min(orchHoverPreviewWidth, max(200, winW-32))

	wantOpen := false
	if hoveredIdx >= 0 && hoveredIdx < len(blocks) {
		blk := blocks[hoveredIdx]
		sameBlock := pv.shownID == blk.ID
		pv.shownID = blk.ID
		pv.lastBlock = blk
		pv.lastTurnIdx = turnNumberAt(blocks, hoveredIdx)
		pv.leaveGrace.Reset()
		pv.open = true
		wantOpen = true

		// Bridge the 2px gap between adjacent micro-action icons inside the same
		// pill so the bottom-right status badge switches cleanly without flashing
		// back to the turn badge mid-sweep.
		if !sameBlock {
			pv.lastHint = hoveredHint
			pv.hintGrace.Reset()
		} else if hoveredHint.label != "" {
			pv.lastHint = hoveredHint
			pv.hintGrace.Reset()
		} else if pv.lastHint.label != "" {
			if !pv.hintGrace.Hold(c, now, orchHintGraceDuration) {
				pv.lastHint = orchActionHint{}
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
			pv.leaveGrace.Reset()
			pv.hintGrace.Reset()
			pv.lastHint = orchActionHint{}
			pv.shownID = ""
		} else if pv.leaveGrace.Hold(c, now, orchPreviewGraceDuration) {
			wantOpen = true
			pv.lastHint = orchActionHint{}
			pv.hintGrace.Reset()
		} else {
			pv.open = false
			pv.hintGrace.Reset()
			pv.lastHint = orchActionHint{}
		}
	}

	if !pv.hasTargetX || pv.shownID == "" {
		return
	}

	renderOrchHoverPreviewOverlay(c, rail, pv, panelW, wantOpen, o, tok, reduced)
}

// renderOrchHoverPreviewOverlay shows a single persistent, read-only floating
// info lens above the rail using IgnoreInput(true), gliding horizontally as the
// cursor moves between pills instead of snapping or blinking across gaps.
func renderOrchHoverPreviewOverlay(
	c *ui.Context,
	rail ui.Element,
	pv *orchPreviewState,
	panelW float32,
	wantOpen bool,
	o Options,
	tok theme.Tokens,
	reduced bool,
) {
	var anchor ui.Element
	rail.Children(func() {
		// A native attachment follows the rail's visibility even when a hidden
		// route still executes its Children.
		anchor = ui.Box(c.Key("orch-preview-anchor")).Absolute().Width(0).
			Top(-orchRailBorder).Bottom(-orchRailBorder).AccessHidden(true).PassThrough()
		glidedX := pv.lastTargetX
		if reduced || pv.prevContentID == "" {
			anchor.Jump("orch-pv-x", glidedX)
		} else {
			glidedX = anchor.AnimateTo("orch-pv-x", glidedX, ui.Animation{Duration: 165 * time.Millisecond, Ease: orchSnappyEase})
		}
		x, _, ok := rail.WindowToLocal(glidedX, rail.Bounds().Y)
		if ok {
			anchor.Left(x - orchRailBorder)
		}
	})

	overlay.Owner(c, pv).Children(func() {
		c.Key("orch-preview-panel")
		panel := ui.Column(c).Absolute().IgnoreInput(true).Role(ui.RoleTooltip).
			Width(panelW).Padding(10, 12).Gap(6).Clip()
		tok.ApplyFloating(panel, o.Appearance)

		// Fade + gentle 3px rise on enter/exit
		targetAlpha := float32(0)
		if wantOpen {
			targetAlpha = 1
		}
		alpha := targetAlpha
		if !reduced {
			dur := 115 * time.Millisecond
			ease := ui.EaseOut
			if !wantOpen {
				dur = overlay.ExitDuration
				ease = ui.EaseIn
			}
			alpha = panel.AnimateTo("orch-pv-alpha", targetAlpha, ui.Animation{Duration: dur, Ease: ease})
		} else {
			panel.Jump("orch-pv-alpha", targetAlpha)
		}
		if alpha <= 0.01 && !wantOpen {
			pv.shownID = ""
			pv.prevContentID = ""
			panel.Hidden(true)
			return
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

		gap := 8 + (1-alpha)*4
		panel.Opacity(alpha).AttachEdgeMargin(12)
		if rail.Bounds().Y >= 140 {
			panel.AttachTo(anchor, ui.AnchorTopLeft, ui.AnchorBottomLeft).Margin(0, 0, gap, 0)
		} else {
			panel.AttachTo(anchor, ui.AnchorBottomLeft, ui.AnchorTopLeft).Margin(gap, 0, 0, 0)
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
					ui.Text(c, desc).FontSize(theme.FontCaption).LineHeight(1.45).TextColor(tok.Text.Primary).FillWidth().MinWidth(0)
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
								ui.Box(c).Grow(1).Height(1).Background(tok.Border.Subtle).AccessHidden(true)
								ui.Row(c).AlignItems(ui.Center).Gap(3).Shrink(0).Children(func() {
									ui.Icon(c, icons.Link2()).Size(10, 10).TextColor(tok.Text.Muted).AccessHidden(true)
									ui.Text(c, i18n.Text(c, "composerOrchMergedSeam", nil)).
										FontSize(theme.FontMicro).TextColor(tok.Text.Muted).SingleLine()
								})
								ui.Box(c).Grow(1).Height(1).Background(tok.Border.Subtle).AccessHidden(true)
							})
						}
						if strings.TrimSpace(msg.Text) != "" {
							ui.Text(c, msg.Text).FontSize(theme.FontLabel).LineHeight(1.45).TextColor(tok.Text.Primary).
								FillWidth().MinWidth(0).MaxLines(4).Ellipsis("…")
						}
						if len(msg.Attachments) > 0 {
							ui.Row(c).FillWidth().Wrap().Gap(4).Margin(2, 0, 0, 0).Children(func() {
								for _, att := range msg.Attachments {
									renderOrchPreviewAttachmentPill(c, tok, att)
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
					BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Subtle).
					AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
					ui.Text(c, footerTitle).
						FontSize(theme.FontCaption).FontWeight(500).TextColor(tok.Text.Muted).SingleLine().Ellipsis("…").Shrink(1).MinWidth(0)
					if actionHint.label != "" {
						renderOrchBadge(c, actionHint.icon, actionHint.label, actionHint.tone)
					} else {
						renderOrchBadge(c, nil, defaultBadge, tok.Status.Neutral)
					}
				})
			})
		})
	})
}

func paintOrchMergedStack(p *ui.Painter, r ui.Rect, tok theme.Tokens, stackEdge ui.Color, rtl bool) {
	if p == nil || r.W <= 0 || r.H <= 0 || stackEdge.A == 0 {
		return
	}
	const offset float32 = 2
	// On OLED Pure Black, exclude a 1-DIP strip along the logical trailing and
	// bottom edges of the front pill so the back outline's rounded corners
	// never bridge across the 1-DIP true-black separating channel.
	gap := float32(0)
	if tok.Mode == theme.AppearanceBlack {
		gap = 1
	}
	dx := offset
	trailClip := ui.Rect{X: r.X + r.W + gap, Y: r.Y, W: offset + 1 - gap, H: r.H + offset + 1}
	bottomClip := ui.Rect{X: r.X, Y: r.Y + r.H + gap, W: r.W + gap, H: offset + 1 - gap}
	if rtl {
		dx = -offset
		trailClip = ui.Rect{X: r.X - offset - 1, Y: r.Y, W: offset + 1 - gap, H: r.H + offset + 1}
		bottomClip = ui.Rect{X: r.X - gap, Y: r.Y + r.H + gap, W: r.W + gap, H: offset + 1 - gap}
	}
	back := ui.Rect{X: r.X + dx, Y: r.Y + offset, W: r.W, H: r.H}
	paint := func() {
		if tok.Mode != theme.AppearanceBlack {
			p.Fill(back, tok.Surface.Base, theme.RadiusControl)
		}
		p.Stroke(back, stackEdge, theme.RadiusControl, orchPillBorder)
	}
	p.Clip(trailClip, 0, paint)
	p.Clip(bottomClip, 0, paint)
}

func renderOrchBadge(c *ui.Context, icon *ui.SVG, text string, tone theme.Tone) {
	row := ui.Row(c).Height(18).Padding(0, 7).Radius(theme.RadiusPill).Background(tone.Surface).
		AlignItems(ui.Center).Shrink(0)
	if icon != nil {
		row.Gap(4)
	}
	row.Children(func() {
		if icon != nil {
			ui.Icon(c, icon).Size(10, 10).TextColor(tone.Text).Shrink(0).AccessHidden(true)
		}
		ui.Text(c, text).FontSize(theme.FontMicro).FontWeight(600).LineHeight(1).TextColor(tone.Text).SingleLine()
	})
}

func renderOrchPreviewAttachmentPill(c *ui.Context, tok theme.Tokens, att composercore.QueuedAttachment) {
	icon := icons.FileText()
	if att.Kind == "image" {
		icon = icons.Image()
	} else if att.Kind == "ref" {
		icon = icons.AtSign()
	}
	ui.Row(c).Height(20).Padding(0, 6).Gap(4).Radius(theme.RadiusSmall).
		Background(neutralFace(tok, tok.Surface.Hover)).Border(1, tok.Border.Subtle).AlignItems(ui.Center).Shrink(0).Children(func() {
		ui.Icon(c, icon).Size(10.5, 10.5).TextColor(tok.Text.Muted).AccessHidden(true)
		ui.Text(c, att.Name).FontSize(theme.FontMicro).TextColor(tok.Text.Primary).SingleLine()
	})
}

func renderOrchMoreButton(c *ui.Context, state *State, o Options, tok theme.Tokens, palette composerPalette) {
	if o.Disabled || o.ReadOnly {
		state.orchMoreOpen = false
		state.orchSelectedIDs = nil
	}
	c.Key("orch-more-btn")
	tip := i18n.Text(c, "composerOrchMore", nil)
	btn := ui.ButtonBase(c).Height(orchPillHeight).Padding(0, 6).Radius(theme.RadiusControl).Shrink(0).
		AlignItems(ui.Center).Justify(ui.Center).
		Label(tip).Tooltip(tip).HasPopup(ui.PopupDialog).Expanded(state.orchMoreOpen).
		Disabled(o.Disabled || o.ReadOnly).
		Border(1, tok.Border.Control).Background(tok.Action.Secondary).KeepFocus()
	if btn.Hovered() || state.orchMoreOpen {
		btn.Background(neutralFace(tok, tok.Surface.Hover)).Border(1, tok.Border.Strong)
	}
	oledControl(tok, btn, true, state.orchMoreOpen)
	btn.Children(func() {
		ui.Icon(c, icons.Ellipsis()).Size(13, 13).TextColor(tok.Text.Muted).AccessHidden(true)
	})
	available := func() bool {
		return !o.Disabled && !o.ReadOnly && !btn.IsDisabled() && btn.InView() && !c.WindowHidden()
	}
	btn.OnClick(func() {
		if available() {
			state.orchMoreOpen = !state.orchMoreOpen
		}
	})

	act := overlay.WatchAnchor(c, btn, &state.orchMoreOpen, nil)
	if act == nil {
		btn.Expanded(false)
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
				FontSize(theme.FontCaption).FontWeight(600).TextColor(tok.Text.Muted).SingleLine()
			ui.Text(c, i18n.Text(c, "composerOrchSelectedCount", map[string]any{"count": selectedCount})).
				FontSize(theme.FontCaption).FontWeight(600).FontFeatures("tnum").TextColor(tok.Action.InlineText).SingleLine()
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
			if isBarrier {
				barrierLabel := blk.Label + " · " + i18n.Text(c, "composerOrchBarrierBadge", nil)
				row := ui.Row(c).FillWidth().MinWidth(0).Padding(5, 7).Radius(theme.RadiusControl).Gap(7).
					AlignItems(ui.Center).Border(1, ui.Transparent).Label(barrierLabel).Disabled(true)
				row.Children(func() {
					ui.Icon(c, icons.Zap()).Size(12, 12).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
					ui.Text(c, barrierLabel).
						FontSize(theme.FontCaption).TextColor(tok.Text.Muted).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
				})
				continue
			}

			shortText := blk.ShortLabel(28)
			rowLabel := fmt.Sprintf("#%d %s", curTurnIdx, shortText)
			row := ui.CheckboxBase(c, &checked).FillWidth().MinWidth(0).Padding(5, 7).Radius(theme.RadiusControl).Gap(7).
				AlignItems(ui.Center).Border(1, ui.Transparent).Label(rowLabel).Disabled(!available() || isCheckedOut).KeepFocus()
			if checked {
				row.Background(tok.Selection.SurfaceHover).Border(1, tok.Selection.Border)
			} else if row.Hovered() && !isCheckedOut {
				row.Background(neutralFace(tok, tok.Surface.Hover))
			}
			if row.Focused() {
				row.Border(1, tok.Focus.Ring)
			}

			oledControl(tok, row, false, false)
			row.Children(func() {
				// Checkbox indicator
				boxBg, boxBorder, checkInk := scopeCheckColors(tok, checked)
				ui.Row(c).Size(14, 14).Radius(theme.RadiusSmall).Background(boxBg).Border(1, boxBorder).
					AlignItems(ui.Center).Justify(ui.Center).Shrink(0).Children(func() {
					if checked {
						ui.Icon(c, icons.Check()).Size(10, 10).TextColor(checkInk).AccessHidden(true)
					}
				})

				ui.Text(c, fmt.Sprintf("#%d", curTurnIdx)).FontSize(theme.FontMicro).FontWeight(700).FontFeatures("tnum").TextColor(tok.Text.Muted).Shrink(0)
				ui.Text(c, shortText).
					FontSize(theme.FontCaption).TextColor(tok.Text.Primary).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")

				atts := blockAttachmentCount(blk)
				ui.Row(c).AlignItems(ui.Center).Gap(4).Shrink(0).Children(func() {
					ui.Text(c, i18n.Text(c, "composerOrchMsgCount", map[string]any{"count": len(blk.Messages)})).
						FontSize(theme.FontMicro).FontFeatures("tnum").TextColor(tok.Text.Muted).SingleLine()
					if atts > 0 {
						ui.Text(c, "·").FontSize(theme.FontMicro).TextColor(tok.Text.Muted).SingleLine()
						ui.Row(c).AlignItems(ui.Center).Gap(2).Children(func() {
							ui.Icon(c, icons.Paperclip()).Size(10, 10).TextColor(tok.Text.Muted).AccessHidden(true)
							ui.Text(c, fmt.Sprintf("%d", atts)).FontSize(theme.FontMicro).FontFeatures("tnum").TextColor(tok.Text.Muted).SingleLine()
						})
					}
				})
			})
			row.OnClick(func() {
				if !available() || !act() || state.orchestration.IsCheckedOut(blkID) {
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
		ui.Box(c).FillWidth().Height(1).Background(tok.Border.Subtle).Margin(2, 0).AccessHidden(true)
		ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(6).Children(func() {
			c.Key("orch-clear-all")
			clr := ui.ButtonBase(c).Height(26).Padding(0, 9).Radius(theme.RadiusControl).
				Border(1, tok.Border.Base).AlignItems(ui.Center).Disabled(!available()).KeepFocus()
			if clr.Hovered() {
				clr.Background(tok.Action.DangerSurfaceHover).Border(1, tok.Action.DangerBorder)
			}
			oledControl(tok, clr, true, false)
			clr.Children(func() {
				ui.Text(c, i18n.Text(c, "composerOrchClearAll", nil)).FontSize(theme.FontCaption).FontWeight(500).TextColor(tok.Status.Danger.Text).SingleLine()
			})
			clr.OnClick(func() {
				if !available() || !act() {
					return
				}
				state.ClearOrchestration()
				if o.Orchestration.OnChange != nil {
					o.Orchestration.OnChange()
				}
			})

			c.Key("orch-merge-sel")
			mergeBtn := ui.ButtonBase(c).Height(26).Padding(0, 10).Radius(theme.RadiusControl).
				Background(tok.Action.Primary).AlignItems(ui.Center).Disabled(!available() || selectedCount < 2).KeepFocus()
			if selectedCount < 2 {
				mergeBtn.Opacity(.45)
			}
			oledControl(tok, mergeBtn, true, false)
			mergeBtn.Children(func() {
				ui.Text(c, i18n.Text(c, "composerOrchMergeSelected", nil)).
					FontSize(theme.FontCaption).FontWeight(600).TextColor(actionText(tok)).SingleLine()
			})
			mergeBtn.OnClick(func() {
				if !available() || !act() {
					return
				}
				var ids []string
				for _, blk := range state.orchestration.Blocks {
					if state.orchSelectedIDs[blk.ID] {
						ids = append(ids, blk.ID)
					}
				}
				if len(ids) < 2 {
					return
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

func orchInsertionX(slots []orchSlotRect, index int, rtl bool) float32 {
	start := func(slot orchSlotRect) float32 {
		if rtl {
			return slot.x + slot.w
		}
		return slot.x
	}
	end := func(slot orchSlotRect) float32 {
		if rtl {
			return slot.x
		}
		return slot.x + slot.w
	}
	direction := float32(1)
	if rtl {
		direction = -1
	}
	switch {
	case index == 0:
		return start(slots[0]) - 3*direction
	case index == len(slots):
		return end(slots[index-1]) + 2*direction
	default:
		return (end(slots[index-1]) + start(slots[index])) / 2
	}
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
	if o.Disabled || o.ReadOnly || len(blocks) < 2 || !track.Valid() || track.IsDisabled() || !track.InView() {
		if d.pressID != "" || d.lifted {
			d.resetActive()
		}
		return
	}

	rtl := c.Direction() == ui.RightToLeft
	captureSlots := func() []orchSlotRect {
		// Use the same local coordinate space as PointerPosition and DrawOver.
		out := make([]orchSlotRect, len(blocks))
		for i, blk := range blocks {
			br := pills[i].LayoutBounds()
			left, y := pills[i].LocalToWindow(0, br.H/2)
			right, rightY := pills[i].LocalToWindow(br.W, br.H/2)
			x1, _, ok1 := track.WindowToLocal(left, y)
			x2, _, ok2 := track.WindowToLocal(right, rightY)
			if !ok1 || !ok2 || !(x2 > x1) {
				return nil
			}
			out[i] = orchSlotRect{id: blk.ID, x: x1, w: x2 - x1}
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
			midpoint := sl.x + sl.w/2
			if (!rtl && ptrRelX < midpoint) || (rtl && ptrRelX > midpoint) {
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
						state.orchMoreOpen = false
					}
				}
				if d.lifted && len(d.slots) == len(blocks) {
					ptrX, _, _ := track.PointerPosition()
					d.visualX = ptrX - d.grabOffsetX
					evaluateDropTarget(cur, ptrX)
					shift := d.visualX - d.slots[cur].x
					if reduced {
						pills[cur].Translate(shift, 0)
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
		d.rawDX = dx
		d.lifted = false
		d.canceled = false
		break
	}
}

// renderCheckoutBanner renders the ultra-slim in-place checkout banner inside
// the top of the composer card whenever a queued block is checked out for
// editing, showing auto-stash status plus shortcut-aware Save and Esc Cancel triggers.
func renderCheckoutBanner(c *ui.Context, state *State, o Options, tok theme.Tokens, narrow bool) {
	if !state.HasActiveCheckout() {
		return
	}
	turnPos := state.checkoutTurnPosition()
	titleCol := tok.Selection.Text
	title := i18n.Text(c, "composerOrchEditingBanner", map[string]any{"index": turnPos})
	stashedHint := i18n.Text(c, "composerOrchStashedHint", nil)
	cancelText := i18n.Text(c, "composerOrchCancelBtn", nil)
	if narrow {
		cancelText = i18n.Text(c, "composerOrchCancelShortBtn", nil)
	}
	saveText := checkoutCommitLabel(c, o.SubmitShortcut, narrow)
	saveFullTip := checkoutCommitLabel(c, o.SubmitShortcut, false)

	c.Key("orch-checkout-banner")
	banner := ui.Row(c).FillWidth().MinWidth(0).Height(26).Padding(0, 8).Radius(theme.RadiusControl).Gap(6).
		Background(tok.Selection.Surface).Border(1, tok.Selection.Border).
		AlignItems(ui.Center).Justify(ui.SpaceBetween)
	if narrow && state.HasStashedDraft() {
		banner.Tooltip(title + " · " + stashedHint)
	}
	banner.Children(func() {
		ui.Row(c).MinWidth(0).Shrink(1).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Icon(c, icons.Pencil()).Size(12, 12).TextColor(titleCol).Shrink(0).AccessHidden(true)
			ui.Text(c, title).FontSize(theme.FontCaption).FontWeight(600).TextColor(titleCol).SingleLine().MinWidth(0).Shrink(1).Ellipsis("…")
			if state.HasStashedDraft() && !narrow {
				ui.Row(c).Height(18).Padding(0, 6).Radius(theme.RadiusPill).Background(tok.Surface.Base).
					Border(1, tok.Selection.Border).AlignItems(ui.Center).Shrink(0).Children(func() {
					ui.Text(c, stashedHint).
						FontSize(theme.FontMicro).FontWeight(500).LineHeight(1).TextColor(tok.Text.Muted).SingleLine()
				})
			}
		})

		ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(5).Children(func() {
			c.Key("checkout-cancel-btn")
			cancelBtn := ui.ButtonBase(c).Height(20).Padding(0, 7).Radius(theme.RadiusSmall).
				Background(tok.Action.Secondary).Border(1, tok.Border.Control).AlignItems(ui.Center).
				Label(i18n.Text(c, "composerOrchCancelBtn", nil)).Disabled(o.Disabled || o.ReadOnly).KeepFocus()
			if narrow {
				cancelBtn.Tooltip(i18n.Text(c, "composerOrchCancelBtn", nil))
			}
			if cancelBtn.Hovered() {
				cancelBtn.Background(neutralFace(tok, tok.Surface.Hover))
			}
			oledControl(tok, cancelBtn, true, false)
			cancelBtn.Children(func() {
				ui.Text(c, cancelText).
					FontSize(theme.FontMicro).FontWeight(500).TextColor(tok.Text.Muted).SingleLine()
			})
			cancelBtn.OnClick(func() {
				if state.CancelCheckout() && o.Orchestration.OnChange != nil {
					o.Orchestration.OnChange()
				}
			})

			c.Key("checkout-commit-btn")
			saveBtn := ui.ButtonBase(c).Height(20).Padding(0, 8).Radius(theme.RadiusSmall).
				Background(tok.Selection.Surface).Border(1, tok.Selection.Border).AlignItems(ui.Center).
				Label(saveFullTip).Disabled(o.Disabled || o.ReadOnly || composerAttachmentsPreparing(o, state.orchestrationFiles)).KeepFocus()
			if narrow {
				saveBtn.Tooltip(saveFullTip)
			}
			if saveBtn.Hovered() {
				saveBtn.Background(tok.Selection.SurfaceHover)
			}
			oledControl(tok, saveBtn, true, false)
			saveBtn.Children(func() {
				ui.Text(c, saveText).
					FontSize(theme.FontMicro).FontWeight(600).TextColor(titleCol).SingleLine()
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
