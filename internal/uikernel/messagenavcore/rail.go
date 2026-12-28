package messagenavcore

import (
	"math"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const waveSigma2 = 2.2

// TickRestTone identifies the semantic resting color slot for a rail tick.
type TickRestTone uint8

const (
	// TickToneQuiet is the resting ink for distant turns.
	TickToneQuiet TickRestTone = iota
	// TickTonePrimary is the resting ink for the active turn.
	TickTonePrimary
	// TickToneNeighbor is the resting ink for turns adjacent (distance 1) to active.
	TickToneNeighbor
	// TickToneFarNeighbor is the resting ink for turns at distance 2 from active.
	TickToneFarNeighbor
	// TickToneChapter is the resting ink for the active chapter.
	TickToneChapter
	// TickToneChapterNear is the resting ink for chapters at distance 1.
	TickToneChapterNear
	// TickToneChapterMid is the resting ink for chapters at distance 2.
	TickToneChapterMid
	// TickToneChapterFar is the resting ink for distant chapters.
	TickToneChapterFar
	// TickTonePending is the resting ink for a pending navigation target.
	TickTonePending
)

// TickPeakTone identifies the semantic peak color slot for an excited rail tick.
type TickPeakTone uint8

const (
	// TickPeakPrimary is the wave peak ink for turns.
	TickPeakPrimary TickPeakTone = iota
	// TickPeakChapter is the wave peak ink for chapters and pending targets.
	TickPeakChapter
)

// TickMetrics describes the target resting and wave-excited geometry and color
// roles for one tick row on the navigation rail.
type TickMetrics struct {
	BaseW      float32
	TargetW    float32
	BaseH      float32
	TargetH    float32
	Glow       float32
	RestTone   TickRestTone
	PeakTone   TickPeakTone
	ActiveWave bool
}

// RailDimensions returns the rail width, tick row pitch, and start inset for
// fine or coarse pointers.
func RailDimensions(coarsePointer bool) (width, pitch, inset float32) {
	if coarsePointer {
		return 44, 44, 14
	}
	return 36, 12, 8
}

// RailHeight bounds the rail's height to fit entryCount ticks without
// exceeding the requested or default height.
func RailHeight(optHeight float32, entryCount int, pitch float32) float32 {
	height := DefaultHeight(optHeight)
	pitch = max(float32(0), kernelbase.FiniteOrZero32(pitch))
	if entryCount < 0 {
		entryCount = 0
	}
	return min(height, max(pitch, float32(entryCount)*pitch))
}

// FitRailHeight keeps partial ticks out of a changing viewport.
func FitRailHeight(height, available, pitch float32) float32 {
	pitch = kernelbase.FiniteOrZero32(pitch)
	limit := min(kernelbase.FiniteOrZero32(height), kernelbase.FiniteOrZero32(available))
	if limit <= 0 || pitch <= 0 {
		return 0
	}
	return min(limit, float32(math.Floor(float64(limit)/float64(pitch))*float64(pitch)))
}

// ComputeTickMetrics evaluates the resting staircase taper and Gaussian wave
// response for one rail tick.
func ComputeTickMetrics(rowIndex, activeIndex, cursor int, kind Kind, current, pending, over, keyboard, reduced bool, pointerY, pitch float32) TickMetrics {
	pitch = kernelbase.FiniteOrZero32(pitch)
	pointerY = kernelbase.FiniteOrZero32(pointerY)
	distance := 0.0
	activeWave := false
	if rowIndex >= 0 {
		if keyboard {
			if cursor >= 0 {
				distance = math.Abs(float64(rowIndex - cursor))
				activeWave = true
			}
		} else if over && pitch > 0 {
			distance = math.Abs(float64((pointerY - pitch/2) / pitch))
			activeWave = true
		}
	}
	influence := float32(0)
	if activeWave && !reduced {
		influence = float32(math.Exp(-distance * distance / waveSigma2))
	}

	restDist := -1
	if rowIndex >= 0 && activeIndex >= 0 {
		restDist = rowIndex - activeIndex
		if restDist < 0 {
			restDist = -restDist
		}
	}
	if current {
		restDist = 0
	}

	restTone, peakTone := TickToneQuiet, TickPeakPrimary
	baseW, peakW := float32(4), float32(25)
	baseH, peakH := float32(1), float32(2.4)
	switch restDist {
	case 0:
		restTone = TickTonePrimary
		baseW, peakW = 16, 26
		baseH, peakH = 1.5, 2.6
	case 1:
		restTone = TickToneNeighbor
		baseW = 11
	case 2:
		restTone = TickToneFarNeighbor
		baseW = 7
	}
	if kind == KindChapter {
		peakTone = TickPeakChapter
		peakW, peakH = 26, 2.6
		switch restDist {
		case 0:
			restTone = TickToneChapter
			baseW, baseH = 17, 1.6
		case 1:
			restTone = TickToneChapterNear
			baseW, baseH = 13, 1.25
		case 2:
			restTone = TickToneChapterMid
			baseW, baseH = 10, 1.25
		default:
			restTone = TickToneChapterFar
			baseW, baseH = 8, 1.25
		}
	}
	if pending {
		restTone, peakTone = TickTonePending, TickPeakChapter
		baseW, peakW = 17, 26
		baseH, peakH = 1.6, 2.6
	}
	targetW := baseW + (peakW-baseW)*influence
	targetH := baseH + (peakH-baseH)*influence*influence
	glow := float32(math.Pow(float64(influence), 1.35))
	if reduced && activeWave && distance < .55 {
		glow = 1
	}
	return TickMetrics{
		BaseW:      baseW,
		TargetW:    targetW,
		BaseH:      baseH,
		TargetH:    targetH,
		Glow:       glow,
		RestTone:   restTone,
		PeakTone:   peakTone,
		ActiveWave: activeWave,
	}
}

// TickDrawRect computes the start-aligned painted rectangle for one rail tick.
// Snap 1 DIP resting hairlines onto an integer DIP row so thickness stays
// uniform under fractional DPI and half-DIP parent offsets.
func TickDrawRect(rectX, rectY, rectW, rectH, baseW, animW, animH, inset float32, rtl bool) (x, y, w, h float32) {
	rectX = kernelbase.FiniteOrZero32(rectX)
	rectY = kernelbase.FiniteOrZero32(rectY)
	rectW = kernelbase.FiniteOrZero32(rectW)
	rectH = kernelbase.FiniteOrZero32(rectH)
	baseW = kernelbase.FiniteOrZero32(baseW)
	animW = kernelbase.FiniteOrZero32(animW)
	animH = kernelbase.FiniteOrZero32(animH)
	inset = kernelbase.FiniteOrZero32(inset)

	rectW = max(0, rectW)
	rectH = max(0, rectH)
	inset = min(rectW, max(0, inset))
	animH = min(rectH, max(0, animH))
	maxW := min(float32(28), rectW-inset, max(0, baseW, rectW-inset-1))
	drawW := min(maxW, max(float32(4), animW))
	offset := float64(inset)
	if rtl {
		offset = max(0, float64(rectW)-offset-float64(drawW))
	}
	left := float64(rectX) + offset
	space := float64(rectH) - float64(animH)
	top := float64(rectY) + space/2
	if animH <= 1.05 {
		center := float64(rectY) + float64(rectH)/2
		if center > math.MaxFloat32 {
			return rectX, rectY, 0, 0
		}
		// Snap at drawing precision so fractional rows keep their pixel alignment.
		top = math.Floor(float64(float32(center)))
		top = max(float64(rectY), min(top, float64(rectY)+space))
	}
	return rowPaintRect(rectX, rectY, left, top, drawW, animH)
}

// Keep an unrepresentable rectangle empty at the sanitized row origin.
func rowPaintRect(rowX, rowY float32, left, top float64, w, h float32) (float32, float32, float32, float32) {
	if left+float64(w) > math.MaxFloat32 || top+float64(h) > math.MaxFloat32 {
		return rowX, rowY, 0, 0
	}
	return float32(left), float32(top), w, h
}

// PreviewGeometry computes the rail preview tooltip width, maximum height, and
// whether enough lateral space exists to attach beside the rail tick.
func PreviewGeometry(winW, winH, anchorX, anchorW, edge, gap float32) (width, maxHeight float32, attachBeside bool) {
	winW = max(float32(0), kernelbase.FiniteOrZero32(winW))
	winH = max(float32(0), kernelbase.FiniteOrZero32(winH))
	anchorX = kernelbase.FiniteOrZero32(anchorX)
	anchorW = max(float32(0), kernelbase.FiniteOrZero32(anchorW))
	edge = max(float32(0), kernelbase.FiniteOrZero32(edge))
	gap = max(float32(0), kernelbase.FiniteOrZero32(gap))

	edge2 := kernelbase.FiniteAdd32(edge, edge)
	maxW := max(float32(1), kernelbase.FiniteSub32(winW, edge2))
	maxHeight = max(float32(1), kernelbase.FiniteSub32(winH, edge2))

	width = min(float32(288), max(float32(80), kernelbase.FiniteSub32(winW, 80)))
	left := float64(anchorX) - float64(edge) - float64(gap)
	right := float64(winW) - float64(anchorX) - float64(anchorW) - float64(edge) - float64(gap)
	side := min(kernelbase.Saturate32(max(left, right)), maxW)
	if side >= 80 {
		attachBeside = true
		width = min(width, side)
	} else {
		attachBeside = false
		width = min(width, maxW)
	}
	return width, maxHeight, attachBeside
}
