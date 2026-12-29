package calendarcore

import (
	"math"
	"time"
	"unicode"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// ReelDragThreshold is the pointer travel in DIPs required to enter drag mode.
const ReelDragThreshold float32 = 2.5

const (
	reelTypeaheadLimit    = 6
	reelWheelStepRatio    = float32(0.62)
	reelMaxWheelSteps     = 100000
	reelMaxFlingVelocity  = float32(48)
	reelFlingProjectMinV  = 1.2
	reelFlingMaxTravel    = float32(24)
	reelFlingVelThreshold = 0.5
	reelSettleEpsilon     = 0.002
)

// ReelColumnState retains continuous wheel position, drag state, wheel
// accumulation, and typeahead buffer for a single reel drum.
type ReelColumnState struct {
	SlotBase         int
	Target           float32
	Shown            float32
	FlingVel         float32
	UseFlingVel      bool
	ForceJump        bool
	Dragging         bool
	DragMoved        bool
	PressY           float32
	DragAccum        float32
	DragRaw          float32
	dragPreRaw       float32
	DragOriginTarget float32
	LastDragRawSlot  int
	LastDragConsGen  uint64
	HasDragRawSlot   bool
	WheelAcc         float32
	WheelAt          time.Time
	TypeBuf          []rune
	TypeAt           time.Time
	typeOrigin       time.Time
}

// retarget keeps fractional motion local on wide non-cyclic drums. A
// distant jump changes the integer origin before float32 loses precision.
func (c *ReelColumnState) retarget(want int, sp ReelColSpec, anchor float32) {
	if sp.Cyclic {
		c.SlotBase = 0
		c.Target = float32(NearestReelSlot(anchor, want, sp))
		return
	}
	// At 2^11 slots, float32 spacing is 2^-12 of a row. That keeps
	// single-DIP drag increments and subpixel settling representable.
	// Keep the active drag's origin fixed until ReleaseDrag or AbortDrag
	// settles the column so DragRaw, Shown, and DragOriginTarget stay in
	// one coordinate frame.
	const span = 1 << 11
	if !c.Dragging {
		if local := want - c.SlotBase; local > span || local < -span {
			c.SlotBase = want
			c.ForceJump = true
		}
	}
	c.Target = float32(want - c.SlotBase)
}

// ClearTypeahead empties the column's pending typeahead runes without
// discarding backing storage.
func (c *ReelColumnState) ClearTypeahead() {
	c.TypeBuf = c.TypeBuf[:0]
	c.typeOrigin = time.Time{}
}

// AppendTypeahead appends folded letter and digit runes from text to TypeBuf,
// resetting the buffer when more than window has elapsed since the previous
// accepted input.
func (c *ReelColumnState) AppendTypeahead(text string, at time.Time, window time.Duration) bool {
	if at.Sub(c.TypeAt) > window {
		c.ClearTypeahead()
	}
	accepted := false
	for _, r := range text {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			continue
		}
		if len(c.TypeBuf) == reelTypeaheadLimit {
			copy(c.TypeBuf, c.TypeBuf[1:])
			c.TypeBuf = c.TypeBuf[:reelTypeaheadLimit-1]
		}
		c.TypeBuf = append(c.TypeBuf, FoldReelRune(r))
		accepted = true
	}
	if accepted {
		c.TypeAt = at
	}
	return accepted
}

// RetireInput stops active gesture, fling, wheel, and typeahead tracking
// without jumping the rendered position.
func (c *ReelColumnState) RetireInput() {
	c.FlingVel = 0
	c.UseFlingVel = false
	c.Dragging = false
	c.DragMoved = false
	c.DragAccum = 0
	c.dragPreRaw = 0
	c.HasDragRawSlot = false
	c.WheelAcc = 0
	c.ClearTypeahead()
}

// Halt retires active input and snaps Shown immediately to Target.
func (c *ReelColumnState) Halt() {
	c.RetireInput()
	c.Shown = c.Target
	c.ForceJump = true
}

// SyncDragBase refreshes the drag origin to the current visible position
// while a press has not yet crossed the drag threshold.
func (c *ReelColumnState) SyncDragBase(shown float32) {
	if !c.Dragging || c.DragMoved || !kernelbase.IsFinite32(shown) {
		return
	}
	c.Shown = shown
	c.DragRaw = shown + c.dragPreRaw
	shownSlot := int(math.Round(float64(shown)))
	targetSlot := int(math.Round(float64(c.Target)))
	c.HasDragRawSlot = shownSlot == targetSlot
	c.LastDragRawSlot = c.SlotBase + shownSlot
}

// UpdateDrag advances a pointer drag by dy DIPs and reports the rounded raw
// slot to preview once drag travel crosses ReelDragThreshold.
func (c *ReelColumnState) UpdateDrag(dy, rowH float32) (rawSlot int, apply bool) {
	if dy == 0 || !kernelbase.IsFinite32(dy) || !kernelbase.PosFinite32(rowH) {
		return 0, false
	}
	delta := -dy / rowH
	c.DragAccum += kernelbase.Abs32(dy)
	c.DragMoved = c.DragMoved || c.DragAccum > ReelDragThreshold
	if !c.DragMoved {
		c.dragPreRaw += delta
	}
	c.DragRaw += delta
	if !kernelbase.IsFinite32(c.DragRaw) {
		c.DragRaw = c.Target
		return 0, false
	}
	if c.DragMoved {
		return c.SlotBase + int(math.Round(float64(c.DragRaw))), true
	}
	return 0, false
}

// ComputeFlingTarget computes the snapped release slot and optional spring
// launch velocity when a drag finishes. project maps (position, velocity) to a
// projected resting position; nil falls back to no inertial throw.
func (c *ReelColumnState) ComputeFlingTarget(vy, rowH float32, ended, reduced bool, project func(pos, vel float32) float32) int {
	target := c.DragRaw
	if !kernelbase.IsFinite32(target) {
		target = c.Target
	}
	if ended && !reduced && kernelbase.IsFinite32(vy) && kernelbase.PosFinite32(rowH) {
		v := max(-reelMaxFlingVelocity, min(reelMaxFlingVelocity, -vy/rowH))
		if math.Abs(float64(v)) > reelFlingProjectMinV && project != nil {
			projected := project(target, v)
			if kernelbase.IsFinite32(projected) {
				target = max(target-reelFlingMaxTravel, min(target+reelFlingMaxTravel, projected))
			}
		}
		c.FlingVel = v
		c.UseFlingVel = math.Abs(float64(v)) > reelFlingVelThreshold
	}
	if !kernelbase.IsFinite32(target) {
		return 0
	}
	return c.SlotBase + int(math.Round(float64(target)))
}

// ShouldTapRelease reports whether a pointer release qualifies as a tap rather
// than a drag.
func (c *ReelColumnState) ShouldTapRelease(y float32) bool {
	if !kernelbase.IsFinite32(y) || !kernelbase.IsFinite32(c.PressY) {
		return false
	}
	return !c.DragMoved && math.Abs(float64(y-c.PressY)) <= float64(ReelDragThreshold)
}

// AccumulateWheel processes a discrete or precise vertical scroll delta,
// returning the number of discrete drum steps to apply and whether the event
// was consumed.
func (c *ReelColumnState) AccumulateWheel(dy float32, precise, readOnly bool, at time.Time, window time.Duration, rowH float32) (steps int, consumed bool) {
	if dy == 0 || !kernelbase.IsFinite32(dy) {
		return 0, false
	}
	if readOnly {
		return 0, true
	}
	if !precise {
		c.WheelAcc = 0
		if dy > 0 {
			return 1, true
		}
		return -1, true
	}
	if at.Sub(c.WheelAt) > window || (c.WheelAcc != 0 && (dy > 0) != (c.WheelAcc > 0)) {
		c.WheelAcc = 0
	}
	c.WheelAt = at
	c.WheelAcc += dy
	if !kernelbase.IsFinite32(c.WheelAcc) {
		c.WheelAcc = 0
		return 0, true
	}
	if !kernelbase.PosFinite32(rowH) {
		return 0, true
	}
	threshold := rowH * reelWheelStepRatio
	q := float64(c.WheelAcc) / float64(threshold)
	if q > reelMaxWheelSteps {
		c.WheelAcc = 0
		return reelMaxWheelSteps, true
	} else if q < -reelMaxWheelSteps {
		c.WheelAcc = 0
		return -reelMaxWheelSteps, true
	}
	steps = int(q)
	if steps != 0 {
		c.WheelAcc = float32(float64(c.WheelAcc) - float64(steps)*float64(threshold))
		if !kernelbase.IsFinite32(c.WheelAcc) {
			c.WheelAcc = 0
		}
	}
	return steps, true
}

// CanonicalCyclicTarget returns the canonicalized cyclic slot target in
// [0, count-1] once a cyclic drum settles within reelSettleEpsilon.
func CanonicalCyclicTarget(shown, target float32, count int, cyclic, settled bool) (canon float32, snapped bool) {
	if !cyclic || !settled || count <= 0 || !kernelbase.IsFinite32(shown) || !kernelbase.IsFinite32(target) {
		return target, false
	}
	if math.Abs(float64(shown-target)) >= reelSettleEpsilon {
		return target, false
	}
	canon = float32(ModFloor(int(math.Round(float64(target))), count))
	if target != canon {
		return canon, true
	}
	return target, false
}

// IsReelColumnMoving reports whether a drum is actively dragged or animating
// toward Target.
func IsReelColumnMoving(dragging, settled bool, shown, target float32) bool {
	return dragging || (!settled && math.Abs(float64(shown-target)) >= reelSettleEpsilon)
}

// ReelState retains engine-independent draft, column targets, focus index,
// layout cache metadata, and announcement state for one DateReel.
type ReelState struct {
	Initialized     bool
	Observed        time.Time
	Draft           time.Time
	DragOriginDraft time.Time
	Announced       string
	PendingSpeak    bool
	FocusCol        int
	RequestFocus    bool
	Cols            [MaxReelColumns]ReelColumnState
	LastColCount    int
	LastColKinds    [MaxReelColumns]ReelColKind
	LastLayout      ReelLayout
	LastTwentyFour  bool
	LastYMDOrder    bool
	LastStep        int
	LastTodayNum    int
	LastMinDayNum   int
	LastMaxDayNum   int
	ConstraintGen   uint64
}

// SeedFrom initializes Draft from value (or now when value is zero), snapped
// to minuteStep and resolved against p.
func (s *ReelState) SeedFrom(value, now time.Time, p ReelDomain) bool {
	s.Announced, s.PendingSpeak = "", false
	if value.IsZero() {
		value = now
	}
	var valid bool
	s.Draft, valid = p.Resolve(SnapMomentToStep(value, p.MinuteStep))
	return valid
}

// A fresh location can describe the same interval. Compare the rules
// around the draft instant, including which side of a repeated hour it is on.
func sameReelZone(at time.Time, loc *time.Location) bool {
	if at.Location().String() != loc.String() {
		return false
	}
	next := at.In(loc)
	name, offset := at.Zone()
	nextName, nextOffset := next.Zone()
	start, end := at.ZoneBounds()
	nextStart, nextEnd := next.ZoneBounds()
	return name == nextName && offset == nextOffset && start.Equal(nextStart) && end.Equal(nextEnd)
}

// A preview may cross a rule boundary. A changed drag origin needs rollback,
// but a typed prefix can continue if its original wall time still exists.
func (s *ReelState) rebindZone(loc *time.Location) bool {
	if !sameReelZone(s.Draft, loc) {
		return false
	}
	for i := range s.Cols {
		col := &s.Cols[i]
		if col.Dragging && !sameReelZone(s.DragOriginDraft, loc) {
			return false
		}
		if origin := col.typeOrigin; !origin.IsZero() {
			if sameReelZone(origin, loc) {
				col.typeOrigin = origin.In(loc)
			} else {
				y, m, d := origin.Date()
				wall, ok := wallSlot(y, m, d, origin.Hour(), origin.Minute(), loc, origin)
				if !ok {
					return false
				}
				col.typeOrigin = wall
			}
		}
	}
	s.Draft = s.Draft.In(loc)
	if !s.DragOriginDraft.IsZero() {
		s.DragOriginDraft = s.DragOriginDraft.In(loc)
	}
	return true
}

// Update reconciles s with caller value, current domain p, and availability
// flags. When a layout or bounds reconfiguration occurs, focusedCol (if
// non-nil) is invoked once before rebinding to capture the focused drum index.
// It reports whether Draft is valid under p, whether Draft was reseeded from
// value, and whether a layout/bounds transition occurred.
func (s *ReelState) Update(value, now time.Time, p ReelDomain, unavailable, readOnly, reduced bool, focusedCol func() int) (valid, reseeded, layoutChanged bool) {
	boundsChanged := s.LastMinDayNum != DateNumber(p.MinDay) ||
		s.LastMaxDayNum != DateNumber(p.MaxDay) || s.LastTodayNum != DateNumber(p.Today)
	layoutChanged = s.Initialized && (s.LastLayout != p.Layout || s.LastTwentyFour != p.TwentyFour ||
		s.LastYMDOrder != p.YMDOrder || s.LastStep != p.MinuteStep || boundsChanged)
	if layoutChanged && focusedCol != nil {
		if fc := focusedCol(); fc >= 0 && fc < s.LastColCount {
			s.FocusCol = fc
			s.RequestFocus = true
		}
	}
	reseeded = !s.Initialized || !SameWallMoment(s.Observed, value)
	loc := value.Location()
	if value.IsZero() {
		loc = now.Location()
	}
	zoneChanged := s.Initialized && loc != s.Draft.Location() && !s.rebindZone(loc)
	restored := (unavailable || readOnly || layoutChanged || zoneChanged) && s.RestoreDrag()
	direct := !s.Initialized || reduced || boundsChanged || restored || zoneChanged
	switch {
	case reseeded:
		s.RetireInput()
		valid = s.SeedFrom(value, now, p)
		s.Initialized = true
		s.SyncColumns(p, direct)
	case layoutChanged || restored || zoneChanged:
		if boundsChanged || zoneChanged {
			s.RetireInput()
		}
		if zoneChanged {
			// Re-project first so reloading equivalent rules preserves the second
			// occurrence of a repeated hour. Rebuild only when wall fields differ.
			projected := s.Draft.In(loc)
			if !SameWallMoment(projected, s.Draft) {
				if wall, ok := momentOnCivilDay(s.Draft, s.Draft, s.Draft.Hour(), s.Draft.Minute(), p.MinuteStep, loc); ok {
					projected = wall
				}
			}
			s.Draft = projected
			s.DragOriginDraft = time.Time{}
		}
		s.Draft, valid = p.Resolve(SnapMomentToStep(s.Draft, p.MinuteStep))
		s.SyncColumns(p, direct)
	default:
		var next time.Time
		next, valid = p.Resolve(s.Draft)
		if !SameWallMoment(s.Draft, next) {
			s.Draft = next
			s.SyncColumns(p, reduced)
		}
	}
	s.Observed = value
	if unavailable {
		s.Halt()
	}
	return valid, reseeded, layoutChanged
}

// SyncColumns aligns column targets and focus index with Draft and domain p,
// remapping focus across layout, clock, or locale drum-order changes.
func (s *ReelState) SyncColumns(p ReelDomain, direct bool) {
	kinds, n := p.Columns()

	shapeChanged := s.LastColCount != n ||
		s.LastLayout != p.Layout ||
		s.LastTwentyFour != p.TwentyFour ||
		s.LastYMDOrder != p.YMDOrder ||
		s.LastStep != p.MinuteStep
	if shapeChanged {
		remapped := false
		if s.LastColCount > 0 && s.FocusCol >= 0 && s.FocusCol < s.LastColCount {
			prevKind := s.LastColKinds[s.FocusCol]
			for i := 0; i < n; i++ {
				if kinds[i].Kind == prevKind {
					s.FocusCol = i
					remapped = true
					break
				}
			}
		}
		if !remapped {
			oldDateCols := ReelDateColumnCount(s.LastLayout)
			newDateCols := ReelDateColumnCount(p.Layout)
			if s.FocusCol >= oldDateCols {
				s.FocusCol = newDateCols + s.FocusCol - oldDateCols
			} else if p.Layout != s.LastLayout {
				s.FocusCol = 0
			}
		}
		for i := range s.Cols {
			s.Cols[i].Halt()
		}
	}

	s.LastColCount = n
	for i := 0; i < n; i++ {
		s.LastColKinds[i] = kinds[i].Kind
	}
	s.LastLayout = p.Layout
	s.LastTwentyFour = p.TwentyFour
	s.LastYMDOrder = p.YMDOrder
	s.LastStep = p.MinuteStep
	s.LastTodayNum = DateNumber(p.Today)
	s.LastMinDayNum = DateNumber(p.MinDay)
	s.LastMaxDayNum = DateNumber(p.MaxDay)
	if shapeChanged {
		direct = true
		if s.FocusCol >= n {
			s.FocusCol = max(0, n-1)
		}
		if s.FocusCol < 0 {
			s.FocusCol = 0
		}
	}

	for i := 0; i < n; i++ {
		col := &s.Cols[i]
		info := kinds[i]
		want := p.IndexFor(s.Draft, info.Kind)
		want = max(0, min(info.Count-1, want))
		if direct && !col.Dragging {
			col.SlotBase = 0
			col.retarget(want, info, float32(want))
			col.Shown = col.Target
			col.ForceJump = true
			col.FlingVel = 0
			col.UseFlingVel = false
			col.Dragging = false
			continue
		}
		col.retarget(want, info, col.Target)
	}
}

// BeginDrag snapshots Draft and all column targets before starting a drag on
// colIdx at pointer position y.
func (s *ReelState) BeginDrag(colIdx int, y float32, p ReelDomain) {
	if colIdx < 0 || colIdx >= MaxReelColumns {
		return
	}
	s.AbortDrag(p)
	// A month or year drag can clamp the day drum as well.
	s.DragOriginDraft = s.Draft
	for i := range s.Cols {
		s.Cols[i].DragOriginTarget = s.Cols[i].Target
	}
	col := &s.Cols[colIdx]
	col.Dragging = true
	col.ForceJump = false
	col.PressY = y
	col.DragMoved = false
	col.DragAccum = 0
	col.DragRaw = col.Shown
	col.dragPreRaw = 0
	col.WheelAcc = 0
	shownSlot := int(math.Round(float64(col.Shown)))
	targetSlot := int(math.Round(float64(col.Target)))
	col.HasDragRawSlot = shownSlot == targetSlot
	col.LastDragRawSlot = col.SlotBase + shownSlot
	col.LastDragConsGen = s.ConstraintGen
}

// RestoreDrag rolls back an active drag to its saved origin snapshot.
func (s *ReelState) RestoreDrag() bool {
	for i := range s.Cols {
		if !s.Cols[i].Dragging {
			continue
		}
		s.Cols[i].RetireInput()
		for j := range s.Cols {
			s.Cols[j].Target = s.Cols[j].DragOriginTarget
		}
		s.Draft = s.DragOriginDraft
		s.PendingSpeak = false
		return true
	}
	return false
}

// AbortDrag restores an active drag and snaps columns back to the resolved
// origin draft.
func (s *ReelState) AbortDrag(p ReelDomain) bool {
	if !s.RestoreDrag() {
		return false
	}
	s.Draft, _ = p.Resolve(SnapMomentToStep(s.Draft, p.MinuteStep))
	s.SyncColumns(p, true)
	return true
}

// InputAnchor returns the continuous slot reference for discrete edits on
// colIdx, anchoring on Shown when the column is actively dragged.
func (s *ReelState) InputAnchor(colIdx int, p ReelDomain, sp ReelColSpec) float32 {
	if colIdx < 0 || colIdx >= MaxReelColumns {
		return 0
	}
	col := &s.Cols[colIdx]
	if col.Dragging {
		return float32(NearestReelSlot(col.Shown, p.IndexFor(s.Draft, sp.Kind), sp))
	}
	return col.Target
}

// ApplySlot applies rawSlot to column colIdx, resolves constraints, reconciles
// any concurrent drag takeover when snapActive is true, and retargets sibling
// columns on their nearest turns.
func (s *ReelState) ApplySlot(colIdx int, specs []ReelColSpec, rawSlot int, snapActive bool, p ReelDomain) {
	if colIdx < 0 || colIdx >= len(specs) || colIdx >= MaxReelColumns {
		return
	}
	base := s.Draft
	if !snapActive && s.Cols[colIdx].Dragging {
		base = s.DragOriginDraft
	}
	s.applySlot(colIdx, specs, rawSlot, snapActive, p, base, base, nil)
}

// ApplySlotFrom applies rawSlot using the draft from the start of typeahead.
// ReelColCalendarDay uses the current Draft's visible year and month while
// keeping the clock and preferred zone offset from base.
func (s *ReelState) ApplySlotFrom(colIdx int, specs []ReelColSpec, rawSlot int, base time.Time, p ReelDomain) {
	if colIdx < 0 || colIdx >= len(specs) || colIdx >= MaxReelColumns {
		return
	}
	if base.IsZero() {
		base = s.Draft
	}
	date := base
	if specs[colIdx].Kind == ReelColCalendarDay {
		date = s.Draft
	}
	s.applySlot(colIdx, specs, rawSlot, true, p, date, base, nil)
}

// ReleaseDrag snaps a drag or fling from the same draft used by its previews.
func (s *ReelState) ReleaseDrag(colIdx int, specs []ReelColSpec, slot int, p ReelDomain) {
	if colIdx < 0 || colIdx >= len(specs) || colIdx >= MaxReelColumns || !s.Cols[colIdx].Dragging {
		return
	}
	s.Cols[colIdx].Dragging = false
	s.applySlot(colIdx, specs, slot, true, p, s.DragOriginDraft, s.DragOriginDraft, nil)
}

// PreviewSlot uses a dependency-tracked resolver for dynamic constraints.
// Releases and discrete edits always resolve directly against the live domain.
func (s *ReelState) PreviewSlot(colIdx int, specs []ReelColSpec, slot int, p ReelDomain, resolve func(time.Time) (time.Time, bool)) {
	if colIdx < 0 || colIdx >= len(specs) || colIdx >= MaxReelColumns || !s.Cols[colIdx].Dragging {
		return
	}
	s.applySlot(colIdx, specs, slot, false, p, s.DragOriginDraft, s.DragOriginDraft, resolve)
}

func (s *ReelState) applySlot(colIdx int, specs []ReelColSpec, rawSlot int, snapActive bool, p ReelDomain, base, clock time.Time, resolve func(time.Time) (time.Time, bool)) {
	sp := specs[colIdx]
	col := &s.Cols[colIdx]
	if !snapActive {
		if p.Constraints.DisabledDate == nil && col.HasDragRawSlot && col.LastDragRawSlot == rawSlot && col.LastDragConsGen == s.ConstraintGen {
			return
		}
		col.HasDragRawSlot = true
		col.LastDragRawSlot = rawSlot
		col.LastDragConsGen = s.ConstraintGen
	}
	candidate, clampedRaw, ok := p.candidateForSlot(base, clock, sp, rawSlot)
	resolved := s.Draft
	if ok && !SameWallMoment(candidate, s.Draft) {
		if resolve == nil {
			resolve = p.Resolve
		}
		if next, resolvedOK := resolve(candidate); resolvedOK {
			resolved = next
		}
	}
	changed := !SameWallMoment(s.Draft, resolved)
	if snapActive {
		for i := range specs {
			if i >= MaxReelColumns {
				break
			}
			active := &s.Cols[i]
			if !active.Dragging {
				continue
			}
			if !changed {
				return
			}
			// A discrete edit takes over the preview on its displayed turn.
			active.Target = active.Shown
			active.Dragging, active.DragMoved, active.UseFlingVel = false, false, false
			break
		}
		want := p.IndexFor(resolved, sp.Kind)
		col.retarget(want, sp, float32(clampedRaw))
	}
	if !changed {
		return
	}
	s.Draft = resolved
	s.PendingSpeak = true

	// Keep cyclic targets on the nearest turn when constraints move a column,
	// and retire any sibling column's stale typeahead session.
	for i, other := range specs {
		if i >= MaxReelColumns {
			break
		}
		if i == colIdx {
			continue
		}
		s.Cols[i].ClearTypeahead()
		want := p.IndexFor(s.Draft, other.Kind)
		s.Cols[i].retarget(want, other, s.Cols[i].Target)
	}
}

// StepColumn clears typeahead and steps column colIdx by delta, skipping
// blocked civil days in the requested direction when DisabledDate is set.
func (s *ReelState) StepColumn(colIdx int, specs []ReelColSpec, delta int, p ReelDomain) {
	if colIdx < 0 || colIdx >= len(specs) || colIdx >= MaxReelColumns {
		return
	}
	sp := specs[colIdx]
	s.Cols[colIdx].ClearTypeahead()
	anchor := kernelbase.FiniteOrZero32(s.InputAnchor(colIdx, p, sp))
	current := int(math.Round(float64(anchor)))
	if !sp.Cyclic {
		current = p.IndexFor(s.Draft, sp.Kind)
	}
	slot, ok := p.StepSlot(s.Draft, sp, current, delta)
	if !ok {
		return
	}
	s.ApplySlot(colIdx, specs, slot, true, p)
}

// ApplyPreset adopts a preset target into Draft and synchronizes all drums.
func (s *ReelState) ApplyPreset(target time.Time, p ReelDomain, reduced bool) {
	s.RetireInput()
	s.Draft = target
	s.PendingSpeak = true
	s.SyncColumns(p, reduced)
}

// Commit updates Draft, Observed, and column targets while retiring input when
// confirmed is committed.
func (s *ReelState) Commit(confirmed time.Time, p ReelDomain) {
	s.RetireInput()
	s.Announced = ""
	if SameWallMoment(s.Draft, confirmed) {
		s.PendingSpeak = false
	}
	s.Draft = confirmed
	s.SyncColumns(p, true)
	s.Observed = confirmed
}

// Reset discards the uncommitted draft, reseeds from value/now, and syncs drums.
func (s *ReelState) Reset(value, now time.Time, p ReelDomain, reduced bool) {
	s.RetireInput()
	s.SeedFrom(value, now, p)
	s.SyncColumns(p, reduced)
}

// RetireInput clears active gesture, fling, wheel, and typeahead state across
// all drums.
func (s *ReelState) RetireInput() {
	for i := range s.Cols {
		s.Cols[i].RetireInput()
	}
}

// Halt rolls back any active drag, snaps all drums to their targets, and clears
// pending speech.
func (s *ReelState) Halt() {
	s.RestoreDrag()
	for i := range s.Cols {
		s.Cols[i].Halt()
	}
	s.PendingSpeak = false
}

// Detach halts all motion and clears pending focus restoration.
func (s *ReelState) Detach() {
	s.Halt()
	s.RequestFocus = false
}

// ConsumeAnnouncement returns the next spoken live-region string when
// PendingSpeak is armed and the composed text differs from Announced.
func (s *ReelState) ConsumeAnnouncement(headline, detail string) (spoken string, ok bool) {
	if !s.PendingSpeak {
		return "", false
	}
	s.PendingSpeak = false
	spoken = headline
	if detail != "" {
		spoken += ", " + detail
	}
	if spoken == s.Announced {
		return "", false
	}
	s.Announced = spoken
	return spoken, true
}

// ReelFooterFlags computes dirty state, reset button visibility, and confirm
// button stretch behavior for a DateReel footer.
func ReelFooterFlags(draft, binding time.Time, hasBinding, inPopover, showCancel, hasOnCancel, readOnly, compact bool, layout ReelLayout, minuteStep int) (dirty, showReset, stretch bool) {
	dirty = hasBinding && !binding.IsZero() && !SameWallMoment(draft, SnapMomentToStep(binding, minuteStep))
	showReset = showCancel || !inPopover && (hasOnCancel || dirty && !readOnly)
	stretch = compact && layout != ReelTime
	return dirty, showReset, stretch
}
