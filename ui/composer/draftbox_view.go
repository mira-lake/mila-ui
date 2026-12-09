package composer

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/progressring"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func draftSlotAccent(tok theme.Tokens, palette composerPalette, planMode bool) ui.Color {
	if planMode {
		return palette.plan.Mark
	}
	if tok.Mode == theme.AppearanceBlack {
		return tok.Selection.Mark
	}
	return tok.Action.Primary
}

func draftSlotIndicatorVisible(state *State, o Options) bool {
	if state == nil || o.DraftBox.Disabled || state.HasActiveCheckout() {
		return false
	}
	slots := resolveDraftBoxSlots(o.DraftBox)
	if slots < 2 {
		return false
	}
	return state.DraftSlotIndex() != 0 || state.hasOtherNonEmptyDraftSlot(slots)
}

func draftSlotIndicatorReserveWidth(c *ui.Context, state *State, o Options) float32 {
	tok := theme.TokensOf(c)
	if !draftSlotIndicatorVisible(state, o) {
		return 0
	}
	slots := resolveDraftBoxSlots(o.DraftBox)
	if slots <= maxDraftBoxBarSlots {
		// 4 DIP horizontal padding each side + 3.5 DIP active bar + (slots-1) * (3 DIP bar + 3 DIP gap).
		return float32(math.Ceil(float64(8 + 3.5 + float32(slots-1)*6)))
	}
	// 4 DIP padding each side + 16 DIP progress ring + 3 DIP gap + "slots/slots" readout.
	label := fmt.Sprintf("%d/%d", slots, slots)
	w, _ := c.MeasureText(0, ui.Span{Text: label, Size: tok.Typography.Micro, Weight: 600, Features: "tnum"})
	return 8 + 16 + 3 + float32(math.Ceil(float64(w))) + 1
}

func renderDraftSlotIndicator(
	c *ui.Context,
	state *State,
	o Options,
	tok theme.Tokens,
	palette composerPalette,
	expandRevealed bool,
	reduced bool,
) {
	if !draftSlotIndicatorVisible(state, o) {
		return
	}
	slots := resolveDraftBoxSlots(o.DraftBox)
	active := state.DraftSlotIndex()

	accent := draftSlotAccent(tok, palette, state.PlanMode)
	label := i18n.Text(c, "composerDraftIndicatorLabel", map[string]any{
		"current": active + 1,
		"total":   slots,
	})

	targetEnd := float32(0)
	if expandRevealed && !o.DisableExpand {
		targetEnd = composerExpandBadgeSize + draftIndicatorGap
	}

	c.Key("draft-slot-indicator")
	ind := ui.Row(c).
		Absolute().Top(2).ZIndex(1).
		Height(draftIndicatorHeight).Padding(0, 4).Radius(tok.Radius.Small).
		AlignItems(ui.Center).Gap(3).
		Background(palette.surface).
		IgnoreInput(true).
		Role(ui.RoleStatus).Label(label)
	if tok.Mode == theme.AppearanceBlack {
		ind.Background(tok.Surface.Canvas)
	}

	endOffset := targetEnd
	if reduced {
		ind.Jump("draft-ind-end", targetEnd)
	} else {
		endOffset = ind.AnimateTo("draft-ind-end", targetEnd, ui.Animation{
			Duration: theme.DurationFast,
			Ease:     ui.EaseOut,
		})
	}
	ind.End(endOffset)

	ind.Children(func() {
		if slots <= maxDraftBoxBarSlots {
			filledNeutral := tok.Text.Secondary
			emptyNeutral := tok.Border.Strong
			if tok.HighContrast || tok.Mode == theme.AppearanceBlack {
				filledNeutral = tok.Text.Primary
				emptyNeutral = tok.Text.Muted
			}
			for i := range slots {
				c.Key(fmt.Sprintf("draft-bar-%d", i))
				isActive := i == active
				hasContent := state.draftSlotHasContent(i)
				switch {
				case isActive && hasContent:
					ui.Box(c).Size(3.5, 12).Radius(theme.RadiusPill).Background(accent).AccessHidden(true)
				case isActive:
					fill := tok.Selection.Surface
					if state.PlanMode {
						fill = palette.plan.Surface
					}
					if tok.Mode == theme.AppearanceBlack {
						fill = tok.Surface.Canvas
					}
					ui.Box(c).Size(3.5, 12).Radius(theme.RadiusPill).Background(fill).Border(1, accent).AccessHidden(true)
				case hasContent:
					ui.Box(c).Size(3, 10).Radius(theme.RadiusPill).Background(filledNeutral).AccessHidden(true)
				default:
					ui.Box(c).Size(3, 7).Radius(theme.RadiusPill).Background(emptyNeutral).AccessHidden(true)
				}
			}
			return
		}

		c.Key("draft-ring")
		progressring.Ring(c, progressring.Options{
			Total:        slots,
			Completed:    active + 1,
			MaxSegments:  1,
			Size:         16,
			StrokeWidth:  2,
			Color:        accent,
			ReduceMotion: true,
			Label:        label,
		})
		ui.Text(c, fmt.Sprintf("%d/%d", active+1, slots)).
			FontSize(tok.Typography.Micro).FontWeight(600).FontFeatures("tnum").LineHeight(1).
			TextColor(tok.Text.Muted).SingleLine().AccessHidden(true)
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
	c *ui.Context,
	card ui.Element,
	state *State,
	o Options,
	tok theme.Tokens,
	palette composerPalette,
	reduced bool,
) {
	if state == nil {
		return
	}
	slots := resolveDraftBoxSlots(o.DraftBox)
	if o.Disabled || o.DraftBox.Disabled || o.DraftBox.HidePreview || slots < 2 ||
		state.HasActiveCheckout() || c.WindowHidden() || !card.InView() {
		state.clearDraftPreviewImmediate()
		return
	}

	now := c.Now()
	holding := !state.tray.draftBox.previewUntil.IsZero() && now.Before(state.tray.draftBox.previewUntil)
	if holding {
		c.After(state.tray.draftBox.previewUntil.Sub(now))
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

	winW, _ := c.Size()
	panelW := card.Bounds().W
	if panelW <= 0 {
		panelW = draftPreviewMaxWidth
	}
	panelW = min(panelW, draftPreviewMaxWidth)
	if winW > 24 {
		panelW = min(panelW, winW-24)
	}
	if panelW < 220 {
		panelW = 220
	}

	overlay.Owner(c, state.key("draft-preview")).Children(func() {
		c.Key("draft-slot-preview")
		panel := ui.Column(c).Absolute().IgnoreInput(true).Role(ui.RoleStatus).
			Width(panelW).Padding(8, 10).Gap(6).Clip()
		tok.ApplyFloating(panel)

		alpha := targetAlpha
		if reduced {
			panel.Jump("draft-pv-alpha", targetAlpha)
		} else {
			dur := theme.DurationFast
			ease := ui.EaseOut
			if !holding {
				dur = overlay.ExitDuration
				ease = ui.EaseIn
			}
			alpha = panel.AnimateTo("draft-pv-alpha", targetAlpha, ui.Animation{Duration: dur, Ease: ease})
		}
		if alpha <= 0.01 && !holding {
			state.tray.draftBox.previewVisible = false
			panel.Hidden(true)
			return
		}

		gap := 6 + (1-alpha)*4
		panel.Opacity(alpha).AttachEdgeMargin(12).
			AttachTo(card, ui.AnchorTop, ui.AnchorBottom).
			Margin(0, 0, gap, 0)

		panel.Children(func() {
			// Compact header row
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				ui.Row(c).MinWidth(0).Shrink(1).AlignItems(ui.Center).Gap(5).Children(func() {
					ui.Icon(c, icons.Layers()).Size(12, 12).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
					ui.Text(c, i18n.Text(c, "composerDraftBoxTitle", nil)).
						FontSize(tok.Typography.Caption).FontWeight(600).TextColor(tok.Text.Secondary).SingleLine()
					ui.Text(c, fmt.Sprintf("%d/%d", active+1, slots)).
						FontSize(tok.Typography.Micro).FontWeight(600).FontFeatures("tnum").TextColor(tok.Text.Muted).SingleLine()
				})
				ui.Text(c, shortcutHint).
					FontSize(tok.Typography.Micro).FontWeight(500).TextColor(tok.Text.Muted).SingleLine().Shrink(0)
			})

			// Horizontal strip of compact slot previews
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(6).Children(func() {
				if clippedStart {
					ui.Text(c, "…").FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
				}
				for _, slot := range window {
					c.Key(fmt.Sprintf("draft-pv-slot-%d", slot.Index))
					bg, border, numBg, numInk, textInk := tok.Surface.Subtle, tok.Border.Subtle, tok.Surface.Base, tok.Text.Muted, tok.Text.Secondary
					if slot.Active {
						bg, border, numBg, numInk, textInk = tok.Selection.Surface, tok.Selection.Border, tok.Selection.Mark, theme.ContrastPole(tok.Selection.Mark), tok.Selection.Text
						if tok.Mode == theme.AppearanceBlack {
							bg = tok.Surface.Canvas
							numBg = tok.Surface.Canvas
							numInk = tok.Selection.Text
						}
					} else if tok.Mode == theme.AppearanceBlack {
						bg = tok.Surface.Canvas
						numBg = tok.Surface.Canvas
					}

					cell := ui.Row(c).Grow(1).MinWidth(0).Height(26).Padding(0, 7).Radius(tok.Radius.Control).
						AlignItems(ui.Center).Gap(5).Background(bg).Border(1, border)
					cell.Children(func() {
						numBadge := ui.Row(c).Size(15, 15).Radius(tok.Radius.Small).
							Background(numBg).AlignItems(ui.Center).Justify(ui.Center).Shrink(0)
						if tok.Mode == theme.AppearanceBlack && slot.Active {
							numBadge.Border(1, tok.Selection.Border)
						}
						numBadge.Children(func() {
							ui.Text(c, fmt.Sprintf("%d", slot.Index+1)).
								FontSize(tok.Typography.Micro).FontWeight(600).FontFeatures("tnum").LineHeight(1).
								TextColor(numInk).SingleLine()
						})

						summary := slot.Preview
						if summary == "" {
							if slot.AttachmentCount > 0 {
								summary = i18n.Text(c, "composerDraftAttachmentOnly", map[string]any{"count": slot.AttachmentCount})
							} else {
								summary = i18n.Text(c, "composerDraftEmpty", nil)
								if !slot.Active {
									textInk = tok.Text.Muted
								}
							}
						}
						weight := 400
						if slot.Active {
							weight = 600
						}
						ui.Text(c, summary).FontSize(tok.Typography.Caption).
							FontWeight(weight).
							TextColor(textInk).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")

						if slot.AttachmentCount > 0 && slot.Preview != "" {
							ui.Row(c).AlignItems(ui.Center).Gap(2).Shrink(0).Children(func() {
								ui.Icon(c, icons.Paperclip()).Size(10, 10).TextColor(tok.Text.Muted).AccessHidden(true)
								ui.Text(c, fmt.Sprintf("%d", slot.AttachmentCount)).
									FontSize(tok.Typography.Micro).FontFeatures("tnum").TextColor(tok.Text.Muted).SingleLine()
							})
						}
					})
				}
				if clippedEnd {
					ui.Text(c, "…").FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
				}
			})
		})
	})
}
