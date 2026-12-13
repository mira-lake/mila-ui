package kernelbase

import (
	"strconv"
	"strings"
)

const middleDotSep = " · "

var twoDigitStrings = [100]string{
	"00", "01", "02", "03", "04", "05", "06", "07", "08", "09",
	"10", "11", "12", "13", "14", "15", "16", "17", "18", "19",
	"20", "21", "22", "23", "24", "25", "26", "27", "28", "29",
	"30", "31", "32", "33", "34", "35", "36", "37", "38", "39",
	"40", "41", "42", "43", "44", "45", "46", "47", "48", "49",
	"50", "51", "52", "53", "54", "55", "56", "57", "58", "59",
	"60", "61", "62", "63", "64", "65", "66", "67", "68", "69",
	"70", "71", "72", "73", "74", "75", "76", "77", "78", "79",
	"80", "81", "82", "83", "84", "85", "86", "87", "88", "89",
	"90", "91", "92", "93", "94", "95", "96", "97", "98", "99",
}

// JoinPairMiddleDot joins two optional text segments with " · ", skipping empty
// segments without trimming caller whitespace.
func JoinPairMiddleDot(a, b string) string {
	if b == "" {
		return a
	}
	if a == "" {
		return b
	}
	return a + middleDotSep + b
}

// JoinMiddleDot joins all non-empty parts with " · " without trimming caller
// content. Returns "" when all parts are empty, and returns the sole non-empty
// part unchanged without allocating when only one part is non-empty.
func JoinMiddleDot(parts ...string) string {
	first := -1
	totalLen := 0
	count := 0
	for i, p := range parts {
		if p == "" {
			continue
		}
		if first < 0 {
			first = i
		}
		totalLen += len(p)
		count++
	}
	switch count {
	case 0:
		return ""
	case 1:
		return parts[first]
	}
	var b strings.Builder
	b.Grow(totalLen + (count-1)*len(middleDotSep))
	wrote := false
	for _, p := range parts[first:] {
		if p == "" {
			continue
		}
		if wrote {
			b.WriteString(middleDotSep)
		}
		b.WriteString(p)
		wrote = true
	}
	return b.String()
}

// FormatTwoDigits formats n as a zero-padded two-digit decimal string for
// values in [0, 99] without allocating, falling back to strconv.Itoa otherwise.
func FormatTwoDigits(n int) string {
	if n >= 0 && n < len(twoDigitStrings) {
		return twoDigitStrings[n]
	}
	return strconv.Itoa(n)
}
