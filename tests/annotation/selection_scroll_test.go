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
	d, err := annotation.NewDocument("d", "v1", []annotation.Paragraph{
		{
			ID: "p",
			Spans: []ui.Span{
				{Text: strings.Repeat("abcde a long passage.\n", 40)},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	var st annotation.State
	var sc ui.Element

	h := testkit.New(t, func() {
		sc = ui.ScrollView().Style(s.Size(460, 340)).Children(func() {
			annotation.Reader(&st, d, annotation.ReaderOptions{})
		})
	}, testkit.WithSize(520, 560), testkit.WithReduceMotion(true))

	h.SetLocale("en")
	h.SettleFrames(2)

	sc.ScrollTo(0, 220)
	h.SettleFrames(2)

	end := ui.Point{X: 114, Y: 110}
	h.Press(ui.Point{X: 12, Y: 110}, 0)
	h.MoveTo(end)
	h.Release(end)
	h.SettleFrames(3)

	n, ok := h.AccessNamed("Annotation comment")
	if !st.HasSelection() || !ok || n.Offscreen {
		t.Fatal("missing visible draft")
	}

	h.Type("abc")

	if st.Draft() != "abc" {
		t.Fatalf("focused=%v draft=%q", n.Focused, st.Draft())
	}
}
