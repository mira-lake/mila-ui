package mdroundtrip

import "strings"

type htmlBlockKind uint8

const (
	htmlNone htmlBlockKind = iota
	htmlType1
	htmlType2
	htmlType3
	htmlType4
	htmlType5
	htmlType6
	htmlType7
)

// CommonMark §4.6 type 1 raw HTML block tags.
func isHTMLType1Tag(tag string) bool {
	switch tag {
	case "pre", "script", "style", "textarea":
		return true
	default:
		return false
	}
}

// CommonMark §4.6 type 6 block-level HTML tags.
func isHTMLType6Tag(tag string) bool {
	switch tag {
	case "address", "article", "aside", "base",
		"basefont", "blockquote", "body", "caption",
		"center", "col", "colgroup", "dd",
		"details", "dialog", "dir", "div",
		"dl", "dt", "fieldset", "figcaption",
		"figure", "footer", "form", "frame",
		"frameset", "h1", "h2", "h3",
		"h4", "h5", "h6", "head",
		"header", "hr", "html", "iframe",
		"legend", "li", "link", "main",
		"menu", "menuitem", "nav", "noframes",
		"ol", "optgroup", "option", "p",
		"param", "search", "section", "summary",
		"table", "tbody", "td", "tfoot",
		"th", "thead", "title", "tr",
		"track", "ul":
		return true
	default:
		return false
	}
}

// matchHTMLBlockStart checks CommonMark §4.6 start conditions (types 1-7).
func matchHTMLBlockStart(s string, inParagraph bool) htmlBlockKind {
	if len(s) == 0 || s[0] != '<' {
		return htmlNone
	}
	if strings.HasPrefix(s, "<!--") {
		return htmlType2
	}
	if strings.HasPrefix(s, "<?") {
		return htmlType3
	}
	if strings.HasPrefix(s, "<![CDATA[") {
		return htmlType5
	}
	if len(s) >= 3 && s[1] == '!' && isASCIIAlpha(s[2]) {
		return htmlType4
	}

	closing := len(s) > 1 && s[1] == '/'
	nameStart := 1
	if closing {
		nameStart = 2
	}
	if nameStart >= len(s) || !isASCIIAlpha(s[nameStart]) {
		return htmlNone
	}
	i := nameStart + 1
	for i < len(s) && (isASCIIAlphaNum(s[i]) || s[i] == '-') {
		i++
	}
	tag := strings.ToLower(s[nameStart:i])

	// Type 1: opening <pre>, <script>, <style>, <textarea> followed by space, tab, '>', or EOL.
	if !closing && isHTMLType1Tag(tag) {
		if i == len(s) || s[i] == ' ' || s[i] == '\t' || s[i] == '>' {
			return htmlType1
		}
	}

	// Type 6: standard block tag (open or close) followed by space, tab, EOL, '>', or '/>'.
	if isHTMLType6Tag(tag) {
		if i == len(s) || s[i] == ' ' || s[i] == '\t' || s[i] == '>' || (s[i] == '/' && i+1 < len(s) && s[i+1] == '>') {
			return htmlType6
		}
	}

	// Type 7: complete standalone open or closing tag (excluding type 1 openings),
	// followed only by optional spaces/tabs. Cannot interrupt a paragraph.
	if !inParagraph && (closing || !isHTMLType1Tag(tag)) && isStandaloneCompleteTag(s, closing, i) {
		return htmlType7
	}
	return htmlNone
}

func htmlBlockClosesOnLine(kind htmlBlockKind, rest string) bool {
	switch kind {
	case htmlType1:
		for {
			_, tail, found := strings.Cut(rest, "</")
			if !found {
				return false
			}
			for _, end := range [...]string{"pre>", "script>", "style>", "textarea>"} {
				if len(tail) >= len(end) && strings.EqualFold(tail[:len(end)], end) {
					return true
				}
			}
			rest = tail
		}
	case htmlType6, htmlType7:
		return isBlankLine(rest)
	case htmlType2:
		return strings.Contains(rest, "-->")
	case htmlType3:
		return strings.Contains(rest, "?>")
	case htmlType4:
		return strings.IndexByte(rest, '>') >= 0
	case htmlType5:
		return strings.Contains(rest, "]]>")
	default:
		return false
	}
}

// isStandaloneCompleteTag matches the remainder of a CommonMark §6.6 open or
// closing HTML tag after the tag name at index i, followed only by horizontal
// whitespace to end of line.
func isStandaloneCompleteTag(s string, closing bool, i int) bool {
	if closing {
		for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
			i++
		}
		if i >= len(s) || s[i] != '>' {
			return false
		}
		return isBlankLine(s[i+1:])
	}
	for {
		wsStart := i
		for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
			i++
		}
		if i >= len(s) {
			return false
		}
		if s[i] == '>' {
			return isBlankLine(s[i+1:])
		}
		if s[i] == '/' {
			if i+1 < len(s) && s[i+1] == '>' {
				return isBlankLine(s[i+2:])
			}
			return false
		}
		// Each attribute must be separated by whitespace.
		if i == wsStart || !isAttrNameStart(s[i]) {
			return false
		}
		i++
		for i < len(s) && isAttrNameChar(s[i]) {
			i++
		}
		eqPos := i
		for eqPos < len(s) && (s[eqPos] == ' ' || s[eqPos] == '\t') {
			eqPos++
		}
		if eqPos < len(s) && s[eqPos] == '=' {
			i = eqPos + 1
			for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
				i++
			}
			if i >= len(s) {
				return false
			}
			switch s[i] {
			case '\'', '"':
				quote := s[i]
				i++
				closeIdx := strings.IndexByte(s[i:], quote)
				if closeIdx < 0 {
					return false
				}
				i += closeIdx + 1
			default:
				valStart := i
				for i < len(s) && !isUnquotedAttrStop(s[i]) {
					i++
				}
				if i == valStart {
					return false
				}
			}
		}
	}
}

func isASCIIAlpha(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func isASCIIAlphaNum(b byte) bool {
	return isASCIIAlpha(b) || (b >= '0' && b <= '9')
}

func isAttrNameStart(b byte) bool {
	return isASCIIAlpha(b) || b == '_' || b == ':'
}

func isAttrNameChar(b byte) bool {
	return isASCIIAlphaNum(b) || b == '_' || b == '.' || b == ':' || b == '-'
}

func isUnquotedAttrStop(b byte) bool {
	switch b {
	case ' ', '\t', '"', '\'', '=', '<', '>', '`':
		return true
	}
	return false
}
