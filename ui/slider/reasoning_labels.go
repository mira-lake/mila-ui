package slider

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type reasoningLabelStyle struct {
	key         string
	inset       float32
	edgePull    float32
	ultraAccent bool
}

const (
	reasoningLabelGap      float32 = 2
	reasoningFallbackWidth float32 = 280
)

func reasoningStopDisplayText(lvl ReasoningLevel) string {
	if lvl.ShortLabel != "" {
		return lvl.ShortLabel
	}
	return lvl.Label
}

func reasoningStopFullText(lvl ReasoningLevel) string {
	if lvl.Label != "" {
		return lvl.Label
	}
	return lvl.ShortLabel
}

func reasoningStopSlotWidth(textW float32) float32 {
	return max(float32(28), textW+8)
}

func reasoningLabelsFit(c *ui.Context, levels []ReasoningLevel, trackW, labelFont, trackInset, edgePull float32, widths []float32) bool {
	n := len(levels)
	font := theme.TokensOf(c).Typography.UIFont
	for i, lvl := range levels {
		w, _ := c.MeasureText(0, ui.Span{
			Text:   reasoningStopDisplayText(lvl),
			Font:   font,
			Size:   labelFont,
			Weight: 600,
		})
		widths[i] = w
	}
	if n <= 1 {
		return true
	}
	measureW := trackW
	if measureW <= 0 {
		measureW = reasoningFallbackWidth
	}
	inset := min(trackInset, measureW/2)
	span := max(0, measureW-2*inset)
	var prevRight float32
	for i := range n {
		// Check actual clickable button hit bounds (slotW >= 28 DIP) rather than
		// raw text width so adjacent stop buttons can never overlap or steal clicks.
		slotW := reasoningStopSlotWidth(widths[i])
		var left, right float32
		switch i {
		case 0:
			left = inset - edgePull
			right = left + slotW
		case n - 1:
			right = measureW - inset + edgePull
			left = right - slotW
		default:
			cx := inset + span*float32(i)/float32(n-1)
			left = cx - slotW/2
			right = cx + slotW/2
		}
		if left < -1 || right > measureW+1 {
			return false
		}
		if i > 0 && prevRight+reasoningLabelGap > left {
			return false
		}
		prevRight = right
	}
	return true
}

func renderReasoningLabels(
	c *ui.Context,
	style reasoningLabelStyle,
	selection reasoningSelection,
	trackW float32,
	disabled bool,
	tok theme.Tokens,
) {
	levels := selection.levels
	labelFont := tok.Typography.Micro
	if len(levels) >= 6 {
		labelFont = max(float32(9.5), tok.Typography.Micro-0.5)
	}
	var inlineWidths [8]float32
	measured := inlineWidths[:min(len(levels), len(inlineWidths))]
	if len(levels) > len(inlineWidths) {
		measured = make([]float32, len(levels))
	}
	fits := reasoningLabelsFit(c, levels, trackW, labelFont, style.inset, style.edgePull, measured)

	c.Key(style.key)
	if !fits {
		activeText := "—"
		stepText := fmt.Sprintf("0 / %d", len(levels))
		primaryColor := tok.Text.Primary
		if selection.index >= 0 {
			activeText = reasoningStopFullText(levels[selection.index])
			stepText = fmt.Sprintf("%d / %d", selection.index+1, len(levels))
			if style.ultraAccent && levels[selection.index].Ultra {
				primaryColor = tok.Accent.Purple.Text
			}
		}
		mutedColor := tok.Text.Muted
		if disabled {
			primaryColor = tok.Disabled.Text
			mutedColor = tok.Disabled.Text
		}
		ui.Row(c).FillWidth().MinWidth(0).Height(ReasoningBarLabelHeight).PaddingX(2).
			AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).
			Children(func() {
				ui.Text(c, activeText).
					Grow(1).MinWidth(0).FontSize(tok.Typography.Caption - 0.5).FontWeight(600).
					TextColor(primaryColor).SingleLine().Ellipsis("…")
				ui.Text(c, stepText).
					Shrink(0).FontSize(tok.Typography.Micro).FontWeight(500).
					TextColor(mutedColor).SingleLine()
			})
		return
	}

	ui.Box(c).FillWidth().Height(ReasoningBarLabelHeight).PaddingX(style.inset).Children(func() {
		ui.Box(c).FillWidth().Height(ReasoningBarLabelHeight).Children(func() {
			for i, lvl := range levels {
				c.Key(lvl.ID)
				at := float32(0)
				if len(levels) == 1 {
					at = 0.5
				} else {
					at = float32(i) / float32(len(levels)-1)
				}
				text := reasoningStopDisplayText(lvl)
				accName := reasoningStopFullText(lvl)
				slotW := reasoningStopSlotWidth(measured[i])
				active := i == selection.index
				color := tok.Text.Muted
				weight := 400
				if active {
					weight = 600
					if style.ultraAccent && lvl.Ultra {
						color = tok.Accent.Purple.Text
					} else {
						color = tok.Text.Primary
					}
				}
				if disabled {
					color = tok.Disabled.Text
				}
				btn := ui.ButtonBase(c).Absolute().Top(0).StartPercent(at * 100).
					Width(slotW).Height(ReasoningBarLabelHeight).MarginStart(-slotW / 2).
					TabStop(false).Disabled(disabled).
					Label(accName).AlignItems(ui.Center).Justify(ui.Center)
				if lvl.Label != "" && lvl.Label != text {
					btn.Tooltip(lvl.Label)
				}
				textAlign := ui.Center
				if len(levels) > 1 {
					if i == 0 {
						btn.MarginStart(-style.edgePull).Justify(ui.Start)
						textAlign = ui.Start
					} else if i == len(levels)-1 {
						btn.MarginStart(-slotW + style.edgePull).Justify(ui.End)
						textAlign = ui.End
					}
				}
				if !disabled {
					btn.Cursor(ui.CursorPointer)
					btn.OnClick(func() { selection.selectID(lvl.ID) })
				}
				btn.Children(func() {
					ui.Text(c, text).FontSize(labelFont).FontWeight(weight).TextColor(color).
						SingleLine().TextAlign(textAlign).AccessHidden(true)
				})
			}
		})
	})
}
