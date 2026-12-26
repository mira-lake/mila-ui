package textdiffcore

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const maxScopeRunes = 64

// ScopeIndex records the enclosing header at each exclusive line boundary.
type ScopeIndex struct {
	headers []string
}

// IndexScopes walks lines once. Pass nil for fresh storage, or pass lines
// itself to consume the input in place. The index borrows that storage.
func IndexScopes(dst, lines []string) ScopeIndex {
	if cap(dst) < len(lines) {
		dst = make([]string, len(lines))
	}
	index := ScopeIndex{dst[:len(lines)]}
	blocks := blockCommentLines(lines)
	type header struct {
		indent int
		text   string
	}
	var stack []header
	var heading, outerHeading string
	var previous string
	var isHeader bool
	for i, raw := range lines {
		if i == 0 {
			index.headers[i] = ""
		} else {
			index.headers[i] = index.headers[i-1]
		}
		for len(blocks) > 0 && blocks[0][1] <= i {
			blocks = blocks[1:]
		}
		if len(blocks) > 0 && blocks[0][0] <= i {
			continue
		}
		text := strings.TrimSpace(raw)
		if text == "" || isCommentLine(text) || isSignatureContinuation(text) {
			continue
		}
		indent := indentWidth(raw)
		if indent == 0 && isMarkdownHeading(text) {
			heading = trimScopeLine(text)
			index.headers[i] = heading
			continue
		}
		if text != previous {
			previous = text
			isHeader = isCodeScopeHeader(text)
		}
		if !isHeader && (text[0] == '#' || text[0] == '*') {
			continue
		}
		// A peer or dedent closes all headers at least as deep. Each
		// header enters and leaves the stack at most once.
		for len(stack) > 0 && stack[len(stack)-1].indent >= indent {
			stack = stack[:len(stack)-1]
		}
		if isHeader {
			stack = append(stack, header{indent, trimScopeLine(text)})
		}
		if indent == 0 {
			outerHeading = heading
		}
		switch {
		case len(stack) > 0:
			index.headers[i] = stack[len(stack)-1].text
		case outerHeading != "":
			index.headers[i] = outerHeading
		default:
			index.headers[i] = heading
		}
	}
	return index
}

// Enclosing returns the nearest function, type, CSS rule or Markdown heading
// before the exclusive line index, trimmed to 64 runes.
func (index ScopeIndex) Enclosing(beforeLine int) string {
	if beforeLine <= 0 || len(index.headers) == 0 {
		return ""
	}
	return index.headers[min(beforeLine-1, len(index.headers)-1)]
}

// blockCommentLines records half-open ranges of lines that start inside
// a block comment or raw string, including an unterminated one.
func blockCommentLines(lines []string) [][2]int {
	var blocks [][2]int
	var open byte
	start := 0
	for i, line := range lines {
		if open == 0 && strings.IndexByte(line, '/') < 0 && strings.IndexByte(line, '`') < 0 {
			continue
		}
		for j := 0; j < len(line); j++ {
			ch := line[j]
			if open != 0 {
				if open == '*' {
					if ch != '*' || j+1 == len(line) || line[j+1] != '/' {
						continue
					}
					j++
				} else if ch != open {
					if ch == '\\' && open != '`' {
						j++
					}
					continue
				}
				if start <= i {
					blocks = append(blocks, [2]int{start, i + 1})
				}
				open = 0
				continue
			}
			switch ch {
			case '/':
				if j+1 == len(line) {
					continue
				}
				if line[j+1] == '/' {
					j = len(line)
					continue
				}
				if line[j+1] == '*' {
					open = '*'
					start = i + 1
					j++
				}
			case '#':
				if j+1 == len(line) || line[j+1] == ' ' || line[j+1] == '\t' || line[j+1] == '!' {
					j = len(line)
				}
			case '"', '\'', '`':
				// A Rust lifetime has no closing quote.
				if ch == '\'' && !strings.ContainsRune(line[j+1:], '\'') {
					continue
				}
				open = ch
				start = i + 1
			}
		}
		if open == '"' || open == '\'' {
			open = 0
		}
	}
	if open != 0 && start < len(lines) {
		blocks = append(blocks, [2]int{start, len(lines)})
	}
	return blocks
}

func indentWidth(line string) int {
	width := 0
	for i := 0; i < len(line); i++ {
		switch line[i] {
		case ' ':
			width++
		case '\t':
			width += 4
		default:
			return width
		}
	}
	return width
}

func isCommentLine(trimmed string) bool {
	_, ok := cutPrefixAny(trimmed, "//", "/*", "*/", "<!--", "#!")
	return ok || trimmed == "*"
}

func isSignatureContinuation(trimmed string) bool {
	return trimmed == "{" ||
		strings.HasPrefix(trimmed, ")") ||
		trimmed == "where" ||
		strings.HasPrefix(trimmed, "where ")
}

func isMarkdownHeading(trimmed string) bool {
	hashes := 0
	for hashes < len(trimmed) && trimmed[hashes] == '#' {
		hashes++
	}
	if hashes < 1 || hashes > 6 || hashes >= len(trimmed) {
		return false
	}
	if trimmed[hashes] != ' ' && trimmed[hashes] != '\t' {
		return false
	}
	rest := strings.TrimSpace(trimmed[hashes+1:])
	if rest == "" {
		return false
	}
	for _, r := range rest {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return true
		}
	}
	return false
}

func stripInlineComment(trimmed string) string {
	s := trimmed
	if idx := strings.Index(s, "//"); idx >= 0 {
		s = s[:idx]
	}
	if idx := strings.Index(s, "/*"); idx >= 0 {
		if end := strings.Index(s[idx+2:], "*/"); end < 0 || strings.TrimSpace(s[idx+2+end+2:]) == "" {
			s = s[:idx]
		}
	}
	return strings.TrimSpace(s)
}

func isCodeScopeHeader(trimmed string) bool {
	code := stripInlineComment(trimmed)
	if code == "" || strings.HasSuffix(code, ";") || strings.HasSuffix(code, "}") {
		return false
	}

	// Go function / method / composite type.
	if strings.HasPrefix(code, "func ") {
		return true
	}
	if strings.HasPrefix(code, "type ") {
		return strings.HasSuffix(code, "{") ||
			strings.HasSuffix(code, "(") ||
			strings.HasSuffix(code, " struct") ||
			strings.HasSuffix(code, " interface")
	}

	// Python function / method / class.
	if rest, ok := cutPrefixAny(code, "async def ", "def "); ok {
		return isOpenPythonHeader(rest)
	}

	// Shared class keyword (Python / JS / TS).
	if rest, ok := cutPrefixAny(code, "abstract class ", "class "); ok {
		if strings.HasSuffix(code, "{") || strings.HasSuffix(code, "(") {
			return true
		}
		if strings.ContainsRune(rest, ':') {
			return isOpenPythonHeader(rest)
		}
		return isIdentStart(rest) && !strings.ContainsAny(rest, "=;")
	}

	// JS / TS function / export / interface / arrow const.
	if isJSScopeHeader(code) {
		return true
	}

	// Rust fn / impl / struct / enum / trait / mod (with optional pub/modifiers).
	if isRustScopeHeader(code) {
		return true
	}

	// CSS rule or at-rule block header.
	return isCSSScopeHeader(code)
}

func isOpenPythonHeader(rest string) bool {
	if !isIdentStart(rest) {
		return false
	}
	// Strip inline Python '#' comment outside parens.
	depth := 0
	for i := 0; i < len(rest); i++ {
		switch rest[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth > 0 {
				depth--
			}
		case '#':
			if depth == 0 {
				rest = strings.TrimSpace(rest[:i])
			}
		}
	}
	if strings.HasSuffix(rest, ":") {
		return true
	}
	if depth > 0 {
		// Multi-line parameter list such as "def compute(".
		return true
	}
	return false
}

func isJSScopeHeader(code string) bool {
	s := code
	exported := false
	if after, ok := strings.CutPrefix(s, "export "); ok {
		exported = true
		s = strings.TrimSpace(after)
		if afterDefault, ok := strings.CutPrefix(s, "default "); ok {
			s = strings.TrimSpace(afterDefault)
		}
		if strings.HasPrefix(s, "{") || strings.HasPrefix(s, "*") {
			return false
		}
	}
	if after, ok := strings.CutPrefix(s, "async "); ok {
		s = strings.TrimSpace(after)
	}
	if _, ok := cutPrefixAny(s, "function ", "function* "); ok || (exported && strings.HasPrefix(s, "function(")) {
		return true
	}
	if after, ok := cutPrefixAny(s, "abstract class ", "class "); ok {
		return isIdentStart(after) || (exported && strings.HasPrefix(after, "{"))
	}
	if exported {
		if strings.HasPrefix(s, "interface ") || strings.HasPrefix(s, "enum ") {
			return strings.HasSuffix(s, "{")
		}
		if strings.HasPrefix(s, "type ") {
			return strings.HasSuffix(s, "{") || strings.HasSuffix(s, "(")
		}
	} else if strings.HasPrefix(s, "interface ") {
		return strings.HasSuffix(s, "{")
	}
	return isJSFuncConst(s)
}

func isJSFuncConst(s string) bool {
	rest, ok := cutPrefixAny(s, "const ", "let ")
	if !ok || !isIdentStart(rest) {
		return false
	}
	eq := strings.IndexByte(rest, '=')
	if eq <= 0 {
		return false
	}
	// Reject comparison operators such as "==".
	if eq+1 < len(rest) && rest[eq+1] == '=' {
		return false
	}
	rhs := strings.TrimSpace(rest[eq+1:])
	if after, ok := strings.CutPrefix(rhs, "async "); ok {
		rhs = strings.TrimSpace(after)
	}
	if strings.HasPrefix(rhs, "function") {
		return true
	}
	if strings.HasPrefix(rhs, "<") {
		if end := strings.IndexByte(rhs, '>'); end > 0 {
			rhs = strings.TrimSpace(rhs[end+1:])
		}
	}
	if !strings.HasPrefix(rhs, "(") {
		return false
	}
	if strings.Contains(rhs, "=>") || strings.HasSuffix(rhs, "{") {
		return true
	}
	// Multi-line arrow parameters: unclosed '('.
	depth := 0
	for i := 0; i < len(rhs); i++ {
		switch rhs[i] {
		case '(':
			depth++
		case ')':
			depth--
		}
	}
	return depth > 0
}

func isRustScopeHeader(code string) bool {
	s := stripRustVisibility(code)
	for {
		next, ok := cutPrefixAny(s, "default ", "unsafe ", "async ", "const ")
		if !ok {
			break
		}
		s = strings.TrimSpace(next)
	}
	_, ok := cutPrefixAny(s, "fn ", "impl ", "impl<", "struct ", "enum ", "trait ", "mod ")
	return ok
}

func stripRustVisibility(s string) string {
	if after, ok := strings.CutPrefix(s, "pub "); ok {
		return strings.TrimSpace(after)
	}
	if after, ok := strings.CutPrefix(s, "pub("); ok {
		if closeIdx := strings.IndexByte(after, ')'); closeIdx >= 0 {
			rest := after[closeIdx+1:]
			if strings.HasPrefix(rest, " ") {
				return strings.TrimSpace(rest)
			}
		}
	}
	return s
}

func isCSSScopeHeader(code string) bool {
	if !strings.HasSuffix(code, "{") {
		return false
	}
	before := code[:len(code)-1]
	hasSpaceBeforeBrace := len(before) > 0 && (before[len(before)-1] == ' ' || before[len(before)-1] == '\t')
	sel := strings.TrimSpace(before)
	if sel == "" {
		return false
	}
	switch sel[0] {
	case '#':
		if len(sel) == 1 || sel[1] == ' ' || sel[1] == '\t' || sel[1] == '!' {
			return false
		}
	case '{', '}', ')', ']', ',', ';', '"', '\'', '`', '$', '(', '!':
		return false
	}
	if sel[0] != '@' && (strings.Contains(sel, ": ") || strings.Contains(sel, ":\t")) {
		return false
	}
	for _, token := range [...]string{"[]", "map[", ":=", "=>", "->", "&&", "||"} {
		if strings.Contains(sel, token) {
			return false
		}
	}
	// Reject '=' outside attribute selector brackets '[...]'.
	bracketDepth := 0
	for i := 0; i < len(sel); i++ {
		switch sel[i] {
		case '[':
			bracketDepth++
		case ']':
			if bracketDepth > 0 {
				bracketDepth--
			}
		case '=':
			if bracketDepth == 0 {
				return false
			}
		}
	}
	if bracketDepth != 0 {
		return false
	}
	if sel[0] == '@' {
		return isIdentStart(sel[1:])
	}
	if isControlKeyword(firstWord(sel)) {
		return false
	}
	// Reject generic function/call headers such as "foo(bar) {" while keeping
	// pseudo-class selectors like ":not(.disabled) {" or "a:is(.x, .y) {".
	if paren := strings.IndexByte(sel, '('); paren >= 0 {
		colon := strings.LastIndexByte(sel[:paren], ':')
		if colon < 0 {
			return false
		}
	}
	if sel[0] == '.' || sel[0] == '#' || sel[0] == ':' || sel[0] == '[' || sel[0] == '*' {
		return true
	}
	// Tag or compound selector (e.g. "body {", "button:hover {", "div > p {").
	if !hasSpaceBeforeBrace {
		return false
	}
	if sel[0] >= 'a' && sel[0] <= 'z' {
		return true
	}
	return false
}

func firstWord(s string) string {
	i := 0
	for i < len(s) {
		c := s[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' {
			i++
			continue
		}
		break
	}
	return s[:i]
}

func isControlKeyword(word string) bool {
	for _, keyword := range [...]string{"if", "else", "for", "while", "switch", "case", "default",
		"try", "catch", "finally", "do", "select", "match", "return",
		"defer", "go", "with", "loop", "unsafe", "begin", "elif",
		"except", "yield", "throw", "new", "package", "import",
		"var", "val", "let", "const", "static", "mut", "struct",
		"enum", "interface", "type", "func", "fn", "def", "class",
		"impl", "trait", "mod", "pub", "export", "function", "async"} {
		if word == keyword {
			return true
		}
	}
	return false
}

// Keep one prefix loop for the different language-specific keyword sets.
//
//go:noinline
func cutPrefixAny(s string, prefixes ...string) (string, bool) {
	for _, p := range prefixes {
		if after, ok := strings.CutPrefix(s, p); ok {
			return after, true
		}
	}
	return s, false
}

func isIdentStart(s string) bool {
	if s == "" {
		return false
	}
	r, _ := utf8.DecodeRuneInString(s)
	return r == '_' || r == '$' || unicode.IsLetter(r)
}

func trimScopeLine(s string) string {
	if utf8.RuneCountInString(s) <= maxScopeRunes {
		return s
	}
	count := 0
	for i := range s {
		if count == maxScopeRunes-1 {
			return strings.TrimRight(s[:i], " \t") + "…"
		}
		count++
	}
	return s
}
