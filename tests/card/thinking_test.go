package card_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestThinkingCardLifecycleAndToggle(t *testing.T) {
	expanded := ui.NewSignal(true)
	busy := ui.NewSignal(true)
	ready := ui.NewSignal(false)
	view := ui.NewSignal(card.TranslationViewTranslated)

	h := testkit.New(t, func() {
		card.ThinkingCard(expanded, card.ThinkingCardOptions{
			OriginalSummary:   prop.Str("Checking schema constraints"),
			TranslatedSummary: prop.Str("核对数据结构约束"),
			Busy:              busy.Get,
			Succeeded:         func() bool { return !busy.Get() },
			TranslationReady:  ready.Get,
			View:              view.Get,
			OnViewChange:      view.Set,
			Detail: func(v card.TranslationView) {
				if v == card.TranslationViewTranslated {
					ui.Text("已翻译的推理正文")
					return
				}
				ui.Text("Original reasoning trace")
			},
		}).Key("thinking-card-test")
	}, testkit.WithSize(720, 480))
	tt := h.Tester
	tt.SetLocale("zh-Hans")

	// While busy and translation is not ready, show original summary and hide translated badge/toggle.
	if !tt.HasText("Checking schema constraints") {
		t.Fatal("expected original summary while thinking is busy")
	}
	if tt.HasText("已翻译") {
		t.Fatal("translated badge should not appear before translation completes")
	}

	// Complete reasoning and mark translation ready.
	busy.Set(false)
	ready.Set(true)
	tt.Frame()

	if !tt.HasText("核对数据结构约束") {
		t.Fatal("expected translated summary once translation is ready")
	}
	if !tt.HasText("已翻译的推理正文") {
		t.Fatal("expected translated detail body once translation is ready")
	}
	if !tt.HasText("已翻译") {
		t.Fatal("expected outer translated indicator badge once translation is ready")
	}

	// Toggle in place from translated to original via expanded toggle button.
	if err := tt.Click("查看原文"); err != nil {
		t.Fatalf("click show original: %v", err)
	}
	if view.Peek() != card.TranslationViewOriginal {
		t.Fatalf("view = %v, want TranslationViewOriginal", view.Peek())
	}
	if !tt.HasText("Original reasoning trace") {
		t.Fatal("expected original detail after toggling to original")
	}

	// Toggle back to translated.
	if err := tt.Click("查看译文"); err != nil {
		t.Fatalf("click show translation: %v", err)
	}
	if view.Peek() != card.TranslationViewTranslated {
		t.Fatalf("view = %v, want TranslationViewTranslated", view.Peek())
	}
	if !tt.HasText("已翻译的推理正文") {
		t.Fatal("expected translated detail after toggling back")
	}
}
