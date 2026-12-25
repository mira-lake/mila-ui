package threadpanel_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestTranslationToggleAndSessionReplySwitching(t *testing.T) {
	sessionView := ui.NewSignal(threadpanel.TranslationViewTranslated)
	streaming := ui.NewSignal(true)
	ready := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12), style.Padding(12)).Children(func() {
			threadpanel.TranslationToggle(threadpanel.TranslationToggleOptions{
				View:     sessionView.Get,
				OnChange: sessionView.Set,
			}).Key("session-translation-toggle")

			threadpanel.SessionReply(nil, "Original English reply body", threadpanel.SessionReplyOptions{
				Streaming:               streaming.Get,
				TranslatedSource:        prop.Str("译文中文回复正文"),
				TranslationReady:        ready.Get,
				TranslationView:         sessionView.Get,
				OnTranslationViewChange: sessionView.Set,
			}).Key("translated-session-reply")
		})
	}, testkit.WithSize(720, 480))
	tt := h.Tester
	tt.SetLocale("zh-Hans")
	frames := func() { tt.Frame(); tt.Frame(); tt.Frame() }
	frames()

	// While streaming, stay on original text and do not expose premature toggle.
	if !tt.HasText("Original English reply body") {
		t.Fatalf("expected original reply text while streaming; texts=%q", tt.Texts())
	}
	if tt.HasText("译文中文回复正文") {
		t.Fatal("should not render translated reply while streaming")
	}

	// Finish streaming and mark translation ready.
	streaming.Set(false)
	ready.Set(true)
	frames()

	if !tt.HasText("译文中文回复正文") {
		t.Fatalf("expected translated reply once ready; texts=%q", tt.Texts())
	}

	// Toggle via reply footer button.
	if err := tt.Click("查看原文"); err != nil {
		t.Fatalf("click reply show original: %v", err)
	}
	frames()
	if sessionView.Peek() != threadpanel.TranslationViewOriginal {
		t.Fatalf("sessionView = %v, want TranslationViewOriginal", sessionView.Peek())
	}
	if !tt.HasText("Original English reply body") {
		t.Fatalf("expected original reply after toggling; texts=%q", tt.Texts())
	}

	// Toggle back via session-level TranslationToggle button.
	if err := tt.Click("译文切换: 原文"); err != nil {
		t.Fatalf("click session translation toggle: %v", err)
	}
	frames()
	if sessionView.Peek() != threadpanel.TranslationViewTranslated {
		t.Fatalf("sessionView = %v, want TranslationViewTranslated", sessionView.Peek())
	}
	if !tt.HasText("译文中文回复正文") {
		t.Fatalf("expected translated reply after toggling session control back; texts=%q", tt.Texts())
	}
}
