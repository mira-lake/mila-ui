package codeblockcore

import (
	"math"
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const (
	defaultMaxHeight  float32 = 320
	minStandardHeight float32 = 84
	viewportPadding   float32 = 12
	findMinHeight     float32 = 104
)

// NeedsWrappedHeight reports whether auto-height sizing requires querying the
// wrapped bottom pixel coordinate from the editor layout.
func NeedsWrappedHeight(height float32, compactOrEmbedded, wrap bool) bool {
	return !(height > 0 && height <= math.MaxFloat32) && compactOrEmbedded && wrap
}

// ViewportHeight resolves the body viewport height, sanitized max height limit,
// and whether automatic content-based height was selected. Non-finite or
// non-positive inputs fall back to safe defaults.
func ViewportHeight(height, maxHeight, fontSize, lineHeight float32, lines int, compactOrEmbedded bool, wrappedBottom float64) (resolved, limit float32, autoHeight bool) {
	limit = maxHeight
	if !(limit > 0 && limit <= math.MaxFloat32) {
		limit = defaultMaxHeight
	}
	autoHeight = !(height > 0 && height <= math.MaxFloat32)
	if !autoHeight {
		return height, limit, false
	}
	if lines < 0 {
		lines = 0
	}
	fontSize = kernelbase.NonNegFinite32(fontSize)
	lineHeight = kernelbase.NonNegFinite32(lineHeight)
	body := float32(lines) * fontSize * lineHeight
	if !kernelbase.IsFinite32(body) || body < 0 {
		body = math.MaxFloat32
	}
	if compactOrEmbedded {
		if kernelbase.IsFinite64(wrappedBottom) && wrappedBottom > 0 {
			wb := float32(wrappedBottom)
			if !kernelbase.IsFinite32(wb) {
				wb = math.MaxFloat32
			}
			body = max(body, wb)
		}
		return min(body+viewportPadding, limit), limit, true
	}
	return min(max(body+viewportPadding, minStandardHeight), max(limit, minStandardHeight)), limit, true
}

// ExpandHeightForFind ensures an auto-sized compact or embedded block leaves
// space for the two find rows and a visible matching line.
func ExpandHeightForFind(height, limit float32) float32 {
	limit = kernelbase.PosFiniteOrDefault32(limit, defaultMaxHeight)
	height = kernelbase.NonNegFinite32(height)
	return min(max(height, findMinHeight), limit)
}

// DockedFindFits reports whether a docked find bar of measured height barH
// leaves at least one full line of code visible within the block's height
// budget (explicit fixed Height or automatic height cap).
func DockedFindFits(height, maxHeight, fontSize, lineHeight, barH float32, compactOrEmbedded bool) bool {
	barH = kernelbase.NonNegFinite32(barH)
	if barH <= 0 {
		return true
	}
	restH, limit, autoHeight := ViewportHeight(height, maxHeight, fontSize, lineHeight, 1, compactOrEmbedded, 0)
	budget := restH
	if autoHeight {
		budget = max(restH, limit)
	}
	fs := kernelbase.NonNegFinite32(fontSize)
	lhScale := kernelbase.NonNegFinite32(lineHeight)
	if fs <= 0 || lhScale <= 0 {
		return budget > barH
	}
	lh := float64(fs) * float64(lhScale)
	return float64(budget)-float64(barH) >= lh
}

// ClampLineIndex converts a 1-based logical line number to a 0-based index
// clamped to [0, lineCount-1].
func ClampLineIndex(oneBasedLine, lineCount int) int {
	if lineCount <= 0 {
		return 0
	}
	return min(max(oneBasedLine, 1)-1, lineCount-1)
}

// UpperThirdScrollY computes the scroll offset that places lineTop near the
// upper third of viewportHeight, clamped to document bounds [0, maxScroll].
func UpperThirdScrollY(lineTop, totalHeight, viewportHeight float64) float64 {
	if !kernelbase.IsFinite64(lineTop) || !kernelbase.IsFinite64(totalHeight) || !kernelbase.IsFinite64(viewportHeight) || viewportHeight <= 0 {
		return 0
	}
	maxScroll := max(0.0, totalHeight-viewportHeight)
	return max(0.0, min(lineTop-viewportHeight/3.0, maxScroll))
}

// EndScrollY computes the scroll offset showing the end of a document of height
// totalHeight inside viewportHeight, clamped to non-negative values.
func EndScrollY(totalHeight, viewportHeight float64) float64 {
	if !kernelbase.IsFinite64(totalHeight) || !kernelbase.IsFinite64(viewportHeight) {
		return 0
	}
	if viewportHeight < 0 {
		viewportHeight = 0
	}
	return max(0.0, totalHeight-viewportHeight)
}

// AtEnd reports whether a code reader is positioned within one DIP of the
// document end (or has not yet measured a positive viewport).
func AtEnd(ready bool, totalHeight, viewportHeight, scrollY float64) bool {
	if !ready || !kernelbase.IsFinite64(viewportHeight) || viewportHeight <= 0 || !kernelbase.IsFinite64(totalHeight) || !kernelbase.IsFinite64(scrollY) {
		return true
	}
	return totalHeight-viewportHeight-scrollY <= 1
}

// IsDiffLanguage reports whether either the declared or detected language is diff.
func IsDiffLanguage(optionLang, bufferLang string) bool {
	return strings.EqualFold(optionLang, "diff") || strings.EqualFold(bufferLang, "diff")
}

// AccessibleLabel picks the first non-empty label among label, title, and fallback.
func AccessibleLabel(label, title, fallback string) string {
	if label != "" {
		return label
	}
	if title != "" {
		return title
	}
	return fallback
}

// LanguageLabel picks the displayed header language label from the resolved
// buffer language, declared option language, or localized plain-text fallback.
func LanguageLabel(optionLang, detectedLang, plainFallback string) string {
	if detectedLang != "" {
		return detectedLang
	}
	if optionLang != "" {
		return optionLang
	}
	return plainFallback
}

// CompactToolSuffix returns the compact-layout disambiguating suffix for a tool
// label when compact mode is active and title is non-empty.
func CompactToolSuffix(compact bool, title string) string {
	if compact && title != "" {
		return " · " + title
	}
	return ""
}

// CompactToolLabel appends the compact-layout title suffix when compact mode is
// active and title is non-empty, returning baseLabel unchanged otherwise.
func CompactToolLabel(baseLabel string, compact bool, title string) string {
	if compact && title != "" {
		return baseLabel + " · " + title
	}
	return baseLabel
}
