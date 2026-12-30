package button_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
)

func TestCopyAfterSourceRoundTrip(t *testing.T) {
	s := ui.NewSignal("A")
	n := 0

	h := testkit.New(t, func() {
		button.CopyButton("Copy", s, button.CopyButtonOptions{
			OnCopied: func(string) { n++ },
		})
	})

	h.SetClipboard("before")
	h.MustFocus("Copy")

	h.KeyPress(0, ui.KeySpace)
	s.Set("B")
	h.Frame()
	s.Set("A")
	h.Frame()
	h.KeyRelease(0, ui.KeySpace)

	if n != 0 || h.Clipboard() != "before" {
		t.Fatalf("clipboard=%q calls=%d", h.Clipboard(), n)
	}
	h.Key(0, ui.KeySpace)
	if n != 1 || h.Clipboard() != "A" {
		t.Fatalf("fresh copy: clipboard=%q calls=%d", h.Clipboard(), n)
	}
}
