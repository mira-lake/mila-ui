package taginput_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/taginput"
)

func TestHeldEnterDoesNotSubmitPrefilledDraft(t *testing.T) {
	st := taginput.NewState("")
	tags := ui.NewSignalFunc([]string{}, slices.Equal)
	changes := 0

	h := testkit.New(t, func() {
		taginput.Input(st, tags, taginput.Options{
			Label: prop.Str("Tags"),
			OnChange: func(v []string) {
				changes++
				if len(v) == 1 {
					st.Draft.Set("next")
				}
			},
		})
	})

	h.Key(0, ui.KeyTab)
	h.Type("apple")
	h.KeyPress(0, ui.KeyEnter)

	if changes != 1 || st.Draft.Peek() != "next" {
		t.Fatalf("initial add failed: changes=%d draft=%q", changes, st.Draft.Peek())
	}

	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	if changes != 1 {
		t.Fatalf("held Enter submitted host-prefilled draft: changes=%d tags=%v draft=%q", changes, tags.Peek(), st.Draft.Peek())
	}
	h.Key(0, ui.KeyEnter)
	if changes != 2 || !slices.Equal(tags.Peek(), []string{"apple", "next"}) {
		t.Fatalf("new Enter did not submit next draft: %v", tags.Peek())
	}
}
