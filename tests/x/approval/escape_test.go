package approval_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/x/approval"
)

func TestHeldEscapeClosesApprovalInsideDialog(t *testing.T) {
	var st approval.State
	st.SetOpen(true)
	open := ui.NewSignal(true)
	h := testkit.New(t, func() {
		surface.Dialog(open, surface.DialogOptions{Title: prop.Str("Confirm")}, func() {
			approval.Card(&st, approval.Options{Name: prop.Str("Review"), Questions: []approval.Question{{Header: "Note"}}})
		}, nil, nil)
	}, testkit.WithReduceMotion(true))
	h.SetLocale("en")
	for range 4 {
		if h.Focused("Note") {
			break
		}
		h.Key(0, ui.KeyTab)
	}
	if !h.Focused("Note") {
		t.Fatal("Tab did not reach question")
	}
	h.KeyPress(0, ui.KeyEscape)
	if st.Open() || !open.Peek() {
		t.Fatal("expected only the card to close")
	}
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	if !open.Peek() {
		t.Fatal("held Escape dismissed dialog")
	}
	h.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("fresh Escape did not dismiss dialog")
	}
}
