package mdroundtrip

import (
	"strings"
	"testing"
)

func TestBlockBoundaries(t *testing.T) {
	diagram := Report{CodeFenceCount: 1, HasMermaid: true}
	two := Report{CodeFenceCount: 2, HasMermaid: true}
	html := Report{HasHTMLBlocks: true}
	for _, tc := range []struct {
		name, raw string
		want      Report
	}{
		{"quote marker inside fence", "~~~text\n> ~~~\n~~~\n~~~mermaid\nA\n~~~", two},
		{"nested quote marker inside fence", "> ~~~\n> > ~~~\n> ~~~\n> ~~~mermaid", two},
		{"quote marker inside html", "<div>\n>\n~~~mermaid", html},
		{"quote marker inside quoted html", "> <x>\n> >\n> ~~~mermaid", html},
		{"bullet", "- ~~~mermaid\n  graph TD\n  ~~~", diagram},
		{"ordered", "12) ~~~mermaid\n    graph TD\n    ~~~", diagram},
		{"continuation", "123. text\n     ~~~mermaid\n     ~~~", diagram},
		{"lazy list tag", "- a\n<x y=\"\">\n", Report{}},
		{"lazy list fence", "12. a\nlazy\n\n    ~~~mermaid\n    ~~~", diagram},
		{"lazy quote tag", "> a\n<x>\n", Report{}},
		{"lazy nested list", "> 12. a\n> lazy\n>\n>     ~~~mermaid\n>     ~~~", diagram},
		{"lazy indented line", "123. a\n    lazy\n\n     ~~~mermaid", diagram},
		{"lazy table header", "- a\nA | B\n  --- | ---", Report{HasTables: true}},
		{"unmatched table delimiter", "- A | B\n--- | ---", Report{}},
		{"lazy equals", "> a\n===\n<x>", Report{}},
		{"blank ends quote", "> a\n\n<x>", html},
		{"block interrupts list", "12. a\n<div>\n\n    ~~~mermaid", html},
		{"heading interrupts list", "12. a\n# title\n\n    ~~~mermaid", Report{}},
		{"fence interrupts list", "12. a\n~~~mermaid\n~~~", diagram},
		{"sibling ordered item", "12. a\n13. ~~~mermaid\n    ~~~", diagram},
		{"nested list", "- item\n  + item\n\n    ~~~mermaid\n    ~~~", diagram},
		{"quoted list", "> 1. ~~~go\n>    > ~~~\n>    ~~~\n> 2. ~~~mermaid", two},
		{"list quote", "- > ~~~\n  > contents\n  ~~~mermaid", two},
		{"sibling ends fence", "* ~~~\n\n  ~~~mermaid\n* ~~~mermaid", two},
		{"dedent ends fence", "- ~~~\n~~~mermaid", two},
		{"list inside code", "~~~\n- ~~~mermaid\n~~~", Report{CodeFenceCount: 1}},
		{"tab padding", "-\t~~~mermaid\n\t~~~", diagram},
		{"indented code in list", "-     ~~~mermaid", Report{}},
		{"ordered paragraph continuation", "a\n2. ~~~mermaid", Report{}},
		{"long marker", "1234567890. ~~~mermaid", Report{}},
		{"thematic break", "- - -\n    ~~~mermaid", Report{}},
		{"setext", "Title\n  ==== \t\n<x-widget>", html},
		{"short setext", "Title\n-\n<x-widget>", html},
		{"two dashes", "Title\n--\n<x-widget>", html},
		{"invalid setext", "Title\n= =\n<x-widget>", Report{}},
		{"second table", "A | B\n--- | ---\n\nC | D\n--- | ---\n<x-widget>", Report{HasTables: true, HasHTMLBlocks: true}},
		{"closing tag", "</script>", html},
		{"closing textarea", "</TEXTAREA > ", html},
		{"closing tag in paragraph", "a\n</script>", Report{}},
		{"mixed case end", "<pre>\n</x></StYle>\n~~~mermaid", Report{HasHTMLBlocks: true, CodeFenceCount: 1, HasMermaid: true}},
		{"carriage returns", "text\r~~~mermaid\rA\r~~~\r", diagram},
		{"mixed line endings", "A | B\r\n-|-\r~~~mermaid\n~~~", Report{HasTables: true, CodeFenceCount: 1, HasMermaid: true}},
		{"empty header", "|   |   |\n|---|---|\n| A | B |", Report{HasTables: true}},
		{"short delimiter", "A | B\n- | -", Report{HasTables: true}},
		{"lone pipe", "|\n|---|", Report{}},
		{"escaped pipe", "a\\|b|c\n-|-", Report{HasTables: true}},
		{"even escapes", "a\\\\|b\n-|-", Report{HasTables: true}},
		{"escaped last pipe", "|a\\|\n|-|", Report{HasTables: true}},
		{"empty delimiter cell", "a|b\n|-||", Report{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := Inspect(tc.raw); got != tc.want {
				t.Errorf("Inspect(%q) = %+v, want %+v", tc.raw, got, tc.want)
			}
		})
	}
}

func TestInspectAllocations(t *testing.T) {
	for name, raw := range map[string]string{
		"delimiter": "text\n-" + strings.Repeat("|", 4096),
		"header":    strings.Repeat("|", 4096) + "\n-|-",
		"info":      "~~~mermaid" + strings.Repeat(" x", 4096),
		"html":      "<pre>\n" + strings.Repeat("A", 4096) + "</pre>",
	} {
		if got := testing.AllocsPerRun(5, func() { Inspect(raw) }); got != 0 {
			t.Errorf("%s: got %g allocations, want zero", name, got)
		}
	}
}

func BenchmarkInspect(b *testing.B) {
	pipes := strings.Repeat("|", 1<<20)
	for _, tc := range []struct{ name, raw string }{
		{"Delimiter", "text\n-" + pipes + "\n"},
		{"Header", pipes + "\n-|-"},
		{"Info", "~~~mermaid" + strings.Repeat(" x", 1<<19)},
		{"HTML", "<pre>\n" + strings.Repeat("A", 1<<20) + "</pre>"},
		{"Indent", strings.Repeat("\t", 1<<20) + "x"},
		{"Frontmatter", "---\n" + strings.Repeat("x", 1<<20) + "\n---\n"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				Inspect(tc.raw)
			}
		})
	}
}

func BenchmarkCountWordsAndRunes(b *testing.B) {
	for _, tc := range []struct{ name, text string }{
		{"English", "the quick brown fox "},
		{"Chinese", "你好世界"},
		{"Mixed", "你好 world "},
	} {
		b.Run(tc.name, func(b *testing.B) {
			s := strings.Repeat(tc.text, 4096)
			for b.Loop() {
				CountWordsAndRunes(s)
			}
		})
	}
}

func TestContainerDepth(t *testing.T) {
	limit := strings.Repeat("> ", 100)
	lossy := Report{HasTables: true, HasHTMLBlocks: true, HasMermaid: true}
	for _, tc := range []struct {
		name, raw string
		want      Report
	}{
		{"at limit", limit + "text", Report{}},
		{"fence at limit", limit + "~~~go\n" + limit + "> text\n" + limit + "~~~", Report{CodeFenceCount: 1}},
		{"quote overflow", limit + "> ~~~mermaid", lossy},
		{"list overflow", strings.Repeat("- ", 101) + "text", lossy},
		{"mixed overflow", limit + "1. text", lossy},
		{"overflow then dedent", limit + "> text\n~~~go\n~~~", Report{HasTables: true, HasHTMLBlocks: true, HasMermaid: true, CodeFenceCount: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := Inspect(tc.raw); got != tc.want {
				t.Errorf("Inspect() = %+v, want %+v", got, tc.want)
			}
		})
	}
}
