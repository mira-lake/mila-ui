package composer

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/progressring"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func draftSlotAccent(tok theme.Tokens, palette composerPalette, planMode bool) s.Color {
	if planMode {
		return palette.plan.Mark
	}
	if tok.Traits.FlatRestingSurfaces {
		return tok.Selection.Mark
	}
	return tok.Action.Primary
}

func draftSlotIndicatorVisible(state *State, o resolvedOptions) bool {
	if state == nil || state.HasActiveCheckout() {
		return false
	}
	slots := resolveDraftBoxSlots(o.DraftBox)
	if slots < 2 {
		return false
	}
	return state.DraftSlotIndex() != 0 || state.hasOtherNonEmptyDraftSlot(slots)
}

func draftSlotIndicatorReserveWidth(state *State, o resolvedOptions, tok theme.Tokens) float32 {
	if !draftSlotIndicatorVisible(state, o) {
		return 0
	}
	slots := resolveDraftBoxSlots(o.DraftBox)
	if slots <= maxDraftBoxBarSlots {
		// 4 DIP horizontal padding each side + 3.5 DIP active bar + (slots-1) * (3 DIP bar + 3 DIP gap).
		return float32(math.Ceil(float64(8 + 3.5 + float32(slots-1)*6)))
	}
	// 4 DIP padding each side + 16 DIP progress ring + 3 DIP gap + "slots/slots" readout.
	box := &state.tray.draftBox
	if box.indicatorSlots == slots && box.indicatorFont == tok.Typography.Micro {
		return box.indicatorWidth
	}
	label := fmt.Sprintf("%d/%d", slots, slots)
	w := ui.ShapeRichText([]ui.Span{{Text: label}}, s.Of(s.FontSize(tok.Typography.Micro), s.FontWeight(600), s.FontFeatures("tnum")), 0).Width
	box.indicatorSlots, box.indicatorFont = slots, tok.Typography.Micro
	box.indicatorWidth = 8 + 16 + 3 + float32(math.Ceil(float64(w))) + 1
	return box.indicatorWidth
}

func renderDraftSlotIndicator(

	state *State,
	o resolvedOptions,
	tok theme.Tokens,
	palette composerPalette,
	expandRevealed *ui.Signal[bool],
	scrollInset ui.Reader[float32],
	reduced bool,
) {
	if !draftSlotIndicatorVisible(state, o) {
		return
	}
	slots := resolveDraftBoxSlots(o.DraftBox)
	active := state.DraftSlotIndex()
	plan := state.PlanMode && !o.DisablePlanMode

	accent := draftSlotAccent(tok, palette, plan)
	label := i18n.Text("composerDraftIndicatorLabel", map[string]any{
		"current": active + 1,
		"total":   slots,
	})

	ind := ui.Row().Key("draft-slot-indicator").
		Style(s.Position(s.Absolute), s.Top(2), s.ZIndex(1), s.Height(draftIndicatorHeight), s.Padding(0, 4), s.Radius(tok.Radius.Small), s.Align(s.Center), s.Gap(3), s.Background(tok.RestingSurface(palette.surface))).
		IgnoreInput(true).
		Role(ui.RoleStatus).Label(label)

	offset := ui.NewAnimated(0, ui.Animation{Duration: theme.DurationFast, Ease: ui.EaseOut})
	ui.Watch(expandRevealed.Get, func(on, _ bool) {
		v := float32(0)
		if on && !o.DisableExpand {
			v = composerExpandBadgeSize + draftIndicatorGap
		}
		if reduced {
			offset.Jump(v)
		} else {
			offset.Set(v)
		}
	})
	ind.Style(s.InsetEnd(func() float32 { return scrollInset.Get() + offset.Get() }))
	ind.Children(func() {
		if slots <= maxDraftBoxBarSlots {
			filledNeutral := tok.Text.Secondary
			emptyNeutral := tok.Border.Strong
			if tok.Traits.StrongBorders {
				filledNeutral = tok.Text.Primary
				emptyNeutral = tok.Text.Muted
			}
			for i := range slots {
				isActive := i == active
				hasContent := state.draftSlotHasContent(i)
				switch {
				case isActive && hasContent:
					ui.Box().Style(s.Width(3.5), s.Height(12), s.Radius(theme.RadiusPill), s.Background(accent)).AccessHidden(true)
				case isActive:
					fill := tok.Selection.Surface
					if plan {
						fill = palette.plan.Surface
					}
					fill = tok.RestingSurface(fill)
					ui.Box().Style(s.Width(3.5), s.Height(12), s.Radius(theme.RadiusPill), s.Background(fill), s.BorderWidth(1), s.BorderColor(accent)).AccessHidden(true)
				case hasContent:
					ui.Box().Style(s.Width(3), s.Height(10), s.Radius(theme.RadiusPill), s.Background(filledNeutral)).AccessHidden(true)
				default:
					ui.Box().Style(s.Width(3), s.Height(7), s.Radius(theme.RadiusPill), s.Background(emptyNeutral)).AccessHidden(true)
				}
			}
			return
		}

		theme.WithReducedMotion(readers.FlagOf(prop.True), func() {
			progressring.Ring(slots, active+1, progressring.Options{
				MaxSegments: 1,
				Size:        16,
				StrokeWidth: 2,
				Color:       func() s.Color { return accent },
				Label:       prop.Str(label),
			})
		}).Style(s.NoShrink(true))
		ui.Textf("%d/%d", active+1, slots).
			Style(s.FontSize(tok.Typography.Micro), s.FontWeight(600), s.FontFeatures("tnum"), s.LineHeight(1), s.TextColor(tok.Text.Muted), s.SingleLine(true)).AccessHidden(true)
	})
}

func visibleDraftPreviewBounds(total, active int) (start, end int, clippedStart, clippedEnd bool) {
	if total <= maxDraftBoxPreviewItems {
		return 0, total, false, false
	}
	start = max(0, active-1)
	if start+maxDraftBoxPreviewItems > total {
		start = total - maxDraftBoxPreviewItems
	}
	end = start + maxDraftBoxPreviewItems
	return start, end, start > 0, end < total
}

func renderDraftSlotPreview(

	card ui.Element,
	state *State,
	o resolvedOptions,
	tok theme.Tokens,
	palette composerPalette,
	reduced bool,
) {
	c := ui.Current()
	if state == nil {
		return
	}
	slots := resolveDraftBoxSlots(o.DraftBox)
	if o.disabled || o.DraftBox.HidePreview || slots < 2 ||
		state.HasActiveCheckout() {
		state.clearDraftPreviewImmediate()
		return
	}

	now := c.Now()
	holding := !state.tray.draftBox.previewUntil.IsZero() && now.Before(state.tray.draftBox.previewUntil)
	if holding {
		ui.OnCleanup(c.After(state.tray.draftBox.previewUntil.Sub(now), func() { state.Refresh() }))
	} else if !state.tray.draftBox.previewVisible {
		return
	}

	targetAlpha := float32(0)
	if holding {
		targetAlpha = 1
	}

	active := state.DraftSlotIndex()
	start, end, clippedStart, clippedEnd := visibleDraftPreviewBounds(slots, active)
	window := state.draftSlotSummariesRange(start, end, slots)
	prevChord, nextChord := resolveDraftShortcuts(o.DraftBox)
	shortcutHint := prevChord.Format(shortcut.PlatformAuto) + " / " + nextChord.Format(shortcut.PlatformAuto)

	panelW := func() float32 {
		winW := c.Size().Get().Width
		width := card.Size().Get().Width
		if width <= 0 {
			width = draftPreviewMaxWidth
		}
		return min(max(220, width), draftPreviewMaxWidth, max(0, winW-24))
	}

	ui.AttachTo(card, ui.Placement{Side: ui.SideTop, Align: s.Center, Offset: 6, EdgeMargin: 12}, func(panel ui.Element) {
		panel.Key("draft-slot-preview").Style(s.Position(s.Absolute), s.Width(panelW), s.Padding(8, 10), s.Gap(6), s.Overflow(s.Clip)).IgnoreInput(true).Role(ui.RoleStatus)

		panel.Style(tok.FloatingStyle())

		if !holding && reduced {
			state.tray.draftBox.previewVisible = false
			panel.Hidden(true)
			return
		}
		if !reduced {
			from, dur, ease := float32(0), theme.DurationFast, ui.EaseOut
			if !holding {
				from, dur, ease = 1, overlay.ExitDuration, ui.EaseIn
				ui.OnCleanup(c.After(dur, func() { state.tray.draftBox.previewVisible = false; state.Refresh() }))
			}
			alpha := animateEntry(from, targetAlpha, ui.Animation{Duration: dur, Ease: ease})
			panel.Style(s.Opacity(alpha.Get))
		}
		panel.Children(func() {
			// Compact header row
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
				ui.Row().Style(s.MinWidth(0), s.Shrink(1), s.Align(s.Center), s.Gap(5)).Children(func() {
					ui.Icon(icons.Layers()).Style(s.Width(12), s.Height(12), s.TextColor(tok.Text.Muted), s.NoShrink(true)).AccessHidden(true)
					ui.Text(i18n.Text("composerDraftBoxTitle", nil)).
						Style(s.FontSize(tok.Typography.Caption), s.FontWeight(600), s.TextColor(tok.Text.Secondary), s.SingleLine(true))
					ui.Textf("%d/%d", active+1, slots).
						Style(s.FontSize(tok.Typography.Micro), s.FontWeight(600), s.FontFeatures("tnum"), s.TextColor(tok.Text.Muted), s.SingleLine(true))
				})
				ui.Text(shortcutHint).
					Style(s.FontSize(tok.Typography.Micro), s.FontWeight(500), s.TextColor(tok.Text.Muted), s.SingleLine(true), s.NoShrink(true))
			})

			// Horizontal strip of compact slot previews
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(6)).Children(func() {
				if clippedStart {
					ui.Text("…").Style(s.FontSize(tok.Typography.Micro), s.TextColor(tok.Text.Muted), s.NoShrink(true)).AccessHidden(true)
				}
				for _, slot := range window {
					bg, border, numBg, numInk, textInk := tok.RestingSurface(tok.Surface.Subtle), tok.Border.Subtle, tok.RestingSurface(tok.Surface.Base), tok.Text.Muted, tok.Text.Secondary
					if slot.Active {
						numBg = tok.RestingSurface(tok.Selection.Mark)
						bg, border, numInk, textInk = tok.RestingSurface(tok.Selection.Surface), tok.Selection.Border, theme.ContrastPole(numBg), tok.Selection.Text
					}

					cell := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Height(26), s.Padding(0, 7), s.Radius(tok.Radius.Control), s.Align(s.Center), s.Gap(5), s.Background(bg), s.BorderWidth(1), s.BorderColor(border))
					cell.Children(func() {
						numBadge := ui.Row().Style(s.Width(15), s.Height(15), s.Radius(tok.Radius.Small), s.Background(numBg), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true))
						if slot.Active {
							if edge := tok.SelectionOutline(); edge.A > 0 {
								numBadge.Style(s.BorderWidth(1), s.BorderColor(edge))
							}
						}
						numBadge.Children(func() {
							ui.Textf("%d", slot.Index+1).
								Style(s.FontSize(tok.Typography.Micro), s.FontWeight(600), s.FontFeatures("tnum"), s.LineHeight(1), s.TextColor(numInk), s.SingleLine(true))
						})

						render := func(slot DraftSlotSummary) {
							summary := slot.Preview
							if summary == "" {
								if slot.AttachmentCount > 0 {
									summary = i18n.Text("composerDraftAttachmentOnly", map[string]any{"count": slot.AttachmentCount})
								} else {
									summary = i18n.Text("composerDraftEmpty", nil)
									if !slot.Active {
										textInk = tok.Text.Muted
									}
								}
							}
							weight := 400
							if slot.Active {
								weight = 600
							}
							ui.Text(summary).Style(s.FontSize(tok.Typography.Caption), s.FontWeight(s.Weight(
								weight)), s.TextColor(textInk), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))

							if slot.AttachmentCount > 0 && slot.Preview != "" {
								ui.Row().Style(s.Align(s.Center), s.Gap(2), s.NoShrink(true)).Children(func() {
									ui.Icon(icons.Paperclip()).Style(s.Width(10), s.Height(10), s.TextColor(tok.Text.Muted)).AccessHidden(true)
									ui.Textf("%d", slot.AttachmentCount).
										Style(s.FontSize(tok.Typography.Micro), s.FontFeatures("tnum"), s.TextColor(tok.Text.Muted), s.SingleLine(true))
								})
							}
						}
						if slot.Active {
							var current DraftSlotSummary
							version := readers.VersionMemo(func() bool {
								state.changes.Get()
								next := state.activeDraftSlotSummary(slot.Index)
								changed := current != next
								current = next
								return changed
							})
							ui.Dynamic(func() { version.Get(); render(current) })
						} else {
							render(slot)
						}
					})
				}
				if clippedEnd {
					ui.Text("…").Style(s.FontSize(tok.Typography.Micro), s.TextColor(tok.Text.Muted), s.NoShrink(true)).AccessHidden(true)
				}
			})
		})
	})
}
