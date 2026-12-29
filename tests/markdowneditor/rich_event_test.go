package markdowneditor_test

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRichToolbarKeepsFocusDuringComposition(t *testing.T) {
	for _, action := range []string{"Undo", "Bold"} {
		t.Run(action, func(t *testing.T) {
			var st markdowneditor.State
			st.SetMarkdown("abc")
			st.SetFormattingOpen(true)
			var changes, leaves []string
			tt := testkit.New(t, func() {
				root := markdowneditor.MarkdownEditor(&st, markdowneditor.Options{
					OnChange: func(md string) { changes = append(changes, md) },
				})
				root.OnFocusLeave(func() { leaves = append(leaves, st.Markdown()) })
				if action == "Undo" {
					ui.Watch(func() string { return st.Markdown() }, func(md, _ string) {
						if md != "abc" && md != "Xabc" {
							t.Errorf("host observed intermediate text %q", md)
						}
					})
				}
			}, testkit.WithSize(940, 500)).Tester
			tt.SetLocale("en")
			tt.Frame()
			focus(t, tt, "Markdown editor")
			tt.Type("X")
			tt.Compose("pin", 3)
			if err := tt.Click(action); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			want := []string{"Xabc"}
			if action == "Bold" {
				want = append(want, "Xpinabc")
			}
			if len(leaves) != 0 || !slices.Equal(changes, want) || st.Markdown() != want[len(want)-1] || st.Composing() || tt.TextInputState().Client == nil {
				t.Fatalf("changes=%q leaves=%q text=%q composing=%t", changes, leaves, st.Markdown(), st.Composing())
			}
		})
	}
}

func TestRichEditsBeforeBatchEnds(t *testing.T) {
	for _, action := range []string{"heading then mode", "double commit", "empty then blur"} {
		t.Run(action, func(t *testing.T) {
			var st markdowneditor.State
			st.SetMarkdown("abcdef")
			var ctx *ui.Context
			var outside ui.Element
			var changes []string
			tt := mountEditor(t, theme.AppearanceLight, &st, markdowneditor.Options{
				LeadingActions: func() { ctx = ui.Current(); outside = ui.Button("Outside") },
				OnChange:       func(md string) { changes = append(changes, md) },
			}, 940, 500)
			focus(t, tt, "Markdown editor")
			d := st.Document()
			if action == "empty then blur" {
				d.SetSelection(0, 1)
			}
			tt.Compose("pin", 3)
			c := tt.TextInputState().Client
			var want []string
			ctx.Post(func() {
				switch action {
				case "heading then mode":
					d.SetHeading(1)
					st.SetMode(markdowneditor.ModeSource)
					want = []string{"# abcdef"}
				case "double commit":
					c.ReplaceText(nil, "A")
					c.ReplaceText(nil, "B")
					want = []string{"Aabcdef", "ABabcdef"}
				case "empty then blur":
					c.SetMarkedText(nil, "", ui.TextInputRange{})
					outside.Focus()
					want = []string{"bcdef"}
					if !slices.Equal(changes, want) {
						t.Errorf("at blur: %q", changes)
					}
				}
			})
			tt.Frame()
			tt.Frame()
			if st.Composing() || !slices.Equal(changes, want) || st.Markdown() != want[len(want)-1] {
				t.Fatalf("composition=%t text=%q changes=%q want=%q", st.Composing(), st.Markdown(), changes, want)
			}
		})
	}
}

func TestRichMarkedRangeSequence(t *testing.T) {
	caret := ui.TextInputRange{Start: 1, End: 1}
	for _, tc := range []struct {
		name, raw    string
		at           int
		first        string
		span         ui.TextInputRange
		next, commit string
	}{
		{"repeat", "abc", 0, "哈哈", ui.TextInputRange{Start: 1, End: 2}, "哈", "哈哈abc"},
		{"suffix", "abc", 0, "pin", ui.TextInputRange{End: 1}, "in", "ininabc"},
		{"middle", "abc", 0, "pin", ui.TextInputRange{End: 1}, "q", "qinabc"},
		{"disjoint", "abc def", 3, "X", ui.TextInputRange{Start: 5, End: 8}, "X", "abcX X"},
		{"explicit", "abc", 0, "", ui.TextInputRange{Start: 2, End: 2}, "x", "abxc"},
		{"newlines", "abc", 0, "", ui.TextInputRange{}, "a\r\nb", "a\n\nbabc"},
		{"table", "| A | B |\n| --- | --- |\n| C | D |", 0, "", ui.TextInputRange{}, "a\nb", "| a<br>bA | B |\n| --- | --- |\n| C | D |"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var st markdowneditor.State
			var changes []string
			tt := mountEditor(t, theme.AppearanceLight, &st, markdowneditor.Options{OnChange: func(md string) {
				if st.Composing() {
					t.Fatalf("reported preedit %q", md)
				}
				changes = append(changes, md)
			}}, 940, 500)
			r := rand.New(rand.NewPCG(38, 4))
			for _, step := range r.Perm(9) {
				st.SetMarkdown(tc.raw)
				st.Document().SetSelection(tc.at, tc.at)
				tt.Frame()
				focus(t, tt, "Markdown editor")
				changes = nil
				c := tt.TextInputState().Client
				check := func(want bool) {
					t.Helper()
					_, marked := c.MarkedRange()
					if marked != want || marked != st.Composing() || marked && len(changes) != 0 {
						t.Fatalf("step %d: marked=%t composing=%t changes=%q text=%q", step, marked, st.Composing(), changes, st.Markdown())
					}
				}
				if tc.first != "" {
					c.SetMarkedText(nil, tc.first, caret)
					check(true)
				}
				c.SetMarkedText(&tc.span, tc.next, caret)
				check(true)
				if tc.first == "" && tc.span.Start == tc.at {
					tt.Frame()
					check(true)
				}
				var want []string
				text := tc.commit
				switch step % 3 {
				case 0:
					text = tc.raw
				case 1:
					c.UnmarkText()
					check(false)
				case 2:
					c.(ui.TextInputSelectionSetter).SetTextSelection(ui.TextInputRange{})
					check(false)
				}
				if step%3 != 0 {
					want = []string{text}
				}
				st.Dismiss()
				tt.Frame()
				if st.Composing() || !slices.Equal(changes, want) || st.Markdown() != text {
					t.Fatalf("step %d: text=%q changes=%q want %q", step, st.Markdown(), changes, want)
				}
			}
		})
	}
}

func TestRichSelectionCommitBeforeNextInput(t *testing.T) {
	for _, action := range []string{"key", "click", "blur"} {
		t.Run(action, func(t *testing.T) {
			var st markdowneditor.State
			st.SetMarkdown("abc")
			var changes []string
			var outside ui.Element
			tt := mountEditor(t, theme.AppearanceLight, &st, markdowneditor.Options{
				LeadingActions: func() { outside = ui.Button("Outside") },
				OnChange:       func(md string) { changes = append(changes, md) },
			}, 940, 500)
			focus(t, tt, "Markdown editor")
			field := access(t, tt, "Markdown editor")
			c := tt.TextInputState().Client
			c.SetMarkedText(nil, "a\r\nb", ui.TextInputRange{Start: 1, End: 1})
			c.(ui.TextInputSelectionSetter).SetTextSelection(ui.TextInputRange{})
			if _, marked := c.MarkedRange(); marked {
				t.Fatal("native selection did not commit")
			}
			const want = "a\n\nbabc"
			switch action {
			case "key":
				tt.KeyPress(0, ui.KeyLeft)
				tt.KeyRelease(0, ui.KeyLeft)
			case "click":
				tt.ClickAt(field.Bounds.Center())
			case "blur":
				outside.Focus()
			}
			tt.Frame()
			if st.Composing() || st.Markdown() != want || !slices.Equal(changes, []string{want}) {
				t.Fatalf("composing=%t text=%q changes=%q", st.Composing(), st.Markdown(), changes)
			}
			st.Dismiss()
			if st.Markdown() != want || !st.CanUndo() {
				t.Fatalf("lost commit or history: %q", st.Markdown())
			}
		})
	}
}
