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
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	if strings.TrimSpace(normalized) == "" {
		return nil
	}

	lines := strings.Split(normalized, "\n")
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

	for _, line := range lines {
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

// ParseInline parses inline **strong**, *emphasis*, and `code` spans in O(N)
// single-pass time. Unclosed markers remain literal text.
func ParseInline(s string) []InlineRun {
	if s == "" {
		return nil
	}
	var runs []InlineRun
	appendRun := func(kind RunKind, text string) {
		if text == "" {
			return
		}
		if kind == RunText && len(runs) > 0 && runs[len(runs)-1].Kind == RunText {
			runs[len(runs)-1].Text += text
			return
		}
		runs = append(runs, InlineRun{Kind: kind, Text: text})
	}

	i := 0
	plainStart := 0
	n := len(s)
	for i < n {
		switch s[i] {
		case '`':
			end := strings.IndexByte(s[i+1:], '`')
			if end > 0 {
				appendRun(RunText, s[plainStart:i])
				appendRun(RunCode, s[i+1:i+1+end])
				i = i + 1 + end + 1
				plainStart = i
				continue
			}
		case '*':
			if i+1 < n && s[i+1] == '*' {
				end := strings.Index(s[i+2:], "**")
				if end > 0 {
					appendRun(RunText, s[plainStart:i])
					appendRun(RunStrong, s[i+2:i+2+end])
					i = i + 2 + end + 2
					plainStart = i
					continue
				}
			} else {
				// Avoid matching a solitary '*' followed by space (e.g. "2 * 3").
				if i+1 < n && s[i+1] != ' ' && s[i+1] != '*' {
					end := strings.IndexByte(s[i+1:], '*')
					if end > 0 && s[i+end] != ' ' {
						appendRun(RunText, s[plainStart:i])
						appendRun(RunEmphasis, s[i+1:i+1+end])
						i = i + 1 + end + 1
						plainStart = i
						continue
					}
				}
			}
		}
		i++
	}
	appendRun(RunText, s[plainStart:])
	return runs
}

// PlainText strips lightweight Markdown delimiters and joins readable content
// into a single plain string suitable for accessible descriptions.
func PlainText(raw string) string {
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
