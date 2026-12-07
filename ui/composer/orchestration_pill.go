package composer

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	orchPillHeight      float32 = 24
	orchPillWidth       float32 = 136
	orchPillWidthNarrow float32 = 114
	orchPillInset       float32 = 6
	orchPillBorder      float32 = 1
	orchMicroBtnSize    float32 = 18
	orchMicroBtnGap     float32 = 2
)

var orchCheckoutIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M9 10l-5 5 5 5M4 15h10.5a5.5 5.5 0 0 0 0-11H11"/></svg>`))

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

type orchBlockAccess struct {
	checkedOut, silentBatch, callback bool
}

func orchAccess(state *State, b composercore.TurnBlock) orchBlockAccess {
	return orchBlockAccess{
		checkedOut:  state.orchestration.IsCheckedOut(b.ID),
		silentBatch: b.Kind == composercore.TurnBlockBatch && (b.Batch == nil || b.Batch.Status == composercore.BatchSilent),
		callback:    b.Kind == composercore.TurnBlockMessage && b.Source == composercore.TurnSourceAgentCallback,
	}
}

func (a orchBlockAccess) canReorder() bool {
	return !a.checkedOut && !a.silentBatch && !a.callback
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
	reduced bool,
	settle float32,
	replacement bool,
) (ui.Element, orchActionHint) {
	d := &state.orchDrag
	isBarrier := blk.Kind == composercore.TurnBlockBarrier
	isBatch := blk.Kind == composercore.TurnBlockBatch
	access := orchAccess(state, blk)
	isSystem := blk.IsSystemManaged()
	isMerged := blk.Kind == composercore.TurnBlockMessage && len(blk.Messages) > 1
	var batchProg composercore.BatchProgress
	if blk.Batch != nil {
		batchProg = *blk.Batch
	}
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
	case access.callback:
		pillAccLabel = i18n.Text(c, "composerOrchCallbackBadge", nil) + " · " + pillAccLabel
	default:
		pillAccLabel = fmt.Sprintf("#%d %s", turnIdx, pillAccLabel)
	}

	pill := ui.Row(c).Size(pillW, orchPillHeight).Padding(0, orchPillInset).Radius(tok.Radius.Control).
		AlignItems(ui.Center).Shrink(0).Role(ui.RoleGroup).Label(pillAccLabel)
	if !o.Disabled {
		pill.Focusable()
		if state.orchFocusID == blk.ID {
			pill.Focus()
		}
	}
	canAct := !o.Disabled && !o.ReadOnly && !access.silentBatch && !access.callback
	canReorder := !o.Disabled && !o.ReadOnly && access.canReorder()
	if canReorder {
		pill.Cursor(ui.CursorPointer)
	}
	if pill.Focused() && canReorder {
		if !isBarrier && !isSystem {
			checkout := func() {
				if state.CheckoutBlock(blk.ID) && o.Orchestration.OnChange != nil {
					o.Orchestration.OnChange()
				}
			}
			pill.OnShortcut(0, ui.KeyEnter, checkout).OnShortcut(0, ui.KeySpace, checkout)
		}
		bindOrchReorderKeys(c, pill, state, o.Orchestration, visibleBlocks, blockIdx)
	}
	focusWithin := pill.FocusWithin()
	underPointer := pill.Hovered()
	hovered := !d.lifted && (underPointer || focusWithin)

	// Restrained neutral foundation palette: prefixes (+2, ⚡ /compact) carry
	// structural meaning without noisy permanent blue/yellow background washes.
	baseBg, baseBorder, textCol := tok.Surface.Raised, tok.Border.Subtle, tok.Text.Primary
	if access.checkedOut {
		baseBg, baseBorder, textCol = tok.Selection.Surface, tok.Selection.Border, tok.Selection.Text
	} else if isBatch {
		_, bTone, silent := batchPillTone(tok, batchProg)
		if silent {
			baseBg, baseBorder, textCol = tok.Surface.Subtle, tok.Border.Subtle, tok.Text.Muted
		} else {
			baseBg, baseBorder, textCol = tok.Surface.Raised, bTone.Border, tok.Text.Primary
		}
	} else if access.callback {
		baseBg, baseBorder, textCol = tok.Surface.Subtle, tok.Status.Info.Border, tok.Text.Primary
	}

	hoverTarget := float32(0)
	if hovered {
		hoverTarget = 1
	}
	hoverT := hoverTarget
	if !reduced {
		hoverT = pill.AnimateTo("orch-hover-t", hoverTarget, ui.Animation{Duration: theme.DurationFast, Ease: ui.EaseOut})
	} else {
		pill.Jump("orch-hover-t", hoverTarget)
	}

	hoverBg, hoverBorder := tok.Surface.Hover, tok.Border.Strong
	if access.checkedOut {
		hoverBg, hoverBorder = tok.Selection.SurfaceHover, tok.Selection.Border
	} else if isBatch && !access.silentBatch {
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
		stackFace, radius, black := tok.Surface.Base, tok.Radius.Control, tok.Mode == theme.AppearanceBlack
		if access.checkedOut || (d.lifted && d.mergeTarget == blk.ID) {
			stackEdge = borderCol
		}
		rtl := c.Direction() == ui.RightToLeft
		pill.DrawOver(func(p *ui.Painter, r ui.Rect) {
			paintOrchMergedStack(p, r, stackFace, stackEdge, radius, black, rtl)
		})
	}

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
		content := renderOrchPillContent(c, blk, turnIdx, access, batchProg, tok, textCol)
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
					renderOrchMicroAction(c, tok, key+keyPart(blk.ID), icon, label, tone, reduced, &activeHint, onClick)
				}
				if access.checkedOut {
					action("cancel-", icons.CornerUpLeft(),
						i18n.Text(c, "composerOrchCancelCheckout", nil), tok.Status.Info, func() {
							if state.CancelCheckout() && o.Orchestration.OnChange != nil {
								o.Orchestration.OnChange()
							}
						})
					return
				}
				if o.Orchestration.OnSteer != nil && o.Status != StatusSubmitting && !access.silentBatch {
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
							remaining := visibleOrchBlocks(state.orchestration.Blocks, o.Orchestration.HideBatchCards)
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

func bindOrchReorderKeys(c *ui.Context, pill ui.Element, state *State, o OrchestrationOptions, blocks []composercore.TurnBlock, index int) {
	id := blocks[index].ID
	bind := func(key ui.Key, insert int) {
		var beforeID string
		if insert < len(blocks) {
			beforeID = blocks[insert].ID
		}
		pill.OnShortcut(ui.Alt, key, func() {
			// The host can check out or update a block before shortcut delivery.
			q := &state.orchestration
			from := q.IndexOf(id)
			if from < 0 || !orchAccess(state, q.Blocks[from]).canReorder() {
				return
			}
			to := len(q.Blocks)
			if beforeID != "" {
				to = q.IndexOf(beforeID)
				if to < 0 {
					return
				}
			}
			if state.ReorderBlock(id, to) && o.OnChange != nil {
				o.OnChange()
			}
		})
	}
	previous, next := ui.KeyLeft, ui.KeyRight
	if c.Direction() == ui.RightToLeft {
		previous, next = next, previous
	}
	if index > 0 {
		bind(previous, index-1)
	}
	if index+1 < len(blocks) {
		bind(next, index+2)
	}
}

func renderOrchPillContent(c *ui.Context, blk composercore.TurnBlock, turnIdx int, access orchBlockAccess, batchProg composercore.BatchProgress, tok theme.Tokens, textCol ui.Color) ui.Element {
	return ui.Row(c.Key("content")).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(4).Children(func() {
		switch {
		case access.checkedOut:
			ui.Icon(c, icons.Pencil()).Size(11, 11).TextColor(textCol).Shrink(0).AccessHidden(true)
			label := i18n.Text(c, "composerOrchEditingPill", map[string]any{"index": turnIdx})
			ui.Text(c, label).FontSize(tok.Typography.Caption).FontWeight(600).TextColor(textCol).
				MinWidth(0).Shrink(1).SingleLine().Ellipsis("…")
		case blk.Kind == composercore.TurnBlockBarrier:
			ui.Icon(c, icons.Zap()).Size(11, 11).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
			ui.Text(c, blk.ShortLabel(0)).
				FontSize(tok.Typography.Caption).FontWeight(600).TextColor(textCol).
				MinWidth(0).Shrink(1).SingleLine().Ellipsis("…")
		case blk.Kind == composercore.TurnBlockBatch:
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
			ui.Text(c, label).FontSize(tok.Typography.Caption).FontWeight(500).TextColor(textCol).
				MinWidth(0).Shrink(1).SingleLine().Ellipsis("…")

			fracBg, fracInk := neutralFace(tok, tok.Surface.Base), tok.Text.Muted
			if !silent {
				fracBg, fracInk = neutralFace(tok, bTone.Surface), bTone.Text
			}
			fracPill := ui.Row(c).Height(16).Padding(0, 4).Radius(tok.Radius.Small).Background(fracBg).
				AlignItems(ui.Center).Justify(ui.Center).Shrink(0)
			if tok.Mode == theme.AppearanceBlack && !silent {
				fracPill.Border(1, bTone.Border)
			}
			fracPill.Children(func() {
				ui.Text(c, formatBatchFraction(batchProg)).
					FontSize(tok.Typography.Micro).FontWeight(600).FontFeatures("tnum").LineHeight(1).TextColor(fracInk).SingleLine()
			})
		case access.callback:
			ui.Icon(c, icons.Bot()).Size(11, 11).TextColor(tok.Status.Info.Text).Shrink(0).AccessHidden(true)
			label := blk.ShortLabel(0)
			if label == "" {
				label = i18n.Text(c, "composerOrchCallbackBadge", nil)
			}
			ui.Text(c, label).FontSize(tok.Typography.Caption).FontWeight(500).TextColor(textCol).
				MinWidth(0).Shrink(1).SingleLine().Ellipsis("…")
			if len(blk.Messages) > 1 {
				ui.Row(c).Height(16).Padding(0, 4).Radius(tok.Radius.Small).Background(neutralFace(tok, tok.Status.Info.Surface)).
					AlignItems(ui.Center).Justify(ui.Center).Shrink(0).Children(func() {
					ui.Text(c, fmt.Sprintf("+%d", len(blk.Messages))).
						FontSize(tok.Typography.Micro).FontWeight(600).FontFeatures("tnum").LineHeight(1).TextColor(tok.Status.Info.Text).SingleLine()
				})
			}
		default:
			// Neutral turn number badge
			ui.Row(c).Size(16, 16).Radius(tok.Radius.Small).Background(tok.Surface.Subtle).
				AlignItems(ui.Center).Justify(ui.Center).Shrink(0).Children(func() {
				ui.Text(c, fmt.Sprintf("%d", turnIdx)).FontSize(tok.Typography.Micro).FontWeight(600).FontFeatures("tnum").LineHeight(1).TextColor(tok.Text.Muted).SingleLine()
			})

			label := blk.ShortLabel(0)
			if label == "" {
				label = "…"
			}
			ui.Text(c, label).FontSize(tok.Typography.Caption).FontWeight(500).TextColor(textCol).
				MinWidth(0).Shrink(1).SingleLine().Ellipsis("…")

			if attCount := blockAttachmentCount(blk); attCount > 0 {
				ui.Row(c).AlignItems(ui.Center).Gap(2).Shrink(0).Children(func() {
					ui.Icon(c, icons.Paperclip()).Size(10, 10).TextColor(tok.Text.Muted).AccessHidden(true)
					ui.Text(c, fmt.Sprintf("%d", attCount)).FontSize(tok.Typography.Micro).FontWeight(600).FontFeatures("tnum").TextColor(tok.Text.Muted).SingleLine()
				})
			}

			if len(blk.Messages) > 1 {
				ui.Row(c).Height(16).Padding(0, 4).Radius(tok.Radius.Small).Background(tok.Surface.Subtle).
					AlignItems(ui.Center).Justify(ui.Center).Shrink(0).Children(func() {
					ui.Text(c, fmt.Sprintf("+%d", len(blk.Messages))).
						FontSize(tok.Typography.Micro).FontWeight(600).FontFeatures("tnum").LineHeight(1).TextColor(tok.Text.Muted).SingleLine()
				})
			}
		}
	})
}

func renderOrchMicroAction(
	c *ui.Context,
	tok theme.Tokens,
	key string,
	icon *ui.SVG,
	label string,
	tone theme.Tone,
	reduced bool,
	activeHint *orchActionHint,
	onClick func(),
) {
	c.Key(key)
	// Intentionally omit native .Tooltip(label): the block already shows a unified
	// floating hover preview card above this pill, so a second native tooltip would
	// overlap underneath it. Instead, hovered/focused micro-action labels surface
	// cleanly in the preview card's footer while .Label(label) preserves a11y.
	b := button.IconButton(c, label, icon, button.Style{
		Size:    button.Mini,
		Variant: button.Quiet, ReduceMotion: reduced,
	}).Size(orchMicroBtnSize, orchMicroBtnSize).Tooltip("").KeepFocus()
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
	b.TextColor(iconColor)
	b.OnClick(onClick)
}

func paintOrchMergedStack(p *ui.Painter, r ui.Rect, stackFace, stackEdge ui.Color, radius float32, black, rtl bool) {
	if p == nil || r.W <= 0 || r.H <= 0 || stackEdge.A == 0 {
		return
	}
	const offset float32 = 2
	// On OLED Pure Black, exclude a 1-DIP strip along the logical trailing and
	// bottom edges of the front pill so the back outline's rounded corners
	// never bridge across the 1-DIP true-black separating channel.
	gap := float32(0)
	if black {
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
		if !black {
			p.Fill(back, stackFace, radius)
		}
		p.Stroke(back, stackEdge, radius, orchPillBorder)
	}
	p.Clip(trailClip, 0, paint)
	p.Clip(bottomClip, 0, paint)
}

func blockAttachmentCount(blk composercore.TurnBlock) int {
	n := 0
	for _, m := range blk.Messages {
		n += len(m.Attachments)
	}
	return n
}
