package radiocard_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/radiocard"
)

func TestKeyboardSelectionCancelsHeldCard(t *testing.T) {
	selected := ui.NewSignal("local")
	var calls []string

	h := testkit.New(t, func() {
		radiocard.RadioCards(selected, []radiocard.Option{
			{ID: "local", Label: "Local"},
			{ID: "shared", Label: "Shared"},
			{ID: "dedicated", Label: "Dedicated"},
		}, radiocard.Options{
			Label:    prop.Str("Workspace"),
			OnChange: func(id string) { calls = append(calls, id) },
		})
	}, testkit.WithSize(640, 260), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	p := h.MustAccessByRole(ui.RoleRadio, "Local").Bounds.Center()
	h.Press(p, 0)
	h.Key(0, ui.KeyRight)
	if selected.Peek() != "shared" {
		t.Fatalf("arrow key did not select shared: selected=%q calls=%v", selected.Peek(), calls)
	}
	h.Release(p)

	if selected.Peek() != "shared" || len(calls) != 1 || calls[0] != "shared" {
		t.Fatalf("stale mouse release overwrote keyboard selection: selected=%q calls=%v sharedFocused=%t",
			selected.Peek(), calls, h.Focused("Shared"))
	}
	for i, name := range []string{"Local", "Shared", "Local"} {
		h.MustClick(name)
		if len(calls) != i+2 || !h.Focused(name) {
			t.Fatalf("click %s: calls=%v", name, calls)
		}
	}
}
