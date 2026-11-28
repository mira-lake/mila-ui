package pathcore

import (
	"strings"
)

// Breadcrumbs converts path into ordered clickable ancestor segments. When
// homePath is supplied and path is inside homePath, the prefix collapses to a
// single home segment ("~") pointing at homePath.
func Breadcrumbs(raw, homePath string, style Style) []Segment {
	resolved := ResolveStyle(style, raw, homePath)
	norm := Normalize(raw, resolved)
	if norm == "" {
		return nil
	}
	sep := Separator(resolved)

	// Check home collapsing when homePath is an explicit absolute path.
	if homePath != "" {
		normHome := Normalize(homePath, resolved)
		if normHome != "" && normHome != "~" {
			if EqualPath(norm, normHome, resolved) {
				return []Segment{{Label: "~", Path: normHome, IsHome: true}}
			}
			if tail, ok := trimPathPrefix(norm, normHome, resolved); ok {
				segs := []Segment{{Label: "~", Path: normHome, IsHome: true}}
				cur := normHome
				for _, part := range strings.Split(tail, sep) {
					if part == "" {
						continue
					}
					cur = Join(cur, part, resolved)
					segs = append(segs, Segment{Label: part, Path: cur})
				}
				return segs
			}
		}
	}

	if resolved == StyleWindows {
		return windowsBreadcrumbs(norm)
	}
	return posixBreadcrumbs(norm)
}

func posixBreadcrumbs(norm string) []Segment {
	if norm == "/" {
		return []Segment{{Label: "/", Path: "/", IsRoot: true}}
	}
	if norm == "~" {
		return []Segment{{Label: "~", Path: "~", IsHome: true}}
	}
	var segs []Segment
	var cur, rest string
	switch {
	case strings.HasPrefix(norm, "/"):
		segs = append(segs, Segment{Label: "/", Path: "/", IsRoot: true})
		cur = "/"
		rest = strings.TrimPrefix(norm, "/")
	case strings.HasPrefix(norm, "~/"):
		segs = append(segs, Segment{Label: "~", Path: "~", IsHome: true})
		cur = "~"
		rest = strings.TrimPrefix(norm, "~/")
	default:
		rest = norm
	}
	for _, part := range strings.Split(rest, "/") {
		if part == "" {
			continue
		}
		if cur == "" {
			cur = part
		} else {
			cur = Join(cur, part, StylePOSIX)
		}
		segs = append(segs, Segment{Label: part, Path: cur})
	}
	return segs
}

func windowsBreadcrumbs(norm string) []Segment {
	if norm == "~" {
		return []Segment{{Label: "~", Path: "~", IsHome: true}}
	}
	if norm == `\` {
		return []Segment{{Label: `\`, Path: `\`, IsRoot: true}}
	}
	var segs []Segment
	var cur, rest string
	switch {
	case hasUNCPrefix(norm):
		parts := strings.Split(strings.TrimPrefix(norm, `\\`), `\`)
		if len(parts) < 2 {
			return []Segment{{Label: norm, Path: norm, IsRoot: true}}
		}
		root := `\\` + parts[0] + `\` + parts[1]
		segs = append(segs, Segment{Label: root, Path: root, IsRoot: true})
		cur = root
		for _, part := range parts[2:] {
			if part == "" {
				continue
			}
			cur = cur + `\` + part
			segs = append(segs, Segment{Label: part, Path: cur})
		}
		return segs
	case strings.HasPrefix(norm, `\`):
		cur, rest = `\`, norm[1:]
		segs = append(segs, Segment{Label: cur, Path: cur, IsRoot: true})
	case hasWindowsDrive(norm):
		root := norm[:3]
		segs = append(segs, Segment{Label: root, Path: root, IsRoot: true})
		cur = root
		rest = norm[3:]
	case strings.HasPrefix(norm, `~\`):
		segs = append(segs, Segment{Label: "~", Path: "~", IsHome: true})
		cur = "~"
		rest = strings.TrimPrefix(norm, `~\`)
	default:
		rest = norm
	}
	for _, part := range strings.Split(rest, `\`) {
		if part == "" {
			continue
		}
		if cur == "" {
			cur = part
		} else {
			cur = Join(cur, part, StyleWindows)
		}
		segs = append(segs, Segment{Label: part, Path: cur})
	}
	return segs
}
