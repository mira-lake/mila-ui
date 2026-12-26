package helptipcore

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func BenchmarkParseInline(b *testing.B) {
	for _, n := range []int{512, 2048, 8192} {
		for _, tc := range []struct{ name, piece string }{
			{"Escaped", "\\*"},
			{"Literal", "***a"},
			{"EscapedBackticks", "\\``a"},
		} {
			b.Run(fmt.Sprintf("%s/%d", tc.name, n), func(b *testing.B) {
				input := strings.Repeat(tc.piece, n)
				for b.Loop() {
					ParseInline(input)
				}
			})
		}
	}
}

func TestParseInlineEscapedBacktickRuns(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		want  []InlineRun
	}{
		{
			name:  "repeated escaped double backticks stay literal",
			input: strings.Repeat("\\``a", 256),
			want:  []InlineRun{{Kind: RunText, Text: strings.Repeat("``a", 256)}},
		},
		{
			name:  "escaped double backticks followed by closing single backtick",
			input: "\\``a `b`",
			want: []InlineRun{
				{Kind: RunText, Text: "`"},
				{Kind: RunCode, Text: "a "},
				{Kind: RunText, Text: "b`"},
			},
		},
		{
			name:  "escaped double backticks then later closing single backtick",
			input: "\\``a\\``b`c",
			want: []InlineRun{
				{Kind: RunText, Text: "`"},
				{Kind: RunCode, Text: "a\\``b"},
				{Kind: RunText, Text: "c"},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := ParseInline(tc.input)
			if !slices.Equal(got, tc.want) {
				t.Fatalf("ParseInline(%q) = %+v, want %+v", tc.input, got, tc.want)
			}
		})
	}
}

func TestParseInlineCoalescesEscapesAndLiteralMarkers(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{strings.Repeat("\\*", 512), strings.Repeat("*", 512)},
		{strings.Repeat("***a", 512), strings.Repeat("***a", 512)},
	} {
		got := ParseInline(tc.input)
		if len(got) != 1 || got[0] != (InlineRun{Kind: RunText, Text: tc.want}) {
			t.Fatalf("literal text did not coalesce: %+v", got)
		}
	}
}

func TestParseInlineStylesAndFallback(t *testing.T) {
	runs := ParseInline("Press `Tab` to **drill in** or *preview* `~/workspaces`.")
	want := []InlineRun{
		{Kind: RunText, Text: "Press "},
		{Kind: RunCode, Text: "Tab"},
		{Kind: RunText, Text: " to "},
		{Kind: RunStrong, Text: "drill in"},
		{Kind: RunText, Text: " or "},
		{Kind: RunEmphasis, Text: "preview"},
		{Kind: RunText, Text: " "},
		{Kind: RunCode, Text: "~/workspaces"},
		{Kind: RunText, Text: "."},
	}
	if !slices.Equal(runs, want) {
		t.Fatalf("ParseInline mismatch:\n got: %+v\nwant: %+v", runs, want)
	}

	// Unclosed markers and math multiplication stay literal without panic.
	lit := ParseInline("Unclosed **bold and `code with 2 * 3")
	if len(lit) != 1 || lit[0].Kind != RunText || lit[0].Text != "Unclosed **bold and `code with 2 * 3" {
		t.Fatalf("unclosed markers should stay literal text, got %+v", lit)
	}

	// CJK + inline code and bold.
	cjk := ParseInline("支持实时模糊过滤，**左右方向键**始终留给文本光标，输入 `.` 临时显示隐藏项。")
	if len(cjk) != 5 || cjk[1].Kind != RunStrong || cjk[1].Text != "左右方向键" || cjk[3].Kind != RunCode || cjk[3].Text != "." {
		t.Fatalf("unexpected CJK runs: %+v", cjk)
	}
}

func TestParseBlocksParagraphsBulletsAndRules(t *testing.T) {
	src := `
First line
wrapped second line.

---

- Use **Tab** or ` + "`/`" + ` to drill in
* Use ` + "`Backspace`" + ` on empty filter

Final note.
`
	blocks := ParseBlocks(src)
	if len(blocks) != 5 {
		t.Fatalf("expected 5 blocks, got %d: %+v", len(blocks), blocks)
	}
	if blocks[0].Kind != BlockParagraph || blocks[0].Runs[0].Text != "First line wrapped second line." {
		t.Fatalf("block 0 = %+v", blocks[0])
	}
	if blocks[1].Kind != BlockRule {
		t.Fatalf("block 1 should be rule, got %+v", blocks[1])
	}
	if blocks[2].Kind != BlockBullet || blocks[3].Kind != BlockBullet {
		t.Fatalf("blocks 2,3 should be bullets, got %+v %+v", blocks[2], blocks[3])
	}
	if blocks[4].Kind != BlockParagraph || blocks[4].Runs[0].Text != "Final note." {
		t.Fatalf("block 4 = %+v", blocks[4])
	}
}

func TestParseInlineEdgeCasesPreserveLiteralText(t *testing.T) {
	cases := []struct {
		name      string
		input     string
		wantRuns  []InlineRun
		wantPlain string
	}{
		{
			name:      "incomplete bold with trailing single star",
			input:     "**甲*",
			wantRuns:  []InlineRun{{Kind: RunText, Text: "**甲*"}},
			wantPlain: "**甲*",
		},
		{
			name:  "code span with double stars inside bold",
			input: "**甲 `**` 乙**",
			wantRuns: []InlineRun{
				{Kind: RunStrong, Text: "甲 "},
				{Kind: RunCode, Text: "**"},
				{Kind: RunStrong, Text: " 乙"},
			},
			wantPlain: "甲 ** 乙",
		},
		{
			name:      "triple asterisks stay literal",
			input:     "***triple***",
			wantRuns:  []InlineRun{{Kind: RunText, Text: "***triple***"}},
			wantPlain: "***triple***",
		},
		{
			name:  "cross-nested star inside bold stays lossless",
			input: "**a *b** c*",
			wantRuns: []InlineRun{
				{Kind: RunStrong, Text: "a *b"},
				{Kind: RunText, Text: " c*"},
			},
			wantPlain: "a *b c*",
		},
		{
			name:      "empty backticks stay literal",
			input:     "empty `` ticks",
			wantRuns:  []InlineRun{{Kind: RunText, Text: "empty `` ticks"}},
			wantPlain: "empty `` ticks",
		},
		{
			name:      "escaped delimiters stay literal",
			input:     `\*not italic\* and \` + "`code`" + ` and \\`,
			wantRuns:  []InlineRun{{Kind: RunText, Text: "*not italic* and `code` and \\"}},
			wantPlain: "*not italic* and `code` and \\",
		},
		{
			name:      "windows path backslashes untouched",
			input:     `C:\Workspaces\mila-ui`,
			wantRuns:  []InlineRun{{Kind: RunText, Text: `C:\Workspaces\mila-ui`}},
			wantPlain: `C:\Workspaces\mila-ui`,
		},
		{
			name:      "math multiplication stays literal",
			input:     "2 * 3 * 4",
			wantRuns:  []InlineRun{{Kind: RunText, Text: "2 * 3 * 4"}},
			wantPlain: "2 * 3 * 4",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ParseInline(tc.input)
			if !slices.Equal(got, tc.wantRuns) {
				t.Fatalf("ParseInline(%q):\n got: %+v\nwant: %+v", tc.input, got, tc.wantRuns)
			}
			var joined string
			for _, run := range got {
				joined += run.Text
			}
			if joined != tc.wantPlain {
				t.Fatalf("joined ParseInline(%q) = %q, want %q", tc.input, joined, tc.wantPlain)
			}
		})
	}
}

func TestParseInlineLiteralStarsInStyles(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  []InlineRun
	}{
		{" *** a **** ", []InlineRun{{RunText, " *** a **** "}}},
		{"*a *** b* / **c **** d**", []InlineRun{{RunEmphasis, "a *** b"}, {RunText, " / "}, {RunStrong, "c **** d"}}},
		{"**a \\* *** `***` b**", []InlineRun{{RunStrong, "a * *** "}, {RunCode, "***"}, {RunStrong, " b"}}},
		{"* a *** b* *a *** b *", []InlineRun{{RunText, "* a *** b* *a *** b *"}}},
	} {
		if got := ParseInline(tc.input); !slices.Equal(got, tc.want) {
			t.Errorf("%q: %+v want %+v", tc.input, got, tc.want)
		}
	}
}
