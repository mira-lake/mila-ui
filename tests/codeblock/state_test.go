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
		var s codeblock.CodeBlockState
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
	var s codeblock.CodeBlockState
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
	var s codeblock.CodeBlockState
	source := strings.Repeat("line\r\n", 500)
	s.SetSource(source)
	s.ScrollTo(450)
	tt := ui.NewTester(func(c *ui.Context) {
		codeblock.CodeBlock(c, &s, source, codeblock.CodeBlockOptions{Height: 160})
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
	var readers [2]codeblock.CodeBlockState
	hidden := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().Children(func() {
			for i := range readers {
				ui.Column(c.Key(i)).FillWidth().Hidden(i == 0 && hidden).Children(func() {
					codeblock.CodeBlock(c.Key("reader"), &readers[i], strings.Repeat("needle\r\n", 100), codeblock.CodeBlockOptions{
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
