package markdown_test

import (
	"bytes"
	"math"
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	markdownui "github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestJSONLexicalPreservation(t *testing.T) {
	for _, src := range []string{`{"a":1,"a":2,"n":123456789012345678901234567890,"d":1.230000000000000000001,"e":1e+99,"s":"\u4e2d\n"}`, "{\"a\":", "", "{} trailing"} {
		got, err := markdownui.FormatJSON(src)
		if err != nil {
			if got != src {
				t.Fatalf("invalid source altered: %q", got)
			}
			continue
		}
		if strings.ReplaceAll(strings.ReplaceAll(got, "\n", ""), " ", "") != src {
			t.Fatalf("lexemes changed: %q", got)
		}
	}
}

func TestChineseMarkdownSemantics(t *testing.T) {
	for _, tc := range []struct{ src, want string }{
		{"**结论。**后文", "<p><strong>结论。</strong>后文</p>\n"},
		{"针对**“简单”**，保留", "<p>针对<strong>“简单”</strong>，保留</p>\n"},
		{"`**结论。**后文`", "<p><code>**结论。**后文</code></p>\n"},
		{`\*\*结论。\*\*后文`, "<p>**结论。**后文</p>\n"},
		{"[**结论。**后文](sample:x)", "<p><a href=\"sample:x\"><strong>结论。</strong>后文</a></p>\n"},
	} {
		if got := parser.Parse(tc.src).HTML(); got != tc.want {
			t.Errorf("%q: got %q want %q", tc.src, got, tc.want)
		}
	}
}

func TestRawSelectionCopyAndScroll(t *testing.T) {
	source := "甲\r\n\t  保留空白  \n" + strings.Repeat("long_", 100) + "\nEND"
	scroll := ui.NewScrollState()
	h := testkit.New(t, func() {
		markdownui.RawBlock(source, scroll, 180).Key("raw")
	}, testkit.WithSize(390, 300))

	r := h.MustFind(source)
	h.ClickAt(ui.Point{X: r.X + 2, Y: r.Y + 8})
	h.Key(ui.Cmd, ui.KeyA)
	h.Key(ui.Cmd, ui.KeyC)
	if got := h.Clipboard(); got != source {
		t.Fatalf("raw copy got %q want %q", got, source)
	}
	h.Scroll(ui.Point{X: 180, Y: 90}, 400, 0)
	h.Frame()
	if ui.Untrack(scroll.MaxX) <= 0 {
		t.Fatal("long line did not stay in local horizontal scroll")
	}
}

func TestMarkdownRealCopy(t *testing.T) {
	// ReadingMarkdown must be safe to call outside a window.
	opts := markdownui.ReadingMarkdown()
	source := "# 标题\n\n**结论。**后文\n\n- 甲\n- 乙\n\n| 列 | 值 |\n|---|---|\n| a | b |"
	h := testkit.New(t, func() {
		nativemd.View(source, &opts)
	}, testkit.WithSize(600, 600))

	r := h.MustFind("结论。后文")
	h.ClickAt(ui.Point{X: r.X + 2, Y: r.Y + r.H/2})
	h.Key(ui.Cmd, ui.KeyA)
	h.Key(ui.Cmd, ui.KeyC)
	want := "标题\n\n结论。后文\n\n甲\n乙\n\n列\t值\na\tb"
	if got := h.Clipboard(); got != want {
		t.Fatalf("rendered copy got %q want %q", got, want)
	}
}

func TestRawAppendObservation(t *testing.T) {
	source := ui.NewSignal("甲乙丙丁\nsecond line")
	scroll := ui.NewScrollState()
	h := testkit.New(t, func() {
		markdownui.RawBlock(source, scroll, 180).Key("raw")
	}, testkit.WithSize(390, 300))

	r := h.MustFind("甲乙丙丁\nsecond line")
	y := r.Y + 8
	h.Press(ui.Point{X: r.X, Y: y}, 0)
	h.MoveTo(ui.Point{X: r.X + 26, Y: y})
	h.Release(ui.Point{X: r.X + 26, Y: y})
	h.Key(ui.Cmd, ui.KeyC)
	before := h.Clipboard()
	if before == "" {
		t.Fatal("no raw selection")
	}
	source.Set(source.Peek() + "\nappend")
	h.Frame()
	h.SetClipboard("")
	h.Key(ui.Cmd, ui.KeyC)
	if got := h.Clipboard(); got != before {
		t.Fatalf("raw append selection changed: %q -> %q", before, got)
	}
}

func TestRawBlockDimensionsAndRadiusIgnoreInvalidHostMeasurements(t *testing.T) {
	scroll := ui.NewScrollState()
	baseTheme := *theme.Theme(false)
	themeSig := ui.NewSignal(&baseTheme)
	heightSig := ui.NewSignal[float32](100)

	h := testkit.New(t, func() {
		ui.Themed(themeSig).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			ui.DynamicOn(heightSig.Get, func(ht float32) {
				markdownui.RawBlock("source", scroll, ht).Label("Raw source")
			})
		})
	}, testkit.WithoutTheme(), testkit.WithSize(260, 150))
	h.Frame()

	before := slices.Clone(h.Image().Pix)
	updated := baseTheme
	updated.Radius = 28
	themeSig.Set(&updated)
	h.Frame()
	h.Frame()
	if bytes.Equal(before, h.Image().Pix) {
		t.Error("raw inset did not follow dynamic ui.Themed radius")
	}

	heightSig.Set(0)
	h.Frame()
	baseline := h.MustFind("Raw source")
	for _, invalid := range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		heightSig.Set(invalid)
		h.Frame()
		got := h.MustFind("Raw source")
		if got != baseline {
			t.Fatalf("height %v laid out at %+v, zero height at %+v", invalid, got, baseline)
		}
	}
}
