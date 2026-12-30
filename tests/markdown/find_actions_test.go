package markdown_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdown"
)

func TestFindStepAfterReplacement(t *testing.T) {
	var st markdown.State
	src := ui.NewSignal("hit one and hit two.")
	h := testkit.New(t, func() {
		markdown.Reader(&st, src, markdown.ReaderOptions{Find: true, Height: 150})
	}, testkit.WithSize(600, 340))
	h.SetLocale("en")
	h.Frame()
	h.MustClick("Find in document")
	h.Type("hit")
	h.SettleFrames(3)
	p := h.MustAccessByRole(ui.RoleButton, "Next match").Bounds.Center()
	h.Press(p, 0)
	src.Set("hit alpha and hit beta and hit gamma.")
	h.SettleFrames(3)
	if st.FindCurrent() != 1 || st.FindCount() != 3 {
		t.Fatal("replacement not ready")
	}
	h.Release(p)
	if st.FindCurrent() != 1 {
		t.Errorf("release advanced to %d", st.FindCurrent())
	}
	h.ClickAt(p)
	h.ClickAt(p)
	if st.FindCurrent() != 3 {
		t.Errorf("two clicks ended at %d", st.FindCurrent())
	}
	h.Press(p, 0)
	for range 3 {
		src.Set(src.Peek() + " more")
		h.SettleFrames(3)
	}
	if st.FindCurrent() != 1 || st.FindCount() != 3 {
		t.Fatal("append did not settle")
	}
	h.Release(p)
	if st.FindCurrent() != 2 {
		t.Errorf("append interrupted navigation at %d", st.FindCurrent())
	}
	h.MustFocus("Find text")
	h.Key(ui.Cmd, ui.KeyA)
	h.Type("hi")
	if st.FindCurrent() != 1 || st.FindQuery() != "hi" {
		t.Fatal("query did not update")
	}
	h.ClickAt(p)
	if st.FindCurrent() != 2 {
		t.Errorf("click after typing ended at %d", st.FindCurrent())
	}
	h.Press(p, 0)
	h.Type("t")
	if st.FindQuery() != "hit" || st.FindCurrent() != 1 {
		t.Fatal("query did not update during press")
	}
	h.Release(p)
	if st.FindCurrent() != 1 {
		t.Error("release advanced a different query")
	}
	h.MustFocus("Next match")
	h.KeyPress(0, ui.KeySpace)
	src.Set("hit once, hit again")
	h.SettleFrames(3)
	h.KeyRelease(0, ui.KeySpace)
	if st.FindCurrent() != 1 {
		t.Error("Space release advanced a new document")
	}
	h.Key(0, ui.KeySpace)
	if st.FindCurrent() != 2 {
		t.Error("fresh Space did not advance")
	}
}

func TestFindNavigationFocus(t *testing.T) {
	var st markdown.State
	src := ui.NewSignal("hit hit")
	h := testkit.New(t, func() {
		markdown.Reader(&st, src, markdown.ReaderOptions{Find: true, Height: 150})
	})
	h.SetLocale("en")
	h.Frame()
	h.MustClick("Find in document")
	h.Type("hit")
	h.MustFocus("Next match")
	h.Key(0, ui.KeyEnter)
	if st.FindCurrent() != 2 {
		t.Fatal("Next did not advance")
	}
	src.Set("gone")
	h.SettleFrames(5)
	if !h.Focused("Find text") {
		t.Error("disabled navigation lost focus")
	}
	h.Key(0, ui.KeyEscape)
	if st.FindOpen() {
		t.Fatal("Escape did not close find")
	}
}

func TestFenceRemovalFocus(t *testing.T) {
	t.Run("copy only", func(t *testing.T) { testFenceRemovalFocus(t, false) })
	t.Run("with find", func(t *testing.T) { testFenceRemovalFocus(t, true) })
}

func testFenceRemovalFocus(t *testing.T, find bool) {
	var st markdown.State
	src := ui.NewSignal("~~~go\nfirst\n~~~")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			ui.Button("Before").AutoFocus()
			markdown.Reader(&st, src, markdown.ReaderOptions{CopyCode: true, Find: find, Height: 145})
			ui.Button("After")
		})
	})
	h.SetLocale("en")
	h.SettleFrames(4)
	h.MustFocus("Copy code")
	h.Key(0, ui.KeyEnter)
	if h.Clipboard() != "first\n" {
		t.Fatal("Enter did not copy code")
	}
	src.Set("plain")
	h.SettleFrames(4)
	if !st.View().Focused() {
		t.Fatal("removed copy button lost focus")
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("After") {
		t.Fatal("Tab did not continue past reader")
	}

	if !find {
		return
	}
	src.Set("~~~go\nsecond\n~~~")
	h.SettleFrames(4)
	h.MustClick("Find in document")
	h.MustFocus("Copy code")
	src.Set("plain")
	h.SettleFrames(4)
	if !h.Focused("Find text") {
		t.Fatal("open search did not regain focus")
	}
}
