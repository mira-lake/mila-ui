package textdiffcore

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const maxScopeRunes = 64

// FindEnclosingScope performs a lightweight, zero-regex O(N) scan over
// lines starting before the 0-based exclusive index beforeLine and returns the
// nearest enclosing function, method, type, class, CSS rule, or Markdown
// heading line, trimmed to at most 64 runes. It skips blank lines, comments,
// and indented sibling blocks where a less-indented enclosing header exists.
// It returns "" when no clear enclosing scope is found.
func FindEnclosingScope(lines []string, beforeLine int) string {
	if len(lines) == 0 || beforeLine <= 0 {
		return ""
	}
	if beforeLine > len(lines) {
		beforeLine = len(lines)
	}

	haveIndent := false
	minIndent := 0
	blocks := blockCommentLines(lines[:beforeLine])
	mdFallback := ""

	for i := beforeLine - 1; i >= 0; i-- {
		if n := len(blocks); n > 0 && i < blocks[n-1][1] {
			i = blocks[n-1][0]
			blocks = blocks[:n-1]
			continue
		}
		raw := lines[i]
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || isCommentLine(trimmed) {
			continue
		}

		indent := indentWidth(raw)
		if indent == 0 && isMarkdownHeading(trimmed) {
			if !haveIndent || minIndent == 0 {
				return trimScopeLine(trimmed)
			}
			if mdFallback == "" {
				mdFallback = trimScopeLine(trimmed)
			}
			continue
		}
		if strings.HasPrefix(trimmed, "#") && !isCSSScopeHeader(stripInlineComment(trimmed)) {
			continue
		}

		// Multi-line signature tails and standalone opening braces belong to
		// the header above them rather than closing a preceding scope.
		if isSignatureContinuation(trimmed) {
			continue
		}

		if !haveIndent || indent < minIndent {
			if isCodeScopeHeader(trimmed) {
				return trimScopeLine(trimmed)
			}
			haveIndent = true
			minIndent = indent
		}
	}
	return mdFallback
}

// blockCommentLines records half-open ranges of lines that start inside
// a block comment. Scanning forward also handles a lookup inside an open block.
func blockCommentLines(lines []string) [][2]int {
	var blocks [][2]int
	start := -1
scan:
	for i, line := range lines {
		if start >= 0 {
			end := strings.Index(line, "*/")
			if end < 0 {
				continue
			}
			blocks = append(blocks, [2]int{start, i + 1})
			start = -1
			line = line[end+2:]
		}
		if !strings.Contains(line, "/*") || strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		var quote byte
		for j := 0; j+1 < len(line); j++ {
			ch := line[j]
			if quote != 0 {
				if ch == quote {
					quote = 0
				} else if ch == '\\' && quote != '`' {
					j++
				}
				continue
			}
			switch ch {
			case '"', '\'', '`':
				quote = ch
			case '/':
				if line[j+1] == '/' {
					continue scan
				}
				if line[j+1] != '*' {
					continue
				}
				end := strings.Index(line[j+2:], "*/")
				if end < 0 {
					start = i + 1
					continue scan
				}
				j += end + 3
			}
		}
	}
	if start >= 0 && start < len(lines) {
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
	if strings.HasPrefix(trimmed, "* ") || strings.HasPrefix(trimmed, "*\t") {
		return !isCSSScopeHeader(stripInlineComment(trimmed))
	}
	return strings.HasPrefix(trimmed, "//") ||
		strings.HasPrefix(trimmed, "/*") ||
		strings.HasPrefix(trimmed, "*/") ||
		trimmed == "*" ||
		strings.HasPrefix(trimmed, "<!--") ||
		strings.HasPrefix(trimmed, "#!")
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
		if end := strings.Index(s[idx+2:], "*/"); end >= 0 && strings.TrimSpace(s[idx+2+end+2:]) == "" {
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
	if strings.HasPrefix(s, "function ") || strings.HasPrefix(s, "function* ") || (exported && strings.HasPrefix(s, "function(")) {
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
	if strings.HasPrefix(s, "fn ") ||
		strings.HasPrefix(s, "impl ") ||
		strings.HasPrefix(s, "impl<") ||
		strings.HasPrefix(s, "struct ") ||
		strings.HasPrefix(s, "enum ") ||
		strings.HasPrefix(s, "trait ") ||
		strings.HasPrefix(s, "mod ") {
		return true
	}
	return false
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
	case '@':
		return len(sel) > 1 && isIdentStart(sel[1:])
	case '{', '}', ')', ']', ',', ';', '"', '\'', '`', '$', '(', '!':
		return false
	}
	for _, token := range [...]string{"[]", "map[", ":=", ": ", ":\t", "=>", "->", "&&", "||"} {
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
	switch word {
	case "if", "else", "for", "while", "switch", "case", "default",
		"try", "catch", "finally", "do", "select", "match", "return",
		"defer", "go", "with", "loop", "unsafe", "begin", "elif",
		"except", "yield", "throw", "new", "package", "import",
		"var", "val", "let", "const", "static", "mut", "struct",
		"enum", "interface", "type", "func", "fn", "def", "class",
		"impl", "trait", "mod", "pub", "export", "function", "async":
		return true
	}
	return false
}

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
