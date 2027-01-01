package composer

import (
	"math"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/composerface"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func orchLabel(label, fallbackKey string) prop.Text {
	if label != "" {
		return prop.Str(label)
	}
	return composerText(fallbackKey, nil)
}

func orchBarrierLabel(label string) prop.Text {
	return composerDetail(prop.Str(label), composerText("composerOrchBarrierBadge", nil))
}

const (
	orchRailHeightGhost float32 = 28
	orchRailHeightCard  float32 = 38
	orchRailOutsideGap  float32 = 4
	orchRailBorder      float32 = 1
	orchTrackInset      float32 = 4
	orchTrackGap        float32 = 4
	orchSeparatorWidth  float32 = 10
	orchSummaryPad      float32 = 2
	orchSummaryFeatures         = "tnum"
	orchLabelGap        float32 = 5
	orchNarrowGap       float32 = 4
	orchNarrowPad       float32 = 4
	orchTrayInset       float32 = 12

	orchRemovalDuration = 150 * time.Millisecond
)

// Keep the samples and the small width cache on the composer mount, above
// the queue revision that replaces the rail on every batch progress update.
type orchSummaryMetrics struct {
	shell   ui.Reader[ui.Size]
	widths  textmeasure.Table
	compact ui.Reader[float32]
}

func newOrchSummaryMetrics(shell ui.Element, tokens ui.Reader[*theme.Tokens]) *orchSummaryMetrics {
	c := ui.Current()
	m := &orchSummaryMetrics{shell: shell.Size(), widths: textmeasure.Table{Cap: 8}}
	m.compact = ui.NewMemo(func() float32 {
		typ := tokens.Get().Typography
		messages := i18n.Text("composerOrchSummaryCompact", map[string]any{"turns": 888, "messages": 888})
		batches := i18n.Text("composerOrchSummaryWithBatchesCompact", map[string]any{"turns": 888, "batches": 888})
		return max(m.width(c, typ, messages), m.width(c, typ, batches))
	})
	return m
}

// Match tag.Micro's regular label and reserve one DIP for layout rounding.
func (m *orchSummaryMetrics) width(c *ui.Context, typ theme.TypographyTokens, text string) float32 {
	w := textmeasure.WidthIn(c, &m.widths, text, typ.UIFont, typ.Micro, style.Regular, orchSummaryFeatures)
	return float32(math.Ceil(float64(w))) + 2*(orchSummaryPad+theme.BorderWidthBase) + 1
}

func renderOrchSummaryTag(tok theme.Tokens, paused bool, label, tip func() string, width func() float32) ui.Element {
	pillBg := tok.Surface.Subtle
	tagTone := tag.Neutral
	if paused {
		pillBg = neutralFace(tok, tok.Surface.Base)
		tagTone = tag.Warning
	}
	tagOpts := tag.Options{
		Tone:       func() tag.Tone { return tagTone },
		Size:       tag.Micro,
		Pill:       true,
		Borderless: !paused,
	}
	pill := tag.Tag(label, tagOpts).Style(style.Width(width), style.Height(18),
		style.Padding(style.Pad(0, orchSummaryPad, 0, orchSummaryPad).Logical()), style.Justify(style.Center),
		style.Background(pillBg), style.FontFeatures(orchSummaryFeatures)).Tooltip(tip)
	if paused {
		pill.Style(style.BorderWidth(theme.BorderWidthBase), style.BorderColor(tok.Status.Warning.Border))
	}
	return pill
}

var orchRevealAnim = ui.Animation{Duration: theme.DurationFast, Ease: ui.EaseOut}

type orchScrollAnchor struct {
	offset, viewportWidth float32
}

// Keep the successor under the pointer for repeated removals. Release the
// extra reach in place, without replacing a track that may own a drag.
func holdRemovalAnchor(state *State, scroll, track ui.Element) {
	anchor := &state.orch.orchScrollAnchor
	saved := *anchor
	reach := ui.NewSignal(saved.offset + saved.viewportWidth)
	track.Style(style.MinWidth(reach.Get))
	release := func() {
		if *anchor == saved {
			*anchor = orchScrollAnchor{}
			reach.Set(0)
		}
	}
	scroll.OnHover(func(in bool) {
		if !in {
			release()
		}
	})
	drag := &state.orch.orchDrag
	ui.Watch(func() bool {
		if reach.Get() == 0 {
			return false
		}
		drag.changes.Get()
		w := scroll.Size().Get().Width
		return drag.lifted || w > 0 && (w != saved.viewportWidth || state.orch.orchScroll.X() != saved.offset)
	}, func(expired, _ bool) {
		if expired {
			release()
		}
	})
}

type orchRemovalMotion struct {
	started   time.Time
	successor string
	remaining int
}

func (m *orchRemovalMotion) unsettled(remaining int, instant bool) float32 {
	c := ui.Current()
	if m.started.IsZero() {
		return 0
	}
	elapsed := c.Now().Sub(m.started)
	if instant || m.remaining != remaining || elapsed >= orchRemovalDuration {
		*m = orchRemovalMotion{}
		return 0
	}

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
	// Enabled turns on the orchestration queue rail, pause/resume toggle, block checkout, and follow-up shortcuts.
	Enabled bool
	// Placement selects whether the orchestration rail sits above the card or inside the card's top band.
	Placement OrchestrationPlacement
	// Paused holds the caller-owned master pause state of the orchestration
	// queue. While paused, the rail highlights in warning styling and the
	// leftmost control switches to an amber resume button.
	Paused prop.Bool
	// HasInFlightWork reports that background work is still running even when
	// the queue has no blocks yet, keeping the master pause toggle reachable.
	HasInFlightWork prop.Bool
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
	// SteerDisabledReason returns a reason to disable the inline OnSteer action
	// for a block. The action hint and accessible description show the reason.
	// The callback may read signals but must not modify state. A nil
	// callback or empty reason leaves the action enabled.
	SteerDisabledReason func(TurnBlock) string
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
	state *State,
	o resolvedOptions,
	metrics *orchSummaryMetrics,
	tokens ui.Reader[*theme.Tokens],
	dir ui.Reader[ui.Direction],
	rtl ui.Reader[bool],
	tok theme.Tokens,
	inCard bool,
	inCardPadX float32,
	narrow bool,
	reducedReader ui.Reader[bool],
	paused bool,
	inFlight bool,
) {
	c := ui.Current()
	if state == nil {
		return
	}
	reduced := reducedReader.Peek() || !c.WindowActive().Peek() || o.disabled
	railH := orchRailHeightGhost
	if inCard {
		railH = orchRailHeightCard
	}
	var blocks []composercore.TurnBlock
	if o.Orchestration.Enabled {
		blocks = visibleOrchBlocks(state.orch.orchestration.Blocks, o.Orchestration.HideBatchCards)
	}
	revealID := state.orch.orchRevealID
	state.orch.orchRevealID = ""
	showPauseToggle := o.Orchestration.OnPausedChange != nil || paused
	showEmptyRail := showPauseToggle && (paused || inFlight)
	d := &state.orch.orchDrag
	moving := state.orch.orchRemoval.unsettled(len(blocks), reduced || !o.Orchestration.Enabled || o.disabled || d.lifted)
	// A replacement rail can mount before the previous rail's cleanup.
	// Its slots and pointer capture always belong to the new controls.
	*d = orchDragState{changes: ui.NewSignal(0)}
	var fade *ui.Animated
	if moving > 0 {
		anim := ui.Animation{Duration: orchRemovalDuration, Ease: ui.EaseOut}
		if len(blocks) == 0 {
			// Preserve the last slot in the removal frame. Start collapsing
			// once the now-empty rail has its own layout.
			fade = ui.NewAnimated(moving, anim)
			ui.OnFrame(func(ui.Frame) bool { fade.Set(0); return false })
		} else {
			fade = animateEntry(moving, 0, anim)
		}
	}
	if len(blocks) == 0 {
		state.orch.closeOverview()
	}
	if !o.Orchestration.Enabled || (len(blocks) == 0 && !showEmptyRail) {
		state.orch.orchFocusID = ""
		state.orch.orchPreview = orchPreviewState{}
		state.orch.orchScrollAnchor = orchScrollAnchor{}
		d.resetActive()
		if moving > 0 {
			// Collapse the last rail's space along with its contribution to the
			// parent layout's gap or outside inset.

			if inCard {
				ui.Box().Style(style.Height(func() float32 { return railH * fade.Get() }))
			} else {
				ui.Box().Style(style.Height(func() float32 { return (railH + orchRailOutsideGap) * fade.Get() }))
			}
		}
		return
	}

	// The rail outlives individual editor frames and their completion results.
	o.compItems = nil
	o.compCategories = nil
	disabled := o.disabled
	reduceMotion := ui.NewMemo(func() bool { return reducedReader.Get() || !c.WindowActive().Get() || disabled })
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
	var trackEl, scrollView ui.Element
	pills := make([]ui.Element, len(blocks))
	more := composerface.PopupFlag(&state.orch.orchMoreOpen)
	ui.Watch(more.Get, func(open, _ bool) {
		if !open {
			state.orch.closeOverview()
		}
	})
	previews := make([]func(*orchPreviewTarget), len(blocks))
	pillW := orchPillWidth
	if narrow {
		pillW = orchPillWidthNarrow
	}

	buildRail := func() {
		rail = ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Height(railH), style.Align(style.Center), style.Gap(6))
		if inCard {
			// Edge-to-edge integrated top header shelf with a single full-width
			// bottom hairline inside the card border.
			rail.Style(style.Padding(4, inCardPadX, 5, inCardPadX), style.BorderWidth(0, 0, orchRailBorder, 0), style.BorderColor(tok.Border.Subtle))
		} else if o.TopTray != nil {
			rail.Style(style.Padding(0, 8, 0, 8), style.Radius(tok.Radius.Card))
		} else {
			rail.Style(style.Padding(0, 12, 0, 12), style.Margin(0, 0, orchRailOutsideGap, 0), style.Radius(tok.Radius.Card))
		}

		if narrow {
			rail.Style(style.Gap(orchNarrowGap))
			if inCard {
				rail.Style(style.Padding(4, orchNarrowPad, 5, orchNarrowPad))
			} else {
				rail.Style(style.Padding(0, orchNarrowPad))
			}
		}

		hot := ui.NewSignal(false).OwnedWrite()
		rail.OnHover(hot.Set)
		if paused {
			if inCard {
				rail.Style(ui.LiveOpacity(1.0), style.BorderWidth(0, 0, orchRailBorder, 0), style.BorderColor(tok.Status.Warning.Border))
			} else {
				rail.Style(ui.LiveOpacity(1.0), style.BorderWidth(orchRailBorder), style.BorderColor(tok.Status.Warning.Border),
					style.Background(neutralFace(tok, tok.Status.Warning.Surface)))
			}
		} else if !inCard {
			awake := ui.NewAnimated(0, ui.Animation{Duration: 145 * time.Millisecond, Ease: ui.EaseOut})
			ui.Watch(func() bool { return hot.Get() || rail.FocusWithin() || more.Get() || state.HasActiveCheckout() }, func(on, _ bool) {
				v := float32(0)
				if on {
					v = 1
				}
				if reducedReader.Peek() {
					awake.Jump(v)
				} else {
					awake.Set(v)
				}
			})
			rail.Style(style.BorderWidth(orchRailBorder), style.Dynamic(func() style.Attr {
				v := awake.Get()
				tok := tokens.Get()
				return style.Of(style.Opacity(.92+.08*v), style.BorderColor(theme.ScaleAlpha(tok.Border.Subtle, v)), style.Background(tok.RestingSurface(theme.ScaleAlpha(tok.Surface.Base, v))))
			}))
		}

		rail.Children(func() {
			labelInk := tok.Text.Muted
			if paused {
				labelInk = tok.Status.Warning.Text
			}
			labelKey := "composerOrchLabel"
			if paused {
				labelKey = "composerOrchPausedLabel"
			}
			labelText := composerText(labelKey, nil)
			summaryW := func() float32 {
				if narrow {
					return metrics.compact.Get()
				}
				// Leave room for spaced units and English plurals on regular rails.
				return max(90, metrics.compact.Get()+14)
			}
			// On a narrow rail give the first card and visible actions
			// priority over the status word, then over the count tag.
			room := func() float32 {
				w := metrics.shell.Get().Width - 2*orchRailBorder
				if !inCard && o.TopTray != nil {
					w -= 2 * orchTrayInset
				}
				if showPauseToggle {
					w -= button.Compact.Height() + orchNarrowGap
				}
				return w - 2*orchNarrowPad - button.Compact.Height() - 3*orchNarrowGap -
					theme.BorderWidthBase - orchTrackInset - pillW
			}
			showSummary := func() bool {
				return !narrow || room() >= summaryW()
			}
			showLabel := func() bool {
				if !narrow || len(blocks) == 0 {
					return true
				}
				if !paused {
					return false
				}
				typ := tokens.Get().Typography
				w := textmeasure.WidthIn(c, &metrics.widths, labelText(), typ.UIFont, typ.Caption, style.Semibold, "")
				return room() >= summaryW()+orchLabelGap+w
			}
			var summary, summaryTip, hiddenCount prop.Text
			if len(blocks) > 0 {
				batches := state.orch.orchestration.BatchCount()
				summaryKey, tipKey := "composerOrchSummary", "composerOrchSummaryTooltip"
				args := map[string]any{"turns": state.orch.orchestration.TurnCount()}
				if batches > 0 && !o.Orchestration.HideBatchCards {
					summaryKey, tipKey = "composerOrchSummaryWithBatches", "composerOrchSummaryWithBatchesTooltip"
					args["batches"] = batches
				} else {
					args["messages"] = state.orch.orchestration.MessageCount()
				}
				summary = func() string {
					full := i18n.Text(summaryKey, args)
					if metrics.width(c, tokens.Get().Typography, full) <= summaryW() {
						return full
					}
					return i18n.Text(summaryKey+"Compact", args)
				}
				summaryTip = func() string {
					tip := i18n.Text(tipKey, args)
					if showLabel() {
						return tip
					}
					return labelText() + " · " + tip
				}
				if narrow {
					hiddenCount = func() string {
						if showSummary() {
							return ""
						}
						return summaryTip()
					}
				}
			}
			// Pass the count to exactly one action when the inline tag cannot fit.
			if showPauseToggle {
				renderOrchPauseToggle(state, o, tok, paused, hiddenCount)
				hiddenCount = nil
			}
			ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(orchLabelGap)).Children(func() {
				if !narrow || paused || len(blocks) == 0 {
					ui.Text(labelText).Hidden(func() bool { return !showLabel() }).
						Style(style.FontSize(tok.Typography.Caption), style.FontWeight(style.Semibold), style.TextColor(labelInk), style.SingleLine(true), style.NoShrink(true))
				}
				if summary != nil {
					renderOrchSummaryTag(tok, paused, summary, summaryTip, summaryW).
						Hidden(func() bool { return !showSummary() })
				}
			})

			rule := divider.Divider(divider.Options{Orientation: ui.Vertical, Length: 14, Decorative: true})
			if paused {
				rule.Style(style.Background(tok.Status.Warning.Border))
			}

			if len(blocks) == 0 {
				emptyKey := "composerOrchInFlightEmpty"
				if paused {
					emptyKey = "composerOrchPausedEmpty"
				}
				ui.Text(composerText(emptyKey, nil)).
					Style(style.FontSize(tok.Typography.Caption), style.TextColor(labelInk), style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"))
				return
			}

			// Horizontally scrollable single-row block track (strictly constant height!)
			trackH := orchRailHeightGhost
			var revealPill ui.Element
			scrollView = ui.ScrollView().
				Key("orch-scroll").
				Style(style.Direction(style.Horizontal), style.Overflow(style.ScrollX), style.Grow(1), style.MinWidth(0),
					style.Height(trackH)).Scrollbars(false).TrackScroll(state.orch.orchScroll)
			bindDockEdges(scrollView, state.orch.orchScroll, tokens, dir)
			scrollView.Children(func() {
				track := ui.Row().Key("orch-track").Style(style.Height(trackH), style.Align(style.Center), style.Gap(orchTrackGap), style.Padding(0, orchTrackInset)).Disabled(o.disabled)
				trackEl = track
				if o.disabled || o.readOnly || revealID != "" {
					state.orch.orchScrollAnchor = orchScrollAnchor{}
				} else if state.orch.orchScrollAnchor.offset > 0 {
					holdRemovalAnchor(state, scrollView, track)
				}

				turnIdx := 0
				track.Children(func() {
					for i, blk := range blocks {
						if i > 0 {
							ui.Icon(func() *ui.SVG {
								d.changes.Get()
								if d.lifted && d.drop.kind == orchMove && d.drop.slot == i {
									return nil
								}
								return forwardChevron(dir.Get())
							}).Style(style.Width(orchSeparatorWidth), style.Height(orchSeparatorWidth), style.TextColor(tok.Text.Muted), style.NoShrink(true)).AccessHidden(true)
						}

						if blk.Kind == composercore.TurnBlockMessage && blk.Source == composercore.TurnSourceUser {
							turnIdx++
						}

						var settle *ui.Animated
						if i >= firstMoving {
							settle = fade
						}
						pill, actionHint := renderOrchBlockPill(state, o, blk, blocks, i, turnIdx, pillW, tokens, dir, reduceMotion, settle, i == firstMoving, scrollView)
						pills[i] = pill
						previews[i] = actionHint
						if blk.ID == revealID {
							revealPill = pill
						}
					}
					renderOrchDragOrigin(state, blocks, tokens, rtl.Peek(), trackH)
					if moving > 0 {
						// The unused tail slot folds away without reserving scroll space.
						slotPitch := pillW + orchSeparatorWidth + 2*orchTrackGap
						ui.Box().
							Key("orch-removal-tail").
							Style(style.Position(style.Absolute), style.InsetStart(orchTrackInset+float32(len(blocks))*slotPitch),
								style.Top((trackH-orchPillHeight)/2), style.Width(pillW), style.Height(orchPillHeight), style.Radius(tok.Radius.Control),
								style.Background(neutralFace(tok, tok.Surface.Raised)), style.BorderWidth(orchPillBorder), style.BorderColor(tok.Border.Subtle),
								style.Dynamic(func() style.Attr {
									v := fade.Get()
									return style.Of(style.Opacity(.6*v), style.Pose(style.Transform{ScaleX: .94 + .06*v, ScaleY: .92 + .08*v}))
								})).IgnoreInput(true).AccessHidden(true)
					}
				})
			})
			if revealPill.Valid() {
				var anim *ui.Animation
				if !reduced {
					anim = &orchRevealAnim
				}
				revealPill.ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: true, Animation: anim})
			}

			// Trailing ··· batch range-merge / overview popover button
			renderOrchMoreButton(state, o, tokens, tok, more, hiddenCount)
		})
	}

	if !inCard && o.TopTray != nil {
		// Match WorkingBar's 12-DIP horizontal inset via outer padding so the 3-layer stack aligns symmetrically.
		ui.Box().Key("orchestration-rail-inset").Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(0, orchTrayInset, orchRailOutsideGap, orchTrayInset)).Children(buildRail)
	} else {
		buildRail()
	}
	state.orch.orchFocusID = ""

	stepOrchDrag(state, o, scrollView, trackEl, pills, blocks, reducedReader, rtl)
	gate := overlay.TrackAvailability(rail, nil, nil)
	previewHidden := ui.NewMemo(func() bool {
		a := gate.Get()
		return a.Hidden || !a.InView && rail.Size().Get().Height > 0
	})

	timer := ui.NewSignal(0)
	ui.Dynamic(func() {
		timer.Get()
		d.changes.Get()
		more.Get()
		if d.lifted {
			state.orch.orchPreview = orchPreviewState{}
			if !previewHidden.Get() && d.drop.kind != orchOutside {
				renderOrchDrop(state, scrollView, pills, blocks, *tokens.Get())
			}
			return
		}
		var target orchPreviewTarget
		for _, consider := range previews {
			consider(&target)
		}
		renderOrchPreview(state, rail, previewHidden.Get(), blocks, target, o, *tokens.Get(), reduceMotion.Get())
		pv := &state.orch.orchPreview
		if pv.id != "" && target.frame.block.ID == "" {
			delay := overlay.HoverPreviewCloseDelay
			exiting := pv.exit != nil
			if exiting {
				delay = overlay.ExitDuration
			}
			ui.OnCleanup(c.After(delay, func() {
				if exiting {
					*pv = orchPreviewState{}
				}
				timer.Set(timer.Peek() + 1)
			}))
		}
	})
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

func orchRailAction(label, hiddenCount prop.Text, icon *ui.SVG, face button.Style) ui.Element {
	if hiddenCount == nil {
		return button.IconButton(label, icon, face)
	}
	// IconButton binds its tooltip once. Keep the action name stable when
	// the count moves between the rail and that tooltip.
	tip := ui.NewMemo(func() string {
		if count := hiddenCount(); count != "" {
			return label() + " · " + count
		}
		return label()
	})
	return button.IconButton(tip.Get, icon, face).Label(label)
}

func renderOrchPauseToggle(state *State, o resolvedOptions, tok theme.Tokens, paused bool, hiddenCount prop.Text) {
	icon := icons.Pause()
	tipKey := "composerOrchPauseToggle"
	if paused {
		icon = icons.Play()
		tipKey = "composerOrchResumeToggle"
	}
	disabled := o.disabled || o.readOnly || o.Orchestration.OnPausedChange == nil

	btn := orchRailAction(composerText(tipKey, nil), hiddenCount, icon, button.Style{
		Size:     button.Compact,
		Variant:  button.Quiet,
		Selected: prop.Flag(paused),
	}).Disabled(disabled).KeepFocus()
	if disabled {
		return
	}
	ink := tok.Text.Muted
	if paused {
		btn.Style(style.Hover(style.Background(neutralFace(tok, tok.Status.Warning.SurfaceHover))),
			style.Background(tok.Status.Warning.Surface), style.BorderWidth(1), style.BorderColor(tok.Status.Warning.Border))
		ink = tok.Status.Warning.Text
		oledToneControl(tok, btn, tok.Status.Warning)
	} else {
		btn.Style(style.Hover(style.Background(neutralFace(tok, tok.Surface.Hover)), style.BorderColor(tok.Border.Strong), style.TextColor(tok.Text.Primary)),
			style.Background(tok.Action.Secondary), style.BorderWidth(1), style.BorderColor(tok.Border.Control))
		oledControl(tok, btn, true, false)
	}
	btn.Style(style.Cursor(style.CursorPointer), style.TextColor(ink))
	mount.BindGuardedClick(btn, func() bool {
		return state.canInteract != nil && state.canInteract()
	}, func() {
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

func checkoutCommitReader(shortcut SubmitShortcut, short bool) prop.Text {
	return func() string { return checkoutCommitLabel(shortcut, short) }
}

// renderCheckoutBanner renders the ultra-slim in-place checkout banner inside
// the top of the composer card whenever a queued block is checked out for
// editing, showing auto-stash status plus shortcut-aware Save and Esc Cancel triggers.
func renderCheckoutBanner(f *composerFrame, dir ui.Reader[ui.Direction]) {
	state, o, tok, narrow := f.state, f.o, *f.tok, f.narrow
	if !state.HasActiveCheckout() {
		return
	}
	turnPos := state.checkoutTurnPosition()
	title := composerText("composerOrchEditingBanner", map[string]any{"index": turnPos})
	checkout := state.orch.orchestration.Checkout
	merged := len(checkout.Original.Messages) > 1
	if merged && narrow {
		title = composerText("composerOrchTurnTitle", map[string]any{"index": turnPos})
	}
	stashedHint := composerText("composerOrchStashedHint", nil)
	cancelFullTip := composerText("composerOrchCancelBtn", nil)
	cancelText := cancelFullTip
	if narrow {
		cancelText = composerText("composerOrchCancelShortBtn", nil)
	}
	saveFullTip := checkoutCommitReader(o.SubmitShortcut, false)
	saveText := saveFullTip
	if narrow {
		saveText = checkoutCommitReader(o.SubmitShortcut, true)
	}

	surfaceBase := tok.Surface.Base
	selectionBorder := tok.Selection.Border
	actionDisabled := o.disabled || o.readOnly
	onOrchChange := o.Orchestration.OnChange
	preparing := f.preparing

	banner := surface.Banner(surface.BannerOptions{
		Tone:       func() surface.BannerTone { return surface.BannerInfo },
		Icon:       func() *ui.SVG { return icons.Pencil() },
		Borderless: true,
		Message:    title,
		Actions: func() {
			if merged {
				renderCheckoutNavigation(state, o, tok, actionDisabled || preparing, dir)
			}
			if state.HasStashedDraft() && !narrow {
				tag.Tag(stashedHint, tag.Options{
					Tone: func() tag.Tone { return tag.Neutral },
					Size: tag.Micro,
					Pill: true,
				}).Style(style.Height(18), style.Padding(0, 6), style.Background(surfaceBase), style.BorderWidth(1), style.BorderColor(selectionBorder))
			}
			ui.Spacer().Style(style.MinWidth(0))
			ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(5)).Children(func() {
				cancelBtn := button.Button(cancelText, button.Options{
					Style: button.Style{
						Size:    button.Mini,
						Variant: button.Quiet,
					},
				}).Disabled(actionDisabled).Label(cancelFullTip).KeepFocus()
				if narrow {
					cancelBtn.Tooltip(cancelFullTip)
				}
				capture := func() func() bool { return state.captureCheckout() }
				cancelBlocked := mount.GuardTargetRelease(cancelBtn, capture)
				cancelBtn.OnClick(func() {
					if !cancelBlocked() && state.CancelCheckout() && onOrchChange != nil {
						onOrchChange()
					}
				})

				saveBtn := button.Button(saveText, button.Options{
					Style: button.Style{
						Size:    button.Mini,
						Variant: button.Primary,
					},
				}).Disabled(actionDisabled || preparing).Label(saveFullTip).KeepFocus()
				if narrow {
					saveBtn.Tooltip(saveFullTip)
				}
				saveBlocked := mount.GuardTargetRelease(saveBtn, capture)
				saveBtn.OnClick(func() {
					if !saveBlocked() && state.CommitCheckout() && onOrchChange != nil {
						onOrchChange()
					}
				})
			})
		},
	}).Style(style.Width(style.Fill), style.Height(26), style.Padding(0, 8), style.Radius(tok.Radius.Control), style.Gap(6),
		style.Background(tok.Selection.Surface), style.BorderWidth(1), style.BorderColor(selectionBorder))
	if merged {
		banner.Style(style.Wrap(false))
	}
	if narrow && state.HasStashedDraft() {
		banner.Tooltip(composerDetail(title, stashedHint))
	}
}

func renderCheckoutNavigation(state *State, o resolvedOptions, tok theme.Tokens, disabled bool, dir ui.Reader[ui.Direction]) {
	checkout := state.orch.orchestration.Checkout
	index, count := checkout.MessageIndex, len(checkout.Original.Messages)
	position := composerText("composerOrchMessagePosition", map[string]any{"index": index + 1, "count": count})
	step := func(target int, icon func(ui.Direction) *ui.SVG, key string) {
		valid := target >= 0 && target < count
		label := composerText(key, nil)
		tip := label
		if valid {
			if preview := draftFirstLinePreview(checkout.MessagePreview(target)); preview != "" {
				tip = composerDetail(label, prop.Str(preview))
			}
		}
		btn := button.Button(tip, button.Options{
			Icon:     func() *ui.SVG { return icon(dir.Get()) },
			Style:    button.Style{Size: button.Mini, Variant: button.Quiet, IconOnly: true},
			Progress: true,
		}).Label(label).Disabled(disabled || !valid).KeepFocus()
		button.BindClick(btn, func() func() bool { return state.captureCheckout() }, func() {
			if !disabled && valid && !readers.PeekBool(o.ReadOnly) && state.canInteract != nil && state.canInteract() {
				state.selectCheckoutMessage(target)
			}
		})
	}
	ui.Row().Style(style.Align(style.Center), style.NoShrink(true), style.Gap(theme.SpaceMicro)).Children(func() {
		step(index-1, backwardChevron, "composerOrchPreviousMessage")
		ui.Text(position).Style(style.FontSize(tok.Typography.Caption), style.FontFeatures("tnum"), style.TextColor(tok.Text.Primary), style.SingleLine(true))
		step(index+1, forwardChevron, "composerOrchNextMessage")
	})
}
