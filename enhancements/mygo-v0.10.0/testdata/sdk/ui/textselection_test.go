package ui

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/internal/scene"
)

func selectableAt(t *testing.T, tt *Tester, text string, at int) (float32, float32) {
	t.Helper()
	for _, s := range tt.rt.texts {
		if s.editor.source == text {
			x, y, h := s.editor.layout.Caret(at)
			return s.x + s.editor.originX + x, s.y + s.editor.originY + y + h/2
		}
	}
	t.Fatalf("no selectable paragraph %q", text)
	return 0, 0
}

func TestSelectableContainerMultiClick(t *testing.T) {
	tt := coreNewTester(func(c *context) {
		coreColumn(c).Selectable().Padding(12).Gap(8).Children(func() {
			coreText(c, "Alpha beta")
			coreText(c, "Gamma delta")
		})
	}, 300, 150)
	for _, unit := range []int{2, 3} {
		x, y := selectableAt(t, tt, "Alpha beta", 7)
		tt.clicks = platform.ClickCounter{}
		for range unit - 1 {
			tt.ClickAt(x, y)
		}
		tt.Press(x, y)
		x, y = selectableAt(t, tt, "Gamma delta", 2)
		tt.Move(x, y)
		tt.Release(x, y)
		tt.Key(Cmd, KeyC)
		want := "beta\nGamma"
		if unit == 3 {
			want = "Alpha beta\nGamma delta"
		}
		if tt.Clipboard() != want {
			t.Fatalf("%d-click drag copied %q, want %q", unit, tt.Clipboard(), want)
		}
	}
}

// TestSelectableTripleClickSelectsParagraph checks that a triple click
// selects the paragraph to its newline, not the line it wrapped onto, and
// that its drag extends by paragraphs, in a container and on a Text alone.
func TestSelectableTripleClickSelectsParagraph(t *testing.T) {
	const first = "The first paragraph is long enough to wrap onto lines of its own.\n"
	const s = first + "Second.\nThird one."
	for _, shared := range []bool{true, false} {
		tt := coreNewTester(func(c *context) {
			col := coreColumn(c).Width(160)
			if shared {
				col.Selectable().Children(func() { coreText(c, s) })
			} else {
				col.Children(func() { coreText(c, s).Selectable() })
			}
		}, 300, 400)
		at := strings.Index(first, "lines") // ASCII: bytes are runes
		if ed := tt.rt.texts[0].editor; ed.layout.LineAt(at) == 0 {
			t.Fatalf("shared %v: %q did not wrap before %d", shared, first, at)
		}
		x, y := selectableAt(t, tt, s, at)
		tt.clicks = platform.ClickCounter{}
		for range 3 {
			tt.ClickAt(x, y)
		}
		tt.Key(Cmd, KeyC)
		if tt.Clipboard() != first {
			t.Fatalf("shared %v: a triple click copied %q, want %q", shared, tt.Clipboard(), first)
		}
		tt.clicks = platform.ClickCounter{}
		tt.ClickAt(x, y)
		tt.ClickAt(x, y)
		tt.Press(x, y)
		x, y = selectableAt(t, tt, s, len(s)-2)
		tt.Move(x, y)
		tt.Release(x, y)
		tt.Key(Cmd, KeyC)
		if tt.Clipboard() != s {
			t.Fatalf("shared %v: a triple click's drag copied %q, want %q", shared, tt.Clipboard(), s)
		}
	}
}

func TestSelectableContainerOrderAndOverlap(t *testing.T) {
	tt := coreNewTester(func(c *context) {
		coreBox(c).Selectable().Size(300, 150).Children(func() {
			coreText(c, "Built first").Absolute().Top(80)
			coreText(c, "Underneath").Height(30)
			coreText(c, "On top").Absolute().Top(0).Width(250)
			coreText(c, "")
		})
	}, 400, 200)
	selectBetween(t, tt, "On top", 0, "On top", 6)
	tt.Key(Cmd, KeyC)
	if tt.Clipboard() != "On top" {
		t.Fatalf("the covered paragraph took the drag: %q", tt.Clipboard())
	}
	tt.Key(Cmd, KeyA)
	tt.Key(Cmd, KeyC)
	if tt.Clipboard() != "Built first\nUnderneath\nOn top\n" {
		t.Fatalf("copy lost build order or the empty paragraph: %q", tt.Clipboard())
	}
}

func TestSelectableContainerScroll(t *testing.T) {
	var scroll ScrollState
	var paragraphs []string
	for i := range 12 {
		paragraphs = append(paragraphs, fmt.Sprintf("Paragraph %02d", i))
	}
	tt := coreNewTester(func(c *context) {
		coreScroll(c).Selectable().Size(300, 120).TrackScroll(&scroll).Gap(8).Children(func() {
			for _, p := range paragraphs {
				coreText(c, p).Shrink(0)
			}
		})
	}, 400, 200)
	x, y := selectableAt(t, tt, paragraphs[0], 0)
	tt.Press(x, y)
	tt.Move(280, 140) // outside the viewport, below the last visible text
	if scroll.Y == 0 {
		t.Fatal("dragging near the scroll edge did not scroll")
	}
	for i := 0; i < 10 && scroll.Y < scroll.MaxY; i++ {
		tt.Frame()
	}
	tt.Release(280, 140)
	tt.Key(Cmd, KeyC)
	if tt.Clipboard() != strings.Join(paragraphs, "\n") {
		t.Fatalf("scrolling lost the anchor or selected text: %q", tt.Clipboard())
	}
	// Select All includes built paragraphs outside the viewport too.
	x, y = selectableAt(t, tt, paragraphs[len(paragraphs)-1], 3)
	tt.ClickAt(x, y)
	tt.Key(Cmd, KeyA)
	tt.Key(Cmd, KeyC)
	if tt.Clipboard() != strings.Join(paragraphs, "\n") {
		t.Fatalf("Select All copied only the visible paragraphs: %q", tt.Clipboard())
	}
}

func TestSelectableInlineParagraphRebuild(t *testing.T) {
	tt := coreNewTester(func(c *context) {
		coreRichText(c).Selectable().Children(func() {
			coreText(c, "First ")
			coreText(c, "second").Bold()
		})
	}, 300, 100)
	selectBetween(t, tt, "First second", 0, "First second", 5)
	tt.Frame()
	tt.Key(Cmd, KeyC)
	if tt.Clipboard() != "First" {
		t.Fatalf("rebuilding inline children lost their paragraph's selection: %q", tt.Clipboard())
	}
}

func selectBetween(t *testing.T, tt *Tester, first string, from int, last string, to int) {
	t.Helper()
	x0, y0 := selectableAt(t, tt, first, from)
	x1, y1 := selectableAt(t, tt, last, to)
	tt.clicks = platform.ClickCounter{} // each drag is a new gesture
	tt.Press(x0, y0)
	tt.Move(x1, y1)
	tt.Release(x1, y1)
}

func TestSelectableContainer(t *testing.T) {
	const first, middle, last = "First paragraph.", "A styled paragraph.", "Second paragraph."
	tt := coreNewTester(func(c *context) {
		c.Theme().Selection = RGB(180, 210, 250)
		coreColumn(c).Selectable().Padding(20).Gap(12).Children(func() {
			coreText(c, first)
			coreBox(c).Children(func() {
				coreRichText(c, Span{Text: "A styled ", Weight: 700}, Span{Text: "paragraph."})
			})
			coreText(c, last)
		})
	}, 400, 200)
	for _, reverse := range []bool{false, true} {
		if reverse {
			selectBetween(t, tt, last, 6, first, 6)
		} else {
			selectBetween(t, tt, first, 6, last, 6)
		}
		tt.Key(Cmd, KeyC)
		if got, want := tt.Clipboard(), "paragraph.\nA styled paragraph.\nSecond"; got != want {
			t.Fatalf("reverse=%v: copied %q, want %q", reverse, got, want)
		}
		// Every selected paragraph paints its own highlight, including the
		// two that do not hold the keyboard focus.
		for _, name := range []string{first, middle, last} {
			r, _ := tt.Find(name)
			color := tt.rt.c.theme.Selection
			img, highlighted := tt.Image(), false
			for y := int(r.Y); y < int(r.Y+r.H); y++ {
				for x := int(r.X); x < int(r.X+r.W); x++ {
					p := img.RGBAAt(x, y)
					if p.R == color.R && p.G == color.G && p.B == color.B {
						highlighted = true
					}
				}
			}
			if !highlighted {
				t.Errorf("no selection painted in %q", name)
			}
		}
	}
	tt.SetClipboard("menu command")
	tt.Command("copy")
	if tt.Clipboard() != "paragraph.\nA styled paragraph.\nSecond" {
		t.Errorf("the application Copy command copied %q", tt.Clipboard())
	}
	x, y := selectableAt(t, tt, middle, 4)
	tt.RightClickAt(x, y)
	if !slices.Equal(tt.Menu(), []string{"Copy", "-", "Select All"}) {
		t.Fatalf("selection menu: %q", tt.Menu())
	}
	if err := tt.ChooseMenuItem("Copy"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != "paragraph.\nA styled paragraph.\nSecond" {
		t.Errorf("right-clicking the middle paragraph lost the shared selection: %q", tt.Clipboard())
	}
	tt.Key(Cmd, KeyA)
	tt.Key(Cmd, KeyC)
	if tt.Clipboard() != first+"\n"+middle+"\n"+last {
		t.Errorf("Select All copied %q", tt.Clipboard())
	}
	tt.Type("replacement")
	tt.Command("cut")
	tt.Command("delete")
	tt.Command("paste")
	if !tt.HasText(first) || !tt.HasText(middle) || !tt.HasText(last) || tt.h.ime.Active {
		t.Error("selectable text was edited or activated the input method")
	}
}

func TestSelectableContainerKeyboard(t *testing.T) {
	tt := coreNewTester(func(c *context) {
		coreColumn(c).Selectable().Padding(20).Gap(10).Children(func() {
			coreText(c, "Alpha")
			coreText(c, "Beta")
		})
	}, 300, 150)
	selectBetween(t, tt, "Alpha", 5, "Alpha", 5)
	tt.Key(Shift, KeyRight) // the paragraph boundary
	tt.Key(Shift, KeyRight) // B
	tt.Key(Cmd, KeyC)
	if tt.Clipboard() != "\nB" {
		t.Fatalf("extending right copied %q", tt.Clipboard())
	}
	tt.Key(Shift, KeyLeft)
	tt.Key(Cmd, KeyC)
	if tt.Clipboard() != "\n" {
		t.Fatalf("extending left copied %q", tt.Clipboard())
	}
	selectBetween(t, tt, "Beta", 0, "Beta", 0)
	tt.Key(Shift, KeyLeft)
	tt.Key(Shift, KeyLeft)
	tt.Key(Cmd, KeyC)
	if tt.Clipboard() != "a\n" {
		t.Fatalf("extending backwards copied %q", tt.Clipboard())
	}
	selectBetween(t, tt, "Alpha", 2, "Alpha", 2)
	x, y := selectableAt(t, tt, "Beta", 2)
	tt.ClickAtWith(Shift, x, y)
	tt.Key(Cmd, KeyC)
	if tt.Clipboard() != "pha\nBe" {
		t.Fatalf("Shift-click copied %q", tt.Clipboard())
	}
	selectBetween(t, tt, "Alpha", 0, "Alpha", 0)
	tt.Key(Shift, KeyDown)
	tt.Key(Shift, KeyEnd)
	tt.Key(Cmd, KeyC)
	if tt.Clipboard() != "Alpha\nBeta" {
		t.Fatalf("extending down copied %q", tt.Clipboard())
	}
}

func TestSelectableContainerScopesAndControls(t *testing.T) {
	value, clicks := "editable", 0
	tt := coreNewTester(func(c *context) {
		coreColumn(c).Selectable().Gap(8).Children(func() {
			coreText(c, "Outer start")
			if coreButton(c, "Press me").Clicked() {
				clicks++
			}
			coreTextInput(c, &value).Label("Input")
			coreColumn(c).Selectable().Children(func() {
				coreText(c, "Inner first")
				coreText(c, "Inner second")
			})
			coreText(c, "Hidden").Invisible()
			coreBox(c).Disabled(true).Children(func() { coreText(c, "Disabled") })
			coreText(c, "Excluded").Unselectable()
			coreBox(c).Unselectable().Children(func() { coreText(c, "Excluded child") })
			coreText(c, "Outer end")
		})
		coreText(c, "Outside").Selectable()
	}, 400, 450)
	selectBetween(t, tt, "Outer start", 0, "Outer end", 9)
	tt.Key(Cmd, KeyA)
	tt.Key(Cmd, KeyC)
	if tt.Clipboard() != "Outer start\nOuter end" {
		t.Fatalf("outer scope copied %q", tt.Clipboard())
	}
	tt.Click("Excluded")
	tt.SetClipboard("kept")
	tt.Key(Cmd, KeyC)
	if tt.Clipboard() != "kept" {
		t.Error("a press on excluded text started a selection")
	}
	if r, ok := tt.Find("Excluded"); ok {
		tt.Move(center(r))
		if tt.Cursor() != CursorDefault {
			t.Errorf("excluded text has cursor %v", tt.Cursor())
		}
	}
	selectBetween(t, tt, "Inner first", 0, "Inner second", 12)
	tt.Key(Cmd, KeyA)
	tt.Key(Cmd, KeyC)
	if tt.Clipboard() != "Inner first\nInner second" {
		t.Fatalf("inner scope copied %q", tt.Clipboard())
	}
	if err := tt.Click("Press me"); err != nil || clicks != 1 {
		t.Fatalf("button no longer clicks: err=%v, clicks=%d", err, clicks)
	}
	tt.SetClipboard("kept")
	tt.Key(Cmd, KeyC)
	if tt.Clipboard() != "kept" {
		t.Error("copy after leaving the selection changed the clipboard")
	}
	tt.Click("Input")
	tt.Key(Cmd, KeyA)
	tt.Type("changed")
	if value != "changed" {
		t.Errorf("the input no longer edits its own text: %q", value)
	}
	selectBetween(t, tt, "Outside", 0, "Outside", 7)
	tt.Key(Cmd, KeyA)
	tt.Key(Cmd, KeyC)
	if tt.Clipboard() != "Outside" {
		t.Errorf("a standalone selection copied %q", tt.Clipboard())
	}
}

func TestSelectableContainerInlineAndRebuild(t *testing.T) {
	first, shown := "café 日本語 🎉", true
	tt := coreNewTester(func(c *context) {
		coreColumn(c).Selectable().Padding(12).MaxWidth(160).Gap(8).Children(func() {
			if shown {
				coreText(c, first).Key("first")
			}
			coreRichText(c).Key("rich").Selectable().Children(func() {
				coreText(c, "Read ")
				coreLink(c, "the guide", "https://example.com")
				coreText(c, " and more.")
			})
		})
	}, 300, 180)
	const rich = "Read the guide and more."
	selectBetween(t, tt, first, 5, rich, 14)
	tt.Frame()
	tt.Key(Cmd, KeyC)
	if tt.Clipboard() != "日本語 🎉\nRead the guide" {
		t.Fatalf("inline/Unicode selection copied %q", tt.Clipboard())
	}
	// Reflow preserves IDs and rune offsets, even with inline children.
	tt.SetSize(110, 250)
	tt.Key(Cmd, KeyC)
	if tt.Clipboard() != "日本語 🎉\nRead the guide" {
		t.Fatal("rebuilding or resizing lost the selection")
	}
	first = "different text"
	tt.Frame()
	tt.SetClipboard("kept")
	tt.Key(Cmd, KeyC)
	if tt.Clipboard() != "kept" {
		t.Fatal("a selection survived a change to its text")
	}
	selectBetween(t, tt, first, 0, rich, 14)
	shown = false
	tt.Frame()
	tt.Key(Cmd, KeyC)
	if tt.Clipboard() != "kept" {
		t.Fatal("a selection survived removal of its endpoint")
	}
}

func TestSelectableContainerChangingOtherText(t *testing.T) {
	other := "Unselected paragraph"
	tt := coreNewTester(func(c *context) {
		coreColumn(c).Selectable().Gap(8).Children(func() {
			coreText(c, other)
			coreText(c, "Selected first")
			coreText(c, "Selected last")
		})
	}, 300, 200)
	selectBetween(t, tt, "Selected first", 0, "Selected last", 13)
	other = "Updated elsewhere"
	tt.Frame()
	tt.Key(Cmd, KeyC)
	if tt.Clipboard() != "Selected first\nSelected last" {
		t.Fatalf("changing unselected text lost the selection: %q", tt.Clipboard())
	}
}

func TestSelectableContainerFocusAndDisable(t *testing.T) {
	disabled := false
	color := RGB(10, 30, 70)
	tt := coreNewTester(func(c *context) {
		c.Theme().Selection = color
		coreColumn(c).Selectable().Gap(8).Children(func() {
			coreText(c, "First").Disabled(disabled)
			coreText(c, "Last")
		})
	}, 200, 100)
	highlighted := func() bool {
		img := tt.Image()
		for y := range img.Bounds().Dy() {
			for x := range img.Bounds().Dx() {
				p := img.RGBAAt(x, y)
				if p.R == color.R && p.G == color.G && p.B == color.B {
					return true
				}
			}
		}
		return false
	}
	selectBetween(t, tt, "First", 0, "Last", 4)
	if !highlighted() {
		t.Fatal("the selection has no highlight")
	}
	tt.send(platform.SurfaceEvent{Kind: platform.SurfaceBlur})
	if highlighted() {
		t.Fatal("the shared selection still paints while the window is unfocused")
	}
	tt.send(platform.SurfaceEvent{Kind: platform.SurfaceFocus})
	if !highlighted() {
		t.Fatal("focusing the window did not restore the highlight")
	}
	disabled = true
	tt.Frame()
	if highlighted() {
		t.Fatal("disabling an endpoint left a stale selection highlight")
	}
	tt.SetClipboard("kept")
	tt.Key(Cmd, KeyA)
	tt.Key(Cmd, KeyC)
	if tt.Clipboard() != "kept" {
		t.Fatal("a disabled endpoint still handled selection commands")
	}
}

// A ContextMenu on a Selectable container replaces its text's Copy and Select All, and EditItems
// puts them back where the menu wants them: its own item reaches its function, Copy copies the
// selection. Text without a ContextMenu keeps its own menu, and an element around the container
// keeps its menu beside the text.
func TestSelectableTextContextMenu(t *testing.T) {
	replied := 0
	tt := coreNewTester(func(c *context) {
		bubble := coreColumn(c).Padding(20).Gap(10)
		bubble.ContextMenu(func(m *Menu) { m.Item("Bubble") })
		bubble.Children(func() {
			coreColumn(c).Selectable().ContextMenu(func(m *Menu) {
				if m.Item("Reply").Chosen() {
					replied++
				}
				m.Separator()
				m.EditItems()
				m.Separator()
				m.Item("After")
			}).Gap(10).Children(func() {
				coreText(c, "Alpha")
				coreText(c, "Beta")
			})
			coreColumn(c).Selectable().Children(func() { coreText(c, "Gamma") })
		})
	}, 300, 200)
	selectBetween(t, tt, "Alpha", 0, "Beta", 4)
	x, y := selectableAt(t, tt, "Beta", 2)
	tt.RightClickAt(x, y)
	if want := []string{"Reply", "-", "Copy", "-", "Select All", "-", "After"}; !slices.Equal(tt.Menu(), want) {
		t.Fatalf("menu %q, want %q", tt.Menu(), want)
	}
	if err := tt.ChooseMenuItem("Reply"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if replied != 1 {
		t.Errorf("Reply reached the menu's function %d times", replied)
	}
	tt.RightClickAt(x, y)
	if err := tt.ChooseMenuItem("Copy"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := tt.Clipboard(); got != "Alpha\nBeta" || replied != 1 {
		t.Errorf("Copy copied %q; Reply ran %d times", got, replied)
	}
	// Select All from the custom menu selects the container's text.
	tt.RightClickAt(x, y)
	if err := tt.ChooseMenuItem("Select All"); err != nil {
		t.Fatal(err)
	}
	tt.Key(Cmd, KeyC)
	if got := tt.Clipboard(); got != "Alpha\nBeta" {
		t.Errorf("after Select All, copied %q", got)
	}
	x, y = selectableAt(t, tt, "Gamma", 2)
	tt.RightClickAt(x, y)
	if want := []string{"Copy", "-", "Select All"}; !slices.Equal(tt.Menu(), want) {
		t.Errorf("menu of text without one %q, want %q", tt.Menu(), want)
	}
	tt.CloseMenu()
	tt.RightClickAt(5, 5)
	if want := []string{"Bubble"}; !slices.Equal(tt.Menu(), want) {
		t.Errorf("menu beside the text %q, want %q", tt.Menu(), want)
	}
}

// A link's ContextMenu in selectable text opens on that text: EditItems adds its Copy and Select
// All, and Copy copies the selection, which the right click on the link keeps.
func TestLinkContextMenuEditItems(t *testing.T) {
	tt := coreNewTester(func(c *context) {
		coreColumn(c).Padding(20).Selectable().ContextMenu(func(m *Menu) { m.Item("Quote") }).Children(func() {
			coreText(c, "Read the ").Children(func() {
				coreLink(c, "guide", "").ContextMenu(func(m *Menu) {
					m.Item("Copy Link")
					m.Separator()
					m.EditItems()
				})
				coreText(c, " first.")
			})
		})
	}, 300, 100)
	selectBetween(t, tt, "Read the guide first.", 0, "Read the guide first.", 4)
	if err := tt.RightClick("guide"); err != nil {
		t.Fatal(err)
	}
	if want := []string{"Copy Link", "-", "Copy", "-", "Select All"}; !slices.Equal(tt.Menu(), want) {
		t.Fatalf("menu %q, want %q", tt.Menu(), want)
	}
	if err := tt.ChooseMenuItem("Copy"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := tt.Clipboard(); got != "Read" {
		t.Errorf("Copy copied %q", got)
	}
}

// EditItems in a text input's ContextMenu adds its editing items, which edit it.
func TestTextInputContextMenuEditItems(t *testing.T) {
	value := "hello"
	tt := coreNewTester(func(c *context) {
		coreTextInput(c, &value).Label("Field").ContextMenu(func(m *Menu) {
			m.Item("Custom")
			m.Separator()
			m.EditItems()
		})
	}, 300, 100)
	r, _ := tt.Find("Field")
	tt.ClickAt(r.X+10, r.Y+r.H/2)
	tt.Key(Cmd, KeyA)
	tt.RightClickAt(r.X+10, r.Y+r.H/2)
	menu := tt.Menu()
	if len(menu) < 4 || menu[0] != "Custom" || menu[1] != "-" || !slices.Contains(menu, "Copy") || !slices.Contains(menu, "Select All") {
		t.Fatalf("menu %q", menu)
	}
	if err := tt.ChooseMenuItem("Copy"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != "hello" {
		t.Errorf("Copy copied %q", got)
	}
}

// SelectionColor paints a selection's highlight inside the element in its color.
func TestSelectionColor(t *testing.T) {
	highlight := RGB(255, 200, 0)
	tt := coreNewTester(func(c *context) {
		coreColumn(c).Padding(20).Gap(10).Children(func() {
			coreColumn(c).Selectable().SelectionColor(highlight).Children(func() { coreText(c, "Colored") })
			coreColumn(c).Selectable().Children(func() { coreText(c, "Plain") })
		})
	}, 300, 150)
	painted := func(name string, color Color) bool {
		r, _ := tt.Find(name)
		img := tt.Image()
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				if p := img.RGBAAt(x, y); p.R == color.R && p.G == color.G && p.B == color.B {
					return true
				}
			}
		}
		return false
	}
	selectBetween(t, tt, "Colored", 0, "Colored", 7)
	if !painted("Colored", highlight) {
		t.Error("the selection is not in its color")
	}
	// Outside it, the theme's highlight: drawn, and not in the other's color.
	inked := func(name string) int {
		r, _ := tt.Find(name)
		img, n := tt.Image(), 0
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				if p := img.RGBAAt(x, y); p.R != 255 || p.G != 255 || p.B != 255 {
					n++
				}
			}
		}
		return n
	}
	before := inked("Plain")
	selectBetween(t, tt, "Plain", 0, "Plain", 5)
	if painted("Plain", highlight) || inked("Plain") <= before {
		t.Error("the plain selection is not the theme's highlight")
	}
}

// A text or span background must not hide the selection above it.
func TestSelectionShowsOverSpanBackground(t *testing.T) {
	highlight, background := RGB(255, 200, 0), RGB(80, 80, 80)
	for _, tc := range []struct {
		name, source string
		build        func(*context)
	}{
		{"plain", "test.go", func(c *context) { coreText(c, "test.go") }},
		{"text background", "test.go", func(c *context) { coreText(c, "test.go").TextBackground(background) }},
		{"span background", "test.go", func(c *context) { coreRichText(c, Span{Text: "test.go", Background: background}) }},
		{"inline background", "test.go", func(c *context) {
			coreText(c, "").Children(func() { coreText(c, "test.go").Background(background) })
		}},
		{"multiple lines and spans", "test.go\nnext.go", func(c *context) {
			coreRichText(c, Span{Text: "test.go\n", Background: background}, Span{Text: "next.go", Background: RGB(100, 100, 100)}).TextBackground(background).Underline()
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := coreNewTester(func(c *context) {
				coreColumn(c).Selectable().SelectionColor(highlight).Padding(20).Children(func() { tc.build(c) })
			}, 200, 100)
			defer tt.rt.close()
			for _, selected := range [][2]int{{1, len(tc.source) - 1}, {0, len(tc.source)}} {
				selectBetween(t, tt, tc.source, selected[0], tc.source, selected[1])
				tt.Key(Cmd, KeyC)
				if got, want := tt.Clipboard(), tc.source[selected[0]:selected[1]]; got != want {
					t.Fatalf("copied %q, want %q", got, want)
				}
				for _, state := range tt.rt.texts {
					if state.editor.source != tc.source {
						continue
					}
					for li, line := range state.editor.layout.Lines {
						box := Rect{state.x + state.editor.originX + line.X, state.y + state.editor.originY + line.Y, line.Width, line.Height}
						if selectionPixels(tt, highlight, box) == 0 {
							t.Errorf("background covers selection %v on line %d", selected, li)
						}
					}
				}
			}
		})
	}
}

func selectionPixels(tt *Tester, highlight Color, box Rect) int {
	img, n := tt.Image(), 0
	for y := int(box.Y); y < int(box.Y+box.H); y++ {
		for x := int(box.X); x < int(box.X+box.W); x++ {
			p := img.RGBAAt(x, y)
			if p.R == highlight.R && p.G == highlight.G && p.B == highlight.B {
				n++
			}
		}
	}
	return n
}

func TestInputSelectionShowsOverTextBackground(t *testing.T) {
	highlight, background := RGB(255, 200, 0), RGB(80, 80, 80)
	for _, multiline := range []bool{false, true} {
		name, value := "input", "test.go"
		if multiline {
			name, value = "area", "test.go"
		}
		t.Run(name, func(t *testing.T) {
			var input *node
			tt := coreNewTester(func(c *context) {
				input = textInput(c, &value, multiline).Fill().AutoFocus().TextBackground(background).SelectionColor(highlight)
			}, 200, 100)
			defer tt.rt.close()
			for _, selected := range []TextInputRange{{Start: 1, End: len(value) - 1}, {Start: 0, End: len(value)}} {
				tt.Key(Cmd, KeyA)
				tt.Key(0, KeyLeft)
				for range selected.Start {
					tt.Key(0, KeyRight)
				}
				for range selected.End - selected.Start {
					tt.Key(Shift, KeyRight)
				}
				if n := selectionPixels(tt, highlight, input.contentBox()); n == 0 {
					t.Errorf("background covers selection %+v", selected)
				}
			}
		})
	}
}

// Composition and caret remain above text backgrounds and glyphs.
func TestInputBackgroundPreservesCompositionAndCaret(t *testing.T) {
	for _, multiline := range []bool{false, true} {
		value := "ab"
		ink, accent := RGB(220, 0, 0), RGB(0, 180, 0)
		tt := coreNewTester(func(c *context) {
			c.Theme().Accent = accent
			textInput(c, &value, multiline).Fill().AutoFocus().TextBackground(RGB(80, 80, 80)).TextColor(ink)
		}, 200, 100)
		tt.Compose("xy", 2)
		glyphs, underline, caret := -1, -1, -1
		for i, op := range tt.h.last.Ops {
			if op.Kind == scene.OpGlyphs {
				glyphs = i
			}
			if op.Kind != scene.OpFill {
				continue
			}
			if op.Color == ink.scene() && op.Rect.H == 1 && op.Rect.W > 1 {
				underline = i
			}
			if op.Color == accent.scene() && op.Rect.W == 1 && op.Rect.H > 1 {
				caret = i
			}
		}
		if glyphs < 0 || underline <= glyphs || caret <= underline {
			t.Errorf("multiline %v: glyphs %d, composition underline %d, caret %d", multiline, glyphs, underline, caret)
		}
		tt.rt.close()
	}
}

func TestTransformedSelectionShowsOverSpanBackground(t *testing.T) {
	highlight, background := RGB(255, 200, 0), RGB(80, 80, 80)
	var paragraph *node
	tt := coreNewTester(func(c *context) {
		coreColumn(c).Selectable().SelectionColor(highlight).Children(func() {
			paragraph = coreRichText(c, Span{Text: "test.go", Background: background}).Absolute().Top(120).Translate(0, -110)
		})
	}, 200, 100)
	defer tt.rt.close()
	box := paragraph.Bounds()
	if selectionPixels(tt, background, box) == 0 {
		t.Fatal("background outside the layout viewport did not move with the text")
	}
	tt.ClickAt(box.X+2, box.Y+box.H/2)
	tt.Key(Cmd, KeyA)
	if selectionPixels(tt, highlight, box) == 0 {
		t.Fatal("span background covers the transformed selection")
	}
}

func TestContentTransitionSelectionPaintOrder(t *testing.T) {
	for _, numeric := range []bool{false, true} {
		value := "120"
		highlight, background := RGB(255, 200, 0), RGB(80, 80, 80)
		tt, now := clockTester(func(c *context) {
			coreColumn(c).Selectable().SelectionColor(highlight).Children(func() {
				coreText(c, value).TextBackground(background).ContentTransition(ContentTransition{Numeric: numeric, Animation: &Animation{Duration: 100 * time.Millisecond, Ease: Linear}})
			})
		}, 200, 100)
		value = "130"
		tt.Frame()
		*now = now.Add(50 * time.Millisecond)
		tt.Frame()
		selectBetween(t, tt, value, 0, value, len(value))
		if _, faded := paintedGlyphs(tt); faded < 2 {
			t.Errorf("numeric %v: content transition stopped drawing faded glyphs", numeric)
		}
		backgroundAt, selections := -1, 0
		for i, op := range tt.h.last.Ops {
			if op.Kind == scene.OpFill && op.Color == background.scene() {
				backgroundAt = i
			}
			if op.Kind != scene.OpFill || op.Color != highlight.scene() {
				continue
			}
			selections++
			if backgroundAt < 0 || backgroundAt >= i {
				t.Errorf("numeric %v: selection precedes the text background", numeric)
			}
			if i+1 >= len(tt.h.last.Ops) || tt.h.last.Ops[i+1].Kind != scene.OpGlyphs {
				t.Errorf("numeric %v: selection is not below its glyphs", numeric)
			}
		}
		if selections == 0 {
			t.Errorf("numeric %v: transition lost the selection", numeric)
		}
		tt.rt.close()
	}
}

func TestReaderCandidateRestore(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		t.Run(fmt.Sprint(reverse), func(t *testing.T) {
			hidden, save, request := false, false, false
			var snap SelectionSnapshot
			var ticket SelectionRestore
			var status RestoreStatus
			var selected []SelectedText
			tt := NewTester(func(c *Context) {
				root := Column(c).Selectable()
				root.Children(func() {
					c.Key("retained")
					Column(c).Hidden(hidden).Children(func() { Text(c, "中文🙂 alpha"); Text(c, "second text") })
				})
				if save {
					var ok bool
					snap, ok = SnapshotSelection(root)
					if !ok {
						t.Error("snapshot missing")
					}
					save = false
				}
				if request {
					var err error
					ticket, err = RestoreSelection(root, snap)
					if err != nil {
						t.Error(err)
					}
					request = false
				}
				status = SelectionRestoreStatus(root, ticket)
				selected = root.SelectedTexts()
			}, 500, 250)
			if reverse {
				selectBetween(t, tt, "second text", 8, "中文🙂 alpha", 1)
			} else {
				selectBetween(t, tt, "中文🙂 alpha", 1, "second text", 8)
			}
			tt.SetClipboard("")
			tt.Command("copy")
			want := tt.Clipboard()
			if want == "" {
				t.Fatal("empty initial copy")
			}
			save = true
			tt.Frame()
			original := snap
			hidden = true
			tt.Frame()
			request = true
			tt.Frame()
			if status != RestorePending {
				t.Fatalf("hidden status %v", status)
			}
			hidden = false
			tt.Frame()
			tt.Frame()
			if status != RestoreApplied {
				t.Fatalf("visible status %v", status)
			}
			tt.SetClipboard("")
			tt.Command("copy")
			if tt.Clipboard() != want {
				t.Fatalf("restored copy %q want %q", tt.Clipboard(), want)
			}
			save = true
			tt.Frame()
			if snap.anchor != original.anchor || snap.caret != original.caret {
				t.Fatal("direction lost")
			}
			if len(selected) != 2 {
				t.Fatalf("parts %v", selected)
			}
			// New pointer gesture wins over an old saved request.
			tt.ClickAt(3, 10)
			snap = original
			request = true
			tt.Frame()
			tt.Frame()
			if status != RestoreCanceled {
				t.Fatalf("new gesture status %v", status)
			}
			// Same key in another engine must not accept the snapshot.
			NewTester(func(c *Context) {
				root := Column(c).Selectable().Children(func() { Text(c, "中文🙂 alpha"); Text(c, "second text") })
				if _, err := RestoreSelection(root, original); err == nil {
					t.Error("cross-window snapshot accepted")
				}
			}, 500, 250)
		})
	}
}

func TestReaderCandidateRestoreGuards(t *testing.T) {
	for _, mode := range []string{"changed", "removed", "disabled", "canceled"} {
		t.Run(mode, func(t *testing.T) {
			text := "guard text"
			hidden, disabled, removed, save, restore, cancel := false, false, false, false, false, false
			var snap SelectionSnapshot
			var ticket SelectionRestore
			var status RestoreStatus
			tt := NewTester(func(c *Context) {
				root := Column(c).Selectable()
				root.Children(func() {
					c.Key("text")
					Column(c).Hidden(hidden).Disabled(disabled).Children(func() {
						if !removed {
							Text(c, text)
						}
					})
				})
				if save {
					snap, _ = SnapshotSelection(root)
					save = false
				}
				if restore {
					var err error
					ticket, err = RestoreSelection(root, snap)
					if err != nil {
						t.Error(err)
					}
					restore = false
				}
				if cancel {
					CancelSelectionRestore(root, ticket)
					cancel = false
				}
				status = SelectionRestoreStatus(root, ticket)
			}, 300, 100)
			selectBetween(t, tt, text, 0, text, 5)
			save = true
			tt.Frame()
			hidden = true
			tt.Frame()
			restore = true
			tt.Frame()
			switch mode {
			case "changed":
				text = "other text"
			case "removed":
				removed = true
			case "disabled":
				disabled = true
			case "canceled":
				cancel = true
			}
			tt.Frame()
			hidden = false
			tt.Frame()
			tt.Frame()
			want := RestoreInvalid
			if mode == "canceled" {
				want = RestoreCanceled
			}
			if status != want {
				t.Fatalf("status=%v want=%v", status, want)
			}
		})
	}
}

func TestReaderCandidateGeometry(t *testing.T) {
	var rects []Rect
	var err error
	inline := false
	tt := NewTester(func(c *Context) {
		root := Column(c).Selectable().Size(160, 60).Clip().Translate(20, 15)
		var p Element
		root.Children(func() {
			p = RichText(c, Span{Text: "first "})
			p.Children(func() {
				part := Text(c, "second")
				if inline {
					part.Translate(4, 0)
				}
			})
		})
		rects, err = ParagraphRangeRects(root, []ParagraphRange{{ID: p.ID(), Start: 0, End: 4}})
	}, 250, 130)
	tt.Frame()
	if err != nil || len(rects) == 0 {
		t.Fatalf("geometry %v %v", rects, err)
	}
	if rects[0].X < 20 || rects[0].Y < 15 {
		t.Fatalf("lost world transform %v", rects)
	}
	inline = true
	tt.Frame()
	if err == nil {
		t.Fatal("transformed inline silently accepted")
	}
}

func TestReaderCandidateStandaloneGesture(t *testing.T) {
	hidden, save, restore := false, false, false
	value := "other editor"
	var snap SelectionSnapshot
	var ticket SelectionRestore
	var status RestoreStatus
	var input Handle
	tt := NewTester(func(c *Context) {
		Column(c).Children(func() {
			c.Key("owner")
			owner := Column(c).Selectable().Children(func() { Column(c).Hidden(hidden).Children(func() { Text(c, "reader text") }) })
			TextInput(c, &value).Bind(&input)
			if save {
				snap, _ = SnapshotSelection(owner)
				save = false
			}
			if restore {
				var err error
				ticket, err = RestoreSelection(owner, snap)
				if err != nil {
					t.Error(err)
				}
				restore = false
			}
			status = SelectionRestoreStatus(owner, ticket)
		})
	}, 400, 200)
	selectBetween(t, tt, "reader text", 0, "reader text", 6)
	save = true
	tt.Frame()
	hidden = true
	tt.Frame()
	restore = true
	tt.Frame()
	// Pointer input in an independent text editor must cancel the waiting restore.
	for _, s := range tt.rt.states {
		if s.editor != nil && s.flags&flagEditable != 0 {
			tt.ClickAt(s.x+5, s.y+s.h/2)
			break
		}
	}
	tt.Key(Cmd, KeyA)
	hidden = false
	tt.Frame()
	tt.Frame()
	if status != RestoreCanceled {
		t.Fatalf("standalone editor lost priority: %v", status)
	}
}

func TestIndependentRestoreStructure(t *testing.T) {
	for _, mode := range []string{"insert", "recreate-node", "recreate-owner", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			hidden, save, restore, changed, cancel := false, false, false, false, false
			var snap SelectionSnapshot
			var ticket SelectionRestore
			var status RestoreStatus
			tt := NewTester(func(c *Context) {
				key := "owner"
				if changed && mode == "recreate-owner" {
					key = "new-owner"
				}
				c.Key(key)
				owner := Column(c).Selectable().Children(func() {
					Column(c).Hidden(hidden).Children(func() {
						c.Key("a")
						Text(c, "alpha")
						if changed && mode == "insert" {
							c.Key("insert")
							Text(c, "inserted")
						}
						key := "b"
						if changed && mode == "recreate-node" {
							key = "new-b"
						}
						c.Key(key)
						Text(c, "bravo")
					})
				})
				if save {
					snap, _ = SnapshotSelection(owner)
					save = false
				}
				if restore {
					var err error
					ticket, err = RestoreSelection(owner, snap)
					if mode == "recreate-owner" && changed {
						if err == nil {
							t.Error("new owner accepted old snapshot")
						}
					} else if err != nil {
						t.Error(err)
					}
					restore = false
				}
				if cancel {
					CancelSelectionRestore(owner, ticket)
					cancel = false
				}
				status = SelectionRestoreStatus(owner, ticket)
			}, 400, 200)
			selectBetween(t, tt, "alpha", 1, "bravo", 4)
			save = true
			tt.Frame()
			hidden = true
			tt.Frame()
			restore = true
			tt.Frame()
			if status != RestorePending {
				t.Fatalf("pending=%v", status)
			}
			changed = true
			if mode == "cancel" {
				cancel = true
			}
			tt.Frame()
			hidden = false
			tt.Frame()
			tt.Frame()
			want := RestoreInvalid
			if mode == "cancel" {
				want = RestoreCanceled
			}
			if status != want {
				t.Fatalf("got %v want %v", status, want)
			}
			if mode == "recreate-owner" {
				restore = true
				tt.Frame()
			}
		})
	}
}

func TestIndependentEditorCommandPriority(t *testing.T) {
	for _, action := range []string{"key", "command", "type", "compose"} {
		t.Run(action, func(t *testing.T) {
			hidden, save, restore, focus := false, false, false, false
			value := "other editor"
			var input Handle
			var snap SelectionSnapshot
			var ticket SelectionRestore
			var status RestoreStatus
			tt := NewTester(func(c *Context) {
				Column(c).Children(func() {
					c.Key("owner")
					owner := Column(c).Selectable().Children(func() { Column(c).Hidden(hidden).Children(func() { Text(c, "reader text") }) })
					TextInput(c, &value).Bind(&input)
					if save {
						snap, _ = SnapshotSelection(owner)
						save = false
					}
					if restore {
						ticket, _ = RestoreSelection(owner, snap)
						restore = false
					}
					if focus {
						input.Focus(c)
						focus = false
					}
					status = SelectionRestoreStatus(owner, ticket)
				})
			}, 400, 200)
			selectBetween(t, tt, "reader text", 0, "reader text", 6)
			save = true
			tt.Frame()
			hidden = true
			tt.Frame()
			tt.Key(0, KeyTab)
			restore = true
			tt.Frame()
			tt.Frame()
			if status != RestorePending {
				t.Fatalf("not pending %v", status)
			}
			switch action {
			case "key":
				tt.Key(Cmd, KeyA)
			case "command":
				tt.Command("selectAll")
			case "type":
				tt.Type("X")
			case "compose":
				tt.Compose("中", 1)
			}
			t.Logf("after input action=%s value=%q", action, value)
			hidden = false
			tt.Frame()
			tt.Frame()
			if status != RestoreCanceled {
				t.Errorf("new editor %s lost priority: status=%v want Canceled", action, status)
			}
			tt.SetClipboard("")
			tt.Command("copy")
			t.Logf("after show clipboard=%q", tt.Clipboard())
		})
	}
}

// Native IME clients are also invoked directly by platform text services.
func TestRootNativeClientSupersedesReaderRestore(t *testing.T) {
	for _, mode := range []string{"insert", "compose"} {
		t.Run(mode, func(t *testing.T) {
			client := &primitiveClient{text: "old"}
			hidden, save, restore := false, false, false
			var snap SelectionSnapshot
			var ticket SelectionRestore
			var status RestoreStatus
			tt := NewTester(func(c *Context) {
				Column(c).Children(func() {
					c.Key("owner")
					owner := Column(c).Selectable().Children(func() { Column(c).Hidden(hidden).Children(func() { Text(c, "reader text") }) })
					c.Key("native-client")
					Box(c).Size(200, 40).HandleTextInput(client)
					if save {
						snap, _ = SnapshotSelection(owner)
						save = false
					}
					if restore {
						ticket, _ = RestoreSelection(owner, snap)
						restore = false
					}
					status = SelectionRestoreStatus(owner, ticket)
				})
			}, 400, 200)
			selectBetween(t, tt, "reader text", 0, "reader text", 6)
			save = true
			tt.Frame()
			hidden = true
			tt.Frame()
			tt.Key(0, KeyTab)
			restore = true
			tt.Frame()
			tt.Frame()
			if status != RestorePending || tt.h.ime.Client == nil {
				t.Fatalf("pending=%v/client=%v", status, tt.h.ime.Client)
			}
			if mode == "insert" {
				tt.h.ime.Client.ReplaceText(nil, "中")
			} else {
				tt.h.ime.Client.SetMarkedText(nil, "中", TextInputRange{Start: 1, End: 1})
			}
			if client.changes == 0 {
				t.Fatal("native client did not accept mutation")
			}
			hidden = false
			tt.Frame()
			tt.Frame()
			if status != RestoreCanceled {
				t.Fatalf("native %s stole focus: %v", mode, status)
			}
		})
	}
}

func TestAccessibilityTextActionSupersedesReaderRestore(t *testing.T) {
	for _, tc := range []struct {
		name   string
		action platform.AccessActionKind
		custom bool
		taken  bool
	}{
		{name: "editor-select", action: platform.AccessSelectText, taken: true},
		{name: "custom-select", action: platform.AccessSelectText, custom: true, taken: true},
		{name: "custom-declines-select", action: platform.AccessSelectText, custom: true},
		{name: "editor-replace", action: platform.AccessSetValue, taken: true},
		{name: "editor-insert", action: platform.AccessInsertText, taken: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hidden := false
			value := "other editor"
			snapshot, restore := false, false
			var saved SelectionSnapshot
			var ticket SelectionRestore
			var status RestoreStatus
			var target uint64
			var seen InputEvent
			tt := NewTester(func(c *Context) {
				Column(c).Children(func() {
					owner := Column(c.Key("reader")).Selectable().Children(func() {
						Column(c).Hidden(hidden).Children(func() { Text(c, "reader text") })
					})
					if tc.custom {
						target = Box(c).Size(200, 40).Focusable().Role(RoleTextField).HandleInput(func(ev InputEvent) bool {
							if ev.Kind != InputSelect {
								return false
							}
							seen = ev
							return tc.taken
						}).ID()
					} else {
						target = TextInput(c, &value).ID()
					}
					if snapshot {
						var ok bool
						saved, ok = SnapshotSelection(owner)
						if !ok {
							t.Error("reader selection was not captured")
						}
						snapshot = false
					}
					if restore {
						var err error
						ticket, err = RestoreSelection(owner, saved)
						if err != nil {
							t.Error(err)
						}
						restore = false
					}
					status = SelectionRestoreStatus(owner, ticket)
				})
			}, 400, 200)
			selectBetween(t, tt, "reader text", 0, "reader text", 6)
			snapshot = true
			tt.Frame()
			hidden = true
			tt.Frame()
			tt.send(platform.SurfaceEvent{Kind: platform.AccessibilityOn})
			tt.send(platform.SurfaceEvent{Kind: platform.AccessAction, ID: target, Action: platform.AccessFocus})
			restore = true
			tt.Frame()
			tt.Frame()
			if status != RestorePending || tt.h.access.Focus != target {
				t.Fatalf("expected pending restore and focus in other editor, got %v / %d", status, tt.h.access.Focus)
			}
			tt.send(platform.SurfaceEvent{Kind: platform.AccessAction, ID: target, Action: tc.action, From: 1, To: 5, Text: "new"})
			hidden = false
			tt.Frame()
			tt.Frame()
			want := RestoreApplied
			if tc.taken {
				want = RestoreCanceled
			}
			if status != want {
				t.Fatalf("restore after accessibility action = %v, want %v", status, want)
			}
			if tc.taken && tt.h.access.Focus != target {
				t.Fatal("old reader selection stole the editor's focus")
			}
			if tc.custom {
				if seen.Kind != InputSelect || seen.Start != 1 || seen.End != 5 {
					t.Fatalf("custom editor received %+v", seen)
				}
			} else if tc.action == platform.AccessSelectText {
				field := accessNode(t, tt.h.access, platform.RoleTextField, "")
				if field.SelStart != 1 || field.SelEnd != 5 {
					t.Fatalf("editor selection = [%d, %d]", field.SelStart, field.SelEnd)
				}
			} else if !strings.Contains(value, "new") {
				t.Fatalf("editor did not accept the change: %q", value)
			}
		})
	}
}

func TestLargeReaderRestoreWaitsForHiddenMiddleParagraph(t *testing.T) {
	const paragraphs = 2048
	hidden, snapshot, restore := false, false, false
	var saved SelectionSnapshot
	var ticket SelectionRestore
	var status RestoreStatus
	tt := NewTester(func(c *Context) {
		owner := Column(c).Selectable().Children(func() {
			for i := range paragraphs {
				row := Column(c.Key(i)).Hidden(hidden && i == paragraphs/2)
				row.Children(func() { Text(c, fmt.Sprint("Paragraph ", i)) })
			}
		})
		if snapshot {
			saved, _ = SnapshotSelection(owner)
			snapshot = false
		}
		if restore {
			var err error
			ticket, err = RestoreSelection(owner, saved)
			if err != nil {
				t.Error(err)
			}
			restore = false
		}
		status = SelectionRestoreStatus(owner, ticket)
	}, 400, 200)
	selectBetween(t, tt, "Paragraph 0", 0, "Paragraph 0", 6)
	tt.Key(Cmd, KeyA)
	snapshot = true
	tt.Frame()
	if len(saved.guards) != paragraphs {
		t.Fatalf("snapshot guards = %d, want %d", len(saved.guards), paragraphs)
	}
	hidden, restore = true, true
	tt.Frame()
	tt.Frame()
	if status != RestorePending {
		t.Fatalf("restore with a hidden middle paragraph = %v", status)
	}
	hidden = false
	tt.Frame()
	tt.Frame()
	if status != RestoreApplied {
		t.Fatalf("restore after the middle paragraph returned = %v", status)
	}
	tt.Command("copy")
	if copied := tt.Clipboard(); !strings.HasPrefix(copied, "Paragraph 0\n") || !strings.HasSuffix(copied, fmt.Sprint("Paragraph ", paragraphs-1)) {
		t.Fatalf("restored copy has %d bytes and lost a boundary", len(copied))
	}
}

func BenchmarkReaderRestoreVisibility(b *testing.B) {
	for _, count := range []int{128, 1024, 4096} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			const scope = 1
			saved := SelectionSnapshot{
				scope:  scope,
				born:   1,
				anchor: textPoint{id: 2},
				caret:  textPoint{id: uint64(count + 1)},
				guards: make([]selectionGuard, 0, count),
			}
			rt := engine{frame: 1, states: make(map[uint64]*state, count), readerRestorePending: true}
			text := &editor{source: "A paragraph"}
			digest := sha256.Sum256([]byte(text.source))
			for i := range count {
				id := uint64(i + 2)
				s := &state{id: id, born: 1, seen: 1, textScope: scope, editor: text}
				rt.states[id] = s
				saved.guards = append(saved.guards, selectionGuard{id, s.born, digest})
				// Leave one guarded paragraph hidden so the request waits.
				if i < count-1 {
					rt.texts = append(rt.texts, s)
				}
			}
			request := &selectionRestoreState{saved: saved, status: RestorePending}
			owner := &node{
				flags: flagSelectable,
				st:    &state{born: 1, locals: map[any]any{selectionRestoreKey{}: request}},
			}
			b.ReportAllocs()
			for b.Loop() {
				rt.applySelectionRestores(owner)
			}
			if request.status != RestorePending {
				b.Fatalf("restore status = %v", request.status)
			}
		})
	}
}
