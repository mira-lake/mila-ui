package markdown

import (
	"strings"

	"github.com/egoist/mygo/ui/markdown/parser"
)

// Remember unsuccessful searches within a block so repeated incomplete
// delimiters do not rescan the rest of the paragraph.
type inlineAtoms struct {
	noParen, noBracket, noDouble, noDollar bool
	noComment, noCDATA, noPI, noDecl       bool
}

func atomEnd(s string, start int, end string, missing *bool) int {
	if *missing {
		return 0
	}
	k := strings.Index(s[start:], end)
	if k < 0 {
		*missing = true
		return 0
	}
	return start + k + len(end)
}

func (a *inlineAtoms) math(s string, ext parser.Extensions) int {
	if ext&parser.ExtMath == 0 || len(s) < 3 {
		return 0
	}
	switch s[:2] {
	case `\(`:
		if n := atomEnd(s, 2, `\)`, &a.noParen); n > 4 {
			return n
		}
	case `\[`:
		if n := atomEnd(s, 2, `\]`, &a.noBracket); n > 4 {
			return n
		}
	case "$$":
		if n := atomEnd(s, 2, "$$", &a.noDouble); n > 4 && strings.Trim(s[2:n-2], " \t\r\n") != "" {
			return n
		}
	default:
		if s[0] != '$' || ext&parser.ExtDollarMath == 0 || a.noDollar || strings.IndexByte(" \t\r\n", s[1]) >= 0 {
			return 0
		}
		for i := 1; i < len(s); i++ {
			switch s[i] {
			case '\\':
				i++
			case '$':
				if strings.IndexByte(" \t\r\n", s[i-1]) < 0 && (i+1 == len(s) || !asciiDigit(s[i+1])) {
					return i + 1
				}
				if asciiDigit(s[1]) {
					return 0
				}
			}
		}
		a.noDollar = true
	}
	return 0
}

func (a *inlineAtoms) angle(s string) int {
	if len(s) < 2 {
		return 0
	}
	switch s[1] {
	case '?':
		return atomEnd(s, 2, "?>", &a.noPI)
	case '!':
		switch {
		case strings.HasPrefix(s, "<!-->"):
			return 5
		case strings.HasPrefix(s, "<!--->"):
			return 6
		case strings.HasPrefix(s, "<!--"):
			return atomEnd(s, 4, "-->", &a.noComment)
		case strings.HasPrefix(s, "<![CDATA["):
			return atomEnd(s, 9, "]]>", &a.noCDATA)
		case len(s) > 2 && asciiLetter(s[2]):
			return atomEnd(s, 3, ">", &a.noDecl)
		}
		return 0
	}
	if n := angleLink(s[1:]); n > 0 {
		return n + 1
	}
	return inlineTag(s, nil)
}

// angleLink receives the text following '<', including the closing '>'.
func angleLink(s string) int {
	i := 0
	for i < len(s) && (isASCIIAlnum(s[i]) || strings.IndexByte(".!#$%&'*+/=?^_`{|}~-", s[i]) >= 0) {
		i++
	}
	if i == 0 || i == len(s) {
		return 0
	}
	switch s[i] {
	case ':':
		if i < 2 || i > 32 || !asciiLetter(s[0]) {
			return 0
		}
		for j := 1; j < i; j++ {
			if !isASCIIAlnum(s[j]) && strings.IndexByte("+.-", s[j]) < 0 {
				return 0
			}
		}
		for i++; i < len(s) && s[i] > ' ' && s[i] != '<'; i++ {
			if s[i] == '>' {
				return i + 1
			}
		}
	case '@':
		for i < len(s) {
			i++
			start := i
			for i < len(s) && (isASCIIAlnum(s[i]) || s[i] == '-') {
				i++
			}
			if i == len(s) || i == start || i-start > 63 || s[start] == '-' || s[i-1] == '-' {
				return 0
			}
			if s[i] == '>' {
				return i + 1
			}
			if s[i] != '.' {
				break
			}
		}
	}
	return 0
}

type tagAttrs struct {
	alt, id, name                string
	href, hasAlt, hasID, hasName bool
}

// inlineTag recognizes a complete tag and optionally collects the first
// value for each attribute used when projecting the visible text.
func inlineTag(s string, attrs *tagAttrs) int {
	const ws = " \t\r\n"
	i := 1
	closing := strings.HasPrefix(s, "</")
	if closing {
		i++
	}
	if i >= len(s) || !asciiLetter(s[i]) {
		return 0
	}
	for i < len(s) && (isASCIIAlnum(s[i]) || s[i] == '-') {
		i++
	}
	rest := s[i:]
	for len(rest) > 0 {
		before := len(rest)
		rest = strings.TrimLeft(rest, ws)
		if rest == "" {
			break
		}
		if rest[0] == '>' {
			return len(s) - len(rest) + 1
		}
		if !closing && strings.HasPrefix(rest, "/>") {
			return len(s) - len(rest) + 2
		}
		// A name must be separated from the tag or prior value by space.
		if closing || len(rest) == before {
			break
		}
		if !asciiLetter(rest[0]) && rest[0] != '_' && rest[0] != ':' {
			break
		}
		end := 1
		for end < len(rest) && (isASCIIAlnum(rest[end]) || strings.IndexByte("_.:-", rest[end]) >= 0) {
			end++
		}
		var attr *string
		if attrs != nil {
			name := rest[:end]
			switch {
			case strings.EqualFold(name, "href"):
				attrs.href = true
			case !attrs.hasAlt && strings.EqualFold(name, "alt"):
				attr = &attrs.alt
				attrs.hasAlt = true
			case !attrs.hasID && strings.EqualFold(name, "id"):
				attr = &attrs.id
				attrs.hasID = true
			case !attrs.hasName && strings.EqualFold(name, "name"):
				attr = &attrs.name
				attrs.hasName = true
			}
		}
		tail := rest[end:]
		valueStart, assigned := strings.CutPrefix(strings.TrimLeft(tail, ws), "=")
		if !assigned {
			rest = tail
			continue
		}
		rest = strings.TrimLeft(valueStart, ws)
		if rest == "" {
			break
		}
		var value string
		if q := rest[0]; q == '"' || q == '\'' {
			value, rest, _ = strings.Cut(rest[1:], string(q))
		} else {
			end = strings.IndexAny(rest, ws+"\"'=<>`")
			if end <= 0 {
				break
			}
			value, rest = rest[:end], rest[end:]
		}
		if attr != nil {
			*attr = value
		}
	}
	return 0
}

// The block parser normalizes CR and CRLF before scanning link whitespace.
func linkSpace(s string, i int) int {
	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	if i < len(s) && (s[i] == '\n' || s[i] == '\r') {
		if s[i] == '\r' && i+1 < len(s) && s[i+1] == '\n' {
			i++
		}
		i++
		for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
			i++
		}
	}
	return i
}

// Only skip a complete destination and optional title. Otherwise the
// delimiters in a malformed link are part of the paragraph.
func inlineLinkTail(s string) int {
	i := linkSpace(s, 1)
	if i < len(s) && s[i] == '<' {
		i++
		for i < len(s) && s[i] != '>' {
			if s[i] == '<' || s[i] == '\n' || s[i] == '\r' {
				return 0
			}
			if s[i] == '\\' && i+1 < len(s) && (s[i+1] == '<' || s[i+1] == '>' || s[i+1] == '\\') {
				i++
			}
			i++
		}
		if i == len(s) {
			return 0
		}
		i++
	} else {
		level := 0
		for i < len(s) && s[i] > ' ' && s[i] != 127 {
			switch s[i] {
			case '\\':
				if i+1 < len(s) && (s[i+1] == '(' || s[i+1] == ')' || s[i+1] == '\\') {
					i++
				}
			case '(':
				level++
				if level > 32 {
					return 0
				}
			case ')':
				if level == 0 {
					return i + 1
				}
				level--
			}
			i++
		}
		if level != 0 {
			return 0
		}
	}
	j := linkSpace(s, i)
	if j > i && j < len(s) && (s[j] == '"' || s[j] == '\'' || s[j] == '(') {
		quote := s[j]
		if quote == '(' {
			quote = ')'
		}
		j++
		for j < len(s) && s[j] != quote {
			if quote == ')' && s[j] == '(' {
				return 0
			}
			if s[j] == '\\' {
				j++
			}
			j++
		}
		j = linkSpace(s, j+1)
	}
	if j < len(s) && s[j] == ')' {
		return j + 1
	}
	return 0
}
