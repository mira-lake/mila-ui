package markdown

import (
	"fmt"
	"strings"
	"testing"

	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
)

func TestFlowWidthSampleKeepsMovementUntilPublication(t *testing.T) {
	var sample readerWidthSample
	sample.observe(748.75, false)
	sample.observe(780, false)
	sample.observe(749, true)
	if !sample.moving || sample.latest != 749 {
		t.Fatal("returning to the previous width hid movement within one update")
	}
	sample.observe(749.25, false)
	sample.observe(749, true)
	if sample.moving || sample.latest != 749 {
		t.Fatal("subpixel variation prevented the next update from settling")
	}
}

func TestFlowPreservesBlockStructure(t *testing.T) {
	blocks := []string{
		"## A heading", "  A paragraph and [a link](/guide).", "Indented\n--------",
		"    first\n    # code\n    | literal |", "> Quote\n>\n> - a\n>   - nested",
		"  ~~~go\n# inside\n---\n| a | b |\n~~~", "1. One\n   1. One a\n2. Two",
		"| Field | Value |\n| ---- | ---: |\n| key | 42 |", "中文\n换行",
		"***", "- [x] Done\n- [ ] More", "$$\nx^2\n$$", "###### Last",
	}
	// Vary the split point so every block can start a new section.
	for i := range blocks {
		body := strings.Join(blocks, "\n\n") + "\n\n"
		src := strings.Repeat(body, 6) + "~~~go\n# unfinished\n"
		if i%2 != 0 {
			src = strings.ReplaceAll(src, "\n", "\r\n")
		}
		doc := parser.Parse(src)
		flow := splitFlow(doc, &nativemd.Theme{FontSize: 16, BlockSpacing: 0.75})
		if flow == nil {
			t.Fatalf("no sections starting with block %d", i)
		}
		next, offset := 1, 0
		for n, section := range flow.sections {
			if !strings.HasPrefix(src[offset:], section.text) || section.sealed != (n+1 < len(flow.sections)) {
				t.Fatalf("broken source or tail at block %d", next)
			}
			part := parser.Parse(section.text)
			for j := 1; j < part.Len(); j++ {
				if next >= doc.Len() {
					t.Fatalf("extra block in section %d", n)
				}
				a, b := part.Block(j), doc.Block(next)
				if a.Kind != b.Kind || a.Level != b.Level || a.Start+offset != b.Start || a.End+offset != b.End || a.Next-j != b.Next-next || a.Tight != b.Tight {
					t.Fatalf("section %d block %d (%s at %d), want %s at %d", n, next, a.Kind, a.Start+offset, b.Kind, b.Start)
				}
				next++
			}
			offset += len(section.text)
		}
		if next != doc.Len() || offset != len(src) {
			t.Fatal("lost source blocks")
		}
		blocks = append(blocks[1:], blocks[0])
	}
}

func TestFlowAppendedSourceMatchesWholeDocument(t *testing.T) {
	var st State
	var raw strings.Builder
	for i := range 40 {
		fmt.Fprintf(&raw, "### 配置 %d\n\n中文\n换行\n\n|a|b|\n|---|---|\n|%d|", i, i)
		for _, end := range []string{"", "输出|\n\n", "~~~text\n保持\n换行\n", "~~~\n\n"} {
			raw.WriteString(end)
			got := st.renderSource(raw.String())
			var fresh State
			want := fresh.renderSource(raw.String())
			if got != want || st.document(got).Len() != parser.Parse(want).Len() {
				t.Fatalf("diverged after %d bytes", raw.Len())
			}
		}
	}
	if got := st.renderSource("新\n文"); got != "新文" || st.document(got).Len() != 2 {
		t.Fatalf("replacement read old blocks: %q", got)
	}
	st.Reset()
	if st.parsed != nil {
		t.Fatal("retained a document after reset")
	}
}
