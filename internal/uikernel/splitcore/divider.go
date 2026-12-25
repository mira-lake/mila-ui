package splitcore

import "github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"

// DividerGeometry describes the resolved coordinates, clamp limits, and sign
// direction of a native splitter divider inside its rail.
type DividerGeometry struct {
	Shown      float32
	MaxShown   float32
	Sign       float32
	LineX      float32
	HandleLeft float32
	Grip       float32
	Reset      float32
}

// ComputeDividerGeometry computes divider coordinates, RTL sign inversion, and
// sanitized clamp/reset metrics in rail-local coordinates.
func ComputeDividerGeometry(saved float32, hasSaved bool, reset, minPane, room, grip float32, rtl bool) DividerGeometry {
	minPane = kernelbase.ClampNonNeg32(minPane)
	room = kernelbase.ClampNonNeg32(room)
	grip = kernelbase.ClampNonNeg32(grip)
	if !kernelbase.IsFinite32(reset) {
		reset = minPane
	}
	maxShown := max(minPane, room-1-minPane)
	shown := fittedWidth(saved, hasSaved, minPane, room)
	sign := float32(1)
	lineX := shown
	if rtl {
		sign = -1
		lineX = room - shown - 1
	}
	handleLeft64 := float64(lineX) - (float64(grip)-1)/2
	handleLeft := kernelbase.Saturate32(handleLeft64)
	return DividerGeometry{
		Shown:      shown,
		MaxShown:   maxShown,
		Sign:       sign,
		LineX:      lineX,
		HandleLeft: handleLeft,
		Grip:       grip,
		Reset:      reset,
	}
}
