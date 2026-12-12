package markdown_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdown"
)

func TestMarkdownCopyActionOwnership(t *testing.T) {
	const src = "Intro\n\n```go\nrun()\n```\n"
	var st markdown.State
	h := testkit.New(t, func() {
		ui.Button("Keep focus")
		markdown.MarkdownReader(&st, src, markdown.MarkdownReaderOptions{CopySource: true, CopyCode: true})
	}, testkit.WithSize(540, 320), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	source := h.MustAccessByRole(ui.RoleButton, "Copy original Markdown").Bounds
	fence := h.MustAccessByRole(ui.RoleButton, "Copy code").Bounds
	h.SetClipboard("untouched")
	for _, button := range []int{1, 2} {
		for _, pair := range [][2]ui.Rect{{source, fence}, {fence, source}} {
			a, b := pair[0].Center(), pair[1].Center()
			h.PressButton(a, 0, 1)
			h.PressButton(b, button, 1)
			h.ReleaseButton(b, 0)
			h.ReleaseButton(b, button)
			h.Frame()
			if got := h.Clipboard(); got != "untouched" {
				t.Fatalf("button %d redirected a copy from %v to %v: %q", button, a, b, got)
			}
		}
	}
	h.MustClick("Keep focus")
	h.MustClick("Copy original Markdown")
	if h.Clipboard() != src || !h.Focused("Keep focus") {
		t.Fatalf("source copy: %q, focus %v, controls %v", h.Clipboard(), h.Focused("Keep focus"), h.Texts())
	}
	if got := h.MustAccessByRole(ui.RoleButton, "Original Markdown copied").Bounds; got != source {
		t.Fatalf("source feedback moved from %v to %v", source, got)
	}
	h.MustClick("Copy code")
	if h.Clipboard() != "run()\n" || !h.Focused("Keep focus") || !h.HasText("Copied") {
		t.Fatalf("fence copy lost text, feedback or focus: %q %v", h.Clipboard(), h.Texts())
	}
}
