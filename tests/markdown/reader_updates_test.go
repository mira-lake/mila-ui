package markdown_test

import (
	"fmt"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFlowMenuOutsideSelection(t *testing.T) {
	src := ui.NewSignal(flowSample(60))
	tt, _ := flowReader(t, src, markdown.ReaderOptions{HideHeader: true, Flow: &markdown.FlowLayout{}})
	r, _ := tt.Find("Section 001")
	tt.ClickCount(ui.Point{X: r.X + 4, Y: r.Center().Y}, 2)
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() == "" {
		t.Fatal("no selection")
	}
	p, ok := tt.Find("Entry 001")
	if !ok {
		t.Fatal("missing target")
	}
	tt.RightClickAt(p.Center())
	if err := tt.ChooseMenuItem("Copy as Markdown"); err != nil || tt.Clipboard() != src.Peek() {
		t.Errorf("menu copy %v: %d bytes", err, len(tt.Clipboard()))
	}
}

func TestFlowLeadingAnchors(t *testing.T) {
	src := ui.NewSignal(strings.Repeat("<a id=\"top\"></a>\n\n", 12) + flowSample(60))
	tt, _ := flowReader(t, src, markdown.ReaderOptions{HideHeader: true, Flow: &markdown.FlowLayout{}})
	if r, ok := tt.Find("Section 001"); !ok || r.Y > 100 {
		t.Fatalf("first heading %v at %v", ok, r)
	}
}

func TestHeaderStaysMounted(t *testing.T) {
	dis, stream := ui.NewSignal(false), ui.NewSignal(false)
	title := ui.NewSignal("test")
	mounts := 0
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			markdown.Reader(nil, "first", markdown.ReaderOptions{Find: true}).Disabled(dis.Get)
			markdown.Reader(nil, "second", markdown.ReaderOptions{Title: title.Get, Find: true, Streaming: stream.Get, Actions: func() { mounts++; ui.Button("action") }}).Disabled(dis.Get)
		})
	})
	h.SettleFrames(3)
	before, _ := h.Find("first")
	dis.Set(true)
	h.SettleFrames(3)
	if after, _ := h.Find("first"); after.Y != before.Y {
		t.Errorf("disabled moved body %v to %v", before, after)
	}
	dis.Set(false)
	h.SettleFrames(2)
	stream.Set(true)
	h.SettleFrames(2)
	title.Set("")
	h.SettleFrames(2)
	if mounts != 1 {
		t.Errorf("%d mounts", mounts)
	}
}

func TestFindRevealsNewLayout(t *testing.T) {
	for _, step := range []string{"replace", "initial", "wide"} {
		t.Run(step, func(t *testing.T) {
			var st markdown.State
			doc := strings.Repeat("paragraph\n\n", 40) + "needle"
			src := ui.NewSignal("intro")
			if step == "initial" {
				src.Set(doc)
				st.SetFindOpen(true)
				st.SetFindQuery("needle")
			}
			if step == "wide" {
				src.Set("~~~\n" + strings.Repeat("row\n", 90) + strings.Repeat("x", 200) + "needle\n~~~")
				st.SetWrapCode(false)
			}
			h := testkit.New(t, func() { markdown.Reader(&st, src, markdown.ReaderOptions{Find: true, Height: 150}) }, testkit.WithSize(400, 300))
			h.SettleFrames(4)
			if step != "initial" {
				st.SetFindOpen(true)
				st.SetFindQuery("needle")
				h.SettleFrames(3)
			}
			if step == "replace" {
				src.Set(doc)
			}
			h.SettleFrames(6)
			if st.FindCount() != 1 || st.Scroll().Y() < 500 {
				t.Errorf("matches %d y %g", st.FindCount(), st.Scroll().Y())
			}
		})
	}
}

func TestFindLeavesExternalFocus(t *testing.T) {
	var st markdown.State
	stream := ui.NewSignal(false)
	var field *ui.TextInputElement
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			field = ui.TextInput(ui.NewSignal(""))
			markdown.Reader(&st, "hello", markdown.ReaderOptions{Find: true, Height: 160, Streaming: stream.Get})
		})
	})
	h.Frame()
	st.SetFindOpen(true)
	h.SettleFrames(3)
	field.Focus()
	h.Frame()
	if !field.Focused() {
		t.Fatal("no focus")
	}
	stream.Set(true)
	h.SettleFrames(2)
	if !field.Focused() {
		t.Error("reader stole focus")
	}
}

func TestReadingFamilyUpdate(t *testing.T) {
	var st markdown.State
	opts := ui.NewSignal(theme.AppearanceOptions{Typography: theme.TypographyOptions{ReadingFont: "Georgia"}})
	h := testkit.New(t, func() { theme.AdoptOptions(opts); markdown.Reader(&st, "hello", markdown.ReaderOptions{}) }, testkit.WithoutTheme())
	h.Frame()
	o := opts.Peek()
	o.Typography.ReadingFont = "Inter"
	opts.Set(o)
	h.SettleFrames(3)
	if !strings.HasPrefix(st.Native.Theme.Font, "Inter") {
		t.Error(st.Native.Theme.Font)
	}
}

func TestRailStaysOffscreen(t *testing.T) {
	var st markdown.State
	src := ui.NewSignal("first")
	outer := ui.NewScrollState()
	h := testkit.New(t, func() {
		ui.ScrollView().TrackScroll(outer).Style(s.Height(250), s.Width(s.Fill)).Children(func() {
			markdown.Reader(&st, src, markdown.ReaderOptions{FocusRail: true, Height: 180})
			ui.Text("below").Style(s.Height(1000))
		})
	}, testkit.WithSize(500, 300))
	h.SettleFrames(4)
	if _, ok := st.FocusRailBlock(); !ok {
		t.Fatal("rail inactive")
	}
	outer.ScrollTo(0, 700)
	h.SettleFrames(4)
	if _, ok := st.FocusRailBlock(); ok {
		t.Fatal("reader still visible")
	}
	src.Set("first\n\nsecond")
	h.SettleFrames(4)
	if _, ok := st.FocusRailBlock(); ok {
		t.Error("offscreen rail reactivated")
	}
	outer.ScrollTo(0, 0)
	h.SettleFrames(4)
	if _, ok := st.FocusRailBlock(); !ok {
		t.Error("rail failed to resume")
	}
}

func TestFindSupersedesHeadingJump(t *testing.T) {
	var st markdown.State
	h := testkit.New(t, func() {
		markdown.Reader(&st, "intro\n\n"+strings.Repeat("text\n\n", 40)+"# Bottom", markdown.ReaderOptions{Find: true, Height: 160, TrackHeadings: true})
	}, testkit.WithReduceMotion(true))
	h.Frame()
	st.SetFindOpen(true)
	h.SettleFrames(4)
	if len(st.Headings()) != 1 || !st.ScrollToHeading(st.Headings()[0].ID, 0) {
		t.Fatal("jump unavailable")
	}
	st.SetFindQuery("intro")
	h.SettleFrames(5)
	if st.NavigationHeading() != "" || st.Scroll().Y() > 10 {
		t.Error(st.NavigationHeading(), st.Scroll().Y())
	}
}

func TestTaskGuard(t *testing.T) {
	var st markdown.State
	calls := 0
	st.Native.OnTask = func(int, bool) { calls++ }
	dis := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Disabled(dis.Get).Children(func() { markdown.Reader(&st, "- [ ] task\n", markdown.ReaderOptions{}) })
	})
	h.SettleFrames(3)
	p := h.MustAccessByRole(ui.RoleCheckBox, "task").Bounds.Center()
	h.ClickAt(p)
	if calls != 1 {
		t.Fatal("task not clickable")
	}
	h.Press(p, 0)
	dis.Set(true)
	h.Release(p)
	if calls != 1 {
		t.Error("disabled task")
	}
	dis.Set(false)
	h.Frame()
	st.Reset()
	before := calls
	h.ClickAt(p)
	if calls != before {
		t.Error("detached task")
	}
}

func TestFindAndOutlineVisibleText(t *testing.T) {
	var st markdown.State
	h := testkit.New(t, func() {
		markdown.Reader(&st, "# A <b>bold</b> B[^note]\n\nleft<a id=\"internal\"></a>right\n\n[^note]: test", markdown.ReaderOptions{Find: true, Height: 160, TrackHeadings: true})
	})
	h.Frame()
	st.SetFindOpen(true)
	st.SetFindQuery("leftright")
	h.SettleFrames(4)
	if st.FindCount() != 1 {
		t.Error("anchor split visible text")
	}
	if len(st.Headings()) != 1 || st.Headings()[0].Label != "A bold B[1]" {
		t.Error(st.Headings())
	}
}

func TestFlowMiddleSelection(t *testing.T) {
	for _, mode := range []string{"key", "menu", "popup", "command"} {
		t.Run(mode, func(t *testing.T) {
			tt, scroll := flowReader(t, ui.NewSignal(flowSample(60)), markdown.ReaderOptions{HideHeader: true, Flow: &markdown.FlowLayout{}})
			r, _ := tt.Find("Section 001")
			tt.ClickAt(r.Center())
			switch mode {
			case "key":
				tt.Key(ui.Cmd, ui.KeyA)
			case "menu", "popup":
				tt.SetSystemMenus(mode == "menu")
				tt.RightClickAt(r.Center())
				for range 3 {
					tt.Frame()
				}
				if mode == "popup" {
					if err := tt.Click("Select All"); err != nil {
						t.Fatal(err)
					}
				} else if err := tt.ChooseMenuItem("Select All"); err != nil {
					t.Fatal(err)
				}
			case "command":
				if !tt.Command("selectAll") {
					t.Fatal("command not handled")
				}
			}
			tt.Key(ui.Cmd, ui.KeyC)
			if !strings.Contains(tt.Clipboard(), "Entry 030") {
				t.Fatal("copy omitted the middle section")
			}
			tt.Frame()
			scroll.ScrollTo(0, scroll.MaxY()/2)
			for range 4 {
				tt.Frame()
			}
			before := append([]byte(nil), tt.Image().Pix...)
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Frame()
			after := tt.Image().Pix
			changed := 0
			for i, v := range before {
				if v != after[i] {
					changed++
				}
			}
			if changed > 5000 {
				t.Errorf("selecting twice changed %d channel values", changed)
			}
		})
	}
}

func TestInactiveHeaderKey(t *testing.T) {
	var st markdown.State
	h := testkit.New(t, func() { markdown.Reader(&st, "text", markdown.ReaderOptions{Controls: true}) })
	h.SetLocale("en")
	h.Frame()
	if err := h.Focus("Wrap code lines"); err != nil {
		t.Fatal(err)
	}
	h.SetWindowHidden(true)
	h.Frame()
	h.Key(0, ui.KeyEnter)
	if st.WrapCode() {
		t.Error("hidden reader activated wrap")
	}
}

func TestFindOverlayPreservesGlyphs(t *testing.T) {
	for _, doc := range []string{"~~~\nNEEDLE\n~~~", "| item | value |\n| --- | --- |\n| NEEDLE | found |"} {
		var st markdown.State
		h := testkit.New(t, func() {
			markdown.Reader(&st, doc, markdown.ReaderOptions{Find: true, Height: 200})
		}, testkit.WithSize(480, 360), testkit.WithMode(theme.AppearanceBlack))
		h.Frame()
		st.SetFindOpen(true)
		h.SettleFrames(3)
		r := h.MustFind("NEEDLE")
		before := testkit.CloneRGBA(h.Image())
		st.SetFindQuery("NEEDLE")
		h.SettleFrames(3)
		after := h.Image()
		ink, left := 0, 0
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				if before.RGBAAt(x, y).G > 100 {
					ink++
					if after.RGBAAt(x, y).G > 100 {
						left++
					}
				}
			}
		}
		if ink == 0 || left < ink/2 || countDiffPixels(before, after, r) == 0 {
			t.Errorf("%q retained %d of %d glyph pixels", doc, left, ink)
		}
		h.Close()
	}
}

func TestFindButtonFocus(t *testing.T) {
	h := testkit.New(t, func() { markdown.Reader(nil, "text", markdown.ReaderOptions{Find: true, Controls: true}) })
	h.SetLocale("en")
	h.Frame()
	const label = "Find in document"
	if err := h.Focus(label); err != nil {
		t.Fatal(err)
	}
	h.SetWindowHidden(true)
	h.Frame()
	h.SetWindowHidden(false)
	h.SettleFrames(2)
	if !h.Focused(label) {
		t.Error("find lost focus")
	}
}

func TestFindMathPlacement(t *testing.T) {
	var st markdown.State
	h := testkit.New(t, func() { markdown.Reader(&st, "$$\nx + y\n$$", markdown.ReaderOptions{Find: true, Height: 180}) }, testkit.WithSize(440, 320))
	h.Frame()
	st.SetFindOpen(true)
	h.SettleFrames(4)
	r := h.MustFind("x + y")
	before := testkit.CloneRGBA(h.Image())
	st.SetFindQuery("x + y")
	h.SettleFrames(4)
	if st.FindCount() != 1 || countDiffPixels(before, h.Image(), r) < 10 {
		t.Errorf("formula %v missing highlight, %d results", r, st.FindCount())
	}
}

func TestFlowSelectAllAfterCorrection(t *testing.T) {
	for _, system := range []bool{true, false} {
		t.Run(fmt.Sprintf("system=%v", system), func(t *testing.T) {
			prefix := flowSample(6)
			src := prefix + strings.ReplaceAll(strings.TrimPrefix(flowSample(90), prefix), "check(", "more()\nextra()\ncheck(")
			tt, scroll := flowReader(t, ui.NewSignal(src), markdown.ReaderOptions{HideHeader: true, Flow: &markdown.FlowLayout{}})
			tt.SetSystemMenus(system)
			scroll.ScrollTo(0, scroll.MaxY()/2)
			for range 6 {
				tt.Frame()
			}
			var hit ui.Rect
			for i := 30; i < 60; i++ {
				if r, ok := tt.Find(fmt.Sprintf("Section %03d", i)); ok && r.Y > 0 && r.Y+r.H < 620 {
					hit = r
					break
				}
			}
			if hit.W == 0 {
				t.Fatal("no heading in middle")
			}
			start := scroll.Y()
			tt.RightClickAt(hit.Center())
			for range 8 {
				tt.Frame()
			}
			if scroll.Y() == start {
				t.Fatal("did not correct height")
			}
			var err error
			if system {
				err = tt.ChooseMenuItem("Select All")
			} else {
				err = tt.Click("Select All")
			}
			if err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Cmd, ui.KeyC)
			for i := 1; i <= 90; i++ {
				if !strings.Contains(tt.Clipboard(), fmt.Sprintf("Entry %03d", i)) {
					t.Errorf("missing entry %d", i)
					break
				}
			}
			scroll.ScrollTo(0, scroll.MaxY()/4)
			for range 4 {
				tt.Frame()
			}
			before := testkit.CloneRGBA(tt.Image())
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Frame()
			if n := countDiffPixels(before, tt.Image(), ui.Rect{W: 700, H: 600}); n > 1000 {
				t.Errorf("second selection changed %d pixels", n)
			}
		})
	}
}

func TestTaskSourceLineAfterSoftBreaks(t *testing.T) {
	for _, eol := range []string{"\n", "\r\n", "\r"} {
		t.Run(fmt.Sprintf("%q", eol), func(t *testing.T) {
			var st markdown.State
			var line int
			st.Native.OnTask = func(n int, checked bool) {
				if checked {
					line = n
				}
			}
			src := ui.NewSignal(strings.Join([]string{"中文", "段落", "", "- [ ] first", "- [ ] second"}, eol))
			h := testkit.New(t, func() { markdown.Reader(&st, src, markdown.ReaderOptions{}) })
			for _, want := range []int{5, 4} {
				h.SettleFrames(3)
				line = 0
				h.ClickAt(h.MustAccessByRole(ui.RoleCheckBox, "second").Bounds.Center())
				if line != want {
					t.Errorf("task line = %d, want %d", line, want)
				}
				src.Set(strings.Replace(src.Peek(), eol, "", 1))
			}
		})
	}
}

func TestTaskReleaseAfterDocumentChange(t *testing.T) {
	var st markdown.State
	src := ui.NewSignal("- [ ] first\n")
	calls := 0
	st.Native.OnTask = func(int, bool) { calls++ }
	h := testkit.New(t, func() { markdown.Reader(&st, src, markdown.ReaderOptions{}) })
	h.SettleFrames(3)
	p := h.MustAccessByRole(ui.RoleCheckBox, "first").Bounds.Center()
	h.Press(p, 0)
	src.Set("- [ ] other\n")
	h.SettleFrames(2)
	h.Release(p)
	if calls != 0 {
		t.Error("release toggled a task in another document")
	}
	h.ClickAt(h.MustAccessByRole(ui.RoleCheckBox, "other").Bounds.Center())
	if calls != 1 {
		t.Errorf("fresh click: %d task callbacks", calls)
	}
}

func TestClosingFindReturnsFocusToReader(t *testing.T) {
	var st markdown.State
	h := testkit.New(t, func() { markdown.Reader(&st, "hello", markdown.ReaderOptions{Find: true, Height: 160}) })
	h.SetLocale("en")
	h.Frame()
	st.SetFindOpen(true)
	h.SettleFrames(3)
	if !h.Focused("Find text") {
		t.Fatal("missing find focus")
	}
	st.SetFindOpen(false)
	h.SettleFrames(3)
	if !st.View().FocusWithin() {
		t.Error("closing find lost focus")
	}
}

func TestReaderLocalLinkStaysInDocument(t *testing.T) {
	for _, unmount := range []bool{false, true} {
		t.Run(fmt.Sprint("unmount=", unmount), func(t *testing.T) {
			var st markdown.State
			src := ui.NewSignal("[Jump](#target)\n")
			show := ui.NewSignal(true)
			clicked := false
			st.Native.OnLink = func(string) bool {
				clicked = true
				if unmount {
					show.Set(false)
					ui.Flush()
				}
				return false
			}
			st.Native.AnchorBlock = func(_ *parser.Document, name string) int {
				if st.View() == nil {
					t.Error("anchor lookup after unmount")
				}
				return -1
			}
			h := testkit.New(t, func() { ui.Show(show.Get, func() { markdown.Reader(&st, src, markdown.ReaderOptions{Height: 180}) }) })
			h.SettleFrames(3)
			link := h.MustFind("Jump")
			h.ClickAt(ui.Point{X: link.X + 4, Y: link.Center().Y})
			if !clicked {
				t.Fatal("link did not activate")
			}
			if !unmount {
				src.Set(strings.Repeat("Paragraph\n\n", 40) + "## Target\n")
				h.SettleFrames(5)
				if y := st.Scroll().Y(); y > 0 {
					t.Errorf("replacement scrolled to %v", y)
				}
			}
		})
	}
}

func TestReaderNestedAnchorRequest(t *testing.T) {
	var st markdown.State
	src := ui.NewSignal(strings.Repeat("Paragraph\n\n", 40))
	st.Native.AnchorBlock = func(_ *parser.Document, name string) int {
		if name == "first" {
			st.ScrollToAnchor("second")
		}
		return -1
	}
	h := testkit.New(t, func() {
		markdown.Reader(&st, src, markdown.ReaderOptions{Streaming: func() bool { return true }, Height: 180})
	}, testkit.WithReduceMotion(true))
	h.SettleFrames(4)
	st.ScrollToAnchor("first")
	src.Set(src.Peek() + "## Second\n" + strings.Repeat("after\n\n", 40) + "## First\n")
	h.SettleFrames(6)
	if y := st.Scroll().Y(); y <= 0 || y >= st.Scroll().MaxY()*0.8 {
		t.Errorf("nested request was lost: %v of %v", y, st.Scroll().MaxY())
	}
}

func TestTaskReleaseDuringStreaming(t *testing.T) {
	for _, mode := range []string{"pointer", "space"} {
		t.Run(mode, func(t *testing.T) {
			var st markdown.State
			src := ui.NewSignal("intro\n\n- [ ] first\n\n")
			calls := 0
			st.Native.OnTask = func(int, bool) { calls++ }
			h := testkit.New(t, func() {
				markdown.Reader(&st, src, markdown.ReaderOptions{Streaming: func() bool { return true }})
			}, testkit.WithReduceMotion(true))
			h.SettleFrames(3)
			for _, text := range []string{src.Peek() + "more", "other\n\n- [ ] first\n\nmore"} {
				p := h.MustAccessByRole(ui.RoleCheckBox, "first").Bounds.Center()
				if mode == "pointer" {
					h.Press(p, 0)
				} else {
					if err := h.Focus("first"); err != nil {
						t.Fatal(err)
					}
					h.KeyPress(0, ui.KeySpace)
				}
				src.Set(text)
				h.SettleFrames(2)
				if mode == "pointer" {
					h.Release(p)
				} else {
					h.KeyRelease(0, ui.KeySpace)
				}
				if calls != 1 {
					t.Fatalf("after %q: got %d callbacks, want one for the append only", text, calls)
				}
			}
		})
	}
}
