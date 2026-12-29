package taginput_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/taginput"
)

func TestUndoRestoresCommaWithoutSubmitting(t *testing.T) {
	st := taginput.NewState("alpha,")
	tags := ui.NewSignalFunc([]string{}, nil)
	n := 0

	h := testkit.New(t, func() {
		taginput.Input(st, tags, taginput.Options{
			Label:    prop.Str("Tags"),
			Comma:    true,
			OnChange: func([]string) { n++ },
		})
	})

	h.MustClick("Tags")
	h.Key(0, ui.KeyEnd)
	h.Type("x")

	if st.Draft.Peek() != "alpha,x" {
		t.Fatal(st.Draft.Peek())
	}

	if !h.Command("undo") {
		t.Fatal("undo was unavailable")
	}

	if n != 0 || st.Draft.Peek() != "alpha," {
		t.Fatalf("tags=%q draft=%q calls=%d",
			tags.Peek(), st.Draft.Peek(), n)
	}
	h.Command("selectAll")
	h.SetClipboard("beta,")
	if !h.Command("paste") || n != 1 || len(tags.Peek()) != 1 || tags.Peek()[0] != "beta" {
		t.Fatalf("paste did not commit exactly once: tags=%q calls=%d", tags.Peek(), n)
	}
}
