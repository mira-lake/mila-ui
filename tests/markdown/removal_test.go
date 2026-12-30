package markdown_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestStreamingFindReturnsToReader(t *testing.T) {
	var st markdown.State
	stream := ui.NewSignal(false)
	h := testkit.New(t, func() {
		markdown.Reader(&st, "second", markdown.ReaderOptions{
			Title:     prop.Str("test"),
			Find:      true,
			Streaming: stream.Get,
			Controls:  true,
		})
	}, testkit.WithSize(640, 640), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(4)

	h.MustFocus("Find in document")
	stream.Set(true)
	h.SettleFrames(4)
	if st.View() == nil || !ui.Untrack(st.View().Element.Focused) {
		t.Fatal("expected focus on reader")
	}
}

func TestStreamingTabContinuesFromReader(t *testing.T) {
	for _, mode := range []string{"forward", "backward", "held space"} {
		t.Run(mode, func(t *testing.T) {
			var st markdown.State
			stream := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					ui.Button("Before")
					markdown.Reader(&st, strings.Repeat("Paragraph.\n\n", 100), markdown.ReaderOptions{
						Height: 260, Find: true, Controls: true, Streaming: stream.Get,
					})
					ui.Button("After")
				})
			}, testkit.WithSize(640, 640), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(4)
			h.MustFocus("Wrap code lines")
			h.Key(0, ui.KeyTab)
			if !h.Focused("After") {
				t.Fatal("unexpected tab stop in reader")
			}
			h.MustFocus("Find in document")
			st.Scroll().ScrollTo(0, 40)
			h.SettleFrames(3)
			before := ui.Untrack(st.Scroll().Y)
			if before <= 0 {
				t.Fatal("reader did not scroll")
			}
			if mode == "held space" {
				h.KeyPress(0, ui.KeySpace)
			}
			stream.Set(true)
			h.SettleFrames(4)
			if !ui.Untrack(st.View().Element.Focused) {
				t.Fatal("reader did not receive focus")
			}
			if got := ui.Untrack(st.Scroll().Y); got != before {
				t.Errorf("focus moved scroll from %g to %g", before, got)
			}
			switch mode {
			case "forward":
				h.Key(0, ui.KeyTab)
				if !h.Focused("After") {
					t.Fatal("Tab did not continue past reader")
				}
			case "backward":
				h.Key(ui.Shift, ui.KeyTab)
				if !h.Focused("Wrap code lines") {
					t.Fatal("Shift+Tab did not reach header")
				}
			case "held space":
				st.Scroll().ScrollTo(0, 40)
				h.SettleFrames(2)
				h.KeyRepeat(0, ui.KeySpace)
				h.KeyRelease(0, ui.KeySpace)
				h.SettleFrames(3)
				if got := ui.Untrack(st.Scroll().Y); got != before {
					t.Fatalf("held Space scrolled from %g to %g", before, got)
				}
			}
		})
	}
}

func TestFindTabContinuesFromReader(t *testing.T) {
	var st markdown.State
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			ui.Button("Before").AutoFocus()
			markdown.Reader(&st, strings.Repeat("hit\n\n", 50), markdown.ReaderOptions{Find: true, Height: 120})
			ui.Button("After")
		})
	})
	h.SetLocale("en")
	h.SettleFrames(4)
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyTab)
	if !h.Focused("After") {
		t.Fatal("unexpected tab stop in reader")
	}
	for _, mods := range []ui.Modifiers{0, ui.Shift} {
		h.MustFocus("Find in document")
		h.Key(0, ui.KeyEnter)
		h.Key(0, ui.KeyEscape)
		if !st.View().Focused() {
			t.Fatal("reader lost focus")
		}
		h.KeyPress(0, ui.KeyDown)
		first := ui.Untrack(st.Scroll().Y)
		h.KeyRepeat(0, ui.KeyDown)
		h.KeyRelease(0, ui.KeyDown)
		if first <= 0 || ui.Untrack(st.Scroll().Y) <= first {
			t.Fatal("held arrow did not continue scrolling")
		}
		h.Key(mods, ui.KeyTab)
		if mods == 0 && !h.Focused("After") || mods == ui.Shift && !h.Focused("Find in document") {
			t.Errorf("Tab with modifiers %v lost its position", mods)
		}
	}
}
