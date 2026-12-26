// Package catalogref recognizes registered form references copied into search,
// matches CJK compound search terms, and parses and validates the canonical
// component guide registry.
package catalogref

import (
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const proseMarks = ".,!?;:。，！？；：、"

// Find links first. Searching each word's remaining suffix for a possible
// path would repeatedly scan long runs of mixed Latin and Han text.
var (
	linkStart   = regexp.MustCompile(`\[[^\[\]\r\n]*\]\(|[A-Za-z][A-Za-z0-9+.-]*://|www\.|[\p{L}\p{M}\p{N}._~-]*[/=?#]`)
	linkTail    = regexp.MustCompile(`^[^\s\p{Z}<>“”‘’「」『』【】《》〈〉（）［］｛｝＂＇，。！？；：、]*`)
	quotedValue = regexp.MustCompile(`^(?:“[^“”\r\n]*”|‘[^‘’\r\n]*’|「[^「」\r\n]*」|『[^『』\r\n]*』|＂[^＂\r\n]*＂|＇[^＇\r\n]*＇)`)
	codeWord    = regexp.MustCompile(`(?:[\p{Latin}\p{M}\p{N}_]+\.)*[\p{Latin}\p{M}\p{N}_]*-[\p{Latin}\p{M}\p{N}_-]*(?:\.[\p{Latin}\p{M}\p{N}_-]+)*`)
)

// Read returns a direct target when the whole query names one form, and any
// referenced forms in their first-occurrence order. The lookups return a
// canonical code for an exact registered code or a one-form route locator.
func Read(query string, lookupCode, lookupRoute func(string) string) (direct string, references []string) {
	if !strings.ContainsAny(query, "-#") {
		return "", nil
	}
	// Wrappers may enclose just one reference or belong to separate links.
	// Only strip them for the whole-query check.
	value := unwrap(query)
	whole := linkScanner{query: value}
	if !strings.Contains(value, "#") {
		direct = lookupCode(value)
	} else if start, end, dest := whole.nextLink(0); start == 0 && end == len(value) {
		if locator := formRoute(dest); locator != "" {
			direct = lookupRoute(locator)
		}
	}
	if direct != "" {
		return direct, []string{direct}
	}

	seen := make(map[string]bool)
	add := func(code string) {
		if code != "" && !seen[code] {
			seen[code] = true
			references = append(references, code)
		}
	}
	scanner := linkScanner{query: query}
	for offset := 0; offset < len(query); {
		start, end, destination := scanner.nextLink(offset)
		for offset < start {
			match := codeWord.FindStringIndex(query[offset:start])
			if match == nil {
				break
			}
			left, right := offset+match[0], offset+match[1]
			if wholeWord(query, left, right) {
				add(lookupCode(query[left:right]))
			}
			offset = right
		}
		if locator := formRoute(destination); locator != "" {
			add(lookupRoute(locator))
		}
		offset = end
	}
	return "", references
}

type linkScanner struct {
	query   string
	closing map[int]int
}

// nextLink returns the span to exclude from prose and its destination.
// Only complete Markdown links hide their labels.
func (scan *linkScanner) nextLink(offset int) (start, end int, destination string) {
	query := scan.query
	for offset < len(query) {
		match := linkStart.FindStringIndex(query[offset:])
		if match == nil {
			break
		}
		start, end = offset+match[0], offset+match[1]
		if query[start] != '[' {
			end, destination = bareLink(query, start, end)
			return start, end, destination
		}
		if dest, n := scan.markdownDestination(end); n > 0 {
			return start, end + n, dest
		}
		offset = start + 1
	}
	return len(query), len(query), ""
}

// Keep quoted option values out of the URL passed to formRoute. A value
// can itself contain a fragment marker, spaces, or another reference.
func bareLink(query string, start, end int) (int, string) {
	var link strings.Builder
	from := start
	for {
		end += len(linkTail.FindString(query[end:]))
		if query[end-1] != '=' {
			break
		}
		value := quotedValue.FindString(query[end:])
		if value == "" {
			break
		}
		link.WriteString(query[from:end])
		end += len(value)
		from = end
		if end == len(query) || !strings.ContainsRune("&#?", rune(query[end])) {
			break
		}
	}
	token := query[from:end]
	if from != start {
		link.WriteString(token)
		token = link.String()
	}
	return end, trimLinkEnd(token, start > 0 && query[start-1] == '[')
}

var (
	angleDestination = regexp.MustCompile(`^<(?:\\.|[^<>\\\r\n])*>`)
	markdownEnd      = regexp.MustCompile(`^(?:[ \t]+(?:"(?:\\.|[^"\\\r\n])*"|'(?:\\.|[^'\\\r\n])*'))?[ \t]*\)`)
)

// markdownDestination reads the text after ]( through the closing parenthesis.
func (scan *linkScanner) markdownDestination(start int) (string, int) {
	s := scan.query[start:]
	var dest string
	end := 0
	if strings.HasPrefix(s, "<") {
		angle := angleDestination.FindString(s)
		if angle == "" {
			return "", 0
		}
		dest, end = angle[1:len(angle)-1], len(angle)
	} else {
		end = scan.destinationEnd(start) - start
		dest = s[:end]
	}
	tail := markdownEnd.FindString(s[end:])
	if tail == "" {
		return "", 0
	}
	return dest, end + len(tail)
}

// A bare destination ends at whitespace, a new link opener or an unescaped
// closing parenthesis outside any nested pair. Cache nested pairs so that
// retries inside an incomplete outer link skip previously scanned groups.
func (scan *linkScanner) destinationEnd(start int) int {
	s := scan.query
	var stack []int
	for i := start; i < len(s); i++ {
		switch s[i] {
		case ' ', '\t', '\n', '\r', '<', '>':
			if len(stack) != 0 {
				return len(s)
			}
			return i
		case '\\':
			if i+1 < len(s) && strings.ContainsRune(`\()<>]`, rune(s[i+1])) {
				i++
			}
		case '(':
			if end, ok := scan.closing[i]; ok {
				i = end
				continue
			}
			if scan.closing == nil {
				scan.closing = make(map[int]int)
			}
			stack = append(stack, i)
			scan.closing[i] = len(s) // Unmatched until its closing parenthesis.
		case ')':
			if len(stack) == 0 {
				return i
			}
			last := len(stack) - 1
			scan.closing[stack[last]] = i
			stack = stack[:last]
		case ']':
			if len(stack) == 0 && strings.HasPrefix(s[i:], "](") {
				return i
			}
		}
	}
	return len(s)
}

func unwrap(query string) string {
	pairs := [...][2]rune{
		{'\'', '\''}, {'"', '"'}, {'`', '`'}, {'“', '”'}, {'‘', '’'}, {'「', '」'}, {'『', '』'},
		{'（', '）'}, {'【', '】'}, {'《', '》'}, {'〈', '〉'}, {'［', '］'}, {'｛', '｝'}, {'＂', '＂'}, {'＇', '＇'},
		{'(', ')'}, {'[', ']'}, {'<', '>'},
	}
	for {
		query = strings.TrimSpace(strings.Trim(strings.TrimSpace(query), proseMarks))
		first, left := utf8.DecodeRuneInString(query)
		last, right := utf8.DecodeLastRuneInString(query)
		if len(query) < left+right || !slices.Contains(pairs[:], [2]rune{first, last}) {
			return query
		}
		query = query[left : len(query)-right]
	}
}

func trimLinkEnd(token string, bracketed bool) string {
	token = strings.TrimRight(token, proseMarks+"\"'\x60")
	if bracketed && strings.Count(token, "]") > strings.Count(token, "[") {
		token = strings.TrimSuffix(token, "]")
	}
	if strings.Count(token, ")") > strings.Count(token, "(") {
		token = strings.TrimRight(token, ")")
	}
	return token
}

func wholeWord(query string, start, end int) bool {
	prefix, suffix := query[:start], query[end:]
	before, _ := utf8.DecodeLastRuneInString(prefix)
	after, _ := utf8.DecodeRuneInString(suffix)
	pathOrQuery := func(r rune) bool { return strings.ContainsRune("/?=&%@#", r) }
	neighbor := func(r rune) bool {
		return pathOrQuery(r) || unicode.IsNumber(r) || unicode.IsMark(r) ||
			unicode.IsLetter(r) && !unicode.Is(unicode.Han, r)
	}
	// A raw query value may begin with a prose quote, which ends a link token.
	beforeQuote, _ := utf8.DecodeLastRuneInString(strings.TrimRight(prefix, "“‘「『【《〈（［｛＂＇"))
	afterQuote, _ := utf8.DecodeRuneInString(strings.TrimLeft(suffix, "”’」』】》〉）］｝＂＇"))
	return !neighbor(before) && !neighbor(after) && !pathOrQuery(beforeQuote) && !pathOrQuery(afterQuote)
}

func formRoute(value string) string {
	if strings.ContainsFunc(value, unicode.IsSpace) {
		return ""
	}
	address, fragment, ok := strings.Cut(value, "#")
	if !ok {
		return ""
	}
	if address != "" {
		u, err := url.Parse(address)
		if err != nil || u.User != nil || u.Opaque != "" {
			return ""
		}
		if u.IsAbs() {
			if u.Hostname() == "" || !strings.EqualFold(u.Scheme, "http") && !strings.EqualFold(u.Scheme, "https") {
				return ""
			}
		} else if u.Host != "" || !strings.HasPrefix(address, "/") {
			return ""
		}
	}
	path, _, _ := strings.Cut(fragment, "?")
	locator, ok := strings.CutPrefix(path, "components/")
	if !ok {
		return ""
	}
	locator, err := url.PathUnescape(locator)
	if err != nil || locator == "" || strings.ContainsAny(locator, "/?#") || strings.TrimSpace(locator) != locator {
		return ""
	}
	return locator
}

// SearchText folds user vocabulary into the catalog's display terms. Apply
// it only to free text, preserving copied references and lookup keys.
func SearchText(query string) string {
	return strings.ReplaceAll(strings.ToLower(query), "配额", "额度")
}
