package calendarcore

import (
	"math"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const (
	// reelPitchRad is the angular spacing (20 degrees) between adjacent slots
	// on the virtual drum cylinder.
	reelPitchRad = math.Pi / 9
	// reelColonWidth is the nominal width of the hour-minute colon separator.
	reelColonWidth float32 = 10
	// reelDateTimeGap is the nominal gap separating date and time drums.
	reelDateTimeGap float32 = 16
	// MaxProjectedReelSlots is the fixed capacity of visible cylinder slots (-5..+5).
	MaxProjectedReelSlots = 11
	reelProjectionHalf    = MaxProjectedReelSlots / 2
)

// ReelProjectedSlot holds perspective-projected geometry for one visible drum
// slot without referencing UI types.
type ReelProjectedSlot struct {
	Slot     int
	EntryIdx int
	YOff     float32
	ScaleX   float32
	ScaleY   float32
	Alpha    float32
	InLens   bool
}

func reelCenter(shown float32) int { return int(math.Floor(float64(shown) + 0.5)) }

func reelAngle(slot int, shown float32) (float64, bool) {
	theta := (float64(slot) - float64(shown)) * reelPitchRad
	return theta, math.Abs(theta) < math.Pi/2-0.02
}

// ProjectReelSlots projects up to MaxProjectedReelSlots visible drum slots
// around shown onto the virtual cylinder of radius, storing results in out
// without heap allocation.
func ProjectReelSlots(shown, radius float32, sp ReelColSpec, out *[MaxProjectedReelSlots]ReelProjectedSlot) int {
	if out == nil || sp.Count <= 0 || !kernelbase.IsFinite32(shown) || !kernelbase.PosFinite32(radius) {
		return 0
	}
	centerSlot := sp.SlotBase + reelCenter(shown)
	count := 0
	for k := -reelProjectionHalf; k <= reelProjectionHalf; k++ {
		slot := centerSlot + k
		var entryIdx int
		if sp.Cyclic {
			entryIdx = ModFloor(slot, sp.Count)
		} else {
			if slot < 0 || slot >= sp.Count {
				continue
			}
			entryIdx = slot
		}
		theta, visible := reelAngle(slot-sp.SlotBase, shown)
		if !visible {
			continue
		}
		sinT, cosT := math.Sin(theta), math.Cos(theta)
		persp := float32(4.0 / (5.0 - cosT))
		out[count] = ReelProjectedSlot{
			Slot:     slot,
			EntryIdx: entryIdx,
			YOff:     radius * float32(sinT),
			ScaleX:   persp,
			ScaleY:   persp * float32(cosT),
			Alpha:    float32(math.Pow(cosT, 1.5)),
			InLens:   math.Abs(theta) < 1.18*reelPitchRad,
		}
		count++
	}
	return count
}

// TapReelSlot resolves a vertical tap offset dy (from drum center) to the
// closest non-center visible drum slot on the cylinder.
func TapReelSlot(shown, radius, rowH, dy float32, sp ReelColSpec) (slot int, ok bool) {
	if sp.Count <= 0 || !kernelbase.IsFinite32(shown) || !kernelbase.PosFinite32(radius) || !kernelbase.PosFinite32(rowH) || !kernelbase.IsFinite32(dy) {
		return 0, false
	}
	if float32(math.Abs(float64(dy))) < rowH*0.45 {
		return 0, false
	}
	centerSlot := sp.SlotBase + reelCenter(shown)
	bestK := 0
	bestDist := float32(1e9)
	for k := -reelProjectionHalf; k <= reelProjectionHalf; k++ {
		if k == 0 {
			continue
		}
		cand := centerSlot + k
		if !sp.Cyclic && (cand < 0 || cand >= sp.Count) {
			continue
		}
		theta, visible := reelAngle(cand-sp.SlotBase, shown)
		if !visible {
			continue
		}
		ySlot := radius * float32(math.Sin(theta))
		dist := float32(math.Abs(float64(dy - ySlot)))
		if dist < bestDist && dist <= rowH*0.85 {
			bestDist = dist
			bestK = k
		}
	}
	if bestK != 0 {
		return centerSlot + bestK, true
	}
	return 0, false
}

// StageMetrics computes drum row height, base font size, total stage height,
// and virtual cylinder radius for compact and short-viewport modes.
func StageMetrics(compact, shortViewport bool) (rowH, fontSize, height, radius float32) {
	rowH, fontSize = 42, 20
	rows := float32(5.6)
	if compact {
		rowH, fontSize = 36, 17
	}
	if shortViewport {
		rowH, fontSize, rows = 34, 16, 4.6
	}
	height = float32(math.Round(float64(rowH * rows)))
	radius = rowH / float32(math.Sin(reelPitchRad))
	return rowH, fontSize, height, radius
}

// CardLayoutMetrics computes DateReel card width cap, estimated width, padding,
// and responsive flags from viewport and measured bounds.
func CardLayoutMetrics(layout ReelLayout, vw, vh, measuredWidth, fixedWidth float32) (cardMaxW, estW, pad float32, compact, shortViewport bool) {
	vw = kernelbase.NonNegFinite32(vw)
	vh = kernelbase.NonNegFinite32(vh)
	measuredWidth = kernelbase.NonNegFinite32(measuredWidth)
	fixedWidth = kernelbase.NonNegFinite32(fixedWidth)
	cardMaxW = 520
	if layout == ReelTime {
		cardMaxW = 320
	}
	if fixedWidth > 0 {
		cardMaxW = fixedWidth
	}
	estW = min(cardMaxW, max(1, vw-24))
	if measuredWidth > 0 {
		estW = min(cardMaxW, measuredWidth)
	}
	compact = estW < 440
	shortViewport = vh > 0 && vh < 480
	pad = 20
	if compact {
		pad = 14
	}
	if shortViewport {
		pad = min(pad, 12)
	}
	return cardMaxW, estW, pad, compact, shortViewport
}

// PickerPopoverMetrics computes DateReelPicker popover width, edge margin, and
// maximum vertical scroll room.
func PickerPopoverMetrics(layout ReelLayout, vw, vh float32, anchor Rect) (panelW, edge, room float32) {
	vw = kernelbase.NonNegFinite32(vw)
	vh = kernelbase.NonNegFinite32(vh)
	targetW := float32(480)
	if layout == ReelTime {
		targetW = 320
	}
	if layout == ReelCalendar {
		targetW = 520
	}
	panelW = max(260, min(targetW, vw-24))
	edge = min(float32(12), max(0, min(vw, vh)/4))
	maxRoom := max(float32(160), vh-2*edge)
	if !kernelbase.IsFiniteRect(anchor) {
		room = maxRoom
	} else {
		room = max(anchor.Y, vh-anchor.Y-anchor.H) - 24
		if !kernelbase.IsFinite32(room) || room < 180 {
			room = max(160, vh-24)
		}
		room = min(room, maxRoom)
	}
	return panelW, edge, room
}

// ReelTextWidths carries measured text widths for drum column fitting.
type ReelTextWidths struct {
	RelDay float32
	Month  float32
	CalDay float32
	Year   float32
	Num2   float32
	Period float32
}

// FitColumnWidths assigns widths and horizontal padding to specs, iteratively
// shrinking fontSize down to 14 and proportionally scaling columns if total
// width still exceeds availableWidth.
func FitColumnWidths(specs []ReelColSpec, hasDateCols bool, availableWidth, startFontSize float32, measure func(fontSize float32) ReelTextWidths) (fontSize, dateGap, colonW float32) {
	if len(specs) == 0 || measure == nil {
		return startFontSize, 0, 0
	}
	startFontSize = kernelbase.PosFiniteOrDefault32(startFontSize, 14)
	availableWidth = kernelbase.FiniteOrZero32(availableWidth)
	fontSize = startFontSize
	for range 64 {
		w := measure(fontSize)
		dateGap = 0
		if hasDateCols {
			dateGap = reelDateTimeGap
		}
		colonW = reelColonWidth
		total := dateGap + colonW
		for i := range specs {
			sp := &specs[i]
			switch sp.Kind {
			case ReelColRelativeDay:
				sp.Width, sp.PadL, sp.PadR = w.RelDay+24, 10, 14
			case ReelColMonth:
				sp.Width, sp.PadL, sp.PadR = w.Month+20, 10, 10
			case ReelColCalendarDay:
				sp.Width, sp.PadL, sp.PadR = w.CalDay+18, 9, 9
			case ReelColYear:
				sp.Width, sp.PadL, sp.PadR = w.Year+22, 11, 11
			case ReelColHour:
				sp.Width, sp.PadL, sp.PadR = w.Num2+16, 8, 8
			case ReelColMinute:
				sp.Width, sp.PadL, sp.PadR = w.Num2+16, 8, 8
			case ReelColPeriod:
				sp.Width, sp.PadL, sp.PadR = w.Period+22, 10, 12
			}
			total += sp.Width
		}
		if total <= availableWidth || availableWidth <= 0 || !kernelbase.PosFinite32(total) {
			break
		}
		if fontSize > 14.5 {
			// Quantized text widths can exceed available width by a fraction of a pixel.
			fontSize = max(float32(14), min(fontSize-0.25, fontSize*availableWidth/total))
			continue
		}
		scale := availableWidth / total
		colonW = min(availableWidth, max(float32(6), float32(math.Floor(float64(colonW*scale)))))
		scale = (availableWidth - colonW) / (total - reelColonWidth)
		dateGap = float32(math.Floor(float64(dateGap * scale)))
		for i := range specs {
			specs[i].Width = float32(math.Floor(float64(specs[i].Width * scale)))
			specs[i].PadL *= scale
			specs[i].PadR *= scale
		}
		break
	}
	return fontSize, dateGap, colonW
}

// ReelFooterRemainingWidth computes the horizontal room left for preset chip
// labels on a single-row footer given measured confirm and cancel text widths.
func ReelFooterRemainingWidth(width, confirmTextW, cancelTextW float32, showReset bool, presetCount int) float32 {
	actionsSingleW := max(float32(88), confirmTextW+28)
	if showReset {
		actionsSingleW += 8 + cancelTextW + 24
	}
	return width - actionsSingleW - 16 - 26*float32(presetCount) - 6*float32(max(0, presetCount-1))
}
