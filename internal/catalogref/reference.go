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

const (
	markdownLink = `\[[^\[\]\r\n]*\]\((?:<[^>\r\n]*>|[^<>\s()]*)(?:[ \t]+(?:"[^"\r\n]*"|'[^'\r\n]*'))?\)`
	proseMarks   = ".,!?;:。，！？；：、"
)

// Link and path alternatives come first so their labels, paths, and options
// cannot leak apparent form codes into the surrounding text.
var referenceTokens = regexp.MustCompile(markdownLink +
	`|(?:[A-Za-z][A-Za-z0-9+.-]*://|www\.|[/?#=]|[\p{L}\p{M}\p{N}._~-]+[/=?#])[^\s\p{Z}<>“”‘’「」『』【】《》〈〉（）［］｛｝＂＇，。！？；：、]*` +
	`|[\p{Latin}\p{M}\p{N}_-]+(?:\.[\p{Latin}\p{M}\p{N}_-]+)*`)

var wholeMarkdownLink = regexp.MustCompile("^" + markdownLink + "$")

// Read returns a direct target when the whole query names one form, and any
// referenced forms in their first-occurrence order. The lookups return a
// canonical code for an exact registered code or a one-form route locator.
func Read(query string, lookupCode, lookupRoute func(string) string) (direct string, references []string) {
	if !strings.ContainsAny(query, "-#") {
		return "", nil
	}
	if direct := target(unwrap(query), lookupCode, lookupRoute); direct != "" {
		return direct, []string{direct}
	}
	seen := make(map[string]bool)
	for offset := 0; offset < len(query); {
		match := referenceTokens.FindStringIndex(query[offset:])
		if match == nil {
			break
		}
		start, end := offset+match[0], offset+match[1]
		offset = end
		token := query[start:end]
		if !strings.ContainsAny(token, "-#") {
			continue
		}
		var code string
		if token[0] == '[' || strings.ContainsAny(token, "/?=#") {
			code = target(trimLinkEnd(token), lookupCode, lookupRoute)
		} else if wholeWord(query, start, end) {
			code = lookupCode(token)
		}
		if code != "" && !seen[code] {
			seen[code] = true
			references = append(references, code)
		}
	}
	return "", references
}

func target(value string, lookupCode, lookupRoute func(string) string) string {
	isLink := strings.HasPrefix(value, "[") && wholeMarkdownLink.MatchString(value)
	if isLink {
		_, destination, _ := strings.Cut(value, "](")
		if inner, angle := strings.CutPrefix(destination, "<"); angle {
			value, _, _ = strings.Cut(inner, ">")
		} else {
			value, _, _ = strings.Cut(strings.TrimSuffix(destination, ")"), " ")
			value, _, _ = strings.Cut(value, "\t")
		}
	}
	if isLink || strings.Contains(value, "#") {
		if locator := formRoute(value); locator != "" {
			return lookupRoute(locator)
		}
		return ""
	}
	return lookupCode(value)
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

func trimLinkEnd(token string) string {
	if strings.HasPrefix(token, "[") {
		return token // A complete Markdown atom already has its closing pair.
	}
	token = strings.TrimRight(token, proseMarks+"\"'\x60")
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
