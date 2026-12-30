package markdown_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	md "github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/surface"
)

func TestFindHeldEscape(t *testing.T) {
	var st md.State
	open := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Button("Open").OnClick(func() { open.Set(true) })
		surface.Dialog(open, surface.DialogOptions{}, func() {
			ui.Button("Top").AutoFocus()
			md.Reader(&st, "hit", md.ReaderOptions{
				Find:   true,
				Height: 110,
			})
		}, nil, nil)
	}, testkit.WithSize(440, 540), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(4)

	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnter)
	h.SettleFrames(5)
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnter)
	if !h.Focused("Find text") {
		t.Fatal("expected focus on Find text field")
	}

	h.KeyPress(0, ui.KeyEscape)
	h.SettleFrames(24)
	if st.FindOpen() || !open.Peek() {
		t.Fatalf("first Escape state invalid: findOpen=%t dialogOpen=%t", st.FindOpen(), open.Peek())
	}

	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	if !open.Peek() {
		t.Fatal("held Escape repeat closed parent dialog after closing Find")
	}
	h.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("fresh Escape did not close dialog")
	}
}

func TestFindHeldEnter(t *testing.T) {
	var st md.State
	var leaked bool
	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyEnter, func() { leaked = true })
		md.Reader(&st, "hit hit", md.ReaderOptions{Find: true, Height: 150})
	})
	h.SetLocale("en")
	h.Frame()
	h.MustFocus("Find in document")
	h.KeyPress(0, ui.KeyEnter)
	h.Type("hit")
	h.SettleFrames(3)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	if st.FindCurrent() != 1 {
		t.Error("inherited Enter advanced search")
	}
	h.Key(0, ui.KeyEnter)
	if st.FindCurrent() != 2 {
		t.Error("fresh Enter did not advance")
	}
	h.Key(0, ui.KeyTab)
	h.KeyPress(0, ui.KeyEnter)
	if st.FindOpen() {
		t.Fatal("Enter did not close search")
	}
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	if leaked {
		t.Fatal("inherited Enter reached host")
	}
}
