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
)

// EntranceClock stores the generation origin shared across cells in one table
// (or owned by a standalone cell when outside a keyed Table).
type EntranceClock struct {
	initialized bool
	settled     bool
	entranceKey string
	startedAt   time.Time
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
	newGeneration := true
	if cell != nil {
		newGeneration = !cell.initialized || cell.entranceKey != in.EntranceKey
		if newGeneration {
			*cell = EntranceCellState{initialized: true, entranceKey: in.EntranceKey}
		} else if cell.maxProgress >= 1 && !in.WindowInstant {
			return 1, 0
		}
	}

	if clock != nil {
		snapClock := in.WindowInstant || (!shared && in.ReduceMotion)
		// The first host establishes the origin even if it opts out. After
		// that, an unchanged or locally reduced host cannot restart its peers.
		if !clock.initialized || (newGeneration && (snapClock || !in.ReduceMotion) && clock.entranceKey != in.EntranceKey) {
			*clock = EntranceClock{initialized: true, entranceKey: in.EntranceKey, startedAt: now}
		}
		if snapClock {
			clock.settled = true
			clock.startedAt = time.Time{}
		}
	}

	if in.WindowInstant || in.ReduceMotion || clock == nil || clock.settled {
		if cell != nil {
			cell.maxProgress = 1
		}
		return 1, 0
	}

	origin := clock.startedAt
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
		delay = stagger - elapsed
	} else if active := elapsed - stagger; in.Duration > 0 && active < in.Duration {
		u := float32(float64(active) / float64(in.Duration))
		progress = kernelbase.Clamp01(ValueBarEase(u))
	} else {
		progress = 1
	}

	if cell != nil {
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
	spec numberTemplateSpec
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
	return NumberTemplate{spec: spec}, true
}

// Format formats value*Clamp01(progress) into the cached template span.
func (t NumberTemplate) Format(text string, value float64, progress float32) string {
	p := kernelbase.Clamp01(progress)
	current := value * float64(p)
	if !kernelbase.IsFinite64(current) || current <= 0 {
		current = 0
	}
	return t.spec.format(text, current)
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
	if template == "" || !kernelbase.IsFinite64(target) || target < 0 || (!allowZero && target == 0) {
		return numberTemplateSpec{}, false
	}
	start := -1
	end := -1
	for i := 0; i < len(template); i++ {
		ch := template[i]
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
	for i := end; i < len(template); i++ {
		if template[i] >= '0' && template[i] <= '9' {
			return numberTemplateSpec{}, false
		}
	}

	token := template[start:end]
	intPart, fracPart, hasDot := strings.Cut(token, ".")
	if intPart == "" {
		return numberTemplateSpec{}, false
	}
	decimals := 0
	if hasDot {
		if len(fracPart) == 0 || len(fracPart) > valueBarMaxInferredDecimals {
			return numberTemplateSpec{}, false
		}
		for i := 0; i < len(fracPart); i++ {
			if fracPart[i] < '0' || fracPart[i] > '9' {
				return numberTemplateSpec{}, false
			}
		}
		decimals = len(fracPart)
	}

	if len(intPart) > 1 && intPart[0] == '0' {
		return numberTemplateSpec{}, false
	}
	comma := strings.IndexByte(intPart, ',')
	var parsed float64
	var err error
	if comma >= 0 {
		if comma > 3 {
			return numberTemplateSpec{}, false
		}
		// A finite float64 has at most 309 integer digits. Strip grouping
		// into stack scratch and let ParseFloat round the complete decimal once.
		const maxIntegerDigits = 309
		var buf [maxIntegerDigits + 1 + valueBarMaxInferredDecimals]byte
		clean := append(buf[:0], intPart[:comma]...)
		rest := intPart[comma+1:]
		for {
			nextComma := strings.IndexByte(rest, ',')
			group := rest
			if nextComma >= 0 {
				group = rest[:nextComma]
			}
			if len(group) != 3 || len(clean)+3 > maxIntegerDigits {
				return numberTemplateSpec{}, false
			}
			clean = append(clean, group...)
			if nextComma < 0 {
				break
			}
			rest = rest[nextComma+1:]
		}
		clean = append(clean, token[len(intPart):]...)
		parsed, err = strconv.ParseFloat(string(clean), 64)
	} else {
		parsed, err = strconv.ParseFloat(token, 64)
	}
	if err != nil || !kernelbase.IsFinite64(parsed) {
		return numberTemplateSpec{}, false
	}
	// Ensure the displayed numeral represents target on the same unit scale.
	step := math.Pow10(-decimals)
	absTarget := math.Abs(target)
	ulp := math.Nextafter(absTarget, math.Inf(1)) - absTarget
	if ulp >= step {
		if parsed != target {
			return numberTemplateSpec{}, false
		}
	} else {
		tol := 0.5*step + 0.5*ulp + 1e-12*step
		if math.Abs(parsed-target) > tol {
			return numberTemplateSpec{}, false
		}
	}

	return numberTemplateSpec{
		start:    start,
		end:      end,
		decimals: decimals,
		hasComma: comma >= 0,
	}, true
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
	if s.start < 0 || s.end < s.start || s.end > len(template) {
		return template
	}
	decimals := s.decimals
	if decimals < 0 {
		decimals = 0
	} else if decimals > valueBarMaxInferredDecimals {
		decimals = valueBarMaxInferredDecimals
	}
	if !kernelbase.IsFinite64(current) || current <= 0 {
		current = 0
	}
	var buf [64]byte
	number := strconv.AppendFloat(buf[:0], current, 'f', decimals, 64)
	integerDigits := len(number)
	if decimals > 0 {
		integerDigits -= 1 + decimals
	}
	if !s.hasComma || integerDigits <= 3 {
		return template[:s.start] + string(number) + template[s.end:]
	}

	var b strings.Builder
	b.Grow(s.start + len(number) + (integerDigits-1)/3 + len(template[s.end:]))
	b.WriteString(template[:s.start])
	first := (integerDigits-1)%3 + 1
	b.Write(number[:first])
	for i := first; i < integerDigits; i += 3 {
		b.WriteByte(',')
		b.Write(number[i : i+3])
	}
	b.Write(number[integerDigits:])
	b.WriteString(template[s.end:])
	return b.String()
}
