package searchmatch

import (
	"bytes"
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSpansForRangesSplitsAndGuardsBoundaries(t *testing.T) {
	tok := *theme.Resolve(theme.AppearanceDark, false)
	spans := SpansForRanges("alpha beta gamma", []SpanRange{
		{Start: 6, End: 10},
		{Start: 8, End: 12}, // overlapping: skipped
		{Start: 11, End: 16},
	}, tok, tok.Text.Primary, tok.Surface.Canvas)
	if len(spans) != 4 {
		t.Fatalf("len(spans) = %d, want 4: %+v", len(spans), spans)
	}
	want := []string{"alpha ", "beta", " ", "gamma"}
	for i, w := range want {
		if spans[i].Text != w {
			t.Fatalf("spans[%d].Text = %q, want %q", i, spans[i].Text, w)
		}
	}
}

func TestSpansForRangesSkipsInvalidUTF8AndClearsContrastAcrossModes(t *testing.T) {
	text := "中文match"
	tok := *theme.Resolve(theme.AppearanceBlack, false)
	spans := SpansForRanges(text, []SpanRange{
		{Start: 1, End: 4}, // mid-rune boundary: skipped
		{Start: 6, End: 11},
	}, tok, s.Color{}, s.Color{})
	if len(spans) != 2 || spans[0].Text != "中文" || spans[1].Text != "match" {
		t.Fatalf("unexpected UTF-8 spans: %+v", spans)
	}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		presets := theme.PresetsFor(mode)
		if len(presets) == 0 {
			presets = []theme.PresetInfo{{ID: theme.PresetMoon, Mode: mode, Name: "OLED"}}
		}
		for _, preset := range presets {
			for _, hc := range []bool{false, true} {
				opts := theme.AppearanceOptions{Mode: mode, HighContrast: hc}
				switch mode {
				case theme.AppearanceLight:
					opts.LightPreset = preset.ID
				case theme.AppearanceDark:
					opts.DarkPreset = preset.ID
				}
				tokens := *theme.ResolveOptions(opts, false)
				fills := []struct {
					name    string
					fill    s.Color
					resting bool
				}{
					{"canvas", tokens.Surface.Canvas, true},
					{"subtle", tokens.Surface.Subtle, true},
					{"base", tokens.Surface.Base, true},
					{"inset", tokens.Surface.Inset, true},
					{"hover", tokens.Surface.Hover, false},
					{"selection-raw", tokens.Selection.Surface, false},
					{"selection-hover-raw", tokens.Selection.SurfaceHover, false},
					{"selection-composited", theme.Composite(tokens.Selection.Surface, tokens.Surface.Canvas), false},
				}
				baseInks := []struct {
					name string
					ink  s.Color
				}{
					{"primary", tokens.Text.Primary},
					{"secondary", tokens.Text.Secondary},
					{"muted", tokens.Text.Muted},
				}
				for _, f := range fills {
					for _, bi := range baseInks {
						bg, ink := resolveRangeHighlight(&tokens, bi.ink, f.fill)
						ms := tokens.Selection.MatchSurface
						if bg.R != ms.R || bg.G != ms.G || bg.B != ms.B || bg.A == 0 || bg.A > ms.A {
							t.Fatalf("%s/%s hc=%t %s/%s bg = %v, want Selection.MatchSurface hue %v (0 < A <= %d)",
								mode, preset.Name, hc, f.name, bi.name, bg, ms, ms.A)
						}
						if preset.ID == theme.PresetMoon && bg != ms {
							t.Fatalf("%s/%s hc=%t %s/%s default preset trimmed bg = %v, want exact %v",
								mode, preset.Name, hc, f.name, bi.name, bg, ms)
						}
						opaqueRow := theme.Composite(f.fill, tokens.Surface.Canvas)
						eff := theme.Composite(bg, opaqueRow)
						if ratio := theme.ContrastRatio(ink, eff); ratio < theme.ContrastNormalText {
							t.Fatalf("%s/%s hc=%t %s/%s contrast %.2f < %.2f (ink=%v eff=%v)",
								mode, preset.Name, hc, f.name, bi.name, ratio, theme.ContrastNormalText, ink, eff)
						}
						if f.resting {
							hoverEff := theme.Composite(bg, theme.Composite(tokens.Surface.Hover, tokens.Surface.Canvas))
							if ratio := theme.ContrastRatio(ink, hoverEff); ratio < theme.ContrastNormalText {
								t.Fatalf("%s/%s hc=%t %s/%s hover-row contrast %.2f < %.2f (ink=%v hoverEff=%v)",
									mode, preset.Name, hc, f.name, bi.name, ratio, theme.ContrastNormalText, ink, hoverEff)
							}
						}
						if f.resting || isSelectionRowFill(&tokens, f.fill) {
							selPressCanvas := theme.Composite(bg, theme.Composite(tokens.Selection.SurfacePressed, tokens.Surface.Canvas))
							if ratio := theme.ContrastRatio(ink, selPressCanvas); ratio < theme.ContrastNormalText {
								t.Fatalf("%s/%s hc=%t %s/%s sel-pressed-canvas contrast %.2f < %.2f (ink=%v eff=%v)",
									mode, preset.Name, hc, f.name, bi.name, ratio, theme.ContrastNormalText, ink, selPressCanvas)
							}
							selPressRaised := theme.Composite(bg, theme.Composite(tokens.Selection.SurfacePressed, tokens.Surface.Raised))
							if ratio := theme.ContrastRatio(ink, selPressRaised); ratio < theme.ContrastNormalText {
								t.Fatalf("%s/%s hc=%t %s/%s sel-pressed-raised contrast %.2f < %.2f (ink=%v eff=%v)",
									mode, preset.Name, hc, f.name, bi.name, ratio, theme.ContrastNormalText, ink, selPressRaised)
							}
						}
					}
				}
			}
		}
	}
}

func TestSpansForRangesRendersAcrossModes(t *testing.T) {
	near := func(a, b uint8) bool {
		if a > b {
			return a-b <= 1
		}
		return b-a <= 1
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			for _, rowKind := range []string{"canvas", "hover", "selection"} {
				t.Run(fmt.Sprintf("%s/hc=%t/%s", mode, hc, rowKind), func(t *testing.T) {
					ui.TakeTurn(t)
					optsSig := ui.NewSignal(theme.AppearanceOptions{Mode: mode, HighContrast: hc})
					useQuery := ui.NewSignal(false)
					var rowEl ui.Element
					var tok *theme.Tokens
					fillFor := func(tk *theme.Tokens) s.Color {
						switch rowKind {
						case "hover":
							return tk.Surface.Hover
						case "selection":
							return tk.Selection.Surface
						default:
							return tk.Surface.Canvas
						}
					}
					tt := ui.NewTester(func() {
						toks := theme.AdoptOptions(optsSig)
						tok = toks.Peek()
						ui.Column().Style(
							s.Width(s.Fill),
							s.Height(s.Fill),
							s.Padding(8),
							s.Background(func() s.Color { return toks.Get().Surface.Canvas }),
						).Children(func() {
							rowEl = ui.Box().Style(
								s.Width(s.Fill),
								s.Padding(6),
								s.Background(func() s.Color { return fillFor(toks.Get()) }),
							).Children(func() {
								ui.Spans(func() []ui.Span {
									tk := *toks.Get()
									ranges := []SpanRange{{Start: 6, End: 10}}
									if useQuery.Get() {
										ranges = Compile("BETA", ModeSubstring).Ranges("alpha beta")
									}
									return SpansForRanges("alpha beta", ranges, tk, tk.Text.Primary, fillFor(&tk))
								})
							})
						})
					}, 200, 56)
					t.Cleanup(func() {
						internaltest.AssertClean(t, tt)
						tt.Close()
					})

					rowFill := fillFor(tok)
					opaqueRow := theme.Composite(rowFill, tok.Surface.Canvas)
					wantWash := theme.Composite(tok.Selection.MatchSurface, opaqueRow)
					img := tt.Image()
					useQuery.Set(true)
					tt.Frame()
					if !bytes.Equal(img.Pix, tt.Image().Pix) {
						t.Fatal("query highlight pixels differ from explicit ranges")
					}
					rb := rowEl.Bounds()
					found := false
					for y := int(rb.Y); y < int(rb.Y+rb.H) && !found; y++ {
						for x := int(rb.X); x < int(rb.X+rb.W); x++ {
							px := img.RGBAAt(x, y)
							if near(px.R, wantWash.R) && near(px.G, wantWash.G) && near(px.B, wantWash.B) &&
								(px.R != opaqueRow.R || px.G != opaqueRow.G || px.B != opaqueRow.B) {
								found = true
								break
							}
						}
					}
					if !found {
						t.Fatalf("mode %s hc=%t row=%s missing rendered MatchSurface wash %v on row %v", mode, hc, rowKind, wantWash, opaqueRow)
					}
				})
			}
		}
	}
}

func TestHighlightChoosesHighestPassingOpacity(t *testing.T) {
	tok := *theme.Resolve(theme.AppearanceDark, false)
	tok.Surface.Canvas = s.RGB(150, 41, 46)
	tok.Surface.Hover = s.RGB(249, 64, 95)
	tok.Selection.SurfacePressed = tok.Surface.Hover
	tok.Selection.MatchSurface = theme.WithAlpha8(s.RGB(24, 153, 195), 160)
	bg, ink := resolveRangeHighlight(&tok, tok.Text.Primary, tok.Surface.Canvas)
	bgs, n := collectHighlightBackdrops(&tok, bg, tok.Surface.Canvas)
	if !clearsContrast(ink, theme.ContrastNormalText, bgs[:n]...) {
		t.Fatalf("alpha %d contrast %f", bg.A, minContrast(ink, bgs[:n]...))
	}
	for a := int(bg.A) + 1; a <= int(tok.Selection.MatchSurface.A); a++ {
		bgs, n := collectHighlightBackdrops(&tok, theme.WithAlpha8(bg, uint8(a)), tok.Surface.Canvas)
		if clearsContrast(selectHighlightInk(&tok, tok.Text.Primary, bgs[:n]), theme.ContrastNormalText, bgs[:n]...) {
			t.Fatalf("alpha %d also passes", a)
		}
	}
}

func TestSpansForRangesSkipsBackwardAndInvalid(t *testing.T) {
	tok := *theme.Resolve(theme.AppearanceDark, false)
	got := SpansForRanges("abcdef", []SpanRange{{Start: 4, End: 6}, {Start: 0, End: 2}}, tok, tok.Text.Primary, tok.Surface.Canvas)
	if len(got) != 2 || got[0].Text != "abcd" || got[1].Text != "ef" {
		t.Fatalf("backward ranges: %v", got)
	}
	got = SpansForRanges("abcdef", []SpanRange{{Start: -1, End: 2}, {Start: 2, End: 2}, {Start: 4, End: 7}}, tok, tok.Text.Primary, tok.Surface.Canvas)
	if len(got) != 1 || got[0].Text != "abcdef" {
		t.Fatalf("invalid ranges: %v", got)
	}
}
