package overlaychrome_test

import (
	"image/color"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/helptipcore"
	"github.com/mira-lake/mila-ui/internal/uishared/overlaychrome"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHairlineStaysAtHeaderViewportEdge(t *testing.T) {
	ui.TakeTurn(t)
	header, body := ui.NewScrollState(), ui.NewScrollState()
	base := *theme.Resolve(theme.AppearanceDark, false)
	base.Border.Separator = s.RGB(255, 0, 0)
	tokens := ui.NewSignal(&base)
	tt := ui.NewTester(func() {
		theme.AdoptTokens(tokens)
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			title := ui.ScrollView().TrackScroll(header).Style(s.Height(40), s.NoShrink(true))
			title.Children(func() { ui.Box().Style(s.Size(200, 180)) })
			overlaychrome.ScrolledHairline(title, body, tokens)
			ui.ScrollView().TrackScroll(body).Style(s.Grow(1), s.MinHeight(0)).Children(func() { ui.Box().Style(s.Size(200, 240)) })
		})
	}, 240, 140)
	defer tt.Close()
	tt.Frame()
	body.ScrollTo(0, 25)
	tt.Frame()
	for _, y := range []float32{0, 12, 60} {
		header.ScrollTo(0, y)
		tt.Frame()
		if got := ui.Untrack(header.Y); got != y {
			t.Fatalf("header offset = %v, want %v", got, y)
		}
		img := tt.Image()
		for row := 0; row < 40; row++ {
			if red := img.RGBAAt(100, row) == (color.RGBA{255, 0, 0, 255}); red != (row == 39) {
				t.Errorf("offset %v: unexpected pixel at row %d: %v", y, row, img.RGBAAt(100, row))
			}
		}
	}
}

func TestHairlineReaderChanges(t *testing.T) {
	ui.TakeTurn(t)
	body := ui.NewScrollState()
	base := *theme.Resolve(theme.AppearanceDark, false)
	base.Border.Separator = s.RGB(255, 0, 0)
	tokens := ui.NewSignal(&base)
	tt := ui.NewTester(func() {
		theme.AdoptTokens(ui.NewSignal(&base))
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			title := ui.Row().Style(s.Height(40))
			overlaychrome.ScrolledHairline(title, body, tokens)
			ui.ScrollView().TrackScroll(body).Style(s.Grow(1), s.MinHeight(0)).Children(func() { ui.Box().Style(s.Size(200, 240)) })
		})
	}, 240, 140)
	defer tt.Close()
	pixel := func() color.RGBA {
		tt.Frame()
		return tt.Image().RGBAAt(100, 39)
	}
	top := pixel()
	body.ScrollTo(0, 25)
	tt.Frame()
	red := pixel()
	if red != (color.RGBA{255, 0, 0, 255}) {
		t.Fatalf("initial separator = %v", red)
	}
	other := base
	other.Native = theme.Resolve(theme.AppearanceLight, false).Native
	tokens.Set(&other)
	if got := pixel(); got == red || got == top {
		t.Errorf("native override: got %v, want native separator", got)
	}
	tokens.Set(nil)
	if got := pixel(); got == top {
		t.Errorf("missing fallback separator")
	}
	body.ScrollTo(0, 0)
	tt.Frame()
	if got := pixel(); got != top {
		t.Errorf("top after nil reader = %v, want %v", got, top)
	}
	if len(tt.Untracked())+len(tt.StaticEffects()) != 0 {
		t.Errorf("untracked reads %v, static effects %v", tt.Untracked(), tt.StaticEffects())
	}
}

func TestShortcutLabelWrapsToAvailableWidth(t *testing.T) {
	ui.TakeTurn(t)
	const label = "Show hidden files 12345"
	width := ui.NewSignal(float32(240))
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(width)).Children(func() {
			overlaychrome.HelpShortcutRows(nil, []overlaychrome.HelpShortcut{
				{Label: prop.Str(label), Keys: []string{"K"}},
			}, func(key string) { ui.Text(key) })
		})
	}, 260, 240)
	defer tt.Close()
	tt.Frame()
	wide, ok := tt.Find(label)
	if !ok {
		t.Fatal("missing label")
	}
	for _, w := range []float32{60, 42} {
		width.Set(w)
		tt.Frame()
		r, ok := tt.Find(label)
		if !ok || r.W > w || r.H <= wide.H {
			t.Errorf("label at %v = %+v, want wrapped within row (single line height %v)", w, r, wide.H)
		}
	}
}

func TestTitleStackReadsEachTextOncePerChange(t *testing.T) {
	ui.TakeTurn(t)
	value := ui.NewSignal("One")
	var titles, subtitles int
	tt := ui.NewTester(func() {
		overlaychrome.TitleStack(func() string {
			titles++
			return value.Get()
		}, func() string {
			subtitles++
			return value.Get() + " subtitle"
		}, nil)
	}, 240, 120)
	defer tt.Close()
	tt.Frame()
	titles, subtitles = 0, 0
	value.Set("Two")
	tt.Frame()
	if titles != 1 || subtitles != 1 || !tt.HasText("Two subtitle") {
		t.Errorf("title reads %d, subtitle reads %d, texts %v", titles, subtitles, tt.Texts())
	}
}

func TestChromeNonFiniteDimensions(t *testing.T) {
	ui.TakeTurn(t)
	for _, bad := range []float32{float32(math.NaN()), float32(math.Inf(1))} {
		var tile, action ui.Element
		tt := ui.NewTester(func() {
			ui.Column().Style(s.Size(200, 140)).Children(func() {
				tile = overlaychrome.IconTile(nil, nil, false, bad)
				overlaychrome.ActionFooter(nil, func() float32 { return bad }, func() { action = ui.Box().Style(s.Size(20)) })
			})
		}, 200, 140)
		tt.Frame()
		if r := tile.Bounds(); r.W != 36 || r.H != 36 {
			t.Errorf("size %v: tile = %+v", bad, r)
		}
		if r := action.Bounds(); r.X != 180 {
			t.Errorf("padding %v: action = %+v", bad, r)
		}
		tt.Close()
	}
}

func TestTinyTileContainsGlyph(t *testing.T) {
	ui.TakeTurn(t)
	icon, err := ui.ParseSVG([]byte(`<svg viewBox="0 0 10 10"><rect width="10" height="10" fill="currentColor"/></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	base := *theme.Resolve(theme.AppearanceDark, false)
	base.Text.Secondary = s.RGB(255, 0, 0)
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(10)).Children(func() { overlaychrome.IconTile(ui.NewSignal(&base), icon, false, 8) })
	}, 60, 60)
	defer tt.Close()
	tt.Frame()
	img := tt.Image()
	red := color.RGBA{255, 0, 0, 255}
	if img.RGBAAt(14, 14) != red || img.RGBAAt(14, 18) == red || img.RGBAAt(18, 14) == red {
		t.Errorf("glyph center and outside pixels = %v, %v, %v", img.RGBAAt(14, 14), img.RGBAAt(14, 18), img.RGBAAt(18, 14))
	}
}

func codeRuns() []helptipcore.InlineRun {
	runs := make([]helptipcore.InlineRun, 100)
	for i := range runs {
		runs[i] = helptipcore.InlineRun{Kind: helptipcore.RunCode, Text: "key"}
	}
	return runs
}

func TestInlineStyleAllocationsDoNotScaleWithRepeatedCode(t *testing.T) {
	tok := theme.Resolve(theme.AppearanceDark, false)
	runs := codeRuns()
	allocs := func(n int) float64 {
		return testing.AllocsPerRun(10, func() { overlaychrome.HelpInlineSpans(*tok, runs[:n]) })
	}
	if one, many := allocs(1), allocs(len(runs)); many > one+1 {
		t.Errorf("allocations for one code run = %v, repeated = %v", one, many)
	}
}

func BenchmarkHelpInlineSpans(b *testing.B) {
	tok := theme.Resolve(theme.AppearanceDark, false)
	runs := codeRuns()
	b.ReportAllocs()
	for b.Loop() {
		overlaychrome.HelpInlineSpans(*tok, runs)
	}
}

func TestChromeMissingTokenValue(t *testing.T) {
	ui.TakeTurn(t)
	tokens := ui.NewSignal[*theme.Tokens](nil)
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			overlaychrome.IconTile(tokens, nil, false, 36)
			overlaychrome.TitleStack(prop.Str("Title"), nil, tokens)
			overlaychrome.HelpShortcutRows(tokens, []overlaychrome.HelpShortcut{{Label: prop.Str("Open"), Note: prop.Str("Press `K`")}}, nil)
			overlaychrome.ActionFooter(tokens, nil, nil)
		})
	}, 260, 260)
	defer tt.Close()
	tt.Frame()
	tokens.Set(theme.Resolve(theme.AppearanceDark, false))
	tt.Frame()
	if !tt.HasText("Title") || !tt.HasText("Open") {
		t.Fatal(tt.Texts())
	}
}

func TestHelpSectionHeadingAndShortcutRowsHandleNilText(t *testing.T) {
	ui.TakeTurn(t)
	tok := theme.Resolve(theme.AppearanceLight, false)
	tokens := ui.NewSignal(tok)
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			overlaychrome.HelpSectionHeading(tokens, nil)
			overlaychrome.HelpShortcutRows(tokens, []overlaychrome.HelpShortcut{
				{Label: nil, Keys: []string{"K"}, Note: nil},
			}, func(k string) { ui.Text(k) })
		})
	}, 240, 120)
	defer tt.Close()
	tt.Frame()
	if !tt.HasText("K") {
		t.Fatalf("expected key label rendered alongside nil heading/label: %v", tt.Texts())
	}
}
