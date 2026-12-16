package enveditor

import (
	"errors"

	"github.com/mira-lake/mila-ui/internal/uikernel/envcore"
)

// Pair is one string key/value assignment without presentation identity.
type Pair struct {
	// Key is the variable name in the assignment.
	Key string
	// Value is the literal string value assigned to Key.
	Value string
}

// Problem identifies an invalid assignment. Line and Column are one-based in
// imported text; Row is one-based in editor data. Zero means not applicable.
// Code is a stable machine-readable reason; Key never contains the value.
type Problem struct {
	// Line is the one-based line number in imported text, or zero when not applicable.
	Line int
	// Column is the one-based column number in imported text, or zero when not applicable.
	Column int
	// Row is the one-based row index in editor data, or zero when not applicable.
	Row int
	// Code is a stable machine-readable identifier describing the validation error.
	Code string
	// Key is the offending variable name when available; it never contains the value.
	Key string
}

// Error describes the location and reason without disclosing an assignment value.
func (p *Problem) Error() string {
	cp := envcore.Problem(*p)
	return cp.Error()
}

// ValidName reports whether key matches [A-Za-z_][A-Za-z0-9_]*. It is a .env
// rule, not a restriction on ordinary string key/value hosts.
func ValidName(key string) bool {
	return envcore.ValidName(key)
}

func toCorePairs(pairs []Pair) []envcore.Pair {
	if pairs == nil {
		return nil
	}
	out := make([]envcore.Pair, len(pairs))
	for i, p := range pairs {
		out[i] = envcore.Pair(p)
	}
	return out
}

func fromCorePairs(pairs []envcore.Pair) []Pair {
	if pairs == nil {
		return nil
	}
	out := make([]Pair, len(pairs))
	for i, p := range pairs {
		out[i] = Pair(p)
	}
	return out
}

func fromCoreProblems(problems []envcore.Problem) []Problem {
	if problems == nil {
		return nil
	}
	out := make([]Problem, len(problems))
	for i, p := range problems {
		out[i] = Problem(p)
	}
	return out
}

func wrapCoreProblem(err error) error {
	if err == nil {
		return nil
	}
	var cp *envcore.Problem
	if errors.As(err, &cp) {
		p := Problem(*cp)
		return &p
	}
	return err
}

// Validate reports one problem per invalid row, in row order. It checks names,
// then duplicates, then unsupported value text. Empty values are valid;
// blank names are unfinished drafts.
func Validate(pairs []Pair) []Problem {
	return fromCoreProblems(envcore.Validate(toCorePairs(pairs)))
}

// Format produces canonical LF-terminated assignments, always double quoted.
// Backslash, quote, dollar, CR, LF and tab are escaped. Invalid or duplicate
// names and unsupported controls reject the entire export; nothing is omitted.
// Parse(Format(pairs)) preserves every supported key/value and its order.
func Format(pairs []Pair) (string, error) {
	text, err := envcore.Format(toCorePairs(pairs))
	if err != nil {
		return "", wrapCoreProblem(err)
	}
	return text, nil
}

// Parse reads literal .env assignments atomically, with optional export,
// blank/comment lines, CRLF, empty/unquoted values and single/double quotes.
// Quoted values may span lines. Double quotes accept only \\, \", \$, \n,
// \r and \t escapes; single quotes are literal. Unquoted inline comments start
// at # preceded by whitespace. Unquoted quotes/backslashes and trailing quoted
// garbage are rejected. Names must be unique. Dollars and command-like text
// remain literal: there is no interpolation or execution. Parse checks for
// invalid text before parsing assignments. On failure it returns no pairs and
// a Problem with the location of the detected error.
func Parse(text string) ([]Pair, error) {
	pairs, err := envcore.Parse(text)
	if err != nil {
		return nil, wrapCoreProblem(err)
	}
	return fromCorePairs(pairs), nil
}
