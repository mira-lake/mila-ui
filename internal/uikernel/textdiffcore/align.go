package textdiffcore

import (
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const (
	alignMaxLookaheadLines = 20000
	alignLookaheadWindow   = 32
)

// AlignIgnoreWhitespace replaces lines in oldText that match a nearby line in
// newText after trimming and collapsing horizontal ASCII whitespace, preserving
// newText verbatim so indentation and syntax highlighting remain readable.
// When inputs exceed the bounded lookahead line count, alignment falls back to
// linear lockstep comparison.
func AlignIgnoreWhitespace(oldText, newText string) (alignedOld, alignedNew string) {
	if oldText == "" || newText == "" || oldText == newText {
		return oldText, newText
	}
	oldLines := splitLinesPreserveEnding(oldText)
	newLines := splitLinesPreserveEnding(newText)
	oldKeys := make([]string, len(oldLines))
	for i, line := range oldLines {
		oldKeys[i] = canonicalDiffLine(line)
	}
	newKeys := make([]string, len(newLines))
	for j, line := range newLines {
		newKeys[j] = canonicalDiffLine(line)
	}

	out := kernelbase.StringsClone(oldLines)
	allowLookahead := len(oldLines) <= alignMaxLookaheadLines && len(newLines) <= alignMaxLookaheadLines
	assignMatched := func(i, j int) {
		replacement := newLines[j]
		if i < len(oldLines)-1 && !strings.HasSuffix(replacement, "\n") {
			replacement += "\n"
		}
		out[i] = replacement
	}

	i, j := 0, 0
	for i < len(oldLines) && j < len(newLines) {
		if oldKeys[i] == newKeys[j] {
			assignMatched(i, j)
			i++
			j++
			continue
		}
		if !allowLookahead {
			i++
			j++
			continue
		}
		bestI, bestJ, bestDist := -1, -1, alignLookaheadWindow*2+1
		maxI := min(len(oldLines), i+alignLookaheadWindow)
		maxJ := min(len(newLines), j+alignLookaheadWindow)
		for di := i; di < maxI; di++ {
			for dj := j; dj < maxJ; dj++ {
				if di == i && dj == j {
					continue
				}
				dist := (di - i) + (dj - j)
				if dist >= bestDist {
					break
				}
				if oldKeys[di] == newKeys[dj] {
					bestI, bestJ, bestDist = di, dj, dist
					break
				}
			}
		}
		if bestI < 0 {
			i++
			j++
			continue
		}
		i, j = bestI, bestJ
	}
	return strings.Join(out, ""), newText
}

func splitLinesPreserveEnding(text string) []string {
	lines := strings.SplitAfter(text, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func canonicalDiffLine(line string) string {
	trimmed := strings.Trim(line, " \t\r\n")
	if trimmed == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(len(trimmed))
	inSpace := false
	for i := 0; i < len(trimmed); i++ {
		ch := trimmed[i]
		if ch == ' ' || ch == '\t' {
			if !inSpace {
				b.WriteByte(' ')
				inSpace = true
			}
			continue
		}
		inSpace = false
		b.WriteByte(ch)
	}
	return b.String()
}
