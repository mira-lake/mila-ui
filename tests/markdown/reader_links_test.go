package markdown_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdown"
)

func TestReaderAnchorNames(t *testing.T) {
	for _, name := range []string{"missing", "#special"} {
		t.Run(name, func(t *testing.T) {
			var st markdown.State
			var calls []string

			st.Native.AnchorBlock = func(_ *parser.Document, s string) int {
				calls = append(calls, s)
				if s == "" {
					return 1
				}
				return -1
			}

			src := "Start\n\n" + strings.Repeat("body\n\n", 40) +
				"[Go](#" + name + ")"
			if name == "#special" {
				src = "<a id=\"#special\"></a>\n\n" + src
			}

			h := testkit.New(t, func() {
				markdown.Reader(&st, src, markdown.ReaderOptions{
					Height: 180,
				})
			})
			h.SettleFrames(3)

			st.Scroll().ScrollTo(0, st.Scroll().MaxY())
			h.SettleFrames(4)
			before := st.Scroll().Y()
			if before < 500 {
				t.Fatal("not scrolled")
			}

			calls = nil
			r := h.MustFind("Go")
			h.ClickAt(ui.Point{X: r.X + 4, Y: r.Center().Y})
			h.SettleFrames(4)

			y := st.Scroll().Y()
			if !slices.Equal(calls, []string{name}) ||
				(name == "missing" && y != before) ||
				(name == "#special" && y > 100) {
				t.Fatalf("calls=%q scroll=%g -> %g", calls, before, y)
			}
		})
	}
}

func TestReaderLateLink(t *testing.T) {
	var st markdown.State
	stream := ui.NewSignal(false)
	src := ui.NewSignal("[Jump](#late)\n\n" +
		strings.Repeat("before\n\n", 32))

	h := testkit.New(t, func() {
		markdown.Reader(&st, src, markdown.ReaderOptions{
			Height: 160, Streaming: stream.Get,
		})
	}, testkit.WithSize(420, 280), testkit.WithReduceMotion(false))
	h.SettleFrames(3)

	stream.Set(true)
	h.Frame()
	src.Set(src.Peek() + strings.Repeat("more text ", 150) +
		"\n\n## Late\n\nrest")
	h.Frame()
	stream.Set(false)
	h.Frame()

	if st.Revealed() || h.HasText("Late") {
		t.Fatal("tail already visible")
	}

	r := h.MustFind("Jump")
	h.ClickAt(ui.Point{X: r.X + 4, Y: r.Center().Y})
	h.Advance(3 * time.Second)
	h.SettleFrames(4)

	if !st.Revealed() || !h.HasText("Late") || st.Scroll().Y() <= 50 {
		t.Fatalf("revealed=%v late=%v y=%g",
			st.Revealed(), h.HasText("Late"), st.Scroll().Y())
	}
}

func TestReaderVisitedLink(t *testing.T) {
	var st markdown.State
	const url = "https://example.com/"
	src := ui.NewSignal("[Go](" + url + ")")
	calls := 0

	st.Native.OnLink = func(dest string) bool {
		calls++
		src.Set("[Go (visited)](" + dest + ")")
		ui.Flush()
		return false
	}

	h := testkit.New(t, func() {
		markdown.Reader(&st, src, markdown.ReaderOptions{})
	})
	h.SettleFrames(3)

	r := h.MustFind("Go")
	h.ClickAt(ui.Point{X: r.X + 4, Y: r.Center().Y})
	h.SettleFrames(2)

	if got := h.OpenedURLs(); calls != 1 || len(got) != 1 || got[0] != url {
		t.Fatalf("OnLink=%d opened=%q", calls, got)
	}
}

func TestReaderTabAfterAnchorJump(t *testing.T) {
	var st markdown.State
	st.Native.OnLink = func(dest string) bool { return dest != "#end" }
	src := "[Jump](#end) · [Guide](guide)\n\n" + strings.Repeat("body\n\n", 24) + "## End\n\n[Next](next)"
	h := testkit.New(t, func() {
		markdown.Reader(&st, src, markdown.ReaderOptions{Height: 180})
	}, testkit.WithReduceMotion(true))
	h.SettleFrames(3)
	r := h.MustAccessByRole(ui.RoleLink, "Jump").Bounds
	h.ClickAt(ui.Point{X: r.X + 4, Y: r.Center().Y})
	h.SettleFrames(3)
	if st.Scroll().Y() < 200 {
		t.Fatal("jump did not scroll")
	}
	h.Key(0, ui.KeyTab)
	h.SettleFrames(4)
	link := h.MustAccessByRole(ui.RoleLink, "Next")
	if !link.Focused || link.Offscreen {
		t.Fatalf("focused link %v at scroll %v", link.Bounds, st.Scroll().Y())
	}
}
