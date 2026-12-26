package pathcore

import "strings"

// Breadcrumbs converts path into ordered clickable ancestor segments. When
// homePath is supplied and path is inside homePath, the prefix collapses to a
// single home segment ("~") pointing at homePath.
func Breadcrumbs(raw, homePath string, style Style) []Segment {
	return breadcrumbs(raw, homePath, style, false)
}

// CompactBreadcrumbs keeps the root, an empty gap, the parent of the
// visible tail, and the last three components when a trail exceeds five.
func CompactBreadcrumbs(raw, homePath string, style Style) []Segment {
	return breadcrumbs(raw, homePath, style, true)
}

func breadcrumbs(raw, homePath string, style Style, compact bool) []Segment {
	style = ResolveStyle(style, raw, homePath)
	norm := Normalize(raw, style)
	if norm == "" {
		return nil
	}
	sep := Separator(style)
	var first Segment
	start := 0
	if home := Normalize(homePath, style); home != "" && home != "~" {
		if equalName(norm, home, style) {
			return []Segment{{Label: "~", Path: home, IsHome: true}}
		}
		if tail, ok := trimPathPrefix(norm, home, style); ok {
			first = Segment{Label: "~", Path: home, IsHome: true}
			// Equivalent Unicode prefixes can differ in byte length.
			start = len(norm) - len(tail)
		}
	}
	if start == 0 {
		switch {
		case style == StyleWindows:
			start = windowsRootLen(norm)
		case strings.HasPrefix(norm, "/"), norm == "~", strings.HasPrefix(norm, "~/"):
			start = 1
		}
		if start > 0 {
			root := norm[:start]
			first = Segment{Label: root, Path: root, IsHome: root == "~", IsRoot: root != "~"}
			if strings.HasPrefix(norm[start:], sep) {
				start++
			}
		}
	}
	count := strings.Count(norm[start:], sep) + 1
	if first.Path != "" {
		count++
	}
	if compact && count > 5 {
		if first.Path == "" {
			label, _, _ := strings.Cut(norm, sep)
			first = Segment{Label: label, Path: label}
		}
		tail := make([]Segment, 6)
		tail[0] = first
		end := len(norm)
		for i := len(tail) - 1; i >= 2; i-- {
			pos := strings.LastIndex(norm[:end], sep)
			tail[i] = Segment{Label: norm[pos+1 : end], Path: norm[:end]}
			end = pos
		}
		return tail
	}
	segs := make([]Segment, 0, count)
	if first.Path != "" {
		segs = append(segs, first)
	}
	if start < len(norm) {
		for part := range strings.SplitSeq(norm[start:], sep) {
			end := start + len(part)
			segs = append(segs, Segment{Label: part, Path: norm[:end]})
			start = end + 1
		}
	}
	return segs
}
