package catalogref

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// MatchCompound checks a whitespace-delimited term after whole-term matching
// fails. A term must contain a run of at least three Han characters and at
// least one matching Han pair. Each significant Han character must belong to
// a matching adjacent pair. Pairs may overlap and may occur in different
// fields. Non-Han parts must match intact.
func MatchCompound(term string, contains func(string) bool) bool {
	if len(term) < 9 { // Three Han characters occupy at least nine bytes.
		return false
	}
	start, prev, run := 0, 0, 0
	var covered, compound, matched bool
	var last rune
	for i, r := range term {
		if !unicode.Is(unicode.Han, r) {
			if run > 0 {
				if !covered && !connector(last) {
					return false
				}
				start, run = i, 0
			}
			continue
		}
		if run == 0 {
			if i > start && !contains(term[start:i]) {
				return false
			}
			covered = false
		} else {
			pair := contains(term[prev : i+utf8.RuneLen(r)])
			if !covered && !pair && !connector(last) {
				return false
			}
			covered = pair
			matched = matched || pair
		}
		run++
		compound = compound || run >= 3
		prev, last = i, r
	}
	if !compound || !matched {
		return false
	}
	if run == 0 {
		return contains(term[start:])
	}
	return covered || connector(last)
}

func connector(r rune) bool {
	return strings.ContainsRune("的与和及带可", r)
}
