package approval_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/approval"
)

func TestApprovalNearTouchDuringComposition(t *testing.T) {
	var st approval.State
	st.SetOpen(true)
	var card ui.Element
	var hits int
	h := testkit.New(t, func() {
		card = approval.Card(&st, approval.Options{
			Name:      prop.Str("Review"),
			Questions: []approval.Question{{Header: "Reason"}},
			Actions:   []approval.Action{{Label: "Approve", OnClick: func() { hits++ }}},
		})
	}, testkit.WithSize(540, 480), testkit.WithReduceMotion(true))
	h.MustClick("Reason")
	h.Compose("ni", 2)
	r := h.MustAccessByRole(ui.RoleButton, "Approve").Bounds
	p := r.Center()
	p.X = r.X - 5 // Outside the button but within touch reach.
	h.FingerDown(p)
	h.FingerUp(p)
	if st.Answer(0) != "ni" || hits != 0 {
		t.Fatalf("touch during composition: answer=%q decisions=%d", st.Answer(0), hits)
	}
	h.FingerDown(p)
	h.FingerUp(p)
	if hits != 1 {
		t.Fatalf("same touch after composition: decisions=%d", hits)
	}
	// A touch must start inside the card or menu panel. A touch snapped
	// from outside is indistinguishable from a press behind an overlay.
	outside := h.MustAccessByRole(ui.RoleButton, "Approve").Bounds.Center()
	outside.Y = card.Bounds().Y + card.Bounds().H + 2
	h.FingerDown(outside)
	h.FingerUp(outside)
	if hits != 1 {
		t.Fatal("touch outside card approved")
	}
}

func TestApprovalUnderSiblingOverlay(t *testing.T) {
	pass := ui.NewSignal(true)
	var hits int
	var st approval.State
	st.SetOpen(true)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			approval.Card(&st, approval.Options{
				Questions: []approval.Question{{Header: "Reason"}},
				Name:      prop.Str("Review"),
				Actions: []approval.Action{
					menuAction(func() { t.Error("unexpected rejection") }),
					{Label: "Approve", OnClick: func() { hits++ }},
				},
			})
			ui.Box().Style(s.Position(s.Absolute), s.Insets(0), s.ZIndex(32767)).PassThrough(pass)
		})
	}, testkit.WithSize(540, 480), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MustClick("Reason")
	pass.Set(false)
	h.Frame()
	h.Press(h.MustFind(rejectMenu).Center(), 0)
	stop := h.MustFind("Stop").Center()
	h.MoveTo(stop)
	h.Release(stop)
	h.Key(0, ui.KeyEscape)
	p := h.MustFind("Approve").Center()
	h.Press(h.MustFind("Reject").Center(), 0)
	h.MoveTo(p)
	h.PressButton(p, 1, 0)
	h.Release(p)
	h.ReleaseButton(p, 1)
	if hits != 0 {
		t.Errorf("secondary press stole approval: decisions=%d", hits)
	}
	h.ClickCount(p, 2)
	if hits != 0 {
		t.Errorf("double click approved: decisions=%d", hits)
	}
	h.MustClick("Reason")
	h.Compose("ni", 2)
	h.ClickAt(p)
	if hits != 0 || st.Answer(0) != "ni" {
		t.Errorf("click during composition: answer=%q decisions=%d", st.Answer(0), hits)
	}
	h.ClickAt(p)
	if hits != 0 {
		t.Errorf("click through overlay: decisions=%d", hits)
	}
	pass.Set(true)
	h.Frame()
	h.ClickAt(p)
	if hits != 1 {
		t.Errorf("normal click after composition: decisions=%d", hits)
	}
}
