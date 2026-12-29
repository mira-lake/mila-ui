package markdowneditor_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
)

func TestDeletedSelectionDoesNotMoveToDuplicate(t *testing.T) {
	var s markdowneditor.State
	s.SetMarkdown("A=10 B=10")

	h := testkit.New(t, func() {
		markdowneditor.MarkdownEditor(&s, markdowneditor.Options{})
	}, testkit.WithSize(980, 500))
	h.SetLocale("en")

	selectLast := func(label string) {
		h.MustFocus(label)
		h.Key(0, ui.KeyEnd)
		h.Key(ui.Shift, ui.KeyLeft)
		h.Key(ui.Shift, ui.KeyLeft)
	}

	selectLast("Markdown editor")
	if a, b := s.Document().Selection(); a != 9 || b != 7 {
		t.Fatalf("%d..%d", a, b)
	}

	h.MustClick("Source")
	selectLast("Markdown source editor")
	h.Key(0, ui.KeyBackspace)

	if got := s.Markdown(); got != "A=10 B=" {
		t.Fatal(got)
	}

	h.MustClick("Rich")
	h.Key(0, ui.KeyTab)
	if !h.Focused("Markdown editor") {
		t.Fatal("Tab did not reach editor")
	}

	a, b := s.Document().Selection()
	h.Type("25")

	if got := s.Markdown(); got != "A=10 B=25" {
		t.Fatalf("selection=%d..%d got=%q", a, b, got)
	}
}
