package diffspans_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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

	if len(draws) != 2 {
		t.Fatalf("draws len = %d, want 2", len(draws))
	}
	for i, d := range draws {
		if !d.Valid || d.Bounds.W <= 0 || d.Bounds.H <= 0 {
			t.Fatalf("draw[%d] invalid bounds: %+v", i, d)
		}
	}
}
