package card_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestCardZeroFrameKeepFocusDisabledGuards(t *testing.T) {
	// Zero-frame ancestor disable under KeepFocus blocks click release without stealing focus.
	ancDis := ui.NewSignal(false)
	openKF := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
			ui.Button("FocusHost")
			ui.Column().Disabled(ancDis).Children(func() {
				card.ExpandableCard(openKF, card.ExpandableCardOptions{
					Title: prop.Str("KeepCard"),
				}, func() { ui.Text("Details") }).KeepFocus()
			})
		})
	}, testkit.WithSize(420, 200), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("FocusHost") {
		t.Fatal("FocusHost did not take focus")
	}
	rk := h.MustAccessByRole(ui.RoleDisclosure, "KeepCard").Bounds
	pk := ui.Point{X: rk.X + rk.W/2, Y: rk.Y + rk.H/2}
	tt.Press(pk, 0)
	ancDis.Set(true)
	tt.Release(pk)
	if openKF.Peek() {
		t.Fatal("zero-frame KeepFocus ancestor disable allowed disclosure commit")
	}
	if !tt.Focused("FocusHost") {
		t.Fatal("KeepFocus card disturbed FocusHost")
	}
}

func TestCardSecondaryAndMiddleButtonCaptureGuards(t *testing.T) {
	for _, btn := range []int{1, 2} {
		t.Run(fmt.Sprintf("button=%d", btn), func(t *testing.T) {
			openExpA, openExpB := ui.NewSignal(false), ui.NewSignal(false)

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
					card.ExpandableCard(openExpA, card.ExpandableCardOptions{Title: prop.Str("ExpA")}, func() { ui.Text("A") })
					card.ExpandableCard(openExpB, card.ExpandableCardOptions{Title: prop.Str("ExpB")}, func() { ui.Text("B") })
				})
			}, testkit.WithSize(560, 260), testkit.WithReduceMotion(true))
			tt := h.Tester

			ra := h.MustAccessByRole(ui.RoleDisclosure, "ExpA").Bounds
			rb := h.MustAccessByRole(ui.RoleDisclosure, "ExpB").Bounds
			pa := ui.Point{X: ra.X + ra.W/2, Y: ra.Y + ra.H/2}
			pb := ui.Point{X: rb.X + rb.W/2, Y: rb.Y + rb.H/2}
			tt.Press(pa, 0)
			tt.PressButton(pb, btn, 0)
			tt.Release(pb)
			tt.ReleaseButton(pb, btn) // non-primary released LAST

			if openExpA.Peek() || openExpB.Peek() {
				t.Fatalf("button=%d capture steal toggled ExpandableCard: A=%v B=%v", btn, openExpA.Peek(), openExpB.Peek())
			}

			// Non-primary-last release must NOT poison subsequent keyboard Space activation on ExpB.
			if err := tt.Focus("ExpB"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeySpace)
			if !openExpB.Peek() {
				t.Fatalf("button=%d non-primary-last release poisoned subsequent keyboard activation on ExpB", btn)
			}
		})
	}
}
