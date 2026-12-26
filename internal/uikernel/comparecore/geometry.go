package comparecore

import "github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"

const (
	dividerCoreWidthDIP float32 = 1.5
	dividerCaseWidthDIP float32 = 3.5

	handleRestWidthDIP   float32 = 28
	handleRestHeightDIP  float32 = 28
	handleHoverGrowDIP   float32 = 2
	handlePressShrinkDIP float32 = 1.5

	chevronSpreadRestDIP float32 = 3.6
	chevronWidthDIP      float32 = 2.6
	chevronHeightDIP     float32 = 3.8
	chevronStrokeDIP     float32 = 1.5

	peekWidthDIP      float32 = 6
	peekHoverWidthDIP float32 = 8
	peekHeightDIP     float32 = 44

	wipeCoreWidthDIP float32 = 2
	wipeCaseWidthDIP float32 = 4

	defaultFocusWidthDIP    float32 = 2
	edgeHideMinVisibleAlpha float32 = 0.25
)

// Rect describes an axis-aligned rectangle in device-independent pixels.
type Rect = kernelbase.Rect

// Point describes a 2D coordinate in device-independent pixels.
type Point struct {
	X, Y float32
}

// ClipInsets holds directional clip insets in percentage [0, 100] for one
// viewport layer.
type ClipInsets struct {
	Top, Right, Bottom, Left float32
}

// ViewportLayer describes visibility and percentage clipping for one aligned
// viewport slot.
type ViewportLayer struct {
	Invisible bool
	Clipped   bool
	Insets    ClipInsets
}

// DualViewportLayout describes visibility and complementary clip insets for
// the before (leading) and after (trailing) viewports.
type DualViewportLayout struct {
	Before ViewportLayer
	After  ViewportLayer
}

// ComputeDualViewport computes complementary visibility and percentage clip
// insets for the before and after viewports. A fully occluded layer is marked
// Invisible (zero paint, pointer, focus and assistive exposure) while
// preserving its layout room; complementary percentage insets resolve against
// the current frame's laid-out width in both painting and hit-testing,
// preventing lag during resizes.
func ComputeDualViewport(shown float32, rtl bool) DualViewportLayout {
	s := clamp01(shown)
	hideBefore := s <= 0
	hideAfter := s >= 1

	var out DualViewportLayout
	out.Before.Invisible = hideBefore
	out.After.Invisible = hideAfter

	if !hideBefore && !hideAfter {
		pct := s * 100
		rem := max(float32(0), 100-pct)
		out.Before.Clipped = true
		out.After.Clipped = true
		if rtl {
			out.Before.Insets.Left = rem
			out.After.Insets.Right = pct
		} else {
			out.Before.Insets.Right = rem
			out.After.Insets.Left = pct
		}
	}
	return out
}

// LabelVisibility computes corner badge opacity in [0, 1] so badges dissolve
// automatically before the divider reaches them. Before the first layout pass
// (non-positive width or badgeW), it falls back to a normalized visibility
// ramp so hidden-side badges do not flash on initial mount at 0 or 1.
func LabelVisibility(shown, width, badgeW float32, leading, rtl bool) float32 {
	s := clamp01(shown)
	if !isFinite32(width) || !isFinite32(badgeW) || width <= 0 || badgeW <= 0 {
		if leading {
			return smoothstep(0.08, 0.22, s)
		}
		return smoothstep(0.08, 0.22, 1-s)
	}
	divX := dividerX(s, width, rtl)
	occupied := float64(LabelInsetDIP) + float64(badgeW) + float64(labelClearanceDIP)
	var available float64
	if leading != rtl {
		available = float64(divX)
	} else {
		available = float64(width) - float64(divX)
	}
	return smoothstep64(occupied, occupied+float64(labelFadeBandDIP), available)
}

// DividerLayoutInput supplies visual state and bounds for laying out the
// comparison divider, handle, edge-peek tab, and focus ring.
type DividerLayoutInput struct {
	Bounds         Rect
	Shown          float32
	HasLogicalEdge bool
	LogicalEdge    bool
	Radius         float32
	RTL            bool
	Edge           EdgeBehavior
	Hover          float32
	Press          float32
	Focused        bool
	HighContrast   bool
	FocusWidth     float32
	FocusOffset    float32
	FocusHasHalo   bool
}

// DividerLineLayout describes the two-tone contrast casing and core rects for
// a vertical divider or wipe sweep hairline.
type DividerLineLayout struct {
	Visible  bool
	CaseRect Rect
	CoreRect Rect
	Alpha    float32
}

// FocusRingLayout describes an optional keyboard focus ring and high-contrast
// outer halo.
type FocusRingLayout struct {
	Visible    bool
	Ring       Rect
	RingRadius float32
	RingWidth  float32
	HasHalo    bool
	Halo       Rect
	HaloRadius float32
	HaloWidth  float32
	Alpha      float32
}

// CenterHandleLayout describes the circular comparison drag handle, its outer
// contrast collar, paired outward chevrons, and optional focus ring.
type CenterHandleLayout struct {
	Visible       bool
	Collar        Rect
	CollarRadius  float32
	Box           Rect
	Radius        float32
	Alpha         float32
	PressMix      float32
	Chevrons      [2][3]Point
	ChevronStroke float32
	Focus         FocusRingLayout
}

// EdgePeekLayout describes the compact centered edge grab tab shown at 0 and 1
// under EdgePeek, along with its grip bar and optional focus ring.
type EdgePeekLayout struct {
	Visible      bool
	Collar       Rect
	CollarRadius float32
	Box          Rect
	Radius       float32
	Bar          Rect
	BarRadius    float32
	Alpha        float32
	EdgeMix      float32
	Focus        FocusRingLayout
}

// DividerLayout holds all paintable geometric primitives for a comparison
// divider frame. Unused sub-parts have Visible set to false.
type DividerLayout struct {
	Line       DividerLineLayout
	Handle     CenterHandleLayout
	Peek       EdgePeekLayout
	FrameFocus FocusRingLayout
}

// ComputeDividerLayout resolves divider line, center handle, edge-peek tab,
// and focus ring geometry for the given bounds and visual state. Non-finite or
// non-positive bounds yield an empty layout.
func ComputeDividerLayout(in DividerLayoutInput) DividerLayout {
	if !validBounds(in.Bounds) {
		return DividerLayout{}
	}
	r := in.Bounds
	shown := clamp01(in.Shown)
	hover := clamp01(in.Hover)
	press := clamp01(in.Press)
	radius := kernelbase.ClampNonNeg32(in.Radius)
	focusWidth := sanitizeFocusWidth(in.FocusWidth)
	focusOffset := sanitizeFocusOffset(in.FocusOffset)

	edgeT := edgeProximity(shown)
	localDivX := dividerX(shown, r.W, in.RTL)
	divX := r.X + localDivX

	var out DividerLayout
	if in.Edge == EdgeHide {
		logicalEdge := exactEdge(float64(shown))
		if in.HasLogicalEdge {
			logicalEdge = in.LogicalEdge
		}
		vis := edgeHideVisibility(shown, logicalEdge)
		if vis <= 0 {
			if in.Focused {
				out.FrameFocus = computeFrameFocusRing(r, radius, focusWidth, in.HighContrast && in.FocusHasHalo)
			}
			return out
		}
		out.Line = computeDividerLine(r, divX, dividerCaseWidthDIP, dividerCoreWidthDIP, vis)
		out.Handle = computeCenterHandle(r, divX, hover, press, in.Focused, in.HighContrast, focusWidth, focusOffset, in.FocusHasHalo, vis)
		return out
	}

	lineVis := 1 - edgeT
	if lineVis > 0.001 {
		out.Line = computeDividerLine(r, divX, dividerCaseWidthDIP, dividerCoreWidthDIP, lineVis)
	}
	if edgeT < 0.999 {
		out.Handle = computeCenterHandle(r, divX, hover, press, in.Focused && edgeT < 0.5, in.HighContrast, focusWidth, focusOffset, in.FocusHasHalo, 1-edgeT)
	}
	if edgeT > 0.001 {
		onLeft := localDivX <= r.W*0.5
		out.Peek = computeEdgePeekTab(r, onLeft, hover, press, in.Focused && edgeT >= 0.5, in.HighContrast, focusWidth, focusOffset, in.FocusHasHalo, edgeT)
	}
	return out
}

// ComputeWipeSweepLine computes the restrained two-tone sweep hairline for a
// mid-flight curtain-wipe transition, fading smoothly to zero near 0 and 1.
func ComputeWipeSweepLine(r Rect, shown float32, rtl bool) DividerLineLayout {
	if !validBounds(r) {
		return DividerLineLayout{}
	}
	s := clamp01(shown)
	vis := smoothstep(0, wipeFadeMargin, s) * smoothstep(0, wipeFadeMargin, 1-s)
	if vis <= 0.001 {
		return DividerLineLayout{}
	}
	divX := r.X + dividerX(s, r.W, rtl)
	return computeDividerLine(r, divX, wipeCaseWidthDIP, wipeCoreWidthDIP, vis)
}

func computeDividerLine(r Rect, divX, caseW, coreW, vis float32) DividerLineLayout {
	cx := clampPaintX(divX, r.X+coreW*0.5, r.X+r.W-coreW*0.5)
	caseRect := Rect{X: cx - caseW*0.5, Y: r.Y, W: caseW, H: r.H}
	coreRect := Rect{X: cx - coreW*0.5, Y: r.Y, W: coreW, H: r.H}
	if !isFiniteRect(caseRect) || !isFiniteRect(coreRect) {
		return DividerLineLayout{}
	}
	return DividerLineLayout{
		Visible:  true,
		CaseRect: caseRect,
		CoreRect: coreRect,
		Alpha:    clamp01(vis),
	}
}

func edgeHideVisibility(shown float32, logicalEdge bool) float32 {
	vis := 1 - edgeProximity(shown)
	if logicalEdge {
		if vis <= 0.001 {
			return 0
		}
		return vis
	}
	if vis < edgeHideMinVisibleAlpha {
		return edgeHideMinVisibleAlpha
	}
	return vis
}

func centerHandleBox(r Rect, divX, hover, press float32) Rect {
	w := handleRestWidthDIP + handleHoverGrowDIP*hover - handlePressShrinkDIP*press
	h := handleRestHeightDIP + handleHoverGrowDIP*hover - handlePressShrinkDIP*press
	if h > r.H-4 {
		h = max(16, r.H-4)
		w = min(w, h)
	}
	halfW := w * 0.5
	cx := clampPaintX(divX, r.X+halfW+2, r.X+r.W-halfW-2)
	cy := r.Y + r.H*0.5
	return Rect{X: cx - halfW, Y: cy - h*0.5, W: w, H: h}
}

func pointInRect(x, y float32, r Rect) bool {
	return x >= r.X && x <= r.X+r.W && y >= r.Y && y <= r.Y+r.H
}

func pointInEdgePeekBand(x, y float32, r Rect, onLeft bool) bool {
	localX := float64(x) - float64(r.X)
	localY := float64(y) - float64(r.Y)
	cy := float64(r.H) * 0.5
	if abs64(localY-cy) > min(float64(edgeHitHalfHDIP), float64(r.H)*0.5) {
		return false
	}
	if onLeft {
		return localX >= 0 && localX <= float64(edgeHitWidthDIP)
	}
	return localX >= float64(r.W)-float64(edgeHitWidthDIP) && localX <= float64(r.W)
}

func abs64(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func computeCenterHandle(
	r Rect,
	divX, hover, press float32,
	focused, highContrast bool,
	focusWidth, focusOffset float32,
	focusHasHalo bool,
	vis float32,
) CenterHandleLayout {
	box := centerHandleBox(r, divX, hover, press)
	cx := box.X + box.W*0.5
	cy := box.Y + box.H*0.5
	radius := min(box.W, box.H) * 0.5
	// Subtle outer contrast collar keeps the pill crisp on both white and black content.
	collar := Rect{X: box.X - 1, Y: box.Y - 1, W: box.W + 2, H: box.H + 2}
	if !isFiniteRect(box) || !isFiniteRect(collar) {
		return CenterHandleLayout{}
	}

	// Paired outward chevrons expand gently on hover for tactile direction cues.
	spread := chevronSpreadRestDIP + 1.0*hover - 0.5*press
	if !isFinite32(cx-spread-chevronWidthDIP) || !isFinite32(cx+spread+chevronWidthDIP) ||
		!isFinite32(cy-chevronHeightDIP) || !isFinite32(cy+chevronHeightDIP) {
		return CenterHandleLayout{}
	}
	chevrons := [2][3]Point{
		{
			{X: cx - spread, Y: cy - chevronHeightDIP},
			{X: cx - spread - chevronWidthDIP, Y: cy},
			{X: cx - spread, Y: cy + chevronHeightDIP},
		},
		{
			{X: cx + spread, Y: cy - chevronHeightDIP},
			{X: cx + spread + chevronWidthDIP, Y: cy},
			{X: cx + spread, Y: cy + chevronHeightDIP},
		},
	}

	out := CenterHandleLayout{
		Visible:       true,
		Collar:        collar,
		CollarRadius:  radius + 1,
		Box:           box,
		Radius:        radius,
		Alpha:         clamp01(vis),
		PressMix:      press,
		Chevrons:      chevrons,
		ChevronStroke: chevronStrokeDIP,
	}
	if focused {
		out.Focus = computeFocusRing(box, radius, focusWidth, focusOffset, highContrast && focusHasHalo, vis)
	}
	return out
}

func computeEdgePeekTab(
	r Rect,
	onLeft bool,
	hover, press float32,
	focused, highContrast bool,
	focusWidth, focusOffset float32,
	focusHasHalo bool,
	vis float32,
) EdgePeekLayout {
	tabW := peekWidthDIP + (peekHoverWidthDIP-peekWidthDIP)*hover - 0.5*press
	tabH := min(peekHeightDIP+4*hover, max(20, r.H-12))
	cy := r.Y + r.H*0.5
	var x float32
	if onLeft {
		x = r.X + 2
	} else {
		x = r.X + r.W - tabW - 2
	}
	box := Rect{X: x, Y: cy - tabH*0.5, W: tabW, H: tabH}
	radius := tabW * 0.5
	collar := Rect{X: box.X - 1, Y: box.Y - 1, W: box.W + 2, H: box.H + 2}

	// Center vertical grip bar inside the slim edge tab.
	barW := float32(1.5)
	barH := min(tabH*0.44, 18)
	bar := Rect{X: box.X + (box.W-barW)*0.5, Y: cy - barH*0.5, W: barW, H: barH}
	if !isFiniteRect(box) || !isFiniteRect(collar) || !isFiniteRect(bar) {
		return EdgePeekLayout{}
	}

	edgeMix := float32(0)
	if hover > 0.01 || press > 0.01 {
		edgeMix = max(hover, press)
	}
	out := EdgePeekLayout{
		Visible:      true,
		Collar:       collar,
		CollarRadius: radius + 1,
		Box:          box,
		Radius:       radius,
		Bar:          bar,
		BarRadius:    barW * 0.5,
		Alpha:        clamp01(vis),
		EdgeMix:      edgeMix,
	}
	if focused {
		out.Focus = computeFocusRing(box, radius, focusWidth, focusOffset, highContrast && focusHasHalo, vis)
	}
	return out
}

func computeFocusRing(box Rect, radius, width, offset float32, withHalo bool, vis float32) FocusRingLayout {
	expand := offset + width
	ring := Rect{X: box.X - expand, Y: box.Y - expand, W: box.W + 2*expand, H: box.H + 2*expand}
	ringRadius := max(float32(0), radius+expand)
	if !validBounds(ring) || !isFinite32(ringRadius) {
		return FocusRingLayout{}
	}
	out := FocusRingLayout{
		Visible:    true,
		Ring:       ring,
		RingRadius: ringRadius,
		RingWidth:  width,
		Alpha:      clamp01(vis),
	}
	if withHalo {
		halo := Rect{X: ring.X - 1, Y: ring.Y - 1, W: ring.W + 2, H: ring.H + 2}
		haloRadius := ringRadius + 1
		haloWidth := width + 2
		if validBounds(halo) && isFinite32(haloRadius) && isFinite32(haloWidth) {
			out.HasHalo = true
			out.Halo = halo
			out.HaloRadius = haloRadius
			out.HaloWidth = haloWidth
		}
	}
	return out
}

// computeFrameFocusRing renders an inset keyboard focus outline around the
// viewport when SurfaceDrag+EdgeHide hides the handle at 0 or 1.
func computeFrameFocusRing(r Rect, radius, width float32, withHalo bool) FocusRingLayout {
	inset := width * 0.5
	if withHalo {
		inset += 1
	}
	frame := Rect{X: r.X + inset, Y: r.Y + inset, W: r.W - 2*inset, H: r.H - 2*inset}
	if !validBounds(frame) {
		return FocusRingLayout{}
	}
	innerRadius := max(float32(0), radius-inset)
	out := FocusRingLayout{
		Visible:    true,
		Ring:       frame,
		RingRadius: innerRadius,
		RingWidth:  width,
		Alpha:      1,
	}
	if withHalo && isFinite32(width+2) {
		out.HasHalo = true
		out.Halo = frame
		out.HaloRadius = innerRadius
		out.HaloWidth = width + 2
	}
	return out
}

func sanitizeFocusWidth(w float32) float32 {
	if !isFinite32(w) || w <= 0 {
		return defaultFocusWidthDIP
	}
	return w
}

func sanitizeFocusOffset(off float32) float32 {
	if !isFinite32(off) {
		return 0
	}
	return off
}

func validBounds(r Rect) bool {
	if !isFiniteRect(r) || r.W <= 0 || r.H <= 0 {
		return false
	}
	return isFinite32(r.X+r.W) && isFinite32(r.Y+r.H)
}

func isFiniteRect(r Rect) bool {
	return kernelbase.IsFiniteRect(r)
}

func clampPaintX(x, lo, hi float32) float32 {
	if hi < lo {
		return float32((float64(lo) + float64(hi)) * 0.5)
	}
	if !isFinite32(x) {
		return lo
	}
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}
