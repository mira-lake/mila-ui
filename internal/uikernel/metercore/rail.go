package metercore

import (
	"math"
	"strconv"
	"time"
)

// PoolItemKey uniquely identifies a pool element in a rail by explicit ID
// occurrence or anonymous position.
type PoolItemKey struct {
	Explicit bool
	ID       string
	Occ      int
}

// RailSource identifies a resolved pool source with an explicit presence bit
// because the zero PoolItemKey collides with the first anonymous pool.
type RailSource struct {
	Native  PoolItemKey
	Present bool
}

// RailPoolInput carries the minimal per-pool metadata required for rail
// identity resolution.
type RailPoolInput struct {
	ID       string
	Disabled bool
}

// ResolvedRailPool links an input pool index to its stable RailSource and
// collision-free public OpenID.
type ResolvedRailPool struct {
	Index    int
	Key      RailSource
	OpenID   string
	Disabled bool
}

// ResolveRailPools assigns collision-free public OpenIDs and stable RailSource
// identities for pools into dst, reusing reserved when non-nil to avoid heap
// allocations across frames.
func ResolveRailPools(dst []ResolvedRailPool, reserved map[string]int, pools []RailPoolInput) ([]ResolvedRailPool, map[string]int) {
	if reserved == nil {
		reserved = make(map[string]int, len(pools))
	} else {
		clear(reserved)
	}
	for i := range pools {
		if id := pools[i].ID; id != "" {
			reserved[id] = 0
		}
	}
	dst = dst[:0]
	if cap(dst) < len(pools) {
		dst = make([]ResolvedRailPool, 0, len(pools))
	}
	for i := range pools {
		id := pools[i].ID
		key := PoolItemKey{Explicit: id != "", ID: id}
		if id == "" {
			key.Occ = i
			id = reserveRailAlias(reserved, "pool-"+strconv.Itoa(i))
		} else {
			key.Occ = reserved[id]
			reserved[id]++
			if key.Occ > 0 {
				id = reserveRailAlias(reserved, id+"#"+strconv.Itoa(key.Occ))
			}
		}
		dst = append(dst, ResolvedRailPool{
			Index:    i,
			Key:      RailSource{Native: key, Present: true},
			OpenID:   id,
			Disabled: pools[i].Disabled,
		})
	}
	return dst, reserved
}

func reserveRailAlias(reserved map[string]int, base string) string {
	id := base
	for n := 1; ; n++ {
		if _, used := reserved[id]; !used {
			reserved[id] = 0
			return id
		}
		id = base + "#" + strconv.Itoa(n)
	}
}

// RailRefresh tracks a deferred hover-switch refresh deadline for a rail pool.
type RailRefresh struct {
	Key              RailSource
	At               time.Time
	WaitingForLayout bool
}

// RailSelection owns the pure-Go open, pin, hover-suppression, focus-restore,
// and deferred-refresh state machine for a quota pool rail. The caller owns the
// public openID and pinned fields as the single source of truth.
type RailSelection struct {
	OpenKey        RailSource
	BoundID        string
	Browsing       bool
	HoverCandidate RailSource
	PendingRefresh RailRefresh
	SuppressHover  RailSource
	RestoreFocus   RailSource
}

// Close resets open selection, transient hover state, suppression, and focus restoration.
func (s *RailSelection) Close(openID *string, pinned *bool) {
	s.Dismiss(openID, pinned)
	s.SuppressHover = RailSource{}
	s.RestoreFocus = RailSource{}
}

// Open schedules opening and pinning the pool addressed by id on the next frame.
func (s *RailSelection) Open(openID *string, pinned *bool, id string) {
	s.Close(openID, pinned)
	if openID != nil {
		*openID = id
	}
	if pinned != nil {
		*pinned = id != ""
	}
}

// Dismiss clears any open detail selection and pending hover/refresh timers.
func (s *RailSelection) Dismiss(openID *string, pinned *bool) {
	if openID != nil {
		*openID = ""
	}
	if pinned != nil {
		*pinned = false
	}
	s.BoundID = ""
	s.OpenKey = RailSource{}
	s.Browsing = false
	s.HoverCandidate = RailSource{}
	s.PendingRefresh = RailRefresh{}
}

// BindOpen attaches selection ownership to row and updates openID to its alias.
func (s *RailSelection) BindOpen(openID *string, row ResolvedRailPool) {
	s.OpenKey = row.Key
	s.BoundID = row.OpenID
	if openID != nil {
		*openID = row.OpenID
	}
}

// Owns reports whether key currently owns the open detail selection.
func (s *RailSelection) Owns(openID string, key RailSource) bool {
	return s.OpenKey == key && s.BoundID != "" && s.BoundID == openID
}

// ResolveOpen finds the resolved row matching either an external openID edit
// or the previously bound RailSource. Returns -1 when absent.
func (s *RailSelection) ResolveOpen(openID *string, pinned *bool, rows []ResolvedRailPool) int {
	curID := ""
	if openID != nil {
		curID = *openID
	}
	curPinned := false
	if pinned != nil {
		curPinned = *pinned
	}
	if curID != s.BoundID {
		s.Close(openID, pinned)
		if openID != nil {
			*openID = curID
		}
		if pinned != nil {
			*pinned = curID != "" && curPinned
		}
		for i := range rows {
			if rows[i].OpenID == curID {
				return i
			}
		}
	} else if curID != "" {
		for i := range rows {
			if rows[i].Key == s.OpenKey {
				return i
			}
		}
	}
	return -1
}

// ReconcileOpenResult summarizes the outcome of ReconcileOpen.
type ReconcileOpenResult struct {
	Retired     bool
	OpenChanged bool
	ResetTimers bool
}

// ReconcileOpen reconciles selection state against rows, closing unavailable
// sources and updating public aliases for retained sources.
func (s *RailSelection) ReconcileOpen(openID *string, pinned *bool, rows []ResolvedRailPool, openOnHover, disabled bool) ReconcileOpenResult {
	curID := ""
	if openID != nil {
		curID = *openID
	}
	externalReset := curID != s.BoundID
	rowIdx := s.ResolveOpen(openID, pinned, rows)
	prevID := ""
	if openID != nil {
		prevID = *openID
	}
	curPinned := pinned != nil && *pinned
	resetTimers := externalReset
	switch {
	case disabled:
		s.Close(openID, pinned)
		resetTimers = true
	case prevID == "":
		return ReconcileOpenResult{ResetTimers: resetTimers}
	case rowIdx < 0 || rows[rowIdx].Disabled || (!curPinned && !openOnHover):
		s.Close(openID, pinned)
		resetTimers = true
	default:
		s.BindOpen(openID, rows[rowIdx])
	}
	finalID := ""
	if openID != nil {
		finalID = *openID
	}
	return ReconcileOpenResult{
		Retired:     finalID == "",
		OpenChanged: finalID != prevID,
		ResetTimers: resetTimers,
	}
}

// CommitOpenResult summarizes the transition performed by CommitOpen.
type CommitOpenResult struct {
	OpenChanged bool
	Switched    bool
	ResetTimers bool
}

// CommitOpen opens entry (or dismisses when entry is nil) and reports whether
// openID/pinned changed and whether ownership switched to a new pool source.
func (s *RailSelection) CommitOpen(openID *string, pinned *bool, entry *ResolvedRailPool, nextPinned, browsing bool) CommitOpenResult {
	prevKey := s.OpenKey
	prevID := ""
	if openID != nil {
		prevID = *openID
	}
	prevPinned := pinned != nil && *pinned
	if entry == nil {
		s.Dismiss(openID, pinned)
	} else {
		s.Close(openID, pinned)
		s.BindOpen(openID, *entry)
		if pinned != nil {
			*pinned = nextPinned
		}
		s.Browsing = browsing
	}
	curID := ""
	if openID != nil {
		curID = *openID
	}
	curPinned := pinned != nil && *pinned
	changed := curID != prevID || curPinned != prevPinned
	switched := entry != nil && entry.Key != prevKey && s.Owns(curID, entry.Key)
	return CommitOpenResult{
		OpenChanged: changed,
		Switched:    switched,
		ResetTimers: true,
	}
}

// ClearStaleHoverSuppression clears SuppressHover once the pointer moves off
// the explicitly dismissed pool source.
func (s *RailSelection) ClearStaleHoverSuppression(hovered *ResolvedRailPool) {
	if hovered == nil || hovered.Key != s.SuppressHover {
		s.SuppressHover = RailSource{}
	}
}

// ShouldAutoClose reports whether an open popover should begin its leave-grace
// countdown based on browsing/pinned state and pointer/focus presence.
func (s *RailSelection) ShouldAutoClose(openID string, pinned bool, openRow *ResolvedRailPool, pointerOnRail, pointerOnCard, cardFocused, anchorFocusVisible bool) bool {
	if openRow == nil || !s.Owns(openID, openRow.Key) {
		return false
	}
	autoClose := s.Browsing || !pinned
	return autoClose && !pointerOnRail && !pointerOnCard && !cardFocused && !anchorFocusVisible
}

// PendingRefreshAction indicates the next step for a deferred hover refresh.
type PendingRefreshAction uint8

const (
	// RefreshActionNone means no refresh work is scheduled.
	RefreshActionNone PendingRefreshAction = iota
	// RefreshActionWait schedules a wake-up after Wait duration.
	RefreshActionWait
	// RefreshActionFire dispatches the refresh callback immediately.
	RefreshActionFire
)

// StepPendingRefresh advances the deferred hover-switch refresh state machine.
func (s *RailSelection) StepPendingRefresh(openID string, now time.Time, hasRefreshCallback bool) (action PendingRefreshAction, wait time.Duration) {
	pending := s.PendingRefresh
	if !pending.Key.Present {
		return RefreshActionNone, 0
	}
	switch {
	case !s.Owns(openID, pending.Key) || !hasRefreshCallback:
		s.PendingRefresh = RailRefresh{}
		return RefreshActionNone, 0
	case now.Before(pending.At):
		return RefreshActionWait, pending.At.Sub(now)
	case !pending.WaitingForLayout:
		s.PendingRefresh.WaitingForLayout = true
		s.PendingRefresh.At = now.Add(time.Nanosecond)
		return RefreshActionWait, time.Nanosecond
	default:
		s.PendingRefresh = RailRefresh{}
		return RefreshActionFire, 0
	}
}

// PopoverVerticalAnchor chooses vertical alignment relative to the rail trigger.
type PopoverVerticalAnchor uint8

const (
	// PopoverAnchorTop aligns the popover top with the trigger top.
	PopoverAnchorTop PopoverVerticalAnchor = iota
	// PopoverAnchorCenter aligns the popover vertical center with the trigger center.
	PopoverAnchorCenter
	// PopoverAnchorBottom aligns the popover bottom with the trigger bottom.
	PopoverAnchorBottom
)

// PopoverLayout holds viewport-clamped dimensions and anchor/fallback coordinates
// for the rail detail popover.
type PopoverLayout struct {
	EffWidth     float32
	EffMaxHeight float32
	UseAnchored  bool
	Anchor       PopoverVerticalAnchor
	AbsLeft      float32
	AbsTop       float32
	EdgeMargin   float32
	MarginStart  float32
}

// ComputePopoverLayout clamps the detail popover to viewport dimensions and
// chooses either side-anchored placement or viewport-clamped absolute fallback.
func ComputePopoverLayout(viewportW, viewportH float32, rootBounds, anchorBounds Rect, desiredW, desiredMaxH float32, alignBottom bool) PopoverLayout {
	const (
		edgeMargin  float32 = 12
		marginStart float32 = 8
	)
	vw := max(float32(0), viewportW)
	vh := max(float32(0), viewportH)
	if !IsFinite(vw) {
		vw = 0
	}
	if !IsFinite(vh) {
		vh = 0
	}
	availW := max(float32(1), vw-2*edgeMargin)
	availH := max(float32(1), vh-2*edgeMargin)

	w := PositiveOr(desiredW, availW)
	effWidth := min(w, availW)
	useAnchored := true
	if FinitePositive(anchorBounds.W) && IsFinite(anchorBounds.X) {
		roomEnd := vw - (anchorBounds.X + anchorBounds.W) - marginStart - edgeMargin
		roomStart := anchorBounds.X - marginStart - edgeMargin
		bestSide := max(roomEnd, roomStart)
		if bestSide >= 120 {
			if bestSide < effWidth {
				effWidth = bestSide
			}
		} else if bestSide < effWidth && vw > 0 {
			useAnchored = false
		}
	}

	effMaxH := availH
	if FinitePositive(desiredMaxH) {
		effMaxH = min(desiredMaxH, availH)
	}

	anchor := PopoverAnchorTop
	if FinitePositive(rootBounds.H) && FinitePositive(anchorBounds.H) && IsFinite(rootBounds.Y) && IsFinite(anchorBounds.Y) {
		relY := (anchorBounds.Y + anchorBounds.H/2 - rootBounds.Y) / rootBounds.H
		switch {
		case relY >= 0.65:
			anchor = PopoverAnchorBottom
		case relY >= 0.35:
			anchor = PopoverAnchorCenter
		default:
			anchor = PopoverAnchorTop
		}
	} else if alignBottom {
		anchor = PopoverAnchorCenter
	}

	var absLeft, absTop float32
	if !useAnchored {
		ax := anchorBounds.X
		if !IsFinite(ax) {
			ax = 0
		}
		absLeft = max(edgeMargin, min(vw-edgeMargin-effWidth, ax))
		absTop = edgeMargin
		if FinitePositive(anchorBounds.H) && IsFinite(anchorBounds.Y) {
			absTop = max(edgeMargin, min(vh-edgeMargin-effMaxH, anchorBounds.Y))
		}
	}

	return PopoverLayout{
		EffWidth:     effWidth,
		EffMaxHeight: effMaxH,
		UseAnchored:  useAnchored,
		Anchor:       anchor,
		AbsLeft:      absLeft,
		AbsTop:       absTop,
		EdgeMargin:   edgeMargin,
		MarginStart:  marginStart,
	}
}

// BottomAlignState tracks bottom-aligned rail scroll synchronization across
// viewport resizes and pool count changes.
type BottomAlignState struct {
	LastViewportH          float32
	MeasuredOnce           bool
	DidInitialBottomScroll bool
	WasAtBottom            bool
	LastMaxY               float32
	LastPoolCount          int
}

// BottomAlignAction reports the side effects requested by BottomAlignState.Step.
type BottomAlignAction struct {
	Invalidate        bool
	ScheduleImmediate bool
	ScrollToY         float32
	ShouldScroll      bool
}

// Step updates bottom-alignment tracking and returns whether to invalidate,
// schedule an immediate measurement frame, or snap scroll position to bottom.
func (s *BottomAlignState) Step(viewportH float32, poolCount int, scrollY, scrollMaxY float32) BottomAlignAction {
	var act BottomAlignAction
	if FinitePositive(viewportH) {
		if math.Abs(float64(viewportH-s.LastViewportH)) > 0.5 {
			s.LastViewportH = viewportH
			act.Invalidate = true
		}
	}
	if poolCount != s.LastPoolCount {
		s.LastPoolCount = poolCount
		act.Invalidate = true
	}
	if !s.MeasuredOnce {
		s.MeasuredOnce = true
		act.ScheduleImmediate = true
	}
	if FinitePositive(scrollMaxY) && scrollMaxY > 0.5 {
		if !s.DidInitialBottomScroll {
			s.DidInitialBottomScroll = true
			s.WasAtBottom = true
			s.LastMaxY = scrollMaxY
			act.ShouldScroll = true
			act.ScrollToY = scrollMaxY
			act.Invalidate = true
		} else if math.Abs(float64(scrollMaxY-s.LastMaxY)) > 0.5 {
			if s.WasAtBottom {
				act.ShouldScroll = true
				act.ScrollToY = scrollMaxY
				act.Invalidate = true
			}
			s.LastMaxY = scrollMaxY
		} else {
			s.WasAtBottom = scrollY >= scrollMaxY-2
		}
	} else {
		s.LastMaxY = 0
		s.WasAtBottom = true
	}
	return act
}

// RailScrollIndicators reports whether scroll content overflows above and below.
func RailScrollIndicators(scrollY, scrollMaxY float32) (hasAbove, hasBelow bool) {
	if !IsFinite(scrollY) || !IsFinite(scrollMaxY) {
		return false, false
	}
	return scrollY > 2, scrollMaxY > 2 && scrollY < scrollMaxY-2
}

// RailAnchorClipped reports whether anchorBounds lies completely outside the
// vertical span of rootBounds.
func RailAnchorClipped(rootBounds, anchorBounds Rect) bool {
	if !FinitePositive(rootBounds.H) || !FinitePositive(anchorBounds.H) {
		return false
	}
	return anchorBounds.Y+anchorBounds.H <= rootBounds.Y+0.5 || anchorBounds.Y >= rootBounds.Y+rootBounds.H-0.5
}

// RailItemTargetX returns the horizontal nudge offset in DIPs for a rail pool item.
func RailItemTargetX(disabled, reduced, hovered, focusVisible, isOpen bool) float32 {
	if disabled || reduced {
		return 0
	}
	if hovered || focusVisible {
		return 2.5
	}
	if isOpen {
		return 1.5
	}
	return 0
}
