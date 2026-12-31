package markdown_test

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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
			first, last = "First column", "Another column"
			src = "| First column | Another column | Third column | Last column |\n|---|---|---|---|\n| a | b | c | d |"
		}
		h := testkit.New(t, func() {
			markdownui.Reader(&st, src, markdownui.ReaderOptions{Height: 230, HideHeader: true})
		}, testkit.WithSize(250, 260), testkit.WithReduceMotion(true))
		h.SettleFrames(4)
		from, to := h.MustFind(first), h.MustFind(last)
		if to.X+to.W < 250 {
			t.Fatalf("expected overflowing text %v", to)
		}
		h.Press(ui.Point{X: from.X + 2, Y: from.Center().Y}, 0)
		end := ui.Point{X: to.X + to.W - 2, Y: to.Center().Y}
		h.MoveTo(end)
		h.Release(end)
		h.SettleFrames(3)
		if r := h.MustFind(last); r.X+r.W > 250 {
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
			if r := h.MustFind("Last column"); r.X+r.W > 250 {
				t.Errorf("keyboard selection left final column outside reader %v", r)
			}
		}
	}
}
