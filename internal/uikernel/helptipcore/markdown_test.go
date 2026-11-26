package helptipcore

import (
	"slices"
	"testing"
)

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

	plain := PlainText("Keep **focus** and type `.`")
	if plain != "Keep focus and type ." {
		t.Fatalf("PlainText = %q", plain)
	}
}
