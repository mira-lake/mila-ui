package markdown_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/x/sessioncanvas"
)

func TestEmbeddedReaderFocus(t *testing.T) {
	reader := func(st *markdown.State) {
		markdown.Reader(st, "---", markdown.ReaderOptions{HideHeader: true, CopyCode: true})
	}
	t.Run("card", func(t *testing.T) {
		var st markdown.State
		var card ui.Element
		h := testkit.New(t, func() {
			card = ui.Column().Style(s.Width(s.Fill)).Focusable().Children(func() { reader(&st) })
		})
		h.SettleFrames(3)
		h.ClickAt(st.View().Element.Bounds().Center())
		if !card.Focused() {
			t.Fatal("click missed the card")
		}
	})
	t.Run("list", func(t *testing.T) {
		var states [2]markdown.State
		var rows [2]ui.ListRow
		h := testkit.New(t, func() {
			ui.List(func() []int { return []int{0, 1} }, func(i int) int { return i }, func(i int, row ui.ListRow) {
				rows[i] = row
				reader(&states[i])
			}).RowHeight(60).Select(ui.NewSignal(1)).Style(s.Size(s.Fill))
		})
		h.SettleFrames(4)
		h.ClickAt(states[1].View().Element.Bounds().Center())
		if !rows[1].Focused() || states[1].View().Focused() {
			t.Fatal("click missed the list row")
		}
		h.Key(0, ui.KeyUp)
		if !rows[0].Focused() {
			t.Fatal("Up did not move to the previous row")
		}
	})
	t.Run("group", func(t *testing.T) {
		h := testkit.New(t, func() {
			ui.Column().FocusGroup(ui.Vertical).Children(func() {
				ui.Button("First").AutoFocus()
				reader(nil)
				ui.Button("Second")
			})
		})
		h.SettleFrames(3)
		h.Key(0, ui.KeyDown)
		if !h.Focused("Second") {
			t.Fatal("Down did not reach the next button")
		}
	})
	t.Run("replies", func(t *testing.T) {
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				ui.Button("Before")
				for range 10 {
					sessioncanvas.Reply(nil, "Short reply", sessioncanvas.ReplyOptions{Actions: func() { ui.Button("React") }})
				}
			})
		}, testkit.WithSize(620, 950))
		h.SettleFrames(4)
		count := 0
		for _, node := range h.AccessAll() {
			if node.Focusable {
				count++
			}
		}
		if count != 11 {
			t.Errorf("got %d focusable nodes, want 11", count)
		}
	})
}

func TestFlowFenceRemovalFocus(t *testing.T) {
	var flow markdown.FlowLayout
	part := strings.Repeat("## Heading\n\n- First item with a long description.\n- Second item with another description.\n\n", 40)
	tail := part + "## Middle section\n\n" + part
	src := ui.NewSignal("~~~go\nfirst\n~~~\n\n" + tail)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			ui.Button("Before")
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(420)).Children(func() {
				markdown.Reader(nil, src, markdown.ReaderOptions{HideHeader: true, CopyCode: true, Flow: &flow})
			})
			ui.Button("After")
		})
	}, testkit.WithSize(680, 580), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(4)
	if h.HasText("Middle section") {
		t.Fatal("expected a windowed document")
	}
	h.MustFocus("Copy code")
	src.Set(tail)
	h.SettleFrames(5)
	h.Key(0, ui.KeyTab)
	if !h.Focused("After") {
		t.Fatal("Tab restarted after a windowed fence disappeared")
	}
}
