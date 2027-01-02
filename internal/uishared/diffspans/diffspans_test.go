package diffspans

import (
	"math"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
	"github.com/mira-lake/mila-ui/internal/uikernel/textdiffcore"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func formatWhitespaceText(text string, inserted bool) string {
	ws, _ := formatWhitespace(text, inserted)
	return ws
}

func TestFormatWhitespaceAndPalette(t *testing.T) {
	if got := formatWhitespaceText(" \t\r\n", false); got != "·→⏎" {
		t.Fatalf("formatWhitespace(deleted) = %q, want %q", got, "·→⏎")
	}
	if got := formatWhitespaceText(" \t\n", true); got != "·→⏎\n" {
		t.Fatalf("formatWhitespace(inserted) = %q, want %q", got, "·→⏎\n")
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			tok := theme.Resolve(mode, hc)
			pal := Palette(tok)
			if !pal.AddedText.IsSet() || !pal.AddedSurface.IsSet() || !pal.DeletedText.IsSet() || !pal.DeletedSurface.IsSet() {
				t.Fatalf("mode %s hc=%t produced unset palette colors: %+v", mode, hc, pal)
			}
			addBg := theme.Composite(pal.AddedSurface, tok.Surface.Canvas)
			delBg := theme.Composite(pal.DeletedSurface, tok.Surface.Canvas)
			addRatio := theme.ContrastRatio(pal.AddedText, addBg)
			delRatio := theme.ContrastRatio(pal.DeletedText, delBg)
			if addRatio < theme.ContrastNormalText || delRatio < theme.ContrastNormalText {
				t.Fatalf("mode %s hc=%t contrast too low: add=%.2f del=%.2f", mode, hc, addRatio, delRatio)
			}
			if mode == theme.AppearanceBlack {
				if want := tok.InlineWash(tok.Status.Success); pal.AddedSurface != want {
					t.Fatalf("OLED hc=%t AddedSurface = %v, want InlineWash %v", hc, pal.AddedSurface, want)
				}
			}
		}
	}
}

func TestPaletteNilAndMutedAppearances(t *testing.T) {
	if got := Palette(nil); got != (Colors{}) {
		t.Fatalf("Palette(nil) = %+v, want zero Colors", got)
	}
	if got := MutedPalette(nil); got != (Colors{}) {
		t.Fatalf("MutedPalette(nil) = %+v, want zero Colors", got)
	}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			tok := theme.Resolve(mode, hc)
			base := Palette(tok)
			muted := MutedPalette(tok)
			if muted.AddedText != theme.MutedDiffColor(base.AddedText) ||
				muted.AddedSurface != theme.MutedDiffColor(base.AddedSurface) ||
				muted.DeletedText != theme.MutedDiffColor(base.DeletedText) ||
				muted.DeletedSurface != theme.MutedDiffColor(base.DeletedSurface) {
				t.Fatalf("mode %s hc=%t MutedPalette = %+v, want MutedDiffColor of %+v", mode, hc, muted, base)
			}
			if !muted.AddedText.IsSet() || !muted.AddedSurface.IsSet() || !muted.DeletedText.IsSet() || !muted.DeletedSurface.IsSet() {
				t.Fatalf("mode %s hc=%t muted colors unset: %+v", mode, hc, muted)
			}
			if mode == theme.AppearanceBlack {
				wantDel := tok.Surface.Canvas.Mix(tok.Status.Danger.Mark, 0.30)
				if base.DeletedSurface != wantDel {
					t.Fatalf("OLED hc=%t DeletedSurface = %v, want %v", hc, base.DeletedSurface, wantDel)
				}
			}
		}
	}
}

func TestFormatWhitespaceUnicodeAndLineBreaks(t *testing.T) {
	// Non-ASCII spaces (NBSP, ideographic space) are not ASCII whitespace.
	for _, nonASCII := range []string{"\u00a0", "\u3000", "👨‍👩‍👧‍👦", "e\u0301"} {
		if got := formatWhitespaceText(nonASCII, false); got != nonASCII {
			t.Fatalf("formatWhitespace(%q) = %q", nonASCII, got)
		}
	}

	cases := []struct {
		in       string
		inserted bool
		want     string
	}{
		{"", false, ""},
		{"", true, ""},
		{"\r", false, "⏎"},
		{"\r", true, "⏎\n"},
		{"\r\n", false, "⏎"},
		{"\r\n", true, "⏎\n"},
		{"\r\r\n", false, "⏎⏎"},
		{"\r\r\n", true, "⏎\n⏎\n"},
		{" \t中文\u00a0e\u0301👨‍👩‍👧‍👦\n", false, "·→中文\u00a0e\u0301👨‍👩‍👧‍👦⏎"},
		{" \tمرحبا\r\nשלום", true, "·→مرحبا⏎\nשלום"},
	}
	for _, tc := range cases {
		got, n := formatWhitespace(tc.in, tc.inserted)
		if n != utf8.RuneCountInString(got) {
			t.Errorf("rune count of %q = %d, want %d", got, n, utf8.RuneCountInString(got))
		}
		if got != tc.want {
			t.Errorf("formatWhitespace(%q, %t) = %q, want %q", tc.in, tc.inserted, got, tc.want)
		}
		if utf8.ValidString(tc.in) && !utf8.ValidString(got) {
			t.Errorf("formatWhitespace(%q, %t) produced invalid UTF-8: %q", tc.in, tc.inserted, got)
		}
	}
}

func concatSpans(spans []ui.Span) string {
	var b strings.Builder
	for _, sp := range spans {
		b.WriteString(sp.Text)
	}
	return b.String()
}

func verifySpanAndMarkerInvariants(t *testing.T, segs []textdiffcore.Segment, spans []ui.Span, markers []Marker, startRune int, validInputs bool) {
	t.Helper()
	combined := concatSpans(spans)
	spanRunes := 0
	for i, sp := range spans {
		if validInputs && !utf8.ValidString(sp.Text) {
			t.Fatalf("span[%d] has invalid UTF-8: %q", i, sp.Text)
		}
		spanRunes += utf8.RuneCountInString(sp.Text)
	}
	var runes []rune
	totalRunes := spanRunes
	if validInputs {
		runes = []rune(combined)
		if len(runes) != spanRunes {
			t.Fatalf("concatenated rune count %d != sum of span rune counts %d", len(runes), spanRunes)
		}
		totalRunes = len(runes)
	}
	prevEnd := startRune
	prevID := -1
	for i, m := range markers {
		if m.ID <= prevID || m.ID >= len(segs) {
			t.Fatalf("marker[%d].ID = %d out of order (prev=%d len=%d)", i, m.ID, prevID, len(segs))
		}
		prevID = m.ID
		if m.StartRune < prevEnd || m.StartRune > m.EndRune || m.EndRune > startRune+totalRunes {
			t.Fatalf("marker[%d] bounds [%d,%d) invalid (prevEnd=%d total=%d start=%d)", i, m.StartRune, m.EndRune, prevEnd, totalRunes, startRune)
		}
		if gotLen, wantLen := m.EndRune-m.StartRune, utf8.RuneCountInString(m.Label); gotLen != wantLen {
			t.Fatalf("marker[%d] rune span length = %d, want label rune count %d (%q)", i, gotLen, wantLen, m.Label)
		}
		prevEnd = m.EndRune
		if validInputs {
			gotSlice := string(runes[m.StartRune-startRune : m.EndRune-startRune])
			if gotSlice != m.Label {
				t.Fatalf("marker[%d] rune slice = %q, want label %q", i, gotSlice, m.Label)
			}
		}
		if m.Role != ui.RoleDeletion && m.Role != ui.RoleInsertion {
			t.Fatalf("marker[%d] unexpected role %v", i, m.Role)
		}
	}
}

func TestBuildSpansEdgeCasesAndReconstruction(t *testing.T) {
	tok := theme.Resolve(theme.AppearanceBlack, true)

	// Empty segment slice across all display modes.
	for _, disp := range []Display{Combined, OriginalOnly, ReplacementOnly} {
		sp, mk := BuildSpans(nil, disp, tok, s.Attr{})
		if sp != nil || mk != nil {
			t.Fatalf("BuildSpans(nil, %v) = (%+v, %+v), want (nil, nil)", disp, sp, mk)
		}
	}

	// All-insert and all-delete projections return nil for the empty side.
	allInsert := []textdiffcore.Segment{{Kind: textdiffcore.Insert, Text: "added"}}
	if sp, mk := BuildSpans(allInsert, OriginalOnly, tok, s.Attr{}); sp != nil || mk != nil {
		t.Fatalf("OriginalOnly on all-insert = (%+v, %+v), want (nil, nil)", sp, mk)
	}
	allDelete := []textdiffcore.Segment{{Kind: textdiffcore.Delete, Text: "removed"}}
	if sp, mk := BuildSpans(allDelete, ReplacementOnly, tok, s.Attr{}); sp != nil || mk != nil {
		t.Fatalf("ReplacementOnly on all-delete = (%+v, %+v), want (nil, nil)", sp, mk)
	}

	// Whitespace-only edits and leading/trailing whitespace splits with startRune and muted=true and tok=nil.
	synthetic := []textdiffcore.Segment{
		{Kind: textdiffcore.Equal, Text: "prefix "},
		{Kind: textdiffcore.Delete, Text: " \t\r\n"},
		{Kind: textdiffcore.Insert, Text: "  \n"},
		{Kind: textdiffcore.Delete, Text: "  old\t"},
		{Kind: textdiffcore.Insert, Text: "\tnew  "},
		{Kind: textdiffcore.Equal, Text: " suffix"},
	}
	for _, muted := range []bool{false, true} {
		for _, tokCase := range []*theme.Tokens{nil, tok} {
			spans, markers := BuildSpansWith(synthetic, Combined, tokCase, s.FontSize(13), 17, muted)
			if len(markers) != 4 {
				t.Fatalf("muted=%t nilTok=%t markers = %d, want 4", muted, tokCase == nil, len(markers))
			}
			verifySpanAndMarkerInvariants(t, synthetic, spans, markers, 17, true)
			if markers[0].Label != "·→⏎" || markers[1].Label != "··⏎\n" {
				t.Fatalf("whitespace marker labels = (%q, %q)", markers[0].Label, markers[1].Label)
			}
			if markers[2].Label != "  old\t" || markers[3].Label != "\tnew  " {
				t.Fatalf("padded marker labels = (%q, %q)", markers[2].Label, markers[3].Label)
			}
		}
	}

	// Complex Unicode: emoji ZWJ, combining marks, CJK, RTL, and huge lines (fine + coarse budget).
	longBase := strings.Repeat("alpha beta gamma ", 600)
	pairs := []struct {
		name          string
		before, after string
		words         bool
	}{
		{"identical_empty", "", "", true},
		{"identical_text", "hello 🌍", "hello 🌍", true},
		{"all_insert", "", "新增内容 🚀\n第二行", true},
		{"all_delete", "删除旧内容 🗑️\r\n第二行", "", true},
		{"emoji_zwj", "family 👨‍👩‍👧‍👦 flag 🇺🇸 ok", "family 👩‍🚀 flag 🇯🇵 ok", true},
		{"combining_marks", "cafe\u0301 na\u0308ive", "café naïve", false},
		{"rtl_bidi", "hello مرحبا world", "hello שלום world", true},
		{"whitespace_only_change", "a   b\r\nc", "a\tb\nc", true},
		{"large_line_local_edit", longBase + "OLD" + longBase, longBase + "NEW" + longBase, true},
		{"large_line_coarse_budget", strings.Repeat("a ", 5000), strings.Repeat("b ", 5000), true},
	}
	for _, tc := range pairs {
		t.Run(tc.name, func(t *testing.T) {
			res, err := textdiffcore.Compare(tc.before, tc.after, tc.words)
			if err != nil {
				t.Fatalf("Compare error: %v", err)
			}
			origSpans, origMarkers := BuildSpans(res.Segments, OriginalOnly, tok, s.Attr{})
			if len(origMarkers) != 0 || concatSpans(origSpans) != tc.before {
				t.Fatalf("OriginalOnly mismatch: got len=%d markers=%d", len(concatSpans(origSpans)), len(origMarkers))
			}
			replSpans, replMarkers := BuildSpans(res.Segments, ReplacementOnly, tok, s.Attr{})
			if len(replMarkers) != 0 || concatSpans(replSpans) != tc.after {
				t.Fatalf("ReplacementOnly mismatch: got len=%d markers=%d", len(concatSpans(replSpans)), len(replMarkers))
			}
			combSpans, combMarkers := BuildSpansWith(res.Segments, Combined, tok, s.Attr{}, 5, false)
			verifySpanAndMarkerInvariants(t, res.Segments, combSpans, combMarkers, 5, true)
		})
	}
}

func TestBuildSpansAndPlaceMarkers(t *testing.T) {
	ui.TakeTurn(t)
	res, err := textdiffcore.Compare("hello old world", "hello new world", true)
	if err != nil {
		t.Fatal(err)
	}
	tok := theme.Resolve(theme.AppearanceDark, false)

	origSpans, origMarkers := BuildSpans(res.Segments, OriginalOnly, tok, s.Attr{})
	if len(origSpans) != 1 || origSpans[0].Text != "hello old world" || len(origMarkers) != 0 {
		t.Fatalf("OriginalOnly = (%+v, %+v)", origSpans, origMarkers)
	}
	replSpans, replMarkers := BuildSpans(res.Segments, ReplacementOnly, tok, s.Attr{})
	if len(replSpans) != 1 || replSpans[0].Text != "hello new world" || len(replMarkers) != 0 {
		t.Fatalf("ReplacementOnly = (%+v, %+v)", replSpans, replMarkers)
	}

	spans, markers := BuildSpans(res.Segments, Combined, tok, s.Attr{})
	if len(markers) != 2 {
		t.Fatalf("Combined markers = %d, want 2 (%+v)", len(markers), markers)
	}
	if markers[0].Role != ui.RoleDeletion || markers[1].Role != ui.RoleInsertion {
		t.Fatalf("marker roles = (%v, %v), want (Deletion, Insertion)", markers[0].Role, markers[1].Role)
	}

	var draws []MarkerDraw
	tt := ui.NewTester(func() {
		draws = PlaceMarkers(textmeasure.ShapeRichText(ui.Current(), spans, s.FontSize(14), 320, false), 14, markers)
	}, 360, 120)
	defer tt.Close()
	tt.Frame()
	internaltest.AssertClean(t, tt)

	if len(draws) != 2 {
		t.Fatalf("draws len = %d, want 2", len(draws))
	}
	for i, d := range draws {
		if !d.Valid || d.Bounds.W <= 0 || d.Bounds.H <= 0 {
			t.Fatalf("draw[%d] invalid bounds: %+v", i, d)
		}
	}
}

func TestPlaceMarkersMultilineRTLAndGuardEdges(t *testing.T) {
	ui.TakeTurn(t)
	tok := theme.Resolve(theme.AppearanceLight, false)

	sampleMarkers := []Marker{{ID: 0, Role: ui.RoleInsertion, Label: "abc", StartRune: 0, EndRune: 3}}
	if got := PlaceMarkers(nil, 14, sampleMarkers); got != nil {
		t.Fatalf("nil layout = %+v, want nil", got)
	}

	// Multiline explicit newlines + wrapping + trailing unmarked lines (LTR & RTL) with and without a window.
	ltrRes, err := textdiffcore.Compare(
		"line one old\nline two keep\nline three tail",
		"line one new\n\nline two keep\nline three tail extra",
		true,
	)
	if err != nil {
		t.Fatal(err)
	}
	ltrSpans, ltrMarkers := BuildSpans(ltrRes.Segments, Combined, tok, s.FontSize(14))

	rtlRes, err := textdiffcore.Compare(
		"مرحبا قديم\nسطر ثاني",
		"مرحبا جديد\n\nسطر ثاني",
		true,
	)
	if err != nil {
		t.Fatal(err)
	}
	rtlSpans, rtlMarkers := BuildSpans(rtlRes.Segments, Combined, tok, s.FontSize(14))

	var ltrDraws, rtlDraws, nilCtxDraws []MarkerDraw
	tt := ui.NewTester(func() {
		ltrDraws = PlaceMarkers(textmeasure.ShapeRichText(ui.Current(), ltrSpans, s.FontSize(14), 90, false), 14, ltrMarkers)
		rtlDraws = PlaceMarkers(textmeasure.ShapeRichText(ui.Current(), rtlSpans, s.FontSize(14), 180, true), 14, rtlMarkers)
		nilCtxDraws = PlaceMarkers(textmeasure.ShapeRichText(nil, ltrSpans, s.FontSize(14), 180, false), 14, ltrMarkers)
	}, 360, 240)
	defer tt.Close()
	tt.Frame()
	internaltest.AssertClean(t, tt)

	for name, draws := range map[string][]MarkerDraw{
		"ltr":    ltrDraws,
		"rtl":    rtlDraws,
		"nilCtx": nilCtxDraws,
	} {
		if len(draws) == 0 {
			t.Fatalf("%s: expected non-empty draws", name)
		}
		for i, d := range draws {
			if !d.Valid ||
				math.IsNaN(float64(d.Bounds.X)) || math.IsNaN(float64(d.Bounds.Y)) ||
				math.IsNaN(float64(d.Bounds.W)) || math.IsNaN(float64(d.Bounds.H)) ||
				d.Bounds.W <= 0 || d.Bounds.H <= 0 {
				t.Fatalf("%s draw[%d] invalid: %+v", name, i, d)
			}
		}
	}
}

func TestPlaceMarkersRTLInheritsWindowThemeFont(t *testing.T) {
	ui.TakeTurn(t)
	tok := theme.Resolve(theme.AppearanceLight, false)
	res, err := textdiffcore.Compare(
		"مرحبا بالعالم قديم هنا",
		"مرحبا بالعالم جديد هنا",
		true,
	)
	if err != nil {
		t.Fatal(err)
	}
	spans, markers := BuildSpans(res.Segments, Combined, tok, s.Attr{})
	customTheme := *tok.Native
	customTheme.Font = theme.DefaultMonoFont
	customTheme.FontSize = 24

	check := func(scope string, font *ui.Theme) {
		c := ui.Current()
		implicit := PlaceMarkers(textmeasure.ShapeRichText(c, spans, s.Attr{}, 260, true), font.FontSize, markers)
		explicit := PlaceMarkers(ui.ShapeRichTextWith(spans, s.Of(s.Font(font.Font), s.FontSize(font.FontSize)), ui.TextShape{Width: 260, RTL: true}), font.FontSize, markers)
		if len(implicit) == 0 || !slices.Equal(implicit, explicit) {
			t.Errorf("%s RTL markers = %+v, want %+v", scope, implicit, explicit)
		}
	}
	tt := ui.NewTester(func() {
		ui.Current().SetTheme(&customTheme)
		check("window", &customTheme)
		local := customTheme
		local.FontSize = 18
		ui.Themed(&local).Children(func() { check("local", &local) })
	}, 360, 240)
	defer tt.Close()
	tt.Frame()
	internaltest.AssertClean(t, tt)
}

func TestPlaceMarkersInLayout(t *testing.T) {
	ui.TakeTurn(t)
	spans := []ui.Span{{Text: "abc مرحبا 123\nשלום"}}
	markers := []Marker{
		{ID: 7, StartRune: 0, EndRune: 3},
		{ID: 7, StartRune: 4, EndRune: 9},
		{ID: 8, StartRune: 13, EndRune: 14},
		{ID: 9, StartRune: 99, EndRune: 100},
	}

	tt := ui.NewTester(func() {
		for _, rtl := range []bool{false, true} {
			for _, w := range []float32{80, 140, 240} {
				base := s.Of(s.FontSize(16), s.Font(theme.DefaultMonoFont))
				lay := ui.ShapeRichTextWith(spans, base, ui.TextShape{Width: w, RTL: rtl})
				if PlaceMarkers(lay, 16, nil) != nil {
					t.Error("expected nil for empty markers")
				}
				got := PlaceMarkers(lay, 16, markers)
				want := PlaceMarkers(textmeasure.ShapeRichText(ui.Current(), spans, base, w, rtl), 16, markers)
				if !slices.Equal(got, want) || len(got) != len(markers) {
					t.Errorf("width=%v RTL=%v got %+v, want %+v", w, rtl, got, want)
					continue
				}
				for i, m := range markers {
					if got[i].Marker != m || got[i].Valid != (i < 3) {
						t.Errorf("marker %d: %+v", i, got[i])
					}
				}
			}
		}
	}, 360, 240)
	defer tt.Close()
	internaltest.AssertClean(t, tt)
}

func BenchmarkFormatWhitespace(b *testing.B) {
	cases := []struct {
		name     string
		text     string
		inserted bool
	}{
		{"small-spaces", "    ", false},
		{"small-crlf-del", "\r\n\r\n", false},
		{"small-crlf-ins", "\r\n\r\n", true},
		{"1k-spaces", strings.Repeat(" ", 1024), false},
		{"1k-tabs", strings.Repeat("\t", 1024), false},
		{"1k-crlf-del", strings.Repeat("\r\n", 512), false},
		{"1k-crlf-ins", strings.Repeat("\r\n", 512), true},
		{"64k-spaces", strings.Repeat(" ", 65536), false},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_, _ = formatWhitespace(tc.text, tc.inserted)
			}
		})
	}
}

func BenchmarkBuildSpansWhitespace(b *testing.B) {
	tok := theme.Resolve(theme.AppearanceLight, false)
	segs := []textdiffcore.Segment{
		{Kind: textdiffcore.Equal, Text: "prefix"},
		{Kind: textdiffcore.Delete, Text: strings.Repeat(" ", 4096)},
		{Kind: textdiffcore.Insert, Text: strings.Repeat("\r\n", 1024)},
		{Kind: textdiffcore.Equal, Text: "suffix"},
	}
	b.ReportAllocs()
	for b.Loop() {
		_, _ = BuildSpans(segs, Combined, tok, s.Attr{})
	}
}

func TestPlaceMarkersNonFiniteFontSizeAndEmptySegments(t *testing.T) {
	t.Run("empty segments skipped", func(t *testing.T) {
		tok := theme.Resolve(theme.AppearanceLight, false)
		segs := []textdiffcore.Segment{
			{Kind: textdiffcore.Equal, Text: "left"},
			{Kind: textdiffcore.Delete, Text: ""},
			{Kind: textdiffcore.Insert, Text: ""},
			{Kind: textdiffcore.Equal, Text: "right"},
		}
		spans, markers := BuildSpans(segs, Combined, tok, s.Attr{})
		if len(markers) != 0 {
			t.Fatalf("empty Insert/Delete segments emitted markers: %+v", markers)
		}
		for i, sp := range spans {
			if sp.Text == "" {
				t.Fatalf("empty segment emitted empty span[%d]: %+v", i, sp)
			}
		}
	})

	t.Run("non-finite fontSize", func(t *testing.T) {
		ui.TakeTurn(t)
		multiSpans := []ui.Span{{Text: "abc\ndef"}}
		multiMarkers := []Marker{{ID: 1, Role: ui.RoleInsertion, Label: "\n", StartRune: 3, EndRune: 4}}
		tt := ui.NewTester(func() {
			lay := ui.ShapeRichTextWith(multiSpans, s.FontSize(14), ui.TextShape{Width: 200})
			for _, badSize := range []float32{
				float32(math.Inf(1)),
				float32(math.Inf(-1)),
				float32(math.NaN()),
			} {
				draws := PlaceMarkers(lay, badSize, multiMarkers)
				for i, d := range draws {
					if !d.Valid {
						continue
					}
					if math.IsNaN(float64(d.Bounds.X)) || math.IsNaN(float64(d.Bounds.W)) ||
						math.IsInf(float64(d.Bounds.X), 0) || math.IsInf(float64(d.Bounds.W), 0) {
						t.Fatalf("fontSize=%v draw[%d] produced non-finite bounds: %+v", badSize, i, d.Bounds)
					}
				}
			}
		}, 240, 80)
		defer tt.Close()
		internaltest.AssertClean(t, tt)
	})
}
