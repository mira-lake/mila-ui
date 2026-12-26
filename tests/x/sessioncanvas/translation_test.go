package sessioncanvas_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/sessioncanvas"
)

func TestTranslationToggleAndReplySwitching(t *testing.T) {
	sessionView := ui.NewSignal(sessioncanvas.TranslationViewTranslated)
	replyView := ui.NewSignal(sessioncanvas.TranslationViewTranslated)
	streaming := ui.NewSignal(true)
	ready := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12), style.Padding(12)).Children(func() {
			sessioncanvas.TranslationToggle(sessioncanvas.TranslationToggleOptions{
				View:     sessionView.Get,
				OnChange: func(v sessioncanvas.TranslationView) { sessionView.Set(v); replyView.Set(v) },
			}).Key("session-translation-toggle")

			sessioncanvas.Reply(nil, "Original English reply body", sessioncanvas.ReplyOptions{
				Streaming:               streaming.Get,
				TranslatedSource:        prop.Str("译文中文回复正文"),
				TranslationReady:        ready.Get,
				TranslationView:         replyView.Get,
				OnTranslationViewChange: replyView.Set,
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

	checkToggle := func(name string, translated bool) {
		t.Helper()
		if b, ok := tt.AccessByRole(ui.RoleToggleButton, name); !ok || b.Checked != translated {
			t.Errorf("%q toggle found=%v checked=%v, want checked=%v", name, ok, b.Checked, translated)
		}
	}
	checkToggle("译文切换: 译文", true)
	checkToggle("查看原文", true)

	// Toggle via reply footer button.
	if err := tt.Click("查看原文"); err != nil {
		t.Fatalf("click reply show original: %v", err)
	}
	frames()
	checkToggle("译文切换: 译文", true)
	checkToggle("查看译文", false)
	if !tt.HasText("Original English reply body") {
		t.Fatalf("expected original reply after toggling; texts=%q", tt.Texts())
	}

	// The session toggle sets the default for the reply again.
	if err := tt.Click("译文切换: 译文"); err != nil {
		t.Fatal(err)
	}
	frames()
	checkToggle("译文切换: 原文", false)
	checkToggle("查看译文", false)
	if err := tt.Click("译文切换: 原文"); err != nil {
		t.Fatalf("click session translation toggle: %v", err)
	}
	frames()
	checkToggle("查看原文", true)
	if sessionView.Peek() != sessioncanvas.TranslationViewTranslated {
		t.Fatalf("sessionView = %v, want TranslationViewTranslated", sessionView.Peek())
	}
	if !tt.HasText("译文中文回复正文") {
		t.Fatalf("expected translated reply after toggling session control back; texts=%q", tt.Texts())
	}
}
