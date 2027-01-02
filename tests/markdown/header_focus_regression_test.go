package markdown_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdown"
)

func TestMarkdownPausedFindButtonHandsOffFocus(t *testing.T) {
	for _, tc := range []struct {
		name     string
		controls bool
		external bool
	}{
		{name: "with-controls", controls: true},
		{name: "header-only", controls: false},
		{name: "preserves-external-focus", controls: true, external: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var c *ui.Context
			var st markdown.State
			var outside ui.Element
			paused := ui.NewSignal(false)

			h := testkit.New(t, func() {
				c = ui.Current()
				ui.Column().Style(s.Width(480), s.Padding(12), s.Gap(8)).Children(func() {
					markdown.Reader(&st, "# Heading\n\nParagraph text.\n\n```go\nfmt.Println(1)\n```\n", markdown.ReaderOptions{
						Find:     true,
						Controls: tc.controls,
						Paused:   paused.Get,
						Height:   180,
					})
					outside = ui.Button("Outside")
				})
			}, testkit.WithSize(540, 320), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(3)

			if tc.external {
				outside.Focus()
				h.Frame()
				paused.Set(true)
				h.SettleFrames(3)
				if !outside.Focused() {
					t.Fatal("Paused=true stole unrelated external focus")
				}
				return
			}

			h.MustFocus("Find in document")
			if !h.Focused("Find in document") {
				t.Fatal("Find in document button did not focus")
			}

			paused.Set(true)
			h.SettleFrames(3)

			if _, ok := h.AccessByRole(ui.RoleButton, "Find in document"); ok {
				t.Fatal("Find in document button stayed mounted while Paused=true")
			}
			v := st.View()
			if v == nil || !v.Element.Focused() || !c.Root().FocusWithin() {
				t.Fatalf("Paused=true dropped focus when unmounting Find button: viewFocused=%v rootFocusWithin=%v",
					v != nil && v.Element.Focused(), c.Root().FocusWithin())
			}
		})
	}
}

func TestMarkdownWrapButtonIgnoresHeldEnterRepeat(t *testing.T) {
	var st markdown.State
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(480), s.Padding(12)).Children(func() {
			markdown.Reader(&st, "```go\nfmt.Println(\"long code line\")\n```\n", markdown.ReaderOptions{
				Controls: true,
				Height:   160,
			})
		})
	}, testkit.WithSize(540, 260), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(3)

	if st.WrapCode() {
		t.Fatal("expected WrapCode initially false")
	}

	h.MustFocus("Wrap code lines")
	h.KeyPress(0, ui.KeyEnter)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	h.Frame()

	if !st.WrapCode() {
		t.Fatal("held Enter repeat toggled Wrap code lines back to false")
	}

	// Fresh Enter still toggles WrapCode off.
	h.Key(0, ui.KeyEnter)
	h.Frame()
	if st.WrapCode() {
		t.Fatal("fresh Enter did not toggle Wrap code lines back to false")
	}
}

func TestMarkdownFindButtonRemovalHonorsHostBlur(t *testing.T) {
	for _, tc := range []struct {
		name     string
		controls bool
		cause    string
		mode     string
	}{
		{name: "paused-with-controls-direct", controls: true, cause: "paused", mode: "direct-blur"},
		{name: "paused-with-controls-flushed", controls: true, cause: "paused", mode: "flushed-blur"},
		{name: "paused-header-only-flushed", controls: false, cause: "paused", mode: "flushed-blur"},
		{name: "paused-posted-flushed", controls: true, cause: "paused", mode: "posted-flushed-blur"},
		{name: "paused-watch-post-blur", controls: true, cause: "paused", mode: "watch-post-blur"},
		{name: "streaming-with-controls-flushed", controls: true, cause: "streaming", mode: "flushed-blur"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var c *ui.Context
			var st markdown.State
			paused := ui.NewSignal(false)
			streaming := ui.NewSignal(false)

			h := testkit.New(t, func() {
				c = ui.Current()
				if tc.mode == "watch-post-blur" {
					ui.Watch(paused.Get, func(on, _ bool) {
						if on {
							c.Post(c.Blur)
						}
					})
				}
				ui.Column().Style(s.Width(480), s.Padding(12)).Children(func() {
					markdown.Reader(&st, "# Heading\n\nParagraph text.\n", markdown.ReaderOptions{
						Find:      true,
						Controls:  tc.controls,
						Paused:    paused.Get,
						Streaming: streaming.Get,
						Height:    180,
					})
				})
			}, testkit.WithSize(540, 320), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(3)

			h.MustFocus("Find in document")
			if !h.Focused("Find in document") {
				t.Fatal("Find in document button did not focus")
			}

			trigger := func() {
				if tc.cause == "streaming" {
					streaming.Set(true)
				} else {
					paused.Set(true)
				}
			}

			switch tc.mode {
			case "direct-blur":
				trigger()
				c.Blur()
			case "flushed-blur":
				trigger()
				ui.Flush()
				c.Blur()
			case "posted-flushed-blur":
				c.Post(func() {
					trigger()
					ui.Flush()
					c.Blur()
				})
			case "watch-post-blur":
				trigger()
			}
			for range 4 {
				h.Frame()
			}

			if c.Root().FocusWithin() {
				t.Fatalf("%s: Find button unmount overrode host Blur (rootFocusWithin=true)", tc.name)
			}
		})
	}
}
