package composer

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tag"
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
		checkedOut:  state.orch.orchestration.IsCheckedOut(b.ID),
		silentBatch: b.Kind == composercore.TurnBlockBatch && (b.Batch == nil || b.Batch.Status == composercore.BatchSilent),
		callback:    b.Kind == composercore.TurnBlockMessage && b.Source == composercore.TurnSourceAgentCallback,
	}
}

func (a orchBlockAccess) canReorder() bool {
	return !a.checkedOut && !a.silentBatch && !a.callback
}

// An attachment-only first message still identifies the pending turn.
func orchPillTitle(block composercore.TurnBlock, limit int) string {
	if len(block.Messages) > 0 {
		msg := block.Messages[0]
		if len(msg.Attachments) > 0 && strings.TrimSpace(msg.Text) == "" {
			if limit == 0 {
				limit = 32
			}
			if name := firstLinePreview(msg.Attachments[0].Name, limit); name != "" {
				return name
			}
			return i18n.Text("composerDraftAttachmentOnly", map[string]any{"count": len(msg.Attachments)})
		}
	}
	return block.ShortLabel(limit)
}

func renderOrchBlockPill(
	state *State,
	o resolvedOptions,
	blk composercore.TurnBlock,
	visibleBlocks []composercore.TurnBlock,
	blockIdx int,
	turnIdx int,
	pillW float32,
	tokens ui.Reader[*theme.Tokens],
	dir ui.Reader[ui.Direction],
	reduced ui.Reader[bool],
	settle *ui.Animated,
	replacement bool, scroll ui.Element,
) (ui.Element, func(*orchPreviewTarget)) {
	c := ui.Current()
	tok := *tokens.Peek()
	d := &state.orch.orchDrag
	isBarrier := blk.Kind == composercore.TurnBlockBarrier
	isBatch := blk.Kind == composercore.TurnBlockBatch
	access := orchAccess(state, blk)
	isSystem := blk.IsSystemManaged()
	isMerged := blk.Kind == composercore.TurnBlockMessage && len(blk.Messages) > 1
	var batchProg composercore.BatchProgress
	if blk.Batch != nil {
		batchProg = *blk.Batch
	}
	activeHint := ui.NewSignal(&orchActionHint{})

	pill := ui.Row().Style(s.Width(pillW), s.Height(orchPillHeight), s.Padding(0, orchPillInset), s.Radius(tok.Radius.Control), s.Align(s.Center), s.NoShrink(true)).Role(ui.RoleGroup)
	short := orchPillTitle(blk, 24)
	switch {
	case isBarrier:
		pill.Label(orchBarrierLabel(blk.Label))
	case isBatch:
		title := orchLabel(short, "composerOrchBatchDefaultLabel")
		frac := formatBatchFraction(batchProg)
		pill.Label(composerDetail(title, prop.Str(frac)))
	case access.callback:
		pill.Label(composerDetail(composerText("composerOrchCallbackBadge", nil), prop.Str(short)))
	default:
		pill.Label(fmt.Sprintf("#%d %s", turnIdx, short))
	}
	if !o.disabled {
		// Keep all four sides inside the fixed-height scroll viewport.
		pill.Focusable().FocusRingOffset(-tok.Focus.Width)
		if state.orch.orchFocusID == blk.ID {
			c.Post(func() {
				if pill.Valid() {
					pill.Focus()
				}
			})
		}
	}
	gate := overlay.TrackAvailability(pill, nil, nil)
	canAct := !o.disabled && !o.readOnly && !access.silentBatch && !access.callback
	canReorder := !o.disabled && !o.readOnly && access.canReorder()
	if canReorder {
		pill.Style(s.Cursor(s.CursorPointer))
	}
	if canReorder {
		if !isBarrier && !isSystem {
			checkout := func() {
				if state.CheckoutBlock(blk.ID) && o.Orchestration.OnChange != nil {
					o.Orchestration.OnChange()
				}
			}
			pill.OnKey(func(k ui.KeyEvent) bool {
				if pill.Focused() && gate.Peek().CanAct() && state.canInteract != nil && state.canInteract() && !readers.PeekBool(o.ReadOnly) && k.Mods == 0 && (k.Key == ui.KeyEnter || k.Key == ui.KeySpace) {
					// A held key can repeat here after focus leaves a disabled action.
					if !k.Repeat {
						checkout()
					}
					return true
				}
				return false
			})
		}
		bindOrchReorderKeys(pill, state, o.Orchestration, visibleBlocks, blockIdx, dir)
	}
	hot := ui.NewSignal(false).OwnedWrite()
	pill.OnHover(hot.Set)
	hovered := func() bool { d.changes.Get(); return !d.lifted && (hot.Get() || pill.FocusWithin()) }

	// Resolve both ends once per palette, outside the animation frames.
	type pillColors struct{ base, edge, hover, hoverEdge, text s.Color }
	colors := readers.MemoFunc(func() *pillColors {
		tok := *tokens.Get()
		// Restrained neutral foundation palette: prefixes and counts carry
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
		hoverBg, hoverBorder := tok.Surface.Hover, tok.Border.Strong
		if access.checkedOut {
			hoverBg, hoverBorder = tok.Selection.SurfaceHover, tok.Selection.Border
		} else if isBatch && !access.silentBatch {
			_, bTone, _ := batchPillTone(tok, batchProg)
			hoverBorder = bTone.Mark
		}
		value := pillColors{baseBg, baseBorder, hoverBg, hoverBorder, textCol}
		return &value
	}, func(a, b *pillColors) bool { return *a == *b })
	hoverT := ui.NewAnimated(0, ui.Animation{Duration: theme.DurationFast, Ease: ui.EaseOut})
	expandT := ui.NewAnimated(0, ui.Animation{Duration: 140 * time.Millisecond, Ease: overlay.EnterEase})
	ui.Effect(func() {
		on, reduce := hovered(), reduced.Get()
		v := float32(0)
		if on {
			v = 1
		}
		if reduce {
			hoverT.Jump(v)
		} else {
			hoverT.Set(v)
		}
		if canAct {
			if reduce || replacement && on {
				expandT.Jump(v)
			} else {
				expandT.Set(v)
			}
		}
	})
	pill.Style(s.BorderWidth(orchPillBorder), s.Dynamic(func() s.Attr {
		d.changes.Get()
		tok := tokens.Get()
		face := colors.Get()
		v := hoverT.Get()
		bg, edge := face.base.Mix(face.hover, v), face.edge.Mix(face.hoverEdge, v)
		if d.lifted && d.drop.kind == orchMerge && d.drop.slot == blockIdx {
			bg, edge = tok.Selection.Surface, tok.Selection.Border
			if d.drop.reject != "" {
				bg, edge = tok.Status.Danger.Surface, tok.Status.Danger.Border
			}
		}
		return s.Of(s.Background(tok.RestingSurface(bg)), s.BorderColor(edge))
	}))
	// Crisp stacked-card offset cue for merged multi-message turns. Uses an
	// explicit clipped offset perimeter instead of .Shadow() so OLED Pure Black
	// stays strictly zero-shadow and zero gray elevation fill while remaining
	// crisp across Light, Dark, OLED, High Contrast, and RTL.
	if isMerged {
		ui.Effect(func() { d.changes.Get(); dir.Get(); pill.Repaint() })
		pill.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if !d.lifted || d.pressID != blk.ID {
				tok := composerTokens(p)
				stackEdge := tok.Border.Subtle
				if access.checkedOut {
					stackEdge = tok.Selection.Border
				} else if access.callback && d.lifted && d.drop.kind == orchMerge && d.drop.slot == blockIdx {
					stackEdge = tok.Status.Info.Border
				}
				paintOrchMergedStack(p, r, tok.Surface.Base, stackEdge, tok.Radius.Control, tok.Traits.StrokeElevation, dir.Peek() == ui.RightToLeft)
			}
		})
	}

	pill.Children(func() {
		canSteer := o.Orchestration.OnSteer != nil && o.status != StatusSubmitting && !access.silentBatch
		compactActions := canAct && isMerged && canSteer && pillW == orchPillWidthNarrow
		showDetails := func() bool { return !canAct || !hovered() }
		content := renderOrchPillContent(blk, turnIdx, access, batchProg, tok, colors.Peek().text, showDetails, compactActions)
		// Only the content glides. The pill and its native action hit targets
		// take their new slot immediately, including during rapid deletion.

		content.Style(s.Dynamic(func() s.Attr {
			d.changes.Get()
			if d.lifted && d.source == blockIdx {
				return s.Opacity(0)
			}
			if settle == nil {
				return s.Attr{}
			}
			dx := 6 * settle.Get()
			if dir.Get() == ui.RightToLeft {
				dx = -dx
			}
			return s.Of(s.Pose(s.Transform{X: dx}), s.Opacity(1-.55*settle.Get()))
		}))
		if canAct {
			ui.Show(hovered, func() {
				ui.OnCleanup(func() { activeHint.Set(&orchActionHint{}) })
				tok := *tokens.Peek()
				// Reserve the actual button widths so the title ellipsizes before them.
				gap := orchMicroBtnGap
				if compactActions {
					// Four buttons need tighter spacing to leave a glyph and an ellipsis.
					gap /= 2
				}
				tray := ui.Row().
					Key("actions").
					Style(s.NoShrink(true), s.Align(s.Center), s.Gap(gap), s.Opacity(expandT.Get)).PassThrough(true).Disabled(func() bool { return !hovered() })
				tray.Children(func() {
					action := func(key string, icon *ui.SVG, labelKey string, tone theme.Tone, disabledReason prop.Text, onClick func()) {
						renderOrchMicroAction(state, pill, blk.ID, tok, key+keyPart(blk.ID), icon, composerText(labelKey, nil), tone, activeHint, disabledReason, onClick)
					}
					if access.checkedOut {
						action("cancel-", icons.CornerUpLeft(),
							"composerOrchCancelCheckout", tok.Status.Info, nil, func() {
								if state.CancelCheckout() && o.Orchestration.OnChange != nil {
									o.Orchestration.OnChange()
								}
							})
						return
					}
					if canSteer {
						steerLabel, steerTone := "composerOrchSteer", tok.Status.Info
						if isBarrier {
							steerLabel, steerTone = "composerOrchSteerBarrier", tok.Status.Warning
						} else if isBatch {
							steerLabel = "composerOrchSteerBatch"
							_, steerTone, _ = batchPillTone(tok, batchProg)
						}
						var disabledReason prop.Text
						if reason := o.Orchestration.SteerDisabledReason; reason != nil {
							disabledReason = func() string { return reason(snapshotTurnBlock(blk)) }
						}
						action("steer-", icons.Zap(),
							steerLabel, steerTone, disabledReason, func() {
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
						action("edit-", icons.Checkout(),
							"composerOrchCheckout", neutralAction, nil, func() {
								if !state.CheckoutBlock(blk.ID) {
									return
								}
								// Keep focus in the composer while the editor is replaced.
								pill.Focus()
								if o.Orchestration.OnChange != nil {
									o.Orchestration.OnChange()
								}
							})
						if isMerged {
							action("split-", icons.Ungroup(),
								"composerOrchSplit", neutralAction, nil, func() {
									if state.SplitBlock(blk.ID) && o.Orchestration.OnChange != nil {
										o.Orchestration.OnChange()
									}
								})
						}
					}
					if !isSystem {
						action("rm-", icons.X(),
							"composerOrchRemove", tok.Status.Danger, nil, func() {
								if _, ok := state.RemoveBlock(blk.ID); !ok {
									return
								}
								remaining := visibleOrchBlocks(state.orch.orchestration.Blocks, o.Orchestration.HideBatchCards)
								if hot.Peek() && state.orch.orchScroll.X() > 0 {
									state.orch.orchScrollAnchor = orchScrollAnchor{
										offset: state.orch.orchScroll.X(), viewportWidth: scroll.Bounds().W,
									}
								}
								if !reduced.Peek() {
									motion := orchRemovalMotion{started: c.Now(), remaining: len(remaining)}
									if blockIdx < len(remaining) {
										motion.successor = remaining[blockIdx].ID
									}
									state.orch.orchRemoval = motion
								}
								if pill.FocusWithin() {
									if len(remaining) == 0 {
										state.ed.pendingFocusEditor = true
									} else {
										state.orch.orchFocusID = remaining[min(blockIdx, len(remaining)-1)].ID
									}
								}
								if o.Orchestration.OnChange != nil {
									o.Orchestration.OnChange()
								}
							})
					}
				})
			})
		}
	})

	visible := ui.NewMemo(func() bool { return gate.Get().InView })
	return pill, func(t *orchPreviewTarget) {
		// A pointer hit is current even on the first frame, before InView
		// publishes the newly laid-out pill's visibility.
		pointer := hot.Get()
		if pointer || visible.Get() {
			t.consider(pill, blk, turnIdx, activeHint, pointer)
		}
	}
}

func bindOrchReorderKeys(pill ui.Element, state *State, o OrchestrationOptions, blocks []composercore.TurnBlock, index int, dir ui.Reader[ui.Direction]) {
	id := blocks[index].ID
	bind := func(key ui.Key, insert int) {
		after := insert == len(blocks)
		neighbor := blocks[min(insert, len(blocks)-1)].ID
		pill.OnShortcut(ui.Alt, key, func() {
			// The host can check out or update a block before shortcut delivery.
			q := &state.orch.orchestration
			from := q.IndexOf(id)
			if from < 0 || !orchAccess(state, q.Blocks[from]).canReorder() {
				return
			}
			if state.reorderAtNeighbor(id, neighbor, after) {
				state.orch.orchFocusID = id
				if o.OnChange != nil {
					o.OnChange()
				}
			}
		})
	}
	previous, next := ui.KeyLeft, ui.KeyRight
	if dir.Peek() == ui.RightToLeft {
		previous, next = next, previous
	}
	if index > 0 {
		bind(previous, index-1)
	}
	if index+1 < len(blocks) {
		bind(next, index+2)
	}
}

func renderOrchPillContent(blk composercore.TurnBlock, turnIdx int, access orchBlockAccess, batchProg composercore.BatchProgress, tok theme.Tokens, textCol s.Color, showDetails func() bool, compactActions bool) ui.Element {
	return ui.Row().Key("content").Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(4)).Children(func() {
		switch {
		case access.checkedOut:
			ui.Icon(icons.Pencil()).Style(s.Width(11), s.Height(11), s.TextColor(textCol), s.NoShrink(true)).AccessHidden(true)
			label := composerText("composerOrchEditingPill", map[string]any{"index": turnIdx})
			ui.Text(label).Style(s.FontSize(tok.Typography.Caption), s.FontWeight(600), s.TextColor(textCol), s.MinWidth(0), s.Shrink(1), s.SingleLine(true), s.Ellipsis("…"))
		case blk.Kind == composercore.TurnBlockBarrier:
			ui.Icon(icons.Zap()).Style(s.Width(11), s.Height(11), s.TextColor(tok.Text.Muted), s.NoShrink(true)).AccessHidden(true)
			ui.Text(blk.ShortLabel(0)).
				Style(s.FontSize(tok.Typography.Caption), s.FontWeight(600), s.TextColor(textCol), s.MinWidth(0), s.Shrink(1), s.SingleLine(true), s.Ellipsis("…"))
		case blk.Kind == composercore.TurnBlockBatch:
			bIcon, bTone, silent := batchPillTone(tok, batchProg)
			iconCol := bTone.Text
			if silent {
				iconCol = tok.Text.Muted
			}
			ui.Icon(bIcon).Style(s.Width(11), s.Height(11), s.TextColor(iconCol), s.NoShrink(true)).AccessHidden(true)
			label := orchLabel(blk.ShortLabel(0), "composerOrchBatchDefaultLabel")
			ui.Text(label).Style(s.FontSize(tok.Typography.Caption), s.FontWeight(500), s.TextColor(textCol), s.MinWidth(0), s.Shrink(1), s.SingleLine(true), s.Ellipsis("…"))

			stroked := tok.Traits.StrokeElevation && !silent
			fracBg := neutralFace(tok, tok.Surface.Base)
			fracOpts := tag.Options{
				Tone:       func() tag.Tone { return tag.Neutral },
				Size:       tag.Micro,
				Borderless: !stroked,
			}
			if !silent {
				fracBg = neutralFace(tok, bTone.Surface)
				if bTone.Mark.A != 0 {
					mark := bTone.Mark
					fracOpts.Color = func() s.Color { return mark }
				}
			}
			fracPill := tag.Tag(formatBatchFraction(batchProg), fracOpts).
				Style(s.Height(16), s.Padding(0, 4), s.Justify(s.Center), s.Background(fracBg), s.FontFeatures("tnum"))
			if stroked {
				fracPill.Style(s.BorderWidth(1), s.BorderColor(bTone.Border))
			}
		case access.callback:
			ui.Icon(icons.Bot()).Style(s.Width(11), s.Height(11), s.TextColor(tok.Status.Info.Text), s.NoShrink(true)).AccessHidden(true)
			label := orchLabel(blk.ShortLabel(0), "composerOrchCallbackBadge")
			ui.Text(label).Style(s.FontSize(tok.Typography.Caption), s.FontWeight(500), s.TextColor(textCol), s.MinWidth(0), s.Shrink(1), s.SingleLine(true), s.Ellipsis("…"))
			if len(blk.Messages) > 1 {
				tag.Tag(composerText("composerOrchMsgCount", map[string]any{"count": len(blk.Messages)}), tag.Options{
					Tone:       func() tag.Tone { return tag.Processing },
					Size:       tag.Micro,
					Borderless: true,
				}).Style(s.Height(16), s.Padding(0, 4), s.Justify(s.Center), s.Background(neutralFace(tok, tok.Status.Info.Surface)), s.FontFeatures("tnum"))
			}
		default:
			subtle := tok.Surface.Subtle
			number := func() {
				tag.Tag(fmt.Sprintf("%d", turnIdx), tag.Options{
					Tone:       func() tag.Tone { return tag.Neutral },
					Size:       tag.Micro,
					Borderless: true,
				}).Style(s.Size(16, 16), s.Padding(0), s.Justify(s.Center), s.Background(subtle), s.FontFeatures("tnum"))
			}
			if compactActions {
				ui.Show(showDetails, number)
			} else {
				number()
			}

			label := orchPillTitle(blk, 0)
			if label == "" {
				label = "…"
			}
			ui.Text(label).Style(s.FontSize(tok.Typography.Caption), s.FontWeight(500), s.TextColor(textCol), s.MinWidth(0), s.Shrink(1), s.SingleLine(true), s.Ellipsis("…"))

			attCount, messages := blockAttachmentCount(blk), len(blk.Messages)
			if attCount > 0 || messages > 1 {
				muted, micro := tok.Text.Muted, tok.Typography.Micro
				ui.Show(showDetails, func() {
					if attCount > 0 {
						renderOrchAttachmentCount(muted, micro, attCount)
					}

					if messages > 1 {
						tag.Tag(composerText("composerOrchMsgCount", map[string]any{"count": messages}), tag.Options{
							Tone:       func() tag.Tone { return tag.Neutral },
							Size:       tag.Micro,
							Borderless: true,
						}).Style(s.Height(16), s.Padding(0, 4), s.Justify(s.Center), s.Background(subtle), s.FontFeatures("tnum"))
					}
				})
			}
		}
	})
}

func renderOrchMicroAction(
	state *State,
	pill ui.Element,
	blockID string,
	tok theme.Tokens,
	key string,
	icon *ui.SVG,
	label func() string,
	tone theme.Tone,
	activeHint *ui.Signal[*orchActionHint],
	disabledReason prop.Text,
	onClick func(),
) {
	b := button.IconButton(label, icon, button.Style{
		Size:    button.Mini,
		Variant: button.Quiet,
	}).Style(s.Width(orchMicroBtnSize), s.Height(orchMicroBtnSize)).Tooltip("").KeepFocus()

	b.Key(key)
	hint := &orchActionHint{icon: icon, label: label, tone: tone}
	update := func(on bool) {
		if on {
			activeHint.Set(hint)
		} else if activeHint.Peek() == hint {
			activeHint.Set(&orchActionHint{})
		}
	}
	hot := s.Of(s.Background(neutralFace(tok, tone.SurfaceHover)), s.TextColor(tone.Text))
	b.Style(s.TextColor(tok.Text.Muted), s.Hover(hot), s.Focused(hot), s.Pressed(hot))
	if disabledReason != nil {
		reason := ui.NewMemo(disabledReason)
		b.Description(reason.Get)
		ui.Watch(func() bool { return reason.Get() != "" }, func(disabled, _ bool) {
			// Move focus before disabling the button clears FocusWithin
			// and unmounts the pill's keyboard actions.
			if disabled && b.Focused() {
				pill.Focus()
			}
			b.Disabled(disabled)
		})
		hint.label = func() string {
			if why := reason.Get(); why != "" {
				return why
			}
			return label()
		}

		// Disabling clears native hover styling and focus even if the
		// pointer stays put. Keep the hint and restore the face in place.
		over := ui.NewSignal(false).OwnedWrite()
		b.OnHover(func(in bool) {
			over.Set(in)
			update(in)
		}).OnFocus(func(focused bool) {
			if focused || !over.Peek() {
				update(focused)
			}
		})
		edge := themerecipe.DividerFrame(&tok, tok.Border.Strong)
		b.Style(s.When(func() bool { return over.Get() && reason.Get() == "" },
			hot, theme.InsideStrokeStyle(edge.Width, edge.Color)))
	} else {
		b.OnHover(update).OnFocus(update)
	}
	oledControl(tok, b, false, false)
	blocked := mount.GuardTargetRelease(b, func() func() bool {
		var qVer uint64
		if state.queueChanges != nil {
			qVer = state.queueChanges.Peek()
		}
		checkedOutID := state.CheckedOutBlockID()
		exists := state.orch.orchestration.IndexOf(blockID) >= 0
		return func() bool {
			if state.canInteract == nil || !state.canInteract() || !exists {
				return false
			}
			if state.queueChanges != nil && state.queueChanges.Peek() != qVer {
				return false
			}
			return state.CheckedOutBlockID() == checkedOutID && state.orch.orchestration.IndexOf(blockID) >= 0
		}
	})
	b.OnClick(func() {
		if !blocked() && state.canInteract != nil && state.canInteract() && prop.ReadText(disabledReason) == "" {
			onClick()
		}
	})
}

func paintOrchMergedStack(p *ui.Painter, r ui.Rect, stackFace, stackEdge s.Color, radius float32, black, rtl bool) {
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
		p.Border(back, stackEdge, orchPillBorder, radius)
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

func renderOrchAttachmentCount(muted s.Color, micro float32, attCount int) {
	ui.Row().Style(s.Align(s.Center), s.Gap(2), s.NoShrink(true)).Children(func() {
		ui.Icon(icons.Paperclip()).Style(s.Width(10), s.Height(10), s.TextColor(muted)).AccessHidden(true)
		ui.Textf("%d", attCount).Style(s.FontSize(micro), s.FontWeight(600), s.FontFeatures("tnum"), s.TextColor(muted), s.SingleLine(true))
	})
}
