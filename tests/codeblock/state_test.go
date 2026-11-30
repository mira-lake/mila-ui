package codeblock_test

import (
	"math"
	"strings"
	"testing"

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
