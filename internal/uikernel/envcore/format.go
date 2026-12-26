// Package envcore provides a headless literal .env parser, formatter,
// validator, and draft row-synchronization store.
package envcore

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Pair is one string key/value assignment without presentation identity.
type Pair struct{ Key, Value string }

// Problem identifies an invalid assignment. Line and Column are one-based in
// imported text; Row is one-based in editor data. Zero means not applicable.
// Code is a stable machine-readable reason; Key never contains the value.
type Problem struct {
	Line, Column, Row int
	Code, Key         string
}

// Error describes the location and reason without disclosing an assignment value.
func (p *Problem) Error() string {
	if p.Line > 0 {
		return "line " + strconv.Itoa(p.Line) + ", column " + strconv.Itoa(p.Column) + ": " + p.Code
	}
	return "row " + strconv.Itoa(p.Row) + ": " + p.Code
}

// ValidName reports whether key matches [A-Za-z_][A-Za-z0-9_]*. It is a .env
// rule, not a restriction on ordinary string key/value hosts.
func ValidName(key string) bool {
	if key == "" {
		return false
	}
	for i, b := range []byte(key) {
		if b != '_' && !(b >= 'A' && b <= 'Z') && !(b >= 'a' && b <= 'z') && !(i > 0 && b >= '0' && b <= '9') {
			return false
		}
	}
	return true
}

// Validate reports one problem per invalid row, in row order. It checks names,
// then duplicates, then unsupported value text. Empty values are valid;
// blank names are unfinished drafts.
func Validate(pairs []Pair) []Problem {
	var out []Problem
	counts := map[string]int{}
	for _, p := range pairs {
		counts[p.Key]++
	}
	for i, p := range pairs {
		code := ""
		switch {
		case !ValidName(p.Key):
			code = "name"
		case counts[p.Key] > 1:
			code = "duplicate"
		case !ValidText(p.Value):
			code = "text"
		}
		if code != "" {
			out = append(out, Problem{Row: i + 1, Code: code, Key: p.Key})
		}
	}
	return out
}

// ValidText reports whether s contains only valid UTF-8 and supported control
// characters (LF, CR, and tab).
func ValidText(s string) bool {
	line, _ := InvalidTextLocation(s)
	return line == 0
}

// InvalidTextLocation counts Unicode characters, including malformed UTF-8's
// first offending byte, returning the one-based line and column of the first
// unsupported character or (0, 0) if s is valid.
func InvalidTextLocation(s string) (line, column int) {
	line, column = 1, 1
	for i := 0; i < len(s); {
		if b := s[i]; b < utf8.RuneSelf {
			if b < 32 && b != '\n' && b != '\r' && b != '\t' || b == 127 {
				return line, column
			}
			if b == '\n' {
				line++
				column = 1
			} else {
				column++
			}
			i++
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 || unicode.IsControl(r) {
			return line, column
		}
		column++
		i += size
	}
	return 0, 0
}

// Format produces canonical LF-terminated assignments, always double quoted.
// Backslash, quote, dollar, CR, LF and tab are escaped. Invalid or duplicate
// names and unsupported controls reject the entire export; nothing is omitted.
// Parse(Format(pairs)) preserves every supported key/value and its order.
func Format(pairs []Pair) (string, error) {
	text, issues := FormatPairs(pairs)
	if len(issues) > 0 {
		return "", &issues[0]
	}
	return text, nil
}

var valueEscaper = strings.NewReplacer("\\", "\\\\", "\"", "\\\"", "$", "\\$", "\n", "\\n", "\r", "\\r", "\t", "\\t")

func writeFormattedPair(b *strings.Builder, key, value string) {
	b.WriteString(key)
	b.WriteString("=\"")
	_, _ = valueEscaper.WriteString(b, value)
	b.WriteString("\"\n")
}

// FormatPairs returns either the complete canonical export or all row diagnostics.
func FormatPairs(pairs []Pair) (string, []Problem) {
	if issues := Validate(pairs); len(issues) > 0 {
		return "", issues
	}
	var size int
	for _, p := range pairs {
		size += len(p.Key) + len(p.Value) + 4
	}
	var b strings.Builder
	b.Grow(size)
	for _, p := range pairs {
		writeFormattedPair(&b, p.Key, p.Value)
	}
	return b.String(), nil
}

// ProblemLabelKey maps a machine-readable problem code to its localization key suffix.
func ProblemLabelKey(code string) string {
	switch code {
	case "name":
		return "NameError"
	case "duplicate":
		return "DuplicateError"
	case "text":
		return "TextError"
	case "conflict":
		return "ConflictError"
	case "unclosed":
		return "UnclosedError"
	case "escape":
		return "EscapeError"
	case "trailing":
		return "TrailingError"
	default:
		return "SyntaxError"
	}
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
	p := envParser{text: strings.ReplaceAll(text, "\r\n", "\n"), line: 1, column: 1}
	if line, column := InvalidTextLocation(p.text); line != 0 {
		return nil, &Problem{Line: line, Column: column, Code: "text"}
	}
	var pairs []Pair
	var unquoted []bool
	var aliasedBytes int
	trackDetach := len(p.text) >= 512
	seen := map[string]bool{}
	for p.i < len(p.text) {
		p.space()
		if p.peek() == '\n' {
			p.take()
			continue
		}
		if p.peek() == '#' {
			p.comment()
			continue
		}
		if p.i == len(p.text) {
			break
		}
		line, column := p.line, p.column
		start := p.i
		for p.i < len(p.text) && p.peek() != '=' && p.peek() != '\n' {
			p.take()
		}
		if p.peek() != '=' {
			return nil, &Problem{Line: line, Column: column, Code: "assignment"}
		}
		rawKey := strings.TrimRightFunc(p.text[start:p.i], unicode.IsSpace)
		key := strings.TrimLeftFunc(rawKey, unicode.IsSpace)
		if strings.HasPrefix(key, "export ") || strings.HasPrefix(key, "export\t") {
			key = strings.TrimLeftFunc(key[6:], unicode.IsSpace)
		}
		column += utf8.RuneCountInString(rawKey[:len(rawKey)-len(key)])
		if !ValidName(key) {
			return nil, &Problem{Line: line, Column: column, Code: "name", Key: strings.Clone(key)}
		}
		if seen[key] {
			return nil, &Problem{Line: line, Column: column, Code: "duplicate", Key: strings.Clone(key)}
		}
		p.take()
		p.space()
		value, quoted, err := p.value()
		if err != nil {
			return nil, err
		}
		seen[key] = true
		pairs = append(pairs, Pair{Key: key, Value: value})
		if trackDetach {
			aliasedBytes += len(key)
			if !quoted {
				aliasedBytes += len(value)
			}
			unquoted = append(unquoted, !quoted)
		}
	}
	if trackDetach && aliasedBytes > 0 && aliasedBytes*2 < len(p.text) {
		detachAliasedPairs(pairs, unquoted, aliasedBytes)
	}
	return pairs, nil
}

func detachAliasedPairs(pairs []Pair, unquoted []bool, totalBytes int) {
	var b strings.Builder
	b.Grow(totalBytes)
	for i := range pairs {
		b.WriteString(pairs[i].Key)
		if unquoted[i] {
			b.WriteString(pairs[i].Value)
		}
	}
	buf := b.String()
	off := 0
	for i := range pairs {
		klen := len(pairs[i].Key)
		pairs[i].Key = buf[off : off+klen]
		off += klen
		if unquoted[i] {
			vlen := len(pairs[i].Value)
			pairs[i].Value = buf[off : off+vlen]
			off += vlen
		}
	}
}

type envParser struct {
	text            string
	i, line, column int
}

func (p *envParser) peek() byte {
	if p.i == len(p.text) {
		return 0
	}
	return p.text[p.i]
}

func (p *envParser) take() byte {
	b := p.peek()
	p.i++
	if b == '\n' {
		p.line++
		p.column = 1
	} else if utf8.RuneStart(b) {
		p.column++
	}
	return b
}

func (p *envParser) space() {
	for p.peek() == ' ' || p.peek() == '\t' {
		p.take()
	}
}

func (p *envParser) comment() {
	for p.i < len(p.text) && p.peek() != '\n' {
		p.take()
	}
	if p.peek() == '\n' {
		p.take()
	}
}

func (p *envParser) problem(code string) error {
	return &Problem{Line: p.line, Column: p.column, Code: code}
}

func (p *envParser) value() (string, bool, error) {
	quote := p.peek()
	if quote != '\'' && quote != '"' {
		start := p.i
		for p.i < len(p.text) && p.peek() != '\n' {
			b := p.peek()
			if b == '#' && p.i > 0 && (p.text[p.i-1] == ' ' || p.text[p.i-1] == '\t') {
				v := strings.TrimRight(p.text[start:p.i], " \t")
				p.comment()
				return v, false, nil
			}
			if b == '\'' || b == '"' || b == '\\' || b == '\r' {
				return "", false, p.problem("quote")
			}
			p.take()
		}
		v := strings.TrimRight(p.text[start:p.i], " \t")
		if p.peek() == '\n' {
			p.take()
		}
		return v, false, nil
	}
	p.take()
	var b strings.Builder
	for p.i < len(p.text) {
		ch := p.take()
		if ch == quote {
			p.space()
			if p.peek() == '#' {
				p.comment()
			} else if p.peek() == '\n' {
				p.take()
			} else if p.i < len(p.text) {
				return "", true, p.problem("trailing")
			}
			return b.String(), true, nil
		}
		if ch == '\\' && quote == '"' {
			if p.i == len(p.text) {
				return "", true, p.problem("escape")
			}
			switch p.peek() {
			case '\\', '"', '$':
				b.WriteByte(p.take())
			case 'n':
				p.take()
				b.WriteByte('\n')
			case 'r':
				p.take()
				b.WriteByte('\r')
			case 't':
				p.take()
				b.WriteByte('\t')
			default:
				return "", true, p.problem("escape")
			}
		} else {
			b.WriteByte(ch)
		}
	}
	return "", true, p.problem("unclosed")
}
