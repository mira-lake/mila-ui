package composer

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	orchRailHeightGhost    float32 = 28
	orchRailHeightCard     float32 = 38
	orchRailOutsideGap     float32 = 4
	orchRailBorder         float32 = 1
	orchTrackInset         float32 = 4
	orchTrackGap           float32 = 4
	orchSeparatorWidth     float32 = 10
	orchSummaryWidth       float32 = 84
	orchSummaryWidthNarrow float32 = 62

	orchRemovalDuration = 150 * time.Millisecond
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
	motion.RequestContextFrame(c)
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
// with automatic draft stashing, and opposite-mode follow-up shortcuts. Outside
// checkout, Ctrl/Cmd+Enter (SubmitEnter) or Alt+Enter (SubmitModEnter) submits
// once with Steer from Queue, or Queue from Steer or Interrupt.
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
	// directly from a queued block's inline action button. SteerBlock has already
	// removed the supplied block from the queue.
	OnSteer func(TurnBlock)
	// OnChange is called after user-driven queue mutations (reorder, merge,
	// split, remove, checkout commit/cancel, or clear).
	OnChange func()
	// OnReject is called when the user attempts a disallowed drop merge (for
	// example across a /compact hard barrier). Merge validation reasons are same,
	// not_found, barrier, batch, system, checked_out and crosses_barrier.
	OnReject func(reason string)
}

// renderOrchestrationRail renders the single-row horizontal visual block rail
// either above TopTray (default ghost rail) or inside the top edge
// of the composer card.
func renderOrchestrationRail(
	c *ui.Context,
	state *State,
	o Options,
	tok theme.Tokens,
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
	var blocks []composercore.TurnBlock
	if o.Orchestration.Enabled {
		blocks = visibleOrchBlocks(state.orch.orchestration.Blocks, o.Orchestration.HideBatchCards)
	}
	showPauseToggle := o.Orchestration.OnPausedChange != nil || o.Orchestration.Paused
	showEmptyRail := showPauseToggle && (o.Orchestration.Paused || o.Orchestration.HasInFlightWork)
	d := &state.orch.orchDrag
	moving := state.orch.orchRemoval.unsettled(c, len(blocks), reduced || !o.Orchestration.Enabled || o.Disabled || d.lifted)
	if !o.Orchestration.Enabled || (len(blocks) == 0 && !showEmptyRail) {
		state.orch.orchMoreOpen = false
		state.orch.orchFocusID = ""
		state.orch.orchPreview = orchPreviewState{}
		state.orch.orchScrollAnchor = orchScrollAnchor{}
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
	if moving > 0 && state.orch.orchRemoval.successor != "" {
		for idx, blk := range blocks {
			if blk.ID == state.orch.orchRemoval.successor {
				firstMoving = idx
				break
			}
		}
	}

	var rail ui.Element
	var trackEl ui.Element
	pills := make([]ui.Element, len(blocks))
	var previewTarget orchPreviewTarget
	paused := o.Orchestration.Paused
	pillW := orchPillWidth
	if narrow {
		pillW = orchPillWidthNarrow
	}

	buildRail := func() {
		c.Key(state.key("orchestration-rail"))
		rail = ui.Row(c).FillWidth().MinWidth(0).Height(railH).AlignItems(ui.Center).Gap(6)
		if inCard {
			// Edge-to-edge integrated top header shelf with a single full-width
			// bottom hairline inside the card border.
			rail.Padding(4, inCardPadX, 5, inCardPadX).BorderWidth(0, 0, orchRailBorder, 0).BorderColor(tok.Border.Subtle)
		} else if o.TopTray != nil {
			rail.Padding(0, 8, 0, 8).Radius(tok.Radius.Card)
		} else {
			rail.Padding(0, 12, 0, 12).Margin(0, 0, orchRailOutsideGap, 0).Radius(tok.Radius.Card)
		}

		awake := inCard || paused || rail.Hovered() || rail.FocusWithin() || d.lifted || state.orch.orchMoreOpen || state.HasActiveCheckout()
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
						FontSize(tok.Typography.Caption).FontWeight(600).TextColor(labelInk).SingleLine().Shrink(0)
				}

				if len(blocks) > 0 {
					batches := state.orch.orchestration.BatchCount()
					var summary string
					if batches > 0 && !o.Orchestration.HideBatchCards {
						summary = i18n.Text(c, "composerOrchSummaryWithBatches", map[string]any{
							"turns":   state.orch.orchestration.TurnCount(),
							"batches": batches,
						})
					} else {
						summary = i18n.Text(c, "composerOrchSummary", map[string]any{
							"turns":    state.orch.orchestration.TurnCount(),
							"messages": state.orch.orchestration.MessageCount(),
						})
					}
					pillBg := tok.Surface.Subtle
					tagOpts := tag.Options{
						Tone:       tag.TagNeutral,
						Size:       tag.TagMicro,
						Pill:       true,
						Borderless: !paused,
					}
					if paused {
						pillBg = neutralFace(tok, tok.Surface.Base)
						tagOpts.Tone = tag.TagWarning
					}
					// Count changes must leave the start of the scroll track in place.
					summaryW := orchSummaryWidth
					if narrow {
						summaryW = orchSummaryWidthNarrow
					}
					pill := tag.Tag(c, summary, tagOpts).Size(summaryW, 18).Padding(0, 5).Justify(ui.Center).
						Background(pillBg).FontFeatures("tnum")
					if !showLabelText {
						pill.Tooltip(labelText)
					}
					if paused {
						pill.Border(1, tok.Status.Warning.Border)
					}
				}
			})

			rule := divider.Divider(c, divider.Options{Orientation: ui.Vertical, Length: 14, Decorative: true})
			if paused {
				rule.Background(tok.Status.Warning.Border)
			}

			if len(blocks) == 0 {
				emptyKey := "composerOrchInFlightEmpty"
				if paused {
					emptyKey = "composerOrchPausedEmpty"
				}
				ui.Text(c, i18n.Text(c, emptyKey, nil)).
					FontSize(tok.Typography.Caption).TextColor(labelInk).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
				return
			}

			// Horizontally scrollable single-row block track (strictly constant height!)
			trackH := orchRailHeightGhost
			c.Key("orch-scroll")
			scrollView := ui.ScrollHorizontal(c).Grow(1).MinWidth(0).Height(trackH).Scrollbars(false).TrackScroll(&state.orch.orchScroll)
			maskDockEdges(c, scrollView, state.orch.orchScroll, tok)
			anchor := &state.orch.orchScrollAnchor
			if anchor.offset > 0 && (!scrollView.Hovered() || d.lifted || o.Disabled || o.ReadOnly ||
				state.orch.orchScroll.X != anchor.offset || scrollView.LayoutBounds().W != anchor.viewportWidth) {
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

						c.Key("orch-blk-" + keyPart(blk.ID))
						var settle float32
						if i >= firstMoving {
							settle = moving
						}
						pill, actionHint := renderOrchBlockPill(c, state, o, blk, blocks, i, turnIdx, pillW, tok, reduced, settle, i == firstMoving)
						pills[i] = pill
						previewTarget.consider(pill, blk, turnIdx, actionHint)
					}
					if moving > 0 {
						// The unused tail slot folds away without reserving scroll space.
						slotPitch := pillW + orchSeparatorWidth + 2*orchTrackGap
						c.Key("orch-removal-tail")
						ui.Box(c).Absolute().Start(orchTrackInset+float32(len(blocks))*slotPitch).
							Top((trackH-orchPillHeight)/2).Size(pillW, orchPillHeight).
							Radius(tok.Radius.Control).Background(neutralFace(tok, tok.Surface.Raised)).Border(orchPillBorder, tok.Border.Subtle).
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
			renderOrchMoreButton(c, state, o, tok)
		})
	}

	if !inCard && o.TopTray != nil {
		// Match WorkingBar's 12-DIP horizontal inset via outer padding so the 3-layer stack aligns symmetrically.
		c.Key("orchestration-rail-inset")
		ui.Box(c).FillWidth().MinWidth(0).Padding(0, 12, orchRailOutsideGap, 12).Children(buildRail)
	} else {
		buildRail()
	}
	state.orch.orchFocusID = ""

	renderOrchPreview(c, state, rail, blocks, previewTarget, o, tok, reduced)

	wasLifted := d.lifted
	stepOrchDrag(c, state, o, trackEl, pills, blocks, reduced)
	if wasLifted && !d.lifted {
		// The pills and insertion line were built before the gesture ended.
		c.Invalidate()
	}
}

func visibleOrchBlocks(blocks []composercore.TurnBlock, hideBatches bool) []composercore.TurnBlock {
	if !hideBatches {
		return blocks
	}
	visible := make([]composercore.TurnBlock, 0, len(blocks))
	for _, block := range blocks {
		if block.Kind != composercore.TurnBlockBatch {
			visible = append(visible, block)
		}
	}
	return visible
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
	btn := button.IconButton(c, tip, icon, button.Style{
		Size:         button.Compact,
		Variant:      button.Quiet,
		Selected:     paused,
		Disabled:     disabled,
		ReduceMotion: o.ReduceMotion,
	}).KeepFocus()
	if btn.IsDisabled() {
		return
	}
	ink := tok.Text.Muted
	if paused {
		bg := tok.Status.Warning.Surface
		if btn.Hovered() {
			bg = tok.Status.Warning.SurfaceHover
		}
		btn.Background(bg).Border(1, tok.Status.Warning.Border)
		ink = tok.Status.Warning.Text
		oledToneControl(tok, btn, tok.Status.Warning)
	} else {
		bg, edge := tok.Action.Secondary, tok.Border.Control
		if btn.Hovered() {
			bg, edge = neutralFace(tok, tok.Surface.Hover), tok.Border.Strong
			ink = tok.Text.Primary
		}
		btn.Background(bg).Border(1, edge)
		oledControl(tok, btn, true, false)
	}
	btn.Cursor(ui.CursorPointer).TextColor(ink).OnClick(func() {
		o.Orchestration.OnPausedChange(!paused)
	})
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

func (s *State) checkoutTurnPosition() int {
	if s == nil || s.orch.orchestration.Checkout == nil {
		return 0
	}
	pos := 0
	for _, b := range s.orch.orchestration.Blocks {
		if b.Kind == composercore.TurnBlockMessage && b.Source == composercore.TurnSourceUser {
			pos++
			if b.ID == s.orch.orchestration.Checkout.BlockID {
				return pos
			}
		}
	}
	return 0
}

// renderCheckoutBanner renders the ultra-slim in-place checkout banner inside
// the top of the composer card whenever a queued block is checked out for
// editing, showing auto-stash status plus shortcut-aware Save and Esc Cancel triggers.
func renderCheckoutBanner(c *ui.Context, state *State, o Options, tok theme.Tokens, narrow bool) {
	if !state.HasActiveCheckout() {
		return
	}
	turnPos := state.checkoutTurnPosition()
	title := i18n.Text(c, "composerOrchEditingBanner", map[string]any{"index": turnPos})
	stashedHint := i18n.Text(c, "composerOrchStashedHint", nil)
	cancelText := i18n.Text(c, "composerOrchCancelBtn", nil)
	if narrow {
		cancelText = i18n.Text(c, "composerOrchCancelShortBtn", nil)
	}
	saveText := checkoutCommitLabel(c, o.SubmitShortcut, narrow)
	saveFullTip := checkoutCommitLabel(c, o.SubmitShortcut, false)

	surfaceBase := tok.Surface.Base
	selectionBorder := tok.Selection.Border
	actionDisabled := o.Disabled || o.ReadOnly
	reduceMotion := o.ReduceMotion
	onOrchChange := o.Orchestration.OnChange
	preparing := composerAttachmentsPreparing(o, state.orch.activeFiles)

	c.Key(state.key("orch-checkout-banner"))
	banner := surface.Banner(c, surface.BannerOptions{
		Tone:       surface.BannerInfo,
		Icon:       icons.Pencil(),
		Borderless: true,
		Message:    title,
		Actions: func() {
			if state.HasStashedDraft() && !narrow {
				tag.Tag(c, stashedHint, tag.Options{
					Tone: tag.TagNeutral,
					Size: tag.TagMicro,
					Pill: true,
				}).Height(18).Padding(0, 6).Background(surfaceBase).Border(1, selectionBorder)
			}
			ui.Spacer(c).MinWidth(0)
			ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(5).Children(func() {
				c.Key("checkout-cancel-btn")
				cancelBtn := button.Button(c, cancelText, button.Options{
					Style: button.Style{
						Size:         button.Mini,
						Variant:      button.Quiet,
						Disabled:     actionDisabled,
						ReduceMotion: reduceMotion,
					},
				}).Label(i18n.Text(c, "composerOrchCancelBtn", nil)).KeepFocus()
				if narrow {
					cancelBtn.Tooltip(i18n.Text(c, "composerOrchCancelBtn", nil))
				}
				cancelBtn.OnClick(func() {
					if state.CancelCheckout() && onOrchChange != nil {
						onOrchChange()
					}
				})

				c.Key("checkout-commit-btn")
				saveBtn := button.Button(c, saveText, button.Options{
					Style: button.Style{
						Size:         button.Mini,
						Variant:      button.Primary,
						Disabled:     actionDisabled || preparing,
						ReduceMotion: reduceMotion,
					},
				}).Label(saveFullTip).KeepFocus()
				if narrow {
					saveBtn.Tooltip(saveFullTip)
				}
				saveBtn.OnClick(func() {
					if state.CommitCheckout() && onOrchChange != nil {
						onOrchChange()
					}
				})
			})
		},
	}).FillWidth().Height(26).Padding(0, 8).Radius(tok.Radius.Control).Gap(6).
		Background(tok.Selection.Surface).Border(1, selectionBorder)
	if narrow && state.HasStashedDraft() {
		banner.Tooltip(title + " · " + stashedHint)
	}
}
