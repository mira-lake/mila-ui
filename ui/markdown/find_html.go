package markdown

import (
	"html"
	"strings"

	s "github.com/egoist/mygo/style"
)

type inlineHTMLState struct{ open map[string]int }

func imageAlt(tag string) string {
	var attrs tagAttrs
	if inlineTag(tag, &attrs) == 0 || attrs.alt == "" {
		return "image"
	}
	return html.UnescapeString(attrs.alt)
}

func (h *inlineHTMLState) apply(raw string) string {
	tag := strings.Trim(raw, "<>/ \t\n")
	if i := strings.IndexAny(tag, " \t\n"); i >= 0 {
		tag = tag[:i]
	}
	t := strings.ToLower(tag)
	closing := strings.HasPrefix(raw, "</")
	switch t {
	case "br":
		return "\n"
	case "img":
		if !closing {
			return "[" + imageAlt(raw) + "]"
		}
	case "picture", "source", "u", "ins", "mark":
	case "a":
		if closing {
			if h.open[t] == 0 {
				return raw
			}
		} else {
			var attrs tagAttrs
			if inlineTag(raw, &attrs) == 0 || attrs.href || strings.TrimSpace(html.UnescapeString(attrs.id)) == "" && strings.TrimSpace(html.UnescapeString(attrs.name)) == "" {
				return raw
			}
		}
		fallthrough
	case "b", "strong", "i", "em", "s", "del", "strike", "code", "kbd", "samp", "sub", "sup", "small":
		if closing {
			if h.open[t] > 1 {
				h.open[t]--
			} else {
				delete(h.open, t)
			}
		} else if !strings.HasSuffix(raw, "/>") {
			if h.open == nil {
				h.open = make(map[string]int)
			}
			h.open[t]++
		}
	default:
		return raw
	}
	return ""
}

func (h *inlineHTMLState) applyStyle(fr inlineFrame, strongW s.Weight) inlineFrame {
	for t := range h.open {
		switch t {
		case "b", "strong":
			fr.weight = strongW
		case "i", "em":
			fr.italic = true
		case "s", "del", "strike":
			fr.strike = true
		case "code", "kbd", "samp":
			fr.code = true
		case "sub", "sup", "small":
			fr.sub = true
		}
	}
	return fr
}
