package designcore

import (
	"strings"
	"unicode"
)

// DefaultMonoFont selects the platform monospace family.
const DefaultMonoFont = "monospace"

// NormalizeFontStack sanitizes a comma-separated font family list and appends
// an appropriate generic fallback family (DefaultMonoFont when mono is true,
// or "system-ui" for non-empty non-mono stacks lacking a generic family).
func NormalizeFontStack(raw string, mono bool) string {
	var items []string
	generic := false
	for item := range strings.SplitSeq(raw, ",") {
		name := strings.TrimSpace(strings.Map(func(r rune) rune {
			if unicode.IsControl(r) || r == ';' || r == '\'' || r == '"' {
				return -1
			}
			return r
		}, item))
		if name == "" {
			continue
		}
		switch strings.ToLower(name) {
		case "system-ui", "ui-sans-serif", "-apple-system", "blinkmacsystemfont", "sans-serif", "serif", "ui-serif", DefaultMonoFont, "ui-monospace":
			if mono {
				continue
			}
			generic = true
		}
		items = append(items, name)
	}
	if mono {
		items = append(items, DefaultMonoFont)
	} else if len(items) > 0 && !generic {
		items = append(items, "system-ui")
	}
	return strings.Join(items, ", ")
}
