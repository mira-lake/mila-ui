package markdown

import (
	"html"
	"strings"

	s "github.com/egoist/mygo/style"
)

type inlineHTMLState struct{ open map[string]int }

func imageAlt(tag string) string {
	const ws = " \t\r\n"
	for rest := tag; len(rest) > 0; {
		i := strings.IndexAny(rest, ws)
		if i < 0 {
			break
		}
		rest = strings.TrimLeft(rest[i:], ws)
		end := strings.IndexAny(rest, ws+"=/>")
		if end <= 0 {
			break
		}
		key := rest[:end]
		tail := strings.TrimLeft(rest[end:], ws)
		if !strings.HasPrefix(tail, "=") {
			continue
		}
		rest = strings.TrimLeft(tail[1:], ws)
		if rest == "" {
			break
		}
		var value string
		if q := rest[0]; q == '"' || q == '\'' {
			value, rest, _ = strings.Cut(rest[1:], string(q))
		} else {
			end = strings.IndexAny(rest, ws+">")
			if end < 0 {
				break
			}
			value, rest = rest[:end], rest[end:]
		}
		if strings.EqualFold(key, "alt") {
			if value != "" {
				return html.UnescapeString(value)
			}
			break
		}
	}
	return "image"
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
