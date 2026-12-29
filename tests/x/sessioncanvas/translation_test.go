package sessioncanvas_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/markdown"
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

func TestReplyTranslationReadiness(t *testing.T) {
	ready := ui.NewSignal(false)
	streaming := ui.NewSignal(false)
	text := ui.NewSignal("Translated")
	var plain, reply ui.Element
	var reads int
	tt := testkit.New(t, func() {
		ui.Column().Style(style.Width(style.Fill)).Children(func() {
			plain = sessioncanvas.Reply(nil, "Source", sessioncanvas.ReplyOptions{})
			reply = sessioncanvas.Reply(nil, "Source", sessioncanvas.ReplyOptions{
				Streaming:        streaming.Get,
				TranslationReady: ready.Get,
				TranslatedSource: func() string { reads++; return text.Get() },
			})
		})
	}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	check := func(visible bool, wantReads int) {
		t.Helper()
		tt.Frame()
		tt.Frame()
		if got, want := reply.Bounds().H, plain.Bounds().H; (!visible && got != want) || (visible && got <= want) {
			t.Errorf("toggle visible=%t, reply height %v, plain height %v", visible, got, want)
		}
		if _, ok := tt.AccessByRole(ui.RoleToggleButton, "Show original"); ok != visible {
			t.Errorf("toggle visible=%t, want %t", ok, visible)
		}
		if reads != wantReads {
			t.Errorf("translated source read %d times, want %d", reads, wantReads)
		}
		reads = 0
	}
	check(false, 0)
	ready.Set(true)
	check(true, 1)
	text.Set("Updated")
	check(true, 1)
	if !tt.HasText("Updated") {
		t.Error("translated text did not refresh")
	}
	streaming.Set(true)
	check(false, 0)
	text.Set("")
	streaming.Set(false)
	check(false, 1)
}

func TestTranslationToggleActiveLabels(t *testing.T) {
	view := ui.NewSignal(sessioncanvas.TranslationViewTranslated)
	var sourceLabels, translationLabels int
	tt := testkit.New(t, func() {
		sessioncanvas.TranslationToggle(sessioncanvas.TranslationToggleOptions{
			View: view.Get,
			Labels: sessioncanvas.TranslationToggleLabels{
				Control:        prop.Str("View"),
				Translated:     func() string { translationLabels++; return "Translated" },
				Original:       func() string { sourceLabels++; return "Original" },
				ShowOriginal:   func() string { translationLabels++; return "Read source" },
				ShowTranslated: func() string { sourceLabels++; return "Read translation" },
			},
		})
	}, testkit.WithReduceMotion(true))
	check := func(name, tooltip string, unused *int) {
		t.Helper()
		tt.Frame()
		tt.Frame()
		b, ok := tt.AccessByRole(ui.RoleToggleButton, name)
		if !ok || b.Description != tooltip {
			t.Errorf("toggle %q found=%t, description %q, want %q", name, ok, b.Description, tooltip)
		}
		if b.Bounds.W != button.Compact.Height() || b.Bounds.H != button.Compact.Height() {
			t.Errorf("toggle bounds %+v, want compact icon", b.Bounds)
		}
		if *unused != 0 {
			t.Errorf("inactive label read %d times", *unused)
		}
	}
	check("View: Translated", "Translated · Read source", &sourceLabels)
	translationLabels = 0
	view.Set(sessioncanvas.TranslationViewOriginal)
	check("View: Original", "Original · Read translation", &translationLabels)
}

func TestReplyTranslationFooterTracksMetadataAndReadiness(t *testing.T) {
	caption := ui.NewSignal("")
	ready := ui.NewSignal(false)
	var state markdown.State
	defer state.Reset()
	var plain, reply ui.Element
	tt := testkit.New(t, func() {
		ui.Column().Style(style.Width(style.Fill)).Children(func() {
			plain = sessioncanvas.Reply(nil, "Source", sessioncanvas.ReplyOptions{})
			reply = sessioncanvas.Reply(&state, "Source", sessioncanvas.ReplyOptions{
				Metadata:         caption.Get,
				TranslatedSource: prop.Str("Translated"),
				TranslationReady: ready.Get,
			})
		})
	}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	reader := state.View()
	if reader == nil {
		t.Fatal("expected a mounted Markdown reader")
	}
	check := func(metadata string, available bool) {
		t.Helper()
		caption.Set(metadata)
		ready.Set(available)
		tt.Frame()
		tt.Frame()
		if state.View() != reader {
			t.Error("footer change remounted the reader")
		}
		if tt.HasText("Caption") != (metadata != "") {
			t.Errorf("expected caption %q", metadata)
		}
		if got, want := reply.Bounds().H, plain.Bounds().H; metadata == "" && !available && got != want {
			t.Errorf("empty footer changed reply height from %v to %v", want, got)
		}
		toggle, ok := tt.AccessByRole(ui.RoleToggleButton, "Show original")
		if ok != available || tt.HasText("Translated") != available {
			t.Errorf("toggle and translated content should follow readiness %t", available)
		}
		if metadata != "" && available {
			bounds, found := tt.Find(metadata)
			if !found || bounds.Y >= toggle.Bounds.Y+toggle.Bounds.H || bounds.Y+bounds.H <= toggle.Bounds.Y {
				t.Errorf("caption %+v and toggle %+v should share the footer row", bounds, toggle.Bounds)
			}
		}
	}
	check("", false)
	check("Caption", false)
	check("", false)
	check("", true)
	check("Caption", true)
	check("Caption", false)
	check("", false)
}

func BenchmarkReplyTranslationReadiness(b *testing.B) {
	ready := ui.NewSignal(false)
	reads := 0
	tt := testkit.New(b, func() {
		sessioncanvas.Reply(nil, "Source", sessioncanvas.ReplyOptions{
			TranslationReady: ready.Get,
			TranslatedSource: func() string {
				reads++
				return "Translated"
			},
		})
	}, testkit.WithReduceMotion(true))
	tt.Frame()
	tt.Frame()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ready.Set(true)
		tt.Frame()
		tt.Frame()
		ready.Set(false)
		tt.Frame()
		tt.Frame()
	}
	b.ReportMetric(float64(reads)/float64(b.N), "reads/op")
}

func TestTranslationToggleCancelsStalePress(t *testing.T) {
	for _, mode := range []string{"space", "pointer", "blur"} {
		t.Run(mode, func(t *testing.T) {
			view := ui.NewSignal(sessioncanvas.TranslationViewTranslated)
			changes := 0
			tt := testkit.New(t, func() {
				ui.Column().Children(func() {
					sessioncanvas.TranslationToggle(sessioncanvas.TranslationToggleOptions{
						View: view.Get, OnChange: func(sessioncanvas.TranslationView) { changes++ },
					}).Label("translate")
					ui.Button("Next")
				})
			}).Tester
			tt.Frame()
			p, ok := tt.Find("translate")
			if !ok {
				t.Fatal("missing toggle")
			}
			if mode == "space" {
				if err := tt.Focus("translate"); err != nil {
					t.Fatal(err)
				}
				tt.KeyPress(0, ui.KeySpace)
			} else {
				tt.Press(p.Center(), 0)
			}
			if mode == "blur" {
				tt.Key(0, ui.KeyTab)
			} else {
				view.Set(sessioncanvas.TranslationViewOriginal)
			}
			tt.Frame()
			if mode == "space" {
				tt.KeyRelease(0, ui.KeySpace)
			} else {
				tt.Release(p.Center())
			}
			if changes != 0 {
				t.Fatal("stale translation request")
			}
		})
	}
}
