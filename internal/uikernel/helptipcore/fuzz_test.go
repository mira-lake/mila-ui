package helptipcore

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

type refTokKind uint8

const (
	refTokText refTokKind = iota
	refTokCode
	refTokStars
)

type refTok struct {
	kind  refTokKind
	text  string
	count int
}

// refParseInline is an independent specification-level reference parser for
// lightweight inline Markdown without caching or buffer-borrowing optimizations.
func refParseInline(s string) []InlineRun {
	if s == "" {
		return nil
	}
	var toks []refTok
	var textBuf strings.Builder
	flushText := func() {
		if textBuf.Len() == 0 {
			return
		}
		toks = append(toks, refTok{kind: refTokText, text: textBuf.String()})
		textBuf.Reset()
	}
	pushText := func(seg string) {
		if seg == "" {
			return
		}
		textBuf.WriteString(seg)
	}

	n := len(s)
	// Precompute the next standalone single backtick at or after each byte
	// index right-to-left in O(N) time, independent of ParseInline's scanner.
	nextSingleTick := make([]int, n+1)
	nextSingleTick[n] = -1
	nextPos := -1
	for idx := n - 1; idx >= 0; idx-- {
		if s[idx] == '`' &&
			(idx == 0 || s[idx-1] != '`') &&
			(idx+1 == n || s[idx+1] != '`') {
			nextPos = idx
		}
		nextSingleTick[idx] = nextPos
	}

	for i := 0; i < n; {
		switch s[i] {
		case '\\':
			if i+1 < n && (s[i+1] == '*' || s[i+1] == '`' || s[i+1] == '\\') {
				pushText(s[i+1 : i+2])
				i += 2
			} else {
				pushText("\\")
				i++
			}
		case '`':
			j := i
			for j < n && s[j] == '`' {
				j++
			}
			if j-i == 1 {
				if closePos := nextSingleTick[j]; closePos > j {
					flushText()
					toks = append(toks, refTok{kind: refTokCode, text: s[j:closePos]})
					i = closePos + 1
					continue
				}
			}
			pushText(s[i:j])
			i = j
		case '*':
			j := i
			for j < n && s[j] == '*' {
				j++
			}
			if j-i == 1 || j-i == 2 {
				flushText()
				toks = append(toks, refTok{kind: refTokStars, text: s[i:j], count: j - i})
			} else {
				pushText(s[i:j])
			}
			i = j
		default:
			pushText(s[i : i+1])
			i++
		}
	}
	flushText()

	var runs []InlineRun
	var runBuf strings.Builder
	var runKind RunKind
	hasRun := false
	flushRun := func() {
		if !hasRun {
			return
		}
		runs = append(runs, InlineRun{Kind: runKind, Text: runBuf.String()})
		runBuf.Reset()
		hasRun = false
	}
	emit := func(kind RunKind, text string) {
		if text == "" {
			return
		}
		if hasRun && runKind == kind && kind != RunCode {
			runBuf.WriteString(text)
			return
		}
		flushRun()
		runKind = kind
		runBuf.WriteString(text)
		hasRun = true
	}

	startsSpace := func(idx int) bool {
		if idx >= len(toks) || toks[idx].kind != refTokText || len(toks[idx].text) == 0 {
			return false
		}
		c := toks[idx].text[0]
		return c == ' ' || c == '\t'
	}
	endsSpace := func(idx int) bool {
		if idx < 0 || idx >= len(toks) || toks[idx].kind != refTokText || len(toks[idx].text) == 0 {
			return false
		}
		c := toks[idx].text[len(toks[idx].text)-1]
		return c == ' ' || c == '\t'
	}
	findStar := func(from, width int) int {
		for j := from + 1; j < len(toks); j++ {
			if toks[j].kind == refTokStars && toks[j].count == width {
				return j
			}
		}
		return -1
	}

	for i := 0; i < len(toks); {
		tk := toks[i]
		switch tk.kind {
		case refTokText:
			emit(RunText, tk.text)
			i++
		case refTokCode:
			emit(RunCode, tk.text)
			i++
		case refTokStars:
			if tk.count == 2 {
				if j := findStar(i, 2); j > i+1 {
					for k := i + 1; k < j; k++ {
						if toks[k].kind == refTokCode {
							emit(RunCode, toks[k].text)
						} else {
							emit(RunStrong, toks[k].text)
						}
					}
					i = j + 1
					continue
				}
			} else if tk.count == 1 && !startsSpace(i+1) {
				if j := findStar(i, 1); j > i+1 && !endsSpace(j-1) {
					for k := i + 1; k < j; k++ {
						if toks[k].kind == refTokCode {
							emit(RunCode, toks[k].text)
						} else {
							emit(RunEmphasis, toks[k].text)
						}
					}
					i = j + 1
					continue
				}
			}
			emit(RunText, tk.text)
			i++
		}
	}
	flushRun()
	return runs
}

func refParseBlocks(raw string) []Block {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	var blocks []Block
	var para []string
	flush := func() {
		if len(para) == 0 {
			return
		}
		blocks = append(blocks, Block{
			Kind: BlockParagraph,
			Runs: refParseInline(strings.Join(para, " ")),
		})
		para = para[:0]
	}

	isRule := func(trimmed string) bool {
		if len(trimmed) < 3 {
			return false
		}
		ch := trimmed[0]
		if ch != '-' && ch != '*' && ch != '_' {
			return false
		}
		cnt := 0
		for i := range len(trimmed) {
			if trimmed[i] == ch {
				cnt++
			} else if trimmed[i] != ' ' {
				return false
			}
		}
		return cnt >= 3
	}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			flush()
			continue
		}
		if isRule(trimmed) {
			flush()
			blocks = append(blocks, Block{Kind: BlockRule})
			continue
		}
		var bullet string
		isBullet := false
		for _, prefix := range []string{"- ", "* ", "• "} {
			if strings.HasPrefix(trimmed, prefix) {
				bullet = strings.TrimSpace(trimmed[len(prefix):])
				isBullet = true
				break
			}
		}
		if isBullet {
			flush()
			if bullet != "" {
				blocks = append(blocks, Block{
					Kind: BlockBullet,
					Runs: refParseInline(bullet),
				})
			}
			continue
		}
		para = append(para, trimmed)
	}
	flush()
	return blocks
}

func isByteSubsequence(sub, full string) bool {
	j := 0
	for i := 0; i < len(full) && j < len(sub); i++ {
		if full[i] == sub[j] {
			j++
		}
	}
	return j == len(sub)
}

func escapeInlineDelims(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := range len(s) {
		c := s[i]
		if c == '\\' || c == '*' || c == '`' {
			b.WriteByte('\\')
		}
		b.WriteByte(c)
	}
	return b.String()
}

func FuzzParseInline(f *testing.F) {
	f.Add("")
	f.Add("Press `Tab` to **drill in** or *preview* `~/workspaces`.")
	f.Add("Unclosed **bold and `code with 2 * 3")
	f.Add("**甲 `**` 乙** ***triple*** **a *b** c* empty `` ticks")
	f.Add(`\*not italic\* and \` + "`code`" + ` and \\ and C:\Workspaces`)
	f.Add("\\``a\\``b`c")
	f.Add("`a\\``b\\``c")
	f.Add(strings.Repeat("*a ", 128))
	f.Add(strings.Repeat("\\``a", 128))
	f.Add(strings.Repeat("`", 128))
	f.Add(strings.Repeat("**", 128))
	f.Add(strings.Repeat("*`a`*", 64))
	f.Add("*\ta\t* *a\t* *\ta* **\ta\t**")
	f.Add("invalid\xff**bold\xfe**`code\x00`*em\x80*")
	f.Add("[link](url) > quote # heading _under_ __double__")

	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 4096 {
			return
		}
		got := ParseInline(s)
		want := refParseInline(s)
		if !slices.Equal(got, want) {
			t.Fatalf("ParseInline(%q) mismatch:\n got: %+v\nwant: %+v", s, got, want)
		}
		if again := ParseInline(s); !slices.Equal(got, again) {
			t.Fatalf("ParseInline(%q) non-deterministic", s)
		}

		if s == "" {
			if len(got) != 0 {
				t.Fatalf("empty string yielded runs: %+v", got)
			}
			return
		}
		if len(got) == 0 {
			t.Fatalf("non-empty input %q yielded zero runs", s)
		}

		validInputUTF8 := utf8.ValidString(s)
		var joined strings.Builder
		for i, r := range got {
			if r.Text == "" {
				t.Fatalf("run[%d] has empty text in %+v for %q", i, got, s)
			}
			if r.Kind > RunCode {
				t.Fatalf("run[%d] invalid kind %d", i, r.Kind)
			}
			if i > 0 && r.Kind == got[i-1].Kind && r.Kind != RunCode {
				t.Fatalf("adjacent non-code runs[%d,%d] not coalesced: %+v", i-1, i, got)
			}
			if validInputUTF8 && !utf8.ValidString(r.Text) {
				t.Fatalf("valid UTF-8 input %q produced invalid UTF-8 run[%d]=%q", s, i, r.Text)
			}
			joined.WriteString(r.Text)
		}
		plain := joined.String()
		if len(plain) > len(s) {
			t.Fatalf("plain output expanded beyond input: len(%q)=%d > len(%q)=%d", plain, len(plain), s, len(s))
		}
		if !isByteSubsequence(plain, s) {
			t.Fatalf("plain output %q is not a byte subsequence of %q", plain, s)
		}

		// Escaping every active delimiter must round-trip losslessly as one RunText.
		escaped := escapeInlineDelims(s)
		lit := ParseInline(escaped)
		if len(lit) != 1 || lit[0].Kind != RunText || lit[0].Text != s {
			t.Fatalf("escaped round-trip failed for %q: escaped=%q got=%+v", s, escaped, lit)
		}
	})
}

func FuzzParseBlocks(f *testing.F) {
	f.Add("")
	f.Add("   \r\n\t\n  ")
	f.Add("First line\nwrapped second line.\n\n---\n\n- Use **Tab**\n* Use `Backspace`\n• Bullet three\n\nFinal.")
	f.Add("line1\r\nline2\rline3\n---\r\n***\r___\n- - -\n")
	f.Add("- \n* \n• \n--\n**\n__\n")
	f.Add(strings.Repeat("- item **a** *b* `c`\n", 64))
	f.Add("> quote\n# heading\n[a](b)\n```\ncode\n```\n")
	f.Add("bad\xffline\r\n- bullet\xfe\r---\n")

	f.Fuzz(func(t *testing.T, raw string) {
		if len(raw) > 4096 {
			return
		}
		got := ParseBlocks(raw)
		want := refParseBlocks(raw)
		if len(got) != len(want) {
			t.Fatalf("ParseBlocks(%q) block count=%d want %d:\n got=%+v\nwant=%+v", raw, len(got), len(want), got, want)
		}
		for i := range got {
			if got[i].Kind != want[i].Kind || !slices.Equal(got[i].Runs, want[i].Runs) {
				t.Fatalf("ParseBlocks(%q) block[%d] mismatch:\n got=%+v\nwant=%+v", raw, i, got[i], want[i])
			}
		}

		if strings.TrimSpace(raw) == "" {
			if len(got) != 0 {
				t.Fatalf("whitespace-only input produced blocks: %+v", got)
			}
			return
		}

		validInputUTF8 := utf8.ValidString(raw)
		for i, b := range got {
			switch b.Kind {
			case BlockRule:
				if len(b.Runs) != 0 {
					t.Fatalf("block[%d] rule has non-empty runs: %+v", i, b.Runs)
				}
			case BlockParagraph, BlockBullet:
				if len(b.Runs) == 0 {
					t.Fatalf("block[%d] kind=%d has empty runs", i, b.Kind)
				}
				for j, r := range b.Runs {
					if r.Text == "" {
						t.Fatalf("block[%d].Runs[%d] empty text", i, j)
					}
					if validInputUTF8 && !utf8.ValidString(r.Text) {
						t.Fatalf("valid UTF-8 input produced invalid UTF-8 run in block[%d].Runs[%d]: %q", i, j, r.Text)
					}
				}
			default:
				t.Fatalf("block[%d] unknown kind %d", i, b.Kind)
			}
		}

		// Leading/trailing blank-line invariance.
		padded := ParseBlocks("\n\r\n" + raw + "\r\n\n")
		if !blocksEqual(got, padded) {
			t.Fatalf("blank-line padding altered ParseBlocks(%q)", raw)
		}

		// Line-ending equivalence (LF == CRLF == CR) when input contains no '\r'.
		if !strings.ContainsRune(raw, '\r') {
			crlf := ParseBlocks(strings.ReplaceAll(raw, "\n", "\r\n"))
			if !blocksEqual(got, crlf) {
				t.Fatalf("LF vs CRLF mismatch for %q", raw)
			}
			cr := ParseBlocks(strings.ReplaceAll(raw, "\n", "\r"))
			if !blocksEqual(got, cr) {
				t.Fatalf("LF vs CR mismatch for %q", raw)
			}
		}
	})
}

func blocksEqual(a, b []Block) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Kind != b[i].Kind || !slices.Equal(a[i].Runs, b[i].Runs) {
			return false
		}
	}
	return true
}

func TestRefParseInlineMatchesProductionOn4KiBEscapedBackticks(t *testing.T) {
	input := strings.Repeat("\\``a", 1024) // 4 KiB
	got := ParseInline(input)
	want := refParseInline(input)
	if !slices.Equal(got, want) {
		t.Fatalf("4 KiB escaped-backtick mismatch: got=%d runs want=%d runs", len(got), len(want))
	}
	if len(got) != 1 || got[0].Kind != RunText || got[0].Text != strings.Repeat("``a", 1024) {
		t.Fatalf("unexpected 4 KiB escaped-backtick output: len=%d", len(got))
	}
}

func BenchmarkRefParseInlineEscapedBackticks(b *testing.B) {
	for _, kib := range []int{1, 2, 4} {
		input := strings.Repeat("\\``a", kib*256)
		b.Run(fmt.Sprintf("%dKiB", kib), func(b *testing.B) {
			for b.Loop() {
				_ = refParseInline(input)
			}
		})
	}
}
