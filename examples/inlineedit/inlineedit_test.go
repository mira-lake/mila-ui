package inlineeditexamples_test

import (
	"testing"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	inlineeditexamples "github.com/mira-lake/mila-ui/examples/inlineedit"
	"github.com/mira-lake/mila-ui/ui/inlineedit"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const sampleDocument = "Keep inline edits focused on the selected passage.\nPreserve surrounding context unchanged."

func firstLineSelection() inlineedit.Selection {
	return inlineedit.Selection{Start: 0, End: utf8.RuneCountInString("Keep inline edits focused on the selected passage.")}
}

func TestAIInlineEditExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	sel := firstLineSelection()

	t.Run("AIInlineEdit-01", func(t *testing.T) {
		model := &inlineeditexamples.Model{Document: ui.NewSignal(sampleDocument)}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(680), style.Padding(theme.SpaceGroup)).Children(func() {
				inlineeditexamples.AIInlineEdit01(model, func(inlineedit.Request) {}, func(inlineedit.Request) {})
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if model.Edit.Phase() != inlineedit.Idle {
			t.Fatalf("phase = %v, want Idle", model.Edit.Phase())
		}
		if !tt.HasText("Keep inline edits focused on the selected passage.") {
			t.Fatal("missing document text")
		}
	})

	t.Run("AIInlineEdit-02", func(t *testing.T) {
		model := &inlineeditexamples.Model{Document: ui.NewSignal(sampleDocument)}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(680), style.Padding(theme.SpaceGroup)).Children(func() {
				inlineeditexamples.AIInlineEdit02(model, sel, "Make concise", func(inlineedit.Request) {}, func(inlineedit.Request) {})
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if model.Edit.Phase() != inlineedit.Prompt {
			t.Fatalf("phase = %v, want Prompt", model.Edit.Phase())
		}
	})

	t.Run("AIInlineEdit-03", func(t *testing.T) {
		model := &inlineeditexamples.Model{Document: ui.NewSignal(sampleDocument)}
		requests, cancels := 0, 0
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(680), style.Padding(theme.SpaceGroup)).Children(func() {
				inlineeditexamples.AIInlineEdit03(
					model, sel, "Make concise",
					func(inlineedit.Request) { requests++ },
					func(inlineedit.Request) { cancels++ },
				)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if requests != 1 || model.Edit.Phase() != inlineedit.Generating {
			t.Fatalf("requests=%d phase=%v", requests, model.Edit.Phase())
		}
		if err := tt.Click("Stop"); err != nil {
			t.Fatalf("click Stop: %v", err)
		}
		if cancels != 1 || model.Edit.Phase() != inlineedit.Prompt {
			t.Fatalf("after Stop: cancels=%d phase=%v", cancels, model.Edit.Phase())
		}
	})

	t.Run("AIInlineEdit-04", func(t *testing.T) {
		model := &inlineeditexamples.Model{Document: ui.NewSignal(sampleDocument)}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(680), style.Padding(theme.SpaceGroup)).Children(func() {
				inlineeditexamples.AIInlineEdit04(
					model, sel, "Make concise", "Keep inline edits concise.",
					func(inlineedit.Request) {}, func(inlineedit.Request) {},
				)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if model.Edit.Phase() != inlineedit.Review {
			t.Fatalf("phase = %v, want Review", model.Edit.Phase())
		}
		if err := tt.Click("Accept"); err != nil {
			t.Fatalf("click Accept: %v", err)
		}
		want := "Keep inline edits concise.\nPreserve surrounding context unchanged."
		if model.Document.Peek() != want {
			t.Fatalf("document = %q, want %q", model.Document.Peek(), want)
		}
	})

	t.Run("AIInlineEdit-05", func(t *testing.T) {
		model := &inlineeditexamples.Model{Document: ui.NewSignal(sampleDocument)}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(680), style.Padding(theme.SpaceGroup)).Children(func() {
				inlineeditexamples.AIInlineEdit05(
					model, sel, "Make concise", "Provider timed out",
					func(inlineedit.Request) {}, func(inlineedit.Request) {},
				)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if model.Edit.Phase() != inlineedit.Failed {
			t.Fatalf("phase = %v, want Failed", model.Edit.Phase())
		}
	})

	t.Run("AIInlineEdit-06", func(t *testing.T) {
		model := &inlineeditexamples.Model{Document: ui.NewSignal(sampleDocument)}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(680), style.Padding(theme.SpaceGroup)).Children(func() {
				inlineeditexamples.AIInlineEdit06(
					model, sel, "Remove the opening sentence",
					func(inlineedit.Request) {}, func(inlineedit.Request) {},
				)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if model.Edit.Phase() != inlineedit.Review {
			t.Fatalf("phase = %v, want Review", model.Edit.Phase())
		}
		if err := tt.Click("Delete selection"); err != nil {
			t.Fatalf("click Delete selection: %v", err)
		}
		if model.Edit.Phase() != inlineedit.Idle {
			t.Fatalf("phase after deletion = %v, want Idle", model.Edit.Phase())
		}
		want := "\nPreserve surrounding context unchanged."
		if model.Document.Peek() != want {
			t.Fatalf("document = %q, want %q", model.Document.Peek(), want)
		}
	})
}
