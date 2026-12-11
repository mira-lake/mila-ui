package searchmatch_test

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func assertClean(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if got := tt.Untracked(); len(got) > 0 {
		t.Errorf("untracked signal reads: %v", got)
	}
	if got := tt.OwnedWrites(); len(got) > 0 {
		t.Errorf("owned signal writes: %v", got)
	}
	if got := tt.StaticEffects(); len(got) > 0 {
		t.Errorf("static effects: %v", got)
	}
	if got := tt.StoreWrites(); len(got) > 0 {
		t.Errorf("store writes: %v", got)
	}
}

type spanSpec struct {
	text    string
	matched bool
}

func assertSpansForQuery(t *testing.T, text string, q searchmatch.Query, label string, want []spanSpec) {
	t.Helper()
	got := q.Spans(text)
	if text == "" {
		if len(got) != 0 {
			t.Fatalf("%s(%q) = %+v, want nil/empty", label, text, got)
		}
		return
	}
	var rebuilt strings.Builder
	pos := 0
	for i, sp := range got {
		if sp.Start != pos || sp.End <= sp.Start || sp.End > len(text) {
			t.Fatalf("%s(%q) span[%d] invalid bounds %+v (expected start=%d)", label, text, i, sp, pos)
		}
		piece := text[sp.Start:sp.End]
		if !utf8.ValidString(piece) {
			t.Fatalf("%s(%q) span[%d] split UTF-8 rune: %q", label, text, i, piece)
		}
		if i > 0 && got[i-1].Matched == sp.Matched {
			t.Fatalf("%s(%q) adjacent spans not coalesced: %+v", label, text, got)
		}
		rebuilt.WriteString(piece)
		pos = sp.End
	}
	if pos != len(text) || rebuilt.String() != text {
		t.Fatalf("%s(%q) did not cover full text: rebuilt=%q", label, text, rebuilt.String())
	}
	if len(got) != len(want) {
		t.Fatalf("%s(%q) len=%d (%+v), want %d (%+v)", label, text, len(got), got, len(want), want)
	}
	for i := range want {
		piece := text[got[i].Start:got[i].End]
		if piece != want[i].text || got[i].Matched != want[i].matched {
			t.Fatalf("%s(%q) span[%d] = (%q, %t), want (%q, %t)",
				label, text, i, piece, got[i].Matched, want[i].text, want[i].matched)
		}
	}
}

func assertSpans(t *testing.T, text, query string, want []spanSpec) {
	t.Helper()
	assertSpansForQuery(t, text, searchmatch.Compile(query, searchmatch.ModeTokens), fmt.Sprintf("MatchSpans(%q)", query), want)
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
	if !searchmatch.ContainsSubstring("Appearance", "   ") {
		t.Fatal("blank query must satisfy ContainsSubstring")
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

func TestModeSubstringVsModeTokensSemantics(t *testing.T) {
	qSub := searchmatch.Compile("  foo bar  ", searchmatch.ModeSubstring)
	qTok := searchmatch.Compile("  foo bar  ", searchmatch.ModeTokens)

	if qSub.Mode() != searchmatch.ModeSubstring || qTok.Mode() != searchmatch.ModeTokens {
		t.Fatalf("unexpected modes: sub=%v tok=%v", qSub.Mode(), qTok.Mode())
	}
	if qSub.Empty() || qTok.Empty() {
		t.Fatal("non-blank queries must not report Empty")
	}

	// Out-of-order path matches ModeTokens (CommandPalette) but NOT ModeSubstring (FileTree/Picker).
	if qSub.MatchAll("bar/foo") || qSub.MatchAny("bar/foo") {
		t.Fatal("ModeSubstring must not match out-of-order tokens in bar/foo")
	}
	if !qTok.MatchAll("bar/foo") {
		t.Fatal("ModeTokens should match out-of-order tokens in bar/foo")
	}
	assertSpansForQuery(t, "bar/foo", qSub, "ModeSubstring", []spanSpec{{"bar/foo", false}})
	assertSpansForQuery(t, "bar/foo", qTok, "ModeTokens", []spanSpec{
		{"bar", true},
		{"/", false},
		{"foo", true},
	})

	// Contiguous substring matches identically in both filter and span generation.
	if !qSub.MatchAll("src/FOO BAR/index.go") || !searchmatch.ContainsSubstring("src/FOO BAR/index.go", "foo bar") {
		t.Fatal("ModeSubstring failed to match contiguous substring")
	}
	assertSpansForQuery(t, "src/FOO BAR/index.go", qSub, "ModeSubstring", []spanSpec{
		{"src/", false},
		{"FOO BAR", true},
		{"/index.go", false},
	})
	if got := searchmatch.MatchSubstringSpans("a foo bar b", "foo bar"); len(got) != 3 || !got[1].Matched {
		t.Fatalf("MatchSubstringSpans unexpected result: %+v", got)
	}
}

func TestMatchSpansUnicodeSimpleFoldAndVariableUTF8(t *testing.T) {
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
	// Greek final sigma (ς U+03C2) <-> medial sigma (σ U+03C3) <-> capital sigma (Σ U+03A3).
	assertSpans(t, "λόγος κόσμος", "ΟΣ", []spanSpec{
		{"λόγ", false},
		{"ος", true},
		{" κόσμ", false},
		{"ος", true},
	})
	assertSpans(t, "ΛΌΓΟΣ", "ος", []spanSpec{
		{"ΛΌΓ", false},
		{"ΟΣ", true},
	})
	if !searchmatch.ContainsSubstring("λόγος", "ΟΣ") || !searchmatch.HasMatch("ΛΌΓΟΣ", "ος") {
		t.Fatal("Greek final sigma equivalence failed in predicate helpers")
	}
	// Long s (ſ U+017F) <-> ASCII s/S.
	assertSpans(t, "Congreſs", "ss", []spanSpec{
		{"Congre", false},
		{"ſs", true},
	})
	if !searchmatch.ContainsSubstring("Congreſs", "SS") || !searchmatch.ContainsSubstring("Congress", "ſ") {
		t.Fatal("long s simple-fold equivalence failed")
	}
	// Accented Latin & Cyrillic case-folding.
	assertSpans(t, "Café Résumé", "café", []spanSpec{
		{"Café", true},
		{" Résumé", false},
	})
	assertSpans(t, "Привет мир", "ПРИВЕТ", []spanSpec{
		{"Привет", true},
		{" мир", false},
	})
	// Variable-length UTF-8 characters (Turkish dotted capital I U+0130, Kelvin sign U+212A).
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

func TestLinearOverlappingMatchScale(t *testing.T) {
	haystack := strings.Repeat("a", 8000)
	needle := strings.Repeat("a", 4000)
	q := searchmatch.Compile(needle, searchmatch.ModeSubstring)
	if !q.MatchAll(haystack) {
		t.Fatal("expected match on repeated characters")
	}
	spans := q.Spans(haystack)
	if len(spans) != 1 || spans[0].Start != 0 || spans[0].End != len(haystack) || !spans[0].Matched {
		t.Fatalf("expected single coalesced match span, got %+v", spans)
	}
}

func TestTextRenderingAcrossModes(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			ui.TakeTurn(t)
			modeSig := ui.NewSignal(mode)
			querySig := ui.NewSignal("")
			styleSig := ui.NewSignal(searchmatch.HighlightDefault)

			tt := ui.NewTester(func() {
				tok := theme.Adopt(modeSig)
				ui.Column().Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.Padding(12),
					s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
				).Children(func() {
					searchmatch.TextFunc(func() (string, searchmatch.Query, searchmatch.Options) {
						return "Open Appearance Settings",
							searchmatch.Compile(querySig.Get(), searchmatch.ModeTokens),
							searchmatch.Options{
								Color: tok.Get().Text.Secondary,
								Style: styleSig.Get(),
							}
					})
				})
			}, 320, 60)
			t.Cleanup(func() {
				assertClean(t, tt)
				tt.Close()
			})

			if !tt.HasText("Open Appearance Settings") {
				t.Fatalf("missing plain text: %v", tt.Texts())
			}
			plainImg := tt.Image()

			querySig.Set("appear")
			tt.Frame()
			if !tt.HasText("Open Appearance Settings") {
				t.Fatalf("highlighted spans broke accessible text: %v", tt.Texts())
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
			styleSig.Set(searchmatch.HighlightWeightOnly)
			tt.Frame()
			if !tt.HasText("Open Appearance Settings") {
				t.Fatalf("weight-only spans broke accessible text: %v", tt.Texts())
			}
			weightImg := tt.Image()
			weightDiff := 0
			for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
				for x := bounds.Min.X; x < bounds.Max.X; x++ {
					if hiImg.RGBAAt(x, y) != weightImg.RGBAAt(x, y) {
						weightDiff++
					}
				}
			}
			if weightDiff == 0 {
				t.Fatalf("HighlightWeightOnly rendered identically to HighlightDefault in %s mode", mode)
			}
		})
	}
}

func TestWrapAndMaxLinesPrecedencePlainAndRich(t *testing.T) {
	longText := "Alpha beta gamma delta epsilon zeta eta theta iota kappa lambda mu nu xi omicron pi rho sigma tau"
	measureHeight := func(query string, wrap bool, maxLines int) float32 {
		t.Helper()
		ui.TakeTurn(t)
		modeSig := ui.NewSignal(theme.AppearanceDark)
		tt := ui.NewTester(func() {
			theme.Adopt(modeSig)
			ui.Column().Style(s.Width(140)).Children(func() {
				searchmatch.Text(longText, query, searchmatch.Options{
					Wrap:     wrap,
					MaxLines: maxLines,
				})
			})
		}, 160, 400)
		t.Cleanup(func() {
			assertClean(t, tt)
			tt.Close()
		})
		r, ok := tt.Find(longText)
		if !ok || r.H <= 0 {
			t.Fatalf("missing rendered text (query=%q wrap=%v maxLines=%d): %+v", query, wrap, maxLines, r)
		}
		return r.H
	}

	for _, query := range []string{"", "alpha delta"} {
		kind := "plain"
		if query != "" {
			kind = "rich"
		}
		t.Run(kind, func(t *testing.T) {
			hNoWrap0 := measureHeight(query, false, 0)
			hNoWrap2 := measureHeight(query, false, 2)
			hWrap1 := measureHeight(query, true, 1)
			hWrap2 := measureHeight(query, true, 2)
			hWrapAll := measureHeight(query, true, 0)

			// Wrap=false must ALWAYS remain single-line even when MaxLines > 1.
			if hNoWrap2 != hNoWrap0 {
				t.Fatalf("Wrap=false MaxLines=2 height %.1f != single-line height %.1f", hNoWrap2, hNoWrap0)
			}
			// Wrap=true MaxLines=1 must clamp to one line.
			if hWrap1 > hNoWrap0+1 {
				t.Fatalf("Wrap=true MaxLines=1 height %.1f exceeded single-line height %.1f", hWrap1, hNoWrap0)
			}
			// Wrap=true MaxLines=2 must be taller than 1 line and shorter than unbounded wrap.
			if hWrap2 <= hWrap1+2 {
				t.Fatalf("Wrap=true MaxLines=2 height %.1f did not wrap to 2 lines (1-line=%.1f)", hWrap2, hWrap1)
			}
			if hWrapAll <= hWrap2+2 {
				t.Fatalf("Wrap=true MaxLines=0 height %.1f did not exceed 2-line height %.1f", hWrapAll, hWrap2)
			}
		})
	}
}

func TestBuildSpansRespectsStyleAndThemeMicroRadius(t *testing.T) {
	for _, tc := range []struct {
		name   string
		radius theme.RadiusStyle
	}{
		{"sharp", theme.RadiusSharp},
		{"compact", theme.RadiusCompact},
		{"soft", theme.RadiusSoft},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tok := theme.ResolveOptions(theme.AppearanceOptions{Mode: theme.AppearanceDark, Radius: tc.radius}, false)
			wantRadius := tok.Radius.Micro
			defaultSpans := searchmatch.BuildSpans(tok, "Filter files", "file", searchmatch.Options{})
			weightOnlySpans := searchmatch.BuildSpans(tok, "Filter files", "file", searchmatch.Options{
				Style: searchmatch.HighlightWeightOnly,
			})

			if len(defaultSpans) != 3 || defaultSpans[1].Text != "file" {
				t.Fatalf("unexpected default spans: %+v", defaultSpans)
			}
			baseRes := s.Resolve(defaultSpans[0].Style)
			matchRes := s.Resolve(defaultSpans[1].Style)
			if matchRes.FontWeight() <= baseRes.FontWeight() {
				t.Fatalf("matched span weight (%d) should exceed base weight (%d)", matchRes.FontWeight(), baseRes.FontWeight())
			}
			if matchRes.Background().A == 0 {
				t.Fatal("HighlightDefault should apply a subtle selection surface background")
			}
			if got := matchRes.Radius(); got != wantRadius {
				t.Fatalf("matched span radius = %g, want tok.Radius.Micro (%g)", got, wantRadius)
			}
			if len(weightOnlySpans) != 3 {
				t.Fatalf("unexpected weight-only spans: %+v", weightOnlySpans)
			}
			if got := s.Resolve(weightOnlySpans[1].Style).Background(); got.A != 0 {
				t.Fatalf("HighlightWeightOnly should omit background fill: %+v", got)
			}
		})
	}
}
