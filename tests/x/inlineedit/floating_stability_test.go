package inlineedit_test

import (
	"math"
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/inlineedit"
)

func TestFloatingSelectionKeepsSiblingLayoutStable(t *testing.T) {
	const doc = "Select this sentence to revise inline."
	for _, finish := range []string{"discard", "accept"} {
		t.Run(finish, func(t *testing.T) {
			var state inlineedit.State
			source := ui.NewSignal(doc)
			var lastReq inlineedit.Request
			h := testkit.New(t, func() {
				ui.Column().Style(st.Width(480), st.Padding(16), st.Gap(12)).Children(func() {
					inlineedit.View(&state, source, inlineedit.Options{
						Embedded: false,
						Labels:   inlineedit.Labels{Hint: "Select text to revise"},
						OnRequest: func(r inlineedit.Request) {
							lastReq = r
						},
						OnAccept: func(c inlineedit.Change) {
							source.Set(c.After)
						},
					})
					button.Button("Sibling Below", button.Options{})
				})
			}, testkit.WithSize(560, 420), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(2)

			idleY := h.MustAccessNamed("Sibling Below").Bounds.Y

			selectText(t, &state, doc, 0, len("Select this"))
			h.SettleFrames(3)
			selectedY := h.MustAccessNamed("Sibling Below").Bounds.Y
			if delta := math.Abs(float64(selectedY - idleY)); delta != 0 {
				t.Fatalf("selecting text shifted Sibling Below by %.1f DIP (idle=%.1f -> selected=%.1f)", delta, idleY, selectedY)
			}

			state.SetInstruction("Keep it concise")
			h.MustClick("Rewrite")
			h.SettleFrames(2)
			generatingY := h.MustAccessNamed("Sibling Below").Bounds.Y
			if delta := math.Abs(float64(generatingY - idleY)); delta != 0 {
				t.Fatalf("generating phase shifted Sibling Below by %.1f DIP (idle=%.1f -> generating=%.1f)", delta, idleY, generatingY)
			}

			resolve(t, &state, lastReq, "Revise this")
			h.SettleFrames(2)
			reviewY := h.MustAccessNamed("Sibling Below").Bounds.Y
			if delta := math.Abs(float64(reviewY - idleY)); delta != 0 {
				t.Fatalf("review phase shifted Sibling Below by %.1f DIP (idle=%.1f -> review=%.1f)", delta, idleY, reviewY)
			}

			if finish == "discard" {
				state.Discard()
			} else {
				h.MustClick("Accept")
			}
			h.SettleFrames(3)
			afterY := h.MustAccessNamed("Sibling Below").Bounds.Y
			if delta := math.Abs(float64(afterY - idleY)); delta != 0 {
				t.Fatalf("%s shifted Sibling Below by %.1f DIP (idle=%.1f -> after=%.1f)", finish, delta, idleY, afterY)
			}
		})
	}
}

func TestFloatingReadOnlyAndEmbeddedLayoutContracts(t *testing.T) {
	const doc = "Read-only prose line."

	t.Run("readonly-floating-adds-no-hint-space", func(t *testing.T) {
		var roState, nilState inlineedit.State
		_ = nilState
		var roSibling, nilSibling ui.Element
		h := testkit.New(t, func() {
			ui.Row().Style(st.Width(sFill()), st.Gap(16), st.Padding(16)).Children(func() {
				ui.Column().Style(st.Width(240), st.Gap(12)).Children(func() {
					inlineedit.View(&roState, doc, inlineedit.Options{
						Embedded: false,
						ReadOnly: prop.True,
						Labels:   inlineedit.Labels{Hint: "Select text to revise"},
					})
					roSibling = button.Button("RO Sibling", button.Options{})
				})
				ui.Column().Style(st.Width(240), st.Gap(12)).Children(func() {
					inlineedit.View(nil, doc, inlineedit.Options{
						Embedded: false,
					})
					nilSibling = button.Button("Nil Sibling", button.Options{})
				})
			})
		}, testkit.WithSize(560, 260), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(2)

		if delta := math.Abs(float64(roSibling.Bounds().Y - nilSibling.Bounds().Y)); delta != 0 {
			t.Fatalf("read-only floating view added %.1f DIP extra space vs nil-state view (ro=%.1f nil=%.1f)",
				delta, roSibling.Bounds().Y, nilSibling.Bounds().Y)
		}
	})

	t.Run("embedded-replaces-hint-with-bar", func(t *testing.T) {
		var state inlineedit.State
		h := testkit.New(t, func() {
			ui.Column().Style(st.Width(480), st.Padding(16), st.Gap(12)).Children(func() {
				inlineedit.View(&state, doc, inlineedit.Options{
					Embedded:  true,
					Labels:    inlineedit.Labels{Hint: "Select text to revise"},
					OnRequest: func(inlineedit.Request) {},
				})
				button.Button("Embedded Sibling", button.Options{})
			})
		}, testkit.WithSize(560, 420), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(2)

		idleY := h.MustAccessNamed("Embedded Sibling").Bounds.Y
		selectText(t, &state, doc, 0, len("Read-only"))
		h.SettleFrames(3)
		activeY := h.MustAccessNamed("Embedded Sibling").Bounds.Y
		if activeY <= idleY {
			t.Fatalf("expected embedded bar to expand inline flow below prose (idle=%.1f active=%.1f)", idleY, activeY)
		}
		state.Discard()
		h.SettleFrames(3)
		afterY := h.MustAccessNamed("Embedded Sibling").Bounds.Y
		if delta := math.Abs(float64(afterY - idleY)); delta != 0 {
			t.Fatalf("embedded discard did not restore original sibling Y (idle=%.1f after=%.1f)", idleY, afterY)
		}
	})
}

func sFill() st.Length { return st.Fill }
