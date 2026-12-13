package slider

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

type reasoningLabelStyle struct {
	inset       float32
	edgePull    float32
	ultraAccent bool
}

type reasoningLabelsLayout struct {
	fits      bool
	labelFont float32
	levels    []ReasoningLevel
	slots     []slidercore.ReasoningLabelSlot
}

func reasoningLabelsLayoutEqual(a, b *reasoningLabelsLayout) bool {
	if a.fits != b.fits || a.labelFont != b.labelFont || len(a.levels) != len(b.levels) || len(a.slots) != len(b.slots) {
		return false
	}
	return slices.Equal(a.levels, b.levels) && slices.Equal(a.slots, b.slots)
}

func mountReasoningLabels(
	c *ui.Context,
	track ui.Element,
	probe *paintutil.HostProbe,
	style reasoningLabelStyle,
	readSelSig func() *ui.Signal[string],
	readLevels func() []ReasoningLevel,
	readDis func() bool,
	selectID func(string),
) {
	trackSize := track.Size()

	var measuredScratch []float32
	layoutMemo := ui.NewMemoFunc(func() *reasoningLabelsLayout {
		levels := readLevels()
		tok := probe.Tokens().Get()
		trackW := trackSize.Get().Width
		if len(levels) == 0 {
			return &reasoningLabelsLayout{}
		}
		labelFont := slidercore.ReasoningLabelFontSize(tok.Typography.Micro, len(levels))
		if cap(measuredScratch) < len(levels) {
			measuredScratch = make([]float32, len(levels))
		} else {
			measuredScratch = measuredScratch[:len(levels)]
		}
		font := tok.Typography.UIFont
		if font == "" && tok.Native != nil {
			font = tok.Native.Font
		}
		baseAttrs := s.Of(s.FontSize(labelFont), s.FontWeight(s.Semibold))
		if font != "" {
			baseAttrs = s.Of(s.Font(font), baseAttrs)
		}
		for i, lvl := range levels {
			measuredScratch[i] = c.ShapeText(slidercore.ReasoningStopDisplayText(lvl.Label, lvl.ShortLabel), baseAttrs, 0).Width
		}
		slots, fits := slidercore.AppendReasoningLabelSlots(nil, measuredScratch, trackW, style.inset, style.edgePull)
		return &reasoningLabelsLayout{
			fits:      fits,
			labelFont: labelFont,
			levels:    levels,
			slots:     slots,
		}
	}, reasoningLabelsLayoutEqual)

	isDisabled := func() bool {
		return readDis() || probe.Get()
	}

	ui.Show(func() bool { return layoutMemo.Get().fits }, func() {
		// Individual clickable stop labels positioned at exact inset stop centers.
		ui.Box().Style(
			s.Width(s.Fill),
			s.Height(ReasoningBarLabelHeight),
			s.PaddingX(style.inset),
		).Children(func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(ReasoningBarLabelHeight)).Children(func() {
				type stopItem struct {
					lvl       ReasoningLevel
					slot      slidercore.ReasoningLabelSlot
					labelFont float32
				}
				forPositions(func() int { return len(layoutMemo.Get().slots) }, func(index int) {
					mount.Keyed(func() stopItem {
						ly := layoutMemo.Get()
						if index >= len(ly.slots) {
							return stopItem{}
						}
						return stopItem{ly.levels[index], ly.slots[index], ly.labelFont}
					}, func(it stopItem) {
						lvl := it.lvl
						slot := it.slot
						labelFont := it.labelFont
						displayText := slidercore.ReasoningStopDisplayText(lvl.Label, lvl.ShortLabel)
						accName := slidercore.ReasoningStopFullText(lvl.Label, lvl.ShortLabel)
						align := toStyleAlign(slot.Align)

						var btnSentinel ui.Element
						var btn ui.Element
						btn = ui.ButtonBase().
							OnClick(func() {
								if !ui.Untrack(readDis) && !probe.IsDisabledSync() && !paintutil.DisabledNow(btn, btnSentinel) {
									selectID(lvl.ID)
								}
							}).
							TabStop(false).
							Disabled(readDis).
							DimDisabled(false).
							Label(accName).
							Style(
								s.Position(s.Absolute),
								s.Top(0),
								s.InsetStart(s.Percent(slot.At*100)),
								s.Width(slot.SlotWidth),
								s.Height(ReasoningBarLabelHeight),
								s.MarginStart(slot.MarginStart),
								s.Align(s.Center),
								s.Justify(align),
								s.Dynamic(func() s.Attr {
									if isDisabled() {
										return s.Attr{}
									}
									return s.Cursor(s.CursorPointer)
								}),
							)
						if lvl.Label != "" && lvl.Label != displayText {
							btn.Tooltip(lvl.Label)
						}
						btnSentinel = paintutil.DisabledProbe(btn)
						btn.Children(func() {
							ui.Text(displayText).AccessHidden(true).Style(
								s.FontSize(labelFont),
								s.SingleLine(true),
								s.TextAlign(align),
								s.Dynamic(func() s.Attr {
									tok := probe.Tokens().Get()
									dis := isDisabled()
									curLevels := readLevels()
									curSel := readSelSig().Get()
									active := findReasoningIndex(curLevels, curSel) == index
									col := tok.Text.Muted
									weight := s.Regular
									if active {
										weight = s.Semibold
										if style.ultraAccent && lvl.Ultra {
											col = tok.Accent.Purple.Text
										} else {
											col = tok.Text.Primary
										}
									}
									if dis {
										col = tok.Disabled.Text
									}
									return s.Of(s.FontWeight(weight), s.TextColor(col))
								}),
							)
						})
					})
				})
			})
		})
	}, func() {
		// Compact active readout when labels are too narrow or numerous to fit side-by-side.
		readoutMemo := readers.Memo(func() [2]string {
			levels := readLevels()
			sel := readSelSig().Get()
			idx := findReasoningIndex(levels, sel)
			fullText := ""
			if idx >= 0 && idx < len(levels) {
				lvl := levels[idx]
				fullText = slidercore.ReasoningStopFullText(lvl.Label, lvl.ShortLabel)
			}
			activeText, stepText := slidercore.ReasoningCompactReadout(idx, len(levels), fullText)
			return [2]string{activeText, stepText}
		})

		ui.Row().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Height(ReasoningBarLabelHeight),
			s.PaddingX(2),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
			s.Gap(8),
		).Children(func() {
			ui.Text(func() string { return readoutMemo.Get()[0] }).Style(
				s.Grow(1),
				s.MinWidth(0),
				s.FontWeight(s.Semibold),
				s.SingleLine(true),
				s.Ellipsis("…"),
				s.Dynamic(func() s.Attr {
					tok := probe.Tokens().Get()
					col := tok.Text.Primary
					if isDisabled() {
						col = tok.Disabled.Text
					} else if style.ultraAccent {
						levels := readLevels()
						idx := findReasoningIndex(levels, readSelSig().Get())
						if idx >= 0 && idx < len(levels) && levels[idx].Ultra {
							col = tok.Accent.Purple.Text
						}
					}
					return s.Of(
						s.FontSize(tok.Typography.Caption-0.5),
						s.TextColor(col),
					)
				}),
			)
			ui.Text(func() string { return readoutMemo.Get()[1] }).Style(
				s.NoShrink(true),
				s.FontWeight(s.Medium),
				s.SingleLine(true),
				s.Dynamic(func() s.Attr {
					tok := probe.Tokens().Get()
					col := tok.Text.Muted
					if isDisabled() {
						col = tok.Disabled.Text
					}
					return s.Of(
						s.FontSize(tok.Typography.Micro),
						s.TextColor(col),
					)
				}),
			)
		})
	})
}
