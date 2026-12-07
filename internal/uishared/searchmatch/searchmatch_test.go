package searchmatch_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type spanSpec struct {
	text    string
	matched bool
}

func assertSpans(t *testing.T, text, query string, want []spanSpec) {
	t.Helper()
	got := searchmatch.MatchSpans(text, query)
	if text == "" {
		if len(got) != 0 {
			t.Fatalf("MatchSpans(%q, %q) = %+v, want nil/empty", text, query, got)
		}
		return
	}
	var rebuilt strings.Builder
	pos := 0
	for i, sp := range got {
		if sp.Start != pos || sp.End <= sp.Start || sp.End > len(text) {
			t.Fatalf("MatchSpans(%q, %q) span[%d] invalid bounds %+v (expected start=%d)", text, query, i, sp, pos)
		}
		piece := text[sp.Start:sp.End]
		if !utf8.ValidString(piece) {
			t.Fatalf("MatchSpans(%q, %q) span[%d] split UTF-8 rune: %q", text, query, i, piece)
		}
		if i > 0 && got[i-1].Matched == sp.Matched {
			t.Fatalf("MatchSpans(%q, %q) adjacent spans not coalesced: %+v", text, query, got)
		}
		rebuilt.WriteString(piece)
		pos = sp.End
	}
	if pos != len(text) || rebuilt.String() != text {
		t.Fatalf("MatchSpans(%q, %q) did not cover full text: rebuilt=%q", text, query, rebuilt.String())
	}
	if len(got) != len(want) {
		t.Fatalf("MatchSpans(%q, %q) len=%d (%+v), want %d (%+v)", text, query, len(got), got, len(want), want)
	}
	for i := range want {
		piece := text[got[i].Start:got[i].End]
		if piece != want[i].text || got[i].Matched != want[i].matched {
			t.Fatalf("MatchSpans(%q, %q) span[%d] = (%q, %t), want (%q, %t)",
				text, query, i, piece, got[i].Matched, want[i].text, want[i].matched)
		}
	}
}

func TestMatchSpansEmptyAndWhitespaceQueries(t *testing.T) {
	assertSpans(t, "", "abc", nil)
	assertSpans(t, "", "", nil)
	assertSpans(t, "Appearance", "", []spanSpec{{"Appearance", false}})
	assertSpans(t, "Appearance", "   \t\n  ", []spanSpec{{"Appearance", false}})
	if searchmatch.HasMatch("Appearance", "") || searchmatch.HasMatch("Appearance", "  ") {
		t.Fatal("blank query must not report HasMatch")
	}
	if !searchmatch.MatchAllTokens("Appearance", "") || !searchmatch.MatchAllTokens("", "   ") {
		t.Fatal("blank query must satisfy MatchAllTokens")
	}
}

func TestMatchSpansCaseInsensitiveAndMultiToken(t *testing.T) {
	assertSpans(t, "CommandPalette.go", "palette", []spanSpec{
		{"Command", false},
		{"Palette", true},
		{".go", false},
	})
	assertSpans(t, "Toggle Dark Theme", "theme toggle", []spanSpec{
		{"Toggle", true},
		{" Dark ", false},
		{"Theme", true},
	})
	// Overlapping tokens coalesce into one contiguous match span.
	assertSpans(t, "appearance", "ppe pea", []spanSpec{
		{"a", false},
		{"ppea", true},
		{"rance", false},
	})
	// Repeated matches in one string all highlight.
	assertSpans(t, "banana", "an", []spanSpec{
		{"b", false},
		{"anan", true},
		{"a", false},
	})
	// No hit returns a single unmatched span.
	assertSpans(t, "Settings", "xyz", []spanSpec{{"Settings", false}})
	if searchmatch.HasMatch("Settings", "xyz") {
		t.Fatal("unexpected HasMatch for missing token")
	}
	if searchmatch.MatchAllTokens("Toggle Dark Theme", "dark missing") {
		t.Fatal("MatchAllTokens must require every token")
	}
	if !searchmatch.MatchAllTokens("Toggle Dark Theme", "theme DARK") {
		t.Fatal("MatchAllTokens failed on case-insensitive multi-token query")
	}
}

func TestMatchSpansUnicodeCJKAndCaseFoldLengths(t *testing.T) {
	// Chinese / CJK substring and mixed Latin+CJK queries.
	assertSpans(t, "外观与显示 · Moon dark", "显示 moon", []spanSpec{
		{"外观与", false},
		{"显示", true},
		{" · ", false},
		{"Moon", true},
		{" dark", false},
	})
	assertSpans(t, "月之暗面 · 暖炭", "暗面", []spanSpec{
		{"月之", false},
		{"暗面", true},
		{" · 暖炭", false},
	})
	// Accented Latin & Cyrillic case-folding.
	assertSpans(t, "Café Résumé", "café", []spanSpec{
		{"Café", true},
		{" Résumé", false},
	})
	assertSpans(t, "Привет мир", "ПРИВЕТ", []spanSpec{
		{"Привет", true},
		{" мир", false},
	})
	// Unicode characters whose UTF-8 byte length differs under strings.ToLower
	// (Turkish dotted capital I U+0130, Kelvin sign U+212A) must never corrupt
	// UTF-8 boundaries or panic.
	assertSpans(t, "İstanbul Kelvin", "istanbul kelvin", []spanSpec{
		{"İstanbul", true},
		{" ", false},
		{"Kelvin", true},
	})
	// Emoji preserved cleanly alongside matched text.
	assertSpans(t, "🚀 Launch Palette", "launch", []spanSpec{
		{"🚀 ", false},
		{"Launch", true},
		{" Palette", false},
	})
}

func TestTextRenderingAcrossModes(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			query := ""
			style := searchmatch.HighlightDefault
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Padding(12).Background(tok.Surface.Canvas).Children(func() {
					searchmatch.Text(c, "Open Appearance Settings", query, searchmatch.Options{
						Color: tok.Text.Secondary,
						Style: style,
					})
				})
			}, 320, 60)

			if !tt.HasText("Open Appearance Settings") {
				t.Fatalf("missing plain text: %v", tt.Texts())
			}
			plainImg := tt.Image()

			query = "appear"
			tt.Frame()
			if !tt.HasText("Open Appearance Settings") {
				t.Fatalf("highlighted RichText broke accessible text: %v", tt.Texts())
			}
			hiImg := tt.Image()

			diffPixels := 0
			bounds := plainImg.Bounds()
			for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
				for x := bounds.Min.X; x < bounds.Max.X; x++ {
					if plainImg.RGBAAt(x, y) != hiImg.RGBAAt(x, y) {
						diffPixels++
					}
				}
			}
			if diffPixels == 0 {
				t.Fatalf("highlighted text rendered identically to plain text in %s mode", mode)
			}

			// HighlightWeightOnly must also render distinctly without background wash.
			style = searchmatch.HighlightWeightOnly
			tt.Frame()
			if !tt.HasText("Open Appearance Settings") {
				t.Fatalf("weight-only RichText broke accessible text: %v", tt.Texts())
			}
		})
	}
}

func TestBuildSpansRespectsStyleAndDefaults(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	var defaultSpans, weightOnlySpans []ui.Span
	ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		defaultSpans = searchmatch.BuildSpans(c, "Filter files", "file", searchmatch.Options{})
		weightOnlySpans = searchmatch.BuildSpans(c, "Filter files", "file", searchmatch.Options{
			Style: searchmatch.HighlightWeightOnly,
		})
	}, 200, 60)

	if len(defaultSpans) != 3 || defaultSpans[1].Text != "file" {
		t.Fatalf("unexpected default spans: %+v", defaultSpans)
	}
	if defaultSpans[1].Weight <= defaultSpans[0].Weight {
		t.Fatalf("matched span weight (%d) should exceed base weight (%d)", defaultSpans[1].Weight, defaultSpans[0].Weight)
	}
	if defaultSpans[1].Background.A == 0 {
		t.Fatal("HighlightDefault should apply a subtle selection surface background")
	}
	if len(weightOnlySpans) != 3 || weightOnlySpans[1].Background.A != 0 {
		t.Fatalf("HighlightWeightOnly should omit background fill: %+v", weightOnlySpans)
	}
}
