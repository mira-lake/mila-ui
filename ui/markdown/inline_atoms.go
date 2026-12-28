package markdown

import "strings"

func asciiLetter(c byte) bool  { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
func isASCIIAlnum(c byte) bool { return asciiLetter(c) || c >= '0' && c <= '9' }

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
