package splitcore

import "math"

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
	aw := sanitizeNonNegative(a.AW)
	aGap := sanitizeNonNegative(a.AGap)
	bw := sanitizeNonNegative(a.BW)
	return aw, clampFloat64To32(float64(aw) + float64(aGap) + float64(bw))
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

// WorkbenchInput supplies container metrics, pane visibility, saved widths,
// and optional constraints to plan a three-pane workbench layout.
type WorkbenchInput struct {
	Width, ViewportWidth float32
	MinPane, Gutter      float32
	Pane                 WorkbenchPane
	NavigationClosed     bool
	ToolClosed           bool
	NavSaved             float32
	HasNavSaved          bool
	ToolSaved            float32
	HasToolSaved         bool
	Bounds               WorkbenchBoundsInput
}

// WorkbenchPlan holds the normalized target allocation, rail geometry, and
// independent fitted widths for a single WorkbenchLayout pass.
type WorkbenchPlan struct {
	Width      float32
	All        bool
	ShowA      bool
	ShowC      bool
	Bounds     WorkbenchBounds
	Bounded    BoundedAlloc
	Target     WorkbenchAlloc
	ToolRoom   float32
	Left       float32
	NavFitted  float32
	ToolFitted float32
}

func resolveWorkbenchBounds(width, nativeMin float32, o WorkbenchBoundsInput) WorkbenchBounds {
	width = sanitizePositive(width)
	nativeMin = sanitizePositive(nativeMin)

	navMinIn := sanitizePositive(o.NavigationMin)
	navMaxIn := sanitizePositive(o.NavigationMax)
	navRatio := sanitizePositive(o.NavigationMaxRatio)
	toolMinIn := sanitizePositive(o.ToolMin)
	toolMaxIn := sanitizePositive(o.ToolMax)
	toolRatio := sanitizePositive(o.ToolMaxRatio)
	convMinIn := sanitizePositive(o.ConversationMin)
	navCollapseIn := sanitizePositive(o.NavigationCollapseThreshold)
	toolCollapseIn := sanitizePositive(o.ToolCollapseThreshold)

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
	width = sanitizePositive(width)
	nativeMin = sanitizePositive(nativeMin)
	navDefault = sanitizePositive(navDefault)
	toolDefault = sanitizePositive(toolDefault)

	navMin := max(nativeMin, sanitizePositive(b.NavMin))
	navCap := max(navMin, sanitizePositive(b.NavCap))
	toolMin := max(nativeMin, sanitizePositive(b.ToolMin))
	toolCap := max(toolMin, sanitizePositive(b.ToolCap))
	convMin := max(nativeMin, sanitizePositive(b.ConvMin))
	navStaticMax := sanitizePositive(b.NavStaticMax)
	toolStaticMax := sanitizePositive(b.ToolStaticMax)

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

func computeWorkbenchAlloc(width, minPane, gutter float32, showA, showC bool, navSaved float32, hasNav bool, toolSaved float32, hasTool bool) (alloc WorkbenchAlloc, toolRoom, left float32) {
	width = sanitizePositive(width)
	minPane = sanitizePositive(minPane)
	gutter = sanitizePositive(gutter)
	maxGutter := 2*float64(minPane) + 1
	if float64(gutter) > maxGutter {
		if maxGutter > math.MaxFloat32 {
			gutter = math.MaxFloat32
		} else {
			gutter = float32(maxGutter)
		}
	}

	inset := (gutter - 1) / 2
	panes := 1
	if showA {
		panes++
	}
	if showC {
		panes++
	}
	// Below the minimum native drag range, share the room among the same
	// pane subtrees without gutters. Saved widths take over when room returns.
	draggable := float64(width) >= float64(panes)*float64(minPane)+float64(panes-1)
	aw, aGap, bw, cGap, cw := float32(0), float32(0), width, float32(0), float32(0)
	if draggable {
		if showC {
			toolRoom = minPane + 1
		}
		if showA {
			shown := fittedWidth(navSaved, hasNav, minPane, width-toolRoom)
			left = shown + 1
			aw = max(0, shown-inset)
			aGap = gutter
			bw -= left + inset
		}
		if showC {
			shown := fittedWidth(toolSaved, hasTool, minPane, width-left)
			cw = max(0, shown-inset)
			cGap = gutter
			bw -= shown + 1 + inset
		}
	} else {
		if showA {
			aw = width / float32(panes)
		}
		if showC {
			cw = width / float32(panes)
		}
		bw = width - aw - cw
	}
	bw = max(0, bw)
	return WorkbenchAlloc{
		AW:        aw,
		AGap:      aGap,
		BW:        bw,
		CGap:      cGap,
		CW:        cw,
		Draggable: draggable,
		ShowA:     showA,
		ShowC:     showC,
	}, toolRoom, left
}

// PlanWorkbench normalizes container bounds, resolves custom or native
// three-pane allocations, and computes fitted side widths for reveal snap
// detection.
func PlanWorkbench(in WorkbenchInput) WorkbenchPlan {
	width := boundedWidth(in.Width, in.ViewportWidth)
	minPane := sanitizePositive(in.MinPane)
	gutter := sanitizePositive(in.Gutter)
	all := in.Pane == WorkbenchAll
	showA, showC := !in.NavigationClosed && all, !in.ToolClosed && all

	bounds := resolveWorkbenchBounds(width, minPane, in.Bounds)
	var target WorkbenchAlloc
	var toolRoom, left float32
	var bAlloc BoundedAlloc
	var navFitted, toolFitted float32
	if bounds.Custom {
		bAlloc = computeBoundedAlloc(width, minPane, showA, showC, in.NavSaved, in.HasNavSaved, in.ToolSaved, in.HasToolSaved, 0, 0, bounds)
		target = bAlloc.Alloc
		navFitted, toolFitted = bAlloc.NavIndependentFitted, bAlloc.ToolIndependentFitted
	} else {
		target, toolRoom, left = computeWorkbenchAlloc(width, minPane, gutter, showA, showC, in.NavSaved, in.HasNavSaved, in.ToolSaved, in.HasToolSaved)
		navFitted = fittedWidth(in.NavSaved, in.HasNavSaved, minPane, width)
		toolFitted = fittedWidth(in.ToolSaved, in.HasToolSaved, minPane, width)
	}

	return WorkbenchPlan{
		Width:      width,
		All:        all,
		ShowA:      showA,
		ShowC:      showC,
		Bounds:     bounds,
		Bounded:    bAlloc,
		Target:     target,
		ToolRoom:   toolRoom,
		Left:       left,
		NavFitted:  navFitted,
		ToolFitted: toolFitted,
	}
}
