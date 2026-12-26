package pathcore

import (
	"math"
	"strings"
)

// SplitDisplayPath normalizes path separators to '/', trims surrounding
// whitespace and trailing slashes, and splits raw into its basename and parent
// directory. Top-level entries (and paths with no parent segment) return an
// empty dir.
func SplitDisplayPath(raw string) (name, dir string) {
	cleaned := strings.TrimSpace(strings.ReplaceAll(raw, `\`, "/"))
	cleaned = strings.TrimRight(cleaned, "/")
	if cleaned == "" {
		return "", ""
	}
	idx := strings.LastIndexByte(cleaned, '/')
	if idx < 0 {
		return cleaned, ""
	}
	name = cleaned[idx+1:]
	dir = strings.TrimRight(cleaned[:idx], "/")
	return name, dir
}

// CompactDirectory shortens a slash-separated directory path to fit within
// maxWidth by replacing leading segments with "…/" while keeping as many
// trailing segments visible as fit under measure. When dir is empty, measure
// is nil, maxWidth is non-positive/NaN/Inf, dir already fits, or dir has only
// one segment, dir is returned unchanged. The last segment is always kept,
// even when the display must clip it to fit.
func CompactDirectory(dir string, maxWidth float32, measure func(string) float32) string {
	if dir == "" || measure == nil || maxWidth <= 0 || math.IsInf(float64(maxWidth), 0) || math.IsNaN(float64(maxWidth)) {
		return dir
	}
	if measure(dir) <= maxWidth {
		return dir
	}
	trimmed := strings.TrimRight(dir, "/")
	if trimmed == "" {
		return dir
	}
	lastSlash := strings.LastIndexByte(trimmed, '/')
	if lastSlash <= 0 {
		return dir
	}
	best := "…/" + trimmed[lastSlash+1:]
	pos := lastSlash
	for pos > 0 {
		prev := strings.LastIndexByte(trimmed[:pos], '/')
		if prev <= 0 {
			break
		}
		candidate := "…/" + trimmed[prev+1:]
		if measure(candidate) <= maxWidth {
			best = candidate
			pos = prev
		} else {
			break
		}
	}
	return best
}
