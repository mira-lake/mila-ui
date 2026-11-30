package theme_test

import (
	"bytes"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"math"
	"testing"
)

func TestTypographyResolution(t *testing.T) {
	for _, tc := range []struct{ raw, mono, reading, uiWant, monoWant, readingWant string }{
		{"", "", "", "", "monospace", ""},
		{" 'Inter',, ", "sans-serif", "", "Inter, system-ui", "monospace", "Inter, system-ui"},
		{"system-ui", "JetBrains Mono, sans-serif", "Georgia, serif", "system-ui", "JetBrains Mono, monospace", "Georgia, serif"},
		{"A;\nB", "serif, SYSTEM-ui, ui-sans-serif, ui-serif, -apple-system, BlinkMacSystemFont", "Book", "AB, system-ui", "monospace", "Book, system-ui"},
	} {
		app := theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{UIFont: tc.raw, MonoFont: tc.mono, ReadingFont: tc.reading}})
		typ := app.Tokens().Typography
		if app.Theme.Font != tc.uiWant || typ.MonoFont != tc.monoWant || typ.ReadingFont != tc.readingWant {
			t.Fatalf("%+v resolved to %+v", tc, typ)
		}
	}
	for _, tc := range []struct{ base, reading, body, caption, prose float32 }{
		{0, 0, 14, 12, 16}, {1, 1, 12, 11, 12}, {25, 40, 16, 13.5, 24}, {13, 0, 13, 11.5, 15}, {15, 17, 15, 13, 17}, {float32(math.NaN()), float32(math.Inf(1)), 14, 12, 16},
	} {
		app := theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: tc.base, ReadingSize: tc.reading}})
		typ := app.Tokens().Typography
		if typ.Body != tc.body || app.Theme.FontSize != tc.body || typ.ReadingSize != tc.prose || typ.Caption != tc.caption {
			t.Fatalf("sizes %+v = %+v", tc, typ)
		}
	}
	if theme.ReadingWidthRegular != 680 || theme.ReadingWidthWide != 960 || theme.UserBubbleRegularMaxWidth != 640 || theme.UserBubbleWideMaxWidth != 760 || theme.ReadingSafePaddingX != 24 {
		t.Fatal("reading column sizes")
	}
}

func TestTypographyRoleAndLiteralRendering(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: 16, ReadingSize: 21, ReadingFont: "serif"}})
	typ := app.Tokens().Typography
	for role := theme.TextBody; role <= theme.TextMono; role++ {
		style := typ.Style(role)
		if style.Mono != (role == theme.TextCode || role == theme.TextMono) || style.Mono && style.Font != typ.MonoFont {
			t.Fatalf("role %d has style %+v", role, style)
		}
		render := func(apply func(ui.Element)) []byte {
			return ui.NewTester(func(c *ui.Context) { theme.Adopt(c, app); apply(ui.Text(c, "Sample 123")) }, 180, 60).Image().Pix
		}
		explicit := render(func(el ui.Element) {
			el.Font(style.Font).FontSize(style.Size).LineHeight(style.LineHeight).FontWeight(style.Weight)
		})
		if !bytes.Equal(explicit, render(func(el ui.Element) { typ.Apply(el, role) })) {
			t.Fatalf("role %d rendering", role)
		}
		style.Size = 11
		if !bytes.Equal(render(func(el ui.Element) { typ.ApplyStyle(el, style) }), render(func(el ui.Element) {
			el.Font(style.Font).FontSize(11).LineHeight(style.LineHeight).FontWeight(style.Weight)
		})) {
			t.Fatalf("literal style ignored for %d", role)
		}
	}
}
