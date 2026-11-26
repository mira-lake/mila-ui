package textdiff_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/textdiff"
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
			for _, s := range segments {
				n := utf8.RuneCountInString(s.Text)
				oldEnd, newEnd := oldAt, newAt
				if s.Kind != textdiff.Inserted {
					oldEnd += n
				}
				if s.Kind != textdiff.Deleted {
					newEnd += n
				}
				if s.OldStart != oldAt || s.OldEnd != oldEnd || s.NewStart != newAt || s.NewEnd != newEnd {
					t.Fatalf("invalid rune ranges at (%d, %d): %+v", oldAt, newAt, s)
				}
				if (oldAt != oldEnd && string(old[oldAt:oldEnd]) != s.Text) ||
					(newAt != newEnd && string(next[newAt:newEnd]) != s.Text) {
					t.Fatalf("range does not reconstruct source: %+v", s)
				}
				shared = shared || s.Kind == textdiff.Unchanged && strings.Contains(s.Text, tc.shared)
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
		tt := ui.NewTester(func(c *ui.Context) {
			textdiff.View(c.Key("source"), cmp, textdiff.Options{Display: tc.mode, Description: "Source text"})
		}, 480, 240)
		plain := ui.NewTester(func(c *ui.Context) {
			ui.Text(c.Key("source"), tc.want).FillWidth().MinWidth(0).FontSize(14).
				LineHeight(1.7).Selectable().Description("Source text")
		}, 480, 240)
		plainAllocs := testing.AllocsPerRun(20, plain.Frame)
		if allocs := testing.AllocsPerRun(20, tt.Frame); allocs > plainAllocs+2 {
			t.Errorf("display %v allocated %.1f objects per warm frame, plain text %.1f", tc.mode, allocs, plainAllocs)
		}
		info, ok := tt.Access(tc.want)
		if !ok || info.Description != "Source text" {
			t.Errorf("display %v lost its full accessible name or description", tc.mode)
		}
		if err := tt.Click(tc.want); err != nil {
			t.Fatal(err)
		}
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Key(ui.Ctrl, ui.KeyC)
		if got := tt.Clipboard(); got != tc.want {
			t.Errorf("display %v copied %q, want %q", tc.mode, got, tc.want)
		}
	}
}
