package composer

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderOrchHoverPreviewOverlay(

	rail ui.Element,
	pv *orchPreviewState,
	ownerKey string,
	panelW float32,
	frame orchPreviewFrame,
	previousID string,
	o resolvedOptions,
	tok theme.Tokens,
	reduced bool,
) {
	side := ui.SideBottom
	if rail.Bounds().Y >= 140 {
		side = ui.SideTop
	}
	ui.AttachTo(rail, ui.Placement{Side: side, Align: s.Start, Offset: 8, EdgeMargin: 12}, func(panel ui.Element) {
		x, _, ok := rail.WindowToLocal(pv.targetX, rail.Bounds().Y)
		if ok {
			if !reduced && previousID != "" && previousID != pv.id {
				from, _, _ := rail.WindowToLocal(pv.previousX, rail.Bounds().Y)
				shift := animateEntry(from, x, ui.Animation{Duration: 155 * time.Millisecond, Ease: ui.EaseOut})
				panel.Style(s.Dynamic(func() s.Attr { return s.Pose(s.Transform{X: shift.Get()}) }))
			} else {
				panel.Style(s.Pose(s.Transform{X: x}))
			}
		}
		labels := []string{frame.block.Label}
		for _, msg := range frame.block.Messages {
			labels = append(labels, msg.Text)
			for _, att := range msg.Attachments {
				labels = append(labels, att.Name)
			}
		}
		labels = append(labels, pv.hint.label)
		panel.Label(strings.TrimSpace(strings.Join(labels, " "))).Key(ownerKey).Style(tok.FloatingStyle(), s.Width(panelW), s.Padding(10, 12), s.Gap(6), s.Overflow(s.Clip)).IgnoreInput(true).Role(ui.RoleTooltip)
		if !reduced {
			from, to, dur, ease := float32(1), float32(1), 115*time.Millisecond, ui.EaseOut
			if previousID == "" {
				from = 0
			} else if previousID != pv.id {
				from = .55
				dur = 105 * time.Millisecond
			}
			if pv.exit != nil {
				to = 0
				dur = overlay.ExitDuration
				ease = ui.EaseIn
			}
			alpha := animateEntry(from, to, ui.Animation{Duration: dur, Ease: ease})
			panel.Style(s.Opacity(alpha.Get))
		}
		panel.Children(func() { renderOrchPreviewContent(tok, frame, pv.hint) })
	})
}

func renderOrchPreviewContent(tok theme.Tokens, frame orchPreviewFrame, actionHint orchActionHint) {
	blk := frame.block
	var footerTitle, defaultBadge string
	defaultBadgeTone := tok.Status.Neutral
	switch blk.Kind {
	case composercore.TurnBlockBarrier:
		footerTitle = i18n.Text("composerOrchBarrierTitle", nil)
		defaultBadge = i18n.Text("composerOrchBarrierBadge", nil)
		desc := i18n.Text("composerOrchBarrierDesc", map[string]any{"label": blk.Label})
		ui.Text(desc).Style(s.FontSize(tok.Typography.Caption), s.LineHeight(1.45), s.TextColor(tok.Text.Primary), s.Width(s.Fill), s.MinWidth(0))
	case composercore.TurnBlockBatch:
		bp := composercore.BatchProgress{}
		if blk.Batch != nil {
			bp = *blk.Batch
		}
		title := blk.ShortLabel(0)
		if title == "" {
			title = i18n.Text("composerOrchBatchDefaultLabel", nil)
		}
		footerTitle = i18n.Text("composerOrchBatchTitle", map[string]any{
			"completed": bp.Completed,
			"total":     bp.Total,
		})
		switch bp.Status {
		case composercore.BatchReady:
			defaultBadge = i18n.Text("composerOrchBatchReadyBadge", nil)
			defaultBadgeTone = tok.Status.Success
		case composercore.BatchAttention:
			defaultBadge = i18n.Text("composerOrchBatchAttentionBadge", nil)
			if bp.Failed > 0 {
				defaultBadgeTone = tok.Status.Danger
			} else {
				defaultBadgeTone = tok.Status.Warning
			}
		default:
			defaultBadge = i18n.Text("composerOrchBatchSilentBadge", nil)
		}

		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
			ui.Text(title).Style(s.FontSize(tok.Typography.Label), s.FontWeight(600), s.TextColor(tok.Text.Primary), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
			ui.Text(formatBatchFraction(bp)).Style(s.FontSize(tok.Typography.Caption), s.FontWeight(600), s.FontFeatures("tnum"), s.TextColor(defaultBadgeTone.Text), s.SingleLine(true), s.NoShrink(true))
		})

		if bp.Total > 0 {
			ratio := float32(min(max(bp.Completed, 0), bp.Total)) / float32(bp.Total)
			fillColor := tok.Text.Muted
			if bp.Status != composercore.BatchSilent {
				fillColor = defaultBadgeTone.Mark
			}
			ui.Row().Style(s.Width(s.Fill), s.Height(4), s.Radius(theme.RadiusPill), s.Background(tok.Surface.Subtle), s.Overflow(s.Clip)).Children(func() {
				if ratio > 0 {
					ui.Box().Style(s.Height(s.Fill), s.Width(s.Percent(ratio*100)), s.Radius(theme.RadiusPill), s.Background(fillColor)).AccessHidden(true)
				}
			})
		}

		if bp.Failed > 0 || bp.PendingAsk > 0 {
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(6)).Children(func() {
				if bp.Failed > 0 {
					renderOrchBadge(icons.CircleAlert(), i18n.Text("composerOrchBatchFailed", map[string]any{"count": bp.Failed}), tok.Status.Danger)
				}
				if bp.PendingAsk > 0 {
					renderOrchBadge(icons.Info(), i18n.Text("composerOrchBatchPendingAsk", map[string]any{"count": bp.PendingAsk}), tok.Status.Warning)
				}
			})
		}

		if strings.TrimSpace(bp.Summary) != "" {
			ui.Text(bp.Summary).Style(s.FontSize(tok.Typography.Caption), s.LineHeight(1.45), s.TextColor(tok.Text.Secondary), s.Width(s.Fill), s.MinWidth(0), s.MaxLines(3), s.Ellipsis("…"))
		}
		if len(bp.Items) > 0 {
			limit := min(len(bp.Items), 4)
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(3)).Children(func() {
				for _, item := range bp.Items[:limit] {
					ui.Text("• "+item).Style(s.FontSize(tok.Typography.Micro), s.LineHeight(1.35), s.TextColor(tok.Text.Muted), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
				}
			})
		}
	default:
		if blk.Source == composercore.TurnSourceAgentCallback {
			footerTitle = i18n.Text("composerOrchCallbackTitle", nil)
			defaultBadge = i18n.Text("composerOrchCallbackProtectedBadge", nil)
			defaultBadgeTone = tok.Status.Info
		} else {
			footerTitle = i18n.Text("composerOrchTurnTitle", map[string]any{"index": frame.turn})
			if len(blk.Messages) > 1 {
				defaultBadge = i18n.Text("composerOrchMergedBadge", map[string]any{"count": len(blk.Messages)})
			} else {
				defaultBadge = i18n.Text("composerOrchSingleBadge", nil)
			}
		}

		for idx, msg := range blk.Messages {
			if idx > 0 {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6), s.Margin(2, 0)).Children(func() {
					divider.Divider(divider.Options{Decorative: true}).Style(s.Width(0)).Style(s.Grow(1))
					ui.Row().Style(s.Align(s.Center), s.Gap(3), s.NoShrink(true)).Children(func() {
						ui.Icon(icons.Link2()).Style(s.Width(10), s.Height(10), s.TextColor(tok.Text.Muted)).AccessHidden(true)
						ui.Text(i18n.Text("composerOrchMergedSeam", nil)).
							Style(s.FontSize(tok.Typography.Micro), s.TextColor(tok.Text.Muted), s.SingleLine(true))
					})
					divider.Divider(divider.Options{Decorative: true}).Style(s.Width(0)).Style(s.Grow(1))
				})
			}
			if strings.TrimSpace(msg.Text) != "" {
				ui.Text(msg.Text).Style(s.FontSize(tok.Typography.Label), s.LineHeight(1.45), s.TextColor(tok.Text.Primary), s.Width(s.Fill), s.MinWidth(0), s.MaxLines(4), s.Ellipsis("…"))
			}
			if len(msg.Attachments) > 0 {
				ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(4), s.Margin(2, 0, 0, 0)).Children(func() {
					for _, att := range msg.Attachments {
						renderOrchPreviewAttachmentPill(tok, att)
					}
				})
			}
		}
	}

	// The turn badge and action hints share a fixed-height footer.
	ui.Row().
		Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(6, 0, 0, 0), s.Margin(2, 0, 0, 0), s.BorderColor(tok.Border.Subtle),
			s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8), s.BorderWidth(1, 0, 0, 0)).
		Children(func() {
			ui.Text(footerTitle).
				Style(s.FontSize(tok.Typography.Caption), s.FontWeight(500), s.TextColor(tok.Text.Muted), s.SingleLine(true), s.Ellipsis("…"), s.Shrink(1), s.MinWidth(0))
			if actionHint.label != "" {
				renderOrchBadge(actionHint.icon, actionHint.label, actionHint.tone)
			} else {
				renderOrchBadge(nil, defaultBadge, defaultBadgeTone)
			}
		})
}

func renderOrchBadge(icon *ui.SVG, text string, tone theme.Tone) {
	tok := *theme.TokensOf().Peek()
	opts := tag.Options{
		Tone:       func() tag.Tone { return tag.TagNeutral },
		Size:       tag.TagMicro,
		Pill:       true,
		Borderless: true,
	}
	if icon != nil {
		ic := icon
		opts.Icon = func() *ui.SVG { return ic }
	}
	if tone != tok.Status.Neutral && tone.Mark.A != 0 {
		mark := tone.Mark
		opts.Color = func() s.Color { return mark }
	}
	tag.Tag(text, opts).Style(s.Height(18)).Style(s.Padding(0, 7)).Style(s.Background(tone.Surface))
}

func renderOrchPreviewAttachmentPill(tok theme.Tokens, att composercore.QueuedAttachment) {
	icon := icons.FileText()
	if att.Kind == "image" {
		icon = icons.Image()
	} else if att.Kind == "ref" {
		icon = icons.AtSign()
	}
	tag.Tag(att.Name, tag.Options{
		Tone: func() tag.Tone { return tag.TagNeutral },
		Size: tag.TagMicro,
		Icon: func() *ui.SVG { return icon },
	}).Style(s.Height(20)).Style(s.Padding(0, 6)).Style(s.Background(neutralFace(tok, tok.Surface.Hover))).Style(s.BorderWidth(1), s.BorderColor(tok.Border.Subtle))
}
