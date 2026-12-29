package markdown_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdown"
)

func TestReaderTableFitWaitsForInteraction(t *testing.T) {
	first := strings.Repeat("line\n", 31) + "value_32"
	code := first + "\nvalue_33\n"
	source := "```\n" + code + "```\n\n| Name | Value |\n| --- | --- |\n| First | Last |\n"
	for _, mode := range []string{"drag", "copy", "focus"} {
		t.Run(mode, func(t *testing.T) {
			var st markdown.State
			stream := ui.NewSignal(true)
			h := testkit.New(t, func() {
				markdown.Reader(&st, source, markdown.ReaderOptions{HideHeader: true, CopyCode: true, Streaming: stream.Get})
			}, testkit.WithSize(680, 1200))
			h.SetLocale("en")
			h.SetReduceMotion(true)
			h.SettleFrames(4)
			v := ui.Untrack(st.View)
			finish := func() { stream.Set(false); h.SettleFrames(4) }
			if mode == "focus" {
				for range 6 {
					if h.Focused("Copy code") {
						break
					}
					h.Key(0, ui.KeyTab)
				}
				if !h.Focused("Copy code") {
					t.Fatal("failed to focus copy")
				}
				finish()
				h.Key(0, ui.KeyEnter)
				if !h.Focused("Copy code") || h.Clipboard() != code {
					t.Fatal("stream end lost keyboard copy")
				}
				return
			}
			a, b := h.MustFind(first), h.MustFind("value_33")
			start := ui.Point{X: a.X + 1, Y: a.Y + a.H - a.H/64}
			end := ui.Point{X: b.X + 100, Y: b.Center().Y}
			h.Press(start, 0)
			h.MoveTo(ui.Point{X: start.X + 30, Y: start.Y})
			if !v.Element.Selecting() {
				t.Fatal("selection did not start")
			}
			if mode == "drag" {
				finish()
				if !v.Element.Selecting() {
					t.Fatal("stream end interrupted drag")
				}
			}
			h.MoveTo(end)
			h.Release(end)
			check := func() {
				t.Helper()
				h.SetClipboard("")
				h.Key(ui.Cmd, ui.KeyC)
				if got := h.Clipboard(); got != "value_32\nvalue_33" {
					t.Fatalf("copied %q", got)
				}
			}
			check()
			if mode == "copy" {
				finish()
				check()
			}
			h.ClickAt(start)
			h.SettleFrames(4)
			if ui.Untrack(st.View) == v {
				t.Fatal("table layout did not resume")
			}
		})
	}
}
