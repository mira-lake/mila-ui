package textdiff_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/textdiff"
)

func assertExactRuneRanges(t *testing.T, before, after string, segs []textdiff.Segment) {
	t.Helper()
	oldRunes, newRunes := []rune(before), []rune(after)
	oldAt, newAt := 0, 0
	for _, s := range segs {
		n := utf8.RuneCountInString(s.Text)
		oldEnd, newEnd := oldAt, newAt
		if s.Kind != textdiff.Inserted {
			oldEnd += n
		}
		if s.Kind != textdiff.Deleted {
			newEnd += n
		}
		if s.OldStart != oldAt || s.OldEnd != oldEnd || s.NewStart != newAt || s.NewEnd != newEnd {
			t.Fatalf("invalid rune range at (%d,%d): %+v", oldAt, newAt, s)
		}
		if oldAt != oldEnd && string(oldRunes[oldAt:oldEnd]) != s.Text {
			t.Fatalf("old slice mismatch for %+v", s)
		}
		if newAt != newEnd && string(newRunes[newAt:newEnd]) != s.Text {
			t.Fatalf("new slice mismatch for %+v", s)
		}
		oldAt, newAt = oldEnd, newEnd
	}
	if oldAt != len(oldRunes) || newAt != len(newRunes) {
		t.Fatalf("incomplete coverage: got (%d,%d), want (%d,%d)", oldAt, newAt, len(oldRunes), len(newRunes))
	}
}

func TestWordDiffPreservesPunctuationOnAppend(t *testing.T) {
	cases := []struct {
		name      string
		before    string
		after     string
		wantUnch  string
		wantIns   string
	}{
		{
			name:     "exclamation sentence append",
			before:   "Please contact Support with questions.",
			after:    "Please contact Support with questions. Thank you!",
			wantUnch: "Please contact Support with questions.",
			wantIns:  " Thank you!",
		},
		{
			name:     "period sentence append",
			before:   "Please contact Support with questions.",
			after:    "Please contact Support with questions. See FAQ.",
			wantUnch: "Please contact Support with questions.",
			wantIns:  " See FAQ.",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cmp, err := textdiff.Compare(tc.before, tc.after, textdiff.Words)
			if err != nil {
				t.Fatal(err)
			}
			segs := cmp.Segments()
			assertExactRuneRanges(t, tc.before, tc.after, segs)
			if len(segs) != 2 || segs[0].Kind != textdiff.Unchanged || segs[0].Text != tc.wantUnch ||
				segs[1].Kind != textdiff.Inserted || segs[1].Text != tc.wantIns {
				t.Fatalf("unexpected segments: %+v", segs)
			}
		})
	}
}

func TestWordDiffSpaceToNewlineAndTrailingSpaces(t *testing.T) {
	t.Run("space replaced by newline keeps surrounding words", func(t *testing.T) {
		before, after := "Second line", "Second\nline"
		cmp, err := textdiff.Compare(before, after, textdiff.Words)
		if err != nil {
			t.Fatal(err)
		}
		segs := cmp.Segments()
		assertExactRuneRanges(t, before, after, segs)
		want := []struct {
			kind textdiff.Kind
			text string
		}{
			{textdiff.Unchanged, "Second"},
			{textdiff.Deleted, " "},
			{textdiff.Inserted, "\n"},
			{textdiff.Unchanged, "line"},
		}
		if len(segs) != len(want) {
			t.Fatalf("got %+v, want %+v", segs, want)
		}
		for i, w := range want {
			if segs[i].Kind != w.kind || segs[i].Text != w.text {
				t.Fatalf("seg[%d] = %+v, want %+v", i, segs[i], w)
			}
		}
	})

	t.Run("trailing spaces and CRLF do not mark unchanged words", func(t *testing.T) {
		before := "  First line\r\n\tSecond line  \r\n"
		after := " First line\n\tSecond line\n"
		cmp, err := textdiff.Compare(before, after, textdiff.Words)
		if err != nil {
			t.Fatal(err)
		}
		segs := cmp.Segments()
		assertExactRuneRanges(t, before, after, segs)
		for _, s := range segs {
			if s.Kind != textdiff.Unchanged && strings.Trim(s.Text, " \t\r\n") != "" {
				t.Fatalf("non-whitespace text was marked changed: %+v (all: %+v)", s, segs)
			}
		}
	})

	t.Run("unrelated multi-word replacement stays grouped", func(t *testing.T) {
		before, after := "foo bar", "baz qux"
		cmp, err := textdiff.Compare(before, after, textdiff.Words)
		if err != nil {
			t.Fatal(err)
		}
		segs := cmp.Segments()
		assertExactRuneRanges(t, before, after, segs)
		if len(segs) != 2 || segs[0].Kind != textdiff.Deleted || segs[0].Text != "foo bar" ||
			segs[1].Kind != textdiff.Inserted || segs[1].Text != "baz qux" {
			t.Fatalf("multi-word replacement fragmented on space: %+v", segs)
		}
	})
}

func TestWhitespaceDiffRendersVisibleSymbols(t *testing.T) {
	t.Run("space to newline renders middle dot and return symbol", func(t *testing.T) {
		cmp, err := textdiff.Compare("Second line", "Second\nline", textdiff.Words)
		if err != nil {
			t.Fatal(err)
		}
		tt := ui.NewTester(func(c *ui.Context) {
			textdiff.View(c, cmp, textdiff.Options{})
		}, 400, 120)
		if _, ok := tt.AccessByRole(ui.RoleDeletion, "·"); !ok {
			t.Fatal("deleted space did not render visible · marker")
		}
		if _, ok := tt.AccessByRole(ui.RoleInsertion, "⏎\n"); !ok {
			t.Fatal("inserted newline did not render visible ⏎ marker with line break")
		}
		if _, bad := tt.AccessByRole(ui.RoleDeletion, "Second"); bad {
			t.Fatal("unchanged word Second was marked deleted")
		}
		if _, bad := tt.AccessByRole(ui.RoleDeletion, "line"); bad {
			t.Fatal("unchanged word line was marked deleted")
		}
	})

	t.Run("tab replacement renders arrow marker", func(t *testing.T) {
		cmp, err := textdiff.Compare("a\tb", "a b", textdiff.Words)
		if err != nil {
			t.Fatal(err)
		}
		tt := ui.NewTester(func(c *ui.Context) {
			textdiff.View(c, cmp, textdiff.Options{})
		}, 400, 120)
		if _, ok := tt.AccessByRole(ui.RoleDeletion, "→"); !ok {
			t.Fatal("deleted tab did not render visible → marker")
		}
		if _, ok := tt.AccessByRole(ui.RoleInsertion, "·"); !ok {
			t.Fatal("inserted space did not render visible · marker")
		}
	})

	t.Run("source displays stay verbatim without markers", func(t *testing.T) {
		before := "  First line\r\n\tSecond line  \r\n"
		after := " First line\n\tSecond line\n"
		cmp, err := textdiff.Compare(before, after, textdiff.Words)
		if err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct {
			mode textdiff.Display
			want string
		}{
			{textdiff.OriginalOnly, before},
			{textdiff.ReplacementOnly, after},
		} {
			tt := ui.NewTester(func(c *ui.Context) {
				textdiff.View(c, cmp, textdiff.Options{Display: tc.mode})
			}, 400, 160)
			if !tt.HasText(tc.want) || tt.HasText("·") || tt.HasText("⏎") || tt.HasText("→") {
				t.Fatalf("display %v leaked visible whitespace markers", tc.mode)
			}
		}
	})

	t.Run("consecutive inserted newlines wrap, copy, and reuse display strings", func(t *testing.T) {
		before, after := "top\nbottom", "top\n\n\n\nbottom"
		cmp, err := textdiff.Compare(before, after, textdiff.Words)
		if err != nil {
			t.Fatal(err)
		}
		tt := ui.NewTester(func(c *ui.Context) {
			textdiff.View(c, cmp, textdiff.Options{})
		}, 400, 240)
		ins, ok := tt.AccessByRole(ui.RoleInsertion, "⏎\n⏎\n⏎\n")
		if !ok {
			t.Fatalf("consecutive inserted newlines did not render with insertion role; segments=%+v", cmp.Segments())
		}
		// 3 inserted lines at default 14 DIP × 1.7 line height = 71.4 DIP.
		if ins.Bounds.H < 65 {
			t.Fatalf("consecutive inserted newlines did not span 3 lines: bounds=%+v", ins.Bounds)
		}
		wantCombined := "top\n⏎\n⏎\n⏎\nbottom"
		full, ok := tt.Find(wantCombined)
		if !ok || full.H <= ins.Bounds.H {
			t.Fatalf("combined text bounds %+v did not wrap around inserted newlines %+v", full, ins.Bounds)
		}
		if err := tt.Click(wantCombined); err != nil {
			t.Fatal(err)
		}
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Key(ui.Ctrl, ui.KeyC)
		if got := tt.Clipboard(); got != wantCombined {
			t.Fatalf("copied combined text = %q, want %q", got, wantCombined)
		}
	})
}

func TestWordDiffPunctuationShiftPreservesCombiningMarks(t *testing.T) {
	before := "a.\u0301"
	after := "a. next.\u0301"
	cmp, err := textdiff.Compare(before, after, textdiff.Words)
	if err != nil {
		t.Fatal(err)
	}
	segs := cmp.Segments()
	assertExactRuneRanges(t, before, after, segs)
	for _, s := range segs {
		if strings.HasPrefix(s.Text, "\u0301") {
			t.Fatalf("combining mark was split from its base punctuation: %+v", segs)
		}
	}
}

func TestWordDiffRefinementBudgetReportsCoarse(t *testing.T) {
	before := "A" + strings.Repeat(" ", 9000)
	after := "B" + strings.Repeat("\t", 9000)
	cmp, err := textdiff.Compare(before, after, textdiff.Words)
	if err != nil {
		t.Fatal(err)
	}
	if !cmp.Coarse() {
		t.Fatal("secondary token budget fallback did not report Coarse() == true")
	}
	assertExactRuneRanges(t, before, after, cmp.Segments())
}
