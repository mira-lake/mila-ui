package tablecore

import "math"

// Layout metrics for compact 1-based page navigation.
const (
	PageNavSlotSize   float32 = 34
	PageNavSlotGap    float32 = 2
	PageNavMaxWindow  int     = 5
	PageNavClipPadX   float32 = 14
	PageNavClipPadY   float32 = 4
	PageNavMaxTransit int     = 8

	pageNavPitch         float32 = PageNavSlotSize + PageNavSlotGap
	pageNavFadeSpan      float32 = 22
	pageNavSettleEpsilon float32 = 0.05
	pageNavTransitAlpha  float32 = 0.01
)

// NoticeKind classifies the availability notice shown alongside a collection.
type NoticeKind uint8

const (
	// NoticeNone indicates no availability notice should be rendered.
	NoticeNone NoticeKind = iota
	// NoticeError reports a load error with no retained rows.
	NoticeError
	// NoticeErrorRetained reports a refresh error while previous rows remain visible.
	NoticeErrorRetained
	// NoticeLoading reports initial loading with no retained rows.
	NoticeLoading
	// NoticeLoadingRetained reports a refresh while previous rows remain visible.
	NoticeLoadingRetained
	// NoticeUnknown reports that results have not been loaded and total is unknown.
	NoticeUnknown
	// NoticeEmpty reports zero matching results.
	NoticeEmpty
)

// ResolveCollectionNotice determines which availability notice takes precedence
// without hiding or clearing caller-owned rows.
func ResolveCollectionNotice(count int, unknown, loading bool, errText string) NoticeKind {
	switch {
	case errText != "":
		if count > 0 {
			return NoticeErrorRetained
		}
		return NoticeError
	case loading:
		if count > 0 {
			return NoticeLoadingRetained
		}
		return NoticeLoading
	case unknown:
		return NoticeUnknown
	case count == 0:
		return NoticeEmpty
	default:
		return NoticeNone
	}
}

// PaginationInput describes the inputs for explicit previous/next or load-more
// pagination controls.
type PaginationInput struct {
	Page              int
	Total             int
	HasMore           bool
	More              bool
	Busy              bool
	Disabled          bool
	InheritedDisabled bool
	HasPreviousCB     bool
	HasNextCB         bool
}

// PaginationPlan captures resolved status, button availability, and live action
// dispatch gates for Pagination.
type PaginationPlan struct {
	TotalUnknown     bool
	ShowPrevious     bool
	PreviousDisabled bool
	CanPrevious      bool
	NextIsLoadMore   bool
	NextDisabled     bool
	CanNext          bool
}

// ResolvePagination computes button enablement and dispatch availability for
// explicit previous/next or load-more pagination.
func ResolvePagination(in PaginationInput) PaginationPlan {
	effectiveDisabled := in.Disabled || in.InheritedDisabled
	return PaginationPlan{
		TotalUnknown:     in.Total < 0,
		ShowPrevious:     !in.More,
		PreviousDisabled: in.Disabled || (!in.Busy && (in.Page <= 1 || !in.HasPreviousCB)),
		CanPrevious:      !effectiveDisabled && !in.Busy && !in.More && in.Page > 1 && in.HasPreviousCB,
		NextIsLoadMore:   in.More,
		NextDisabled:     in.Disabled || (!in.Busy && (!in.HasMore || !in.HasNextCB)),
		CanNext:          !effectiveDisabled && !in.Busy && in.HasMore && in.HasNextCB,
	}
}

// PageNavInput describes the caller-owned state for bounded 1-based page
// navigation.
type PageNavInput struct {
	Page        int
	PageCount   int
	Disabled    bool
	Busy        bool
	HasOnChange bool
}

// PageNavPlan holds the clamped page, five-page centered sliding window,
// boundary availability, and viewport geometry for PageNav.
type PageNavPlan struct {
	Empty        bool
	Page         int
	PageCount    int
	Visible      int
	MaxStart     int
	WindowStart  int
	WindowEnd    int
	Interactive  bool
	PrevDisabled bool
	PrevDim      bool
	NextDisabled bool
	NextDim      bool
	MarkTargetX  float32
	ViewportW    float32
	MaxSlotX     float32
	ClipW        float32
	ClipH        float32
}

// ResolvePageNav computes the clamped page, symmetric centered five-page
// window, boundary state, and logical viewport geometry for bounded 1-based
// page navigation. PageCount <= 0 produces an Empty plan without inventing a page.
func ResolvePageNav(in PageNavInput) PageNavPlan {
	if in.PageCount <= 0 {
		return PageNavPlan{Empty: true}
	}
	pageCount := in.PageCount
	page := min(max(in.Page, 1), pageCount)
	visible := min(PageNavMaxWindow, pageCount)
	maxStart := max(1, pageCount-visible+1)
	// Center the current page at slot 2 whenever room exists on both sides;
	// clamp symmetrically against 1 and maxStart near boundaries.
	windowStart := min(max(page-2, 1), maxStart)
	windowEnd := windowStart + (visible - 1)

	interactive := !in.Disabled && !in.Busy && in.HasOnChange
	prevBoundary := page <= 1
	nextBoundary := page >= pageCount
	viewportW := float32(visible)*PageNavSlotSize + float32(visible-1)*PageNavSlotGap

	return PageNavPlan{
		Page:         page,
		PageCount:    pageCount,
		Visible:      visible,
		MaxStart:     maxStart,
		WindowStart:  windowStart,
		WindowEnd:    windowEnd,
		Interactive:  interactive,
		PrevDisabled: !interactive || prevBoundary,
		PrevDim:      in.Disabled || prevBoundary || !in.HasOnChange,
		NextDisabled: !interactive || nextBoundary,
		NextDim:      in.Disabled || nextBoundary || !in.HasOnChange,
		MarkTargetX:  float32(page-windowStart) * pageNavPitch,
		ViewportW:    viewportW,
		MaxSlotX:     float32(visible-1) * pageNavPitch,
		ClipW:        viewportW + PageNavClipPadX*2,
		ClipH:        PageNavSlotSize + PageNavClipPadY*2,
	}
}

// PageNavActionKind identifies a user navigation intent on PageNav.
type PageNavActionKind uint8

const (
	// PageNavPrevious requests moving one page backward.
	PageNavPrevious PageNavActionKind = iota
	// PageNavNext requests moving one page forward.
	PageNavNext
	// PageNavJump requests navigating directly to a specific 1-based page.
	PageNavJump
)

// ResolvePageNavAction re-validates a deferred navigation intent against live
// plan bounds and interactivity. It returns ok=false when the control is empty,
// disabled, busy, has no callback, at a boundary, out of 1..PageCount, or
// targets the already active page.
func ResolvePageNavAction(plan PageNavPlan, kind PageNavActionKind, target int) (next int, ok bool) {
	if plan.Empty || plan.PageCount <= 0 || !plan.Interactive {
		return 0, false
	}
	page := min(max(plan.Page, 1), plan.PageCount)
	switch kind {
	case PageNavPrevious:
		if page <= 1 {
			return 0, false
		}
		return page - 1, true
	case PageNavNext:
		if page >= plan.PageCount {
			return 0, false
		}
		return page + 1, true
	case PageNavJump:
		if target < 1 || target > plan.PageCount || target == page {
			return 0, false
		}
		return target, true
	default:
		return 0, false
	}
}

// PageNavBeltOp selects how the sliding-window belt spring responds to a
// change in windowStart.
type PageNavBeltOp uint8

const (
	// PageNavBeltHold leaves the belt spring targeting 0 without jumping.
	PageNavBeltHold PageNavBeltOp = iota
	// PageNavBeltRebase shifts the sampled spring position by Offset so velocity
	// is preserved across 1- or 2-page shifts and mid-flight reversals.
	PageNavBeltRebase
	// PageNavBeltFarJump jumps directly to Offset near the destination so far
	// jumps enter cleanly without sweeping unrelated pages.
	PageNavBeltFarJump
)

// PageNavBeltStep describes the spring transition for a window-start change.
type PageNavBeltStep struct {
	Op     PageNavBeltOp
	Offset float32
}

// PlanPageNavBeltStep computes how the relative belt spring should react when
// windowStart moves from prevStart within 1..maxStart.
func PlanPageNavBeltStep(prevStart, windowStart, maxStart int) PageNavBeltStep {
	if maxStart < 1 {
		maxStart = 1
	}
	windowStart = min(max(windowStart, 1), maxStart)
	if windowStart == prevStart {
		return PageNavBeltStep{Op: PageNavBeltHold}
	}

	var far bool
	var forward bool
	var smallDelta int
	if prevStart < windowStart {
		forward = true
		// windowStart >= 1, so windowStart-3 >= -2 never underflows int.
		if prevStart <= windowStart-3 {
			far = true
		} else {
			smallDelta = windowStart - prevStart
		}
	} else {
		// prevStart > windowStart >= 1, so prevStart-windowStart never overflows int.
		diff := prevStart - windowStart
		if diff > 2 {
			far = true
		} else {
			smallDelta = -diff
		}
	}

	if far {
		// Far jumps enter near the destination instead of sweeping unrelated pages.
		entry := float32(-1.5) * pageNavPitch
		if !forward {
			entry = float32(1.5) * pageNavPitch
		}
		// Clamp in local units before adding any global page numbers.
		lo := -float32(min(windowStart-1, 2)) * pageNavPitch
		hi := float32(min(maxStart-windowStart, 2)) * pageNavPitch
		entry = min(max(entry, lo), hi)
		return PageNavBeltStep{Op: PageNavBeltFarJump, Offset: entry}
	}

	return PageNavBeltStep{
		Op:     PageNavBeltRebase,
		Offset: -float32(smallDelta) * pageNavPitch,
	}
}

// RebasePageNavBelt shifts a sampled belt spring coordinate by step.Offset,
// guarding against non-finite spring positions.
func RebasePageNavBelt(currentX float32, step PageNavBeltStep) float32 {
	if !isFinite32(step.Offset) {
		return 0
	}
	if !isFinite32(currentX) {
		return step.Offset
	}
	out := currentX + step.Offset
	if !isFinite32(out) {
		return step.Offset
	}
	return out
}

// PageNavFontTier selects the typography scale tier for a page numeral.
type PageNavFontTier uint8

const (
	// PageNavFontBody uses Body typography for 1- to 3-digit page numbers.
	PageNavFontBody PageNavFontTier = iota
	// PageNavFontCaption uses Caption typography for 4-digit page numbers.
	PageNavFontCaption
	// PageNavFontMicro uses Micro typography for 5+-digit page numbers.
	PageNavFontMicro
)

// PageNavTransitSlot describes one non-interactive outgoing or passing page
// numeral drawn while the belt spring is moving.
type PageNavTransitSlot struct {
	Page     int
	StartX   float32
	TopY     float32
	Alpha    float32
	FontTier PageNavFontTier
}

// PageNavWindowSlot describes one interactive page button in the active window.
type PageNavWindowSlot struct {
	Page         int
	Active       bool
	StartX       float32
	TopY         float32
	Alpha        float32
	HasOpacity   bool
	IgnoreInput  bool
	AccessHidden bool
	FontTier     PageNavFontTier
}

// LayoutPageNavSlots computes the transit numerals and active window buttons
// into caller-supplied fixed arrays with zero heap allocations.
func LayoutPageNavSlots(
	plan PageNavPlan,
	beltX float32,
	groupDisabled bool,
	transitDst *[PageNavMaxTransit]PageNavTransitSlot,
	windowDst *[PageNavMaxWindow]PageNavWindowSlot,
) (transitCount, windowCount int) {
	if plan.Empty || plan.Visible <= 0 || plan.PageCount <= 0 {
		return 0, 0
	}
	visible := min(plan.Visible, PageNavMaxWindow)
	if !isFinite32(beltX) {
		beltX = 0
	}
	beltSettled := abs32(beltX) <= pageNavSettleEpsilon
	if beltSettled {
		beltX = 0
	}

	if !beltSettled && transitDst != nil {
		minOff := 1 - plan.WindowStart
		maxOff := plan.PageCount - plan.WindowStart
		loF := math.Floor(float64(beltX-pageNavFadeSpan) / float64(pageNavPitch))
		hiF := math.Ceil(float64(beltX+plan.MaxSlotX+pageNavFadeSpan) / float64(pageNavPitch))
		if !(hiF < float64(minOff) || loF > float64(maxOff)) {
			visMin := clampFloatToIntRange(loF, minOff, maxOff)
			visMax := clampFloatToIntRange(hiF, minOff, maxOff)
			for offset := visMin; offset <= visMax; offset++ {
				p := plan.WindowStart + offset
				if p >= plan.WindowStart && p <= plan.WindowEnd {
					continue
				}
				slotX := float32(offset)*pageNavPitch - beltX
				alpha := pageNavEdgeAlpha(slotX, plan.MaxSlotX)
				if alpha <= pageNavTransitAlpha {
					continue
				}
				if groupDisabled {
					alpha *= 0.45
				}
				if transitCount >= PageNavMaxTransit {
					break
				}
				transitDst[transitCount] = PageNavTransitSlot{
					Page:     p,
					StartX:   slotX + PageNavClipPadX,
					TopY:     PageNavClipPadY,
					Alpha:    alpha,
					FontTier: pageNavFontTier(p),
				}
				transitCount++
			}
		}
	}

	if windowDst != nil {
		for offset := range visible {
			targetPage := plan.WindowStart + offset
			active := targetPage == plan.Page
			slotX := float32(offset)*pageNavPitch - beltX
			rawAlpha := float32(1)
			if !beltSettled {
				rawAlpha = pageNavEdgeAlpha(slotX, plan.MaxSlotX)
				slotX = min(max(slotX, -pageNavPitch*2), plan.ViewportW+pageNavPitch*2)
			}
			// Opacity alone leaves native input active. Keep the host's current
			// page readable to assistive technology even while its numeral enters.
			ignoreInput := rawAlpha <= 0
			accessHidden := ignoreInput && !active
			alpha := rawAlpha
			if groupDisabled && !active {
				alpha *= 0.55
			}
			windowDst[windowCount] = PageNavWindowSlot{
				Page:         targetPage,
				Active:       active,
				StartX:       slotX + PageNavClipPadX,
				TopY:         PageNavClipPadY,
				Alpha:        alpha,
				HasOpacity:   alpha < 0.999,
				IgnoreInput:  ignoreInput,
				AccessHidden: accessHidden,
				FontTier:     pageNavFontTier(targetPage),
			}
			windowCount++
		}
	}
	return transitCount, windowCount
}

func pageNavFontTier(page int) PageNavFontTier {
	switch {
	case page >= 10000:
		return PageNavFontMicro
	case page >= 1000:
		return PageNavFontCaption
	default:
		return PageNavFontBody
	}
}

func pageNavEdgeAlpha(slotX, maxSlotX float32) float32 {
	if !isFinite32(slotX) || !isFinite32(maxSlotX) {
		return 0
	}
	if maxSlotX < 0 {
		maxSlotX = 0
	}
	if slotX < 0 {
		return clamp01Finite32(1 + slotX/pageNavFadeSpan)
	}
	if slotX > maxSlotX {
		return clamp01Finite32(1 - (slotX-maxSlotX)/pageNavFadeSpan)
	}
	return 1
}

// clampFloatToIntRange safely clamps a finite float64 into [lo, hi] without
// overflowing signed int conversions at math.MaxInt / math.MinInt boundaries.
func clampFloatToIntRange(v float64, lo, hi int) int {
	if lo >= hi || math.IsNaN(v) || v <= float64(lo) {
		return lo
	}
	if v >= float64(hi) {
		return hi
	}
	n := int(v)
	if n < lo {
		return lo
	}
	if n > hi {
		return hi
	}
	return n
}

func isFinite32(v float32) bool {
	return v >= -math.MaxFloat32 && v <= math.MaxFloat32
}

func isFinite64(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func clamp01Finite32(v float32) float32 {
	if !isFinite32(v) || v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
}
