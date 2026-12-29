package annotation_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/annotation"
)

func TestReviewEmptyCommentCount(t *testing.T) {
	d, err := annotation.NewDocument("doc", "r", []annotation.Paragraph{{ID: "p", Spans: []ui.Span{{Text: "example"}}}})
	if err != nil {
		t.Fatal(err)
	}
	var st annotation.State
	st.Reset(d)
	n, err := st.Add(selected("p", 0, 2), "body")
	if err != nil {
		t.Fatal(err)
	}
	tt := testkit.New(t, func() { annotation.Review(&st, d, annotation.ReviewOptions{}) })
	tt.SetLocale("en")
	tt.Frame()
	for _, body := range []string{"", "   "} {
		st.Update(n.ID, body)
		tt.Frame()
		if !tt.HasText("0") || !tt.HasText("Suggest a change, ask a question, or say what to keep…") {
			t.Errorf("empty comment counted or no placeholder: %v", tt.Texts())
		}
	}
	st.Update(n.ID, "restored")
	tt.Frame()
	if tt.HasText("0") || !tt.HasText("restored") {
		t.Error("count did not recover")
	}
}
