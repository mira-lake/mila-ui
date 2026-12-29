package markdowneditor_test

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMarkdownEditSequence(t *testing.T) {
	r := rand.New(rand.NewPCG(731, 9))
	var st markdowneditor.State
	draft := "abc\n"
	st.SetMarkdown(draft)
	calls := 0
	tt := mountEditor(t, theme.AppearanceLight, &st, markdowneditor.Options{
		Label: prop.Str("Draft"),
		OnChange: func(md string) {
			if st.Composing() {
				t.Fatalf("reported preedit %q", md)
			}
			draft = md
			calls++
		},
	}, 940, 500)
	rich := func() {
		st.SetMode(markdowneditor.ModeRich)
		tt.Frame()
		focus(t, tt, "Draft")
	}
	for step := range 100 {
		before, count := draft, calls
		action := r.IntN(10)
		switch action {
		case 0:
			focus(t, tt, "Draft")
			tt.Type("x")
		case 1:
			rich()
			d := st.Document()
			n := d.Text().Len() + 1
			d.SetSelection(r.IntN(n), r.IntN(n))
		case 2, 3:
			rich()
			tt.Compose("pin", 3)
			if action == 2 {
				tt.Type("q")
			} else {
				st.Dismiss()
			}
		case 4:
			rich()
			d := st.Document()
			d.SetSelection(0, 0)
			c := tt.TextInputState().Client
			caret := ui.TextInputRange{Start: 1, End: 1}
			c.SetMarkedText(nil, "a", caret)
			c.UnmarkText()
			tt.Frame()
			if draft != "a"+before || calls != count+1 {
				t.Fatalf("step %d: first commit %q after %q, notifications=%d", step, draft, before, calls-count)
			}
			before, count = draft, calls
			c.SetMarkedText(&ui.TextInputRange{End: 1}, "b", caret)
			st.Dismiss()
		case 5:
			st.Undo()
		case 6:
			st.Redo()
		case 7:
			if st.Mode() == markdowneditor.ModeSource {
				st.SetMode(markdowneditor.ModeRich)
			} else {
				st.SetMode(markdowneditor.ModeSource)
			}
		case 8:
			st.SetMode(markdowneditor.ModeSource)
			tt.Frame()
			src := st.SourceState()
			ending := "\r\n"
			if src.Buffer.LineEnding() == ending {
				ending = "\n"
			}
			src.Buffer.SetLineEnding(ending)
			// Programmatic writes belong to the host.
			draft = strings.ReplaceAll(strings.ReplaceAll(draft, "\r\n", "\n"), "\n", ending)
		case 9:
			draft = "fresh\n"
			st.SetMarkdown(draft)
		}
		tt.Frame()
		if st.Composing() || st.Markdown() != draft || (action == 3 || action == 4) && (draft != before || calls != count) {
			t.Fatalf("step %d action %d after %q: text=%q draft=%q notifications=%d", step, action, before, st.Markdown(), draft, calls-count)
		}
	}
}

func TestRichCompositionSequence(t *testing.T) {
	for _, end := range []string{"empty", "blur", "mode", "selection", "host selection", "dismiss", "load", "readonly", "unmount", "unmark", "same", "partial"} {
		t.Run(end, func(t *testing.T) {
			r := rand.New(rand.NewPCG(121, 8))
			var st markdowneditor.State
			ro, show := ui.NewSignal(false), ui.NewSignal(true)
			var changes []string
			var outside ui.Element
			tt := testkit.New(t, func() {
				outside = ui.Button("Outside")
				ui.Show(show.Get, func() {
					markdowneditor.MarkdownEditor(&st, markdowneditor.Options{Label: prop.Str("Draft"), ReadOnly: ro.Get, OnChange: func(md string) {
						if st.Composing() {
							t.Fatalf("reported preedit %q", md)
						}
						changes = append(changes, md)
					}})
				})
			}, testkit.WithSize(940, 500)).Tester
			caret := ui.TextInputRange{Start: 1, End: 1}
			for _, i := range r.Perm(6) {
				st.SetMode(markdowneditor.ModeRich)
				st.SetMarkdown("abcdef")
				show.Set(true)
				ro.Set(false)
				tt.Frame()
				changes = nil
				focus(t, tt, "Draft")
				doc := st.Document()
				start := r.IntN(3)
				doc.SetSelection(start, 6)
				c := tt.TextInputState().Client
				mark := "p"
				if end == "same" {
					mark = "abcdef"[start:]
				}
				if end == "partial" {
					mark = "pin"
				}
				c.SetMarkedText(nil, mark, caret)
				want := "abcdef"[:start] + mark
				switch end {
				case "empty":
					c.SetMarkedText(nil, "", ui.TextInputRange{})
					want = "abcdef"[:start]
				case "blur":
					outside.Focus()
				case "mode":
					st.SetMode(markdowneditor.ModeSource)
				case "selection":
					c.(ui.TextInputSelectionSetter).SetTextSelection(ui.TextInputRange{})
				case "host selection":
					doc.SetSelection(0, 0)
					want = "abcdef"[:start]
					if _, marked := c.MarkedRange(); marked || st.Composing() {
						t.Fatalf("host selection: native=%t composing=%t", marked, st.Composing())
					}
				case "unmark", "same":
					c.UnmarkText()
				case "partial":
					c.SetMarkedText(&ui.TextInputRange{Start: start + 1, End: start + 3}, "q", caret)
					tt.Frame()
					if !st.Composing() || len(changes) != 0 {
						t.Fatalf("partial: composing=%t changes=%q", st.Composing(), changes)
					}
					c.UnmarkText()
					want = "abcdef"[:start] + "pq"
				default:
					tt.Frame()
					if i%2 == 0 {
						doc.Edit(func(e *richtext.Edit) { n := e.Text().Len(); e.ReplaceString(n, n, "X", richtext.Attributes{}) })
					} else {
						doc.SetHeading(1)
					}
					want = st.Markdown()
					a, b := doc.Selection()
					switch end {
					case "dismiss":
						st.Dismiss()
					case "load":
						st.SetMarkdown("next")
					case "readonly":
						ro.Set(true)
					case "unmount":
						show.Set(false)
					}
					tt.Frame()
					if x, y := doc.Selection(); x != a || y != b || !doc.CanUndo() {
						t.Fatalf("host selection=%d..%d want %d..%d, undo=%t", x, y, a, b, doc.CanUndo())
					}
				}
				tt.Frame()
				st.Dismiss()
				tt.Frame()
				var notified []string
				if want != "abcdef" {
					notified = []string{want}
				}
				if end == "load" {
					want = "next"
				}
				if st.Composing() || st.Markdown() != want || !slices.Equal(changes, notified) {
					t.Fatalf("step %d: composing=%t text=%q changes=%q want %q changes=%q", i, st.Composing(), st.Markdown(), changes, want, notified)
				}
				if end == "selection" || end == "blur" || end == "unmark" {
					st.Undo()
					if st.Markdown() != "abcdef" {
						t.Fatal("lost undo")
					}
					st.Redo()
					if st.Markdown() != want {
						t.Fatal("lost redo")
					}
				}
			}
		})
	}
}
