package tablecore

import (
	"math"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const (
	valueBarStaggerMaxRows      = 8
	valueBarMaxInferredDecimals = 9
	// Bound automatic inference and the amount of affix text copied per frame.
	maxReadoutBytes = 4096
	// A finite float64 needs at most 309 integer digits and 102 commas.
	maxNumberBytes = 309 + 102 + 1 + valueBarMaxInferredDecimals
)

// EntranceClock stores one origin per generation. The table owns retention
// across virtualized mounts. An unshared clock keeps only its current key.
type EntranceClock map[string]entranceGeneration

type entranceGeneration struct {
	startedAt time.Time
	settled   bool
}

// EntranceCellState tracks per-cell entrance generation, captured generation
// origin, and monotonic progress so backward clock steps or another cell's
// replay never rewind or stall an in-flight entrance.
type EntranceCellState struct {
	entranceKey string
	maxProgress float32
	startedAt   time.Time
	initialized bool
	hasStart    bool
	active      bool
}

// EntranceSampleInput configures one sample of a value-bar entrance clock.
// Callers supply the resolved entrance Duration and per-row Stagger step;
// nonpositive Duration settles immediately once any stagger delay elapses, and
// nonpositive Stagger disables per-row staggering.
type EntranceSampleInput struct {
	RowIndex      int
	EntranceKey   string
	Duration      time.Duration
	Stagger       time.Duration
	ReduceMotion  bool
	WindowInstant bool
}

// SampleEntrance evaluates the eased entrance progress in [0, 1] and any
// remaining stagger delay for one cell against clock at time now.
//
// When shared is true, the first host establishes the generation origin even if
// it opts out via local ReduceMotion; subsequent unchanged or locally reduced
// hosts never restart peers. WindowInstant (and local ReduceMotion on an
// unshared cell clock) immediately settles the clock for the active generation.
func SampleEntrance(clock *EntranceClock, shared bool, cell *EntranceCellState, now time.Time, in EntranceSampleInput) (progress float32, delay time.Duration) {
	key := in.EntranceKey
	if cell != nil {
		if !cell.initialized || cell.entranceKey != key {
			*cell = EntranceCellState{initialized: true, entranceKey: key}
		} else if cell.maxProgress >= 1 && !in.WindowInstant {
			return 1, 0
		}
	}

	var gen entranceGeneration
	if clock != nil {
		if *clock == nil {
			*clock = make(EntranceClock)
		}
		var ok bool
		gen, ok = (*clock)[key]
		if !ok {
			if !shared {
				clear(*clock)
			}
			gen.startedAt = now
			(*clock)[key] = gen
		}
		if in.WindowInstant || (!shared && in.ReduceMotion) {
			gen = entranceGeneration{settled: true}
			for k := range *clock {
				(*clock)[k] = gen
			}
		}
	}

	if in.WindowInstant || in.ReduceMotion || clock == nil || gen.settled {
		if cell != nil {
			cell.maxProgress = 1
		}
		return 1, 0
	}

	origin := gen.startedAt
	if cell != nil {
		if cell.hasStart {
			origin = cell.startedAt
		} else {
			cell.startedAt = origin
			cell.hasStart = true
		}
	}

	stagger := valueBarEntranceDelay(in.RowIndex, in.Stagger)
	elapsed := max(0, now.Sub(origin))
	if elapsed < stagger {
		if cell == nil || !cell.active {
			delay = stagger - elapsed
		}
	} else if active := elapsed - stagger; in.Duration > 0 && active < in.Duration {
		u := float32(float64(active) / float64(in.Duration))
		progress = kernelbase.Clamp01(ValueBarEase(u))
	} else {
		progress = 1
	}

	if cell != nil {
		cell.active = delay == 0
		progress = max(progress, cell.maxProgress)
		if progress >= 1 {
			progress = 1
		}
		cell.maxProgress = progress
	}
	if progress >= 1 {
		return 1, 0
	}
	return progress, delay
}

func valueBarEntranceDelay(rowIndex int, stagger time.Duration) time.Duration {
	if rowIndex <= 0 || stagger <= 0 {
		return 0
	}
	n := time.Duration(min(rowIndex, valueBarStaggerMaxRows))
	if stagger > math.MaxInt64/n {
		return math.MaxInt64
	}
	return n * stagger
}

// NumberTemplate caches a validated numeric span within a formatted readout
// string so repeated entrance frames format without re-scanning or re-parsing.
type NumberTemplate struct {
	spec  numberTemplateSpec
	text  string
	value float64
	last  string
}

// ParseValueBarNumberTemplate validates whether text contains a single
// unambiguous nonnegative decimal span matching value. Callers may cache the
// returned template (and ok=false results) across frames keyed by (text, value).
func ParseValueBarNumberTemplate(text string, value float64) (NumberTemplate, bool) {
	if !kernelbase.IsFinite64(value) || value < 0 {
		return NumberTemplate{}, false
	}
	spec, ok := parseNumberTemplate(text, value)
	if !ok {
		return NumberTemplate{}, false
	}
	return NumberTemplate{spec: spec, text: text, value: value, last: text}, true
}

// Format formats value*Clamp01(progress) into the cached template span.
// Use the original text and value. The template retains the last readout
// for reuse by consecutive frames of the same cell.
func (t *NumberTemplate) Format(text string, value float64, progress float32) string {
	if t.text != text || t.value != value || t.spec.end == 0 {
		return text
	}
	p := kernelbase.Clamp01(progress)
	current := value * float64(p)
	if !kernelbase.IsFinite64(current) || current <= 0 {
		current = 0
	}
	t.last = t.spec.render(text, current, t.last)
	return t.last
}

// FormatValueBarEntranceText formats an intermediate numeric readout during
// entrance count-up and reports whether the cell actively animates its text
// (including frames where rounding yields the same string).
func FormatValueBarEntranceText(text string, value float64, progress float32, formatValue func(float64) string) (display string, animates bool) {
	if !kernelbase.IsFinite64(value) || value < 0 {
		return text, false
	}
	p := kernelbase.Clamp01(progress)
	current := value * float64(p)
	if !kernelbase.IsFinite64(current) || current <= 0 {
		current = 0
	}
	if formatValue != nil {
		return formatValue(current), true
	}
	if spec, ok := parseNumberTemplate(text, value); ok {
		return spec.format(text, current), true
	}
	return text, false
}

// FormatValueBarScaleText formats scale using the same unambiguous numeric
// template detected in text when scale exceeds value and stays within bounded
// decimal range, so trailing readout columns reserve stable width for the
// column's maximum reading even across virtualized scrolling or standalone use.
func FormatValueBarScaleText(text string, value, scale float64) (string, bool) {
	const maxProjectedScale = 1e15
	if !kernelbase.IsFinite64(value) || value < 0 || !kernelbase.IsFinite64(scale) || !(scale > value) || scale >= maxProjectedScale {
		return "", false
	}
	spec, ok := parseNumberTemplateValue(text, value, true)
	if !ok {
		return "", false
	}
	return spec.format(text, scale), true
}

type numberTemplateSpec struct {
	start    int
	end      int
	decimals int
	hasComma bool
}

// parseNumberTemplate parses a single unambiguous nonnegative decimal readout
// from template and checks that its parsed numeric magnitude matches target.
// Ambiguous inputs (rescaled units such as "12.3%" for 0.123, European decimal
// commas such as "12,3 h", zero-padded integers such as "0012.3", scientific
// notation, multiple numeric spans, or excessive fractional precision) are
// rejected so callers fall back to Text verbatim unless FormatValue is set.
func parseNumberTemplate(template string, target float64) (numberTemplateSpec, bool) {
	return parseNumberTemplateValue(template, target, false)
}

func parseNumberTemplateValue(template string, target float64, allowZero bool) (numberTemplateSpec, bool) {
	if len(template) > maxReadoutBytes || template == "" || !kernelbase.IsFinite64(target) || target < 0 || (!allowZero && target == 0) {
		return numberTemplateSpec{}, false
	}
	start := -1
	end := -1
	for i, ch := range template {
		if ch >= utf8.RuneSelf && unicode.IsNumber(ch) {
			return numberTemplateSpec{}, false
		}
		if ch >= '0' && ch <= '9' {
			if start < 0 {
				start = i
			}
			end = i + 1
			continue
		}
		if start >= 0 {
			if (ch == '.' || ch == ',') && i+1 < len(template) && template[i+1] >= '0' && template[i+1] <= '9' {
				end = i + 1
				continue
			}
			break
		}
	}
	if start < 0 {
		return numberTemplateSpec{}, false
	}
	// Reject adjacent sign or separator characters before/after the span.
	if start > 0 {
		prev, size := utf8.DecodeLastRuneInString(template[:start])
		if isTemplateSignRune(prev) || prev == '.' || prev == ',' {
			return numberTemplateSpec{}, false
		}
		if unicode.Is(unicode.Sc, prev) && start > size {
			beforeCurr, _ := utf8.DecodeLastRuneInString(template[:start-size])
			if isTemplateSignRune(beforeCurr) {
				return numberTemplateSpec{}, false
			}
		}
	}
	if end < len(template) {
		next, size := utf8.DecodeRuneInString(template[end:])
		if isTemplateSignRune(next) || next == '.' || next == ',' {
			return numberTemplateSpec{}, false
		}
		if (next == 'e' || next == 'E') && end+size < len(template) {
			afterE, _ := utf8.DecodeRuneInString(template[end+size:])
			if isTemplateSignRune(afterE) || (afterE >= '0' && afterE <= '9') {
				return numberTemplateSpec{}, false
			}
		}
	}
	// Reject templates with additional disjoint numeric spans (e.g. "12:30", "1.2e5").
	for _, r := range template[end:] {
		if unicode.IsNumber(r) {
			return numberTemplateSpec{}, false
		}
	}

	token := template[start:end]
	if len(token) > maxNumberBytes {
		return numberTemplateSpec{}, false
	}
	_, fraction, _ := strings.Cut(token, ".")
	if len(fraction) > valueBarMaxInferredDecimals {
		return numberTemplateSpec{}, false
	}
	spec := numberTemplateSpec{start: start, end: end, decimals: len(fraction), hasComma: strings.Contains(token, ",")}
	// Exact reproduction validates grouping, precision and rounding together.
	var buf [maxNumberBytes]byte
	if token != string(spec.number(buf[:0], target)) {
		return numberTemplateSpec{}, false
	}
	return spec, true
}

func isTemplateSignRune(r rune) bool {
	switch r {
	case '-', '+', '\u2212', '\uFF0D', '\uFF0B', '\u00B1', '\u2012', '\u2013':
		return true
	default:
		return false
	}
}

func (s numberTemplateSpec) format(template string, current float64) string {
	return s.render(template, current, "")
}

func (s numberTemplateSpec) render(template string, current float64, last string) string {
	if s.start < 0 || s.end <= s.start || s.end > len(template) {
		return template
	}
	var buf [maxNumberBytes]byte
	number := s.number(buf[:0], current)
	if len(last) == len(template)-(s.end-s.start)+len(number) && last[s.start:s.start+len(number)] == string(number) {
		return last
	}
	return template[:s.start] + string(number) + template[s.end:]
}

func (s numberTemplateSpec) number(dst []byte, current float64) []byte {
	decimals := min(max(s.decimals, 0), valueBarMaxInferredDecimals)
	if !kernelbase.IsFinite64(current) || current <= 0 {
		current = 0
	}
	number := strconv.AppendFloat(dst, current, 'f', decimals, 64)
	if !s.hasComma {
		return number
	}
	digits := len(number)
	if decimals > 0 {
		digits -= 1 + decimals
	}
	commas := (digits - 1) / 3
	if commas == 0 {
		return number
	}
	// Insert groups from right to left without overwriting unread digits.
	out := number[:len(number)+commas]
	copy(out[digits+commas:], number[digits:])
	for commas > 0 {
		copy(out[digits+commas-3:], number[digits-3:digits])
		digits -= 3
		commas--
		out[digits+commas] = ','
	}
	return out
}
