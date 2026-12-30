package markdown_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	md "github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/surface"
)

func TestFindHeldEscape(t *testing.T) {
	for _, target := range []string{"Find text", "Next match", "Close find", "document", "shared selection"} {
		t.Run(target, func(t *testing.T) { testFindHeldEscape(t, target) })
	}
}

func testFindHeldEscape(t *testing.T, target string) {
	var st md.State
	st.Native.ShareSelection = target == "shared selection"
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

	switch target {
	case "Next match", "Close find":
		h.Type("hit")
		h.MustFocus(target)
	case "document":
		st.View().Element.Focus()
		h.Frame()
		if !st.View().Focused() {
			t.Fatal("document did not receive focus")
		}
	}
	h.KeyRepeat(0, ui.KeyEscape)
	if !st.FindOpen() {
		t.Fatal("inherited Escape closed find")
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
	t.Run("local selection", func(t *testing.T) { testFindHeldEnter(t, false) })
	t.Run("shared selection", func(t *testing.T) { testFindHeldEnter(t, true) })
}

func testFindHeldEnter(t *testing.T, shared bool) {
	var st md.State
	st.Native.ShareSelection = shared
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

func TestClosedFindLeavesEscapeToHost(t *testing.T) {
	var st md.State
	var count int
	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyEscape, func() { count++ })
		md.Reader(&st, "text", md.ReaderOptions{Find: true, Height: 140})
	})
	h.SetLocale("en")
	h.Frame()
	h.MustClick("Find in document")
	h.Compose("a", 1)
	h.KeyPress(0, ui.KeyEscape)
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	if !st.FindOpen() {
		t.Fatal("Escape closed find during composition")
	}
	h.Compose("", 0)
	h.MustClick("Close find")
	if !st.View().Focused() {
		t.Fatal("expected document focus")
	}
	h.KeyPress(0, ui.KeyEscape)
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	if count != 3 {
		t.Errorf("host received %d Escape events, want 3", count)
	}
}
