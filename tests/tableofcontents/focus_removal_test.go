package tableofcontents_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	md "github.com/mira-lake/mila-ui/ui/markdown"
	toc "github.com/mira-lake/mila-ui/ui/tableofcontents"
)

func navigationFocusRig(t *testing.T, body func()) *testkit.Harness {
	t.Helper()
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			ui.Button("Before").AutoFocus()
			body()
			ui.Button("After")
		})
	}, testkit.WithSize(360, 520), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(5)
	if !h.Focused("Before") {
		t.Fatal("expected focus on Before")
	}
	return h
}

func TestNavigationFocusSurvivesHeadingReplacement(t *testing.T) {
	var st md.State
	var nav toc.State
	src := ui.NewSignal("# A\n\na\n\n# B\n\nb\n\n# C\n\nc")

	h := navigationFocusRig(t, func() {
		ui.Shortcut(0, ui.KeyEnter, func() {
			if !ui.Current().ShortcutRepeated() {
				src.Set("# Next slide")
			}
		})
		toc.Navigation(&nav, func() []toc.Item {
			var rows []toc.Item
			for _, v := range st.Headings() {
				rows = append(rows, toc.Item(v))
			}
			return rows
		}, func() toc.Reading {
			return toc.Reading{
				Height: 90, Y: st.Scroll().Y(), Max: st.Scroll().MaxY(),
			}
		}, toc.Options{
			Height:     70,
			OnNavigate: func(id string) { st.ScrollToHeading(id, 0) },
		})
		md.Reader(&st, src, md.ReaderOptions{
			Height:        90,
			TrackHeadings: true,
		})
	})

	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyEnter)
	if st.Scroll().Y() == 0 {
		t.Fatal("expected scroll to heading B")
	}

	src.Set(src.Peek() + " more")
	h.SettleFrames(6)
	if !directoryButton(t, h, "B").Focused {
		t.Error("replacement heading B did not take focus")
	}
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyEnter)
	if src.Peek() == "# Next slide" {
		t.Fatal("appending prose dropped TOC focus and fresh Enter triggered window shortcut")
	}
	h.MustFocus("After")
	src.Set(src.Peek() + " again")
	h.SettleFrames(6)
	if !h.Focused("After") {
		t.Fatal("replacement stole outside focus")
	}
}

func TestDirectoryReplacementIgnoresHeldEnter(t *testing.T) {
	items := ui.NewSignalFunc([]toc.Item{{ID: "a", Label: "One"}}, nil)
	calls := 0
	h := navigationFocusRig(t, func() {
		toc.Navigation(nil, items, toc.Reading{}, toc.Options{OnNavigate: func(string) { calls++ }})
	})
	h.Key(0, ui.KeyTab)
	items.Set([]toc.Item{{ID: "b", Label: "Two"}})
	h.SettleFrames(4)
	h.KeyRepeat(0, ui.KeyEnter)
	if calls != 0 {
		t.Error("inherited Enter navigated")
	}
	if !directoryButton(t, h, "Two").Focused {
		t.Error("replacement not focused")
	}
	h.Key(0, ui.KeyEnter)
	if calls != 1 {
		t.Fatalf("fresh Enter calls=%d", calls)
	}
}

func TestDirectoryClickDuringOtherHeadingUpdate(t *testing.T) {
	items := ui.NewSignalFunc([]toc.Item{{ID: "a", Label: "One"}, {ID: "b", Label: "Two"}}, nil)
	var dest string
	h := navigationFocusRig(t, func() {
		toc.Navigation(nil, items, toc.Reading{}, toc.Options{OnNavigate: func(id string) { dest = id }})
	})
	p := directoryButton(t, h, "One").Bounds.Center()
	h.Press(p, 0)
	items.Set([]toc.Item{{ID: "a", Label: "One"}, {ID: "b", Label: "Updated"}})
	h.Frame()
	h.Release(p)
	if dest != "a" {
		t.Fatalf("navigated to %q", dest)
	}
}
