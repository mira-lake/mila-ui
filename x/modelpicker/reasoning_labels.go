package modelpicker

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/sliderface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type reasoningLabelStyle struct {
	inset       float32
	edgePull    float32
	ultraAccent bool
	defaultID   func() string
}

type reasoningLabelsLayout struct {
	fits      bool
	labelFont float32
	levels    []Level
	slots     []slidercore.ReasoningLabelSlot
}

type reasoningCompactReadout struct {
	active string
	step   string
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
	tokens ui.Reader[*theme.Tokens],
	ownTrackDis ui.Reader[bool],
	isDisabled func() bool,
	style reasoningLabelStyle,
	selSig *ui.Signal[string],
	readLevels func() []Level,
	selectID func(string),
) {
	trackSize := track.Size()

	selectedIndex := ui.NewMemo(func() int { return findReasoningIndex(readLevels(), selSig.Get()) })
	widths := readers.MemoFunc(func() []float32 {
		levels := readLevels()
		tok := tokens.Get()
		labelFont := slidercore.ReasoningLabelFontSize(tok.Typography.Micro, len(levels))
		measured := make([]float32, len(levels))
		font := tok.Typography.UIFont
		if font == "" && tok.Native != nil {
			font = tok.Native.Font
		}
		baseAttrs := s.Of(s.FontSize(labelFont), s.FontWeight(s.Semibold))
		if font != "" {
			baseAttrs = s.Of(s.Font(font), baseAttrs)
		}
		for i, lvl := range levels {
			measured[i] = c.ShapeText(slidercore.ReasoningStopDisplayText(lvl.Label, lvl.ShortLabel), baseAttrs, 0).Width
		}
		return measured
	}, nil)
	layoutMemo := readers.MemoFunc(func() *reasoningLabelsLayout {
		levels := readLevels()
		n := len(levels)
		trackW := trackSize.Get().Width
		// Even the smallest slots cannot fit. The compact readout needs no measurements.
		if n == 0 || n > 1 && float32(n)*slidercore.ReasoningStopSlotWidth(0) > max(trackW, slidercore.ReasoningFallbackWidth)+2 {
			return &reasoningLabelsLayout{}
		}
		labelFont := slidercore.ReasoningLabelFontSize(tokens.Get().Typography.Micro, n)
		slots, fits := slidercore.AppendReasoningLabelSlots(nil, widths.Get(), trackW, style.inset, style.edgePull)
		if n == 1 && trackW > 0 && slots[0].SlotWidth > trackW {
			slots[0].SlotWidth = trackW
			slots[0].MarginStart = -trackW / 2
			slots[0].TextCenter = trackW / 2
		}
		return &reasoningLabelsLayout{
			fits:      fits,
			labelFont: labelFont,
			levels:    levels,
			slots:     slots,
		}
	}, reasoningLabelsLayoutEqual)

	// Mirror track-only .Disabled(...) onto the sibling label container without
	// rewriting styles on ancestor-disabled frames where MyGo inherits natively.
	ui.Box().
		DimDisabled(false).
		Disabled(ownTrackDis.Get).
		Style(s.Width(s.Fill), s.MinWidth(0)).
		Children(func() {
			ui.Show(func() bool { return layoutMemo.Get().fits }, func() {
				// Individual clickable stop labels positioned at exact inset stop centers.
				ui.Box().Style(
					s.Width(s.Fill),
					s.Height(BarLabelHeight),
					s.PaddingX(style.inset),
				).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(BarLabelHeight)).Children(func() {
						type stopItem struct {
							lvl       Level
							slot      slidercore.ReasoningLabelSlot
							labelFont float32
						}
						if style.defaultID != nil {
							reasoningDefaultDot(layoutMemo, tokens, style.defaultID, selectedIndex)
						}
						forPositions(func() int { return len(layoutMemo.Get().slots) }, func(index int) {
							mount.KeyedAny(func() any {
								ly := layoutMemo.Get()
								if index >= len(ly.slots) {
									return stopItem{}
								}
								return stopItem{ly.levels[index], ly.slots[index], ly.labelFont}
							}, func(raw any) {
								it := raw.(stopItem)
								lvl := it.lvl
								slot := it.slot
								labelFont := it.labelFont
								displayText := slidercore.ReasoningStopDisplayText(lvl.Label, lvl.ShortLabel)
								accName := slidercore.ReasoningStopFullText(lvl.Label, lvl.ShortLabel)
								align := sliderface.ToStyleAlign(slot.Align)

								btn := ui.ButtonBase().
									OnClick(func() {
										if !isDisabled() {
											selectID(lvl.ID)
										}
									}).
									TabStop(false).
									DimDisabled(false).
									Label(accName).
									Style(
										s.Position(s.Absolute),
										s.Top(0),
										s.InsetStart(s.Percent(slot.At*100)),
										s.Width(slot.SlotWidth),
										s.Height(BarLabelHeight),
										s.MarginStart(slot.MarginStart),
										s.Align(s.Center),
										s.Justify(align),
										s.Cursor(s.CursorPointer),
										s.Disabled(s.Cursor(s.CursorDefault)),
									)
								if accName != displayText || slot.At == 0.5 && slot.SlotWidth >= trackSize.Peek().Width {
									btn.Tooltip(accName)
								}
								btn.Children(func() {
									ui.Text(displayText).AccessHidden(true).Style(
										s.FontSize(labelFont),
										s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.Ellipsis("…"),
										s.TextAlign(align),
										s.Dynamic(func() s.Attr {
											tok := tokens.Get()
											weight := s.Regular
											col := tok.Text.Muted
											if selectedIndex.Get() == index {
												weight = s.Semibold
												if style.ultraAccent && lvl.Ultra {
													col = tok.Accent.Purple.Text
												} else {
													col = tok.Text.Primary
												}
											}
											return s.Of(
												s.FontWeight(weight),
												s.TextColor(col),
												s.Disabled(s.TextColor(tok.Disabled.Text)),
											)
										}),
									)
								})
							})
						})
					})
				})
			}, func() {
				// Compact active readout when labels are too narrow or numerous to fit side-by-side.
				readoutMemo := readers.MemoFunc(func() *reasoningCompactReadout {
					levels := readLevels()
					idx := selectedIndex.Get()
					fullText := ""
					if idx >= 0 && idx < len(levels) {
						lvl := levels[idx]
						fullText = slidercore.ReasoningStopFullText(lvl.Label, lvl.ShortLabel)
					}
					activeText, stepText := slidercore.ReasoningCompactReadout(idx, len(levels), fullText)
					return &reasoningCompactReadout{active: activeText, step: stepText}
				}, func(a, b *reasoningCompactReadout) bool {
					return *a == *b
				})

				ui.Row().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Height(BarLabelHeight),
					s.PaddingX(2),
					s.Align(s.Center),
					s.Justify(s.SpaceBetween),
					s.Gap(8),
				).Children(func() {
					ui.Text(func() string { return readoutMemo.Get().active }).Style(
						s.Grow(1),
						s.MinWidth(0),
						s.FontWeight(s.Semibold),
						s.SingleLine(true),
						s.Ellipsis("…"),
						s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							col := tok.Text.Primary
							if style.ultraAccent {
								levels := readLevels()
								idx := selectedIndex.Get()
								if idx >= 0 && idx < len(levels) && levels[idx].Ultra {
									col = tok.Accent.Purple.Text
								}
							}
							return s.Of(
								s.FontSize(tok.Typography.Caption-0.5),
								s.TextColor(col),
								s.Disabled(s.TextColor(tok.Disabled.Text)),
							)
						}),
					)
					ui.Text(func() string { return readoutMemo.Get().step }).Style(
						s.NoShrink(true),
						s.FontWeight(s.Medium),
						s.SingleLine(true),
						paintutil.MicroSize(tokens),
						s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							if ownTrackDis.Get() {
								return s.TextColor(tok.Disabled.Text)
							}
							return s.Of(
								s.TextColor(tok.Text.Muted),
								s.Disabled(s.TextColor(tok.Disabled.Text)),
							)
						}),
					)
				})
			})
		})
}

// Reuse the label slots, including their edge alignment and logical direction.
// Changing the selection only changes the opacity of this single decoration.
func reasoningDefaultDot(layout ui.Reader[*reasoningLabelsLayout], tokens ui.Reader[*theme.Tokens], defaultID func() string, selected ui.Reader[int]) {
	const size = 3.0
	index := ui.NewMemo(func() int {
		return findReasoningIndex(layout.Get().levels, defaultID())
	})
	ui.Box().IgnoreInput(true).AccessHidden(true).Style(
		s.Position(s.Absolute), s.Bottom(0), s.Width(size), s.Height(size), s.Radius(theme.RadiusPill),
		s.Dynamic(func() s.Attr {
			slots, i := layout.Get().slots, index.Get()
			if i < 0 || i >= len(slots) {
				return s.Attr{}
			}
			slot := slots[i]
			return s.Of(s.InsetStart(s.Percent(slot.At*100)), s.MarginStart(slot.MarginStart+slot.TextCenter-size/2))
		}),
		s.Background(func() s.Color { return tokens.Get().Text.Faint }),
		ui.LiveOpacity(func() float32 {
			current := selected.Get()
			if i := index.Get(); i >= 0 && current >= 0 && current != i {
				return 1
			}
			return 0
		}),
	)
}
