package diffspans_test

import (
	"math"
	"strings"
	"testing"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
	"github.com/mira-lake/mila-ui/internal/uikernel/textdiffcore"
	"github.com/mira-lake/mila-ui/internal/uishared/diffspans"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFormatWhitespaceAndPalette(t *testing.T) {
	if got := diffspans.FormatWhitespace(" \t\r\n", false); got != "·→⏎" {
		t.Fatalf("FormatWhitespace(deleted) = %q, want %q", got, "·→⏎")
	}
	if got := diffspans.FormatWhitespace(" \t\n", true); got != "·→⏎\n" {
		t.Fatalf("FormatWhitespace(inserted) = %q, want %q", got, "·→⏎\n")
	}
	if !diffspans.IsWhitespaceOnly(" \t\r\n") || diffspans.IsWhitespaceOnly(" a ") {
		t.Fatal("IsWhitespaceOnly mismatch")
	}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			tok := theme.Resolve(mode, hc)
			pal := diffspans.Palette(tok)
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
	if got := diffspans.Palette(nil); got != (diffspans.Colors{}) {
		t.Fatalf("Palette(nil) = %+v, want zero Colors", got)
	}
	if got := diffspans.MutedPalette(nil); got != (diffspans.Colors{}) {
		t.Fatalf("MutedPalette(nil) = %+v, want zero Colors", got)
	}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			tok := theme.Resolve(mode, hc)
			base := diffspans.Palette(tok)
			muted := diffspans.MutedPalette(tok)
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
	if !diffspans.IsWhitespaceOnly("") {
		t.Fatal("IsWhitespaceOnly(\"\") = false, want true")
	}
	// Non-ASCII spaces (NBSP, ideographic space) are not ASCII whitespace.
	for _, nonASCII := range []string{"\u00a0", "\u3000", "👨‍👩‍👧‍👦", "e\u0301"} {
		if diffspans.IsWhitespaceOnly(nonASCII) {
			t.Fatalf("IsWhitespaceOnly(%q) = true, want false", nonASCII)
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
		got := diffspans.FormatWhitespace(tc.in, tc.inserted)
		if got != tc.want {
			t.Errorf("FormatWhitespace(%q, %t) = %q, want %q", tc.in, tc.inserted, got, tc.want)
		}
		if utf8.ValidString(tc.in) && !utf8.ValidString(got) {
			t.Errorf("FormatWhitespace(%q, %t) produced invalid UTF-8: %q", tc.in, tc.inserted, got)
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

func verifySpanAndMarkerInvariants(t *testing.T, segs []textdiffcore.Segment, spans []ui.Span, markers []diffspans.Marker, startRune int, validInputs bool) {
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
	for _, disp := range []diffspans.Display{diffspans.Combined, diffspans.OriginalOnly, diffspans.ReplacementOnly} {
		sp, mk := diffspans.BuildSpans(nil, disp, tok, s.Attr{})
		if sp != nil || mk != nil {
			t.Fatalf("BuildSpans(nil, %v) = (%+v, %+v), want (nil, nil)", disp, sp, mk)
		}
	}

	// All-insert and all-delete projections return nil for the empty side.
	allInsert := []textdiffcore.Segment{{Kind: textdiffcore.Insert, Text: "added"}}
	if sp, mk := diffspans.BuildSpans(allInsert, diffspans.OriginalOnly, tok, s.Attr{}); sp != nil || mk != nil {
		t.Fatalf("OriginalOnly on all-insert = (%+v, %+v), want (nil, nil)", sp, mk)
	}
	allDelete := []textdiffcore.Segment{{Kind: textdiffcore.Delete, Text: "removed"}}
	if sp, mk := diffspans.BuildSpans(allDelete, diffspans.ReplacementOnly, tok, s.Attr{}); sp != nil || mk != nil {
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
			spans, markers := diffspans.BuildSpansWith(synthetic, diffspans.Combined, tokCase, s.FontSize(13), 17, muted)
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
			origSpans, origMarkers := diffspans.BuildSpans(res.Segments, diffspans.OriginalOnly, tok, s.Attr{})
			if len(origMarkers) != 0 || concatSpans(origSpans) != tc.before {
				t.Fatalf("OriginalOnly mismatch: got len=%d markers=%d", len(concatSpans(origSpans)), len(origMarkers))
			}
			replSpans, replMarkers := diffspans.BuildSpans(res.Segments, diffspans.ReplacementOnly, tok, s.Attr{})
			if len(replMarkers) != 0 || concatSpans(replSpans) != tc.after {
				t.Fatalf("ReplacementOnly mismatch: got len=%d markers=%d", len(concatSpans(replSpans)), len(replMarkers))
			}
			combSpans, combMarkers := diffspans.BuildSpansWith(res.Segments, diffspans.Combined, tok, s.Attr{}, 5, false)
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

	origSpans, origMarkers := diffspans.BuildSpans(res.Segments, diffspans.OriginalOnly, tok, s.Attr{})
	if len(origSpans) != 1 || origSpans[0].Text != "hello old world" || len(origMarkers) != 0 {
		t.Fatalf("OriginalOnly = (%+v, %+v)", origSpans, origMarkers)
	}
	replSpans, replMarkers := diffspans.BuildSpans(res.Segments, diffspans.ReplacementOnly, tok, s.Attr{})
	if len(replSpans) != 1 || replSpans[0].Text != "hello new world" || len(replMarkers) != 0 {
		t.Fatalf("ReplacementOnly = (%+v, %+v)", replSpans, replMarkers)
	}

	spans, markers := diffspans.BuildSpans(res.Segments, diffspans.Combined, tok, s.Attr{})
	if len(markers) != 2 {
		t.Fatalf("Combined markers = %d, want 2 (%+v)", len(markers), markers)
	}
	if markers[0].Role != ui.RoleDeletion || markers[1].Role != ui.RoleInsertion {
		t.Fatalf("marker roles = (%v, %v), want (Deletion, Insertion)", markers[0].Role, markers[1].Role)
	}

	var draws []diffspans.MarkerDraw
	tt := ui.NewTester(func() {
		draws = diffspans.PlaceMarkers(ui.Current(), spans, s.FontSize(14), 320, 14, false, markers)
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

	// Guard edges: empty markers, empty spans, non-positive width.
	sampleSpans := []ui.Span{{Text: "abc"}}
	sampleMarkers := []diffspans.Marker{{ID: 0, Role: ui.RoleInsertion, Label: "abc", StartRune: 0, EndRune: 3}}
	if got := diffspans.PlaceMarkers(nil, sampleSpans, s.FontSize(14), 100, 14, false, nil); got != nil {
		t.Fatalf("empty markers = %+v, want nil", got)
	}
	if got := diffspans.PlaceMarkers(nil, nil, s.FontSize(14), 100, 14, false, sampleMarkers); got != nil {
		t.Fatalf("empty spans = %+v, want nil", got)
	}
	if got := diffspans.PlaceMarkers(nil, sampleSpans, s.FontSize(14), 0, 14, false, sampleMarkers); got != nil {
		t.Fatalf("zero width = %+v, want nil", got)
	}
	if got := diffspans.PlaceMarkers(nil, sampleSpans, s.FontSize(14), -20, 14, false, sampleMarkers); got != nil {
		t.Fatalf("negative width = %+v, want nil", got)
	}

	// Multiline explicit newlines + wrapping + trailing unmarked lines (LTR & RTL) + nil context fallback.
	ltrRes, err := textdiffcore.Compare(
		"line one old\nline two keep\nline three tail",
		"line one new\n\nline two keep\nline three tail extra",
		true,
	)
	if err != nil {
		t.Fatal(err)
	}
	ltrSpans, ltrMarkers := diffspans.BuildSpans(ltrRes.Segments, diffspans.Combined, tok, s.FontSize(14))

	rtlRes, err := textdiffcore.Compare(
		"مرحبا قديم\nسطر ثاني",
		"مرحبا جديد\n\nسطر ثاني",
		true,
	)
	if err != nil {
		t.Fatal(err)
	}
	rtlSpans, rtlMarkers := diffspans.BuildSpans(rtlRes.Segments, diffspans.Combined, tok, s.FontSize(14))

	var ltrDraws, rtlDraws, nilCtxDraws []diffspans.MarkerDraw
	tt := ui.NewTester(func() {
		ltrDraws = diffspans.PlaceMarkers(ui.Current(), ltrSpans, s.FontSize(14), 90, 14, false, ltrMarkers)
		rtlDraws = diffspans.PlaceMarkers(ui.Current(), rtlSpans, s.FontSize(14), 180, 14, true, rtlMarkers)
		nilCtxDraws = diffspans.PlaceMarkers(nil, ltrSpans, s.FontSize(14), 180, 14, false, ltrMarkers)
	}, 360, 240)
	defer tt.Close()
	tt.Frame()
	internaltest.AssertClean(t, tt)

	for name, draws := range map[string][]diffspans.MarkerDraw{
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
