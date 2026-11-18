package inlineedit_test

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/inlineedit"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestNativeSelectionAndFloatingEscape(t *testing.T) {
	for _, size := range []struct {
		w, h int
		dark bool
	}{{900, 680, false}, {390, 620, true}} {
		var state inlineedit.State
		const source = "First line.\r\n第二行 👩‍💻 with spaces."
		var requests []inlineedit.Request
		cancels := 0
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(size.dark))
			ui.Column(c).Width(float32(size.w) - 48).Padding(20).Children(func() {
				inlineedit.View(c.Key("doc"), &state, inlineedit.Options{Text: source,
					OnRequest: func(r inlineedit.Request) { requests = append(requests, r) },
					OnCancel:  func(inlineedit.Request) { cancels++ },
					OnAccept:  func(inlineedit.Change) {},
				})
			})
		}, size.w, size.h)
		tt.SetLocale("en")
		if err := tt.Click(source); err != nil {
			t.Fatal(err)
		}
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Key(ui.Ctrl, ui.KeyK)
		tt.Frame()
		tt.Frame()
		if state.Phase() != inlineedit.Prompt {
			t.Fatalf("keyboard selection did not open prompt: phase=%v texts=%v", state.Phase(), tt.Texts())
		}
		r, ok := tt.Find("Rewrite instruction")
		if !ok || r.X < 0 || r.Y < 0 || r.X+r.W > float32(size.w) || r.Y+r.H > float32(size.h) {
			t.Fatalf("floating prompt outside viewport: %v", r)
		}
		if err := tt.Click("Make shorter"); err != nil {
			t.Fatal(err)
		}
		if len(requests) != 1 || requests[0].Text != source || requests[0].Selection.End != utf8.RuneCountInString(source) {
			t.Fatalf("native CRLF/rune mapping lost source: %+v", requests)
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if state.Phase() != inlineedit.Prompt || cancels != 1 {
			t.Fatalf("Escape did not stop to prompt: phase=%v cancels=%d", state.Phase(), cancels)
		}
		if dir := os.Getenv("MILA_EVIDENCE"); dir != "" {
			name := "inline-edit-desktop-light.png"
			if size.dark {
				name = "inline-edit-narrow-dark.png"
			}
			f, err := os.Create(filepath.Join(dir, name))
			if err != nil {
				t.Fatal(err)
			}
			err = png.Encode(f, tt.Image())
			closeErr := f.Close()
			if err != nil {
				t.Fatal(err)
			}
			if closeErr != nil {
				t.Fatal(closeErr)
			}
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if state.Phase() != inlineedit.Idle || cancels != 1 {
			t.Fatal("second Escape did not discard only the current interaction")
		}
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Key(ui.Ctrl, ui.KeyK)
		tt.Frame()
		tt.Frame()
		if state.Phase() != inlineedit.Prompt {
			t.Fatal("closing the prompt did not return keyboard editing to the document")
		}
	}
}

func TestPointerSelectionOpensPromptAndIMEEnterDoesNotSubmit(t *testing.T) {
	var state inlineedit.State
	const text = "Select this sentence to rewrite."
	requests := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(340).Padding(20).Children(func() {
			inlineedit.View(c, &state, inlineedit.Options{Text: text, Embedded: true, OnRequest: func(inlineedit.Request) { requests++ }})
		})
	}, 390, 500)
	tt.SetLocale("en")
	r, ok := tt.Find(text)
	if !ok {
		t.Fatal("missing source")
	}
	tt.Press(r.X+1, r.Y+r.H/2)
	tt.Move(r.X+r.W-1, r.Y+r.H/2)
	tt.Release(r.X+r.W-1, r.Y+r.H/2)
	tt.Frame()
	tt.Frame()
	if state.Phase() != inlineedit.Prompt {
		t.Fatal("pointer selection did not open prompt")
	}
	if err := tt.Click("Rewrite instruction"); err != nil {
		t.Fatal(err)
	}
	tt.Compose("中文", 2)
	tt.Key(0, ui.KeyEnter)
	if requests != 0 {
		t.Fatal("IME composition submitted a rewrite")
	}
	tt.Compose("", 0)
	tt.Type("中文改写要求")
	tt.Key(0, ui.KeyEnter)
	if requests != 1 {
		t.Fatal("committed instruction did not submit")
	}
}

func TestTwoFloatingEditorsKeepSeparateIdentity(t *testing.T) {
	var first, second inlineedit.State
	selectText(t, &first, "First document", 0, 5)
	selectText(t, &second, "Second document", 0, 6)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(400).Gap(200).Children(func() {
			inlineedit.View(c.Key("first"), &first, inlineedit.Options{Text: "First document", Labels: inlineedit.Labels{Instruction: "First instruction"}})
			inlineedit.View(c.Key("second"), &second, inlineedit.Options{Text: "Second document", Labels: inlineedit.Labels{Instruction: "Second instruction"}})
		})
	}, 600, 800)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTextField, "First instruction"); !ok {
		t.Fatal("first floating editor lost its input")
	}
	if _, ok := tt.AccessByRole(ui.RoleTextField, "Second instruction"); !ok {
		t.Fatal("second floating editor reused the first overlay's identity")
	}
}

func TestEmbeddedKeyboardStopsAndRestoresFocus(t *testing.T) {
	var state inlineedit.State
	const source = "Rewrite this sentence."
	selectText(t, &state, source, 0, len(source))
	var request, canceled inlineedit.Request
	tt := ui.NewTester(func(c *ui.Context) {
		inlineedit.View(c, &state, inlineedit.Options{
			Text: source, Embedded: true, ReduceMotion: true,
			OnRequest: func(r inlineedit.Request) { request = r },
			OnCancel:  func(r inlineedit.Request) { canceled = r },
		})
	}, 450, 500)
	tt.SetLocale("en")
	tt.Key(0, ui.KeyEnter)
	if state.Phase() != inlineedit.Generating || request.ID == 0 {
		t.Fatal("Enter did not start from the instruction")
	}
	tt.Key(0, ui.KeyEscape)
	if state.Phase() != inlineedit.Prompt || canceled != request {
		t.Fatalf("Escape did not stop the current request: phase=%v, canceled=%+v", state.Phase(), canceled)
	}
	tt.Type(" again")
	if state.Instruction != "Rewrite clearly again" {
		t.Fatalf("typing did not return to the instruction: %q", state.Instruction)
	}
	tt.Key(0, ui.KeyEnter)
	if err := state.Resolve(request, comparison(t, source, "A rewritten sentence.")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if state.Phase() != inlineedit.Idle || state.Instruction != "" {
		t.Fatal("Escape did not dismiss review when host acceptance was disabled")
	}
}

func TestFloatingOutsideDismissKeepsHostInputFocus(t *testing.T) {
	var state inlineedit.State
	const source = "Rewrite this sentence."
	selectText(t, &state, source, 0, len(source))
	var hostText string
	request := begin(t, &state)
	var cancellations []inlineedit.Request
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().Gap(240).Children(func() {
			inlineedit.View(c.Key("edit"), &state, inlineedit.Options{Text: source, ReduceMotion: true, OnCancel: func(r inlineedit.Request) {
				cancellations = append(cancellations, r)
			}})
			ui.TextInput(c.Key("host"), &hostText).Label("Host input")
		})
	}, 450, 560)
	tt.SetLocale("en")
	if err := tt.Click("Host input"); err != nil {
		t.Fatal(err)
	}
	if state.Phase() != inlineedit.Idle || len(cancellations) != 1 || cancellations[0] != request {
		t.Fatalf("outside press did not discard the generating attempt: phase=%v, cancellations=%+v", state.Phase(), cancellations)
	}
	tt.Type("host draft")
	if hostText != "host draft" {
		t.Fatalf("dismissal took focus from the clicked input: %q", hostText)
	}
}

func TestReadOnlySelectionLeavesRewriteShortcutToHost(t *testing.T) {
	var state inlineedit.State
	const source = "Select and copy this sentence."
	hostShortcuts := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.OnWindowShortcut(ui.Ctrl, ui.KeyK, func() { hostShortcuts++ })
		inlineedit.View(c, &state, inlineedit.Options{Text: source, ReadOnly: true})
	}, 450, 500)
	if err := tt.Click(source); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(ui.Ctrl, ui.KeyK)
	if hostShortcuts != 1 || state.Phase() != inlineedit.Idle {
		t.Fatalf("read-only text intercepted the host's shortcut: shortcuts=%d, phase=%v", hostShortcuts, state.Phase())
	}
}

func TestEmbeddedProviderReplyKeepsHostInputFocus(t *testing.T) {
	for _, success := range []bool{true, false} {
		var state inlineedit.State
		const source = "Rewrite this sentence."
		selectText(t, &state, source, 0, len(source))
		request := begin(t, &state)
		var draft string
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).FillWidth().Gap(12).Children(func() {
				inlineedit.View(c.Key("edit"), &state, inlineedit.Options{
					Text: source, Embedded: true, ReduceMotion: true, OnAccept: func(inlineedit.Change) {},
				})
				ui.TextInput(c.Key("host"), &draft).Label("Host input")
			})
		}, 450, 560)
		if err := tt.Click("Host input"); err != nil {
			t.Fatal(err)
		}
		tt.Type("before")
		if draft != "before" {
			t.Fatalf("could not focus the host input: %q", draft)
		}
		if success {
			if err := state.Resolve(request, comparison(t, source, "New sentence.")); err != nil {
				t.Fatal(err)
			}
		} else if !state.Fail(request, "Provider error") {
			t.Fatal("could not publish failure to the current attempt")
		}
		tt.Frame()
		tt.Type(" after")
		if draft != "before after" {
			t.Errorf("provider update (success=%t) took focus from the host input: %q", success, draft)
		}
	}
}
