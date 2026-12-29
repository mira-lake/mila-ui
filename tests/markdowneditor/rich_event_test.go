package markdowneditor_test

import (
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
