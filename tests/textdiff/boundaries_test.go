package textdiff_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/annotation"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/textdiff"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestWordBoundariesKeepSharedBreaksAndGraphemes(t *testing.T) {
	tests := []struct {
		name, before, after, shared string
	}{
		{"CRLF", "a\r\n b", "a\r\n\tb", "\r\n"},
		{"NEL", "a\u0085 b", "a\u0085\tb", "\u0085"},
		{"line separator", "a\u2028 b", "a\u2028\tb", "\u2028"},
		{"paragraph separator", "a\u2029 b", "a\u2029\tb", "\u2029"},
		{"vertical tab", "a\v b", "a\v\tb", "\v"},
		{"form feed", "a\f b", "a\f\tb", "\f"},
		{"space with combining mark", "old \u0301", "new \u0301", " \u0301"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cmp, err := textdiff.Compare(tc.before, tc.after, textdiff.Words)
			if err != nil {
				t.Fatal(err)
			}
			old, next := []rune(tc.before), []rune(tc.after)
			oldAt, newAt := 0, 0
			shared := false
			segments := cmp.Segments()
			for _, seg := range segments {
				n := utf8.RuneCountInString(seg.Text)
				oldEnd, newEnd := oldAt, newAt
				if seg.Kind != textdiff.Inserted {
					oldEnd += n
				}
				if seg.Kind != textdiff.Deleted {
					newEnd += n
				}
				if seg.OldStart != oldAt || seg.OldEnd != oldEnd || seg.NewStart != newAt || seg.NewEnd != newEnd {
					t.Fatalf("invalid rune ranges at (%d, %d): %+v", oldAt, newAt, seg)
				}
				if (oldAt != oldEnd && string(old[oldAt:oldEnd]) != seg.Text) ||
					(newAt != newEnd && string(next[newAt:newEnd]) != seg.Text) {
					t.Fatalf("range does not reconstruct source: %+v", seg)
				}
				shared = shared || seg.Kind == textdiff.Unchanged && strings.Contains(seg.Text, tc.shared)
				oldAt, newAt = oldEnd, newEnd
			}
			if !shared || oldAt != len(old) || newAt != len(next) {
				t.Fatalf("shared %q or exact ranges lost: %+v", tc.shared, segments)
			}
		})
	}
}

func TestCompareValidatesSharedParagraphs(t *testing.T) {
	const limit = 256 << 10
	prefix := strings.Repeat("界\n", limit/len("界\n")-1)
	before, after := prefix+"甲\n", prefix+"乙\n"
	for _, mode := range []textdiff.Granularity{textdiff.Words, textdiff.Characters} {
		cmp, err := textdiff.Compare(before, after, mode)
		if err != nil {
			t.Fatal(err)
		}
		if cmp.Coarse() || cmp.Original() != before || cmp.Replacement() != after {
			t.Fatal("local edit at the input limit lost its fine comparison or source")
		}
		for _, tc := range []struct{ name, old, next string }{
			{"oversized original", before + "x", after},
			{"oversized replacement", before, after + "x"},
			{"invalid shared prefix", "\xff\nA", "\xff\nB"},
			{"invalid shared suffix", "A\n\xff", "B\n\xff"},
		} {
			if cmp, err := textdiff.Compare(tc.old, tc.next, mode); err == nil || cmp != nil {
				t.Errorf("%s, mode %v: expected an error and no comparison", tc.name, mode)
			}
		}
	}
}

func TestSourceDisplayHasPlainTextFrameCost(t *testing.T) {
	const tail = " \t\r\n👩‍💻\n"
	before := strings.Repeat("甲界", 60) + tail
	after := strings.Repeat("乙界", 60) + tail
	cmp, err := textdiff.Compare(before, after, textdiff.Characters)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(cmp.Segments()); cmp.Coarse() || n < 100 {
		t.Fatalf("fixture did not produce many fine segments: %d", n)
	}
	for _, tc := range []struct {
		mode textdiff.Display
		want string
	}{
		{textdiff.OriginalOnly, before},
		{textdiff.ReplacementOnly, after},
	} {
		h := testkit.New(t, func() {
			textdiff.View(cmp, textdiff.Options{Display: tc.mode, Description: prop.Str("Source text")}).Key("source")
		}, testkit.WithSize(480, 240), testkit.WithMode(theme.AppearanceLight))

		plain := testkit.New(t, func() {
			ui.Text(tc.want).Key("source").Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.FontSize(14),
				s.LineHeight(1.7),
			).Selectable().Description("Source text")
		}, testkit.WithSize(480, 240), testkit.WithMode(theme.AppearanceLight))

		plainAllocs := testing.AllocsPerRun(20, plain.Frame)
		if allocs := testing.AllocsPerRun(20, h.Frame); allocs > plainAllocs+2 {
			t.Errorf("display %v allocated %.1f objects per warm frame, plain text %.1f", tc.mode, allocs, plainAllocs)
		}
		info := h.MustAccessNamed(tc.want)
		if info.Description != "Source text" {
			t.Errorf("display %v lost its description: %+v", tc.mode, info)
		}
		h.MustClick(tc.want)
		h.Key(ui.Cmd, ui.KeyA)
		h.Key(ui.Cmd, ui.KeyC)
		if got := h.Clipboard(); got != tc.want {
			t.Errorf("display %v copied %q, want %q", tc.mode, got, tc.want)
		}
	}
}

func BenchmarkViewDenseDiffResize(b *testing.B) {
	var oldLines, newLines strings.Builder
	for i := range 36 {
		if i > 0 {
			oldLines.WriteByte('\n')
			newLines.WriteByte('\n')
		}
		oldLines.WriteString("alpha old0 beta old1 gamma old2 delta old3 epsilon old4 zeta old5")
		newLines.WriteString("alpha new0 beta new1 gamma new2 delta new3 epsilon new4 zeta new5")
	}
	cmp, err := textdiff.Compare(oldLines.String(), newLines.String(), textdiff.Words)
	if err != nil {
		b.Fatal(err)
	}
	if len(cmp.Segments()) < 200 {
		b.Fatalf("expected dense multi-line diff fixture, got %d segments", len(cmp.Segments()))
	}

	var widths [257]float32
	for i := range widths {
		widths[i] = 260 + float32(i)
	}
	widthSig := ui.NewSignal(widths[0])
	h := testkit.New(b, func() {
		ui.Column().Style(
			s.Width(func() s.Length { return s.Px(widthSig.Get()) }),
		).Children(func() {
			textdiff.View(cmp, textdiff.Options{})
		})
	}, testkit.WithSize(560, 800), testkit.WithMode(theme.AppearanceLight))
	h.Frame()

	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		widthSig.Set(widths[i%len(widths)])
		h.Frame()
	}
}

func TestCollapsedViewClearsMarkers(t *testing.T) {
	cmp, err := textdiff.Compare("old", "new", textdiff.Words)
	if err != nil {
		t.Fatal(err)
	}
	width := ui.NewSignal(float32(240))
	var view ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(func() s.Length { return s.Px(width.Get()) }), s.MinWidth(0)).Children(func() { view = textdiff.View(cmp, textdiff.Options{}) })
	})
	for _, w := range []float32{240, 0, 240} {
		width.Set(w)
		h.Frame()
		if view.Bounds().W != w {
			t.Fatalf("view width = %v, want %v", view.Bounds().W, w)
		}
		b := h.MustAccessByRole(ui.RoleDeletion, "old").Bounds
		if (w == 0 && (b.W != 0 || b.H != 0)) || (w > 0 && (b.W <= 0 || b.H <= 0)) {
			t.Errorf("width %v: marker %+v", w, b)
		}
	}
}

func TestSourceGetterUsesNativeTextKeys(t *testing.T) {
	cmp, err := textdiff.Compare("old", "new", textdiff.Words)
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []textdiff.Display{textdiff.OriginalOnly, textdiff.ReplacementOnly} {
		sig := ui.NewSignal(cmp)
		calls := 0
		h := testkit.New(t, func() {
			textdiff.View(sig.Get, textdiff.Options{Display: mode}).OnKey(func(ui.KeyEvent) bool { calls++; return true })
		})
		want := "old"
		if mode == textdiff.ReplacementOnly {
			want = "new"
		}
		h.MustClick(want)
		h.Key(ui.Cmd, ui.KeyA)
		h.Key(ui.Cmd, ui.KeyC)
		if calls != 2 || h.Clipboard() != "" {
			t.Errorf("display %v: key calls %d, clipboard %q", mode, calls, h.Clipboard())
		}
		sig.Set(nil)
		h.Frame()
		if h.HasText(want) {
			t.Fatal("stale source")
		}
	}
}

func TestSelectionDragAcrossSnapshotUpdate(t *testing.T) {
	const next = "abcdefghijklmnopqrstuvwxyz"
	a, err := textdiff.Compare("old text for review", "new text for review", textdiff.Words)
	if err != nil {
		t.Fatal(err)
	}
	b, err := textdiff.Compare(next, next, textdiff.Words)
	if err != nil {
		t.Fatal(err)
	}
	for _, move := range []bool{false, true} {
		sig := ui.NewSignal(a)
		h := testkit.New(t, func() { textdiff.View(sig.Get, textdiff.Options{}) }, testkit.WithSize(360, 100))
		box := h.MustFind("oldnew text for review")
		y := box.Y + box.H/2
		h.Press(ui.Point{X: box.X + box.W/12, Y: y}, 0)
		end := ui.Point{X: box.X + box.W/4, Y: y}
		h.MoveTo(end)
		sig.Set(b)
		h.Frame()
		if move {
			box = h.MustFind(next)
			end = ui.Point{X: box.X + box.W + box.H, Y: box.Y + 2*box.H}
			h.MoveTo(end)
		}
		h.Release(end)
		h.Key(ui.Cmd, ui.KeyC)
		got := h.Clipboard()
		if !move && got != "" || !strings.HasSuffix(next, got) {
			t.Errorf("continued drag %t: copied %q", move, got)
		}
	}
}

func TestSnapshotStoresOneSegmentSlice(t *testing.T) {
	var cmp *textdiff.Comparison
	allocs := testing.AllocsPerRun(20, func() {
		var err error
		cmp, err = textdiff.Compare("same", "same", textdiff.Characters)
		if err != nil {
			t.Fatal(err)
		}
	})
	// One snapshot and one segment array. The public copy is made on demand.
	if allocs > 2 {
		t.Errorf("equal snapshot allocated %.1f objects", allocs)
	}
	if got := cmp.Segments(); len(got) != 1 || got[0].Kind != textdiff.Unchanged {
		t.Fatalf("equal snapshot: %+v", got)
	}
}

func TestRevisionHeadingKeepsWeight(t *testing.T) {
	const prefix = "Heading lorem ipsum "
	makeDoc := func(rev, word string) *annotation.Document {
		d, err := annotation.NewDocument("doc", rev, []annotation.Paragraph{{ID: "heading", Heading: 1, Spans: []ui.Span{{Text: prefix + word}}}})
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	var st annotation.State
	st.Reset(makeDoc("v1", "old"))
	next := makeDoc("v2", "new")
	var sample ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Align(s.Start), s.Height(s.Fill)).Children(func() {
			sample = ui.Text(prefix).PreserveSpaces().Style(s.FontSize(28), s.FontWeight(600))
			annotation.Reader(&st, next, annotation.ReaderOptions{FontSize: 16})
		})
	}, testkit.WithSize(740, 420))
	h.SetLocale("en")
	h.Frame()
	h.MustClick("Compare changes")
	h.Frame()
	start := h.MustFind(prefix + "oldnew")
	marker := h.MustAccessByRole(ui.RoleDeletion, "old").Bounds
	if delta := marker.X - start.X - sample.Bounds().W; delta < -3 || delta > 4 {
		t.Errorf("heading prefix %.1f, expected semibold %.1f", marker.X-start.X, sample.Bounds().W)
	}
}

func TestCombinedInheritsParentWeight(t *testing.T) {
	const prefix = "Heading lorem ipsum "
	cmp, err := textdiff.Compare(prefix+"old", prefix+"new", textdiff.Words)
	if err != nil {
		t.Fatal(err)
	}
	var sample ui.Element
	bold := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Align(s.Start), s.FontWeight(func() s.Weight {
			if bold.Get() {
				return s.Bold
			}
			return s.Regular
		})).Children(func() {
			sample = ui.Text(prefix).PreserveSpaces().Style(s.FontSize(24))
			textdiff.View(cmp, textdiff.Options{FontSize: 24})
		})
	}, testkit.WithSize(700, 200))
	for _, v := range []bool{false, true} {
		bold.Set(v)
		h.Frame()
		marker := h.MustAccessByRole(ui.RoleDeletion, "old").Bounds
		if delta := marker.X - sample.Bounds().W; delta < -3 || delta > 4 {
			t.Errorf("bold %v: marker %.1f, expected prefix %.1f", v, marker.X, sample.Bounds().W)
		}
	}
}
