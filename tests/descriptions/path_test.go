package descriptions_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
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
					ui.NewTester(func(c *ui.Context) {
						th := theme.Theme(false)
						if font != "" {
							th.Font = font
						}
						c.SetTheme(th)
						width, _ = c.MeasureText(0, ui.Span{Text: tc.expected, Font: th.Font, Size: size})
					}, 260, 40)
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
	view := func(reference bool) func(*ui.Context) {
		return func(c *ui.Context) {
			th := theme.Theme(false)
			if font != "" {
				th.Font = font
			}
			c.SetTheme(th)
			size := float32(14)
			if compact {
				size = 13
			}
			ui.Column(c).Fill().Children(func() {
				if !reference {
					descriptions.PathValue(c, original, descriptions.PathValueOptions{Compact: compact}).Width(width)
					return
				}
				ui.Box(c).Width(width).Height(size * 1.5).Clip().Draw(func(p *ui.Painter, r ui.Rect) {
					span := ui.Span{Text: expected, Font: th.Font, Size: size, Color: th.Text}
					_, h := p.MeasureText(0, span)
					p.RichText(r.X, r.Y+(r.H-h)/2, 0, span)
				})
			})
		}
	}
	actual := ui.NewTester(view(false), 260, 40)
	reference := ui.NewTester(view(true), 260, 40)
	if _, ok := actual.AccessByRole(ui.RoleText, original); !ok {
		t.Fatal("lost original accessible name")
	}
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
					value := "/" + strings.Repeat("a", length-10) + "/notes.md"
					if tail == "long" {
						value = "/notes/" + strings.Repeat("a", length-10) + ".md"
					}
					width := float32(220)
					painted := 0
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(theme.Theme(false))
						descriptions.PathValue(c, value, descriptions.PathValueOptions{Compact: true}).Width(width).
							DrawOver(func(*ui.Painter, ui.Rect) { painted++ })
					}, 240, 30)
					b.ReportAllocs()
					painted = 0
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						switch mode {
						case "resize":
							width = 210 + float32(i%2)*10
						case "change":
							value = value[:len(value)-1] + string(rune('a'+i%2))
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
