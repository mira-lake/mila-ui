package markdown_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestReaderTableFitWaitsForInteraction(t *testing.T) {
	first := strings.Repeat("line\n", 31) + "value_32"
	code := first + "\nvalue_33\n"
	const lastCell = "Detailed review checklist for every column boundary"
	source := "```\n" + code + "```\n\n| Name | Value |\n| --- | --- |\n| A very long first column with text that must wrap | " + lastCell + " |\n"
	for _, mode := range []string{"drag", "copy", "focus", "blur", "theme"} {
		t.Run(mode, func(t *testing.T) {
			var st markdown.State
			stream := ui.NewSignal(true)
			var other ui.Element
			h := testkit.New(t, func() {
				other = ui.Text("Other").TabStop(true)
				markdown.Reader(&st, source, markdown.ReaderOptions{HideHeader: true, CopyCode: true, Streaming: stream.Get})
			}, testkit.WithSize(470, 1400))
			h.SetLocale("en")
			h.SetReduceMotion(true)
			h.SettleFrames(4)
			v := ui.Untrack(st.View)
			cellLeft := func() float32 {
				b := h.MustAccessByRole(ui.RoleCell, lastCell).Bounds
				return b.X
			}
			if cellLeft() <= 280 {
				t.Fatalf("stream already fits: %v", cellLeft())
			}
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
			if mode == "theme" {
				h.SetMode(theme.AppearanceDark)
				h.SettleFrames(4)
				check()
				return
			}
			if mode == "blur" {
				finish()
				other.Focus()
				h.SettleFrames(4)
				if !other.Focused() || cellLeft() > 280 {
					t.Fatalf("after blur: focus=%t cell edge=%v", other.Focused(), cellLeft())
				}
				return
			}
			if mode == "copy" {
				finish()
				check()
			}
			h.ClickAt(start)
			h.SettleFrames(4)
			if cellLeft() > 280 {
				t.Errorf("column still starts at %v", cellLeft())
			}
			h.Key(ui.Cmd, ui.KeyA)
			h.Key(ui.Cmd, ui.KeyC)
			if !strings.Contains(h.Clipboard(), lastCell) {
				t.Fatalf("reader lost keyboard selection after fitting: focus=%t", st.View().Element.FocusWithin())
			}
		})
	}
}

func TestReaderPendingFitConsumedByRefresh(t *testing.T) {
	var st markdown.State
	stream := ui.NewSignal(true)
	builds := 0
	st.Native.CodeBlock = func(b *nativemd.CodeBlockView) {
		builds++
		b.Body()
	}
	h := testkit.New(t, func() {
		markdown.Reader(&st, "~~~\ncode\n~~~\n\n| Column | Value |\n| --- | --- |\n| First | Last |", markdown.ReaderOptions{HideHeader: true, Streaming: stream.Get})
	}, testkit.WithSize(420, 500), testkit.WithReduceMotion(true))
	h.SettleFrames(4)
	h.ClickAt(h.MustFind("code").Center())
	h.Key(ui.Cmd, ui.KeyA)
	stream.Set(false)
	h.SettleFrames(3)
	before := builds
	st.Refresh()
	h.SettleFrames(4)
	h.ClickAt(h.MustFind("code").Center())
	h.SettleFrames(4)
	if builds != before+1 {
		t.Errorf("refresh built the same table %d times", builds-before)
	}
}

func TestReaderDragKeepsReveal(t *testing.T) {
	var st markdown.State
	source := ui.NewSignal("Select this message\n\nLast line")
	h := testkit.New(t, func() {
		markdown.Reader(&st, source, markdown.ReaderOptions{HideHeader: true, Streaming: func() bool { return true }})
	}, testkit.WithSize(500, 600), testkit.WithReduceMotion(false))
	h.SettleFrames(40)
	b := h.MustFind("Select this message")
	p := ui.Point{X: b.X + 1, Y: b.Center().Y}
	h.Press(p, 0)
	p.X += 40
	h.MoveTo(p)
	if !st.View().Element.Selecting() {
		t.Fatal("missing drag")
	}
	source.Set(source.Peek() + strings.Repeat(" more words", 100))
	h.Frame()
	if st.View().Revealed().Peek() {
		t.Fatal("drag disabled gradual reveal")
	}
	h.Release(p)
}
