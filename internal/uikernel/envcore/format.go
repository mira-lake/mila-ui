// Package envcore provides a headless literal .env parser, formatter,
// validator, advisory diagnostics, and draft row-synchronization store.
package envcore

import (
	"fmt"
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
		return fmt.Sprintf("line %d, column %d: %s", p.Line, p.Column, p.Code)
	}
	return fmt.Sprintf("row %d: %s", p.Row, p.Code)
}

// DiagnosticSeverity distinguishes blocking validation errors from advisory warnings.
type DiagnosticSeverity uint8

const (
	// SeverityError marks a blocking syntax, name, duplicate, or text problem.
	SeverityError DiagnosticSeverity = iota
	// SeverityWarning marks a non-blocking advisory finding such as an empty value
	// or a sensitive variable name.
	SeverityWarning
)

// Diagnostic reports a one-based row finding from Diagnose.
type Diagnostic struct {
	Row      int
	Severity DiagnosticSeverity
	Code     string
	Key      string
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

// IsSensitiveKey reports whether key matches common secret or credential naming
// tokens (for example SECRET, TOKEN, PASSWORD, API_KEY, PRIVATE_KEY).
func IsSensitiveKey(key string) bool {
	if key == "" {
		return false
	}
	upper := strings.ToUpper(key)
	for _, token := range sensitiveKeyTokens {
		if strings.Contains(upper, token) {
			return true
		}
	}
	return false
}

var sensitiveKeyTokens = [...]string{
	"SECRET",
	"TOKEN",
	"PASSWORD",
	"PASSWD",
	"API_KEY",
	"APIKEY",
	"PRIVATE_KEY",
	"ACCESS_KEY",
	"CREDENTIAL",
	"AUTH",
	"SIGNING_KEY",
	"BEARER",
}

// Diagnose combines blocking Validate problems with non-blocking warnings for
// missing (empty) values and non-empty sensitive keys, in row order.
func Diagnose(pairs []Pair) []Diagnostic {
	var out []Diagnostic
	counts := make(map[string]int, len(pairs))
	for _, p := range pairs {
		counts[p.Key]++
	}
	for i, p := range pairs {
		row := i + 1
		switch {
		case !ValidName(p.Key):
			out = append(out, Diagnostic{Row: row, Severity: SeverityError, Code: "name", Key: p.Key})
		case counts[p.Key] > 1:
			out = append(out, Diagnostic{Row: row, Severity: SeverityError, Code: "duplicate", Key: p.Key})
		case !ValidText(p.Value):
			out = append(out, Diagnostic{Row: row, Severity: SeverityError, Code: "text", Key: p.Key})
		default:
			if p.Value == "" {
				out = append(out, Diagnostic{Row: row, Severity: SeverityWarning, Code: "empty_value", Key: p.Key})
			} else if IsSensitiveKey(p.Key) {
				out = append(out, Diagnostic{Row: row, Severity: SeverityWarning, Code: "sensitive", Key: p.Key})
			}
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
	for len(s) > 0 {
		r, size := utf8.DecodeRuneInString(s)
		if r == utf8.RuneError && size == 1 || r < 32 && r != '\n' && r != '\r' && r != '\t' || r == 127 {
			return line, column
		}
		if r == '\n' {
			line++
			column = 1
		} else {
			column++
		}
		s = s[size:]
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

// FormatPairs returns either the complete canonical export or all row diagnostics.
func FormatPairs(pairs []Pair) (string, []Problem) {
	if issues := Validate(pairs); len(issues) > 0 {
		return "", issues
	}
	var b strings.Builder
	for _, p := range pairs {
		b.WriteString(p.Key)
		b.WriteString("=\"")
		b.WriteString(valueEscaper.Replace(p.Value))
		b.WriteString("\"\n")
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
			return nil, &Problem{Line: line, Column: column, Code: "name", Key: key}
		}
		if seen[key] {
			return nil, &Problem{Line: line, Column: column, Code: "duplicate", Key: key}
		}
		p.take()
		p.space()
		value, err := p.value()
		if err != nil {
			return nil, err
		}
		seen[key] = true
		pairs = append(pairs, Pair{Key: key, Value: value})
	}
	return pairs, nil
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

func (p *envParser) value() (string, error) {
	quote := p.peek()
	if quote != '\'' && quote != '"' {
		start := p.i
		for p.i < len(p.text) && p.peek() != '\n' {
			b := p.peek()
			if b == '#' && (p.i == start || p.text[p.i-1] == ' ' || p.text[p.i-1] == '\t') {
				v := strings.TrimRight(p.text[start:p.i], " \t")
				p.comment()
				return v, nil
			}
			if b == '\'' || b == '"' || b == '\\' || b == '\r' {
				return "", p.problem("quote")
			}
			p.take()
		}
		v := strings.TrimRight(p.text[start:p.i], " \t")
		if p.peek() == '\n' {
			p.take()
		}
		return v, nil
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
				return "", p.problem("trailing")
			}
			return b.String(), nil
		}
		if ch == '\\' && quote == '"' {
			if p.i == len(p.text) {
				return "", p.problem("escape")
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
				return "", p.problem("escape")
			}
		} else {
			b.WriteByte(ch)
		}
	}
	return "", p.problem("unclosed")
}
