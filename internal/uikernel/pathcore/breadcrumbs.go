package pathcore

import "strings"

// Breadcrumbs converts path into ordered clickable ancestor segments. When
// homePath is supplied and path is inside homePath, the prefix collapses to a
// single home segment ("~") pointing at homePath.
func Breadcrumbs(raw, homePath string, style Style) []Segment {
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
	segs := make([]Segment, 0, strings.Count(norm[start:], sep)+2)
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
