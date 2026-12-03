package markdown_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	markdownui "github.com/mira-lake/mila-ui/ui/markdown"
)

func TestMarkdownReaderScrollbarClearsFencedCodeBlock(t *testing.T) {
	source := "# Section\n\n```go\npackage main\n\nfunc main() {\n\tprintln(\"hello\")\n}\n```\n\n" +
		strings.Repeat("Paragraph body text to force vertical scrolling inside the viewport.\n\n", 12)
	var state markdownui.State
	tt := ui.NewTester(func(c *ui.Context) {
		markdownui.MarkdownReader(c, &state, source, markdownui.MarkdownReaderOptions{
			Height:     220,
			CopyCode:   true,
			HideHeader: true,
		})
	}, 480, 300)
	tt.SetLocale("en")
	tt.Frame()
	fence, ok := tt.AccessByRole(ui.RoleGroup, "Code, go")
	if !ok {
		t.Fatalf("missing fenced code block group; texts=%v", tt.Texts())
	}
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
	state.Native.OnLink = func(dest string) {
		clicked = append(clicked, dest)
	}
	state.Native.CodeLink = func(code string) (string, bool) {
		if code == "RenderTable" {
			return "symbol://RenderTable", true
		}
		return "", false
	}
	const containerW = 420
	var colBounds ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		// Place reader inside a narrower column than the window so width convergence
		// exercises committed host geometry, not just window width.
		ui.Row(c).Fill().Children(func() {
			col := ui.Column(c).Width(containerW)
			colBounds = col.Bounds()
			col.Children(func() {
				markdownui.MarkdownReader(c, &state, source, markdownui.MarkdownReaderOptions{
					Height:       360,
					BodySize:     16,
					HideHeader:   true,
					ReduceMotion: true,
				})
			})
		})
	}, 840, 420)
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("wide table reader kept requesting frames after converging")
	}

	tbl, ok := tt.AccessByRole(ui.RoleTable, "")
	if !ok {
		t.Fatal("missing rendered Markdown table")
	}
	if tbl.Bounds.X+tbl.Bounds.W > containerW-10 {
		t.Fatalf("wide Markdown table overflowed reading width: bounds=%+v containerW=%d colBounds=%+v maxCol=%v",
			tbl.Bounds, containerW, colBounds, state.Native.Theme.TableMaxColumn)
	}
	if tbl.Bounds.H < 90 {
		t.Fatalf("expected wide cell content to wrap across multiple lines, got table bounds=%+v", tbl.Bounds)
	}

	// Native external link inside wrapped table cell.
	if err := tt.Click("Consumer Terms"); err != nil {
		t.Fatalf("clicking external link in wide table failed: %v", err)
	}
	// Native heading anchor link inside wrapped table cell.
	if err := tt.Click("Jump Section"); err != nil {
		t.Fatalf("clicking anchor link in wide table failed: %v", err)
	}
	// Native CodeLink inside wrapped table cell.
	if err := tt.Click("RenderTable"); err != nil {
		t.Fatalf("clicking CodeLink in wide table failed: %v", err)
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
	from, ok := tt.Find("Consumer Terms")
	if !ok {
		t.Fatal("missing Consumer Terms text in table")
	}
	tt.Press(from.X+1, from.Y+from.H/2)
	tt.Move(from.X+from.W-1, from.Y+from.H/2)
	tt.Release(from.X+from.W-1, from.Y+from.H/2)
	tt.Key(ui.Cmd|ui.Shift, ui.KeyC)
	if got := tt.Clipboard(); !strings.Contains(got, "[Consumer Terms](https://example.com/consumer)") {
		t.Fatalf("Copy as Markdown lost native source mapping inside wide table: got %q", got)
	}
}

func TestMarkdownReaderHiddenAndZeroWidthHostsNeverSpin(t *testing.T) {
	source := "| Column A | Column B |\n| --- | --- |\n| Long cell value alpha | Long cell value beta |\n"

	t.Run("InitiallyHidden", func(t *testing.T) {
		var state markdownui.State
		builds := 0
		tt := ui.NewTester(func(c *ui.Context) {
			builds++
			ui.Column(c).Hidden(true).FillWidth().Children(func() {
				markdownui.MarkdownReader(c, &state, source, markdownui.MarkdownReaderOptions{
					Height:       240,
					HideHeader:   true,
					ReduceMotion: true,
				})
			})
		}, 480, 320)
		tt.SetLocale("en")
		tt.Frame()
		before := builds
		if tt.FramePending() {
			t.Fatal("initially hidden table reader left a pending animation frame")
		}
		tt.Advance(250 * time.Millisecond)
		if builds != before || tt.FramePending() {
			t.Fatalf("hidden reader rebuilt while idle: before=%d after=%d pending=%v", before, builds, tt.FramePending())
		}
	})

	t.Run("PersistentZeroWidth", func(t *testing.T) {
		var state markdownui.State
		builds := 0
		tt := ui.NewTester(func(c *ui.Context) {
			builds++
			ui.Column(c).Width(0).Height(240).Children(func() {
				markdownui.MarkdownReader(c, &state, source, markdownui.MarkdownReaderOptions{
					Height:       240,
					HideHeader:   true,
					ReduceMotion: true,
				})
			})
		}, 480, 320)
		tt.SetLocale("en")
		tt.Frame()
		before := builds
		if tt.FramePending() {
			t.Fatal("zero-width table reader left a pending animation frame")
		}
		tt.Advance(250 * time.Millisecond)
		if builds != before || tt.FramePending() {
			t.Fatalf("zero-width reader rebuilt while idle: before=%d after=%d pending=%v", before, builds, tt.FramePending())
		}
	})
}
