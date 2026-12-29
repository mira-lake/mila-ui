package codeblock_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestCodeBlockStaticNilStatePersistsUntilUnmount(t *testing.T) {
	shown := ui.NewSignal(true)
	source := ui.NewSignal("first\n")
	h := testkit.New(t, func() {
		ui.Button("Keep focus")
		ui.Show(shown, func() {
			codeblock.CodeBlock(nil, source, codeblock.Options{
				Title: prop.Str("Reader"), Copy: true, Collapsible: true, Height: 100,
			})
		})
	}, testkit.WithSize(480, 320))
	h.SetLocale("en")
	h.Frame()
	h.MustClick("Keep focus")
	collapse := h.MustAccessByRole(ui.RoleButton, "Collapse code").Bounds
	h.MustClick("Collapse code")
	source.Set("second\r\n")
	h.SettleFrames(3)
	if got := h.MustAccessByRole(ui.RoleButton, "Expand code").Bounds; got != collapse {
		t.Fatalf("disclosure moved from %v to %v", collapse, got)
	}
	h.MustClick("Copy original source")
	if h.Clipboard() != source.Peek() || !h.Focused("Keep focus") || !h.HasText("Original source copied") {
		t.Fatalf("collapsed copy lost source, feedback or focus: %q %v", h.Clipboard(), h.Texts())
	}
	h.MustAccessByRole(ui.RoleButton, "Expand code")
	shown.Set(false)
	h.Frame()
	shown.Set(true)
	h.Frame()
	h.MustAccessByRole(ui.RoleButton, "Collapse code")
	h.MustAccessByRole(ui.RoleButton, "Copy original source")
}

func TestCodeBlockCopyReceiptRespectsNewFocus(t *testing.T) {
	var st codeblock.State
	h := testkit.New(t, func() {
		c := ui.Current()
		next := ui.Button("Next")
		codeblock.CodeBlock(&st, "content", codeblock.Options{Copy: true}).
			ObserveInput(func(ev ui.InputEvent) {
				if ev.Kind == ui.InputPointerUp && ev.Button == 0 {
					// Move focus after activation but before the clipboard reply.
					c.Post(func() { next.Focus() })
				}
			})
	})
	h.SetLocale("en")
	h.Frame()
	h.MustFocus("Copy original source")
	h.MustClick("Copy original source")
	h.Frame()
	if !h.HasText("Original source copied") || !h.Focused("Next") {
		t.Fatalf("copy receipt lost feedback or reclaimed focus: %v", h.Texts())
	}
}

func TestCodeBlockCopyHeldAcrossReplacement(t *testing.T) {
	for _, input := range []string{"pointer", "space"} {
		t.Run(input, func(t *testing.T) {
			source := ui.NewSignal("first")
			h := testkit.New(t, func() {
				codeblock.CodeBlock(nil, source, codeblock.Options{Copy: true})
			})
			h.SetLocale("en")
			h.Frame()
			h.SetClipboard("previous")
			const label = "Copy original source"
			p := h.MustAccessByRole(ui.RoleButton, label).Bounds.Center()
			if input == "space" {
				h.MustFocus(label)
				h.KeyPress(0, ui.KeySpace)
			} else {
				h.Press(p, 0)
			}
			source.Set("second")
			h.Frame()
			if input == "space" {
				h.KeyRelease(0, ui.KeySpace)
			} else {
				h.Release(p)
			}
			h.Frame()
			if got := h.Clipboard(); got != "previous" {
				t.Fatalf("copied replacement %q", got)
			}
			h.MustClick(label)
			if got := h.Clipboard(); got != "second" {
				t.Fatalf("fresh copy got %q", got)
			}
		})
	}
}
