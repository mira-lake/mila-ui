package pathcore

import (
	"strings"
	"unicode"
)

// Existing paths retain leading spaces. Trim the same suffix on every
// component so appending a separator cannot change a directory's identity.
func windowsSegment(s string) string {
	if len(s) > 0 && s[len(s)-1] > ' ' && s[len(s)-1] <= unicode.MaxASCII {
		return s
	}
	return strings.TrimRightFunc(s, unicode.IsSpace)
}

// windowsRootLen locates an anchor after separator conversion. A UNC path
// keeps both the server and the share, including incomplete input.
func windowsRootLen(s string) int {
	switch {
	case hasUNCPrefix(s):
		end := 2
		for range 2 {
			for end < len(s) && s[end] == '\\' {
				end++
			}
			for end < len(s) && s[end] != '\\' {
				end++
			}
		}
		return end
	case HasWindowsDrive(s):
		return min(3, len(s))
	case strings.HasPrefix(s, `\`), s == "~", strings.HasPrefix(s, `~\`):
		return 1
	}
	return 0
}

func normalizeWindows(s string) string {
	clean := strings.ReplaceAll(windowsSegment(s), "/", `\`)
	n := windowsRootLen(clean)
	root := clean[:n]
	switch {
	case hasUNCPrefix(root):
		server, share, _ := strings.Cut(strings.TrimLeft(root, `\`), `\`)
		server = windowsSegment(server)
		share = windowsSegment(strings.TrimLeft(share, `\`))
		root = joinRaw(`\\`+server, share, StyleWindows)
	case HasWindowsDrive(root):
		if len(root) == 2 || root[0] >= 'a' {
			root = strings.ToUpper(root[:1]) + `:\`
		}
	}
	start := n
	if start > 0 && start < len(clean) && clean[start] == '\\' && clean[start-1] != '\\' {
		start++
	}
	rest := strings.TrimRight(clean[start:], `\`)
	if rest == "" {
		return root
	}
	// Reuse canonical components instead of splitting and joining the same
	// strings again on each navigation step.
	if canonicalWindowsTail(rest) {
		if root == clean[:n] {
			return clean[:start+len(rest)]
		}
		return joinRaw(root, rest, StyleWindows)
	}
	parts := strings.Split(rest, `\`)
	for i, part := range parts {
		parts[i] = windowsSegment(part)
	}
	segs := collapseSegments(parts, root != "")
	if root != "" {
		return joinRaw(root, strings.Join(segs, `\`), StyleWindows)
	}
	if len(segs) == 0 {
		return "."
	}
	if HasWindowsDrive(segs[0]) {
		return strings.ToUpper(segs[0]) + `\` + strings.Join(segs[1:], `\`)
	}
	return relativeSpelling(strings.Join(segs, `\`), StyleWindows)
}

func canonicalWindowsTail(rest string) bool {
	for part := range strings.SplitSeq(rest, `\`) {
		if part == "" || part == "." || part == ".." || windowsSegment(part) != part {
			return false
		}
	}
	return true
}

func equalName(a, b string, style Style) bool {
	if style == StyleWindows {
		return strings.EqualFold(a, b)
	}
	return a == b
}

func windowsReserved(name string) bool {
	if strings.HasSuffix(name, ".") || strings.HasSuffix(name, " ") {
		return true
	}
	base, _, _ := strings.Cut(name, ".")
	switch strings.ToUpper(strings.TrimRight(base, " ")) {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$",
		"COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9", "COM¹", "COM²", "COM³",
		"LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9", "LPT¹", "LPT²", "LPT³":
		return true
	}
	return false
}

// foldWindows chooses one spelling per Unicode simple fold class.
func foldWindows(norm string) string {
	return strings.Map(func(r rune) rune {
		if r > unicode.MaxASCII {
			first := r
			for next := unicode.SimpleFold(r); next != r; next = unicode.SimpleFold(next) {
				first = min(first, next)
			}
			r = first
		}
		if r >= 'A' && r <= 'Z' {
			return r + ('a' - 'A')
		}
		return r
	}, norm)
}
