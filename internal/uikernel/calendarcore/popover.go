package calendarcore

import (
	"unicode/utf8"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// CalendarMetrics supplies layout dimensions used to compute calendar content
// and popover heights without importing theme tokens.
type CalendarMetrics struct {
	MonthWidth           float32
	DayCellHeight        float32
	UnitRowHeight        float32
	ControlHeightSmall   float32
	ControlHeightCompact float32
	ControlHeightMedium  float32
	SpaceHairline        float32
	SpaceMicro           float32
	SpaceTight           float32
	SpaceControl         float32
	SpaceGroup           float32
	SpaceSection         float32
	PresetsMaxHeight     float32
}

// CalendarContentHeight returns the natural height of the calendar body for
// mode and zoom.
func CalendarContentHeight(mode Mode, zoom bool, m CalendarMetrics) float32 {
	switch {
	case mode == ModeQuarter && !zoom:
		return m.ControlHeightSmall + 2*m.UnitRowHeight + 2*m.SpaceMicro
	case mode >= ModeMonth || zoom:
		return m.ControlHeightSmall + 4*m.UnitRowHeight + 4*m.SpaceMicro
	default:
		header := m.ControlHeightSmall + m.SpaceHairline + m.ControlHeightCompact
		grid := float32(DayRows)*m.DayCellHeight + float32(DayRows-1)*m.SpaceHairline
		return header + m.SpaceMicro + grid
	}
}

// PairedMonthRowHeight fills the weekday strip and six weeks with four
// equally spaced rows, leaving the title and footer in place.
func PairedMonthRowHeight(m CalendarMetrics) float32 {
	return (CalendarContentHeight(ModeDay, false, m)-m.ControlHeightSmall)/4 - m.SpaceMicro
}

// DatePopoverFooterHeight returns the natural height of the confirmation footer.
func DatePopoverFooterHeight(confirm bool, mode Mode, wideFooter bool, m CalendarMetrics) float32 {
	if !confirm {
		return 0
	}
	h := m.SpaceTight + 1 + m.SpaceTight + m.ControlHeightMedium
	if mode == ModeRange && !wideFooter {
		h += 20 + m.SpaceTight
	}
	return h
}

// EstimateDatePresetsHeight estimates wrapped preset chip height inside innerW
// using labelAt without allocating an intermediate label slice.
func EstimateDatePresetsHeight(count int, labelAt func(int) string, innerW float32, m CalendarMetrics) float32 {
	if count <= 0 || labelAt == nil {
		return 0
	}
	if !kernelbase.IsFinite32(innerW) {
		innerW = 1
	}
	rows := 1
	rowW := float32(0)
	maxRunes := int((innerW-16)/7.5) + 2
	for i := range count {
		if m.PresetsMaxHeight > 0 && float32(rows)*m.ControlHeightSmall+float32(rows-1)*m.SpaceMicro >= m.PresetsMaxHeight {
			break
		}
		label := labelAt(i)
		runes := 0
		if len(label) <= maxRunes {
			runes = utf8.RuneCountInString(label)
		} else {
			for range label {
				runes++
				if runes >= maxRunes {
					break
				}
			}
		}
		itemW := max(float32(36), 16+float32(runes)*7.5)
		if rowW > 0 && rowW+m.SpaceMicro+itemW > innerW {
			rows++
			rowW = itemW
		} else if rowW > 0 {
			rowW += m.SpaceMicro + itemW
		} else {
			rowW = itemW
		}
	}
	return float32(rows)*m.ControlHeightSmall + float32(rows-1)*m.SpaceMicro
}

// DatePopoverNaturalHeight returns the unconstrained height of a date picker
// popover panel.
func DatePopoverNaturalHeight(confirm bool, mode Mode, presetsH float32, wideFooter, zoom bool, m CalendarMetrics) float32 {
	h := float32(2 + 2*m.SpaceControl)
	if presetsH > 0 {
		h += min(presetsH, m.PresetsMaxHeight) + m.SpaceTight
	}
	h += CalendarContentHeight(mode, zoom, m)
	h += DatePopoverFooterHeight(confirm, mode, wideFooter, m)
	return h
}

// DatePopoverPanelMetrics computes popover width, edge margin, horizontal
// padding, inner content width, and wide-footer flag.
func DatePopoverPanelMetrics(vw, vh float32, months int, mode Mode, confirm bool, m CalendarMetrics) (edge, panelW, padH, innerW float32, wideFooter bool) {
	vw = kernelbase.NonNegFinite32(vw)
	vh = kernelbase.NonNegFinite32(vh)
	edge = min(float32(12), max(0, min(vw, vh)/4))
	width := m.MonthWidth + 2*m.SpaceGroup + 8
	if VisibleMonths(months, vw, mode) == 2 {
		width = 2*m.MonthWidth + m.SpaceSection + 2*m.SpaceGroup + 8
	}
	panelW = kernelbase.ClampPopupWidth(width, vw, 2*edge)
	wideFooter = confirm && panelW >= 420
	padH = min(m.SpaceGroup, max(0, (panelW-2-32)/2))
	innerW = max(1, panelW-2-2*padH)
	return edge, panelW, padH, innerW, wideFooter
}

// DatePopoverVerticalPadding computes vertical popover padding clamped to room.
func DatePopoverVerticalPadding(room float32, m CalendarMetrics) float32 {
	if !kernelbase.IsFinite32(room) {
		return 0
	}
	return min(m.SpaceControl, max(0, (room-2-32)/2))
}

// DatePopoverPresetsCap computes the maximum scroll height for the presets strip.
func DatePopoverPresetsCap(room, padV float32, confirm bool, mode Mode, wideFooter bool, m CalendarMetrics) float32 {
	room = kernelbase.NonNegFinite32(room)
	padV = kernelbase.NonNegFinite32(padV)
	avail := max(0, room-2-2*padV-DatePopoverFooterHeight(confirm, mode, wideFooter, m))
	presetsCap := min(m.PresetsMaxHeight, max(m.ControlHeightSmall, avail/3))
	return min(presetsCap, max(0, avail-m.SpaceTight))
}

// ChooseDatePopoverPlacement selects whether to open above or below the anchor
// and returns the available vertical room.
func ChooseDatePopoverPlacement(vh float32, anchor Rect, above, below, edge, naturalH float32) (openAbove bool, room float32) {
	vh = kernelbase.NonNegFinite32(vh)
	above = kernelbase.NonNegFinite32(above)
	below = kernelbase.NonNegFinite32(below)
	edge = kernelbase.NonNegFinite32(edge)
	naturalH = kernelbase.NonNegFinite32(naturalH)
	fallback := max(0, vh-2*edge)
	if !kernelbase.IsFiniteRect(anchor) || (anchor.W <= 0 && anchor.H <= 0) {
		return false, fallback
	}
	if below >= naturalH || below >= above {
		return false, min(fallback, below)
	}
	return true, min(fallback, above)
}
