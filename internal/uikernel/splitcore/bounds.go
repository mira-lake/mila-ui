package splitcore

import (
	"math"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const defaultCollapseRatio float32 = 0.6

// WorkbenchPane identifies a local ABC presentation, not an application route.
type WorkbenchPane uint8

const (
	// WorkbenchAll displays the multi-pane ABC workbench layout.
	WorkbenchAll WorkbenchPane = iota
	// WorkbenchNavigation displays only the A navigation pane.
	WorkbenchNavigation
	// WorkbenchConversation displays only the B main workspace pane.
	WorkbenchConversation
	// WorkbenchTool displays only the C tool/inspector pane.
	WorkbenchTool
)

// WorkbenchBoundsInput specifies optional min/max/ratio constraints and
// drag-collapse thresholds for workbench side panes.
type WorkbenchBoundsInput struct {
	NavigationMin, NavigationMax float32
	NavigationMaxRatio           float32
	ToolMin, ToolMax             float32
	ToolMaxRatio                 float32
	ConversationMin              float32
	DragCollapse                 bool
	NavigationCollapseThreshold  float32
	ToolCollapseThreshold        float32
}

// WorkbenchBounds stores sanitized effective pane bounds, caps, and collapse
// thresholds resolved for a specific container width.
type WorkbenchBounds struct {
	Custom         bool
	NavMin         float32
	NavStaticMax   float32
	NavCap         float32
	ToolMin        float32
	ToolStaticMax  float32
	ToolCap        float32
	ConvMin        float32
	DragCollapse   bool
	NavCollapseAt  float32
	ToolCollapseAt float32
}

// WorkbenchAlloc holds the resolved pixel widths and gap sizes for the A/B/C
// workbench slots.
type WorkbenchAlloc struct {
	AW, AGap, BW, CGap, CW float32
	Draggable              bool
	ShowA, ShowC           bool
}

// SeamPositions returns the 1-DIP seam X positions for the navigation (A|B)
// and tool (B|C) dividers in workspace-local coordinates.
func (a WorkbenchAlloc) SeamPositions() (navSeamX, toolSeamX float32) {
	aw := kernelbase.NonNegFinite32(a.AW)
	aGap := kernelbase.NonNegFinite32(a.AGap)
	bw := kernelbase.NonNegFinite32(a.BW)
	return aw, kernelbase.Saturate32(float64(aw) + float64(aGap) + float64(bw))
}

// BoundedAlloc combines resolved pane allocations with live drag bounds and
// independent fitted widths for bounded workbench and shell layouts.
type BoundedAlloc struct {
	Alloc                  WorkbenchAlloc
	AShown, CShown         float32
	ADragMin, ADragMax     float32
	CDragMin, CDragMax     float32
	NavMin, NavStaticMax   float32
	ToolMin, ToolStaticMax float32
	NavIndependentFitted   float32
	ToolIndependentFitted  float32
}

func resolveWorkbenchBounds(width, nativeMin float32, o WorkbenchBoundsInput) WorkbenchBounds {
	width = kernelbase.ClampNonNeg32(width)
	nativeMin = kernelbase.ClampNonNeg32(nativeMin)

	navMinIn := kernelbase.ClampNonNeg32(o.NavigationMin)
	navMaxIn := kernelbase.ClampNonNeg32(o.NavigationMax)
	navRatio := kernelbase.ClampNonNeg32(o.NavigationMaxRatio)
	toolMinIn := kernelbase.ClampNonNeg32(o.ToolMin)
	toolMaxIn := kernelbase.ClampNonNeg32(o.ToolMax)
	toolRatio := kernelbase.ClampNonNeg32(o.ToolMaxRatio)
	convMinIn := kernelbase.ClampNonNeg32(o.ConversationMin)
	navCollapseIn := kernelbase.ClampNonNeg32(o.NavigationCollapseThreshold)
	toolCollapseIn := kernelbase.ClampNonNeg32(o.ToolCollapseThreshold)

	custom := navMinIn > 0 || navMaxIn > 0 || (navRatio > 0 && navRatio < 1) ||
		toolMinIn > 0 || toolMaxIn > 0 || (toolRatio > 0 && toolRatio < 1) ||
		convMinIn > 0 || o.DragCollapse

	navMin := max(nativeMin, navMinIn)
	toolMin := max(nativeMin, toolMinIn)
	convMin := max(nativeMin, convMinIn)

	navStaticMax := navMaxIn
	if navStaticMax > 0 {
		navStaticMax = max(navMin, navStaticMax)
	}
	navCap := width
	if navStaticMax > 0 {
		navCap = min(navCap, navStaticMax)
	}
	if navRatio > 0 && navRatio < 1 {
		navCap = min(navCap, float32(math.Floor(float64(width*navRatio))))
	}
	navCap = max(navMin, navCap)

	toolStaticMax := toolMaxIn
	if toolStaticMax > 0 {
		toolStaticMax = max(toolMin, toolStaticMax)
	}
	toolCap := width
	if toolStaticMax > 0 {
		toolCap = min(toolCap, toolStaticMax)
	}
	if toolRatio > 0 && toolRatio < 1 {
		toolCap = min(toolCap, float32(math.Floor(float64(width*toolRatio))))
	}
	toolCap = max(toolMin, toolCap)

	navCollapseAt := navCollapseIn
	if navCollapseAt <= 0 {
		navCollapseAt = float32(math.Round(float64(navMin * defaultCollapseRatio)))
	}
	navCollapseAt = min(navCollapseAt, navMin)

	toolCollapseAt := toolCollapseIn
	if toolCollapseAt <= 0 {
		toolCollapseAt = float32(math.Round(float64(toolMin * defaultCollapseRatio)))
	}
	toolCollapseAt = min(toolCollapseAt, toolMin)

	return WorkbenchBounds{
		Custom:         custom,
		NavMin:         navMin,
		NavStaticMax:   navStaticMax,
		NavCap:         navCap,
		ToolMin:        toolMin,
		ToolStaticMax:  toolStaticMax,
		ToolCap:        toolCap,
		ConvMin:        convMin,
		DragCollapse:   o.DragCollapse,
		NavCollapseAt:  navCollapseAt,
		ToolCollapseAt: toolCollapseAt,
	}
}

func independentFittedWidth(saved float32, hasSaved bool, defaultWidth, minBound, capBound, width float32) float32 {
	lo := min(minBound, width)
	hi := min(max(lo, capBound), width)
	fallback := lo
	if defaultWidth > 0 {
		fallback = defaultWidth
	}
	return clampFloat32(savedOrDefault(saved, hasSaved, fallback), lo, hi)
}

func computeBoundedAlloc(width, nativeMin float32, showA, showC bool, navSaved float32, hasNav bool, toolSaved float32, hasTool bool, navDefault, toolDefault float32, b WorkbenchBounds) BoundedAlloc {
	width = kernelbase.ClampNonNeg32(width)
	nativeMin = kernelbase.ClampNonNeg32(nativeMin)
	navDefault = kernelbase.ClampNonNeg32(navDefault)
	toolDefault = kernelbase.ClampNonNeg32(toolDefault)

	navMin := max(nativeMin, kernelbase.ClampNonNeg32(b.NavMin))
	navCap := max(navMin, kernelbase.ClampNonNeg32(b.NavCap))
	toolMin := max(nativeMin, kernelbase.ClampNonNeg32(b.ToolMin))
	toolCap := max(toolMin, kernelbase.ClampNonNeg32(b.ToolCap))
	convMin := max(nativeMin, kernelbase.ClampNonNeg32(b.ConvMin))
	navStaticMax := kernelbase.ClampNonNeg32(b.NavStaticMax)
	toolStaticMax := kernelbase.ClampNonNeg32(b.ToolStaticMax)

	panes := 1
	if showA {
		panes++
	}
	if showC {
		panes++
	}
	divCount := float32(panes - 1)
	draggable := float64(width) >= float64(panes)*float64(nativeMin)+float64(divCount)
	navInd := independentFittedWidth(navSaved, hasNav, navDefault, navMin, navCap, width)
	toolInd := independentFittedWidth(toolSaved, hasTool, toolDefault, toolMin, toolCap, width)

	if !draggable {
		var aw, cw float32
		if showA {
			aw = width / float32(panes)
		}
		if showC {
			cw = width / float32(panes)
		}
		bw := max(0, width-aw-cw)
		return BoundedAlloc{
			Alloc: WorkbenchAlloc{
				AW: aw, BW: bw, CW: cw,
				Draggable: false, ShowA: showA, ShowC: showC,
			},
			AShown: aw, CShown: cw,
			NavMin: navMin, NavStaticMax: navStaticMax,
			ToolMin: toolMin, ToolStaticMax: toolStaticMax,
			NavIndependentFitted:  navInd,
			ToolIndependentFitted: toolInd,
		}
	}

	usable := max(0, width-divCount)
	// Clamp effective minimums/caps into usable budget first so extreme finite
	// bounds (e.g. 2^100) cannot lose float32 precision during subtraction.
	effNavMin := min(navMin, usable)
	effNavCap := clampFloat32(navCap, effNavMin, usable)
	effToolMin := min(toolMin, usable)
	effToolCap := clampFloat32(toolCap, effToolMin, usable)
	effConvMin := min(convMin, usable)

	navFallback := effNavMin
	if navDefault > 0 {
		navFallback = navDefault
	}
	toolFallback := effToolMin
	if toolDefault > 0 {
		toolFallback = toolDefault
	}

	var aShown, cShown float32
	if showA {
		aShown = clampFloat32(savedOrDefault(navSaved, hasNav, navFallback), effNavMin, effNavCap)
	}
	if showC {
		cShown = clampFloat32(savedOrDefault(toolSaved, hasTool, toolFallback), effToolMin, effToolCap)
	}

	// Protect B1's minimum width when the container shrinks without mutating
	// caller-owned saved preferences. Compress C1 first, then A2.
	if bAvail := usable - aShown - cShown; bAvail < effConvMin {
		need := effConvMin - bAvail
		if showC && cShown > effToolMin {
			give := min(need, cShown-effToolMin)
			cShown -= give
			need -= give
		}
		if need > 0 && showA && aShown > effNavMin {
			give := min(need, aShown-effNavMin)
			aShown -= give
			need -= give
		}
		if need > 0 && showC && cShown > nativeMin {
			give := min(need, cShown-nativeMin)
			cShown -= give
			need -= give
		}
		if need > 0 && showA && aShown > nativeMin {
			give := min(need, aShown-nativeMin)
			aShown -= give
			need -= give
		}
	}

	// Final safety guarantee: every visible pane stays >= nativeMin.
	if sum := aShown + cShown; sum > usable-nativeMin {
		excess := sum - max(0, usable-nativeMin)
		if showC && cShown > nativeMin {
			give := min(excess, cShown-nativeMin)
			cShown -= give
			excess -= give
		}
		if excess > 0 && showA && aShown > nativeMin {
			give := min(excess, aShown-nativeMin)
			aShown -= give
		}
	}

	var aDragMin, aDragMax, cDragMin, cDragMax float32
	if showA {
		aDragMin = min(aShown, effNavMin)
		aSpace := min(usable-nativeMin-cShown, usable-effConvMin-cShown)
		aDragMax = max(aDragMin, min(effNavCap, aSpace))
	}
	if showC {
		cDragMin = min(cShown, effToolMin)
		cSpace := min(usable-nativeMin-aShown, usable-effConvMin-aShown)
		cDragMax = max(cDragMin, min(effToolCap, cSpace))
	}

	var aw, aGap, cw, cGap float32
	if showA {
		aw = aShown
		aGap = 1
	}
	if showC {
		cw = cShown
		cGap = 1
	}
	bw := max(0, width-aw-aGap-cw-cGap)

	return BoundedAlloc{
		Alloc: WorkbenchAlloc{
			AW: aw, AGap: aGap, BW: bw, CGap: cGap, CW: cw,
			Draggable: true, ShowA: showA, ShowC: showC,
		},
		AShown: aShown, CShown: cShown,
		ADragMin: aDragMin, ADragMax: aDragMax,
		CDragMin: cDragMin, CDragMax: cDragMax,
		NavMin: navMin, NavStaticMax: navStaticMax,
		ToolMin: toolMin, ToolStaticMax: toolStaticMax,
		NavIndependentFitted:  navInd,
		ToolIndependentFitted: toolInd,
	}
}
