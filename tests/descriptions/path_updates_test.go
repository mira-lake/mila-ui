package descriptions_test

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPathValueAlignsToReadingStart(t *testing.T) {
	const path = "/notes.md"
	view := func(reference bool) func(*ui.Context) {
		return func(c *ui.Context) {
			th := theme.Theme(false)
			c.SetTheme(th)
			if !reference {
				descriptions.PathValue(c, path, descriptions.PathValueOptions{}).Width(200)
				return
			}
			rtl := c.Direction() == ui.RightToLeft
			ui.Box(c).Width(200).Height(21).Clip().Draw(func(p *ui.Painter, r ui.Rect) {
				span := ui.Span{Text: path, Font: th.Font, Size: 14, Color: th.Text}
				w, h := p.MeasureText(0, span)
				x := r.X
				if rtl {
					x += r.W - w
				}
				p.RichText(x, r.Y+(r.H-h)/2, 0, span)
			})
		}
	}
	actual, expected := ui.NewTester(view(false), 240, 40), ui.NewTester(view(true), 240, 40)
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft, ui.LeftToRight} {
		actual.SetDirection(direction)
		expected.SetDirection(direction)
		if !bytes.Equal(actual.Image().Pix, expected.Image().Pix) {
			t.Errorf("path did not paint from the reading start in %s", direction)
		}
	}
}

func TestPathValueEllipsisPreservesGraphemes(t *testing.T) {
	var width float32
	ui.NewTester(func(c *ui.Context) {
		width, _ = c.MeasureText(0, ui.Span{Text: "….md", Font: "monospace", Size: 14})
	}, 260, 40)
	assertPathPaint(t, "/notes/cafe\u0301.md", "….md", width, false, "monospace")
}

func TestPathValueRefitsAfterLocaleChange(t *testing.T) {
	const (
		path = "/collections/observations/半角、。A.md"
		tail = "…/半角、。A.md"
	)
	var width float32
	measure := ui.NewTester(func(c *ui.Context) {
		width, _ = c.MeasureText(0, ui.Span{Text: tail, Font: "monospace", Size: 14})
	}, 240, 40)
	from, to := "zh-Hans", "ja"
	measure.SetLocale(from)
	fromWidth := width
	measure.SetLocale(to)
	if fromWidth == width {
		t.Skip("installed fonts give the same tail width in both locales")
	}
	if fromWidth > width {
		from, to = to, from
	} else {
		width = fromWidth
	}

	view := func(c *ui.Context) {
		th := theme.Theme(false)
		th.Font = "monospace"
		c.SetTheme(th)
		if c.Locale() != "" {
			descriptions.PathValue(c, path, descriptions.PathValueOptions{}).Width(width)
		}
	}
	actual, fresh := ui.NewTester(view, 240, 40), ui.NewTester(view, 240, 40)
	actual.SetLocale(from)
	fresh.SetLocale(to)
	actual.SetLocale(to)
	if !bytes.Equal(actual.Image().Pix, fresh.Image().Pix) {
		t.Fatalf("mounted path differs from a fresh fit after switching %s to %s at %g DIPs", from, to, width)
	}
}

func TestPathValueRebuildsWithCurrentFrameInputs(t *testing.T) {
	path, width, compact, dark, font := "/observations/first/notes.md", float32(90), false, false, ""
	view := func(c *ui.Context) {
		th := theme.Theme(dark)
		if font != "" {
			th.Font = font
		}
		c.SetTheme(th)
		descriptions.PathValue(c, path, descriptions.PathValueOptions{Compact: compact}).Width(width)
	}
	actual := ui.NewTester(view, 380, 60)
	for _, change := range []struct {
		name string
		set  func()
	}{
		{"resize", func() { width = 80 }},
		{"density", func() { compact = true }},
		{"font", func() { font = "monospace" }},
		{"appearance", func() { dark = true }},
		{"new path", func() { path = "/observations/second/更新.md" }},
	} {
		t.Run(change.name, func(t *testing.T) {
			actual.Frame()
			before := bytes.Clone(actual.Image().Pix)
			change.set()
			actual.Frame()
			fresh := ui.NewTester(view, 380, 60)
			node, ok := actual.AccessByRole(ui.RoleText, path)
			if !ok || node.Focusable {
				t.Fatal("path lost its original name or took keyboard focus")
			}
			if bytes.Equal(actual.Image().Pix, before) {
				t.Fatal("change did not affect the painted frame")
			}
			if !bytes.Equal(actual.Image().Pix, fresh.Image().Pix) {
				t.Fatal("mounted path differs from a fresh render")
			}
		})
	}
}
