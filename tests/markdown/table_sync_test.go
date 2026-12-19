package markdown_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nativeMD "github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	markdownui "github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/theme"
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
			src:  "Lead\r\n\r\n| X | Y |\r\n| --- | --- |\r\n| 1 | 2 |\r\n\r\n> | Q1 | Q2 | Q3 |\r\n> | --- | --- | --- |\r\n> | a | b | c |",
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

func TestReaderFitsMountedTableAfterChanges(t *testing.T) {
	const lastCell = "Detailed review checklist for every column boundary"
	const table = "| Document Identifier | Regional Compliance Description | Verification Notes |\n" +
		"| --- | --- | --- |\n" +
		"| Consumer Terms Agreement | Complete regional agreement verification notes that expand with the column | " + lastCell + " |\n\n"
	for _, change := range []string{"owner", "stream", "source"} {
		t.Run(change, func(t *testing.T) {
			var a, b markdownui.State
			owner := ui.NewSignal(&a)
			width := ui.NewSignal[float32](420)
			src := ui.NewSignal(table)
			streaming := ui.NewSignal(change == "stream")
			if change == "stream" {
				width.Set(760)
			}
			if change == "source" {
				src.Set("No tables yet.")
			}
			h := testkit.New(t, func() {
				ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ui.Column().Style(s.Dynamic(func() s.Attr { return s.Width(width.Get()) })).Children(func() {
						ui.DynamicOn(owner.Get, func(st *markdownui.State) {
							markdownui.Reader(st, src, markdownui.MarkdownReaderOptions{
								Streaming:  streaming.Get,
								BodySize:   16,
								HideHeader: true,
							})
						})
					})
				})
			}, testkit.WithSize(840, 680), testkit.WithReduceMotion(true))
			h.SettleFrames(3)
			switch change {
			case "owner":
				owner.Set(&b)
			case "stream":
				view := a.View()
				width.Set(420)
				h.SettleFrames(3)
				if a.View() != view {
					t.Fatal("changing table width replaced a live stream")
				}
				streaming.Set(false)
			case "source":
				src.Set(table)
			}
			h.SettleFrames(3)
			check := func() {
				t.Helper()
				state := owner.Peek()
				tbl := h.MustAccessByRole(ui.RoleTable, "")
				cell := h.MustAccessByRole(ui.RoleCell, lastCell)
				if cap := state.Native.Theme.TableMaxColumn; cap <= 0 || cap > 9 ||
					tbl.Bounds.W <= 0 || tbl.Bounds.X+tbl.Bounds.W > 420 ||
					cell.Offscreen || cell.Bounds.W <= 0 || cell.Bounds.X+cell.Bounds.W > 420 {
					t.Fatalf("table exceeds host: cap %v, table %v, cell %v, offscreen %t", cap, tbl.Bounds, cell.Bounds, cell.Offscreen)
				}
			}
			check()
			view := owner.Peek().View()
			h.Resize(870, 680)
			h.SettleFrames(3)
			check()
			if h.FrameRequested() || owner.Peek().View() != view {
				t.Fatal("settled table continued to request layout or remount")
			}
		})
	}
}

func TestReaderRetainsActiveThemeDuringExit(t *testing.T) {
	var state markdownui.State
	paused := ui.NewSignal(false)
	reads := 0
	options := []markdownui.MarkdownReaderOptions{
		{
			BodySize: 14,
			Paused: func() bool {
				reads++
				return paused.Get()
			},
		},
		{BodySize: 18},
	}
	h, page := mountReaderPages(t, &state, []*ui.Signal[string]{ui.NewSignal("first"), ui.NewSignal("second")}, options)
	exiting := state.View()
	page.Set(1)
	h.SettleFrames(2)
	if !exiting.Element.Valid() || state.View() == exiting || reads == 0 {
		t.Fatal("expected two readers during exit")
	}
	reads = 0
	paused.Set(true)
	state.SetStyle(codeblock.CodeStyleGitHub)
	h.SettleFrames(2)
	if reads != 0 || state.Native.Theme.FontSize != 18 {
		t.Fatalf("retired presentation reread %d times, active font size %v", reads, state.Native.Theme.FontSize)
	}
}

func TestReaderPreservesParentCanvasWithFixedCodeStyle(t *testing.T) {
	base := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Theme
	parent := ui.NewSignal(base)
	var state markdownui.State
	h := testkit.New(t, func() {
		ui.Themed(parent).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			markdownui.Reader(&state, "Some text", markdownui.MarkdownReaderOptions{
				Style: codeblock.CodeStyleGitHub, HideHeader: true,
			})
		})
	}, testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	h.SettleFrames(3)
	next := *base
	next.Background = base.Text
	parent.Set(&next)
	h.SettleFrames(3)
	if got := state.ResolvedTheme().Background; got != next.Background || got == base.Background {
		t.Fatalf("reader canvas %v does not match parent %v", got, next.Background)
	}
	view := state.View()
	same := next
	parent.Set(&same)
	h.SettleFrames(2)
	if state.View() != view {
		t.Fatal("equivalent parent replaced the reader")
	}
}

func TestReaderKeepsTableFitAtFixedHostWidth(t *testing.T) {
	const src = "| Item | Count | Price |\n| --- | --- | --- |\n| Assorted refill cartridges | 3 | 10 |\n"
	var state markdownui.State
	reads := 0
	width := ui.NewSignal[float32](420)
	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Dynamic(func() s.Attr { return s.Width(width.Get()) })).Children(func() {
				markdownui.Reader(&state, src, markdownui.MarkdownReaderOptions{
					Height: 220,
					Paused: func() bool {
						reads++
						return false
					},
					BodySize:   16,
					HideHeader: true,
				})
			})
		})
	}, testkit.WithSize(840, 380), testkit.WithReduceMotion(true))
	// Before the first layout only the window width is known.
	initial := state.Native.Theme.TableMaxColumn
	h.SettleFrames(3)
	narrow := state.Native.Theme.TableMaxColumn
	if !(narrow > 0 && narrow < initial && initial < 24) {
		t.Fatalf("table caps before and after host layout: %v -> %v", initial, narrow)
	}
	reads = 0
	for i := 0; i < 8; i++ {
		h.Resize(float32(840+i%2*30), float32(390+i*10))
		h.Frame()
		h.Frame()
	}
	if got := state.Native.Theme.TableMaxColumn; got != narrow || reads != 0 {
		t.Fatalf("window resize at fixed host width changed cap %v -> %v or reread height %d times", narrow, got, reads)
	}
	// The mounted view copies its theme. Check the cell geometry as well
	// as the new cap computed for the reader.
	price := h.MustAccessByRole(ui.RoleCell, "10").Bounds
	width.Set(760)
	h.Frame()
	h.Frame()
	if wide := state.Native.Theme.TableMaxColumn; wide <= narrow {
		t.Fatalf("host width change did not reflow table: narrow=%v wide=%v", narrow, wide)
	}
	if wide := h.MustAccessByRole(ui.RoleCell, "10").Bounds; wide.X <= price.X {
		t.Fatalf("wider host kept the narrow columns: %+v -> %+v", price, wide)
	}
}

func TestMarkdownReaderCustomMaxColToAutoResyncsAndRefreshesCommittedWidth(t *testing.T) {
	tableSource := "| Document Title | Effective Version Details |\n" +
		"| --- | --- |\n" +
		"| Consumer Terms | Complete regional agreement verification notes that wrap in narrow columns |\n"
	proseSource := "# Notes\n\nPlain prose paragraph without any tables.\n"

	var state markdownui.State
	sourceSig := ui.NewSignal(tableSource)
	themeSig := ui.NewSignal[*nativeMD.Theme](&nativeMD.Theme{TableMaxColumn: 22})
	widthSig := ui.NewSignal[float32](760)

	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Dynamic(func() s.Attr { return s.Width(widthSig.Get()) })).Children(func() {
				ui.DynamicOn(themeSig.Get, func(th *nativeMD.Theme) {
					markdownui.Reader(&state, sourceSig, markdownui.MarkdownReaderOptions{
						Height:     300,
						BodySize:   16,
						Theme:      th,
						HideHeader: true,
					})
				})
			})
		})
	}, testkit.WithSize(840, 380), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	h.Frame()

	if got := state.Native.Theme.TableMaxColumn; got != 22 {
		t.Fatalf("custom TableMaxColumn = %v, want 22", got)
	}

	widthSig.Set(400)
	h.Frame()
	h.Frame()
	if got := state.Native.Theme.TableMaxColumn; got != 22 {
		t.Fatalf("custom TableMaxColumn changed during resize: got %v, want 22", got)
	}

	themeSig.Set(nil)
	h.Frame()
	h.Frame()
	autoNarrow := state.Native.Theme.TableMaxColumn
	if !(autoNarrow > 0 && autoNarrow < 15) {
		t.Fatalf("switching custom -> auto with unchanged source did not sync narrow cap: got %v", autoNarrow)
	}
	if h.FrameRequested() {
		t.Fatal("custom -> auto transition left a pending frame")
	}

	sourceSig.Set(proseSource)
	widthSig.Set(760)
	h.Frame()
	h.Frame()

	sourceSig.Set(tableSource)
	h.Frame()
	h.Frame()
	autoWide := state.Native.Theme.TableMaxColumn
	if !(autoWide > autoNarrow) {
		t.Fatalf("table cap after non-table resize did not reflect wider committedW: wide=%v narrow=%v", autoWide, autoNarrow)
	}
	if h.FrameRequested() {
		t.Fatal("prose -> table transition left a pending frame")
	}
}

func TestMarkdownReaderCustomMaxColToAutoShrinksTableBounds(t *testing.T) {
	tableSource := "| Document Identifier | Regional Compliance Description | Verification Notes |\n" +
		"| --- | --- | --- |\n" +
		"| Consumer Terms Agreement | Complete regional agreement verification notes that expand wide when TableMaxColumn is large | Detailed review checklist for every column boundary |\n"

	var state markdownui.State
	themeSig := ui.NewSignal[*nativeMD.Theme](nil)
	widthSig := ui.NewSignal[float32](750)

	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Dynamic(func() s.Attr { return s.Width(widthSig.Get()) })).Children(func() {
				ui.DynamicOn(themeSig.Get, func(th *nativeMD.Theme) {
					markdownui.Reader(&state, tableSource, markdownui.MarkdownReaderOptions{
						Height:     340,
						BodySize:   16,
						Theme:      th,
						HideHeader: true,
					})
				})
			})
		})
	}, testkit.WithSize(840, 420), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("initial auto table mount left a pending frame")
	}
	tbl := h.MustAccessByRole(ui.RoleTable, "")
	if tbl.Bounds.X+tbl.Bounds.W > 750 {
		t.Fatalf("initial auto table overflowed 750 DIP container: bounds=%+v", tbl.Bounds)
	}

	widthSig.Set(430)
	themeSig.Set(&nativeMD.Theme{TableMaxColumn: 45})
	h.Frame()
	h.Frame()
	if got := state.Native.Theme.TableMaxColumn; got != 45 {
		t.Fatalf("custom TableMaxColumn = %v, want 45", got)
	}
	const lastColCell = "Detailed review checklist for every column boundary"
	wideLastCol := h.MustAccessByRole(ui.RoleCell, lastColCell)
	if wideLastCol.Bounds.X <= 430 || !wideLastCol.Offscreen {
		t.Fatalf("expected custom TableMaxColumn=45 table to push trailing column past 430 DIP container, got cell=%+v", wideLastCol)
	}

	themeSig.Set(nil)
	h.Frame()
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("custom -> auto shrink transition left a pending frame")
	}
	shrunkTbl := h.MustAccessByRole(ui.RoleTable, "")
	shrunkLastCol := h.MustAccessByRole(ui.RoleCell, lastColCell)
	if shrunkTbl.Bounds.X+shrunkTbl.Bounds.W > 430 || shrunkLastCol.Offscreen || shrunkLastCol.Bounds.X+shrunkLastCol.Bounds.W > 430 {
		t.Fatalf("table did not shrink back inside 430 DIP container: shrunkTbl=%+v lastCol=%+v maxCol=%v",
			shrunkTbl.Bounds, shrunkLastCol, state.Native.Theme.TableMaxColumn)
	}
	if !(shrunkLastCol.Bounds.X < wideLastCol.Bounds.X) {
		t.Fatalf("table width did not decrease after custom -> auto: shrunkX=%g wideX=%g", shrunkLastCol.Bounds.X, wideLastCol.Bounds.X)
	}
}

func TestMarkdownReaderLargeTableReplacedByShortPipeTextSyncsAndSettles(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("| ID | Name | Role | Status |\n| --- | --- | --- | --- |\n")
	for i := range 220 {
		fmt.Fprintf(&sb, "| %03d | Member %d | Systems Engineer | Active |\n", i, i)
	}
	largeTable := sb.String()
	shortPipeProse := "Inline `a | b` summary without any Markdown table.\n"
	shortTwoColTable := "| Key | Value |\n| --- | --- |\n| mode | auto column width |\n"

	var state markdownui.State
	sourceSig := ui.NewSignal(largeTable)
	const width = float32(430)

	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(width)).Children(func() {
				markdownui.Reader(&state, sourceSig, markdownui.MarkdownReaderOptions{
					Height:     320,
					BodySize:   16,
					HideHeader: true,
				})
			})
		})
	}, testkit.WithSize(520, 380), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("large table initial mount left a pending frame")
	}
	tbl := h.MustAccessByRole(ui.RoleTable, "")
	if tbl.Bounds.X+tbl.Bounds.W > width {
		t.Fatalf("large 4-column table overflowed 430 DIP container: bounds=%+v", tbl.Bounds)
	}
	fourColCap := state.Native.Theme.TableMaxColumn
	if fourColCap <= 0 {
		t.Fatalf("expected positive auto TableMaxColumn for 4-col table, got %v", fourColCap)
	}

	sourceSig.Set(shortPipeProse)
	h.Frame()
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("large table -> short pipe prose transition left a pending frame")
	}
	if _, ok := h.AccessByRole(ui.RoleTable, ""); ok {
		t.Fatal("expected no rendered table after replacing large table with pipe prose")
	}

	sourceSig.Set(shortTwoColTable)
	h.Frame()
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("short pipe prose -> 2-column table transition left a pending frame")
	}
	twoColTbl := h.MustAccessByRole(ui.RoleTable, "")
	if twoColTbl.Bounds.X+twoColTbl.Bounds.W > width {
		t.Fatalf("2-column table overflowed 430 DIP container: bounds=%+v", twoColTbl.Bounds)
	}
	if twoColCap := state.Native.Theme.TableMaxColumn; !(twoColCap > fourColCap) {
		t.Fatalf("2-column table cap = %v, want > 4-column cap %v", twoColCap, fourColCap)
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
