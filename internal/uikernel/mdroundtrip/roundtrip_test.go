package mdroundtrip_test

import (
	"slices"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/mdroundtrip"
)

func TestSplitAndJoinFrontmatter(t *testing.T) {
	cases := []struct {
		name     string
		raw      string
		wantFM   string
		wantBody string
	}{
		{
			name:     "lf frontmatter",
			raw:      "---\ntitle: Notes\ntags: [go, ui]\n---\n\n# Heading\n",
			wantFM:   "---\ntitle: Notes\ntags: [go, ui]\n---\n",
			wantBody: "\n# Heading\n",
		},
		{
			name:     "crlf frontmatter",
			raw:      "---\r\ntitle: Notes\r\n---  \r\nBody",
			wantFM:   "---\r\ntitle: Notes\r\n---  \r\n",
			wantBody: "Body",
		},
		{
			name:     "dot terminator",
			raw:      "---\nauthor: team\n...\nHello\n",
			wantFM:   "---\nauthor: team\n...\n",
			wantBody: "Hello\n",
		},
		{
			name:     "closing delimiter at eof without newline",
			raw:      "---\nonly: meta\n---",
			wantFM:   "---\nonly: meta\n---",
			wantBody: "",
		},
		{
			name:     "unclosed frontmatter returns raw body",
			raw:      "---\ntitle: Broken\n# Heading\n",
			wantFM:   "",
			wantBody: "---\ntitle: Broken\n# Heading\n",
		},
		{
			name:     "horizontal rule later in document is not frontmatter",
			raw:      "# Title\n\n---\n\nBody\n",
			wantFM:   "",
			wantBody: "# Title\n\n---\n\nBody\n",
		},
		{
			name:     "leading blank line prevents frontmatter match",
			raw:      "\n---\ntitle: NotFM\n---\n",
			wantFM:   "",
			wantBody: "\n---\ntitle: NotFM\n---\n",
		},
		{
			name:     "four dashes is not frontmatter",
			raw:      "----\ntitle: NotFM\n----\n",
			wantFM:   "",
			wantBody: "----\ntitle: NotFM\n----\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fm, body := mdroundtrip.SplitFrontmatter(tc.raw)
			if fm != tc.wantFM || body != tc.wantBody {
				t.Fatalf("SplitFrontmatter() = (%q, %q), want (%q, %q)", fm, body, tc.wantFM, tc.wantBody)
			}
			if joined := mdroundtrip.JoinFrontmatter(fm, body); joined != tc.raw {
				t.Fatalf("JoinFrontmatter() roundtrip = %q, want %q", joined, tc.raw)
			}
		})
	}

	if got := mdroundtrip.JoinFrontmatter("---\na: 1\n---", "# Hi"); got != "---\na: 1\n---\n# Hi" {
		t.Fatalf("JoinFrontmatter without trailing newline = %q", got)
	}
	if got := mdroundtrip.JoinFrontmatter("---\na: 1\n---\n", "# Hi"); got != "---\na: 1\n---\n# Hi" {
		t.Fatalf("JoinFrontmatter with trailing newline = %q", got)
	}
	if got := mdroundtrip.JoinFrontmatter("", "body"); got != "body" {
		t.Fatalf("JoinFrontmatter empty fm = %q", got)
	}
	if got := mdroundtrip.JoinFrontmatter("---\na: 1\n---\n", ""); got != "---\na: 1\n---\n" {
		t.Fatalf("JoinFrontmatter empty body = %q", got)
	}
}

func TestFenceLanguageExtractAndInject(t *testing.T) {
	body := "" +
		"Intro\n\n" +
		"```go\n" +
		"package main\n" +
		"```\n\n" +
		"   ~~~json\n" +
		"{\"ok\": true}\n" +
		"~~~\n\n" +
		"````markdown\n" +
		"```python\n" +
		"print(1)\n" +
		"```\n" +
		"````\n\n" +
		"> ```bash\n" +
		"> echo hi\n" +
		"> ```\n\n" +
		"```\n" +
		"plain\n" +
		"```\n\n" +
		"```inline``` not a fence\n"

	wantLangs := []string{"go", "json", "markdown", "bash", ""}
	gotLangs := mdroundtrip.ExtractFenceLanguages(body)
	if !slices.Equal(gotLangs, wantLangs) {
		t.Fatalf("ExtractFenceLanguages() = %q, want %q", gotLangs, wantLangs)
	}

	exported := "" +
		"Intro\n\n" +
		"```\n" +
		"package main\n" +
		"```\n\n" +
		"```\n" +
		"{\"ok\": true}\n" +
		"```\n\n" +
		"````\n" +
		"```python\n" +
		"print(1)\n" +
		"```\n" +
		"````\n\n" +
		"> ```\n" +
		"> echo hi\n" +
		"> ```\n\n" +
		"```\n" +
		"plain\n" +
		"```"

	wantInjected := "" +
		"Intro\n\n" +
		"```go\n" +
		"package main\n" +
		"```\n\n" +
		"```json\n" +
		"{\"ok\": true}\n" +
		"```\n\n" +
		"````markdown\n" +
		"```python\n" +
		"print(1)\n" +
		"```\n" +
		"````\n\n" +
		"> ```bash\n" +
		"> echo hi\n" +
		"> ```\n\n" +
		"```\n" +
		"plain\n" +
		"```"

	gotInjected := mdroundtrip.InjectFenceLanguages(exported, wantLangs)
	if gotInjected != wantInjected {
		t.Fatalf("InjectFenceLanguages() mismatch:\ngot:\n%s\nwant:\n%s", gotInjected, wantInjected)
	}

	// Exiting a blockquote closes an unclosed quoted fence cleanly.
	quoted := "> ```yaml\n> k: v\n\n```toml\na = 1\n```\n"
	if got := mdroundtrip.ExtractFenceLanguages(quoted); !slices.Equal(got, []string{"yaml", "toml"}) {
		t.Fatalf("quoted unclosed fence = %q, want [yaml toml]", got)
	}

	// Preserve existing info string and ignore backticks in backtick fence lang.
	if got := mdroundtrip.InjectFenceLanguages("```rust\nfn main() {}\n```", []string{"go"}); got != "```rust\nfn main() {}\n```" {
		t.Fatalf("InjectFenceLanguages overwrote existing lang: %q", got)
	}
	if got := mdroundtrip.InjectFenceLanguages("```\nx\n```", []string{"bad`lang"}); got != "```\nx\n```" {
		t.Fatalf("InjectFenceLanguages injected invalid backtick info: %q", got)
	}
}

func TestInspect(t *testing.T) {
	t.Run("tables and html inside code blocks are ignored", func(t *testing.T) {
		raw := "" +
			"---\n" +
			"title: Clean\n" +
			"---\n\n" +
			"Paragraph with <u>inline underline</u> and <https://example.test>.\n\n" +
			"```markdown\n" +
			"| Name | Value |\n" +
			"| --- | --- |\n" +
			"| a | 1 |\n" +
			"<details>\n" +
			"<summary>Hidden</summary>\n" +
			"</details>\n" +
			"<!-- comment -->\n" +
			"```\n"
		rep := mdroundtrip.Inspect(raw)
		if !rep.HasFrontmatter || rep.FrontmatterLines != 3 {
			t.Fatalf("frontmatter report = (%v, %d), want (true, 3)", rep.HasFrontmatter, rep.FrontmatterLines)
		}
		if rep.CodeFenceCount != 1 {
			t.Fatalf("CodeFenceCount = %d, want 1", rep.CodeFenceCount)
		}
		if rep.HasTables || rep.HasHTMLBlocks || rep.HasMermaid || rep.HasLossyBlocks() {
			t.Fatalf("unexpected lossy flags inside code block: %+v", rep)
		}
	})

	t.Run("real gfm table with outer pipes", func(t *testing.T) {
		raw := "| Key | Status |\n| :--- | ---: |\n| build | ok |\n"
		rep := mdroundtrip.Inspect(raw)
		if !rep.HasTables || !rep.HasLossyBlocks() {
			t.Fatalf("expected HasTables: %+v", rep)
		}
	})

	t.Run("real gfm table without outer pipes", func(t *testing.T) {
		raw := "Key | Status\n--- | ---\nbuild | ok\n"
		rep := mdroundtrip.Inspect(raw)
		if !rep.HasTables || !rep.HasLossyBlocks() {
			t.Fatalf("expected HasTables without outer pipes: %+v", rep)
		}
	})

	t.Run("single column pipe table", func(t *testing.T) {
		raw := "| Only |\n| --- |\n| value |\n"
		rep := mdroundtrip.Inspect(raw)
		if !rep.HasTables {
			t.Fatalf("expected HasTables for single column: %+v", rep)
		}
	})

	t.Run("mismatched pipe column counts do not trigger table", func(t *testing.T) {
		raw := "| A | B |\n| --- |\n"
		rep := mdroundtrip.Inspect(raw)
		if rep.HasTables {
			t.Fatalf("mismatched columns should not trigger HasTables: %+v", rep)
		}
	})

	t.Run("mermaid fence", func(t *testing.T) {
		raw := "```mermaid\ngraph TD\n  A --> B\n```\n"
		rep := mdroundtrip.Inspect(raw)
		if !rep.HasMermaid || rep.CodeFenceCount != 1 || !rep.HasLossyBlocks() {
			t.Fatalf("expected HasMermaid: %+v", rep)
		}
	})

	t.Run("standalone html blocks", func(t *testing.T) {
		for _, sample := range []string{
			"<details>\n<summary>Info</summary>\n</details>\n",
			"  <div class=\"box\">x</div>\n",
			"<!-- note -->\n",
			"<table><tr><td>1</td></tr></table>\n",
			"<style>.a{}</style>\n",
			"<script>console.log(1)</script>\n",
			"<x-widget>\n",
			"<my-card foo=\"bar\">\n",
			"<!DOCTYPE html>\n",
			"<?xml version=\"1.0\"?>\n",
			"<![CDATA[raw]]>\n",
		} {
			rep := mdroundtrip.Inspect(sample)
			if !rep.HasHTMLBlocks || !rep.HasLossyBlocks() {
				t.Fatalf("sample %q: expected HasHTMLBlocks, got %+v", sample, rep)
			}
		}
	})

	t.Run("custom tag cannot interrupt paragraph", func(t *testing.T) {
		raw := "Paragraph line\n<x-widget>\n"
		rep := mdroundtrip.Inspect(raw)
		if rep.HasHTMLBlocks {
			t.Fatalf("type-7 custom tag interrupted paragraph: %+v", rep)
		}
	})

	t.Run("fences and tables inside html blocks are ignored", func(t *testing.T) {
		raw := "" +
			"<pre>\n" +
			"```go\n" +
			"not a fence\n" +
			"```\n" +
			"| A | B |\n" +
			"| --- | --- |\n" +
			"</pre>\n\n" +
			"<!--\n" +
			"```python\n" +
			"still comment\n" +
			"```\n" +
			"-->\n\n" +
			"```json\n" +
			"{\"ok\": true}\n" +
			"```\n"
		rep := mdroundtrip.Inspect(raw)
		if !rep.HasHTMLBlocks {
			t.Fatalf("expected HasHTMLBlocks: %+v", rep)
		}
		if rep.HasTables {
			t.Fatalf("table inside <pre> should be ignored: %+v", rep)
		}
		if rep.CodeFenceCount != 1 {
			t.Fatalf("CodeFenceCount = %d, want 1", rep.CodeFenceCount)
		}
		if got := mdroundtrip.ExtractFenceLanguages(raw); !slices.Equal(got, []string{"json"}) {
			t.Fatalf("ExtractFenceLanguages() = %q, want [json]", got)
		}
	})

	t.Run("indented pipe tables do not trigger HasTables", func(t *testing.T) {
		for _, sample := range []string{
			"    | A | B |\n    | --- | --- |\n    | 1 | 2 |\n",
			"\t| A | B |\n\t| --- | --- |\n\t| 1 | 2 |\n",
			"# Heading\n    | A | B |\n    | --- | --- |\n",
		} {
			rep := mdroundtrip.Inspect(sample)
			if rep.HasTables || rep.HasLossyBlocks() {
				t.Fatalf("indented table triggered HasTables for %q: %+v", sample, rep)
			}
		}
	})

	t.Run("mermaid exact first-token match", func(t *testing.T) {
		for _, match := range []string{
			"```mermaid\ngraph TD\n```\n",
			"```Mermaid title=\"flow\"\ngraph LR\n```\n",
			"~~~  MERMAID\nsequenceDiagram\n~~~\n",
		} {
			rep := mdroundtrip.Inspect(match)
			if !rep.HasMermaid || rep.CodeFenceCount != 1 {
				t.Fatalf("expected HasMermaid for %q, got %+v", match, rep)
			}
		}
		for _, nonMatch := range []string{
			"```mermaidjs\nconst x = 1\n```\n",
			"```mermaidfoo\nx\n```\n",
		} {
			rep := mdroundtrip.Inspect(nonMatch)
			if rep.HasMermaid || rep.CodeFenceCount != 1 {
				t.Fatalf("unexpected HasMermaid for %q: %+v", nonMatch, rep)
			}
		}
	})
}

func TestExtractCodeBlocksIndentedAndFenced(t *testing.T) {
	body := "" +
		"    indented before\n\n" +
		"```go\n" +
		"package main\n" +
		"func main() {}\n" +
		"```\n\n" +
		"\ttab indented after\n\n" +
		"\tsecond line after blank\n\n" +
		"    \n" +
		"Paragraph line\n" +
		"    indented continuation is not code\n\n" +
		"# Heading\n" +
		"    indented right after heading\n\n" +
		"```rust\n" +
		"```\n"

	want := []mdroundtrip.CodeBlockDesc{
		{Fenced: false, Language: "", LineCount: 1},
		{Fenced: true, Language: "go", LineCount: 2},
		{Fenced: false, Language: "", LineCount: 3},
		{Fenced: false, Language: "", LineCount: 1},
		{Fenced: true, Language: "rust", LineCount: 1},
	}
	got := mdroundtrip.ExtractCodeBlocks(body)
	if !slices.Equal(got, want) {
		t.Fatalf("ExtractCodeBlocks() = %+v, want %+v", got, want)
	}
	if langs := mdroundtrip.ExtractFenceLanguages(body); !slices.Equal(langs, []string{"go", "rust"}) {
		t.Fatalf("ExtractFenceLanguages() = %q, want [go rust]", langs)
	}
}

func TestCountWordsAndRunes(t *testing.T) {
	cases := []struct {
		name      string
		in        string
		wantWords int
		wantRunes int
	}{
		{"empty", "", 0, 0},
		{"whitespace only", "   \n\t  ", 0, 0},
		{"english sentence", "  Hello, world! Go 1.27  ", 5, 21},
		{"chinese text", "你好世界", 4, 4},
		{"mixed cjk and english", "  你好 world，测试 42 次！ ", 7, 17},
		{"japanese kana and kanji", "東京テスト", 5, 5},
		{"punctuation only", "--- ... !!!", 0, 11},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			words, runes := mdroundtrip.CountWordsAndRunes(tc.in)
			if words != tc.wantWords || runes != tc.wantRunes {
				t.Fatalf("CountWordsAndRunes(%q) = (%d, %d), want (%d, %d)", tc.in, words, runes, tc.wantWords, tc.wantRunes)
			}
		})
	}
}
