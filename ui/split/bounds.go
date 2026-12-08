package split

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/seamdivider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	defaultCollapseRatio float32 = 0.6
)

type workbenchBounds struct {
	custom         bool
	navMin         float32
	navStaticMax   float32
	navCap         float32
	toolMin        float32
	toolStaticMax  float32
	toolCap        float32
	convMin        float32
	dragCollapse   bool
	navCollapseAt  float32
	toolCollapseAt float32
}

type boundedAlloc struct {
	workbenchAlloc
	aShown, cShown         float32
	aDragMin, aDragMax     float32
	cDragMin, cDragMax     float32
	navMin, navStaticMax   float32
	toolMin, toolStaticMax float32
	navIndependentFitted   float32
	toolIndependentFitted  float32
}

func sanitizePositive(v float32) float32 {
	if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) || v <= 0 {
		return 0
	}
	return v
}

func clampFloat32(v, lo, hi float32) float32 {
	if hi < lo {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func resolveWorkbenchBounds(width, nativeMin float32, o WorkbenchLayoutOptions) workbenchBounds {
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

	return workbenchBounds{
		custom:         custom,
		navMin:         navMin,
		navStaticMax:   navStaticMax,
		navCap:         navCap,
		toolMin:        toolMin,
		toolStaticMax:  toolStaticMax,
		toolCap:        toolCap,
		convMin:        convMin,
		dragCollapse:   o.DragCollapse,
		navCollapseAt:  navCollapseAt,
		toolCollapseAt: toolCollapseAt,
	}
}

func savedOrDefault(ptr *float32, fallback float32) float32 {
	if ptr == nil {
		return fallback
	}
	v := *ptr
	if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) || !(v > 0) {
		return fallback
	}
	return v
}

func independentFittedWidth(ptr *float32, defaultWidth, minBound, capBound, width float32) float32 {
	lo := min(minBound, width)
	hi := min(max(lo, capBound), width)
	fallback := lo
	if defaultWidth > 0 {
		fallback = defaultWidth
	}
	return clampFloat32(savedOrDefault(ptr, fallback), lo, hi)
}

func computeBoundedAlloc(width, nativeMin float32, showA, showC bool, navW, toolW *float32, navDefault, toolDefault float32, b workbenchBounds) boundedAlloc {
	panes := 1
	if showA {
		panes++
	}
	if showC {
		panes++
	}
	divCount := float32(panes - 1)
	draggable := width >= float32(panes)*nativeMin+divCount
	navInd := independentFittedWidth(navW, navDefault, b.navMin, b.navCap, width)
	toolInd := independentFittedWidth(toolW, toolDefault, b.toolMin, b.toolCap, width)

	if !draggable {
		var aw, cw float32
		if showA {
			aw = width / float32(panes)
		}
		if showC {
			cw = width / float32(panes)
		}
		bw := max(0, width-aw-cw)
		return boundedAlloc{
			workbenchAlloc: workbenchAlloc{
				aw: aw, bw: bw, cw: cw,
				draggable: false, showA: showA, showC: showC,
			},
			aShown: aw, cShown: cw,
			navMin: b.navMin, navStaticMax: b.navStaticMax,
			toolMin: b.toolMin, toolStaticMax: b.toolStaticMax,
			navIndependentFitted:  navInd,
			toolIndependentFitted: toolInd,
		}
	}

	usable := max(0, width-divCount)
	// Clamp effective minimums/caps into usable budget first so extreme finite
	// bounds (e.g. 2^100) cannot lose float32 precision during subtraction.
	effNavMin := min(b.navMin, usable)
	effNavCap := clampFloat32(b.navCap, effNavMin, usable)
	effToolMin := min(b.toolMin, usable)
	effToolCap := clampFloat32(b.toolCap, effToolMin, usable)
	effConvMin := min(b.convMin, usable)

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
		aShown = clampFloat32(savedOrDefault(navW, navFallback), effNavMin, effNavCap)
	}
	if showC {
		cShown = clampFloat32(savedOrDefault(toolW, toolFallback), effToolMin, effToolCap)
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

	return boundedAlloc{
		workbenchAlloc: workbenchAlloc{
			aw: aw, aGap: aGap, bw: bw, cGap: cGap, cw: cw,
			draggable: true, showA: showA, showC: showC,
		},
		aShown: aShown, cShown: cShown,
		aDragMin: aDragMin, aDragMax: aDragMax,
		cDragMin: cDragMin, cDragMax: cDragMax,
		navMin: b.navMin, navStaticMax: b.navStaticMax,
		toolMin: b.toolMin, toolStaticMax: b.toolStaticMax,
		navIndependentFitted:  navInd,
		toolIndependentFitted: toolInd,
	}
}

type boundedDividersInput struct {
	showA, showC            bool
	hideNavVisual           bool
	hideToolVisual          bool
	cur                     workbenchAlloc
	bAlloc                  boundedAlloc
	bounds                  workbenchBounds
	navWidth, toolWidth     *float32
	navReset, toolReset     float32
	navDefault, toolDefault float32
	toolTopInset            float32
	onNavCollapse           func()
	onToolCollapse          func()
	onNavCommit             func(float32)
	onToolCommit            func(float32)
	navFocus, toolFocus     *ui.Handle
}

func shellSeamColor(tok theme.Tokens) ui.Color {
	return seamdivider.SeamColor(tok)
}

func renderBoundedDividers(c *ui.Context, in boundedDividersInput) (navArmed, toolArmed bool) {
	navArmed = seamdivider.Render(c, seamdivider.Options{
		Key:               "navigation-rail",
		Label:             i18n.Text(c, "splitNavigationDivider", nil),
		Visible:           in.showA && in.bAlloc.draggable,
		HideVisual:        in.hideNavVisual,
		SeamX:             in.cur.aw,
		TopInset:          0,
		Sign:              1,
		Width:             in.navWidth,
		Shown:             in.bAlloc.aShown,
		Reset:             in.navReset,
		DefaultWidth:      in.navDefault,
		DragMin:           in.bAlloc.aDragMin,
		DragMax:           in.bAlloc.aDragMax,
		MinBound:          in.bAlloc.navMin,
		StaticMax:         in.bAlloc.navStaticMax,
		DragCollapse:      in.bounds.dragCollapse,
		CollapseThreshold: in.bounds.navCollapseAt,
		OnCollapse:        in.onNavCollapse,
		OnCommit:          in.onNavCommit,
		FocusHandle:       in.navFocus,
	})
	toolArmed = seamdivider.Render(c, seamdivider.Options{
		Key:               "tool-rail",
		Label:             i18n.Text(c, "splitToolDivider", nil),
		Visible:           in.showC && in.bAlloc.draggable,
		HideVisual:        in.hideToolVisual,
		SeamX:             in.cur.aw + in.cur.aGap + in.cur.bw,
		TopInset:          in.toolTopInset,
		Sign:              -1,
		Width:             in.toolWidth,
		Shown:             in.bAlloc.cShown,
		Reset:             in.toolReset,
		DefaultWidth:      in.toolDefault,
		DragMin:           in.bAlloc.cDragMin,
		DragMax:           in.bAlloc.cDragMax,
		MinBound:          in.bAlloc.toolMin,
		StaticMax:         in.bAlloc.toolStaticMax,
		DragCollapse:      in.bounds.dragCollapse,
		CollapseThreshold: in.bounds.toolCollapseAt,
		OnCollapse:        in.onToolCollapse,
		OnCommit:          in.onToolCommit,
		FocusHandle:       in.toolFocus,
	})
	return navArmed, toolArmed
}
