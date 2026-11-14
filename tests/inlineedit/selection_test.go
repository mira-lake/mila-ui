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
