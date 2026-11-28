package searchresults_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/searchresults"
)

// equalFoldWindows compares whole windows of the query's rune count and keeps
// their original byte boundaries.
func equalFoldWindows(text, query string) []searchresults.Range {
	if strings.TrimSpace(query) == "" || !utf8.ValidString(query) {
		return nil
	}
	var bounds []int
	for start := range text {
		bounds = append(bounds, start)
	}
	bounds = append(bounds, len(text))
	width := utf8.RuneCountInString(query)
	var matches []searchresults.Range
	for i := 0; i+width < len(bounds); {
		start, end := bounds[i], bounds[i+width]
		if strings.EqualFold(text[start:end], query) {
			matches = append(matches, searchresults.Range{Start: start, End: end})
			i += width
		} else {
			i++
		}
	}
	return matches
}

func FuzzFindEqualFold(f *testing.F) {
	for _, tc := range [][2]string{
		{"", "a"}, {"a", ""}, {" \t\u2003", " \t\u2003"}, {"abc", "longer"},
		{"x K k K", " k "}, {"a.*b.*", ".*"}, {"aaaaa", "Aa"},
		{"abababacababa", "ABabaca"}, {"KkkKkſ", "kKs"},
		{strings.Repeat("a", 200) + "b", strings.Repeat("a", 64) + "b"},
		{"ΣσςΣςσσ", "ςΣ"}, {"Kſς KＳΣ ksσ", "KſΣ"}, {"KS", "Kſ"}, {"Θϑϴθ", "ϑ"},
		{"ß ss ẞ", "ss"}, {"iİıI", "i"}, {"é e\u0301", "é"},
		{"x\xff\xc0�", "��"}, {"a\xffb", "\xff"},
	} {
		f.Add(tc[0], tc[1])
	}
	f.Fuzz(func(t *testing.T, text, query string) {
		// Bound the work of the whole-window comparison.
		if len(text) > 4096 || len(query) > 1024 {
			t.Skip()
		}
		got, want := searchresults.Find(text, query), equalFoldWindows(text, query)
		if (got == nil) != (want == nil) || !slices.Equal(got, want) {
			t.Fatalf("Find(%q, %q) = %#v, want %#v", text, query, got, want)
		}
	})
}

func TestFindBatchCoordinates(t *testing.T) {
	linePrefix := strings.Repeat("界", 350) + "Ks"
	doc := searchresults.NewDocument("notes", "v1", "KSς.txt", "docs/ksσ/KSς.txt", "intro\r\n"+linePrefix+"KSςksσ.")
	var state searchresults.State
	request := state.Begin("kſΣ")
	if !state.Apply(request, searchresults.Batch{Results: hits(t, doc, request.Query()), Complete: true}) {
		t.Fatal("batch with folded matches rejected")
	}
	rows := state.Results()
	if len(rows) != 2 {
		t.Fatalf("got %d rows, want 2", len(rows))
	}
	start := len("intro\n") + len(linePrefix)
	column := 1 + utf8.RuneCountInString(linePrefix)
	reader := editor.State{Buffer: editor.NewBuffer(doc.Text()), ReadOnly: true}
	for i, original := range []string{"KSς", "ksσ"} {
		row := rows[i]
		want := searchresults.Range{Start: start, End: start + len(original)}
		at := row.Match()
		if at != want {
			t.Fatalf("row %d source range = %v, want %v", i, at, want)
		}
		reader.Select(at.Start, at.End)
		if got := reader.SelectedText(); got != original {
			t.Fatalf("row %d reader selects %q, want %q", i, got, original)
		}
		if l, c := row.Position(); l != 2 || c != column {
			t.Fatalf("row %d position = %d:%d, want 2:%d", i, l, c, column)
		}
		snippet, local := row.Snippet()
		if got := snippet[local.Start:local.End]; got != original {
			t.Fatalf("row %d excerpt highlights %q, want %q", i, got, original)
		}
		start = want.End
		column += utf8.RuneCountInString(original)
	}
}

func BenchmarkFind(b *testing.B) {
	run := func(name, text, query string, want int) {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(text)))
			for b.Loop() {
				if got := len(searchresults.Find(text, query)); got != want {
					b.Fatalf("found %d matches, want %d", got, want)
				}
			}
		})
	}

	repeated := strings.Repeat("a", 128<<10)
	for _, n := range []int{32, 256, 512} {
		run(fmt.Sprintf("PrefixMiss/%d", n), repeated, strings.Repeat("a", n-1)+"b", 0)
	}
	const title = "Copy the selected file path"
	run("Title", title, "copy", 1)
	run("SingleLetter/Hit", title, "c", 2)
	run("SingleLetter/Miss", title, "z", 0)
	run("Prose", strings.Repeat("Open the source reader. Copy the path to the selected file and return to the results.\n", 1024), "copy", 1024)
	run("Unicode", strings.Repeat("测量温度时，单位 Kelvin 和 Kelvin 表示相同的温标。\n", 1024), "kelvin", 2048)
}

func TestDocumentNormalizesMixedLineEndings(t *testing.T) {
	doc := searchresults.NewDocument("id", "v", "", "", "α\r\nβ\rγ\n")
	if got := doc.Text(); got != "α\nβ\nγ\n" {
		t.Fatalf("normalized source %q", got)
	}
}
