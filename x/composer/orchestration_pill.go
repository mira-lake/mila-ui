package composer

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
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
	reduced bool,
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

	pillAccLabel := blk.ShortLabel(24)
	switch {
	case isBarrier:
		pillAccLabel = blk.Label + " · " + i18n.Text("composerOrchBarrierBadge", nil)
	case isBatch:
		if pillAccLabel == "" {
			pillAccLabel = i18n.Text("composerOrchBatchDefaultLabel", nil)
		}
		pillAccLabel = fmt.Sprintf("%s · %s", pillAccLabel, formatBatchFraction(batchProg))
	case access.callback:
		pillAccLabel = i18n.Text("composerOrchCallbackBadge", nil) + " · " + pillAccLabel
	default:
		pillAccLabel = fmt.Sprintf("#%d %s", turnIdx, pillAccLabel)
	}

	pill := ui.Row().Style(s.Width(pillW), s.Height(orchPillHeight), s.Padding(0, orchPillInset), s.Radius(tok.Radius.Control), s.Align(s.Center), s.NoShrink(true)).Role(ui.RoleGroup).Label(pillAccLabel)
	if !o.disabled {
		pill.Focusable()
		if state.orch.orchFocusID == blk.ID {
			c.Post(func() {
				if pill.Valid() {
					pill.Focus()
				}
			})
		}
	}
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
				if pill.Focused() && k.Mods == 0 && (k.Key == ui.KeyEnter || k.Key == ui.KeySpace) {
					checkout()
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
	ui.Watch(hovered, func(on, _ bool) {
		v := float32(0)
		if on {
			v = 1
		}
		if reduced {
			hoverT.Jump(v)
		} else {
			hoverT.Set(v)
		}
		if canAct {
			if reduced || replacement && on {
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
		if d.lifted {
			if d.pressID == blk.ID {
				edge = tok.Selection.Border
			} else if d.mergeTarget == blk.ID {
				bg, edge = tok.Selection.Surface, tok.Selection.Border
				if !d.mergeAllowed {
					bg, edge = tok.Status.Danger.Surface, tok.Status.Danger.Border
				}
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
				} else if access.callback && d.lifted && d.mergeTarget == blk.ID {
					stackEdge = tok.Status.Info.Border
				}
				paintOrchMergedStack(p, r, tok.Surface.Base, stackEdge, tok.Radius.Control, tok.Traits.StrokeElevation, dir.Peek() == ui.RightToLeft)
			}
		})
	}

	pill.Children(func() {
		content := renderOrchPillContent(blk, turnIdx, access, batchProg, tok, colors.Peek().text)
		// Only the content glides. The pill and its native action hit targets
		// take their new slot immediately, including during rapid deletion.

		if settle != nil {
			content.Style(s.Dynamic(func() s.Attr {
				dx := 6 * settle.Get()
				if dir.Get() == ui.RightToLeft {
					dx = -dx
				}
				return s.Of(s.Pose(s.Transform{X: dx}), s.Opacity(1-.55*settle.Get()))
			}))
		}
		if canAct {
			ui.Show(hovered, func() {
				ui.OnCleanup(func() { activeHint.Set(&orchActionHint{}) })
				tok := *tokens.Peek()
				tray := ui.Row().
					Key("actions").
					Style(s.Position(s.Absolute), s.InsetStart(0), s.InsetEnd(0), s.Top(0), s.Bottom(0), s.Padding(0, orchPillInset),
						s.Align(s.Center), s.Justify(s.End), s.Gap(orchMicroBtnGap), s.Opacity(expandT.Get)).PassThrough(true).Disabled(func() bool { return !hovered() })
				actionCount := 0
				tray.Children(func() {
					action := func(key string, icon *ui.SVG, label string, tone theme.Tone, onClick func()) {
						actionCount++
						renderOrchMicroAction(state, blk.ID, tok, key+keyPart(blk.ID), icon, label, tone, reduced, activeHint, onClick)
					}
					if access.checkedOut {
						action("cancel-", icons.CornerUpLeft(),
							i18n.Text("composerOrchCancelCheckout", nil), tok.Status.Info, func() {
								if state.CancelCheckout() && o.Orchestration.OnChange != nil {
									o.Orchestration.OnChange()
								}
							})
						return
					}
					if o.Orchestration.OnSteer != nil && o.status != StatusSubmitting && !access.silentBatch {
						steerLabel, steerTone := "composerOrchSteer", tok.Status.Info
						if isBarrier {
							steerLabel, steerTone = "composerOrchSteerBarrier", tok.Status.Warning
						} else if isBatch {
							steerLabel = "composerOrchSteerBatch"
							_, steerTone, _ = batchPillTone(tok, batchProg)
						}
						action("steer-", icons.Zap(),
							i18n.Text(steerLabel, nil), steerTone, func() {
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
							i18n.Text("composerOrchCheckout", nil), neutralAction, func() {
								if state.CheckoutBlock(blk.ID) && o.Orchestration.OnChange != nil {
									o.Orchestration.OnChange()
								}
							})
						if isMerged {
							action("split-", icons.Ungroup(),
								i18n.Text("composerOrchSplit", nil), neutralAction, func() {
									if state.SplitBlock(blk.ID) && o.Orchestration.OnChange != nil {
										o.Orchestration.OnChange()
									}
								})
						}
					}
					if !isSystem {
						action("rm-", icons.X(),
							i18n.Text("composerOrchRemove", nil), tok.Status.Danger, func() {
								if _, ok := state.RemoveBlock(blk.ID); !ok {
									return
								}
								remaining := visibleOrchBlocks(state.orch.orchestration.Blocks, o.Orchestration.HideBatchCards)
								if hot.Peek() && state.orch.orchScroll.X() > 0 {
									state.orch.orchScrollAnchor = orchScrollAnchor{
										offset: state.orch.orchScroll.X(), viewportWidth: scroll.Bounds().W,
									}
								}
								if !reduced {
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
				if actionCount > 0 {
					ui.OnCleanup(func() {
						if content.Valid() {
							content.Mask()
						}
					})
					ui.Effect(func() {
						// Fade the last few DIPs of the visible title, then clear
						// only the content underneath the rendered buttons.
						contentWidth := pillW - 2*(orchPillInset+orchPillBorder)
						const fadeWidth float32 = 6
						actionWidth := float32(actionCount)*(orchMicroBtnSize+orchMicroBtnGap) - orchMicroBtnGap
						edge := contentWidth - actionWidth
						angle := float32(90)
						if dir.Get() == ui.RightToLeft {
							angle = 270
						}
						opaque := theme.WithAlpha8(tokens.Get().Text.Primary, 255)
						content.Mask(ui.Mask{Image: ui.LinearGradient{
							From:  opaque,
							To:    opaque.Alpha(1 - expandT.Get()),
							Angle: angle,
							Start: (edge - fadeWidth) / contentWidth,
							End:   edge / contentWidth,
						}})
					})
				}
			})
		}
	})
	visible := pill.InView(ui.InViewOptions{})
	return pill, func(t *orchPreviewTarget) {
		// A pointer hit is current even on the first frame, before InView
		// publishes the newly laid-out pill's visibility.
		pointer := hot.Get()
		if pointer || visible.Get() {
			t.consider(pill, blk, turnIdx, *activeHint.Get(), pointer)
		}
	}
}

func bindOrchReorderKeys(pill ui.Element, state *State, o OrchestrationOptions, blocks []composercore.TurnBlock, index int, dir ui.Reader[ui.Direction]) {
	id := blocks[index].ID
	bind := func(key ui.Key, insert int) {
		var beforeID string
		if insert < len(blocks) {
			beforeID = blocks[insert].ID
		}
		pill.OnShortcut(ui.Alt, key, func() {
			// The host can check out or update a block before shortcut delivery.
			q := &state.orch.orchestration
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
			if state.ReorderBlock(id, to) {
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

func renderOrchPillContent(blk composercore.TurnBlock, turnIdx int, access orchBlockAccess, batchProg composercore.BatchProgress, tok theme.Tokens, textCol s.Color) ui.Element {
	return ui.Row().Key("content").Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(4)).Children(func() {
		switch {
		case access.checkedOut:
			ui.Icon(icons.Pencil()).Style(s.Width(11), s.Height(11), s.TextColor(textCol), s.NoShrink(true)).AccessHidden(true)
			label := i18n.Text("composerOrchEditingPill", map[string]any{"index": turnIdx})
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
			label := blk.ShortLabel(0)
			if label == "" {
				label = i18n.Text("composerOrchBatchDefaultLabel", nil)
			}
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
				Style(s.Height(16)).Style(s.Padding(0, 4)).Style(s.Justify(s.Center)).Style(s.Background(fracBg)).Style(s.FontFeatures("tnum"))
			if stroked {
				fracPill.Style(s.BorderWidth(1), s.BorderColor(bTone.Border))
			}
		case access.callback:
			ui.Icon(icons.Bot()).Style(s.Width(11), s.Height(11), s.TextColor(tok.Status.Info.Text), s.NoShrink(true)).AccessHidden(true)
			label := blk.ShortLabel(0)
			if label == "" {
				label = i18n.Text("composerOrchCallbackBadge", nil)
			}
			ui.Text(label).Style(s.FontSize(tok.Typography.Caption), s.FontWeight(500), s.TextColor(textCol), s.MinWidth(0), s.Shrink(1), s.SingleLine(true), s.Ellipsis("…"))
			if len(blk.Messages) > 1 {
				tag.Tag(fmt.Sprintf("+%d", len(blk.Messages)), tag.Options{
					Tone:       func() tag.Tone { return tag.Processing },
					Size:       tag.Micro,
					Borderless: true,
				}).Style(s.Height(16)).Style(s.Padding(0, 4)).Style(s.Justify(s.Center)).Style(s.Background(neutralFace(tok, tok.Status.Info.Surface))).Style(s.FontFeatures("tnum"))
			}
		default:
			// Neutral turn number badge
			tag.Tag(fmt.Sprintf("%d", turnIdx), tag.Options{
				Tone:       func() tag.Tone { return tag.Neutral },
				Size:       tag.Micro,
				Borderless: true,
			}).Style(s.Size(16, 16)).Style(s.Padding(0)).Style(s.Justify(s.Center)).Style(s.Background(tok.Surface.Subtle)).Style(s.FontFeatures("tnum"))

			label := blk.ShortLabel(0)
			if label == "" {
				label = "…"
			}
			ui.Text(label).Style(s.FontSize(tok.Typography.Caption), s.FontWeight(500), s.TextColor(textCol), s.MinWidth(0), s.Shrink(1), s.SingleLine(true), s.Ellipsis("…"))

			if attCount := blockAttachmentCount(blk); attCount > 0 {
				ui.Row().Style(s.Align(s.Center), s.Gap(2), s.NoShrink(true)).Children(func() {
					ui.Icon(icons.Paperclip()).Style(s.Width(10), s.Height(10), s.TextColor(tok.Text.Muted)).AccessHidden(true)
					ui.Textf("%d", attCount).Style(s.FontSize(tok.Typography.Micro), s.FontWeight(600), s.FontFeatures("tnum"), s.TextColor(tok.Text.Muted), s.SingleLine(true))
				})
			}

			if len(blk.Messages) > 1 {
				tag.Tag(fmt.Sprintf("+%d", len(blk.Messages)), tag.Options{
					Tone:       func() tag.Tone { return tag.Neutral },
					Size:       tag.Micro,
					Borderless: true,
				}).Style(s.Height(16)).Style(s.Padding(0, 4)).Style(s.Justify(s.Center)).Style(s.Background(tok.Surface.Subtle)).Style(s.FontFeatures("tnum"))
			}
		}
	})
}

func renderOrchMicroAction(
	state *State,
	blockID string,
	tok theme.Tokens,
	key string,
	icon *ui.SVG,
	label string,
	tone theme.Tone,
	reduced bool,
	activeHint *ui.Signal[*orchActionHint],
	onClick func(),
) {
	b := button.IconButton(label, icon, button.Style{
		Size:    button.Mini,
		Variant: button.Quiet,
	}).Style(s.Width(orchMicroBtnSize), s.Height(orchMicroBtnSize)).Tooltip("").KeepFocus()

	b.Key(key)
	hint := &orchActionHint{icon: icon, label: label, tone: tone, underPointer: true}
	update := func(on bool) {
		if on {
			activeHint.Set(hint)
		} else if activeHint.Peek().label == label {
			activeHint.Set(&orchActionHint{})
		}
	}
	b.OnHover(update).OnFocus(update)
	hot := s.Of(s.Background(neutralFace(tok, tone.SurfaceHover)), s.TextColor(tone.Text))
	b.Style(s.TextColor(tok.Text.Muted), s.Hover(hot), s.Focused(hot), s.Pressed(hot))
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
		if !blocked() && state.canInteract != nil && state.canInteract() {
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
