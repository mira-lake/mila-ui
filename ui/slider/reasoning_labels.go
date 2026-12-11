package slider

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type reasoningLabelStyle struct {
	key         string
	inset       float32
	edgePull    float32
	ultraAccent bool
}

type reasoningLabelScratch struct {
	measured []float32
	slots    []slidercore.ReasoningLabelSlot
}

func renderReasoningLabels(
	c *ui.Context,
	root ui.Element,
	style reasoningLabelStyle,
	selection reasoningSelection,
	trackW float32,
	disabled bool,
	tok theme.Tokens,
) {
	levels := selection.levels
	labelFont := slidercore.ReasoningLabelFontSize(tok.Typography.Micro, len(levels))
	scratch := ui.Local(root, "reasoning-label-scratch", func() reasoningLabelScratch {
		return reasoningLabelScratch{}
	})
	if cap(scratch.measured) < len(levels) {
		scratch.measured = make([]float32, len(levels))
	} else {
		scratch.measured = scratch.measured[:len(levels)]
	}
	font := tok.Typography.UIFont
	for i, lvl := range levels {
		w, _ := c.MeasureText(0, ui.Span{
			Text:   slidercore.ReasoningStopDisplayText(lvl.Label, lvl.ShortLabel),
			Font:   font,
			Size:   labelFont,
			Weight: 600,
		})
		scratch.measured[i] = w
	}

	var fits bool
	scratch.slots, fits = slidercore.AppendReasoningLabelSlots(scratch.slots[:0], scratch.measured, trackW, style.inset, style.edgePull)

	c.Key(style.key)
	if !fits {
		fullText := ""
		primaryColor := tok.Text.Primary
		if selection.index >= 0 {
			lvl := levels[selection.index]
			fullText = slidercore.ReasoningStopFullText(lvl.Label, lvl.ShortLabel)
			if style.ultraAccent && lvl.Ultra {
				primaryColor = tok.Accent.Purple.Text
			}
		}
		activeText, stepText := slidercore.ReasoningCompactReadout(selection.index, len(levels), fullText)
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
				slot := scratch.slots[i]
				text := slidercore.ReasoningStopDisplayText(lvl.Label, lvl.ShortLabel)
				accName := slidercore.ReasoningStopFullText(lvl.Label, lvl.ShortLabel)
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
				align := toUIAlign(slot.Align)
				btn := ui.ButtonBase(c).Absolute().Top(0).StartPercent(slot.At * 100).
					Width(slot.SlotWidth).Height(ReasoningBarLabelHeight).MarginStart(slot.MarginStart).
					TabStop(false).Disabled(disabled).
					Label(accName).AlignItems(ui.Center).Justify(align)
				if lvl.Label != "" && lvl.Label != text {
					btn.Tooltip(lvl.Label)
				}
				if !disabled {
					btn.Cursor(ui.CursorPointer)
					btn.OnClick(func() { selection.selectID(lvl.ID) })
				}
				btn.Children(func() {
					ui.Text(c, text).FontSize(labelFont).FontWeight(weight).TextColor(color).
						SingleLine().TextAlign(align).AccessHidden(true)
				})
			}
		})
	})
}
