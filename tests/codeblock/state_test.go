package codeblock_test

import (
	"math"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"unsafe"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestCodeBlockOffsetClamping(t *testing.T) {
	for _, source := range []string{"", "a\r\n中文\r\n"} {
		var st codeblock.State
		st.SetSource(source)
		for _, tc := range []struct {
			offset int
			want   int
		}{
			{math.MinInt, 0},
			{-1, 0},
			{len(source) + 1, len(source)},
			{math.MaxInt, len(source)},
		} {
			if got := st.RawOffset(tc.offset); got != tc.want {
				t.Errorf("source=%q RawOffset(%d)=%d, want %d", source, tc.offset, got, tc.want)
			}
		}
		st.Select(math.MinInt, math.MaxInt)
		if got := st.SelectedSource(); got != source {
			t.Errorf("clamped selection=%q, want %q", got, source)
		}
	}
}

func BenchmarkCodeBlockAppend256KiB(b *testing.B) {
	const line = "const value = 1\n"
	snapshots := []string{strings.Repeat(line, (256<<10)/len(line))}
	for range 32 {
		snapshots = append(snapshots, snapshots[len(snapshots)-1]+line)
	}
	b.ReportAllocs()
	for b.Loop() {
		var st codeblock.State
		for _, source := range snapshots {
			st.SetSource(source)
		}
	}
}

func TestCodeBlockAppendChecksUTF8AndLineEndings(t *testing.T) {
	for _, tc := range []struct {
		name, original, tail string
		incremental          bool
	}{
		{"LF", "ab\n", "中\n", true},
		{"split rune", "ab\n\xe4\xb8", "\xad\n", false},
		{"invalid original", "ab\n\xff", "tail\n", false},
		{"invalid tail", "ab\n", "tail\xff", false},
		{"bare CR after LF", "a\nb\nc\r", "\nmore\n", false},
		{"mixed endings", "ab\r\nc\rd\n", "next\n", false},
		{"CR in tail", "ab\n", "next\r\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var st codeblock.State
			st.SetSource(tc.original)
			buf := st.Editor().Buffer
			version := buf.Version()
			source := tc.original + tc.tail
			st.SetSource(source)
			var serialized strings.Builder
			if _, err := buf.WriteTo(&serialized); err != nil || serialized.String() != source {
				t.Fatalf("native serialization %q, want %q (error %v)", serialized.String(), source, err)
			}
			if buf != st.Editor().Buffer || buf.Modified() || buf.CanUndo() || buf.CanRedo() ||
				buf.LineCount() != editor.NewBuffer(source).LineCount() {
				t.Fatal("snapshot changed buffer ownership, history or line count")
			}
			if tc.incremental {
				// Incremental tail append keeps earlier diagnostics pinned at [1,2].
				st.Editor().SetDiagnostics(version, []editor.Diagnostic{{Start: 1, End: 2}})
				if ds := st.Editor().Diagnostics(); len(ds) != 1 || ds[0].Start != 1 || ds[0].End != 2 {
					t.Fatalf("diagnostic after incremental append = %v, want range [1,2]", ds)
				}
			}
		})
	}
}

func TestCodeBlockAppendAfterExternalBufferChange(t *testing.T) {
	const initial = "one\ntwo\n"
	for _, change := range []string{"same version replacement", "saved remote edit", "undo history", "redo history", "saved line ending"} {
		t.Run(change, func(t *testing.T) {
			var st codeblock.State
			st.SetSource(initial)
			view := st.Editor()
			switch change {
			case "same version replacement":
				old := weak.Make(view.Buffer)
				view.Buffer = editor.NewBuffer("unrelated\n")
				_ = view.Selection()
				runtime.GC()
				if old.Value() != nil {
					t.Fatal("reader retained the detached buffer")
				}
			case "saved remote edit":
				view.Buffer.EditRemote(editor.Edit{Start: 0, End: 3, Text: "bad"})
				view.Buffer.MarkSaved()
			case "undo history":
				view.Buffer.Set("local")
			case "redo history":
				view.Buffer.Set("local")
				view.Buffer.Undo()
			case "saved line ending":
				view.Buffer.SetLineEnding("\r\n")
				view.Buffer.MarkSaved()
			}
			buf := view.Buffer
			source := initial + "three\n"
			st.SetSource(source)
			var serialized strings.Builder
			if _, err := buf.WriteTo(&serialized); err != nil || serialized.String() != source ||
				buf != view.Buffer || buf.Modified() || buf.CanUndo() || buf.CanRedo() {
				t.Fatalf("external buffer after append = %q, want clean snapshot %q (error %v)", serialized.String(), source, err)
			}
		})
	}
}

func TestCodeBlockFindAndSelectionAcrossLFAppend(t *testing.T) {
	var st codeblock.State
	initial := "alpha\nneedle"
	source := ui.NewSignal(initial)
	tt := testkit.New(t, func() {
		codeblock.CodeBlock(&st, source, codeblock.Options{Controls: true, Height: 120})
	}, testkit.WithSize(480, 280))
	if err := tt.Click("查找代码"); err != nil {
		t.Fatal(err)
	}
	tt.Type("needle")
	if n, _ := st.Editor().FindMatches(); n != 1 {
		t.Fatalf("initial matches = %d", n)
	}
	st.Select(len(initial), len("alpha\n"))
	selection := st.Editor().Selection()
	source.Set(initial + "\nneedle\nneedle")
	tt.Frame()
	if n, _ := st.Editor().FindMatches(); n != 3 || st.Editor().Selection() != selection ||
		st.SelectedSource() != "needle" || !tt.Focused("查找内容") {
		t.Fatalf("after append: matches=%d selection=%+v text=%q", n, st.Editor().Selection(), st.SelectedSource())
	}
	st.ScrollTo(4)
	tt.Frame()
	if lines := st.Editor().LineBackgrounds; len(lines) != 1 || lines[0].First != 3 {
		t.Fatalf("could not locate the last appended line: %v", lines)
	}
}

func TestCodeBlockAppendReleasesIntermediateSource(t *testing.T) {
	var st codeblock.State
	st.SetSource(strings.Repeat("initial\n", 1024))
	source := st.Source() + "first append\n"
	first := weak.Make(unsafe.StringData(source))
	st.SetSource(source)
	for range 320 {
		st.SetSource(st.Source() + "next line\n")
	}
	runtime.GC()
	if first.Value() != nil {
		t.Fatal("reader retained the storage of an intermediate snapshot")
	}
	runtime.KeepAlive(&st)
}

func TestCodeBlockReleasesOversizedCRLFIndex(t *testing.T) {
	var st codeblock.State
	for _, tc := range []struct {
		source    string
		raw, view []int
	}{
		{"a\nb\n", []int{0, 1, 2, 3, 4}, []int{0, 1, 2, 3, 4}},
		{"a\r\nb\r\n", []int{0, 1, 3, 4, 6}, []int{0, 1, 1, 2, 3, 3, 4}},
	} {
		st.SetSource(strings.Repeat("large\r\n", 8192))
		st.SetSource(tc.source)
		index := reflect.ValueOf(&st).Elem().FieldByName("breaks")
		if index.Cap() > 1024 || (index.Len() == 0 && !index.IsNil()) {
			t.Errorf("small source kept CRLF index len=%d cap=%d", index.Len(), index.Cap())
		}
		for i, want := range tc.raw {
			if got := st.RawOffset(i); got != want {
				t.Errorf("source %q RawOffset(%d)=%d, want %d", tc.source, i, got, want)
			}
		}
		for i, want := range tc.view {
			if got := st.ViewOffset(i); got != want {
				t.Errorf("source %q ViewOffset(%d)=%d, want %d", tc.source, i, got, want)
			}
		}
	}
}

func TestCodeBlockSnapshotBytePositionsAndEquality(t *testing.T) {
	var st codeblock.State
	st.SetSource("ab\r\n中文\r\nend\n")
	st.Select(10, 4) // Reversed selection of the original UTF-8 bytes.
	buffer, version := st.Editor().Buffer, st.Editor().Buffer.Version()
	st.SetSource(strings.Clone(st.Source()))
	if st.Editor().Buffer != buffer || buffer.Version() != version || st.SelectedSource() != "中文" {
		t.Fatal("equal snapshot reset the native buffer or selection")
	}
	st.SetSource("ab\ncdefghijkl\n")
	if got := st.Editor().Selection(); got != (editor.Selection{Anchor: 10, Head: 4}) {
		t.Fatalf("replacement tracked normalized rather than original byte offsets: %+v", got)
	}
	st.SetSource("ab\r\nxy")
	if got := st.SelectedSource(); got != "xy" {
		t.Fatalf("shortening did not clamp original endpoints: %q", got)
	}
	st.Select(3, 6) // The middle of CRLF resolves to the newline's beginning.
	if got := st.SelectedSource(); got != "\r\nxy" {
		t.Fatalf("selection split CRLF: %q", got)
	}
	if buffer.CanUndo() || buffer.Modified() {
		t.Fatal("snapshot replacement became an editable document change")
	}
}

func TestCodeBlockScrollToBeforeFirstView(t *testing.T) {
	var st codeblock.State
	source := strings.Repeat("line\r\n", 500)
	st.SetSource(source)
	st.ScrollTo(450)
	tt := testkit.New(t, func() {
		codeblock.CodeBlock(&st, source, codeblock.Options{Height: 160})
	}, testkit.WithSize(400, 250))
	tt.Frame()
	first, last := st.Editor().VisibleLines()
	if first > 449 || last < 449 {
		t.Fatalf("initial ScrollTo did not reveal line 450: visible=%d..%d scroll=%v", first, last, st.Editor().ScrollY())
	}
	st.ScrollTo(math.MinInt)
	tt.Frame()
	if got := st.Editor().ScrollY(); got != 0 {
		t.Fatalf("negative line did not clamp to the beginning: %v", got)
	}
}

func TestCodeBlockIndependentKeyedFindAndHiddenLifetime(t *testing.T) {
	var readers [2]codeblock.State
	hidden := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			for i := range readers {
				idx := i
				col := ui.Column().Key(idx).Style(s.Width(s.Fill))
				if idx == 0 {
					col.Hidden(hidden.Get)
				}
				col.Children(func() {
					codeblock.CodeBlock(&readers[idx], strings.Repeat("needle\r\n", 100), codeblock.Options{
						Title: prop.Str("source"), Height: 120, Controls: true, Collapsible: true,
					}).Key("reader")
				})
			}
		})
	}, testkit.WithSize(440, 500))
	if err := tt.Click("查找代码"); err != nil {
		t.Fatal(err)
	}
	tt.Type("needle")
	if n, _ := readers[0].Editor().FindMatches(); n != 100 {
		t.Fatalf("first reader matches=%d, want 100", n)
	}
	if n, _ := readers[1].Editor().FindMatches(); n != 0 {
		t.Fatal("find leaked into sibling reader")
	}
	readers[0].Select(0, 6)
	readers[0].ScrollTo(80)
	tt.Frame()
	readers[0].SetCollapsed(true)
	hidden.Set(true)
	for range 3 {
		tt.Frame()
	}
	hidden.Set(false)
	tt.Frame()
	readers[0].SetCollapsed(false)
	tt.Frame()
	if n, _ := readers[0].Editor().FindMatches(); n != 100 || readers[0].SelectedSource() != "needle" || readers[0].Editor().ScrollY() <= 0 {
		t.Fatal("hide/collapse round trip lost independent reading state")
	}
	if readers[1].Collapsed() || readers[1].SelectedSource() != "" || readers[1].Editor().ScrollY() != 0 {
		t.Fatal("first reader changed its sibling's presentation or selection")
	}
}

func TestCodeBlockSourceChangeLocateRetentionAndClearing(t *testing.T) {
	makeDoc := func(prefix string, lines int) string {
		var b strings.Builder
		for i := 1; i <= lines; i++ {
			b.WriteString(prefix)
			b.WriteString("\n")
		}
		return b.String()
	}

	t.Run("same-source-rebuild-keeps-locate", func(t *testing.T) {
		doc := makeDoc("alpha line", 200)
		var st codeblock.State
		st.SetSource(doc)
		st.ScrollTo(120)
		tt := testkit.New(t, func() {
			codeblock.CodeBlock(&st, doc, codeblock.Options{Height: 160, HideHeader: true})
		}, testkit.WithSize(400, 200))
		tt.Frame()
		first, last := st.Editor().VisibleLines()
		if first > 119 || last < 119 {
			t.Fatalf("same-source rebuild lost pending scroll: visible=%d..%d", first, last)
		}
		if len(st.Editor().LineBackgrounds) != 1 || st.Editor().LineBackgrounds[0].First != 119 {
			t.Fatalf("same-source rebuild lost locate pulse: %+v", st.Editor().LineBackgrounds)
		}
	})

	t.Run("streaming-append-keeps-locate", func(t *testing.T) {
		doc := makeDoc("stream line", 200)
		var st codeblock.State
		st.SetSource(doc)
		st.ScrollTo(120)
		source := doc + "appended line 201\nappended line 202\n"
		tt := testkit.New(t, func() {
			codeblock.CodeBlock(&st, source, codeblock.Options{Height: 160, HideHeader: true})
		}, testkit.WithSize(400, 200))
		tt.Frame()
		first, last := st.Editor().VisibleLines()
		if first > 119 || last < 119 {
			t.Fatalf("streaming append lost pending scroll: visible=%d..%d", first, last)
		}
		if len(st.Editor().LineBackgrounds) != 1 || st.Editor().LineBackgrounds[0].First != 119 {
			t.Fatalf("streaming append lost locate pulse: %+v", st.Editor().LineBackgrounds)
		}
	})

	t.Run("unrelated-document-clears-locate", func(t *testing.T) {
		docA := makeDoc("document A line", 200)
		docB := makeDoc("completely different document B", 250)
		var st codeblock.State
		st.SetSource(docA)
		st.ScrollTo(120)
		// Switch to an unrelated document before the first frame resolves pendingScrollLine.
		source := ui.NewSignal(docB)
		tt := testkit.New(t, func() {
			codeblock.CodeBlock(&st, source, codeblock.Options{Height: 160, HideHeader: true})
		}, testkit.WithSize(400, 200))
		tt.Frame()
		if len(st.Editor().LineBackgrounds) != 0 {
			t.Fatalf("switching to unrelated document kept stale locate pulse: %+v", st.Editor().LineBackgrounds)
		}
		if got := st.Editor().ScrollY(); got != 0 {
			t.Fatalf("switching to unrelated document applied stale pending scroll: scrollY=%v", got)
		}
		// On a mounted viewer, arm pendingScrollLine and pulse, reset scroll to 0, then swap to an unrelated doc.
		st.ScrollTo(180)
		st.Editor().SetScrollY(0)
		source.Set(makeDoc("third unrelated document C", 300))
		tt.Frame()
		if len(st.Editor().LineBackgrounds) != 0 {
			t.Fatalf("unrelated swap on mounted viewer kept stale locate pulse: %+v", st.Editor().LineBackgrounds)
		}
		if got := st.Editor().ScrollY(); got != 0 {
			t.Fatalf("unrelated swap applied stale pending scroll: scrollY=%v", got)
		}
	})

	for _, tc := range []struct {
		name string
		eol  string
	}{
		{name: "crlf-prefix-receipt-shifts-locate", eol: "\r\n"},
		{name: "bare-cr-prefix-receipt-shifts-locate", eol: "\r"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var body strings.Builder
			for i := 1; i <= 120; i++ {
				body.WriteString("stream body ")
				body.WriteString(strings.Repeat("x", i%5+1))
				body.WriteString(tc.eol)
			}
			initial := body.String()
			prefix := "restored head 1" + tc.eol + "restored head 2" + tc.eol + "restored head 3" + tc.eol

			// Case 1: pendingScrollLine + pulse armed before receipt arrives.
			var st codeblock.State
			st.SetSource(initial)
			st.ScrollTo(60) // 0-based line 59 in initial; becomes 0-based line 62 after 3-line prefix.
			source := ui.NewSignal(prefix + initial + "tail" + tc.eol)
			tt := testkit.New(t, func() {
				codeblock.CodeBlock(&st, source, codeblock.Options{
					Height:       160,
					HideHeader:   true,
					FollowOutput: prop.True,
				})
			}, testkit.WithSize(400, 200))
			tt.Frame()
			if len(st.Editor().LineBackgrounds) != 1 || st.Editor().LineBackgrounds[0].First != 62 {
				t.Fatalf("prefix receipt did not shift pulseLine to 62: %+v", st.Editor().LineBackgrounds)
			}
			first, last := st.Editor().VisibleLines()
			if first > 62 || last < 62 {
				t.Fatalf("prefix receipt did not shift pendingScrollLine to reveal line 62: visible=%d..%d", first, last)
			}

			// Case 2: active pulse on mounted paused viewer shifts when another 2-line prefix receipt arrives.
			st.ScrollTo(40) // 0-based line 39; becomes 0-based line 41 after 2-line prefix.
			tt.Frame()
			if len(st.Editor().LineBackgrounds) != 1 || st.Editor().LineBackgrounds[0].First != 39 {
				t.Fatalf("precondition: pulse not on line 39: %+v", st.Editor().LineBackgrounds)
			}
			source.Set("earlier 1" + tc.eol + "earlier 2" + tc.eol + source.Peek())
			tt.Frame()
			if len(st.Editor().LineBackgrounds) != 1 || st.Editor().LineBackgrounds[0].First != 41 {
				t.Fatalf("mounted prefix receipt did not shift active pulseLine to 41: %+v", st.Editor().LineBackgrounds)
			}
		})
	}
}

func TestSetSourceFromBufferListener(t *testing.T) {
	for _, next := range []string{"AB", "replacement"} {
		t.Run(next, func(t *testing.T) {
			var st codeblock.State
			st.SetSource("A")
			b := st.Editor().Buffer
			off := b.OnEdit(func(_, after editor.Snapshot, _ []editor.Change) {
				if after.String() == next {
					st.SetSource("AC\n")
				}
			})
			defer off()
			st.SetSource(next)
			if st.Source() != "AC\n" || b.String() != st.Source() {
				t.Errorf("source %q, buffer %q", st.Source(), b.String())
			}
			st.SetSource("ABC")
			if b.String() != "ABC" {
				t.Fatalf("buffer after next update %q", b.String())
			}
		})
	}
}
