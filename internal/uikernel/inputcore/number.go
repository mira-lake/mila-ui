package inputcore

import (
	"cmp"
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

	pendingFocusEditor  bool
	pendingFocusDisplay bool
	editorGeneration    uint64

	rollSeq      float64
	lastRollText string

	scrubbing    bool
	scrubMoved   bool
	scrubStartX  float32
	scrubBaseVal big.Int
	scrubOrigin  string

	// Reusable scratch buffers and temporaries keep steady-state operations
	// at zero heap allocations.
	parseTmp   big.Int
	calcTmp    big.Int
	deltaTmp   big.Int
	parseBuf   []byte
	fmtScratch []byte
}

func releaseLargeInt(v *big.Int) {
	if cap(v.Bits()) > maxDecimalScratchCap {
		*v = big.Int{}
	}
}

func (s *NumberState) resetScrub() {
	s.scrubbing = false
	s.scrubMoved = false
	s.scrubStartX = 0
	s.scrubOrigin = ""
	releaseLargeInt(&s.scrubBaseVal)
}

func (s *NumberState) retireSession() {
	s.editing = false
	s.hasEditOrigin = false
	s.editOrigin = ""
	s.pendingFocusEditor = false
	s.pendingFocusDisplay = false
	s.resetScrub()
}

// SyncLimits parses and caches minRaw, maxRaw, and stepRaw when they change.
// Empty stepRaw defaults to "1". Inverted finite bounds are swapped. Invalid
// step or over-precise/non-numeric bounds return an error without mutating
// previously accepted limits. Replacing limits retires active gestures and
// revalidates the last host value under the new scale and bounds.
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

	if strings.TrimSpace(minRaw) != "" {
		v, pbuf, bf := parseExactDecimalInto(&minV, s.parseBuf, minRaw, scale)
		s.parseBuf = pbuf
		if bf != FaultNone || v == nil {
			return false, errors.New("NumberInput bound " + strconv.Quote(minRaw) + " is not a decimal with at most the decimals of its step " + strconv.Quote(step))
		}
		hasMin = true
		minText, s.fmtScratch = formatExactDecimalCached(s.fmtScratch, &minV, scale, "")
		minF, minFinite = exactDecimalFloat(&minV, scale, minText)
	}

	if strings.TrimSpace(maxRaw) != "" {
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
		releaseLargeInt(&s.calcTmp)
		minF, maxF = maxF, minF
		minFinite, maxFinite = maxFinite, minFinite
		minText, maxText = maxText, minText
	}

	update := s.ready || s.editorGeneration != 0
	if s.scale != scale {
		s.lastRollText = ""
	}
	s.ready = true
	s.lo, s.hi, s.step = minRaw, maxRaw, step
	s.scale = scale
	releaseLargeInt(&s.unitVal)
	s.unitVal.Set(&unit)
	s.hasMin = hasMin
	releaseLargeInt(&s.minVal)
	s.minVal.Set(&minV)
	s.minF, s.minFinite, s.minText = minF, minFinite, minText
	s.hasMax = hasMax
	releaseLargeInt(&s.maxVal)
	s.maxVal.Set(&maxV)
	s.maxF, s.maxFinite, s.maxText = maxF, maxFinite, maxText
	if update {
		s.AdoptHost(s.shown)
	}
	return true, nil
}

func (s *NumberState) setCanonical(text string) {
	s.canonicalStr, s.Draft = text, text
	s.hasVal = true
	s.nowF, s.nowFinite = canonicalFloat(text)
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
	d, f := scanDecimal(raw, s.scale)
	if f != FaultNone {
		s.fault = f
		return
	}
	s.setCanonical(d.canonical(raw, s.scale))
	s.fault = s.rangeFault(d)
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

// Canonical returns the canonical formatted decimal for the current valid value,
// or the raw adopted host string when no valid value is held.
func (s *NumberState) Canonical() string {
	if s.hasVal {
		return s.canonicalStr
	}
	return s.shown
}

// Range returns finite accessibility range bounds (min, max, now) when the
// current value and both bounds are present and finite.
func (s *NumberState) Range() (minF, maxF, nowF float64, ok bool) {
	if s.nowFinite && s.minFinite && s.maxFinite {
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
		return s.hasMin && compareCanonical(s.canonicalStr, s.minText) <= 0
	}
	return s.hasMax && compareCanonical(s.canonicalStr, s.maxText) >= 0
}

// Both values have the same scale, so their widths order their magnitudes.
func compareCanonical(a, b string) int {
	if a == b {
		return 0
	}
	if a[0] == '-' && b[0] == '-' {
		a, b = b, a
	} else if a[0] == '-' {
		return -1
	} else if b[0] == '-' {
		return 1
	}
	if len(a) != len(b) {
		return cmp.Compare(len(a), len(b))
	}
	return strings.Compare(a, b)
}

// ResetRollBaseline forgets the previous display when digit rolling stops.
// The next active sample establishes a baseline without advancing the sequence.
func (s *NumberState) ResetRollBaseline() { s.lastRollText = "" }

// SyncRollSeq updates and returns the monotonic roll direction sequence used
// by numeric digit-rolling displays. Returns NaN when no valid value is held.
func (s *NumberState) SyncRollSeq() float64 {
	if !s.hasVal {
		s.lastRollText = ""
		return math.NaN()
	}
	if s.lastRollText != "" {
		s.rollSeq += float64(compareCanonical(s.canonicalStr, s.lastRollText))
	}
	s.lastRollText = s.canonicalStr
	return s.rollSeq
}

func (s *NumberState) rangeFault(d decimalParts) NumberFault {
	if s.hasMin && d.compare(s.minText) < 0 {
		return FaultBelow
	}
	if s.hasMax && d.compare(s.maxText) > 0 {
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
	s.clampInto(&s.calcTmp, v)
	formatted, buf := formatExactDecimalCached(s.fmtScratch, &s.calcTmp, s.scale, hostValue)
	s.fmtScratch = buf
	releaseLargeInt(&s.calcTmp)
	return s.commitText(hostValue, formatted, keepEditing)
}

func (s *NumberState) commitText(hostValue, formatted string, keepEditing bool) (string, bool) {
	changed := formatted != hostValue
	s.shown = formatted
	s.setCanonical(formatted)
	s.fault = FaultNone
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
		_, s.parseBuf, _ = parseExactDecimalInto(&s.parseTmp, s.parseBuf, s.canonicalStr, s.scale)
		s.calcTmp.Add(&s.calcTmp, &s.parseTmp)
		releaseLargeInt(&s.parseTmp)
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
	_, s.fault = s.scanDraft()
}

func (s *NumberState) scanDraft() (decimalParts, NumberFault) {
	if strings.TrimSpace(s.Draft) == "" {
		return decimalParts{}, FaultNone
	}
	d, f := scanDecimal(s.Draft, s.scale)
	if f == FaultNone {
		f = s.rangeFault(d)
	}
	return d, f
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
	if d, f := s.scanDraft(); f == FaultNone && d.whole != "" {
		return s.commitText(hostValue, d.canonical(s.Draft, s.scale), true)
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
	d, f := s.scanDraft()
	var text string
	switch {
	case f == FaultNone:
		text = d.canonical(s.Draft, s.scale)
	case clamp && f == FaultBelow:
		text = s.minText
	case clamp && f == FaultAbove:
		text = s.maxText
	default:
		s.fault = f
		return hostValue, false
	}
	next, changed := s.commitText(hostValue, text, false)
	s.pendingFocusDisplay = restoreFocus
	return next, changed
}

// AcceptDisplayEvent reports whether an input event received on the resting
// display slot should be handled under the current bounds.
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
	return true
}

// ApplyDisplayEvent processes one display slot event against live hostValue,
// returning the resulting host string and whether it changed.
func (s *NumberState) ApplyDisplayEvent(hostValue string, ev DisplayEvent, scrub bool) (string, bool) {
	s.RefreshHost(hostValue)
	switch ev.Kind {
	case DisplayPointerDown:
		s.scrubbing = true
		s.scrubMoved = false
		s.scrubStartX = ev.X
		s.scrubOrigin = s.canonicalStr
		s.scrubBaseVal.SetInt64(0)
	case DisplayPointerMove:
		if s.scrubbing && scrub {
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
	if !s.scrubMoved && s.scrubOrigin != "" {
		_, s.parseBuf, _ = parseExactDecimalInto(&s.scrubBaseVal, s.parseBuf, s.scrubOrigin, s.scale)
		s.scrubOrigin = ""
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
	d, f := s.scanDraft()
	s.fault = f
	if f != FaultNone || d.whole == "" {
		return hostValue, false
	}
	draft := s.Draft
	s.retireSession()
	s.editorGeneration++
	next, changed := s.commitText(hostValue, d.canonical(draft, s.scale), false)
	s.Draft = draft
	return next, changed
}

// NormalizeDecimalOnBlur formats Draft back to Canonical when unfocused and
// valid, restoring host validation for a blank draft. It reports any change.
func (s *NumberState) NormalizeDecimalOnBlur() bool {
	if s.fault != FaultNone {
		return false
	}
	if strings.TrimSpace(s.Draft) == "" && s.Draft != s.shown {
		before := s.Draft
		s.AdoptHost(s.shown)
		return before != s.Draft || s.fault != FaultNone
	}
	canonical := s.Canonical()
	if s.Draft == canonical {
		return false
	}
	s.Draft = canonical
	return true
}

// StepDecimal refreshes any host update first, then steps DecimalInput by sign
// unit(s) from the current valid value (or 0 when none is held), clamping into
// bounds. A blocked step preserves a valid draft and its native history.
func (s *NumberState) StepDecimal(hostValue string, sign int64) (string, bool) {
	s.RefreshHost(hostValue)
	s.retireSession()
	s.editorGeneration++
	if s.AtLimit(sign) && s.fault == FaultNone && strings.TrimSpace(s.Draft) != "" {
		return hostValue, false
	}
	return s.addSteps(hostValue, sign, false)
}
