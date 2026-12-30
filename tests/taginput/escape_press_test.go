package taginput_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/taginput"
)

func TestTagInputEscapePress(t *testing.T) {
	open := ui.NewSignal(true)
	st := taginput.NewState("")
	tags := ui.NewSignalFunc([]string{}, slices.Equal)

	h := testkit.New(t, func() {
		surface.Dialog(open, surface.DialogOptions{
			Title: prop.Str("Form"),
		}, func() {
			ui.Button("Before").AutoFocus()
			taginput.Input(st, tags, taginput.Options{
				Label: prop.Str("Tags"),
				Suggestions: func() []string {
					return []string{"Apple"}
				},
			})
		}, nil, nil)
	}, testkit.WithSize(540, 470), testkit.WithReduceMotion(true))

	h.Key(0, ui.KeyTab)
	h.Type("a")

	h.KeyPress(0, ui.KeyEscape)
	if !open.Peek() {
		t.Fatal("first Escape closed parent dialog")
	}

	h.SettleFrames(32)
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	if !open.Peek() {
		t.Fatal("held Escape repeat closed parent dialog")
	}
	h.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("fresh Escape did not reach dialog")
	}
}

func TestChipEscapePress(t *testing.T) {
	escapes := 0
	tags := ui.NewSignalFunc([]string{"Apple"}, slices.Equal)
	st := taginput.NewState("")
	h := testkit.New(t, func() {
		ui.Column().OnShortcut(0, ui.KeyEscape, func() { escapes++ }).Children(func() {
			taginput.Input(st, tags, taginput.Options{Label: prop.Str("Tags")})
		})
	})
	h.SetLocale("en")
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyLeft)
	if !h.Focused("Remove Apple") {
		t.Fatal("chip not focused")
	}
	h.KeyPress(0, ui.KeyEscape)
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	if !h.Focused("Tags") || escapes != 0 {
		t.Fatal("held Escape should return to the editor only")
	}
	h.Key(0, ui.KeyEscape)
	if escapes != 1 {
		t.Fatal("fresh Escape did not reach host")
	}
}
