package inputcore

import (
	"cmp"
	"math"
	"math/big"
	"strconv"
	"strings"
)

const (
	// maxDecimalScratchCap is the threshold above which reusable decimal
	// scratch buffers are shrunk back down after handling a very large number.
	maxDecimalScratchCap = 256
)

// NumberFault classifies validation failures on exact-decimal numeric text.
type NumberFault uint8

const (
	// FaultNone reports a valid, in-range exact decimal (or empty draft).
	FaultNone NumberFault = iota
	// FaultInvalid reports syntax that cannot be parsed as a decimal number.
	FaultInvalid
	// FaultTooExact reports non-zero fractional digits beyond the step's scale.
	FaultTooExact
	// FaultBelow reports a valid decimal strictly less than the configured minimum.
	FaultBelow
	// FaultAbove reports a valid decimal strictly greater than the configured maximum.
	FaultAbove
)

// decimalParts references validated digits in the original text. The whole
// part has no leading zeros but can still contain grouping separators.
type decimalParts struct {
	whole, frac string
	neg         bool
}

func scanDecimal(raw string, scale int) (decimalParts, NumberFault) {
	if scale < 0 {
		return decimalParts{}, FaultInvalid
	}
	s := strings.TrimSpace(raw)
	if len(s) == 0 {
		return decimalParts{}, FaultInvalid
	}
	neg := s[0] == '-'
	if neg || s[0] == '+' {
		s = s[1:]
	}
	whole, frac, _ := strings.Cut(s, ".")
	if whole == "" && frac == "" {
		return decimalParts{}, FaultInvalid
	}

	// Validate whole part (including optional strict 3-digit comma grouping)
	// without allocating temporary slices or strings.
	hasComma := strings.IndexByte(whole, ',') >= 0
	if hasComma {
		groupIdx := 0
		groupLen := 0
		for i := 0; i < len(whole); i++ {
			b := whole[i]
			if b == ',' {
				if groupLen == 0 || groupLen > 3 || (groupIdx > 0 && groupLen != 3) {
					return decimalParts{}, FaultInvalid
				}
				groupIdx++
				groupLen = 0
				continue
			}
			if b < '0' || b > '9' {
				return decimalParts{}, FaultInvalid
			}
			groupLen++
		}
		if groupLen == 0 || groupLen > 3 || (groupIdx > 0 && groupLen != 3) {
			return decimalParts{}, FaultInvalid
		}
	} else {
		for i := 0; i < len(whole); i++ {
			b := whole[i]
			if b < '0' || b > '9' {
				return decimalParts{}, FaultInvalid
			}
		}
	}

	// Validate all fractional characters before checking excess precision so
	// inputs like "1.23abc" classify as FaultInvalid rather than FaultTooExact.
	for i := 0; i < len(frac); i++ {
		b := frac[i]
		if b < '0' || b > '9' {
			return decimalParts{}, FaultInvalid
		}
	}
	if len(frac) > scale {
		for i := scale; i < len(frac); i++ {
			if frac[i] != '0' {
				return decimalParts{}, FaultTooExact
			}
		}
		frac = frac[:scale]
	}

	whole = strings.TrimLeft(whole, "0,")
	if whole == "" {
		whole = "0"
		neg = neg && strings.Trim(frac, "0") != ""
	}
	return decimalParts{whole: whole, frac: frac, neg: neg}, FaultNone
}

// compare compares d with a canonical bound, ignoring grouping and implicit
// fractional padding. Both operands have already passed the syntax checks.
func (d decimalParts) compare(bound string) int {
	other, neg := strings.CutPrefix(bound, "-")
	if d.neg != neg {
		if d.neg {
			return -1
		}
		return 1
	}
	whole, frac, _ := strings.Cut(other, ".")
	digits := len(d.whole) - strings.Count(d.whole, ",")
	order := cmp.Compare(digits, len(whole))
	if order == 0 {
		j := 0
		for i := range len(d.whole) {
			if d.whole[i] == ',' {
				continue
			}
			order = cmp.Compare(d.whole[i], whole[j])
			if order != 0 {
				break
			}
			j++
		}
	}
	if order == 0 {
		order = strings.Compare(strings.TrimRight(d.frac, "0"), strings.TrimRight(frac, "0"))
	}
	if d.neg {
		return -order
	}
	return order
}

func (d decimalParts) canonical(raw string, scale int) string {
	commas := strings.Count(d.whole, ",")
	n := len(d.whole) - commas
	if d.neg {
		n++
	}
	if scale > 0 {
		n += 1 + scale
	}
	unsigned, negative := strings.CutPrefix(raw, "-")
	if commas == 0 && len(raw) == n && len(d.frac) == scale && negative == d.neg && strings.HasPrefix(unsigned, d.whole) {
		return raw
	}
	var out strings.Builder
	out.Grow(n)
	if d.neg {
		out.WriteByte('-')
	}
	for i := range len(d.whole) {
		if d.whole[i] != ',' {
			out.WriteByte(d.whole[i])
		}
	}
	if scale > 0 {
		out.WriteByte('.')
		out.WriteString(d.frac)
		for i := len(d.frac); i < scale; i++ {
			out.WriteByte('0')
		}
	}
	return out.String()
}

// parseExactDecimalInto parses raw as an exact base-10 decimal scaled by
// 10^scale into dst, reusing scratch for >18-digit arbitrary-precision inputs.
// Negative zero canonicalizes to 0. Scientific notation (such as "1e999999"),
// non-ASCII digits, and malformed thousands separators fail cleanly with
// FaultInvalid at byte scan without large allocations.
func parseExactDecimalInto(dst *big.Int, scratch []byte, raw string, scale int) (*big.Int, []byte, NumberFault) {
	d, fault := scanDecimal(raw, scale)
	if fault != FaultNone {
		return nil, shrinkByteScratch(scratch[:0]), fault
	}
	whole, frac, neg := d.whole, d.frac, d.neg
	// Count significant digits (excluding commas and leading zeros) to decide
	// whether the scaled integer fits in int64 with zero heap allocations.
	padZeros := scale - len(frac)
	sigDigits, seenNonZero := countSignificantDecimalDigits(whole, frac, padZeros)

	if dst == nil {
		dst = new(big.Int)
	}
	if !seenNonZero {
		// Canonicalize -0 and -0.00 to exact zero.
		dst.SetInt64(0)
		return dst, shrinkByteScratch(scratch[:0]), FaultNone
	}
	if sigDigits <= 18 {
		var n int64
		for _, part := range [2]string{whole, frac} {
			for i := range len(part) {
				b := part[i]
				if b == ',' {
					continue
				}
				n = n*10 + int64(b-'0')
			}
		}
		for range padZeros {
			n *= 10
		}
		if neg {
			n = -n
		}
		dst.SetInt64(n)
		return dst, shrinkByteScratch(scratch[:0]), FaultNone
	}

	// Arbitrary-precision path (>18 significant digits).
	scratch = appendSignificantDecimalDigits(scratch[:0], whole, frac, sigDigits, padZeros)
	if _, ok := dst.SetString(string(scratch), 10); !ok {
		return nil, shrinkByteScratch(scratch), FaultInvalid
	}
	if neg {
		dst.Neg(dst)
	}
	return dst, shrinkByteScratch(scratch), FaultNone
}

func countSignificantDecimalDigits(whole, frac string, padZeros int) (sigDigits int, seenNonZero bool) {
	for _, part := range [2]string{whole, frac} {
		for i := range len(part) {
			b := part[i]
			if b == ',' {
				continue
			}
			if !seenNonZero {
				if b == '0' {
					continue
				}
				seenNonZero = true
			}
			sigDigits++
		}
	}
	if seenNonZero {
		sigDigits += padZeros
	}
	return sigDigits, seenNonZero
}

func appendSignificantDecimalDigits(dst []byte, whole, frac string, sigDigits, padZeros int) []byte {
	if cap(dst) < sigDigits {
		dst = make([]byte, 0, sigDigits)
	}
	started := false
	for _, part := range [2]string{whole, frac} {
		for i := range len(part) {
			b := part[i]
			if b == ',' {
				continue
			}
			if !started {
				if b == '0' {
					continue
				}
				started = true
			}
			dst = append(dst, b)
		}
	}
	for range padZeros {
		dst = append(dst, '0')
	}
	return dst
}

// formatExactDecimalBytes appends the canonical decimal representation of
// v * 10^-scale into dst and returns the resulting slice.
func formatExactDecimalBytes(dst []byte, v *big.Int, scale int) []byte {
	dst = dst[:0]
	if v == nil {
		return dst
	}
	if scale < 0 {
		scale = 0
	}
	var stackDigits [64]byte
	var raw []byte
	if v.IsInt64() {
		raw = strconv.AppendInt(stackDigits[:0], v.Int64(), 10)
	} else {
		raw = v.Append(stackDigits[:0], 10)
	}
	neg := len(raw) > 0 && raw[0] == '-'
	if neg {
		raw = raw[1:]
	}
	if scale == 0 {
		if neg {
			dst = append(dst, '-')
		}
		return append(dst, raw...)
	}
	if neg {
		dst = append(dst, '-')
	}
	if len(raw) <= scale {
		dst = append(dst, '0', '.')
		for range scale - len(raw) {
			dst = append(dst, '0')
		}
		return append(dst, raw...)
	}
	split := len(raw) - scale
	dst = append(dst, raw[:split]...)
	dst = append(dst, '.')
	return append(dst, raw[split:]...)
}

// formatExactDecimalCached formats v * 10^-scale, returning prev without
// allocating when the formatted bytes already equal prev.
func formatExactDecimalCached(scratch []byte, v *big.Int, scale int, prev string) (string, []byte) {
	scratch = formatExactDecimalBytes(scratch, v, scale)
	if len(scratch) == len(prev) && string(scratch) == prev {
		return prev, shrinkByteScratch(scratch)
	}
	out := string(scratch)
	return out, shrinkByteScratch(scratch)
}

func exactDecimalFloat(v *big.Int, scale int, formatted string) (float64, bool) {
	if v == nil {
		return math.NaN(), false
	}
	if scale == 0 && v.IsInt64() {
		f := float64(v.Int64())
		if f == 0 {
			f = 0
		}
		return f, true
	}
	return canonicalFloat(formatted)
}

func canonicalFloat(formatted string) (float64, bool) {
	// Avoid allocating a range error and a full copy of oversized integers.
	whole, _, _ := strings.Cut(strings.TrimPrefix(formatted, "-"), ".")
	if len(whole) > 309 {
		return math.NaN(), false
	}
	f, err := strconv.ParseFloat(formatted, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return math.NaN(), false
	}
	if f == 0 {
		// Normalize -0.0 to +0.0.
		f = 0
	}
	return f, true
}

func shrinkByteScratch(b []byte) []byte {
	if cap(b) > maxDecimalScratchCap {
		return nil
	}
	return b[:0]
}
