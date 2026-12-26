package toolcall_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

func TestThinkingLifecycleAndToggle(t *testing.T) {
	expanded := ui.NewSignal(true)
	busy := ui.NewSignal(true)
	ready := ui.NewSignal(false)
	view := ui.NewSignal(toolcall.TranslationViewTranslated)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8)).Children(func() {
			toolcall.Thinking(expanded, toolcall.ThinkingOptions{
				OriginalSummary:   prop.Str("Checking schema constraints"),
				TranslatedSummary: prop.Str("核对数据结构约束"),
				Elapsed:           prop.Str("18.0s"),
				Busy:              busy.Get,
				Succeeded:         func() bool { return !busy.Get() },
				TranslationReady:  ready.Get,
				HideStatusText:    prop.True,
				NameWidth:         76,
				View:              view.Get,
				OnViewChange:      view.Set,
				Detail: func(v toolcall.TranslationView) {
					if v == toolcall.TranslationViewTranslated {
						ui.Text("已翻译的推理正文")
						return
					}
					ui.Text("Original reasoning trace")
				},
			}).Key("thinking-card-test")

			toolcall.ToolCall(nil, toolcall.Options{
				Name:      prop.Str("读取"),
				NameWidth: 76,
				Icon:      icons.FileText(),
				Summary:   prop.Str("x/toolcall/thinking.go"),
				Status:    prop.Str("已完成"),
				Elapsed:   prop.Str("0.4s"),
				Succeeded: prop.True,
			}).Key("sibling-tool-test")
		})
	}, testkit.WithSize(720, 480), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// While busy and translation is not ready, show original summary and hide translated footer/toggle.
	if !tt.HasText("Checking schema constraints") {
		t.Fatal("expected original summary while thinking is busy")
	}
	if tt.HasText("已翻译") {
		t.Fatal("translated footer status should not appear before translation completes")
	}
	thinkElapsedBusy, ok := tt.Find("18.0s")
	if !ok {
		t.Fatal("missing thinking elapsed while busy")
	}
	siblingElapsed, ok := tt.Find("0.4s")
	if !ok {
		t.Fatal("missing sibling tool elapsed")
	}
	if diff := math.Abs(float64((thinkElapsedBusy.X + thinkElapsedBusy.W) - (siblingElapsed.X + siblingElapsed.W))); diff > 1.5 {
		t.Fatalf("busy thinking elapsed trailing edge misaligned with sibling tool: think=%+v sibling=%+v", thinkElapsedBusy, siblingElapsed)
	}

	// Complete reasoning and mark translation ready.
	busy.Set(false)
	ready.Set(true)
	tt.Frame()
	tt.Frame()

	if !tt.HasText("核对数据结构约束") {
		t.Fatal("expected translated summary once translation is ready")
	}
	if !tt.HasText("已翻译的推理正文") {
		t.Fatal("expected translated detail body once translation is ready")
	}
	if !tt.HasText("已翻译") {
		t.Fatal("expected expanded detail footer status once translation is ready")
	}
	thinkElapsedReady, ok := tt.Find("18.0s")
	if !ok {
		t.Fatal("missing thinking elapsed after translation completes")
	}
	if diff := math.Abs(float64((thinkElapsedReady.X + thinkElapsedReady.W) - (siblingElapsed.X + siblingElapsed.W))); diff > 1.5 {
		t.Fatalf("translated thinking elapsed trailing edge shifted relative to sibling tool: think=%+v sibling=%+v", thinkElapsedReady, siblingElapsed)
	}

	if _, ok := tt.AccessByRole(ui.RoleButton, "查看原文"); ok {
		t.Error("header should not offer a second translation action")
	}
	if b, ok := tt.AccessByRole(ui.RoleToggleButton, "查看原文"); !ok || !b.Checked {
		t.Error("translated detail should have a checked toggle")
	}
	// Toggle in place from translated to original via expanded detail footer button.
	if err := tt.Click("查看原文"); err != nil {
		t.Fatalf("click show original: %v", err)
	}
	if view.Peek() != toolcall.TranslationViewOriginal {
		t.Fatalf("view = %v, want TranslationViewOriginal", view.Peek())
	}
	if !tt.HasText("Original reasoning trace") {
		t.Fatal("expected original detail after toggling to original")
	}

	if b, ok := tt.AccessByRole(ui.RoleToggleButton, "查看译文"); !ok || b.Checked {
		t.Error("original detail should have an unchecked toggle")
	}
	// Toggle back to translated.
	if err := tt.Click("查看译文"); err != nil {
		t.Fatalf("click show translation: %v", err)
	}
	if view.Peek() != toolcall.TranslationViewTranslated {
		t.Fatalf("view = %v, want TranslationViewTranslated", view.Peek())
	}
	if !tt.HasText("已翻译的推理正文") {
		t.Fatal("expected translated detail after toggling back")
	}
}

func TestThinkingInvocationFailureKeepsTranslation(t *testing.T) {
	tt := testkit.New(t, func() {
		toolcall.Thinking(ui.NewSignal(true), toolcall.ThinkingOptions{
			OriginalSummary:   prop.Str("Source"),
			TranslatedSummary: prop.Str("Translation"),
			Failed:            prop.True,
			TranslationReady:  prop.True,
			Detail:            thinkingTranslationDetail,
		})
	}, testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, "Thinking Translation Translated"); !ok || !tt.HasText("Translated detail") {
		t.Error("invocation failure should preserve the translated summary, status and detail")
	}
	if b, ok := tt.AccessByRole(ui.RoleToggleButton, "Show original"); !ok || !b.Checked {
		t.Fatal("expected a checked translation toggle after invocation failure")
	}
	if err := tt.Click("Show original"); err != nil {
		t.Fatal(err)
	}
	if b, ok := tt.AccessByRole(ui.RoleToggleButton, "Show translation"); !ok || b.Checked || !tt.HasText("Source detail") {
		t.Error("expected source detail and an unchecked toggle after switching")
	}
}

func thinkingTranslationDetail(v toolcall.TranslationView) {
	if v == toolcall.TranslationViewOriginal {
		ui.Text("Source detail")
	} else {
		ui.Text("Translated detail")
	}
}

func TestThinkingTranslationFailure(t *testing.T) {
	failed := ui.NewSignal(false)
	ready := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		toolcall.Thinking(ui.NewSignal(true), toolcall.ThinkingOptions{
			OriginalSummary:   prop.Str("Source"),
			TranslatedSummary: prop.Str("Translation"),
			Succeeded:         prop.True,
			TranslationReady:  ready.Get,
			TranslationFailed: failed.Get,
			Detail:            thinkingTranslationDetail,
		})
	}, testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()
	checkOriginal := func(name string) {
		t.Helper()
		if _, ok := tt.AccessByRole(ui.RoleDisclosure, name); !ok || !tt.HasText("Source detail") {
			t.Errorf("expected %q with original detail", name)
		}
		if _, ok := tt.AccessNamed("Show original"); ok {
			t.Error("premature translation toggle")
		}
		if _, ok := tt.AccessNamed("Show translation"); ok {
			t.Error("unexpected toggle for an unavailable translation")
		}
	}
	checkOriginal("Thinking Source Translating")
	failed.Set(true)
	tt.Frame()
	checkOriginal("Thinking Source Translation failed")
	ready.Set(true)
	tt.Frame()
	checkOriginal("Thinking Source Translation failed")
	failed.Set(false)
	tt.Frame()
	if !tt.HasText("Translated detail") {
		t.Error("translation missing after retry")
	}
}
