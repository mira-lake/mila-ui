package descriptions_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPathValueSingleLineBreaks(t *testing.T) {
	for _, separator := range []rune{'\n', '\r', '\t', '\v', '\f', '\u0085', '\u2028', '\u2029'} {
		t.Run(fmt.Sprintf("U+%04X", separator), func(t *testing.T) {
			original := "/notes/first" + string(separator) + "last.md"
			assertPathPaint(t, original, "/notes/first last.md", 230, false, "")
		})
	}
}

func TestPathValuePaintBoundaries(t *testing.T) {
	cases := []struct{ original, expected string }{
		{"", ""},
		{"/notes.md", "/notes.md"},
		{"/long/directory/notes.md", "…/notes.md"},
		{`C:\long\directory\notes.md`, `…\notes.md`},
		{`C:\long/directory\notes.md`, `…\notes.md`},
		{"/资料/季节/参考目录.md", "…/参考目录.md"},
		{"/資料/😀/記録🌙.md", "…/記録🌙.md"},
		{"/notes/cafe\u0301.md", "…/cafe\u0301.md"},
		{"/very-long-filename.md", "…name.md"},
		{"very-long-filename.md", "…name.md"},
		{"/long/directory/", "…/"},
	}
	for _, compact := range []bool{false, true} {
		for _, font := range []string{"", "monospace"} {
			for _, tc := range cases {
				t.Run(fmt.Sprintf("%s/compact=%v/font=%s", tc.original, compact, font), func(t *testing.T) {
					size := float32(14)
					if compact {
						size = 13
					}
					var width float32
					_ = testkit.New(t, func() {
						c := ui.Current()
						attr := s.FontSize(size)
						if font != "" {
							attr = s.Of(s.Font(font), attr)
						}
						width = c.ShapeText(tc.expected, attr, 0).Width
					}, testkit.WithSize(260, 40), testkit.WithMode(theme.AppearanceLight))
					assertPathPaint(t, tc.original, tc.expected, width, compact, font)
				})
			}
		}
	}
	for _, width := range []float32{0, 1} {
		assertPathPaint(t, "/notes.md", "", width, true, "")
	}
}

func assertPathPaint(t *testing.T, original, expected string, width float32, compact bool, font string) {
	t.Helper()
	opts := theme.AppearanceOptions{Mode: theme.AppearanceLight}
	if font != "" {
		opts.Typography.UIFont = font
	}
	tok := theme.ResolveOptions(opts, false)
	size := tok.Typography.Body
	if compact {
		size = tok.Typography.Label
	}
	textAttr := s.FontSize(size)
	if tok.Typography.UIFont != "" {
		textAttr = s.Of(s.Font(tok.Typography.UIFont), textAttr)
	}
	view := func(reference bool) func() {
		return func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				if !reference {
					descriptions.PathValue(original, descriptions.PathValueOptions{Compact: compact}).Style(s.Width(width))
					return
				}
				col := tok.Text.Primary
				ui.Box().Style(s.Width(width), s.Height(size*1.5), s.Overflow(s.Clip)).Draw(func(p *ui.Painter, r ui.Rect) {
					if expected == "" {
						return
					}
					layout := p.ShapeText(expected, textAttr, 0)
					p.Text(layout, r.X, r.Y+(r.H-layout.Height)/2, col)
				})
			})
		}
	}
	actual := testkit.New(t, view(false), testkit.WithSize(260, 40), testkit.WithAppearanceOptions(opts))
	reference := testkit.New(t, view(true), testkit.WithSize(260, 40), testkit.WithAppearanceOptions(opts))
	actual.MustAccessByRole(ui.RoleText, original)
	if !bytes.Equal(actual.Image().Pix, reference.Image().Pix) {
		t.Fatalf("path %q did not paint %q at width %g", original, expected, width)
	}
}

// BenchmarkPathValuePaint measures complete software-painted frames, including
// the real PathValue draw callback. A DrawOver counter rejects idle/no-paint
// runs. Resize alternates actual field width; change alternates original text.
func BenchmarkPathValuePaint(b *testing.B) {
	for _, length := range []int{80, 4096} {
		for _, tail := range []string{"short", "long"} {
			for _, mode := range []string{"warm", "resize", "change"} {
				b.Run(fmt.Sprintf("length=%d/tail=%s/%s", length, tail, mode), func(b *testing.B) {
					ui.TakeTurn(b)
					base := "/" + strings.Repeat("a", length-10) + "/notes.md"
					if tail == "long" {
						base = "/notes/" + strings.Repeat("a", length-10) + ".md"
					}
					pathSig := ui.NewSignal(base)
					widthSig := ui.NewSignal(float32(220))
					painted := 0
					var pathEl ui.Element
					tt := ui.NewTester(func() {
						theme.Adopt(ui.NewSignal(theme.AppearanceLight))
						pathEl = descriptions.PathValue(pathSig, descriptions.PathValueOptions{Compact: true}).
							Style(s.Width(func() s.Length { return s.Px(widthSig.Get()) })).
							DrawOver(func(*ui.Painter, ui.Rect) { painted++ })
					}, 240, 30)
					b.Cleanup(tt.Close)
					b.ReportAllocs()
					painted = 0
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						switch mode {
						case "warm":
							pathEl.Repaint()
						case "resize":
							widthSig.Set(210 + float32(i%2)*10)
						case "change":
							pathSig.Set(base[:len(base)-1] + string(rune('a'+i%2)))
						}
						tt.Frame()
					}
					b.StopTimer()
					if painted < b.N {
						b.Fatalf("only %d paints for %d frames", painted, b.N)
					}
				})
			}
		}
	}
}
