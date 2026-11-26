package composer

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderOrchHoverPreviewOverlay(
	c *ui.Context,
	rail ui.Element,
	pv *orchPreviewState,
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

	overlay.Owner(c, pv).Children(func() {
		c.Key("orch-preview-panel")
		panel := ui.Column(c).Absolute().IgnoreInput(true).Role(ui.RoleTooltip).
			Width(panelW).Padding(10, 12).Gap(6).Clip()
		tok.ApplyFloating(panel, o.Appearance)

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
	if blk.Kind == composercore.TurnBlockBarrier {
		footerTitle = i18n.Text(c, "composerOrchBarrierTitle", nil)
		defaultBadge = i18n.Text(c, "composerOrchBarrierBadge", nil)
		desc := i18n.Text(c, "composerOrchBarrierDesc", map[string]any{"label": blk.Label})
		ui.Text(c, desc).FontSize(theme.FontCaption).LineHeight(1.45).TextColor(tok.Text.Primary).FillWidth().MinWidth(0)
	} else {
		footerTitle = i18n.Text(c, "composerOrchTurnTitle", map[string]any{"index": frame.turn})
		if len(blk.Messages) > 1 {
			defaultBadge = i18n.Text(c, "composerOrchMergedBadge", map[string]any{"count": len(blk.Messages)})
		} else {
			defaultBadge = i18n.Text(c, "composerOrchSingleBadge", nil)
		}

		for idx, msg := range blk.Messages {
			if idx > 0 {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Margin(2, 0).Children(func() {
					ui.Box(c).Grow(1).Height(1).Background(tok.Border.Subtle).AccessHidden(true)
					ui.Row(c).AlignItems(ui.Center).Gap(3).Shrink(0).Children(func() {
						ui.Icon(c, icons.Link2()).Size(10, 10).TextColor(tok.Text.Muted).AccessHidden(true)
						ui.Text(c, i18n.Text(c, "composerOrchMergedSeam", nil)).
							FontSize(theme.FontMicro).TextColor(tok.Text.Muted).SingleLine()
					})
					ui.Box(c).Grow(1).Height(1).Background(tok.Border.Subtle).AccessHidden(true)
				})
			}
			if strings.TrimSpace(msg.Text) != "" {
				ui.Text(c, msg.Text).FontSize(theme.FontLabel).LineHeight(1.45).TextColor(tok.Text.Primary).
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
			FontSize(theme.FontCaption).FontWeight(500).TextColor(tok.Text.Muted).SingleLine().Ellipsis("…").Shrink(1).MinWidth(0)
		if actionHint.label != "" {
			renderOrchBadge(c, actionHint.icon, actionHint.label, actionHint.tone)
		} else {
			renderOrchBadge(c, nil, defaultBadge, tok.Status.Neutral)
		}
	})
}

func renderOrchBadge(c *ui.Context, icon *ui.SVG, text string, tone theme.Tone) {
	row := ui.Row(c).Height(18).Padding(0, 7).Radius(theme.RadiusPill).Background(tone.Surface).
		AlignItems(ui.Center).Shrink(0)
	if icon != nil {
		row.Gap(4)
	}
	row.Children(func() {
		if icon != nil {
			ui.Icon(c, icon).Size(10, 10).TextColor(tone.Text).Shrink(0).AccessHidden(true)
		}
		ui.Text(c, text).FontSize(theme.FontMicro).FontWeight(600).LineHeight(1).TextColor(tone.Text).SingleLine()
	})
}

func renderOrchPreviewAttachmentPill(c *ui.Context, tok theme.Tokens, att composercore.QueuedAttachment) {
	icon := icons.FileText()
	if att.Kind == "image" {
		icon = icons.Image()
	} else if att.Kind == "ref" {
		icon = icons.AtSign()
	}
	ui.Row(c).Height(20).Padding(0, 6).Gap(4).Radius(theme.RadiusSmall).
		Background(neutralFace(tok, tok.Surface.Hover)).Border(1, tok.Border.Subtle).AlignItems(ui.Center).Shrink(0).Children(func() {
		ui.Icon(c, icon).Size(10.5, 10.5).TextColor(tok.Text.Muted).AccessHidden(true)
		ui.Text(c, att.Name).FontSize(theme.FontMicro).TextColor(tok.Text.Primary).SingleLine()
	})
}
