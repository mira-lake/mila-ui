package helptipcore

import "strings"

// BlockKind classifies one vertical block inside lightweight help Markdown.
type BlockKind uint8

const (
	// BlockParagraph represents one wrapped prose paragraph.
	BlockParagraph BlockKind = iota
	// BlockBullet represents one unordered list item ("- ", "* ", or "• ").
	BlockBullet
	// BlockRule represents a horizontal divider line ("---" or "***").
	BlockRule
)

// RunKind classifies one inline text style run.
type RunKind uint8

const (
	// RunText is regular body prose.
	RunText RunKind = iota
	// RunStrong is bold emphasized prose delimited by **...**.
	RunStrong
	// RunEmphasis is italic prose delimited by *...*.
	RunEmphasis
	// RunCode is an inline monospace code or key span delimited by `...`.
	RunCode
)

// InlineRun holds one contiguous styled text run inside a parsed block.
type InlineRun struct {
	Kind RunKind
	Text string
}

// Block holds one parsed vertical block in display order.
type Block struct {
	Kind BlockKind
	Runs []InlineRun
}

// ParseBlocks parses compact help Markdown into ordered paragraphs, bullet
// items, and horizontal rules. Consecutive prose lines merge into one
// paragraph; blank lines separate paragraphs. Malformed or unclosed inline
// delimiters fall back safely to literal text without error.
func ParseBlocks(raw string) []Block {
	if strings.TrimSpace(raw) == "" {
		return nil
	}

	var blocks []Block
	var paraBuf strings.Builder

	flushPara := func() {
		if paraBuf.Len() == 0 {
			return
		}
		blocks = append(blocks, Block{
			Kind: BlockParagraph,
			Runs: ParseInline(paraBuf.String()),
		})
		paraBuf.Reset()
	}

	for rem := raw; len(rem) > 0; {
		end := strings.IndexAny(rem, "\r\n")
		var line string
		if end < 0 {
			line = rem
			rem = ""
		} else {
			line = rem[:end]
			if rem[end] == '\r' && end+1 < len(rem) && rem[end+1] == '\n' {
				rem = rem[end+2:]
			} else {
				rem = rem[end+1:]
			}
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			flushPara()
			continue
		}
		if isRuleLine(trimmed) {
			flushPara()
			blocks = append(blocks, Block{Kind: BlockRule})
			continue
		}
		if bulletText, ok := stripBulletPrefix(trimmed); ok {
			flushPara()
			if bulletText != "" {
				blocks = append(blocks, Block{
					Kind: BlockBullet,
					Runs: ParseInline(bulletText),
				})
			}
			continue
		}
		if paraBuf.Len() > 0 {
			paraBuf.WriteByte(' ')
		}
		paraBuf.WriteString(trimmed)
	}
	flushPara()
	return blocks
}

func isRuleLine(trimmed string) bool {
	if len(trimmed) < 3 {
		return false
	}
	ch := trimmed[0]
	if ch != '-' && ch != '*' && ch != '_' {
		return false
	}
	count := 0
	for i := 0; i < len(trimmed); i++ {
		if trimmed[i] == ch {
			count++
		} else if trimmed[i] != ' ' {
			return false
		}
	}
	return count >= 3
}

func stripBulletPrefix(trimmed string) (string, bool) {
	switch {
	case strings.HasPrefix(trimmed, "- "):
		return strings.TrimSpace(trimmed[2:]), true
	case strings.HasPrefix(trimmed, "* "):
		return strings.TrimSpace(trimmed[2:]), true
	case strings.HasPrefix(trimmed, "• "):
		return strings.TrimSpace(trimmed[len("• "):]), true
	default:
		return "", false
	}
}

type inlineTokKind uint8

const (
	tokText inlineTokKind = iota
	tokCode
	tokStars
)

type inlineTok struct {
	kind  inlineTokKind
	text  string
	count int // contiguous '*' count for tokStars
}

// ParseInline parses inline **strong**, *emphasis*, and `code` spans in O(N)
// time. Backslash escapes (\*, \`, \\) emit literal delimiters while leaving
// unrelated backslashes (such as Windows paths) untouched. Backtick code spans
// are delimited atomically before matching equal-width asterisk runs so
// asterisks inside code never close outer emphasis, and unclosed or unsupported
// marker runs (such as ***) fall back verbatim to literal text.
func ParseInline(s string) []InlineRun {
	if s == "" {
		return nil
	}

	// Pass 1: tokenize into literal text, atomic single-backtick code spans,
	// and contiguous asterisk runs.
	var toks []inlineTok
	var joined strings.Builder
	// Keep borrowing the first piece until another piece needs joining.
	extend := func(dst *string, piece string) {
		if joined.Len() == 0 {
			joined.WriteString(*dst)
		}
		joined.WriteString(piece)
		*dst = joined.String()
	}
	pushText := func(t string) {
		if t == "" {
			return
		}
		if len(toks) > 0 && toks[len(toks)-1].kind == tokText {
			extend(&toks[len(toks)-1].text, t)
			return
		}
		joined.Reset()
		toks = append(toks, inlineTok{kind: tokText, text: t})
	}

	n := len(s)
	plainStart := 0
	flushPlain := func(end int) {
		if end > plainStart {
			pushText(s[plainStart:end])
		}
	}

	for i := 0; i < n; {
		switch s[i] {
		case '\\':
			if i+1 < n {
				next := s[i+1]
				if next == '*' || next == '`' || next == '\\' {
					flushPlain(i)
					pushText(s[i+1 : i+2])
					i += 2
					plainStart = i
					continue
				}
			}
			i++
		case '`':
			// Consume full contiguous backtick run; only single-backtick
			// non-empty spans with a matching single closing backtick become code.
			j := i
			for j < n && s[j] == '`' {
				j++
			}
			runLen := j - i
			if runLen == 1 {
				end := findSingleClosingBacktick(s, j)
				if end > j {
					flushPlain(i)
					toks = append(toks, inlineTok{kind: tokCode, text: s[j:end]})
					i = end + 1
					plainStart = i
					continue
				}
			}
			// Multi-backtick, empty ``, or unclosed `: keep the entire run literal.
			i = j
		case '*':
			j := i
			for j < n && s[j] == '*' {
				j++
			}
			if j-i >= 3 {
				i = j
				continue
			}
			flushPlain(i)
			toks = append(toks, inlineTok{kind: tokStars, text: s[i:j], count: j - i})
			i = j
			plainStart = i
		default:
			i++
		}
	}
	flushPlain(n)

	// Pass 2: match equal-width asterisk delimiters (width 1 or 2) without
	// consuming partial runs or allowing code-span asterisks to interfere.
	var runs []InlineRun
	appendRun := func(kind RunKind, text string) {
		if text == "" {
			return
		}
		if len(runs) > 0 && runs[len(runs)-1].Kind == kind && kind != RunCode {
			extend(&runs[len(runs)-1].Text, text)
			return
		}
		joined.Reset()
		runs = append(runs, InlineRun{Kind: kind, Text: text})
	}

	for i := 0; i < len(toks); {
		tk := toks[i]
		switch tk.kind {
		case tokText:
			appendRun(RunText, tk.text)
			i++
		case tokCode:
			appendRun(RunCode, tk.text)
			i++
		case tokStars:
			if tk.count == 2 {
				if closeIdx := findMatchingStars(toks, i, 2); closeIdx > i+1 {
					for k := i + 1; k < closeIdx; k++ {
						if toks[k].kind == tokCode {
							appendRun(RunCode, toks[k].text)
						} else {
							appendRun(RunStrong, toks[k].text)
						}
					}
					i = closeIdx + 1
					continue
				}
			} else if tk.count == 1 && !startsWithSpace(toks, i+1) {
				if closeIdx := findMatchingStars(toks, i, 1); closeIdx > i+1 && !endsWithSpace(toks, closeIdx-1) {
					for k := i + 1; k < closeIdx; k++ {
						if toks[k].kind == tokCode {
							appendRun(RunCode, toks[k].text)
						} else {
							appendRun(RunEmphasis, toks[k].text)
						}
					}
					i = closeIdx + 1
					continue
				}
			}
			// Unsupported width (e.g. ***) or unmatched delimiter stays literal.
			appendRun(RunText, tk.text)
			i++
		}
	}
	return runs
}

func findSingleClosingBacktick(s string, start int) int {
	n := len(s)
	for i := start; i < n; {
		if s[i] != '`' {
			i++
			continue
		}
		j := i
		for j < n && s[j] == '`' {
			j++
		}
		if j-i == 1 {
			return i
		}
		// Skip multi-backtick runs without splitting them.
		i = j
	}
	return -1
}

func findMatchingStars(toks []inlineTok, openIdx, width int) int {
	for j := openIdx + 1; j < len(toks); j++ {
		if toks[j].kind == tokStars && toks[j].count == width {
			return j
		}
	}
	return -1
}

func startsWithSpace(toks []inlineTok, idx int) bool {
	if idx >= len(toks) || toks[idx].kind != tokText || len(toks[idx].text) == 0 {
		return false
	}
	return toks[idx].text[0] == ' ' || toks[idx].text[0] == '\t'
}

func endsWithSpace(toks []inlineTok, idx int) bool {
	if idx < 0 || idx >= len(toks) || toks[idx].kind != tokText || len(toks[idx].text) == 0 {
		return false
	}
	last := toks[idx].text[len(toks[idx].text)-1]
	return last == ' ' || last == '\t'
}

// plainText strips lightweight Markdown delimiters and joins readable content
// into a single plain string suitable for accessible descriptions.
func plainText(raw string) string {
	blocks := ParseBlocks(raw)
	if len(blocks) == 0 {
		return ""
	}
	var parts []string
	for _, b := range blocks {
		if b.Kind == BlockRule {
			continue
		}
		var sb strings.Builder
		for _, r := range b.Runs {
			sb.WriteString(r.Text)
		}
		if t := strings.TrimSpace(sb.String()); t != "" {
			parts = append(parts, t)
		}
	}
	return strings.Join(parts, " ")
}
