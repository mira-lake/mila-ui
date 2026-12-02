package codeblock_test

import (
	"math"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"unsafe"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/codeblock"
)

func TestCodeBlockOffsetClamping(t *testing.T) {
	for _, source := range []string{"", "a\r\n中文\r\n"} {
		var s codeblock.State
		s.SetSource(source)
		for _, tc := range []struct {
			offset int
			want   int
		}{
			{math.MinInt, 0},
			{-1, 0},
			{len(source) + 1, len(source)},
			{math.MaxInt, len(source)},
		} {
			if got := s.RawOffset(tc.offset); got != tc.want {
				t.Errorf("source=%q RawOffset(%d)=%d, want %d", source, tc.offset, got, tc.want)
			}
		}
		s.Select(math.MinInt, math.MaxInt)
		if got := s.SelectedSource(); got != source {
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
		var s codeblock.State
		for _, source := range snapshots {
			s.SetSource(source)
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
			var s codeblock.State
			s.SetSource(tc.original)
			buf := s.Editor().Buffer
			version := buf.Version()
			source := tc.original + tc.tail
			s.SetSource(source)
			var serialized strings.Builder
			if _, err := buf.WriteTo(&serialized); err != nil || serialized.String() != source {
				t.Fatalf("native serialization %q, want %q (error %v)", serialized.String(), source, err)
			}
			if buf != s.Editor().Buffer || buf.Modified() || buf.CanUndo() || buf.CanRedo() ||
				buf.LineCount() != editor.NewBuffer(source).LineCount() {
				t.Fatal("snapshot changed buffer ownership, history or line count")
			}
			// A late diagnostic distinguishes a tail edit from a full reset
			// even when the two happen to serialize to the same bytes.
			s.Editor().SetDiagnostics(version, []editor.Diagnostic{{Start: 1, End: 2}})
			start, end := buf.Len(), buf.Len()
			if tc.incremental {
				start, end = 1, 2
			}
			if ds := s.Editor().Diagnostics(); len(ds) != 1 || ds[0].Start != start || ds[0].End != end {
				t.Fatalf("diagnostic after append = %v, want range [%d,%d]", ds, start, end)
			}
		})
	}
}

func TestCodeBlockAppendAfterExternalBufferChange(t *testing.T) {
	const initial = "one\ntwo\n"
	for _, change := range []string{"same version replacement", "saved remote edit", "undo history", "redo history", "saved line ending"} {
		t.Run(change, func(t *testing.T) {
			var s codeblock.State
			s.SetSource(initial)
			view := s.Editor()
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
			s.SetSource(source)
			var serialized strings.Builder
			if _, err := buf.WriteTo(&serialized); err != nil || serialized.String() != source ||
				buf != view.Buffer || buf.Modified() || buf.CanUndo() || buf.CanRedo() {
				t.Fatalf("external buffer after append = %q, want clean snapshot %q (error %v)", serialized.String(), source, err)
			}
		})
	}
}

func TestCodeBlockFindAndSelectionAcrossLFAppend(t *testing.T) {
	var s codeblock.State
	source := "alpha\nneedle"
	tt := ui.NewTester(func(c *ui.Context) {
		codeblock.CodeBlock(c, &s, source, codeblock.Options{Controls: true, Height: 120})
	}, 480, 280)
	if err := tt.Click("查找代码"); err != nil {
		t.Fatal(err)
	}
	tt.Type("needle")
	if n, _ := s.Editor().FindMatches(); n != 1 {
		t.Fatalf("initial matches = %d", n)
	}
	s.Select(len(source), len("alpha\n"))
	selection := s.Editor().Selection()
	source += "\nneedle\nneedle"
	tt.Frame()
	if n, _ := s.Editor().FindMatches(); n != 3 || s.Editor().Selection() != selection ||
		s.SelectedSource() != "needle" || !tt.Focused("查找内容") {
		t.Fatalf("after append: matches=%d selection=%+v text=%q", n, s.Editor().Selection(), s.SelectedSource())
	}
	s.ScrollTo(4)
	tt.Frame()
	if lines := s.Editor().LineBackgrounds; len(lines) != 1 || lines[0].First != 3 {
		t.Fatalf("could not locate the last appended line: %v", lines)
	}
}

func TestCodeBlockAppendReleasesIntermediateSource(t *testing.T) {
	var s codeblock.State
	s.SetSource(strings.Repeat("initial\n", 1024))
	source := s.Source() + "first append\n"
	first := weak.Make(unsafe.StringData(source))
	s.SetSource(source)
	for range 320 {
		s.SetSource(s.Source() + "next line\n")
	}
	runtime.GC()
	if first.Value() != nil {
		t.Fatal("reader retained the storage of an intermediate snapshot")
	}
	runtime.KeepAlive(&s)
}

func TestCodeBlockReleasesOversizedCRLFIndex(t *testing.T) {
	var s codeblock.State
	for _, tc := range []struct {
		source    string
		raw, view []int
	}{
		{"a\nb\n", []int{0, 1, 2, 3, 4}, []int{0, 1, 2, 3, 4}},
		{"a\r\nb\r\n", []int{0, 1, 3, 4, 6}, []int{0, 1, 1, 2, 3, 3, 4}},
	} {
		s.SetSource(strings.Repeat("large\r\n", 8192))
		s.SetSource(tc.source)
		index := reflect.ValueOf(&s).Elem().FieldByName("breaks")
		if index.Cap() > 1024 || (index.Len() == 0 && !index.IsNil()) {
			t.Errorf("small source kept CRLF index len=%d cap=%d", index.Len(), index.Cap())
		}
		for i, want := range tc.raw {
			if got := s.RawOffset(i); got != want {
				t.Errorf("source %q RawOffset(%d)=%d, want %d", tc.source, i, got, want)
			}
		}
		for i, want := range tc.view {
			if got := s.ViewOffset(i); got != want {
				t.Errorf("source %q ViewOffset(%d)=%d, want %d", tc.source, i, got, want)
			}
		}
	}
}

func TestCodeBlockSnapshotBytePositionsAndEquality(t *testing.T) {
	var s codeblock.State
	s.SetSource("ab\r\n中文\r\nend\n")
	s.Select(10, 4) // Reversed selection of the original UTF-8 bytes.
	buffer, version := s.Editor().Buffer, s.Editor().Buffer.Version()
	s.SetSource(strings.Clone(s.Source()))
	if s.Editor().Buffer != buffer || buffer.Version() != version || s.SelectedSource() != "中文" {
		t.Fatal("equal snapshot reset the native buffer or selection")
	}
	s.SetSource("ab\ncdefghijkl\n")
	if got := s.Editor().Selection(); got != (editor.Selection{Anchor: 10, Head: 4}) {
		t.Fatalf("replacement tracked normalized rather than original byte offsets: %+v", got)
	}
	s.SetSource("ab\r\nxy")
	if got := s.SelectedSource(); got != "xy" {
		t.Fatalf("shortening did not clamp original endpoints: %q", got)
	}
	s.Select(3, 6) // The middle of CRLF resolves to the newline's beginning.
	if got := s.SelectedSource(); got != "\r\nxy" {
		t.Fatalf("selection split CRLF: %q", got)
	}
	if buffer.CanUndo() || buffer.Modified() {
		t.Fatal("snapshot replacement became an editable document change")
	}
}

func TestCodeBlockScrollToBeforeFirstView(t *testing.T) {
	var s codeblock.State
	source := strings.Repeat("line\r\n", 500)
	s.SetSource(source)
	s.ScrollTo(450)
	tt := ui.NewTester(func(c *ui.Context) {
		codeblock.CodeBlock(c, &s, source, codeblock.Options{Height: 160})
	}, 400, 250)
	tt.Frame()
	first, last := s.Editor().VisibleLines()
	if first > 449 || last < 449 {
		t.Fatalf("initial ScrollTo did not reveal line 450: visible=%d..%d scroll=%v", first, last, s.Editor().ScrollY())
	}
	s.ScrollTo(math.MinInt)
	tt.Frame()
	if got := s.Editor().ScrollY(); got != 0 {
		t.Fatalf("negative line did not clamp to the beginning: %v", got)
	}
}

func TestCodeBlockIndependentKeyedFindAndHiddenLifetime(t *testing.T) {
	var readers [2]codeblock.State
	hidden := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().Children(func() {
			for i := range readers {
				ui.Column(c.Key(i)).FillWidth().Hidden(i == 0 && hidden).Children(func() {
					codeblock.CodeBlock(c.Key("reader"), &readers[i], strings.Repeat("needle\r\n", 100), codeblock.Options{
						Title: "source", Height: 120, Controls: true, Collapsible: true,
					})
				})
			}
		})
	}, 440, 500)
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
	readers[0].Collapsed, hidden = true, true
	for range 3 {
		tt.Frame()
	}
	hidden = false
	tt.Frame()
	readers[0].Collapsed = false
	tt.Frame()
	if n, _ := readers[0].Editor().FindMatches(); n != 100 || readers[0].SelectedSource() != "needle" || readers[0].Editor().ScrollY() <= 0 {
		t.Fatal("hide/collapse round trip lost independent reading state")
	}
	if readers[1].Collapsed || readers[1].SelectedSource() != "" || readers[1].Editor().ScrollY() != 0 {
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
		var s codeblock.State
		s.SetSource(doc)
		s.ScrollTo(120)
		tt := ui.NewTester(func(c *ui.Context) {
			codeblock.CodeBlock(c, &s, doc, codeblock.Options{Height: 160, HideHeader: true})
		}, 400, 200)
		tt.Frame()
		first, last := s.Editor().VisibleLines()
		if first > 119 || last < 119 {
			t.Fatalf("same-source rebuild lost pending scroll: visible=%d..%d", first, last)
		}
		if len(s.Editor().LineBackgrounds) != 1 || s.Editor().LineBackgrounds[0].First != 119 {
			t.Fatalf("same-source rebuild lost locate pulse: %+v", s.Editor().LineBackgrounds)
		}
	})

	t.Run("streaming-append-keeps-locate", func(t *testing.T) {
		doc := makeDoc("stream line", 200)
		var s codeblock.State
		s.SetSource(doc)
		s.ScrollTo(120)
		source := doc + "appended line 201\nappended line 202\n"
		tt := ui.NewTester(func(c *ui.Context) {
			codeblock.CodeBlock(c, &s, source, codeblock.Options{Height: 160, HideHeader: true})
		}, 400, 200)
		tt.Frame()
		first, last := s.Editor().VisibleLines()
		if first > 119 || last < 119 {
			t.Fatalf("streaming append lost pending scroll: visible=%d..%d", first, last)
		}
		if len(s.Editor().LineBackgrounds) != 1 || s.Editor().LineBackgrounds[0].First != 119 {
			t.Fatalf("streaming append lost locate pulse: %+v", s.Editor().LineBackgrounds)
		}
	})

	t.Run("unrelated-document-clears-locate", func(t *testing.T) {
		docA := makeDoc("document A line", 200)
		docB := makeDoc("completely different document B", 250)
		var s codeblock.State
		s.SetSource(docA)
		s.ScrollTo(120)
		// Switch to an unrelated document before the first frame resolves pendingScrollLine.
		source := docB
		tt := ui.NewTester(func(c *ui.Context) {
			codeblock.CodeBlock(c, &s, source, codeblock.Options{Height: 160, HideHeader: true})
		}, 400, 200)
		tt.Frame()
		if len(s.Editor().LineBackgrounds) != 0 {
			t.Fatalf("switching to unrelated document kept stale locate pulse: %+v", s.Editor().LineBackgrounds)
		}
		if got := s.Editor().ScrollY(); got != 0 {
			t.Fatalf("switching to unrelated document applied stale pending scroll: scrollY=%v", got)
		}
		// On a mounted viewer, arm pendingScrollLine and pulse, reset scroll to 0, then swap to an unrelated doc.
		// Without clearing pendingScrollLine on unrelated replacement, DrawOver would jump back to line 180.
		s.ScrollTo(180)
		s.Editor().SetScrollY(0)
		source = makeDoc("third unrelated document C", 300)
		tt.Frame()
		if len(s.Editor().LineBackgrounds) != 0 {
			t.Fatalf("unrelated swap on mounted viewer kept stale locate pulse: %+v", s.Editor().LineBackgrounds)
		}
		if got := s.Editor().ScrollY(); got != 0 {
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
			var s codeblock.State
			s.SetSource(initial)
			s.ScrollTo(60) // 0-based line 59 in initial; becomes 0-based line 62 after 3-line prefix.
			source := prefix + initial + "tail" + tc.eol
			tt := ui.NewTester(func(c *ui.Context) {
				codeblock.CodeBlock(c, &s, source, codeblock.Options{
					Height:       160,
					HideHeader:   true,
					FollowOutput: true,
				})
			}, 400, 200)
			tt.Frame()
			if len(s.Editor().LineBackgrounds) != 1 || s.Editor().LineBackgrounds[0].First != 62 {
				t.Fatalf("prefix receipt did not shift pulseLine to 62: %+v", s.Editor().LineBackgrounds)
			}
			first, last := s.Editor().VisibleLines()
			if first > 62 || last < 62 {
				t.Fatalf("prefix receipt did not shift pendingScrollLine to reveal line 62: visible=%d..%d", first, last)
			}

			// Case 2: active pulse on mounted paused viewer shifts when another 2-line prefix receipt arrives.
			s.ScrollTo(40) // 0-based line 39; becomes 0-based line 41 after 2-line prefix.
			tt.Frame()
			if len(s.Editor().LineBackgrounds) != 1 || s.Editor().LineBackgrounds[0].First != 39 {
				t.Fatalf("precondition: pulse not on line 39: %+v", s.Editor().LineBackgrounds)
			}
			source = "earlier 1" + tc.eol + "earlier 2" + tc.eol + source
			tt.Frame()
			if len(s.Editor().LineBackgrounds) != 1 || s.Editor().LineBackgrounds[0].First != 41 {
				t.Fatalf("mounted prefix receipt did not shift active pulseLine to 41: %+v", s.Editor().LineBackgrounds)
			}
		})
	}
}
