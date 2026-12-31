package markdown_test

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	markdownui "github.com/mira-lake/mila-ui/ui/markdown"
)

func TestMarkdownReaderScrollbarClearsFencedCodeBlock(t *testing.T) {
	source := "# Section\n\n```go\npackage main\n\nfunc main() {\n\tprintln(\"hello\")\n}\n```\n\n" +
		strings.Repeat("Paragraph body text to force vertical scrolling inside the viewport.\n\n", 12)
	var state markdownui.State
	h := testkit.New(t, func() {
		markdownui.Reader(&state, source, markdownui.ReaderOptions{
			Height:     220,
			CopyCode:   true,
			HideHeader: true,
		})
	}, testkit.WithSize(480, 300))
	h.SetLocale("en")
	h.Frame()
	h.Frame()

	fence := h.MustAccessByRole(ui.RoleGroup, "Code, go")
	if rightGap := 480 - (fence.Bounds.X + fence.Bounds.W); rightGap < 12 {
		t.Fatalf("fenced code block right edge overlaps scrollbar gutter: bounds=%+v rightGap=%.1f", fence.Bounds, rightGap)
	}
}

func TestMarkdownReaderWideTableWrapsAndPreservesNativeContracts(t *testing.T) {
	source := "# Details\n\n" +
		"| Document Title | Effective Version Details |\n" +
		"| --- | --- |\n" +
		"| [Consumer Terms](https://example.com/consumer) | See `#details` and `RenderTable` for the complete regional agreement verification notes |\n" +
		"| [Jump Section](#details) | 2025-06-17 effective; standard commercial addendum text |\n"

	var state markdownui.State
	var clicked []string
	state.Native.OnLink = func(dest string) bool {
		clicked = append(clicked, dest)
		return true
	}
	state.Native.CodeLink = func(code string) (string, bool) {
		if code == "RenderTable" {
			return "symbol://RenderTable", true
		}
		return "", false
	}
	const containerW = 420
	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(containerW)).Children(func() {
				markdownui.Reader(&state, source, markdownui.ReaderOptions{
					Height:     360,
					BodySize:   16,
					HideHeader: true,
				})
			})
		})
	}, testkit.WithSize(840, 420), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	h.Frame()
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("wide table reader kept requesting frames after converging")
	}

	tbl := h.MustAccessByRole(ui.RoleTable, "")
	if tbl.Bounds.X+tbl.Bounds.W > containerW-10 {
		t.Fatalf("wide Markdown table overflowed reading width: bounds=%+v containerW=%d maxCol=%v",
			tbl.Bounds, containerW, state.Native.Theme.TableMaxColumn)
	}
	if tbl.Bounds.H < 90 {
		t.Fatalf("expected wide cell content to wrap across multiple lines, got table bounds=%+v", tbl.Bounds)
	}

	for _, linkText := range []string{"Consumer Terms", "Jump Section", "RenderTable"} {
		lnk := h.MustAccessByRole(ui.RoleLink, linkText)
		h.ClickAt(ui.Point{X: lnk.Bounds.X + lnk.Bounds.W/2, Y: lnk.Bounds.Y + lnk.Bounds.H/2})
	}
	wantLinks := []string{"https://example.com/consumer", "#details", "symbol://RenderTable"}
	if len(clicked) != len(wantLinks) {
		t.Fatalf("native table link callbacks = %v, want %v", clicked, wantLinks)
	}
	for i, want := range wantLinks {
		if clicked[i] != want {
			t.Fatalf("link[%d] = %q, want %q (all=%v)", i, clicked[i], want, clicked)
		}
	}

	// Native Copy-as-Markdown source mapping inside wrapped table cell.
	from := h.MustAccessByRole(ui.RoleLink, "Consumer Terms").Bounds
	h.Press(ui.Point{X: from.X + 1, Y: from.Y + 4}, 0)
	h.MoveTo(ui.Point{X: from.X + from.W - 1, Y: from.Y + from.H - 4})
	h.Release(ui.Point{X: from.X + from.W - 1, Y: from.Y + from.H - 4})
	h.Key(ui.Cmd|ui.Shift, ui.KeyC)
	if got := h.Clipboard(); !strings.Contains(got, "[Consumer Terms](https://example.com/consumer)") {
		t.Fatalf("Copy as Markdown lost native source mapping inside wide table: got %q", got)
	}
}

func TestMarkdownReaderHiddenAndZeroWidthHostsNeverSpin(t *testing.T) {
	source := "| Column A | Column B |\n| --- | --- |\n| Long cell value alpha | Long cell value beta |\n"

	t.Run("InitiallyHidden", func(t *testing.T) {
		var state markdownui.State
		h := testkit.New(t, func() {
			ui.Column().Hidden(true).Style(s.Width(s.Fill)).Children(func() {
				markdownui.Reader(&state, source, markdownui.ReaderOptions{
					Height:     240,
					HideHeader: true,
				})
			})
		}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()
		if h.FrameRequested() || h.Timers() != 0 {
			t.Fatalf("initially hidden table reader left work: frameReq=%v timers=%d", h.FrameRequested(), h.Timers())
		}
		h.AssertBudget("hidden-idle", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
			h.Advance(250 * time.Millisecond)
		})
	})

	t.Run("PersistentZeroWidth", func(t *testing.T) {
		var state markdownui.State
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(0), s.Height(240)).Children(func() {
				markdownui.Reader(&state, source, markdownui.ReaderOptions{
					Height:     240,
					HideHeader: true,
				})
			})
		}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()
		if h.FrameRequested() || h.Timers() != 0 {
			t.Fatalf("zero-width table reader left work: frameReq=%v timers=%d", h.FrameRequested(), h.Timers())
		}
		h.AssertBudget("zero-width-idle", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
			h.Advance(250 * time.Millisecond)
		})
	})
}

func TestReaderRevealsHorizontalSelection(t *testing.T) {
	for _, table := range []bool{false, true} {
		var st markdownui.State
		first := strings.Repeat("value", 18)
		last := first
		src := "~~~\n" + first + "\n~~~"
		if table {
			// Keep the selected end on a single line beyond the clip.
			first, last = "First column", "WWWWWW"
			src = "| First column | WWWWWW | Third column | Last column |\n|---|---|---|---|\n| a | b | c | d |"
		}
		h := testkit.New(t, func() {
			markdownui.Reader(&st, src, markdownui.ReaderOptions{Height: 230, HideHeader: true})
		}, testkit.WithSize(220, 260), testkit.WithReduceMotion(true))
		h.SettleFrames(4)
		from, to := h.MustFind(first), h.MustFind(last)
		if to.X+to.W < 220 {
			t.Fatalf("expected overflowing text %v", to)
		}
		h.Press(ui.Point{X: from.X + 2, Y: from.Center().Y}, 0)
		end := ui.Point{X: to.X + to.W - 2, Y: to.Center().Y}
		h.MoveTo(end)
		h.Release(end)
		h.SettleFrames(3)
		if r := h.MustFind(last); r.X+r.W > 220 {
			t.Errorf("table %v: end remains outside reader %v", table, r)
		}
		if table {
			for range len(src) {
				h.Key(ui.Shift, ui.KeyRight)
				parts := st.View().SelectedTexts()
				if len(parts) > 0 && parts[len(parts)-1].Text == "Last column" {
					break
				}
			}
			h.SettleFrames(2)
			if r := h.MustFind("Last column"); r.X+r.W > 220 {
				t.Errorf("keyboard selection left final column outside reader %v", r)
			}
		}
	}
}

func TestHorizontalSelectionScrollOwnership(t *testing.T) {
	for _, action := range []string{"custom", "backwards", "home", "selectAll"} {
		t.Run(action, func(t *testing.T) {
			var st markdownui.State
			if action == "custom" {
				st.Native.CodeBlock = func(b *nativemd.CodeBlockView) { nativemd.DefaultCodeBlock(b) }
			}
			line := strings.Repeat("abcdef", 24)
			h := testkit.New(t, func() {
				markdownui.Reader(&st, "~~~\n"+line+"\n~~~", markdownui.ReaderOptions{Height: 200, HideHeader: true})
			}, testkit.WithSize(250, 220), testkit.WithReduceMotion(true))
			h.SettleFrames(4)
			y := h.MustFind(line).Center().Y
			if action != "selectAll" {
				h.Scroll(ui.Point{X: 150, Y: y}, 2000, 0)
				h.SettleFrames(3)
			}
			before := h.MustFind(line)
			if action != "selectAll" && before.X > -200 {
				t.Fatalf("line did not scroll: %v", before)
			}
			h.Press(ui.Point{X: 120, Y: y}, 0)
			end := ui.Point{X: 174, Y: y}
			if action == "backwards" {
				end.X = before.X
			}
			h.MoveTo(end)
			h.Release(end)
			h.SettleFrames(2)
			switch action {
			case "home":
				h.Key(ui.Shift, ui.KeyHome)
			case "selectAll":
				h.Key(ui.Shift, ui.KeyRight)
				if !h.Command("selectAll") {
					t.Fatal("select all failed")
				}
			}
			h.SettleFrames(3)
			got := h.MustFind(line)
			if len(st.View().SelectedTexts()) == 0 {
				t.Fatal("no selection")
			}
			if action == "custom" || action == "selectAll" {
				if got.X != before.X {
					t.Errorf("unwanted scroll %v to %v", before, got)
				}
			} else if got.X < 0 {
				t.Errorf("start remains hidden: %v", got)
			}
		})
	}
}

func TestTableSelectionKeepsVerticalPosition(t *testing.T) {
	var st markdownui.State
	cell := strings.Repeat("wide text ", 40)
	src := strings.Repeat("Text\n\n", 10) + "| First | Second | Third | Fourth |\n|---|---|---|---|\n| start | intermediate | " + cell + "| y |"
	h := testkit.New(t, func() {
		markdownui.Reader(&st, src, markdownui.ReaderOptions{Height: 200, HideHeader: true})
	}, testkit.WithSize(250, 250), testkit.WithReduceMotion(true))
	h.SettleFrames(4)
	// Stay outside the native vertical drag-scroll band.
	st.Scroll().ScrollTo(0, h.MustFind("start").Y-140)
	h.SettleFrames(3)
	from := h.MustFind("start")
	before := st.Scroll().Y()
	h.Press(ui.Point{X: from.X + 12, Y: from.Y + 18}, 0)
	end := ui.Point{X: h.MustFind(strings.TrimSpace(cell)).X + 98, Y: from.Y + 18}
	h.MoveTo(end)
	h.Release(end)
	h.SettleFrames(3)
	if got := st.Scroll().Y(); got != before {
		t.Errorf("horizontal drag scrolled vertically from %v to %v", before, got)
	}
	if len(st.View().SelectedTexts()) < 3 {
		t.Fatal("selection did not enter tall cell")
	}
}

func TestUnboundedProseSelectionKeepsParentPosition(t *testing.T) {
	var st markdownui.State
	scroll := ui.NewScrollState()
	h := testkit.New(t, func() {
		ui.ScrollView().TrackScroll(scroll).Style(s.Size(320, 200)).Children(func() {
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				ui.Box().Style(s.Height(180))
				markdownui.Reader(&st, "start here\n\n"+strings.Repeat("paragraph ", 160), markdownui.ReaderOptions{HideHeader: true})
			})
		})
	}, testkit.WithSize(340, 230), testkit.WithReduceMotion(true))
	h.SettleFrames(4)
	p := h.MustFind("start here").Center()
	h.Press(p, 0)
	p.X += 22
	h.MoveTo(p)
	h.Release(p)
	h.SettleFrames(3)
	scroll.ScrollTo(0, 0)
	h.SettleFrames(2)
	before := scroll.Y()
	h.Key(ui.Shift, ui.KeyDown)
	h.SettleFrames(3)
	if len(st.View().SelectedTexts()) != 2 || scroll.Y() != before {
		t.Fatalf("extending into prose selected %d blocks, parent scrolled %v to %v", len(st.View().SelectedTexts()), before, scroll.Y())
	}
}

func TestTableSelectionWaitsForCaretToLeaveViewport(t *testing.T) {
	for _, action := range []string{"same", "next", "beyond"} {
		t.Run(action, func(t *testing.T) {
			var st markdownui.State
			src := "| First | MMMMMMM | WWWWWW | Last column |\n|---|---|---|---|\n| a | b | c | d |"
			h := testkit.New(t, func() {
				markdownui.Reader(&st, src, markdownui.ReaderOptions{Height: 220, HideHeader: true})
			}, testkit.WithSize(200, 240), testkit.WithReduceMotion(true))
			h.SettleFrames(4)
			from := h.MustFind("MMMMMMM")
			h.Scroll(from.Center(), from.X+20, 0)
			h.SettleFrames(3)
			from, to := h.MustFind("MMMMMMM"), h.MustFind("WWWWWW")
			if from.X >= 0 || from.X+from.W < 45 || to.X >= 180 || to.X+to.W <= 200 {
				t.Fatalf("expected two clipped cells, got %v and %v", from, to)
			}
			p := ui.Point{X: from.X + 51, Y: from.Center().Y}
			h.Press(p, 0)
			switch action {
			case "same":
				p.X += 21
			case "next":
				p.X = to.X + 24
			case "beyond":
				p.X = to.X + to.W - 1
			}
			h.MoveTo(p)
			h.Release(p)
			h.SettleFrames(3)
			parts := st.View().SelectedTexts()
			if len(parts) == 0 || action != "same" && parts[len(parts)-1].Text != "WWWWWW" {
				t.Fatalf("wrong selection %v", parts)
			}
			got := h.MustFind("WWWWWW")
			if action == "beyond" && got.X+got.W > 200 || action != "beyond" && got.X != to.X {
				t.Errorf("column moved from %v to %v", to, got)
			}
		})
	}
}

func BenchmarkStreamingReaderTable(b *testing.B) {
	const header = "| Title | Name | Count | Status |\n|---|---|---|---|\n"
	const row = "| One | Two | Three | Four |\n"
	base := header + strings.Repeat(row, 150)
	rows := make([]string, 50)
	for i := range rows {
		rows[i] = base + strings.Repeat(row, i+1)
	}
	src := ui.NewSignal(base)
	h := testkit.New(b, func() {
		markdownui.Reader(nil, src.Get, markdownui.ReaderOptions{HideHeader: true, Streaming: func() bool { return true }})
	}, testkit.WithSize(600, 300), testkit.WithReduceMotion(true))
	h.SettleFrames(3)
	for b.Loop() {
		b.StopTimer()
		src.Set(base)
		h.Frame()
		b.StartTimer()
		for _, s := range rows {
			src.Set(s)
			h.Frame()
		}
	}
}

func TestTableSelectionUsesPointerBoundary(t *testing.T) {
	const normal = "| First | MMMMMMM | WWWWWW | ZZZZZZ | Last |\n|---|---|---|---|---|\n| a | b | c | d | e |"
	const aligned = "| First | WideRightCol | Last |\n|---|---:|---|\n| aaa | 999 | d |"
	for _, tc := range []struct {
		name, src, from, to       string
		width, scroll, press, end float32
	}{
		{"sameRight", "| First | WWWWWW | Last |\n|---|---|---|\n| a | b | c |", "WWWWWW", "WWWWWW", 160, 0, 12, 0},
		{"sameLeft", normal, "MMMMMMM", "MMMMMMM", 200, 20, 52, -1},
		{"return", strings.Replace(normal, "MMMMMMM", "MMMMM", 1), "ZZZZZZ", "WWWWWW", 200, -150, 25, 0},
		{"number", aligned, "aaa", "999", 160, 0, 5, 0},
		{"visible", aligned, "d", "999", 180, 12, 5, 71},
		{"header", normal, "First", "MMMMMMM", 170, 0, 5, 0},
		{"farRight", normal, "MMMMMMM", "WWWWWW", 170, 0, 10, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var st markdownui.State
			h := testkit.New(t, func() {
				markdownui.Reader(&st, tc.src, markdownui.ReaderOptions{Height: 220, HideHeader: true})
			}, testkit.WithSize(tc.width, 240), testkit.WithReduceMotion(true))
			h.SettleFrames(4)
			if tc.scroll != 0 {
				r := h.MustFind("First")
				offset := h.MustFind(tc.from).X + tc.scroll
				if tc.name == "visible" {
					offset = h.MustFind(tc.to).X + tc.scroll
				}
				h.Scroll(r.Center(), offset, 0)
				h.SettleFrames(3)
			}
			from := h.MustFind(tc.from)
			p := ui.Point{X: from.X + tc.press, Y: from.Center().Y}
			h.Press(p, 0)
			if tc.name == "return" {
				p.X = h.MustFind("MMMMM").X + 1
				h.MoveTo(p)
				h.SettleFrames(2)
			}
			if tc.name == "farRight" {
				// The native selection reaches only cells with visible text.
				p.X = from.X + from.W - 1
				h.MoveTo(p)
				h.SettleFrames(2)
			}
			before := h.MustFind(tc.to)
			p.X = before.X + before.W - 1
			if tc.end < 0 {
				p.X = before.X + 1
			} else if tc.end > 0 {
				p.X = tc.end
			}
			h.MoveTo(p)
			h.Release(p)
			h.SettleFrames(3)
			after := h.MustFind(tc.to)
			if len(st.View().SelectedTexts()) == 0 || tc.end > 0 && before.X != after.X ||
				tc.end < 0 && (p.X >= 0 || after.X < 0) ||
				tc.end == 0 && (p.X <= tc.width || after.X+after.W > tc.width) {
				t.Errorf("from %v to %v: %v became %v", from, p, before, after)
			}
		})
	}
}

func TestTableSelectionWithCustomColumnWidth(t *testing.T) {
	const table = "| First column | WWWWWW | Third column | Last column |\n|---|---|---|---|\n| a | b | c | d |"
	for _, initial := range []string{table, "Paragraph"} {
		src := ui.NewSignal(initial)
		h := testkit.New(t, func() {
			markdownui.Reader(nil, src.Get, markdownui.ReaderOptions{HideHeader: true, Theme: &nativemd.Theme{TableMaxColumn: 20}})
		}, testkit.WithSize(220, 260), testkit.WithReduceMotion(true))
		h.SettleFrames(4)
		src.Set(table)
		h.SettleFrames(4)
		from, to := h.MustFind("First column"), h.MustFind("WWWWWW")
		h.Press(ui.Point{X: from.X + 2, Y: from.Center().Y}, 0)
		end := ui.Point{X: to.X + to.W - 2, Y: to.Center().Y}
		h.MoveTo(end)
		h.Release(end)
		h.SettleFrames(3)
		if r := h.MustFind("WWWWWW"); r.X+r.W > 220 {
			t.Errorf("initial %q: drag left cell outside %v", initial, r)
		}
		for range len(" Third column Last") {
			h.Key(ui.Shift, ui.KeyRight)
		}
		h.SettleFrames(3)
		if r := h.MustFind("Last column"); r.X+r.W > 220 {
			t.Errorf("initial %q: keyboard left cell outside %v", initial, r)
		}
	}
}
