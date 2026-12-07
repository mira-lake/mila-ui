package composer

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderOrchHoverPreviewOverlay(
	c *ui.Context,
	rail ui.Element,
	pv *orchPreviewState,
	ownerKey string,
	panelW float32,
	frame orchPreviewFrame,
	previousID string,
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
		glidedX := pv.targetX
		if reduced || previousID == "" {
			anchor.Jump("orch-pv-x", glidedX)
		} else {
			glidedX = anchor.AnimateTo("orch-pv-x", glidedX, ui.Animation{Duration: 165 * time.Millisecond, Ease: overlay.EnterEase})
		}
		x, _, ok := rail.WindowToLocal(glidedX, rail.Bounds().Y)
		if ok {
			anchor.Left(x - orchRailBorder)
		}
	})

	overlay.Owner(c, ownerKey).Children(func() {
		c.Key("orch-preview-panel")
		panel := ui.Column(c).Absolute().IgnoreInput(true).Role(ui.RoleTooltip).
			Width(panelW).Padding(10, 12).Gap(6).Clip()
		tok.ApplyFloating(panel)

		// Start a newly mounted panel transparent. A returning pointer can
		// reverse an in-flight fade from its current opacity.
		if !reduced && previousID == "" {
			panel.Jump("orch-pv-alpha", 0)
		}
		wantOpen := pv.exit == nil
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
			*pv = orchPreviewState{}
			panel.Hidden(true)
			return
		}

		// Subtle content soften when morphing from one pill to another
		contentAlpha := float32(1)
		if !reduced && previousID != "" && previousID != pv.id {
			panel.Jump("orch-pv-content", 0.55)
		}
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

		panel.Children(func() {
			ui.Column(c).FillWidth().MinWidth(0).Gap(6).Opacity(contentAlpha).Children(func() {
				renderOrchPreviewContent(c, tok, frame, pv.hint)
			})
		})
	})
}

func renderOrchPreviewContent(c *ui.Context, tok theme.Tokens, frame orchPreviewFrame, actionHint orchActionHint) {
	blk := frame.block
	var footerTitle, defaultBadge string
	defaultBadgeTone := tok.Status.Neutral
	switch blk.Kind {
	case composercore.TurnBlockBarrier:
		footerTitle = i18n.Text(c, "composerOrchBarrierTitle", nil)
		defaultBadge = i18n.Text(c, "composerOrchBarrierBadge", nil)
		desc := i18n.Text(c, "composerOrchBarrierDesc", map[string]any{"label": blk.Label})
		ui.Text(c, desc).FontSize(tok.Typography.Caption).LineHeight(1.45).TextColor(tok.Text.Primary).FillWidth().MinWidth(0)
	case composercore.TurnBlockBatch:
		bp := composercore.BatchProgress{}
		if blk.Batch != nil {
			bp = *blk.Batch
		}
		title := blk.ShortLabel(0)
		if title == "" {
			title = i18n.Text(c, "composerOrchBatchDefaultLabel", nil)
		}
		footerTitle = i18n.Text(c, "composerOrchBatchTitle", map[string]any{
			"completed": bp.Completed,
			"total":     bp.Total,
		})
		switch bp.Status {
		case composercore.BatchReady:
			defaultBadge = i18n.Text(c, "composerOrchBatchReadyBadge", nil)
			defaultBadgeTone = tok.Status.Success
		case composercore.BatchAttention:
			defaultBadge = i18n.Text(c, "composerOrchBatchAttentionBadge", nil)
			if bp.Failed > 0 {
				defaultBadgeTone = tok.Status.Danger
			} else {
				defaultBadgeTone = tok.Status.Warning
			}
		default:
			defaultBadge = i18n.Text(c, "composerOrchBatchSilentBadge", nil)
		}

		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
			ui.Text(c, title).FontSize(tok.Typography.Label).FontWeight(600).TextColor(tok.Text.Primary).
				Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
			ui.Text(c, formatBatchFraction(bp)).FontSize(tok.Typography.Caption).FontWeight(600).FontFeatures("tnum").
				TextColor(defaultBadgeTone.Text).SingleLine().Shrink(0)
		})

		if bp.Total > 0 {
			ratio := float32(min(max(bp.Completed, 0), bp.Total)) / float32(bp.Total)
			fillColor := tok.Text.Muted
			if bp.Status != composercore.BatchSilent {
				fillColor = defaultBadgeTone.Mark
			}
			ui.Row(c).FillWidth().Height(4).Radius(theme.RadiusPill).Background(tok.Surface.Subtle).Clip().Children(func() {
				if ratio > 0 {
					ui.Box(c).FillHeight().WidthPercent(ratio * 100).Radius(theme.RadiusPill).Background(fillColor).AccessHidden(true)
				}
			})
		}

		if bp.Failed > 0 || bp.PendingAsk > 0 {
			ui.Row(c).FillWidth().Wrap().Gap(6).Children(func() {
				if bp.Failed > 0 {
					renderOrchBadge(c, icons.CircleAlert(), i18n.Text(c, "composerOrchBatchFailed", map[string]any{"count": bp.Failed}), tok.Status.Danger)
				}
				if bp.PendingAsk > 0 {
					renderOrchBadge(c, icons.Info(), i18n.Text(c, "composerOrchBatchPendingAsk", map[string]any{"count": bp.PendingAsk}), tok.Status.Warning)
				}
			})
		}

		if strings.TrimSpace(bp.Summary) != "" {
			ui.Text(c, bp.Summary).FontSize(tok.Typography.Caption).LineHeight(1.45).TextColor(tok.Text.Secondary).
				FillWidth().MinWidth(0).MaxLines(3).Ellipsis("…")
		}
		if len(bp.Items) > 0 {
			limit := min(len(bp.Items), 4)
			ui.Column(c).FillWidth().MinWidth(0).Gap(3).Children(func() {
				for _, item := range bp.Items[:limit] {
					ui.Text(c, "• "+item).FontSize(tok.Typography.Micro).LineHeight(1.35).TextColor(tok.Text.Muted).
						FillWidth().MinWidth(0).SingleLine().Ellipsis("…")
				}
			})
		}
	default:
		if blk.Source == composercore.TurnSourceAgentCallback {
			footerTitle = i18n.Text(c, "composerOrchCallbackTitle", nil)
			defaultBadge = i18n.Text(c, "composerOrchCallbackProtectedBadge", nil)
			defaultBadgeTone = tok.Status.Info
		} else {
			footerTitle = i18n.Text(c, "composerOrchTurnTitle", map[string]any{"index": frame.turn})
			if len(blk.Messages) > 1 {
				defaultBadge = i18n.Text(c, "composerOrchMergedBadge", map[string]any{"count": len(blk.Messages)})
			} else {
				defaultBadge = i18n.Text(c, "composerOrchSingleBadge", nil)
			}
		}

		for idx, msg := range blk.Messages {
			if idx > 0 {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Margin(2, 0).Children(func() {
					divider.Divider(c, divider.Options{Decorative: true}).Width(0).Grow(1)
					ui.Row(c).AlignItems(ui.Center).Gap(3).Shrink(0).Children(func() {
						ui.Icon(c, icons.Link2()).Size(10, 10).TextColor(tok.Text.Muted).AccessHidden(true)
						ui.Text(c, i18n.Text(c, "composerOrchMergedSeam", nil)).
							FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted).SingleLine()
					})
					divider.Divider(c, divider.Options{Decorative: true}).Width(0).Grow(1)
				})
			}
			if strings.TrimSpace(msg.Text) != "" {
				ui.Text(c, msg.Text).FontSize(tok.Typography.Label).LineHeight(1.45).TextColor(tok.Text.Primary).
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

	// The turn badge and action hints share a fixed-height footer.
	ui.Row(c).FillWidth().MinWidth(0).Padding(6, 0, 0, 0).Margin(2, 0, 0, 0).
		BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Subtle).
		AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
		ui.Text(c, footerTitle).
			FontSize(tok.Typography.Caption).FontWeight(500).TextColor(tok.Text.Muted).SingleLine().Ellipsis("…").Shrink(1).MinWidth(0)
		if actionHint.label != "" {
			renderOrchBadge(c, actionHint.icon, actionHint.label, actionHint.tone)
		} else {
			renderOrchBadge(c, nil, defaultBadge, defaultBadgeTone)
		}
	})
}

func renderOrchBadge(c *ui.Context, icon *ui.SVG, text string, tone theme.Tone) {
	tok := theme.TokensOf(c)
	row := ui.Row(c).Height(18).Padding(0, 7).Radius(theme.RadiusPill).Background(tone.Surface).
		AlignItems(ui.Center).Shrink(0)
	if icon != nil {
		row.Gap(4)
	}
	row.Children(func() {
		if icon != nil {
			ui.Icon(c, icon).Size(10, 10).TextColor(tone.Text).Shrink(0).AccessHidden(true)
		}
		ui.Text(c, text).FontSize(tok.Typography.Micro).FontWeight(600).LineHeight(1).TextColor(tone.Text).SingleLine()
	})
}

func renderOrchPreviewAttachmentPill(c *ui.Context, tok theme.Tokens, att composercore.QueuedAttachment) {
	icon := icons.FileText()
	if att.Kind == "image" {
		icon = icons.Image()
	} else if att.Kind == "ref" {
		icon = icons.AtSign()
	}
	ui.Row(c).Height(20).Padding(0, 6).Gap(4).Radius(tok.Radius.Small).
		Background(neutralFace(tok, tok.Surface.Hover)).Border(1, tok.Border.Subtle).AlignItems(ui.Center).Shrink(0).Children(func() {
		ui.Icon(c, icon).Size(10.5, 10.5).TextColor(tok.Text.Muted).AccessHidden(true)
		ui.Text(c, att.Name).FontSize(tok.Typography.Micro).TextColor(tok.Text.Primary).SingleLine()
	})
}
