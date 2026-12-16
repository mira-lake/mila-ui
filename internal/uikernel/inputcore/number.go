package inputcore

import (
	"errors"
	"math"
	"math/big"
	"strconv"
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const (
	maxScrubSteps      = 1e9
	scrubDeadzonePx    = 4
	scrubPixelsPerStep = 8
	maxDisplayEventCap = 64
	minNumberEditWidth = 56
	maxNumberEditWidth = 120
	numberEditWidthPad = 24
)

// DisplayEventKind classifies pointer and keyboard events collected on a
// numeric input's resting display slot.
type DisplayEventKind uint8

const (
	// DisplayPointerDown begins a potential click-to-edit or horizontal scrub.
	DisplayPointerDown DisplayEventKind = iota + 1
	// DisplayPointerMove advances an active horizontal scrub gesture.
	DisplayPointerMove
	// DisplayPointerUp finishes scrubbing or transitions an unmoved press into edit mode.
	DisplayPointerUp
	// DisplayKeyUp steps upward by one unit (or ten with Shift).
	DisplayKeyUp
	// DisplayKeyDown steps downward by one unit (or ten with Shift).
	DisplayKeyDown
	// DisplayKeyPageUp steps upward by ten units.
	DisplayKeyPageUp
	// DisplayKeyPageDown steps downward by ten units.
	DisplayKeyPageDown
	// DisplayKeyHome jumps to the configured minimum bound.
	DisplayKeyHome
	// DisplayKeyEnd jumps to the configured maximum bound.
	DisplayKeyEnd
	// DisplayKeyEnter enters direct text editing.
	DisplayKeyEnter
	// DisplayKeySpace enters direct text editing.
	DisplayKeySpace
)

// DisplayEvent is a UI-independent input event queued by a resting numeric
// display slot for application during the build pass.
type DisplayEvent struct {
	Kind     DisplayEventKind
	X        float32
	Shift    bool
	Canceled bool
}

// NumberState retains exact-decimal configuration, validation, edit/scrub
// lifecycle, digit-roll direction sequence, and queued display events for
// NumberInput and DecimalInput.
type NumberState struct {
	// Draft holds the editable text bound directly to the native editor.
	Draft string

	shown         string
	canonicalStr  string
	hasVal        bool
	val           big.Int
	fault         NumberFault
	lo, hi, step  string
	hasMin        bool
	minVal        big.Int
	minText       string
	hasMax        bool
	maxVal        big.Int
	maxText       string
	unitVal       big.Int
	scale         int
	minF          float64
	maxF          float64
	nowF          float64
	minFinite     bool
	maxFinite     bool
	nowFinite     bool
	ready         bool
	editing       bool
	hasEditOrigin bool
	editOrigin    string

	wasEditorFocused    bool
	pendingFocusEditor  bool
	pendingFocusDisplay bool
	editorGeneration    uint64

	rollSeq     float64
	lastRollVal big.Int
	hasRollVal  bool

	scrubbing    bool
	scrubMoved   bool
	scrubStartX  float32
	scrubBaseVal big.Int
	hasScrubBase bool
	displaySlotW float32

	displayEvents []DisplayEvent
	drainEvents   []DisplayEvent

	// Reusable scratch buffers and temporaries keep steady-state operations
	// at zero heap allocations.
	parseTmp   big.Int
	calcTmp    big.Int
	deltaTmp   big.Int
	parseBuf   []byte
	fmtScratch []byte
}

func (s *NumberState) resetScrub() {
	s.scrubbing = false
	s.scrubMoved = false
	s.scrubStartX = 0
	s.hasScrubBase = false
}

func (s *NumberState) retireSession() {
	s.editing = false
	s.hasEditOrigin = false
	s.editOrigin = ""
	s.wasEditorFocused = false
	s.pendingFocusEditor = false
	s.pendingFocusDisplay = false
	s.resetScrub()
}

// SyncLimits parses and caches minRaw, maxRaw, and stepRaw when they change.
// Empty stepRaw defaults to "1". Inverted finite bounds are swapped. Invalid
// step or over-precise/non-numeric bounds return an error without mutating
// previously accepted limits.
func (s *NumberState) SyncLimits(minRaw, maxRaw, stepRaw string) (bool, error) {
	step := stepRaw
	if step == "" {
		step = "1"
	}
	if s.ready && minRaw == s.lo && maxRaw == s.hi && step == s.step {
		return false, nil
	}
	_, frac, _ := strings.Cut(strings.TrimSpace(step), ".")
	scale := len(frac)
	var unit big.Int
	u, buf, f := parseExactDecimalInto(&unit, s.parseBuf, step, scale)
	s.parseBuf = buf
	if f != FaultNone || u == nil || u.Sign() <= 0 {
		return false, errors.New("NumberInput step " + strconv.Quote(step) + " is not a positive decimal")
	}

	var minV, maxV big.Int
	var hasMin, hasMax bool
	var minF, maxF float64
	var minFinite, maxFinite bool
	var minText, maxText string

	if strings.TrimSpace(minRaw) == "" {
		minF = math.Inf(-1)
	} else {
		v, pbuf, bf := parseExactDecimalInto(&minV, s.parseBuf, minRaw, scale)
		s.parseBuf = pbuf
		if bf != FaultNone || v == nil {
			return false, errors.New("NumberInput bound " + strconv.Quote(minRaw) + " is not a decimal with at most the decimals of its step " + strconv.Quote(step))
		}
		hasMin = true
		minText, s.fmtScratch = formatExactDecimalCached(s.fmtScratch, &minV, scale, "")
		minF, minFinite = exactDecimalFloat(&minV, scale, minText)
	}

	if strings.TrimSpace(maxRaw) == "" {
		maxF = math.Inf(1)
	} else {
		v, pbuf, bf := parseExactDecimalInto(&maxV, s.parseBuf, maxRaw, scale)
		s.parseBuf = pbuf
		if bf != FaultNone || v == nil {
			return false, errors.New("NumberInput bound " + strconv.Quote(maxRaw) + " is not a decimal with at most the decimals of its step " + strconv.Quote(step))
		}
		hasMax = true
		maxText, s.fmtScratch = formatExactDecimalCached(s.fmtScratch, &maxV, scale, "")
		maxF, maxFinite = exactDecimalFloat(&maxV, scale, maxText)
	}

	if hasMin && hasMax && minV.Cmp(&maxV) > 0 {
		s.calcTmp.Set(&minV)
		minV.Set(&maxV)
		maxV.Set(&s.calcTmp)
		minF, maxF = maxF, minF
		minFinite, maxFinite = maxFinite, minFinite
		minText, maxText = maxText, minText
	}

	s.ready = true
	s.lo, s.hi, s.step = minRaw, maxRaw, step
	s.scale = scale
	s.unitVal.Set(&unit)
	s.hasMin = hasMin
	if hasMin {
		s.minVal.Set(&minV)
	}
	s.minF, s.minFinite, s.minText = minF, minFinite, minText
	s.hasMax = hasMax
	if hasMax {
		s.maxVal.Set(&maxV)
	}
	s.maxF, s.maxFinite, s.maxText = maxF, maxFinite, maxText
	return true, nil
}

// adoptParsed installs an already-parsed and canonically formatted exact value
// directly without re-parsing or re-formatting formatted, retiring any active
// edit or scrub session and advancing EditorGeneration identically to AdoptHost.
func (s *NumberState) adoptParsed(formatted string, v *big.Int) {
	s.retireSession()
	s.editorGeneration++
	s.shown = formatted
	s.val.Set(v)
	s.hasVal = true
	s.canonicalStr = formatted
	s.Draft = formatted
	s.fault = s.rangeFault(&s.val)
	s.nowF, s.nowFinite = exactDecimalFloat(&s.val, s.scale, formatted)
}

// AdoptHost synchronizes state with a new caller-owned string value, retiring
// any active edit or scrub session and advancing EditorGeneration.
func (s *NumberState) AdoptHost(raw string) {
	s.retireSession()
	// Even another invalid value can leave an editor in the same slot.
	// Its pending submit, selection and draft belong to the previous value.
	s.editorGeneration++
	s.shown = raw
	s.canonicalStr = ""
	s.Draft = raw
	s.hasVal = false
	s.fault = FaultNone
	s.nowF = 0
	s.nowFinite = false
	if strings.TrimSpace(raw) == "" {
		return
	}
	v, buf, f := parseExactDecimalInto(&s.parseTmp, s.parseBuf, raw, s.scale)
	s.parseBuf = buf
	if f != FaultNone {
		s.fault = f
		return
	}
	s.val.Set(v)
	s.hasVal = true
	formatted, fbuf := formatExactDecimalCached(s.fmtScratch, &s.val, s.scale, raw)
	s.fmtScratch = fbuf
	s.canonicalStr = formatted
	s.Draft = formatted
	s.fault = s.rangeFault(&s.val)
	s.nowF, s.nowFinite = exactDecimalFloat(&s.val, s.scale, formatted)
}

// RefreshHost checks whether the caller-owned string differs from the last
// adopted value and calls AdoptHost if it changed.
func (s *NumberState) RefreshHost(hostValue string) bool {
	if hostValue == s.shown {
		return false
	}
	s.AdoptHost(hostValue)
	return true
}

// Fault returns the current validation fault classification.
func (s *NumberState) Fault() NumberFault { return s.fault }

// Scale returns the configured step's decimal places.
func (s *NumberState) Scale() int { return s.scale }

// MinText returns the canonical formatted minimum bound, or empty when unbounded.
func (s *NumberState) MinText() string { return s.minText }

// MaxText returns the canonical formatted maximum bound, or empty when unbounded.
func (s *NumberState) MaxText() string { return s.maxText }

// Editing reports whether direct text editing is active.
func (s *NumberState) Editing() bool { return s.editing }

// EditorGeneration returns the monotonic generation counter incremented when
// the bound value is replaced.
func (s *NumberState) EditorGeneration() uint64 { return s.editorGeneration }

// wasEditorFocusedState reports whether the native text editor had focus on the
// previous build pass.
func (s *NumberState) wasEditorFocusedState() bool { return s.wasEditorFocused }

// SetWasEditorFocused records the editor's focus state at the end of a build pass.
func (s *NumberState) SetWasEditorFocused(focused bool) { s.wasEditorFocused = focused }

// TakePendingFocusEditor consumes a pending request to focus the text editor.
func (s *NumberState) TakePendingFocusEditor() bool {
	if !s.pendingFocusEditor {
		return false
	}
	s.pendingFocusEditor = false
	return true
}

// TakePendingFocusDisplay consumes a pending request to focus the resting display slot.
func (s *NumberState) TakePendingFocusDisplay() bool {
	if !s.pendingFocusDisplay {
		return false
	}
	s.pendingFocusDisplay = false
	return true
}

// displaySlotWidth returns the last recorded positive width of the display slot.
func (s *NumberState) displaySlotWidth() float32 { return s.displaySlotW }

// SetDisplaySlotWidth records a finite positive display slot width.
func (s *NumberState) SetDisplaySlotWidth(w float32) {
	if kernelbase.PosFinite32(w) {
		s.displaySlotW = w
	}
}

// editWidth resolves the editor width, preferring a recorded displaySlotWidth
// and otherwise clamping ceil(measuredTextW)+24 into [56, 120].
func (s *NumberState) editWidth(measuredTextW float32) float32 {
	if s.displaySlotW > 0 {
		return s.displaySlotW
	}
	tw := float64(kernelbase.NonNegFinite32(measuredTextW))
	w := math.Ceil(tw) + numberEditWidthPad
	return float32(kernelbase.Clamp64(w, minNumberEditWidth, maxNumberEditWidth))
}

// Canonical returns the canonical formatted decimal for the current valid value,
// or the raw adopted host string when no valid value is held.
func (s *NumberState) Canonical() string {
	if s.hasVal {
		return s.canonicalStr
	}
	return s.shown
}

// Range returns finite accessibility range bounds (min, max, now) when the
// current value and all configured bounds fit in finite float64 values.
func (s *NumberState) Range() (minF, maxF, nowF float64, ok bool) {
	if s.nowFinite &&
		(!s.hasMin || s.minFinite) &&
		(!s.hasMax || s.maxFinite) &&
		(s.hasMin || s.hasMax) {
		return s.minF, s.maxF, s.nowF, true
	}
	return 0, 0, 0, false
}

// AtLimit reports whether stepping in direction (<0 down, >0 up) is already at
// or beyond the configured bound.
func (s *NumberState) AtLimit(direction int64) bool {
	if !s.hasVal {
		return false
	}
	if direction < 0 {
		return s.hasMin && s.val.Cmp(&s.minVal) <= 0
	}
	return s.hasMax && s.val.Cmp(&s.maxVal) >= 0
}

// SyncRollSeq updates and returns the monotonic roll direction sequence used
// by numeric digit-rolling displays. Returns NaN when no valid value is held.
func (s *NumberState) SyncRollSeq() float64 {
	if !s.hasVal {
		s.hasRollVal = false
		return math.NaN()
	}
	if !s.hasRollVal {
		s.lastRollVal.Set(&s.val)
		s.hasRollVal = true
		return s.rollSeq
	}
	switch s.val.Cmp(&s.lastRollVal) {
	case 1:
		s.rollSeq++
		s.lastRollVal.Set(&s.val)
	case -1:
		s.rollSeq--
		s.lastRollVal.Set(&s.val)
	}
	return s.rollSeq
}

func (s *NumberState) rangeFault(v *big.Int) NumberFault {
	if s.hasMin && v.Cmp(&s.minVal) < 0 {
		return FaultBelow
	}
	if s.hasMax && v.Cmp(&s.maxVal) > 0 {
		return FaultAbove
	}
	return FaultNone
}

func (s *NumberState) clampInto(dst, v *big.Int) {
	dst.Set(v)
	if s.hasMin && dst.Cmp(&s.minVal) < 0 {
		dst.Set(&s.minVal)
	}
	if s.hasMax && dst.Cmp(&s.maxVal) > 0 {
		dst.Set(&s.maxVal)
	}
}

func (s *NumberState) commit(hostValue string, v *big.Int, keepEditing bool) (string, bool) {
	s.clampInto(&s.val, v)
	s.hasVal = true
	formatted, buf := formatExactDecimalCached(s.fmtScratch, &s.val, s.scale, hostValue)
	s.fmtScratch = buf
	changed := formatted != hostValue
	s.shown, s.canonicalStr, s.Draft = formatted, formatted, formatted
	s.fault = FaultNone
	s.nowF, s.nowFinite = exactDecimalFloat(&s.val, s.scale, formatted)
	if !keepEditing {
		s.editing = false
		s.hasEditOrigin = false
		s.editOrigin = ""
	}
	return formatted, changed
}

func (s *NumberState) addSteps(hostValue string, mult int64, keepEditing bool) (string, bool) {
	s.deltaTmp.SetInt64(mult)
	s.calcTmp.Mul(&s.unitVal, &s.deltaTmp)
	if s.hasVal {
		s.calcTmp.Add(&s.calcTmp, &s.val)
	}
	return s.commit(hostValue, &s.calcTmp, keepEditing)
}

// BeginEditFromInvalid transitions an invalid host display into an active edit
// session recording hostValue as the Escape cancellation origin.
func (s *NumberState) BeginEditFromInvalid(hostValue string) {
	if s.editing {
		return
	}
	s.editing = true
	s.hasEditOrigin = true
	s.editOrigin = hostValue
}

// ValidateDraft updates Fault from the current Draft without committing to the
// host value. Empty or whitespace-only drafts temporarily clear Fault until
// blur or submit restores the last accepted value.
func (s *NumberState) ValidateDraft() {
	trimmed := strings.TrimSpace(s.Draft)
	if trimmed == "" {
		s.fault = FaultNone
		return
	}
	v, buf, f := parseExactDecimalInto(&s.parseTmp, s.parseBuf, trimmed, s.scale)
	s.parseBuf = buf
	if f == FaultNone {
		f = s.rangeFault(v)
	}
	s.fault = f
}

// StepButton applies one stepper button press in direction (-1 or +1),
// refreshing any host override first and skipping no-op presses at a limit.
func (s *NumberState) StepButton(hostValue string, direction int64) (string, bool) {
	s.RefreshHost(hostValue)
	if s.AtLimit(direction) {
		return hostValue, false
	}
	return s.addSteps(hostValue, direction, false)
}

// CommitValidDraftForStep refreshes hostValue and, when unchanged and useDraft
// is true, commits an in-range typed draft before applying an arrow step.
// Callers must propagate any returned change to the host and invoke OnChange
// before calling StepAfterDraft with the live host value.
func (s *NumberState) CommitValidDraftForStep(hostValue string, useDraft bool) (string, bool) {
	if s.RefreshHost(hostValue) || !useDraft {
		return hostValue, false
	}
	v, buf, f := parseExactDecimalInto(&s.parseTmp, s.parseBuf, s.Draft, s.scale)
	s.parseBuf = buf
	if f == FaultNone && s.rangeFault(v) == FaultNone {
		return s.commit(hostValue, v, true)
	}
	return hostValue, false
}

// StepAfterDraft refreshes any host mutation performed during an intermediate
// draft callback and applies mult step units.
func (s *NumberState) StepAfterDraft(hostValue string, mult int64, keepEditing bool) (string, bool) {
	// The caller can assign a different value in the draft callback.
	s.RefreshHost(hostValue)
	return s.addSteps(hostValue, mult, keepEditing)
}

func (s *NumberState) enterEdit(hostValue string) {
	s.resetScrub()
	s.editing = true
	s.hasEditOrigin = true
	s.editOrigin = hostValue
	s.Draft = s.Canonical()
	s.pendingFocusEditor = true
}

// CancelEdit aborts active editing, restoring the pre-edit origin unless the
// host already superseded the bound value.
func (s *NumberState) CancelEdit(hostValue string) (string, bool) {
	if s.RefreshHost(hostValue) {
		return hostValue, false
	}
	origin := s.Canonical()
	if s.hasEditOrigin {
		origin = s.editOrigin
	}
	changed := hostValue != origin
	s.AdoptHost(origin)
	s.pendingFocusDisplay = true
	return origin, changed
}

// FinishEdit validates and commits Draft on submit or blur. Empty drafts
// restore hostValue (keeping focus on the editor if hostValue itself is
// invalid). When clamp is true, out-of-range valid numbers clamp into bounds.
func (s *NumberState) FinishEdit(hostValue string, restoreFocus, clamp bool) (string, bool) {
	if s.RefreshHost(hostValue) {
		return hostValue, false
	}
	trimmed := strings.TrimSpace(s.Draft)
	if trimmed == "" {
		s.AdoptHost(hostValue)
		if s.fault != FaultNone {
			s.pendingFocusEditor = restoreFocus
			return hostValue, false
		}
		s.pendingFocusDisplay = restoreFocus
		return hostValue, false
	}
	v, buf, f := parseExactDecimalInto(&s.parseTmp, s.parseBuf, trimmed, s.scale)
	s.parseBuf = buf
	if f == FaultNone && !clamp {
		f = s.rangeFault(v)
	}
	if f != FaultNone {
		s.fault = f
		return hostValue, false
	}
	next, changed := s.commit(hostValue, v, false)
	s.pendingFocusDisplay = restoreFocus
	return next, changed
}

// AcceptDisplayEvent validates and queues an input event received on the
// resting display slot before the host rebuilds.
func (s *NumberState) AcceptDisplayEvent(ev DisplayEvent) bool {
	switch ev.Kind {
	case DisplayPointerDown, DisplayPointerMove, DisplayPointerUp:
	case DisplayKeyHome:
		if ev.Shift || !s.hasMin {
			return false
		}
	case DisplayKeyEnd:
		if ev.Shift || !s.hasMax {
			return false
		}
	case DisplayKeyUp, DisplayKeyDown:
	case DisplayKeyPageUp, DisplayKeyPageDown, DisplayKeyEnter, DisplayKeySpace:
		if ev.Shift {
			return false
		}
	default:
		return false
	}
	s.displayEvents = append(s.displayEvents, ev)
	return true
}

// hasDisplayEvents reports whether any resting display events await dispatch.
func (s *NumberState) hasDisplayEvents() bool {
	return len(s.displayEvents) > 0
}

// ClearDisplayEvents discards queued display events and shrinks oversized
// backing capacity.
func (s *NumberState) ClearDisplayEvents() {
	if cap(s.displayEvents) > maxDisplayEventCap {
		s.displayEvents = nil
	} else {
		s.displayEvents = s.displayEvents[:0]
	}
	if cap(s.drainEvents) > maxDisplayEventCap {
		s.drainEvents = nil
	} else {
		s.drainEvents = s.drainEvents[:0]
	}
}

// takeDisplayEvents swaps queued display events into a reusable drain buffer
// and returns the slice for sequential application, avoiding per-frame slice
// allocations in steady state. Call releaseDrainedDisplayEvents once consumed.
func (s *NumberState) takeDisplayEvents() []DisplayEvent {
	if len(s.displayEvents) == 0 {
		return nil
	}
	s.drainEvents = append(s.drainEvents[:0], s.displayEvents...)
	if cap(s.displayEvents) > maxDisplayEventCap {
		s.displayEvents = nil
	} else {
		s.displayEvents = s.displayEvents[:0]
	}
	return s.drainEvents
}

// releaseDrainedDisplayEvents resets the drain buffer after consumption and
// releases oversized backing arrays so bursts do not hold high-water memory.
func (s *NumberState) releaseDrainedDisplayEvents() {
	if cap(s.drainEvents) > maxDisplayEventCap {
		s.drainEvents = nil
	} else {
		s.drainEvents = s.drainEvents[:0]
	}
}

// ApplyDisplayEvent processes one queued display slot event against live
// hostValue, returning the resulting host string and whether it changed.
func (s *NumberState) ApplyDisplayEvent(hostValue string, ev DisplayEvent, scrub bool) (string, bool) {
	s.RefreshHost(hostValue)
	switch ev.Kind {
	case DisplayPointerDown:
		s.scrubbing = true
		s.scrubMoved = false
		s.scrubStartX = ev.X
		if s.hasVal {
			s.scrubBaseVal.Set(&s.val)
		} else {
			s.scrubBaseVal.SetInt64(0)
		}
		s.hasScrubBase = true
	case DisplayPointerMove:
		if s.scrubbing && s.hasScrubBase && scrub {
			return s.scrubTo(hostValue, ev.X, ev.Shift)
		}
	case DisplayPointerUp:
		edit := s.scrubbing && !s.scrubMoved && !ev.Canceled
		s.resetScrub()
		if edit {
			s.enterEdit(hostValue)
		}
	case DisplayKeyUp, DisplayKeyDown, DisplayKeyPageUp, DisplayKeyPageDown:
		mult := int64(1)
		if ev.Kind == DisplayKeyPageUp || ev.Kind == DisplayKeyPageDown || ev.Shift {
			mult = 10
		}
		if ev.Kind == DisplayKeyDown || ev.Kind == DisplayKeyPageDown {
			mult = -mult
		}
		return s.addSteps(hostValue, mult, false)
	case DisplayKeyHome:
		if s.hasMin {
			return s.commit(hostValue, &s.minVal, false)
		}
	case DisplayKeyEnd:
		if s.hasMax {
			return s.commit(hostValue, &s.maxVal, false)
		}
	case DisplayKeyEnter, DisplayKeySpace:
		s.enterEdit(hostValue)
	}
	return hostValue, false
}

func (s *NumberState) scrubTo(hostValue string, x float32, shift bool) (string, bool) {
	// Subtract in float32 before converting to float64 to preserve exact
	// float32 deadzone rounding and opposite-sign MaxFloat32 overflow behavior.
	dx := float64(x - s.scrubStartX)
	if !kernelbase.IsFinite64(dx) || (!s.scrubMoved && math.Abs(dx) < scrubDeadzonePx) {
		return hostValue, false
	}
	s.scrubMoved = true
	steps := int64(min(maxScrubSteps, max(-maxScrubSteps, math.Round(dx/scrubPixelsPerStep))))
	if shift {
		steps *= 10
	}
	s.deltaTmp.SetInt64(steps)
	s.calcTmp.Mul(&s.unitVal, &s.deltaTmp)
	s.calcTmp.Add(&s.scrubBaseVal, &s.calcTmp)
	return s.commit(hostValue, &s.calcTmp, false)
}

// ApplyDecimalDraft validates and live-commits Draft for DecimalInput while
// preserving the user's unformatted typed Draft string until blur.
func (s *NumberState) ApplyDecimalDraft(hostValue string) (string, bool) {
	trimmed := strings.TrimSpace(s.Draft)
	if trimmed == "" {
		s.fault = FaultNone
		return hostValue, false
	}
	v, buf, f := parseExactDecimalInto(&s.parseTmp, s.parseBuf, trimmed, s.scale)
	s.parseBuf = buf
	if f == FaultNone {
		f = s.rangeFault(v)
	}
	if f != FaultNone {
		s.fault = f
		return hostValue, false
	}
	keepDraft := s.Draft
	s.clampInto(&s.calcTmp, v)
	formatted, fbuf := formatExactDecimalCached(s.fmtScratch, &s.calcTmp, s.scale, hostValue)
	s.fmtScratch = fbuf
	changed := formatted != hostValue
	s.adoptParsed(formatted, &s.calcTmp)
	if keepDraft != "" {
		s.Draft = keepDraft
	}
	return formatted, changed
}

// NormalizeDecimalOnBlur formats Draft back to Canonical when unfocused and
// valid, reporting whether Draft changed.
func (s *NumberState) NormalizeDecimalOnBlur() bool {
	if s.fault != FaultNone {
		return false
	}
	canonical := s.Canonical()
	if s.Draft == canonical {
		return false
	}
	s.Draft = canonical
	return true
}

// StepDecimal steps DecimalInput by sign unit(s) from the last accepted valid
// value (or 0 when none is held), clamping into bounds and replacing Draft
// with the canonical formatted result.
func (s *NumberState) StepDecimal(hostValue string, sign int64) (string, bool) {
	s.deltaTmp.SetInt64(sign)
	s.calcTmp.Mul(&s.unitVal, &s.deltaTmp)
	if s.hasVal {
		s.calcTmp.Add(&s.calcTmp, &s.val)
	}
	s.clampInto(&s.calcTmp, &s.calcTmp)
	formatted, fbuf := formatExactDecimalCached(s.fmtScratch, &s.calcTmp, s.scale, hostValue)
	s.fmtScratch = fbuf
	changed := formatted != hostValue
	s.adoptParsed(formatted, &s.calcTmp)
	return formatted, changed
}
