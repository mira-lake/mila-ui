package composer

import (
	"fmt"
	"math"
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
	orchRailHeightGhost    float32 = 28
	orchRailHeightCard     float32 = 38
	orchRailOutsideGap     float32 = 4
	orchRailBorder         float32 = 1
	orchPillHeight         float32 = 24
	orchPillWidth          float32 = 136
	orchPillWidthNarrow    float32 = 114
	orchPillInset          float32 = 6
	orchPillBorder         float32 = 1
	orchTrackInset         float32 = 4
	orchTrackGap           float32 = 4
	orchSeparatorWidth     float32 = 10
	orchSummaryWidth       float32 = 84
	orchSummaryWidthNarrow float32 = 62
	orchMicroBtnSize       float32 = 18
	orchMicroBtnGap        float32 = 2
	orchDragThreshold      float32 = 5
	orchPopoverWidth       float32 = 320

	orchRemovalDuration = 150 * time.Millisecond
)

var orchCheckoutIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M9 10l-5 5 5 5M4 15h10.5a5.5 5.5 0 0 0 0-11H11"/></svg>`))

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

// OrchestrationOptions configures the visual block orchestration rail,
// master pause/resume toggle, work batch progress cards, in-place checkout
// with automatic draft stashing, and opposite-mode follow-up shortcuts.
type OrchestrationOptions struct {
	Enabled   bool
	Placement OrchestrationPlacement
	// Paused holds the caller-owned master pause state of the orchestration
	// queue. While paused, the rail highlights in warning styling and the
	// leftmost control switches to an amber resume button.
	Paused bool
	// HasInFlightWork reports that background work is still running even when
	// the queue has no blocks yet, keeping the master pause toggle reachable.
	HasInFlightWork bool
	// HideBatchCards omits TurnBlockBatch cards from the visual rail while
	// keeping them intact in State.
	HideBatchCards bool

	// OnPausedChange is called when the user clicks the leftmost master
	// pause/resume toggle with the requested next paused state. When non-nil
	// (or when Paused is true), the toggle is shown at the start of the rail.
	OnPausedChange func(paused bool)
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
	pressID        string
	rawDX          float32
	grabOffsetX    float32
	visualX        float32
	lifted         bool
	canceled       bool
	slots          []orchSlotRect
	mergeTarget    string
	mergeAllowed   bool
	insertIndex    int
	insertActive   bool
	insertBeforeID string
	insertAfterID  string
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
	d.insertActive = false
	d.insertBeforeID = ""
	d.insertAfterID = ""
}

func (d *orchDragState) resetAll() {
	*d = orchDragState{insertIndex: -1}
}

func (s *State) checkoutTurnPosition() int {
	if s == nil || s.orchestration.Checkout == nil {
		return 0
	}
	pos := 0
	for _, b := range s.orchestration.Blocks {
		if b.Kind == composercore.TurnBlockMessage && b.Source == composercore.TurnSourceUser {
			pos++
			if b.ID == s.orchestration.Checkout.BlockID {
				return pos
			}
		}
	}
	return 0
}

// renderOrchestrationRail renders the single-row horizontal visual block rail
// either above TopTray (default ghost rail) or inside the top edge
// of the composer card.
func renderOrchestrationRail(
	c *ui.Context,
	state *State,
	o Options,
	tok theme.Tokens,
	palette composerPalette,
	inCard bool,
	inCardPadX float32,
	narrow bool,
	reduced bool,
) {
	if state == nil {
		return
	}
	railH := orchRailHeightGhost
	if inCard {
		railH = orchRailHeightCard
	}
	allBlocks := state.orchestration.Blocks
	blocks := allBlocks
	if o.Orchestration.HideBatchCards && len(allBlocks) > 0 {
		filtered := make([]composercore.TurnBlock, 0, len(allBlocks))
		for _, blk := range allBlocks {
			if blk.Kind != composercore.TurnBlockBatch {
				filtered = append(filtered, blk)
			}
		}
		blocks = filtered
	}
	showPauseToggle := o.Orchestration.OnPausedChange != nil || o.Orchestration.Paused
	showEmptyRail := showPauseToggle && (o.Orchestration.Paused || o.Orchestration.HasInFlightWork)
	d := &state.orchDrag
	moving := state.orchRemoval.unsettled(c, len(blocks), reduced || !o.Orchestration.Enabled || o.Disabled || d.lifted)
	if !o.Orchestration.Enabled || (len(blocks) == 0 && !showEmptyRail) {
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
				ui.Box(c).Height(railH * moving)
			} else {
				ui.Box(c).Height((railH + orchRailOutsideGap) * moving)
			}
		}
		return
	}

	firstMoving := len(blocks)
	if moving > 0 && state.orchRemoval.successor != "" {
		for idx, blk := range blocks {
			if blk.ID == state.orchRemoval.successor {
				firstMoving = idx
				break
			}
		}
	}

	var rail ui.Element
	var trackEl ui.Element
	pillEls := make([]ui.Element, len(blocks))
	var previewTarget orchPreviewTarget
	paused := o.Orchestration.Paused
	pillW := orchPillWidth
	if narrow {
		pillW = orchPillWidthNarrow
	}

	buildRail := func() {
		c.Key("orchestration-rail")
		rail = ui.Row(c).FillWidth().MinWidth(0).Height(railH).AlignItems(ui.Center).Gap(6)
		if inCard {
			// Edge-to-edge integrated top header shelf with a single full-width
			// bottom hairline inside the card border.
			rail.Padding(4, inCardPadX, 5, inCardPadX).BorderWidth(0, 0, orchRailBorder, 0).BorderColor(tok.Border.Subtle)
		} else if o.TopTray != nil {
			rail.Padding(0, 8, 0, 8).Radius(theme.RadiusCard)
		} else {
			rail.Padding(0, 12, 0, 12).Margin(0, 0, orchRailOutsideGap, 0).Radius(theme.RadiusCard)
		}

		awake := inCard || paused || rail.Hovered() || rail.FocusWithin() || d.lifted || state.orchMoreOpen || state.HasActiveCheckout()
		if paused {
			if inCard {
				rail.Opacity(1).BorderWidth(0, 0, orchRailBorder, 0).BorderColor(tok.Status.Warning.Border)
			} else {
				rail.Opacity(1).Border(orchRailBorder, tok.Status.Warning.Border).
					Background(neutralFace(tok, tok.Status.Warning.Surface))
			}
		} else if !inCard {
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
			if showPauseToggle {
				renderOrchPauseToggle(c, o, tok)
			}

			// Leading label + calm neutral turns/messages summary pill
			c.Key("orch-label")
			labelInk := tok.Text.Muted
			if paused {
				labelInk = tok.Status.Warning.Text
			}
			labelKey := "composerOrchLabel"
			if paused {
				labelKey = "composerOrchPausedLabel"
			}
			labelText := i18n.Text(c, labelKey, nil)
			showLabelText := !narrow || len(blocks) == 0 || paused
			labelPadEnd := float32(6)
			if narrow {
				labelPadEnd = 0
			}
			ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(5).Padding(0, labelPadEnd, 0, 0).Children(func() {
				if showLabelText {
					ui.Text(c, labelText).
						FontSize(theme.FontCaption).FontWeight(600).TextColor(labelInk).SingleLine().Shrink(0)
				}

				if len(blocks) > 0 {
					batches := state.orchestration.BatchCount()
					var summary string
					if batches > 0 && !o.Orchestration.HideBatchCards {
						summary = i18n.Text(c, "composerOrchSummaryWithBatches", map[string]any{
							"turns":   state.orchestration.TurnCount(),
							"batches": batches,
						})
					} else {
						summary = i18n.Text(c, "composerOrchSummary", map[string]any{
							"turns":    state.orchestration.TurnCount(),
							"messages": state.orchestration.MessageCount(),
						})
					}
					pillBg, pillInk := tok.Surface.Subtle, tok.Text.Muted
					if paused {
						pillBg, pillInk = neutralFace(tok, tok.Surface.Base), tok.Status.Warning.Text
					}
					// Count changes must leave the start of the scroll track in place.
					summaryW := orchSummaryWidth
					if narrow {
						summaryW = orchSummaryWidthNarrow
					}
					pill := ui.Row(c).Size(summaryW, 18).Padding(0, 5).Radius(theme.RadiusPill).AlignItems(ui.Center).Justify(ui.Center).
						Background(pillBg).Shrink(0)
					if !showLabelText {
						pill.Tooltip(labelText)
					}
					if paused {
						pill.Border(1, tok.Status.Warning.Border)
					}
					pill.Children(func() {
						ui.Text(c, summary).FontSize(theme.FontMicro).FontWeight(500).FontFeatures("tnum").LineHeight(1).TextColor(pillInk).
							MinWidth(0).Shrink(1).SingleLine().Ellipsis("…")
					})
				}
			})

			// Subtle vertical divider
			divCol := tok.Border.Subtle
			if paused {
				divCol = tok.Status.Warning.Border
			}
			ui.Box(c).Size(1, 14).Background(divCol).Shrink(0).AccessHidden(true)

			if len(blocks) == 0 {
				emptyKey := "composerOrchInFlightEmpty"
				if paused {
					emptyKey = "composerOrchPausedEmpty"
				}
				ui.Text(c, i18n.Text(c, emptyKey, nil)).
					FontSize(theme.FontCaption).TextColor(labelInk).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
				return
			}

			// Horizontally scrollable single-row block track (strictly constant height!)
			trackH := orchRailHeightGhost
			c.Key("orch-scroll")
			scrollView := ui.ScrollHorizontal(c).Grow(1).MinWidth(0).Height(trackH).Scrollbars(false).TrackScroll(&state.orchScroll)
			maskDockEdges(c, scrollView, state.orchScroll, tok)
			anchor := &state.orchScrollAnchor
			if anchor.offset > 0 && (!scrollView.Hovered() || d.lifted || o.Disabled || o.ReadOnly ||
				state.orchScroll.X != anchor.offset || scrollView.LayoutBounds().W != anchor.viewportWidth) {
				*anchor = orchScrollAnchor{}
			}
			scrollView.Children(func() {
				c.Key("orch-track")
				track := ui.Row(c).Height(trackH).AlignItems(ui.Center).Gap(orchTrackGap).Padding(0, orchTrackInset).Disabled(o.Disabled)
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

						if blk.Kind == composercore.TurnBlockMessage && blk.Source == composercore.TurnSourceUser {
							turnIdx++
						}
						curTurnIdx := turnIdx

						c.Key("orch-blk-" + blk.ID)
						var settle float32
						if i >= firstMoving {
							settle = moving
						}
						pill, actionHint := renderOrchBlockPill(c, state, o, blk, blocks, i, curTurnIdx, pillW, tok, palette, d, reduced, settle, i == firstMoving)
						pillEls[i] = pill
						previewTarget.consider(pill, blk, curTurnIdx, actionHint)
					}
					if moving > 0 {
						// The unused tail slot folds away without reserving scroll space.
						slotPitch := pillW + orchSeparatorWidth + 2*orchTrackGap
						c.Key("orch-removal-tail")
						ui.Box(c).Absolute().Start(orchTrackInset+float32(len(blocks))*slotPitch).
							Top((trackH-orchPillHeight)/2).Size(pillW, orchPillHeight).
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

	renderOrchPreview(c, state, rail, blocks, previewTarget, o, tok, reduced)

	// Step native horizontal drag-reorder & block-on-block drag-merge
	stepOrchDrag(c, state, o, trackEl, pillEls, blocks, reduced)
}

func renderOrchPauseToggle(c *ui.Context, o Options, tok theme.Tokens) {
	paused := o.Orchestration.Paused
	tipKey := "composerOrchPauseToggle"
	icon := icons.Pause()
	if paused {
		tipKey = "composerOrchResumeToggle"
		icon = icons.Play()
	}
	tip := i18n.Text(c, tipKey, nil)
	disabled := o.Disabled || o.ReadOnly || o.Orchestration.OnPausedChange == nil

	c.Key("orch-pause-toggle")
	btn := ui.ButtonBase(c).Size(22, orchPillHeight).Radius(theme.RadiusControl).Shrink(0).
		AlignItems(ui.Center).Justify(ui.Center).
		Label(tip).Tooltip(tip).AccessSelected(paused).Disabled(disabled).KeepFocus()
	ink := tok.Text.Muted
	if paused {
		bg := tok.Status.Warning.Surface
		if !disabled && btn.Hovered() {
			bg = tok.Status.Warning.SurfaceHover
		}
		btn.Background(bg).Border(1, tok.Status.Warning.Border)
		ink = tok.Status.Warning.Text
		oledToneControl(tok, btn, tok.Status.Warning)
	} else {
		bg, edge := tok.Action.Secondary, tok.Border.Control
		if !disabled && btn.Hovered() {
			bg, edge = neutralFace(tok, tok.Surface.Hover), tok.Border.Strong
			ink = tok.Text.Primary
		}
		btn.Background(bg).Border(1, edge)
		oledControl(tok, btn, true, false)
	}
	if !disabled {
		btn.Cursor(ui.CursorPointer)
	}
	btn.Children(func() {
		ui.Icon(c, icon).Size(11, 11).TextColor(ink).AccessHidden(true)
	})
	if !disabled {
		btn.OnClick(func() {
			o.Orchestration.OnPausedChange(!paused)
		})
	}
}

func formatBatchFraction(bp composercore.BatchProgress) string {
	return fmt.Sprintf("%d/%d", bp.Completed, bp.Total)
}

func batchPillTone(tok theme.Tokens, bp composercore.BatchProgress) (icon *ui.SVG, tone theme.Tone, silent bool) {
	switch bp.Status {
	case composercore.BatchReady:
		return icons.Check(), tok.Status.Success, false
	case composercore.BatchAttention:
		if bp.Failed > 0 {
			return icons.CircleAlert(), tok.Status.Danger, false
		}
		return icons.CircleAlert(), tok.Status.Warning, false
	default:
		return icons.Layers(), tok.Status.Neutral, true
	}
}

func renderOrchBlockPill(
	c *ui.Context,
	state *State,
	o Options,
	blk composercore.TurnBlock,
	visibleBlocks []composercore.TurnBlock,
	blockIdx int,
	turnIdx int,
	pillW float32,
	tok theme.Tokens,
	palette composerPalette,
	d *orchDragState,
	reduced bool,
	settle float32,
	replacement bool,
) (ui.Element, orchActionHint) {
	isBarrier := blk.Kind == composercore.TurnBlockBarrier
	isBatch := blk.Kind == composercore.TurnBlockBatch
	isCallback := blk.Kind == composercore.TurnBlockMessage && blk.Source == composercore.TurnSourceAgentCallback
	isSystem := blk.IsSystemManaged()
	isMerged := blk.Kind == composercore.TurnBlockMessage && len(blk.Messages) > 1
	isCheckedOut := state.orchestration.IsCheckedOut(blk.ID)
	attCount := blockAttachmentCount(blk)
	var batchProg composercore.BatchProgress
	if blk.Batch != nil {
		batchProg = *blk.Batch
	}
	isSilentBatch := isBatch && batchProg.Status == composercore.BatchSilent
	var activeHint orchActionHint

	pillAccLabel := blk.ShortLabel(24)
	switch {
	case isBarrier:
		pillAccLabel = blk.Label + " · " + i18n.Text(c, "composerOrchBarrierBadge", nil)
	case isBatch:
		if pillAccLabel == "" {
			pillAccLabel = i18n.Text(c, "composerOrchBatchDefaultLabel", nil)
		}
		pillAccLabel = fmt.Sprintf("%s · %s", pillAccLabel, formatBatchFraction(batchProg))
	case isCallback:
		pillAccLabel = i18n.Text(c, "composerOrchCallbackBadge", nil) + " · " + pillAccLabel
	default:
		pillAccLabel = fmt.Sprintf("#%d %s", turnIdx, pillAccLabel)
	}

	pill := ui.Row(c).Size(pillW, orchPillHeight).Padding(0, orchPillInset).Radius(theme.RadiusControl).
		AlignItems(ui.Center).Shrink(0).Role(ui.RoleGroup).Label(pillAccLabel)
	if !o.Disabled {
		pill.Focusable()
		if state.orchFocusID == blk.ID {
			pill.Focus()
		}
	}
	if !o.Disabled && !o.ReadOnly && !isCheckedOut && !isSilentBatch && !isCallback {
		pill.Cursor(ui.CursorPointer)
	}
	if pill.Focused() && !o.Disabled && !o.ReadOnly {
		if !isBarrier && !isSystem && !isCheckedOut {
			checkout := func() {
				if state.CheckoutBlock(blk.ID) && o.Orchestration.OnChange != nil {
					o.Orchestration.OnChange()
				}
			}
			pill.OnShortcut(0, ui.KeyEnter, checkout).OnShortcut(0, ui.KeySpace, checkout)
		}
		moveVisible := func(visInsert int) {
			insertIdx := len(state.orchestration.Blocks)
			if visInsert < len(visibleBlocks) {
				if realIdx := state.orchestration.IndexOf(visibleBlocks[visInsert].ID); realIdx >= 0 {
					insertIdx = realIdx
				}
			}
			if state.ReorderBlock(blk.ID, insertIdx) && o.Orchestration.OnChange != nil {
				o.Orchestration.OnChange()
			}
		}
		previous, next := ui.KeyLeft, ui.KeyRight
		if c.Direction() == ui.RightToLeft {
			previous, next = next, previous
		}
		if blockIdx > 0 {
			pill.OnShortcut(ui.Alt, previous, func() { moveVisible(blockIdx - 1) })
		}
		if blockIdx+1 < len(visibleBlocks) {
			pill.OnShortcut(ui.Alt, next, func() { moveVisible(blockIdx + 2) })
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
	} else if isBatch {
		_, bTone, silent := batchPillTone(tok, batchProg)
		if silent {
			baseBg, baseBorder, textCol = tok.Surface.Subtle, tok.Border.Subtle, tok.Text.Muted
		} else {
			baseBg, baseBorder, textCol = tok.Surface.Raised, bTone.Border, tok.Text.Primary
		}
	} else if isCallback {
		baseBg, baseBorder, textCol = tok.Surface.Subtle, tok.Status.Info.Border, tok.Text.Primary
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
	} else if isBatch && !isSilentBatch {
		_, bTone, _ := batchPillTone(tok, batchProg)
		hoverBorder = bTone.Mark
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

	canAct := !o.Disabled && !o.ReadOnly && !isSilentBatch && !isCallback
	openTarget := float32(0)
	if hovered && canAct {
		openTarget = 1
	}
	expandT := openTarget
	if !reduced && !(replacement && hovered) {
		expandT = pill.AnimateTo("orch-act-open", openTarget, ui.Animation{Duration: 140 * time.Millisecond, Ease: overlay.EnterEase})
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
			case isBatch:
				bIcon, bTone, silent := batchPillTone(tok, batchProg)
				iconCol := bTone.Text
				if silent {
					iconCol = tok.Text.Muted
				}
				ui.Icon(c, bIcon).Size(11, 11).TextColor(iconCol).Shrink(0).AccessHidden(true)
				label := blk.ShortLabel(0)
				if label == "" {
					label = i18n.Text(c, "composerOrchBatchDefaultLabel", nil)
				}
				ui.Text(c, label).FontSize(theme.FontCaption).FontWeight(500).TextColor(textCol).
					MinWidth(0).Shrink(1).SingleLine().Ellipsis("…")

				fracBg, fracInk := neutralFace(tok, tok.Surface.Base), tok.Text.Muted
				if !silent {
					fracBg, fracInk = neutralFace(tok, bTone.Surface), bTone.Text
				}
				fracPill := ui.Row(c).Height(16).Padding(0, 4).Radius(theme.RadiusSmall).Background(fracBg).
					AlignItems(ui.Center).Justify(ui.Center).Shrink(0)
				if tok.Mode == theme.AppearanceBlack && !silent {
					fracPill.Border(1, bTone.Border)
				}
				fracPill.Children(func() {
					ui.Text(c, formatBatchFraction(batchProg)).
						FontSize(theme.FontMicro).FontWeight(600).FontFeatures("tnum").LineHeight(1).TextColor(fracInk).SingleLine()
				})
			case isCallback:
				ui.Icon(c, icons.Bot()).Size(11, 11).TextColor(tok.Status.Info.Text).Shrink(0).AccessHidden(true)
				label := blk.ShortLabel(0)
				if label == "" {
					label = i18n.Text(c, "composerOrchCallbackBadge", nil)
				}
				ui.Text(c, label).FontSize(theme.FontCaption).FontWeight(500).TextColor(textCol).
					MinWidth(0).Shrink(1).SingleLine().Ellipsis("…")
				if isMerged {
					ui.Row(c).Height(16).Padding(0, 4).Radius(theme.RadiusSmall).Background(neutralFace(tok, tok.Status.Info.Surface)).
						AlignItems(ui.Center).Justify(ui.Center).Shrink(0).Children(func() {
						ui.Text(c, fmt.Sprintf("+%d", len(blk.Messages))).
							FontSize(theme.FontMicro).FontWeight(600).FontFeatures("tnum").LineHeight(1).TextColor(tok.Status.Info.Text).SingleLine()
					})
				}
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
				if o.Orchestration.OnSteer != nil && o.Status != StatusSubmitting && !isSilentBatch {
					steerLabel, steerTone := "composerOrchSteer", tok.Status.Info
					if isBarrier {
						steerLabel, steerTone = "composerOrchSteerBarrier", tok.Status.Warning
					} else if isBatch {
						steerLabel = "composerOrchSteerBatch"
						_, steerTone, _ = batchPillTone(tok, batchProg)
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
				if !isBarrier && !isSystem {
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
				if !isSystem {
					action("rm-", icons.X(),
						i18n.Text(c, "composerOrchRemove", nil), tok.Status.Danger, func() {
							if _, ok := state.RemoveBlock(blk.ID); !ok {
								return
							}
							remaining := state.orchestration.Blocks
							if o.Orchestration.HideBatchCards {
								filtered := make([]composercore.TurnBlock, 0, len(remaining))
								for _, candidate := range remaining {
									if candidate.Kind != composercore.TurnBlockBatch {
										filtered = append(filtered, candidate)
									}
								}
								remaining = filtered
							}
							if underPointer && state.orchScroll.X > 0 {
								state.orchScrollAnchor = orchScrollAnchor{
									offset: state.orchScroll.X, viewportWidth: state.orchScroll.Bounds(c).W,
								}
							}
							if !reduced {
								motion := orchRemovalMotion{started: c.Now(), remaining: len(remaining)}
								if blockIdx < len(remaining) {
									motion.successor = remaining[blockIdx].ID
								}
								state.orchRemoval = motion
							}
							if focusWithin {
								if len(remaining) == 0 {
									state.pendingFocusEditor = true
								} else {
									state.orchFocusID = remaining[min(blockIdx, len(remaining)-1)].ID
								}
							}
							if o.Orchestration.OnChange != nil {
								o.Orchestration.OnChange()
							}
						})
				}
			})
			if expandT > 0 && actionCount > 0 {
				// Fade the last few DIPs of the visible title, then clear
				// only the content underneath the rendered buttons.
				contentWidth := pillW - 2*(orchPillInset+orchPillBorder)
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

	winW, _ := c.Size()
	popW := orchPopoverWidth
	if winW > 24 {
		popW = min(popW, max(220, winW-24))
	}

	c.Key("orch-more-popover")
	surface.PopoverWith(c, btn, &state.orchMoreOpen, surface.PopoverOptions{
		Placement:  surface.PopoverAboveEnd,
		Width:      popW,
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
		userBlockCount := 0
		for _, blk := range state.orchestration.Blocks {
			isBarrier := blk.Kind == composercore.TurnBlockBarrier
			isBatch := blk.Kind == composercore.TurnBlockBatch
			if isBatch && o.Orchestration.HideBatchCards {
				continue
			}
			isCallback := blk.Kind == composercore.TurnBlockMessage && blk.Source == composercore.TurnSourceAgentCallback
			if !blk.IsSystemManaged() {
				userBlockCount++
			}
			if blk.Kind == composercore.TurnBlockMessage && blk.Source == composercore.TurnSourceUser {
				turnIdx++
			}
			curTurnIdx := turnIdx
			blkID := blk.ID
			isCheckedOut := state.orchestration.IsCheckedOut(blkID)
			checked := state.orchSelectedIDs[blkID]

			c.Key("orch-pop-row-" + blkID)
			if isBarrier {
				barrierLabel := blk.Label + " · " + i18n.Text(c, "composerOrchBarrierBadge", nil)
				ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(4).Children(func() {
					row := ui.Row(c).Grow(1).MinWidth(0).Padding(5, 7).Radius(theme.RadiusControl).Gap(7).
						AlignItems(ui.Center).Border(1, ui.Transparent).Label(barrierLabel)
					row.Children(func() {
						ui.Icon(c, icons.Zap()).Size(12, 12).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
						ui.Text(c, barrierLabel).
							FontSize(theme.FontCaption).TextColor(tok.Text.Muted).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
					})
					renderOrchPopoverRemoveButton(c, state, o, tok, blkID, barrierLabel, available(), act)
				})
				continue
			}
			if isBatch {
				bp := composercore.BatchProgress{}
				if blk.Batch != nil {
					bp = *blk.Batch
				}
				bIcon, bTone, silent := batchPillTone(tok, bp)
				bTitle := blk.ShortLabel(24)
				if bTitle == "" {
					bTitle = i18n.Text(c, "composerOrchBatchDefaultLabel", nil)
				}
				frac := formatBatchFraction(bp)
				iconInk := bTone.Text
				if silent {
					iconInk = tok.Text.Muted
				}
				sysTag := i18n.Text(c, "composerOrchSystemBadge", nil)
				row := ui.Row(c).FillWidth().MinWidth(0).Padding(5, 7).Radius(theme.RadiusControl).Gap(7).
					AlignItems(ui.Center).Border(1, ui.Transparent).Label(bTitle + " · " + frac + " · " + sysTag).Disabled(true)
				row.Children(func() {
					ui.Icon(c, bIcon).Size(12, 12).TextColor(iconInk).Shrink(0).AccessHidden(true)
					ui.Text(c, bTitle).
						FontSize(theme.FontCaption).TextColor(tok.Text.Secondary).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
					ui.Text(c, frac).
						FontSize(theme.FontMicro).FontWeight(600).FontFeatures("tnum").TextColor(iconInk).SingleLine().Shrink(0)
					ui.Icon(c, icons.Lock()).Size(10, 10).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
				})
				continue
			}
			if isCallback {
				cbTitle := blk.ShortLabel(26)
				cbBadge := i18n.Text(c, "composerOrchCallbackBadge", nil)
				row := ui.Row(c).FillWidth().MinWidth(0).Padding(5, 7).Radius(theme.RadiusControl).Gap(7).
					AlignItems(ui.Center).Border(1, ui.Transparent).Label(cbBadge + " · " + cbTitle).Disabled(true)
				row.Children(func() {
					ui.Icon(c, icons.Bot()).Size(12, 12).TextColor(tok.Status.Info.Text).Shrink(0).AccessHidden(true)
					ui.Text(c, cbTitle).
						FontSize(theme.FontCaption).TextColor(tok.Text.Secondary).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
					ui.Text(c, cbBadge).
						FontSize(theme.FontMicro).FontWeight(600).TextColor(tok.Status.Info.Text).SingleLine().Shrink(0)
					ui.Icon(c, icons.Lock()).Size(10, 10).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
				})
				continue
			}

			shortText := blk.ShortLabel(28)
			rowLabel := fmt.Sprintf("#%d %s", curTurnIdx, shortText)
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(4).Children(func() {
				c.Key("check")
				row := ui.CheckboxBase(c, &checked).Grow(1).MinWidth(0).Padding(5, 7).Radius(theme.RadiusControl).Gap(7).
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

				renderOrchPopoverRemoveButton(c, state, o, tok, blkID, rowLabel, available() && !isCheckedOut, act)
			})
		}

		// Footer actions
		ui.Box(c).FillWidth().Height(1).Background(tok.Border.Subtle).Margin(2, 0).AccessHidden(true)
		ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(6).Children(func() {
			c.Key("orch-clear-all")
			clr := ui.ButtonBase(c).Height(26).Padding(0, 9).Radius(theme.RadiusControl).
				Border(1, tok.Border.Base).AlignItems(ui.Center).Disabled(!available() || userBlockCount == 0).KeepFocus()
			if userBlockCount == 0 {
				clr.Opacity(.45)
			} else if clr.Hovered() {
				clr.Background(tok.Action.DangerSurfaceHover).Border(1, tok.Action.DangerBorder)
			}
			oledControl(tok, clr, true, false)
			clr.Children(func() {
				ui.Text(c, i18n.Text(c, "composerOrchClearAll", nil)).FontSize(theme.FontCaption).FontWeight(500).TextColor(tok.Status.Danger.Text).SingleLine()
			})
			clr.OnClick(func() {
				if !available() || !act() || userBlockCount == 0 {
					return
				}
				state.ClearUserOrchestration()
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

func renderOrchPopoverRemoveButton(
	c *ui.Context,
	state *State,
	o Options,
	tok theme.Tokens,
	blkID string,
	itemLabel string,
	enabled bool,
	act func() bool,
) {
	rmLabel := i18n.Text(c, "composerOrchRemoveItem", map[string]any{"label": itemLabel})
	c.Key("rm")
	btn := ui.ButtonBase(c).Size(22, 22).Radius(theme.RadiusSmall).Shrink(0).
		AlignItems(ui.Center).Justify(ui.Center).
		Label(rmLabel).Tooltip(rmLabel).Disabled(!enabled).KeepFocus()
	ink := tok.Text.Muted
	if !enabled {
		btn.Opacity(.4)
	} else {
		btn.Cursor(ui.CursorPointer)
		if btn.Hovered() || btn.Focused() || btn.Pressed() {
			btn.Background(tok.Status.Danger.SurfaceHover)
			ink = tok.Status.Danger.Text
		}
	}
	oledControl(tok, btn, false, false)
	btn.Children(func() {
		ui.Icon(c, icons.X()).Size(11, 11).TextColor(ink).AccessHidden(true)
	})
	if enabled {
		btn.OnClick(func() {
			if !act() || state.orchestration.IsCheckedOut(blkID) {
				return
			}
			if _, ok := state.RemoveBlock(blkID); ok {
				delete(state.orchSelectedIDs, blkID)
				if o.Orchestration.OnChange != nil {
					o.Orchestration.OnChange()
				}
			}
		})
	}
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

	slotsMatchVisible := func(slots []orchSlotRect) bool {
		if len(slots) != len(blocks) {
			return false
		}
		for i, sl := range slots {
			if sl.id != blocks[i].ID {
				return false
			}
		}
		return true
	}

	evaluateDropTarget := func(cur int, ptrRelX float32) {
		d.mergeTarget = ""
		d.mergeAllowed = false
		d.insertIndex = -1
		d.insertActive = false
		d.insertBeforeID = ""
		d.insertAfterID = ""
		if !slotsMatchVisible(d.slots) {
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
		// 2. Otherwise find the nearest insertion boundary -> REORDER anchored by stable neighbor IDs.
		insert := len(d.slots)
		for i, sl := range d.slots {
			midpoint := sl.x + sl.w/2
			if (!rtl && ptrRelX < midpoint) || (rtl && ptrRelX > midpoint) {
				insert = i
				break
			}
		}
		d.insertIndex = insert
		d.insertActive = true
		if insert < len(blocks) {
			d.insertBeforeID = blocks[insert].ID
		}
		if insert > 0 {
			d.insertAfterID = blocks[insert-1].ID
		}
	}

	if d.pressID != "" {
		cur := -1
		for i, blk := range blocks {
			if blk.ID == d.pressID {
				cur = i
				break
			}
		}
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
					if slotsMatchVisible(d.slots) {
						ptrX, _, _ := track.PointerPosition()
						grab := (ptrX - d.rawDX) - d.slots[cur].x
						d.grabOffsetX = max(0, min(grab, d.slots[cur].w))
						d.lifted = true
						state.orchMoreOpen = false
					}
				}
				if d.lifted {
					if !slotsMatchVisible(d.slots) {
						d.slots = captureSlots()
					}
					if slotsMatchVisible(d.slots) {
						ptrX, _, _ := track.PointerPosition()
						d.visualX = ptrX - d.grabOffsetX
						evaluateDropTarget(cur, ptrX)
						shift := d.visualX - d.slots[cur].x
						if reduced {
							pills[cur].Translate(shift, 0)
						} else {
							pills[cur].AnimatePose(ui.Pose{X: shift, Scale: 1.03}, ui.Animation{Duration: 40 * time.Millisecond})
						}
					} else {
						d.mergeTarget = ""
						d.mergeAllowed = false
						d.insertIndex = -1
						d.insertActive = false
						d.insertBeforeID = ""
						d.insertAfterID = ""
					}
				}
			}
		} else {
			wasLifted := d.lifted && !d.canceled && !sysCanceled
			srcID := d.pressID
			mergeTarget := d.mergeTarget
			insertActive := d.insertActive
			insertBeforeID := d.insertBeforeID
			insertAfterID := d.insertAfterID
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
				} else if insertActive {
					realInsert := -1
					switch {
					case insertBeforeID != "":
						if idx := state.orchestration.IndexOf(insertBeforeID); idx >= 0 {
							realInsert = idx
						}
					case insertAfterID != "":
						if idx := state.orchestration.IndexOf(insertAfterID); idx >= 0 {
							realInsert = idx + 1
						}
					default:
						realInsert = 0
					}
					if realInsert >= 0 && state.ReorderBlock(srcID, realInsert) && o.Orchestration.OnChange != nil {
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
				Label(saveFullTip).Disabled(o.Disabled || o.ReadOnly || composerAttachmentsPreparing(o, state.activeFiles)).KeepFocus()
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
		if blocks[i].Kind == composercore.TurnBlockMessage && blocks[i].Source == composercore.TurnSourceUser {
			n++
		}
	}
	return n
}
