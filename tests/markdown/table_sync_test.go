package markdown_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	nativeMD "github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	markdownui "github.com/mira-lake/mila-ui/ui/markdown"
)

func collectTableCols(doc *parser.Document) []int {
	var cols []int
	for i := 0; i < doc.Len(); i++ {
		b := doc.Block(i)
		if b.Kind == parser.Table {
			if n := len(b.Align); n > 0 && !slices.Contains(cols, n) {
				cols = append(cols, n)
			}
			if b.Next > i {
				i = b.Next - 1
			}
		}
	}
	return cols
}

func referenceTableCols(source string) []int {
	if !strings.Contains(source, "|") {
		return nil
	}
	doc := parser.Parse(source)
	var cols []int
	for i := 0; i < doc.Len(); i++ {
		b := doc.Block(i)
		if b.Kind == parser.Table && len(b.Align) > 0 && !slices.Contains(cols, len(b.Align)) {
			cols = append(cols, len(b.Align))
		}
	}
	return cols
}

func TestMarkdownTableSyncIncrementalMatchesParseByteByByteOracle(t *testing.T) {
	corpus := []struct {
		name string
		src  string
	}{
		{
			name: "two-tables-and-fence-no-trailing-nl",
			src: "# Intro\n\n" +
				"| A | B |\n| --- | --- |\n| 1 | 2 |\n\n" +
				"```md\n| fake | fake | fake |\n| --- | --- | --- |\n| x | y | z |\n```\n\n" +
				"Prose with inline `a | b` pipe.\n\n" +
				"| C1 | C2 | C3 | C4 |\n| :--- | :---: | ---: | --- |\n| p | q | r | s |",
		},
		{
			name: "crlf-tables-and-quoted-table",
			src: "Lead\r\n\r\n| X | Y |\r\n| --- | --- |\r\n| 1 | 2 |\r\n\r\n> | Q1 | Q2 | Q3 |\r\n> | --- | --- | --- |\r\n> | a | b | c |",
		},
	}

	for _, tc := range corpus {
		t.Run(tc.name, func(t *testing.T) {
			inc := parser.New(parser.Default)
			for i := 0; i <= len(tc.src); i++ {
				prefix := tc.src[:i]
				want := referenceTableCols(prefix)
				var got []int
				if strings.Contains(prefix, "|") {
					inc.Set(prefix)
					got = collectTableCols(inc)
				} else {
					inc = parser.New(parser.Default)
				}
				if !slices.Equal(got, want) {
					t.Fatalf("prefix len %d (%q): got cols %v, want %v", i, prefix[max(0, i-24):i], got, want)
				}
			}

			// Non-append replacement: swap 4-column table to 3-column table, then delete all tables.
			replaced := "| R1 | R2 | R3 |\n| --- | --- | --- |\n| a | b | c |\n"
			inc.Set(replaced)
			if got, want := collectTableCols(inc), referenceTableCols(replaced); !slices.Equal(got, want) {
				t.Fatalf("after replace: got %v, want %v", got, want)
			}
			deleted := "Only plain prose without tables."
			inc.Set(deleted)
			if got, want := collectTableCols(inc), referenceTableCols(deleted); !slices.Equal(got, want) {
				t.Fatalf("after delete: got %v, want %v", got, want)
			}
		})
	}
}

func TestMarkdownReaderCustomMaxColToAutoResyncsAndRefreshesCommittedWidth(t *testing.T) {
	tableSource := "| Document Title | Effective Version Details |\n" +
		"| --- | --- |\n" +
		"| Consumer Terms | Complete regional agreement verification notes that wrap in narrow columns |\n"
	proseSource := "# Notes\n\nPlain prose paragraph without any tables.\n"

	var state markdownui.State
	source := tableSource
	customTheme := &nativeMD.Theme{TableMaxColumn: 22}
	width := float32(760)

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().Children(func() {
			ui.Column(c).Width(width).Children(func() {
				markdownui.MarkdownReader(c, &state, source, markdownui.MarkdownReaderOptions{
					Height:       300,
					BodySize:     16,
					Theme:        customTheme,
					HideHeader:   true,
					ReduceMotion: true,
				})
			})
		})
	}, 840, 380)
	tt.SetLocale("en")
	tt.Frame()

	if got := state.Native.Theme.TableMaxColumn; got != 22 {
		t.Fatalf("custom TableMaxColumn = %v, want 22", got)
	}

	// Narrow the container while customMaxCol is active so committedW must keep refreshing.
	width = 400
	tt.Frame()
	if got := state.Native.Theme.TableMaxColumn; got != 22 {
		t.Fatalf("custom TableMaxColumn changed during resize: got %v, want 22", got)
	}

	// Switch from custom to auto WITHOUT changing source: auto table fitting must sync immediately.
	customTheme = nil
	tt.Frame()
	autoNarrow := state.Native.Theme.TableMaxColumn
	if !(autoNarrow > 0 && autoNarrow < 15) {
		t.Fatalf("switching custom -> auto with unchanged source did not sync narrow cap: got %v", autoNarrow)
	}
	if tt.FramePending() {
		t.Fatal("custom -> auto transition left a pending frame")
	}

	// Switch to non-table prose while resizing wider, then return to table source:
	// residual tableFit state must be cleared and committedW must reflect the wider host.
	source = proseSource
	width = 760
	tt.Frame()

	source = tableSource
	tt.Frame()
	autoWide := state.Native.Theme.TableMaxColumn
	if !(autoWide > autoNarrow) {
		t.Fatalf("table cap after non-table resize did not reflect wider committedW: wide=%v narrow=%v", autoWide, autoNarrow)
	}
	if tt.FramePending() {
		t.Fatal("prose -> table transition left a pending frame")
	}
}

func BenchmarkMarkdownTableSyncLongProse(b *testing.B) {
	var sb strings.Builder
	sb.WriteString("| Col A | Col B |\n| --- | --- |\n| alpha | beta |\n\n")
	for i := range 250 {
		fmt.Fprintf(&sb, "Paragraph %d discusses `a | b` expressions and general narrative prose across lines.\n\n", i)
	}
	base := sb.String()
	steps := 120
	stepLen := 16
	total := base + strings.Repeat("Streaming token ", steps)

	b.Run("Parse", func(b *testing.B) {
		for range b.N {
			for i := 1; i <= steps; i++ {
				src := total[:min(len(total), len(base)+i*stepLen)]
				_ = referenceTableCols(src)
			}
		}
	})

	b.Run("IncrementalDocumentSet", func(b *testing.B) {
		for range b.N {
			doc := parser.New(parser.Default)
			doc.Set(base)
			for i := 1; i <= steps; i++ {
				src := total[:min(len(total), len(base)+i*stepLen)]
				doc.Set(src)
				_ = collectTableCols(doc)
			}
		}
	})
}

func BenchmarkMarkdownTableSyncLongTable(b *testing.B) {
	var sb strings.Builder
	sb.WriteString("| ID | Name | Role | Status |\n| --- | --- | --- | --- |\n")
	for i := range 250 {
		fmt.Fprintf(&sb, "| %03d | Member %d | Engineer | Active |\n", i, i)
	}
	base := sb.String()
	var tail strings.Builder
	for i := 250; i < 310; i++ {
		fmt.Fprintf(&tail, "| %03d | Member %d | Engineer | Active |\n", i, i)
	}
	rows := strings.Split(strings.TrimSuffix(tail.String(), "\n"), "\n")

	b.Run("Parse", func(b *testing.B) {
		for range b.N {
			cur := base
			for _, row := range rows {
				cur += row + "\n"
				_ = referenceTableCols(cur)
			}
		}
	})

	b.Run("IncrementalDocumentSet", func(b *testing.B) {
		for range b.N {
			doc := parser.New(parser.Default)
			cur := base
			doc.Set(cur)
			for _, row := range rows {
				cur += row + "\n"
				doc.Set(cur)
				_ = collectTableCols(doc)
			}
		}
	})
}
