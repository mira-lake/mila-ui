package floatingpanelcore

import "github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"

const (
	defaultViewportWidth  = 640
	defaultViewportHeight = 480
	defaultPanelWidth     = 360
	minPanelWidth         = 220
	panelEdgeMargin       = 12
	panelAnchorGap        = 8
	defaultEstPanelHeight = 196
	maxMorphShiftX        = 18
	maxMorphShiftY        = 12
	exitMorphScale        = 0.45
	endPlacementTopOffset = 4
	centeredTopRatio      = 0.36
	morphOffsetFactor     = 0.12
	centeredMorphStartY   = 8
	bodyPaddingDefault    = 16
	bodyPaddingUnderHead  = 6
	bodyPaddingAboveFoot  = 14
	footerMaxHorizPadding = 16
	footerWidthPadDivisor = 10
	iconBoxCompact        = 28
	iconBoxWithSubtitle   = 32
	iconSizeCompact       = 14
	iconSizeWithSubtitle  = 15
	iconTopMarginSubtitle = 2
)

// Rect describes an axis-aligned rectangle in DIP coordinates.
type Rect = kernelbase.Rect

func rectValidPositive(r Rect) bool {
	return kernelbase.IsFinite32(r.X) && kernelbase.IsFinite32(r.Y) && kernelbase.PosFinite32(r.W) && kernelbase.PosFinite32(r.H)
}

// Placement selects the preferred position of a floating panel relative to its
// anchor bounds. The panel flips or clamps within the viewport automatically
// when the preferred side lacks room.
type Placement uint8

const (
	// PlacementAuto places the panel below the anchor aligned to its start edge,
	// flipping above when space below is tight.
	PlacementAuto Placement = iota
	// PlacementBelow prefers below the anchor and flips above if needed.
	PlacementBelow
	// PlacementAbove prefers above the anchor and flips below if needed.
	PlacementAbove
	// PlacementEnd prefers the trailing side of the anchor, falling back to the
	// leading side or below on tight windows.
	PlacementEnd
)

// AnchorSnapshot records an element's committed bounds together with the
// viewport dimensions observed at that layout pass.
type AnchorSnapshot struct {
	Bounds  Rect
	WindowW float32
	WindowH float32
}

// AnchorStatus describes whether a tracked anchor or owner remains available.
type AnchorStatus uint8

const (
	// AnchorUnavailable indicates the target is missing, disabled, or scrolled
	// out of view and the floating session should dismiss.
	AnchorUnavailable AnchorStatus = iota
	// AnchorVisible indicates the target is currently within view or an
	// unbound centered session has no previously committed anchor box.
	AnchorVisible
	// AnchorNeedsMarginCheck indicates the target fell past the right or bottom
	// viewport edge after a resize and remains valid only if the UI layer
	// confirms visibility within RightMargin and BottomMargin.
	AnchorNeedsMarginCheck
)

// AnchorCheckResult reports the availability outcome, updated snapshot, and
// overflow margins required when Status is AnchorNeedsMarginCheck.
type AnchorCheckResult struct {
	Status       AnchorStatus
	Snapshot     AnchorSnapshot
	RightMargin  float32
	BottomMargin float32
}

// EvaluateAnchor determines whether a tracked owner or anchor element remains
// available to host an open floating panel. When allowUnbound is true, a handle
// with no previously visible box can open and keep a centered panel.
func EvaluateAnchor(valid, disabled, inView, allowUnbound bool, now, last AnchorSnapshot) AnchorCheckResult {
	if !valid {
		if allowUnbound && last == (AnchorSnapshot{}) {
			return AnchorCheckResult{Status: AnchorVisible}
		}
		return AnchorCheckResult{Status: AnchorUnavailable}
	}
	if disabled {
		return AnchorCheckResult{Status: AnchorUnavailable}
	}
	if !kernelbase.IsFinite32(now.WindowW) || !kernelbase.IsFinite32(now.WindowH) || !kernelbase.IsFiniteRect(now.Bounds) {
		return AnchorCheckResult{Status: AnchorUnavailable}
	}
	if inView {
		return AnchorCheckResult{Status: AnchorVisible, Snapshot: now}
	}
	// A smaller viewport can crop a position or reflow it past the right
	// or bottom edge. Its top-left origin stays fixed, including on scroll.
	shrank := now.WindowW < last.WindowW || now.WindowH < last.WindowH
	if last == (AnchorSnapshot{}) || !rectValidPositive(now.Bounds) || (!shrank && now.Bounds != last.Bounds) {
		return AnchorCheckResult{Status: AnchorUnavailable, Snapshot: now}
	}
	outside := now.Bounds.X >= now.WindowW || now.Bounds.Y >= now.WindowH
	if !outside {
		return AnchorCheckResult{Status: AnchorUnavailable, Snapshot: now}
	}
	rightMargin := kernelbase.ClampNonNeg32(kernelbase.Saturate32(float64(now.Bounds.X) + float64(now.Bounds.W) - float64(now.WindowW)))
	bottomMargin := kernelbase.ClampNonNeg32(kernelbase.Saturate32(float64(now.Bounds.Y) + float64(now.Bounds.H) - float64(now.WindowH)))
	return AnchorCheckResult{
		Status:       AnchorNeedsMarginCheck,
		Snapshot:     now,
		RightMargin:  rightMargin,
		BottomMargin: bottomMargin,
	}
}

// LayoutInput supplies viewport bounds, requested width, last measured height,
// anchor rectangle, placement preference, and text direction for ResolveLayout.
type LayoutInput struct {
	WindowW        float32
	WindowH        float32
	RequestedWidth float32
	MeasuredHeight float32
	Anchor         Rect
	Placement      Placement
	RTL            bool
}

// PanelLayout describes the clamped panel frame, vertical alignment gaps, and
// entrance morph offset produced by ResolveLayout.
type PanelLayout struct {
	PanelW      float32
	MaxAvailH   float32
	EdgeMarginY float32
	PanelX      float32
	TopGap      float32
	BottomGap   float32
	PlaceAbove  bool
	HasAnchor   bool
	MorphDX     float32
	MorphDY     float32
}

// ResolveLayout normalizes viewport and panel dimensions, places the panel
// relative to its anchor (or centers it when unbound), flips when space on the
// preferred side is tight, clamps within viewport margins, and computes the
// entrance morph offset. Normal finite inputs preserve float32 boundary
// precision, falling back to wide precision only on float32 overflow.
func ResolveLayout(in LayoutInput) PanelLayout {
	winW := kernelbase.PosFiniteOrDefault32(in.WindowW, defaultViewportWidth)
	winH := kernelbase.PosFiniteOrDefault32(in.WindowH, defaultViewportHeight)

	edgeMarginX := min(float32(panelEdgeMargin), max(float32(0), (winW-1)*0.5))
	edgeMarginY := min(float32(panelEdgeMargin), max(float32(0), (winH-1)*0.5))
	maxAvailW := max(float32(0), winW-2*edgeMarginX)
	maxAvailH := max(float32(0), winH-2*edgeMarginY)

	panelW := min(max(kernelbase.PosFiniteOrDefault32(in.RequestedWidth, defaultPanelWidth), minPanelWidth), maxAvailW)
	estH := min(kernelbase.PosFiniteOrDefault32(in.MeasuredHeight, defaultEstPanelHeight), maxAvailH)

	if !rectValidPositive(in.Anchor) {
		x := kernelbase.Clamp32((winW-panelW)*0.5, edgeMarginX, winW-edgeMarginX-panelW)
		estY := kernelbase.Clamp32(edgeMarginY+(maxAvailH-estH)*centeredTopRatio, edgeMarginY, winH-edgeMarginY-estH)
		dx, dy := morphStartOffset(x, estY, panelW, estH, Rect{}, false)
		return PanelLayout{
			PanelW:      panelW,
			MaxAvailH:   maxAvailH,
			EdgeMarginY: edgeMarginY,
			PanelX:      x,
			HasAnchor:   false,
			MorphDX:     dx,
			MorphDY:     dy,
		}
	}

	x := in.Anchor.X
	if in.RTL {
		x = kernelbase.FiniteAdd32(x, kernelbase.FiniteSub32(in.Anchor.W, panelW))
	}
	var placeAbove bool
	var desiredTop float32

	switch in.Placement {
	case PlacementEnd:
		if sideX, ok := resolveEndPlacement(winW, edgeMarginX, panelW, in.Anchor, in.RTL); ok {
			x = sideX
			desiredTop = kernelbase.FiniteSub32(in.Anchor.Y, endPlacementTopOffset)
		} else {
			placeAbove, desiredTop = verticalAnchorPlacement(winH, edgeMarginY, estH, in.Anchor, false)
		}
	case PlacementAbove:
		placeAbove, desiredTop = verticalAnchorPlacement(winH, edgeMarginY, estH, in.Anchor, true)
	default:
		placeAbove, desiredTop = verticalAnchorPlacement(winH, edgeMarginY, estH, in.Anchor, false)
	}

	x = kernelbase.Clamp32(x, edgeMarginX, winW-edgeMarginX-panelW)
	if placeAbove {
		bottomGap := kernelbase.Clamp32(kernelbase.FiniteSub32(winH-edgeMarginY, kernelbase.FiniteSub32(in.Anchor.Y, panelAnchorGap)), 0, maxAvailH)
		estY := kernelbase.Clamp32(kernelbase.FiniteSub32(kernelbase.FiniteSub32(in.Anchor.Y, panelAnchorGap), estH), edgeMarginY, winH-edgeMarginY-estH)
		dx, dy := morphStartOffset(x, estY, panelW, estH, in.Anchor, true)
		return PanelLayout{
			PanelW:      panelW,
			MaxAvailH:   maxAvailH,
			EdgeMarginY: edgeMarginY,
			PanelX:      x,
			BottomGap:   bottomGap,
			PlaceAbove:  true,
			HasAnchor:   true,
			MorphDX:     dx,
			MorphDY:     dy,
		}
	}
	topGap := kernelbase.Clamp32(kernelbase.FiniteSub32(desiredTop, edgeMarginY), 0, maxAvailH)
	estY := kernelbase.Clamp32(kernelbase.FiniteAdd32(edgeMarginY, topGap), edgeMarginY, winH-edgeMarginY-estH)
	dx, dy := morphStartOffset(x, estY, panelW, estH, in.Anchor, true)
	return PanelLayout{
		PanelW:      panelW,
		MaxAvailH:   maxAvailH,
		EdgeMarginY: edgeMarginY,
		PanelX:      x,
		TopGap:      topGap,
		HasAnchor:   true,
		MorphDX:     dx,
		MorphDY:     dy,
	}
}

func resolveEndPlacement(winW, edgeMarginX, panelW float32, anchor Rect, rtl bool) (x float32, placed bool) {
	rightX32 := anchor.X + anchor.W + panelAnchorGap
	rightEdge32 := rightX32 + panelW
	leftX32 := anchor.X - panelAnchorGap - panelW
	maxRight32 := winW - edgeMarginX
	if kernelbase.IsFinite32(rightX32) && kernelbase.IsFinite32(rightEdge32) && kernelbase.IsFinite32(leftX32) && kernelbase.IsFinite32(maxRight32) {
		fitsRight, fitsLeft := rightEdge32 <= maxRight32, leftX32 >= edgeMarginX
		if fitsRight && (!rtl || !fitsLeft) {
			return rightX32, true
		}
		if fitsLeft {
			return leftX32, true
		}
		return 0, false
	}
	// Overflow fallback in wide precision so extreme finite float32 coordinates
	// never produce NaN/Inf comparisons.
	rightX64 := float64(anchor.X) + float64(anchor.W) + panelAnchorGap
	leftX64 := float64(anchor.X) - panelAnchorGap - float64(panelW)
	maxRight64 := float64(winW) - float64(edgeMarginX)
	fitsRight, fitsLeft := rightX64+float64(panelW) <= maxRight64, leftX64 >= float64(edgeMarginX)
	if fitsRight && (!rtl || !fitsLeft) {
		return kernelbase.Saturate32(rightX64), true
	}
	if fitsLeft {
		return kernelbase.Saturate32(leftX64), true
	}
	return 0, false
}

func verticalAnchorPlacement(winH, edgeMarginY, estH float32, anchor Rect, preferAbove bool) (placeAbove bool, desiredTop float32) {
	belowY32 := anchor.Y + anchor.H + panelAnchorGap
	belowRoom32 := winH - edgeMarginY - belowY32
	aboveRoom32 := anchor.Y - panelAnchorGap - edgeMarginY
	if kernelbase.IsFinite32(belowY32) && kernelbase.IsFinite32(belowRoom32) && kernelbase.IsFinite32(aboveRoom32) {
		if preferAbove {
			if aboveRoom32 >= estH || aboveRoom32 >= belowRoom32 {
				return true, 0
			}
			return false, belowY32
		}
		if belowRoom32 >= estH || belowRoom32 >= aboveRoom32 {
			return false, belowY32
		}
		return true, 0
	}
	// Overflow fallback in wide precision so extreme finite float32 coordinates
	// never flip or produce NaN/Inf comparisons.
	belowY64 := float64(anchor.Y) + float64(anchor.H) + panelAnchorGap
	belowRoom64 := float64(winH) - float64(edgeMarginY) - belowY64
	aboveRoom64 := float64(anchor.Y) - panelAnchorGap - float64(edgeMarginY)
	if preferAbove {
		if aboveRoom64 >= float64(estH) || aboveRoom64 >= belowRoom64 {
			return true, 0
		}
		return false, kernelbase.Saturate32(belowY64)
	}
	if belowRoom64 >= float64(estH) || belowRoom64 >= aboveRoom64 {
		return false, kernelbase.Saturate32(belowY64)
	}
	return true, 0
}

func morphStartOffset(panelX, panelY, panelW, panelH float32, anchor Rect, hasAnchor bool) (tx, ty float32) {
	if !hasAnchor || !rectValidPositive(anchor) {
		return 0, centeredMorphStartY
	}
	acx := float64(anchor.X) + float64(anchor.W)*0.5
	acy := float64(anchor.Y) + float64(anchor.H)*0.5
	pcx := float64(panelX) + float64(panelW)*0.5
	pcy := float64(panelY) + float64(panelH)*0.5
	dx := kernelbase.Clamp64((acx-pcx)*morphOffsetFactor, -maxMorphShiftX, maxMorphShiftX)
	dy := kernelbase.Clamp64((acy-pcy)*morphOffsetFactor, -maxMorphShiftY, maxMorphShiftY)
	return float32(dx), float32(dy)
}

func exitMorphOffset(dx, dy float32) (float32, float32) {
	dx = kernelbase.FiniteOrZero32(dx)
	dy = kernelbase.FiniteOrZero32(dy)
	return float32(kernelbase.Clamp64(float64(dx)*exitMorphScale, -maxMorphShiftX, maxMorphShiftX)),
		float32(kernelbase.Clamp64(float64(dy)*exitMorphScale, -maxMorphShiftY, maxMorphShiftY))
}

// ChromeInput describes the header, footer, and width inputs that govern
// floating panel chrome spacing and header alignment.
type ChromeInput struct {
	HasTitle        bool
	HasSubtitle     bool
	HasIcon         bool
	ShowCloseButton bool
	HasFooter       bool
	PanelWidth      float32
}

// ChromeLayout contains the pure layout dimensions and alignment rules for a
// floating panel's header, scrolling body, and footer.
type ChromeLayout struct {
	HasHeader          bool
	AlignHeaderStart   bool
	IconBoxSize        float32
	IconSize           float32
	IconTopMargin      float32
	IconUseCardRadius  bool
	BodyPaddingTop     float32
	BodyPaddingBottom  float32
	FooterPaddingHoriz float32
}

// ResolveChromeLayout computes header visibility, icon badge sizing, body
// vertical padding, and responsive footer horizontal padding.
func ResolveChromeLayout(in ChromeInput) ChromeLayout {
	hasHeader := in.HasTitle || in.HasSubtitle || in.HasIcon || in.ShowCloseButton
	out := ChromeLayout{
		HasHeader:         hasHeader,
		AlignHeaderStart:  in.HasSubtitle,
		IconBoxSize:       iconBoxCompact,
		IconSize:          iconSizeCompact,
		BodyPaddingTop:    bodyPaddingDefault,
		BodyPaddingBottom: bodyPaddingDefault,
	}
	if in.HasSubtitle {
		out.IconBoxSize = iconBoxWithSubtitle
		out.IconSize = iconSizeWithSubtitle
		out.IconTopMargin = iconTopMarginSubtitle
		out.IconUseCardRadius = true
	}
	if hasHeader {
		out.BodyPaddingTop = bodyPaddingUnderHead
	}
	if in.HasFooter {
		out.BodyPaddingBottom = bodyPaddingAboveFoot
	}
	if kernelbase.PosFinite32(in.PanelWidth) {
		out.FooterPaddingHoriz = min(float32(footerMaxHorizPadding), in.PanelWidth/footerWidthPadDivisor)
	}
	return out
}
