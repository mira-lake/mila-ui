package tag_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/tag"
)

func TestAnimatedTagsClearBeforeBlurCommit(t *testing.T) {
	ids := ui.NewSignalFunc([]string{"a"}, slices.Equal)
	n := 0

	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.TextInput(ui.NewSignal("Beta")).
				Label("Editor").
				OnFocus(func(in bool) {
					if !in {
						ids.Set([]string{"b"})
					}
				})

			tag.AnimatedTags(ids, []tag.AnimatedItem{
				{ID: "a", Label: "Alpha"},
				{ID: "b", Label: "Beta"},
			}, tag.AnimatedTagsOptions{
				ShowClear: true,
				OnChange:  func([]string) { n++ },
			})
		})
	}, testkit.WithSize(440, 300))

	h.SetLocale("en")
	if err := h.Focus("Editor"); err != nil {
		t.Fatal(err)
	}

	x, ok := h.AccessByRole(ui.RoleButton, "Clear")
	if !ok {
		t.Fatal("Clear missing")
	}

	p := x.Bounds.Center()
	h.Press(p, 0)

	if !slices.Equal(ids.Peek(), []string{"b"}) {
		t.Fatal("no blur")
	}

	h.Release(p)

	if !slices.Equal(ids.Peek(), []string{"b"}) || n != 0 {
		t.Fatalf("ids=%v calls=%d", ids.Peek(), n)
	}
	h.ClickAt(p)
	if len(ids.Peek()) != 0 || n != 1 {
		t.Fatalf("fresh clear: ids=%v calls=%d", ids.Peek(), n)
	}
}
