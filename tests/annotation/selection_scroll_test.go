package annotation_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/annotation"
)

func TestVisibleSelectionTakesTyping(t *testing.T) {
	const line = "abcde a long passage.\n"
	d, err := annotation.NewDocument("d", "v1", []annotation.Paragraph{{ID: "p", Spans: []ui.Span{{Text: strings.Repeat(line, 45)}}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"single", "early hook", "two readers", "replace"} {
		t.Run(mode, func(t *testing.T) {
			var st annotation.State
			var sc ui.Element
			search := ui.NewSignal("")
			h := testkit.New(t, func() {
				if mode == "early hook" {
					ui.AfterFrame(func() {})
				}
				ui.Row().Style(s.Align(s.Start)).Children(func() {
					sc = ui.ScrollView().Style(s.Size(440, 320)).Children(func() {
						annotation.Reader(&st, d, annotation.ReaderOptions{})
					})
					if mode == "two readers" {
						ui.ScrollView().Style(s.Size(440, 320)).Children(func() {
							annotation.Reader(&st, d, annotation.ReaderOptions{})
						})
					}
					ui.TextInput(search).Label("Search").Style(s.Width(120))
				})
			}, testkit.WithSize(1040, 550), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(2)
			sc.ScrollTo(0, 480)
			h.SettleFrames(2)
			end := ui.Point{X: 114, Y: 110}
			h.Press(ui.Point{X: 12, Y: 110}, 0)
			h.MoveTo(end)
			h.Release(end)
			h.SettleFrames(4)
			n := h.MustAccessNamed("Annotation comment")
			if !st.HasSelection() || n.Offscreen || n.Bounds.Center().X > 440 {
				t.Fatalf("wrong editor: %v", n.Bounds)
			}
			if mode == "replace" {
				h.MustFocus("Search")
				if err := st.Select(d, selected("p", 0, 5)); err != nil {
					t.Fatal(err)
				}
				h.SettleFrames(3)
				h.Type("x")
				if search.Peek() != "x" || st.Draft() != "" {
					t.Fatalf("search=%q draft=%q", search.Peek(), st.Draft())
				}
				return
			}
			h.Type("abc")
			if st.Draft() != "abc" {
				t.Fatalf("draft=%q focused=%t", st.Draft(), n.Focused)
			}
		})
	}
}
