package taginput_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/taginput"
)

func TestTagInputChipFocusRoundTripDuringPressCancelsRemoval(t *testing.T) {
	state := taginput.NewState("")
	values := ui.NewSignalFunc([]string{"alpha", "beta"}, slices.Equal)

	h := testkit.New(t, func() {
		taginput.Input(state, values, taginput.Options{
			Label: prop.Str("Tags"),
		})
	}, testkit.WithSize(420, 160), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)

	chip, ok := h.AccessByRole(ui.RoleButton, "Remove alpha")
	if !ok {
		t.Fatalf("missing alpha chip button; access=%+v", h.AccessAll())
	}
	pt := ui.Point{X: chip.Bounds.X + chip.Bounds.W/2, Y: chip.Bounds.Y + chip.Bounds.H/2}

	// Press alpha, move keyboard focus away to beta and back to alpha, then release.
	h.Press(pt, 0)
	h.Key(0, ui.KeyRight)
	if !h.Focused("Remove beta") {
		t.Fatalf("expected focus to move to beta while alpha held")
	}
	h.Key(0, ui.KeyLeft)
	if !h.Focused("Remove alpha") {
		t.Fatalf("expected focus to return to alpha before release")
	}
	h.Release(pt)
	h.Frame()

	if !slices.Equal(values.Peek(), []string{"alpha", "beta"}) {
		t.Fatalf("releasing alpha after focus round-trip deleted chip: values=%v", values.Peek())
	}

	// A clean subsequent click must still remove the chip.
	h.ClickAt(pt)
	h.Frame()
	if !slices.Equal(values.Peek(), []string{"beta"}) {
		t.Fatalf("clean click after canceled round-trip failed to remove chip: values=%v", values.Peek())
	}
}

func TestTagInputDynamicLabelLinksLabelledBy(t *testing.T) {
	state := taginput.NewState("")
	values := ui.NewSignalFunc([]string(nil), slices.Equal)
	labelSig := ui.NewSignal("")

	h := testkit.New(t, func() {
		taginput.Input(state, values, taginput.Options{
			Label: labelSig.Get,
		})
	}, testkit.WithSize(420, 160), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	// Transition Label from initially empty to non-empty after mount.
	labelSig.Set("Project tags")
	h.SettleFrames(2)

	// Clicking the dynamically mounted label text must focus the input via LabelledBy.
	labelBounds := h.MustFind("Project tags")
	h.ClickAt(labelBounds.Center())
	h.Frame()
	if !h.Focused("Project tags") {
		t.Fatal("clicking dynamically mounted label did not focus tag input (missing LabelledBy link)")
	}
}
