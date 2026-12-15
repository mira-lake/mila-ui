package inlineedit_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/inlineedit"
	"github.com/mira-lake/mila-ui/ui/textdiff"
)

func TestInlineEditZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	t.Run("IdleReviewAndPromptUnmount", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		var state inlineedit.State
		doc := "Release notes draft for the next milestone."
		source := ui.NewSignal(doc)

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
				ui.Show(mounted, func() {
					inlineedit.View(&state, source, inlineedit.Options{
						OnAccept: func(ch inlineedit.Change) {
							source.Set(ch.After)
						},
					}).Key("inlineedit-idle")
				})
				ui.Button("Outside")
			})
		}, testkit.WithSize(560, 420))
		h.SetLocale("en")

		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)

		// Exercise select -> begin -> resolve (Review) -> discard back to Idle and verify zero idle repaints.
		if err := state.Select(doc, inlineedit.Selection{Start: 0, End: 13}); err != nil {
			t.Fatalf("Select: %v", err)
		}
		state.SetInstruction("Tighten phrasing")
		req, err := state.Begin()
		if err != nil {
			t.Fatalf("Begin: %v", err)
		}
		cmp, err := textdiff.Compare(req.Text, "Summary notes", textdiff.Words)
		if err != nil {
			t.Fatalf("Compare: %v", err)
		}
		if err := state.Resolve(req, cmp); err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		h.Frame()
		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)

		state.Discard()
		h.MustClick("Outside")
		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)

		// Re-enter Prompt phase (opening rewrite bar and focusing input), then unmount cleanly.
		if err := state.Select(doc, inlineedit.Selection{Start: 0, End: 13}); err != nil {
			t.Fatalf("re-Select: %v", err)
		}
		h.SettleFrames(4)
		testkit.AssertCleanUnmount(t, h, mounted)
	})

	t.Run("GeneratingPhaseActiveUnmount", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		var state inlineedit.State
		doc := "Draft paragraph for rewrite."
		source := ui.NewSignal(doc)

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				ui.Show(mounted, func() {
					inlineedit.View(&state, source, inlineedit.Options{}).Key("inlineedit-generating")
				})
			})
		}, testkit.WithSize(560, 420))
		h.SetLocale("en")

		if err := state.Select(doc, inlineedit.Selection{Start: 0, End: 15}); err != nil {
			t.Fatalf("Select: %v", err)
		}
		state.SetInstruction("Make concise")
		if _, err := state.Begin(); err != nil {
			t.Fatalf("Begin: %v", err)
		}
		h.SettleFrames(8)
		testkit.AssertCleanUnmount(t, h, mounted)
	})
}
