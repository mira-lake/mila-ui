package markdown_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	native "github.com/egoist/mygo/ui/markdown"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdown"
)

func TestReaderSharedSelection(t *testing.T) {
	var st markdown.State
	st.Native.ShareSelection = true
	stream := ui.NewSignal(false)
	var group ui.Element

	h := testkit.New(t, func() {
		group = ui.Column().Selectable().CopyData(native.CopyData)
		group.Children(func() {
			ui.Text("intro")
			markdown.Reader(&st, "alpha bravo", markdown.ReaderOptions{
				Find: true, Streaming: stream.Get,
			})
			ui.Text("end")
		})
	})
	h.SettleFrames(4)

	r := h.MustFind("alpha bravo")
	h.ClickCount(ui.Point{X: r.X + 4, Y: r.Center().Y}, 2)
	h.SetClipboard("")
	h.Key(ui.Cmd, ui.KeyC)

	if got := h.Clipboard(); got != "alpha" || len(group.SelectedTexts()) == 0 {
		t.Fatalf("copy=%q parts=%d readerFocus=%v",
			got, len(group.SelectedTexts()), st.View().Focused())
	}
}

func TestReaderFindResize(t *testing.T) {
	var st markdown.State
	const src = "alpha bravo\n\n| Name | Value |\n| --- | --- |\n| long text | last cell |\n"

	h := testkit.New(t, func() {
		markdown.Reader(&st, src, markdown.ReaderOptions{Find: true})
	}, testkit.WithSize(750, 480))
	h.SetLocale("en")
	h.SettleFrames(4)

	r := h.MustFind("alpha bravo")
	h.ClickCount(ui.Point{X: r.X + 5, Y: r.Center().Y}, 2)
	h.Key(ui.Cmd, ui.KeyC)
	if h.Clipboard() != "alpha" {
		t.Fatal("initial selection missing")
	}

	h.Key(ui.Cmd, ui.KeyF)
	h.SettleFrames(3)
	if !h.Focused("Find text") {
		t.Fatal("find field not focused")
	}

	h.Resize(420, 480)
	h.SettleFrames(5)
	h.Key(0, ui.KeyEscape)
	h.SettleFrames(3)

	h.SetClipboard("")
	h.Key(ui.Cmd, ui.KeyC)
	if got := h.Clipboard(); got != "alpha" || !st.View().FocusWithin() {
		t.Fatalf("copy=%q readerFocus=%v", got, st.View().FocusWithin())
	}
}
