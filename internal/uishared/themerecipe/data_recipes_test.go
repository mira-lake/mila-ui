package themerecipe_test

import (
	"bytes"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/codeblockcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func syntheticTokens() []*theme.Tokens {
	base := *theme.Resolve(theme.AppearanceLight, false)
	// Assign distinct sentinel colors so any swapped role or branch mismatch fails immediately.
	base.Surface.Canvas = s.RGB(11, 12, 13)
	base.Surface.Base = s.RGB(21, 22, 23)
	base.Surface.Hover = s.RGB(31, 32, 33)
	base.Surface.Overlay = s.RGB(41, 42, 43)
	base.Surface.OverlayOpaque = s.RGB(51, 52, 53)
	base.Surface.Scrim = s.RGB(61, 62, 63)
	base.Surface.Inverse = s.RGB(71, 72, 73)
	base.Selection.Surface = s.RGB(81, 82, 83)
	base.Selection.SurfacePressed = s.RGB(84, 85, 86)
	base.Selection.TextSurface = s.RGB(87, 88, 89)
	base.Selection.Border = s.RGB(91, 92, 93)
	base.Selection.Outline = s.RGB(94, 95, 96)
	base.Border.Hairline = s.RGB(101, 102, 103)
	base.Border.Subtle = s.RGB(104, 105, 106)
	base.Border.Base = s.RGB(107, 108, 109)
	base.Border.Control = s.RGB(110, 111, 112)
	base.Border.Floating = s.RGB(113, 114, 115)
	base.Border.Strong = s.RGB(116, 117, 118)
	base.Action.GhostBorderPressed = s.RGB(121, 122, 123)
	base.Text.Primary = s.RGB(131, 132, 133)
	base.Text.Secondary = s.RGB(134, 135, 136)
	base.Text.Muted = s.RGB(137, 138, 139)
	base.Text.OnInverse = s.RGB(141, 142, 143)
	base.Disabled.Surface = s.RGB(151, 152, 153)
	base.Disabled.Border = s.RGB(154, 155, 156)
	base.Disabled.Icon = s.RGB(157, 158, 159)
	base.Disabled.Text = s.RGB(160, 161, 162)
	base.Focus.Ring = s.RGB(171, 172, 173)
	base.Focus.Halo = s.RGB(174, 175, 176)
	base.Focus.Width = 2.5
	base.Focus.Offset = 1.5
	base.Progress.Track = s.RGB(181, 182, 183)
	base.Progress.Active = s.RGB(184, 185, 186)
	base.Progress.ActiveDim = s.RGB(187, 188, 189)
	base.Progress.Complete = s.RGB(190, 191, 192)
	base.Chart.Grid = s.RGB(201, 202, 203)
	base.Chart.Baseline = s.RGB(204, 205, 206)
	base.Accent.Blue.Mark = s.RGB(211, 212, 213)
	base.Accent.Blue.Border = s.RGB(214, 215, 216)
	base.Accent.Blue.SurfacePressed = s.RGB(217, 218, 219)
	base.Status.Neutral.SurfaceHover = s.RGB(221, 222, 223)

	var out []*theme.Tokens
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack, ""} {
		for _, flag := range []string{"none", "hc", "g", "f", "s", "shadows", "trans", "all"} {
			tok := base
			tok.Mode = mode
			tok.HighContrast = flag == "hc" || flag == "all"
			tok.Traits = theme.AppearanceTraits{
				StrongBorders:       flag == "g" || flag == "all",
				FlatRestingSurfaces: flag == "f" || flag == "all",
				StrokeElevation:     flag == "s" || flag == "all",
				SuppressShadows:     flag == "shadows" || flag == "all",
			}
			tok.ReduceTransparency = flag == "trans" || flag == "all"
			out = append(out, &tok)
		}
	}
	return out
}

func renderStylePixels(attr s.Attr) []byte {
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Padding(8)).Children(func() {
			ui.Box().Style(s.Size(96, 48), attr).Children(func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(200, 180, 160)))
			})
		})
	}, 128, 72)
	defer tt.Close()
	return bytes.Clone(tt.Image().Pix)
}

func TestAnnotationRecipes(t *testing.T) {
	if got := themerecipe.ReaderScopeFrame(nil); got != (s.Attr{}) {
		t.Fatalf("nil ReaderScopeFrame = %v", got)
	}
	if got := themerecipe.ReviewCardStyle(nil, true, false); got != (s.Attr{}) {
		t.Fatalf("nil ReviewCardStyle = %v", got)
	}
	for _, stroke := range []bool{false, true} {
		tok := *theme.Resolve(theme.AppearanceDark, false)
		tok.Traits.StrokeElevation = stroke
		tok.Border.Hairline = s.RGB(101, 102, 103)
		tok.Border.Base = s.RGB(107, 108, 109)
		tok.Selection.Surface = s.RGB(81, 82, 83)
		tok.Selection.Border = s.RGB(91, 92, 93)
		tok.Focus.Ring = s.RGB(171, 172, 173)

		var wantScope s.Attr
		if stroke {
			wantScope = s.Of(
				s.Padding(14),
				s.Radius(tok.Radius.Card),
				s.BorderWidth(theme.BorderWidthBase),
				s.BorderColor(tok.Border.Hairline),
			)
		}
		gotScope := themerecipe.ReaderScopeFrame(&tok)
		if !stroke && gotScope != (s.Attr{}) {
			t.Fatalf("expected empty scope attr when StrokeElevation=false")
		}
		if !bytes.Equal(renderStylePixels(gotScope), renderStylePixels(wantScope)) {
			t.Fatalf("ReaderScopeFrame pixel mismatch for stroke=%t", stroke)
		}
		for _, sel := range []bool{false, true} {
			for _, rtl := range []bool{false, true} {
				bg, edge := s.Transparent, tok.Border.Base
				bw, pad := s.BorderWidth(1), s.Padding(12)
				if sel {
					bg, edge = tok.Selection.Surface, tok.Selection.Border
					if stroke {
						edge = tok.Focus.Ring
						if rtl {
							bw, pad = s.BorderWidth(1, 3, 1, 1), s.Padding(12, 10, 12, 12)
						} else {
							bw, pad = s.BorderWidth(1, 1, 1, 3), s.Padding(12, 12, 12, 10)
						}
					}
				}
				want := s.Of(pad, s.Radius(tok.Radius.Card), bw, s.BorderColor(edge), s.Background(bg))
				got := themerecipe.ReviewCardStyle(&tok, sel, rtl)
				if !bytes.Equal(renderStylePixels(got), renderStylePixels(want)) {
					t.Fatalf("ReviewCardStyle pixel mismatch for stroke=%t sel=%t rtl=%t", stroke, sel, rtl)
				}
			}
		}
	}
}

func TestChartRecipes(t *testing.T) {
	if got := themerecipe.ChartEmphasisSurface(nil); got != (s.Color{}) {
		t.Fatalf("nil ChartEmphasisSurface = %v", got)
	}
	custom := s.P3(0.8, 0.2, 0.3)
	tone := theme.Tone{
		Surface:        s.RGB(10, 20, 30),
		SurfaceHover:   s.RGB(40, 50, 60),
		SurfacePressed: s.RGB(70, 80, 90),
		Border:         s.RGB(100, 110, 120),
	}
	for _, tok := range syntheticTokens() {
		wantEmph := tok.Surface.Hover
		if tok.Traits.FlatRestingSurfaces {
			wantEmph = tok.Selection.Surface
		}
		if got := themerecipe.ChartEmphasisSurface(tok); got != wantEmph {
			t.Fatalf("ChartEmphasisSurface mismatch for F=%t", tok.Traits.FlatRestingSurfaces)
		}

		if got, want := themerecipe.ChartBarFill(tok, custom, true, true), custom.Mix(tok.Surface.Canvas, .78).Mix(tok.Surface.Canvas, .24); got != want {
			t.Fatalf("ChartBarFill mismatch: got=%v want=%v", got, want)
		}
		if got, want := themerecipe.ChartLineDimColor(tok, custom), custom.Mix(tok.Surface.Canvas, chartcore.LineDimFactor(tok.Traits.FlatRestingSurfaces)); got != want {
			t.Fatalf("ChartLineDimColor mismatch: got=%v want=%v", got, want)
		}
		if got, want := themerecipe.ChartPieSectorFill(tok, custom, true, true), custom.Mix(tok.Surface.Canvas, .15); got != want {
			t.Fatalf("ChartPieSectorFill selected mismatch")
		}
		if got, want := themerecipe.ChartPieSectorFill(tok, custom, true, false), custom.Mix(tok.Surface.Canvas, .52); got != want {
			t.Fatalf("ChartPieSectorFill unselected mismatch")
		}
		wantSparkDim := float32(.58)
		if tok.Traits.FlatRestingSurfaces {
			wantSparkDim = .35
		}
		if got, want := themerecipe.ChartSparklineBarFill(tok, custom, true), custom.Mix(tok.Surface.Canvas, wantSparkDim); got != want {
			t.Fatalf("ChartSparklineBarFill mismatch for F=%t", tok.Traits.FlatRestingSurfaces)
		}

		for _, overlay := range []bool{false, true} {
			for _, grad := range []bool{false, true} {
				for _, multi := range []bool{false, true} {
					for _, dimmed := range []bool{false, true} {
						plan := themerecipe.ChartAreaFill(tok, tone, overlay, grad, multi, dimmed, 0.2, 0.8)
						if plan.DrawGradient == plan.DrawSolid {
							t.Fatalf("area fill mode not mutually exclusive: %+v", plan)
						}
						if tok.Traits.FlatRestingSurfaces && overlay {
							from := tone.Border.Mix(tone.SurfacePressed, .35)
							if grad {
								from = tone.Border
							}
							if multi {
								from = tone.SurfacePressed.Mix(tone.Border, .25)
							}
							if dimmed {
								from = tone.Surface
							}
							to := s.Transparent
							wantFrom, wantTo := from.MixOklab(to, 0.2), from.MixOklab(to, 0.8)
							if !plan.DrawGradient || plan.From != wantFrom || plan.To != wantTo {
								t.Fatalf("oled overlay mismatch: got=%+v", plan)
							}
						}
					}
				}
			}
		}
	}
	tok := theme.Resolve(theme.AppearanceBlack, false)
	if n := testing.AllocsPerRun(100, func() {
		_ = themerecipe.ChartBarFill(tok, custom, true, true)
		_ = themerecipe.ChartAreaFill(tok, tone, true, false, true, false, 0, 1)
		_ = themerecipe.ChartLineDimColor(tok, custom)
		_ = themerecipe.ChartPieSectorFill(tok, custom, true, false)
		_ = themerecipe.ChartSparklineBarFill(tok, custom, true)
	}); n != 0 {
		t.Fatalf("chart recipes allocated %g", n)
	}
}

func TestCodeAndDiffRecipes(t *testing.T) {
	if got := themerecipe.CodeHighlight(nil, true, false, codeblockcore.Style("mila"), ""); got != (themerecipe.CodeHighlightPlan{}) {
		t.Fatalf("nil CodeHighlight = %+v", got)
	}
	tone := theme.Tone{Mark: s.RGB(10, 200, 30), SurfacePressed: s.RGB(5, 80, 15)}
	for _, tok := range syntheticTokens() {
		plan := themerecipe.CodeHighlight(tok, true, false, codeblockcore.Style("mila"), "")
		wantMarks := codeblockcore.UseGutterMarks(true, false, codeblockcore.Style("mila"), "", tok.Traits.FlatRestingSurfaces)
		if plan.DrawGutterMarks != wantMarks {
			t.Fatalf("CodeHighlight DrawGutterMarks mismatch for F=%t: %+v", tok.Traits.FlatRestingSurfaces, plan)
		}
		if wantMarks && plan.GutterMark != tok.Focus.Ring {
			t.Fatalf("CodeHighlight gutter mark color = %v want %v", plan.GutterMark, tok.Focus.Ring)
		}
		if !wantMarks {
			wantWash := tok.Accent.Blue.SurfacePressed
			if tok.Traits.FlatRestingSurfaces {
				wantWash = tok.Selection.TextSurface
			}
			if plan.LineWash != wantWash {
				t.Fatalf("CodeHighlight line wash = %v want %v", plan.LineWash, wantWash)
			}
		}
		wantPulseBase, wantPulseWash := tok.Accent.Blue.Mark, tok.Accent.Blue.SurfacePressed
		switch {
		case tok.Mode == theme.AppearanceLight:
			wantPulseWash = tok.Selection.SurfacePressed
		case tok.Traits.FlatRestingSurfaces:
			wantPulseBase, wantPulseWash = tok.Focus.Ring, tok.Selection.TextSurface
		}
		if plan.PulseBase != wantPulseBase || plan.PulseWash != wantPulseWash {
			t.Fatalf("CodeHighlight pulse mismatch for mode=%q F=%t: %+v", tok.Mode, tok.Traits.FlatRestingSurfaces, plan)
		}

		wantWord := tone.SurfacePressed
		if tok.Traits.FlatRestingSurfaces {
			wantWord = theme.WithAlpha8(tone.Mark, 64)
		}
		if got := themerecipe.DiffWordOverlay(tok, tone); got != wantWord {
			t.Fatalf("DiffWordOverlay mismatch for F=%t", tok.Traits.FlatRestingSurfaces)
		}

		wantRest, wantBright := tok.Border.Base, tok.Border.Strong
		if tok.Traits.FlatRestingSurfaces && !tok.HighContrast {
			wantRest, wantBright = tok.Border.Strong, tok.Text.Secondary
		}
		if rest, bright := themerecipe.DiffStatsPendingInks(tok); rest != wantRest || bright != wantBright {
			t.Fatalf("DiffStatsPendingInks mismatch for F=%t HC=%t", tok.Traits.FlatRestingSurfaces, tok.HighContrast)
		}
	}

	// Zero Focus.Ring on flat resting surfaces must keep gutter-mark mode active.
	zeroFocus := *theme.Resolve(theme.AppearanceBlack, false)
	zeroFocus.Focus.Ring = s.Color{}
	zeroPlan := themerecipe.CodeHighlight(&zeroFocus, true, false, codeblockcore.Style("mila"), "")
	if !zeroPlan.DrawGutterMarks || zeroPlan.GutterMark != (s.Color{}) || zeroPlan.LineWash != (s.Color{}) {
		t.Fatalf("CodeHighlight zero Focus.Ring = %+v, want DrawGutterMarks=true with zero GutterMark/LineWash", zeroPlan)
	}

	sel, scroll := themerecipe.CodeSyntaxChromeAlpha(s.RGB(10, 20, 30), s.RGB(40, 50, 60))
	if sel != theme.WithAlpha8(s.RGB(10, 20, 30), codeblockcore.SelectionAlpha) ||
		scroll != theme.WithAlpha8(s.RGB(40, 50, 60), codeblockcore.ScrollbarAlpha) {
		t.Fatalf("CodeSyntaxChromeAlpha mismatch")
	}
	hov, prs := themerecipe.CodeChromeAccentStates(s.RGB(10, 20, 30), s.RGB(200, 210, 220))
	if hov != s.RGB(10, 20, 30).Mix(s.RGB(200, 210, 220), .1) || prs != s.RGB(10, 20, 30).Mix(s.RGB(200, 210, 220), .2) {
		t.Fatalf("CodeChromeAccentStates mismatch")
	}
	if readable := themerecipe.CodeReadableInk(s.RGB(40, 40, 40), s.RGB(30, 30, 30), s.RGB(240, 240, 240)); theme.ContrastRatio(readable, s.RGB(30, 30, 30)) < theme.ContrastNormalText {
		t.Fatalf("CodeReadableInk failed contrast: %v", readable)
	}
}

func TestCompareRecipes(t *testing.T) {
	if got := themerecipe.CompareDivider(nil, false); got != (themerecipe.CompareDividerPlan{}) {
		t.Fatalf("nil CompareDivider = %+v", got)
	}
	for _, tok := range syntheticTokens() {
		for _, dis := range []bool{false, true} {
			got := themerecipe.CompareDivider(tok, dis)
			wantHalo := tok.Focus.Halo
			if !tok.HighContrast {
				wantHalo = s.Color{}
			}
			if got.Focus.Halo != wantHalo {
				t.Fatalf("CompareDivider focus halo mismatch for HC=%t dis=%t", tok.HighContrast, dis)
			}
			if dis {
				if got.LineCore != tok.Disabled.Border || got.HandleFill != tok.Disabled.Surface {
					t.Fatalf("CompareDivider disabled mismatch")
				}
				continue
			}
			wantCase := tok.Surface.OverlayOpaque
			if tok.Mode == theme.AppearanceDark {
				wantCase = tok.Surface.Scrim
			} else if tok.Traits.FlatRestingSurfaces {
				wantCase = tok.Surface.Canvas
			}
			wantEdge := tok.Border.Floating
			if tok.Traits.StrongBorders {
				wantEdge = tok.Border.Strong
			}
			if got.LineCase != wantCase || got.HandleEdge != wantEdge || got.PeekEdge != wantEdge {
				t.Fatalf("CompareDivider enabled mismatch for mode=%q F=%t G=%t", tok.Mode, tok.Traits.FlatRestingSurfaces, tok.Traits.StrongBorders)
			}
		}
	}
}

func TestScaleMeterProgressTableTerrainRecipes(t *testing.T) {
	native := ui.DarkTheme()
	native.Accent = s.RGB(12, 130, 240)
	native.Focus = s.RGB(200, 120, 40)
	native.TextMuted = s.RGB(90, 95, 100)

	base := s.RGB(20, 20, 20)
	fill := s.RGB(40, 180, 90)
	if got := themerecipe.HeatmapDimmedFill(base, fill); got != base.Mix(fill, 0.2) {
		t.Fatalf("HeatmapDimmedFill mismatch")
	}
	if got := themerecipe.HeatmapDimmedZeroOutline(base, fill); got != base.Mix(fill, 0.35) {
		t.Fatalf("HeatmapDimmedZeroOutline mismatch")
	}
	if got := themerecipe.TerrainFacetEmphasis(fill, base, true, true); got != fill.Mix(base, .28).Mix(base, .25) {
		t.Fatalf("TerrainFacetEmphasis mismatch")
	}

	tok := *theme.Resolve(theme.AppearanceDark, false)
	tok.Focus.Ring = s.Palette.Focus
	tok.Disabled.Text = s.Palette.TextMuted
	if got, want := themerecipe.HeatmapInteractiveFill(&tok, native, fill, true, true), fill.Mix(native.Focus, 0.4); got != want {
		t.Fatalf("HeatmapInteractiveFill pressed symbolic mismatch")
	}
	if got, want := themerecipe.HeatmapInteractiveFill(&tok, native, fill, true, false), fill.Mix(native.Focus, 0.2); got != want {
		t.Fatalf("HeatmapInteractiveFill hovered symbolic mismatch")
	}
	if got, want := themerecipe.CapacityGlossFill(&tok, native, s.Palette.Accent), native.Accent.Mix(tok.Text.Primary, .12); got != want {
		t.Fatalf("CapacityGlossFill symbolic override mismatch")
	}
	if got, want := themerecipe.CapacityGlossFill(&tok, native, s.Color{}), tok.Accent.Blue.Mark.Mix(tok.Text.Primary, .12); got != want {
		t.Fatalf("CapacityGlossFill fallback mismatch")
	}

	ringDefault := themerecipe.ProgressRingColors(&tok, native, s.Color{})
	if ringDefault.Track != tok.Progress.Track || ringDefault.Complete != tok.Progress.Active ||
		ringDefault.Active != tok.Progress.ActiveDim || ringDefault.ActiveDim != tok.Progress.Complete {
		t.Fatalf("ProgressRingColors default mismatch: %+v", ringDefault)
	}
	ringCustom := themerecipe.ProgressRingColors(&tok, native, s.Palette.Accent)
	if ringCustom.Complete != native.Accent ||
		ringCustom.Active != tok.Progress.Track.Mix(native.Accent, .76) ||
		ringCustom.ActiveDim != tok.Progress.Track.Mix(native.Accent, .52) {
		t.Fatalf("ProgressRingColors custom mismatch: %+v", ringCustom)
	}

	muted := themerecipe.StatusSegmentDisabledMix(native.Accent, native.TextMuted)
	if muted != native.Accent.Mix(native.TextMuted, .48) {
		t.Fatalf("StatusSegmentDisabledMix mismatch")
	}

	tone := theme.Tone{SurfaceHover: s.RGB(10, 20, 30), SurfacePressed: s.RGB(40, 50, 60)}
	for _, st := range syntheticTokens() {
		wantRow := st.Surface.Base
		if st.Traits.FlatRestingSurfaces {
			wantRow = s.Transparent
		}
		if got := themerecipe.TableRowBaseSurface(st); got != wantRow {
			t.Fatalf("TableRowBaseSurface mismatch for F=%t", st.Traits.FlatRestingSurfaces)
		}
		wantNeutral := st.Surface.Hover
		wantToned := tone.SurfaceHover
		if st.Traits.FlatRestingSurfaces {
			wantNeutral = st.Status.Neutral.SurfaceHover
			wantToned = tone.SurfacePressed
		}
		if got := themerecipe.TableValueBarFill(st, true, tone); got != wantNeutral {
			t.Fatalf("TableValueBarFill neutral mismatch for F=%t", st.Traits.FlatRestingSurfaces)
		}
		if got := themerecipe.TableValueBarFill(st, false, tone); got != wantToned {
			t.Fatalf("TableValueBarFill toned mismatch for F=%t", st.Traits.FlatRestingSurfaces)
		}
	}
}

func TestRecorderRecipes(t *testing.T) {
	native := ui.DarkTheme()
	native.Accent = s.RGB(40, 120, 240)
	native.Text = s.RGB(235, 235, 235)
	native.Border = s.RGB(70, 70, 70)

	if mark, minA, maxA := themerecipe.RecorderPulseStyle(nil, native); mark != (s.Color{}) || minA != 0 || maxA != 0 {
		t.Fatalf("nil RecorderPulseStyle = (%v, %v, %v)", mark, minA, maxA)
	}
	symTok := *theme.Resolve(theme.AppearanceDark, false)
	symTok.Accent.Blue.Mark = s.Palette.Accent
	if mark, _, _ := themerecipe.RecorderPulseStyle(&symTok, native); mark != native.Accent {
		t.Fatalf("RecorderPulseStyle symbolic mark = %v want %v", mark, native.Accent)
	}

	for _, tok := range syntheticTokens() {
		mark, minA, maxA := themerecipe.RecorderPulseStyle(tok, native)
		wantMin, wantMax := float32(0.04), float32(0.22)
		if tok.Traits.StrokeElevation {
			wantMin, wantMax = 0.08, 0.32
		}
		if mark != tok.Accent.Blue.Mark || minA != wantMin || maxA != wantMax {
			t.Fatalf("RecorderPulseStyle mismatch for S=%t: got=(%v,%v,%v) want=(%v,%v,%v)", tok.Traits.StrokeElevation, mark, minA, maxA, tok.Accent.Blue.Mark, wantMin, wantMax)
		}

		wantRec := tok.Accent.Blue.Border
		if tok.HighContrast {
			wantRec = tok.Accent.Blue.Mark
		}
		if got := themerecipe.RecorderRecordingEdge(tok, false, false); got != wantRec {
			t.Fatalf("RecorderRecordingEdge resting mismatch for HC=%t", tok.HighContrast)
		}
		if got := themerecipe.RecorderRecordingEdge(tok, true, false); got != tok.Accent.Blue.Mark {
			t.Fatalf("RecorderRecordingEdge hovered mismatch")
		}

		for _, dis := range []bool{false, true} {
			for _, hov := range []bool{false, true} {
				for _, prs := range []bool{false, true} {
					wantEdge := s.Transparent
					if tok.Traits.StrokeElevation {
						switch {
						case dis:
							wantEdge = tok.Disabled.Border
						case prs:
							wantEdge = tok.Action.GhostBorderPressed
						case hov:
							wantEdge = tok.Border.Strong
						default:
							wantEdge = tok.Border.Subtle
						}
					}
					if got := themerecipe.RecorderSoftEdge(tok, dis, hov, prs); got != wantEdge {
						t.Fatalf("RecorderSoftEdge mismatch for S=%t dis=%t hov=%t prs=%t", tok.Traits.StrokeElevation, dis, hov, prs)
					}
				}
			}
		}

		muted, ink := themerecipe.RecorderWaveformInks(tok, native)
		wantMuted := tok.Chart.Grid
		if tok.HighContrast {
			wantMuted = tok.Chart.Baseline
		}
		if muted != wantMuted || ink != tok.Text.Primary {
			t.Fatalf("RecorderWaveformInks mismatch for HC=%t", tok.HighContrast)
		}

		if got, want := themerecipe.InverseActionSurface(tok, native, true, true), tok.Surface.Inverse.Mix(tok.Text.OnInverse, .18); got != want {
			t.Fatalf("InverseActionSurface pressed mismatch")
		}
		if got, want := themerecipe.InverseActionSurface(tok, native, true, false), tok.Surface.Inverse.Mix(tok.Text.OnInverse, .08); got != want {
			t.Fatalf("InverseActionSurface hovered mismatch")
		}
	}
}

func TestSliderAndSlideConfirmRecipes(t *testing.T) {
	native := ui.DarkTheme()
	native.Accent = s.RGB(22, 160, 130)
	native.Focus = s.RGB(210, 140, 20)

	tone := theme.Tone{
		Fill:        s.RGB(20, 80, 160),
		FillHover:   s.RGB(30, 95, 180),
		FillPressed: s.RGB(15, 65, 130),
		OnFill:      s.RGB(245, 245, 245),
		Mark:        s.RGB(100, 110, 120),
	}
	for _, tok := range syntheticTokens() {
		grip := themerecipe.SlideConfirmGrip(tok, tone, false, 0.1, 0.5)
		wantFloor := theme.ContrastNonText
		wantTop := tone.FillHover.Mix(tone.OnFill, .14+.09*0.5).Mix(tone.OnFill, 0.6)
		if tok.HighContrast {
			wantFloor = theme.ContrastNormalText
			wantTop = tone.Fill.Mix(tone.OnFill, 0.6)
		}
		if grip.Top != wantTop || grip.Bottom != tone.FillPressed.Mix(tone.OnFill, 0.6*.87) ||
			grip.OffInk != tone.OnFill.Mix(tone.Fill, .12) || grip.ContrastFloor != wantFloor {
			t.Fatalf("SlideConfirmGrip mismatch for HC=%t", tok.HighContrast)
		}

		for _, dis := range []bool{false, true} {
			pt := themerecipe.PrecisionTrack(tok, native, dis)
			wantBubbleFg := tok.Surface.Canvas
			if tok.Mode == theme.AppearanceLight {
				wantBubbleFg = tok.Surface.Overlay
			}
			if pt.BubbleFg != wantBubbleFg {
				t.Fatalf("PrecisionTrack bubbleFg mismatch for mode=%q", tok.Mode)
			}
			if dis {
				if pt.TrackBg != tok.Surface.Canvas.Mix(tok.Disabled.Icon, .28) || pt.ThumbCore != tok.Surface.Canvas {
					t.Fatalf("PrecisionTrack disabled mismatch")
				}
			} else {
				wantEmpty, wantFilled := tok.Border.Control, tok.Text.Muted
				if tok.HighContrast {
					wantEmpty, wantFilled = tok.Text.Secondary, tok.Text.Primary
				}
				if pt.TickEmpty != wantEmpty || pt.TickFilled != wantFilled {
					t.Fatalf("PrecisionTrack ticks mismatch for HC=%t", tok.HighContrast)
				}
			}
		}

		geom := themerecipe.PrecisionThumbGeometry(tok, native, 50, 12, 0.5, 0.25, true)
		wantGeom := slidercore.ComputePrecisionThumb(50, 12, 0.5, 0.25, theme.BorderWidthStrong, tok.Focus.Offset, tok.Focus.Width, tok.HighContrast, true, tok.Focus.Halo.A != 0)
		if geom.InnerR != wantGeom.InnerR || geom.OuterR != wantGeom.OuterR || geom.DrawHalo != wantGeom.HasHalo || geom.HaloRadius != wantGeom.HaloRadius {
			t.Fatalf("PrecisionThumbGeometry mismatch for HC=%t", tok.HighContrast)
		}

		elCustom := themerecipe.ElasticSliderPalette(tok, native, s.Palette.Accent, false)
		if elCustom.Active != native.Accent || elCustom.FilledBase != tok.Border.Control.Mix(native.Accent, .86) {
			t.Fatalf("ElasticSliderPalette custom mismatch")
		}
		elDis := themerecipe.ElasticSliderPalette(tok, native, s.Palette.Accent, true)
		q := tok.Surface.Canvas.Mix(tok.Disabled.Icon, .38)
		if elDis.QuietInk != q || elDis.NeighborInk != q.Mix(tok.Disabled.Icon, .28) || elDis.FilledBase != q.Mix(tok.Disabled.Icon, .72) {
			t.Fatalf("ElasticSliderPalette disabled mismatch")
		}
	}

	tok := theme.Resolve(theme.AppearanceBlack, true)
	if n := testing.AllocsPerRun(100, func() {
		_ = themerecipe.PrecisionTrack(tok, native, false)
		_ = themerecipe.PrecisionThumbGeometry(tok, native, 50, 12, 0.5, 0, true)
		_ = themerecipe.ElasticSliderPalette(tok, native, s.Palette.Accent, false)
		_ = themerecipe.SlideConfirmGrip(tok, tone, false, 0.2, 0.4)
		_ = themerecipe.CompareDivider(tok, false)
		_ = themerecipe.CodeHighlight(tok, true, false, codeblockcore.Style("mila"), "")
		_, _ = themerecipe.CodeSyntaxChromeAlpha(s.RGB(10, 20, 30), s.RGB(40, 50, 60))
		_, _ = themerecipe.CodeChromeAccentStates(s.RGB(10, 20, 30), s.RGB(200, 210, 220))
		_ = themerecipe.CodeReadableInk(s.RGB(100, 100, 100), s.RGB(20, 20, 20), s.RGB(240, 240, 240))
		_ = themerecipe.DiffWordOverlay(tok, tone)
		_, _ = themerecipe.DiffStatsPendingInks(tok)
		_ = themerecipe.HeatmapDimmedFill(s.RGB(10, 10, 10), s.RGB(20, 180, 90))
		_ = themerecipe.HeatmapInteractiveFill(tok, native, s.RGB(20, 180, 90), true, true)
		_ = themerecipe.HeatmapDimmedZeroOutline(s.RGB(10, 10, 10), s.RGB(60, 60, 60))
		_ = themerecipe.CapacityGlossFill(tok, native, s.Palette.Accent)
		_ = themerecipe.ProgressRingColors(tok, native, s.Palette.Accent)
		_ = themerecipe.StatusSegmentDisabledMix(native.Accent, native.TextMuted)
		_ = themerecipe.TableRowBaseSurface(tok)
		_ = themerecipe.TableValueBarFill(tok, false, tone)
		_ = themerecipe.TerrainFacetEmphasis(s.RGB(20, 180, 90), s.RGB(40, 100, 220), true, true)
		_, _, _ = themerecipe.RecorderPulseStyle(tok, native)
		_ = themerecipe.InverseActionSurface(tok, native, true, true)
		_ = themerecipe.RecorderRecordingEdge(tok, true, false)
		_ = themerecipe.RecorderSoftEdge(tok, false, true, false)
		_, _ = themerecipe.RecorderWaveformInks(tok, native)
	}); n != 0 {
		t.Fatalf("data recipes allocated %g", n)
	}
}

func TestZeroTokensSafety(t *testing.T) {
	var zero theme.Tokens
	_ = themerecipe.ReaderScopeFrame(&zero)
	_ = themerecipe.ReviewCardStyle(&zero, true, true)
	_ = themerecipe.ChartEmphasisSurface(&zero)
	_ = themerecipe.ChartBarFill(&zero, s.RGB(1, 2, 3), true, true)
	_ = themerecipe.ChartAreaFill(&zero, theme.Tone{}, true, true, true, true, 0, 1)
	_ = themerecipe.ChartLineDimColor(&zero, s.RGB(1, 2, 3))
	_ = themerecipe.ChartPieSectorFill(&zero, s.RGB(1, 2, 3), true, true)
	_ = themerecipe.ChartSparklineBarFill(&zero, s.RGB(1, 2, 3), true)
	_ = themerecipe.CodeHighlight(&zero, true, false, codeblockcore.Style("mila"), "")
	_ = themerecipe.DiffWordOverlay(&zero, theme.Tone{})
	_, _ = themerecipe.DiffStatsPendingInks(&zero)
	_ = themerecipe.CompareDivider(&zero, false)
	_ = themerecipe.CompareDivider(&zero, true)
	_ = themerecipe.HeatmapInteractiveFill(&zero, nil, s.RGB(1, 2, 3), true, true)
	_ = themerecipe.CapacityGlossFill(&zero, nil, s.Color{})
	_ = themerecipe.ProgressRingColors(&zero, nil, s.Color{})
	_ = themerecipe.StatusSegmentDisabledMix(s.Color{}, s.Color{})
	_ = themerecipe.TableRowBaseSurface(&zero)
	_ = themerecipe.TableValueBarFill(&zero, true, theme.Tone{})
	_, _, _ = themerecipe.RecorderPulseStyle(&zero, nil)
	_ = themerecipe.InverseActionSurface(&zero, nil, true, true)
	_ = themerecipe.RecorderRecordingEdge(&zero, false, false)
	_ = themerecipe.RecorderSoftEdge(&zero, false, false, false)
	_, _ = themerecipe.RecorderWaveformInks(&zero, nil)
	_ = themerecipe.SlideConfirmGrip(&zero, theme.Tone{}, false, 0.5, 0.5)
	_ = themerecipe.PrecisionTrack(&zero, nil, false)
	_ = themerecipe.PrecisionThumbGeometry(&zero, nil, 10, 10, 0, 0, true)
	_ = themerecipe.ElasticSliderPalette(&zero, nil, s.Color{}, false)
}

func TestSymbolicColorNativeFallback(t *testing.T) {
	tok := *theme.Resolve(theme.AppearanceDark, false)
	native := *tok.Native
	native.Accent = s.RGB(24, 148, 224)
	native.Focus = s.RGB(210, 130, 30)
	native.Text = s.RGB(232, 234, 236)
	native.Background = s.RGB(20, 22, 26)
	native.Border = s.RGB(88, 92, 98)
	tok.Native = &native

	if got, want := themerecipe.ProgressRingColors(&tok, nil, s.Palette.Accent), themerecipe.ProgressRingColors(&tok, tok.Native, s.Palette.Accent); got != want {
		t.Fatalf("ProgressRingColors(nil native) = %+v, want %+v", got, want)
	}

	tok.Focus.Ring = s.Palette.Focus
	tok.Accent.Blue.Mark = s.Palette.Accent
	tok.Surface.Inverse = s.Palette.Text
	tok.Text.OnInverse = s.Palette.Background
	tok.Chart.Grid = s.Palette.Border
	tok.Text.Primary = s.Palette.Text

	fill := s.RGB(40, 180, 90)
	if got, want := themerecipe.HeatmapInteractiveFill(&tok, nil, fill, true, true), themerecipe.HeatmapInteractiveFill(&tok, tok.Native, fill, true, true); got != want {
		t.Fatalf("HeatmapInteractiveFill(nil native) = %v, want %v", got, want)
	}
	if got, want := themerecipe.InverseActionSurface(&tok, nil, true, true), themerecipe.InverseActionSurface(&tok, tok.Native, true, true); got != want {
		t.Fatalf("InverseActionSurface(nil native) = %v, want %v", got, want)
	}
	if gm, gmin, gmax := themerecipe.RecorderPulseStyle(&tok, nil); gm != native.Accent || gmin == 0 || gmax == 0 {
		t.Fatalf("RecorderPulseStyle(nil native) = (%v, %v, %v)", gm, gmin, gmax)
	}
	if gm, gi := themerecipe.RecorderWaveformInks(&tok, nil); gm != native.Border || gi != native.Text {
		t.Fatalf("RecorderWaveformInks(nil native) = (%v, %v), want (%v, %v)", gm, gi, native.Border, native.Text)
	}
	if got, want := themerecipe.PrecisionTrack(&tok, nil, false), themerecipe.PrecisionTrack(&tok, tok.Native, false); got != want {
		t.Fatalf("PrecisionTrack(nil native) = %+v, want %+v", got, want)
	}
	if got, want := themerecipe.ElasticSliderPalette(&tok, nil, s.Palette.Accent, false), themerecipe.ElasticSliderPalette(&tok, tok.Native, s.Palette.Accent, false); got != want {
		t.Fatalf("ElasticSliderPalette(nil native) = %+v, want %+v", got, want)
	}
}

func TestCapacityGlossFillSymbolicPrimaryAndWideGamut(t *testing.T) {
	n := *ui.LightTheme()
	n.Text = s.Palette.Accent
	n.Accent = s.RGB(20, 240, 130)
	tok := theme.TokensPtrFor(&n)
	if !tok.Text.Primary.Themed() {
		t.Fatalf("fixture expected symbolic tok.Text.Primary, got %+v", tok.Text.Primary)
	}

	override := s.RGB(100, 100, 100)
	wantDefault := override.Mix(n.Accent, .12)
	if got := themerecipe.CapacityGlossFill(tok, nil, override); got != wantDefault {
		t.Fatalf("CapacityGlossFill(nil native) = %v, want %v", got, wantDefault)
	}
	if got := themerecipe.CapacityGlossFill(tok, tok.Native, override); got != wantDefault {
		t.Fatalf("CapacityGlossFill(tok.Native) = %v, want %v", got, wantDefault)
	}

	scoped := n
	scoped.Accent = s.RGB(240, 10, 10)
	wantScoped := override.Mix(scoped.Accent, .12)
	if got := themerecipe.CapacityGlossFill(tok, &scoped, override); got != wantScoped {
		t.Fatalf("CapacityGlossFill(scoped native) = %v, want %v", got, wantScoped)
	}

	// Both fallback Mark and Primary symbolic with empty override.
	both := *tok
	both.Accent.Blue.Mark = s.Palette.Focus
	scoped.Focus = s.RGB(20, 80, 220)
	wantBoth := scoped.Focus.Mix(scoped.Accent, .12)
	if got := themerecipe.CapacityGlossFill(&both, &scoped, s.Color{}); got != wantBoth {
		t.Fatalf("CapacityGlossFill(symbolic Mark+Primary) = %v, want %v", got, wantBoth)
	}

	// Concrete and wide-gamut colors pass through intact without sRGB truncation.
	wide := s.P3(0.9, 0.1, 0.2)
	if !wide.IsWide() {
		t.Fatal("wide fixture must be outside sRGB")
	}
	if got, want := themerecipe.CapacityGlossFill(tok, &scoped, wide), wide.Mix(scoped.Accent, .12); got != want {
		t.Fatalf("CapacityGlossFill(wide) = %v, want %v", got, want)
	}
}

func TestSharedResolverRecipesZeroAllocsAcrossAppearances(t *testing.T) {
	fill := s.RGB(40, 180, 90)
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		tok := *theme.Resolve(mode, false)
		native := *tok.Native
		native.Accent = s.RGB(24, 148, 224)
		native.Focus = s.RGB(210, 130, 30)
		native.Border = s.RGB(0, 220, 120)
		tok.Focus.Ring = s.Palette.Focus
		tok.Text.Primary = s.Palette.Text
		sel := tok.Selection
		sel.Border = s.Palette.Border
		sel.Mark = s.Palette.Accent

		for _, nt := range []*ui.Theme{nil, &native} {
			if allocs := testing.AllocsPerRun(100, func() {
				_ = themerecipe.HeatmapInteractiveFill(&tok, nt, fill, true, true)
				_ = themerecipe.CapacityGlossFill(&tok, nt, s.Palette.Accent)
				_ = themerecipe.ProgressRingColors(&tok, nt, s.Palette.Accent)
				_, _ = themerecipe.FlatSelectedRowOverlay(&tok, nt, sel, s.Palette.Accent, false, true, true, false)
				_, _, _ = themerecipe.RecorderPulseStyle(&tok, nt)
				_ = themerecipe.InverseActionSurface(&tok, nt, true, true)
				_, _ = themerecipe.RecorderWaveformInks(&tok, nt)
				_ = themerecipe.PrecisionTrack(&tok, nt, false)
				_ = themerecipe.PrecisionThumbGeometry(&tok, nt, 50, 12, 0.5, 0.25, true)
				_ = themerecipe.ElasticSliderPalette(&tok, nt, s.Palette.Accent, false)
			}); allocs != 0 {
				t.Fatalf("mode=%s nativeNonNil=%t allocated %g", mode, nt != nil, allocs)
			}
		}
	}
}

func TestDataRecipesNonFiniteFloatGuards(t *testing.T) {
	tok := theme.Resolve(theme.AppearanceBlack, false)
	tone := tok.Status.Info
	nan32 := float32(math.NaN())
	posInf32 := float32(math.Inf(1))
	negInf32 := float32(math.Inf(-1))

	t.Run("SlideConfirmGrip", func(t *testing.T) {
		wantGrip := themerecipe.SlideConfirmGrip(tok, tone, false, 0, 0)
		for _, tc := range [][2]float32{
			{nan32, 0},
			{0, nan32},
			{nan32, nan32},
			{posInf32, negInf32},
		} {
			got := themerecipe.SlideConfirmGrip(tok, tone, false, tc[0], tc[1])
			if got != wantGrip || got.Top.A == 0 || got.Bottom.A == 0 {
				t.Fatalf("SlideConfirmGrip(%v, %v) = %+v, want %+v", tc[0], tc[1], got, wantGrip)
			}
		}
	})

	t.Run("ChartAreaFill", func(t *testing.T) {
		wantArea := themerecipe.ChartAreaFill(tok, tone, true, true, false, false, 0, 1)
		for _, tc := range [][2]float32{
			{nan32, 1},
			{0, nan32},
			{nan32, nan32},
			{posInf32, negInf32},
		} {
			got := themerecipe.ChartAreaFill(tok, tone, true, true, false, false, tc[0], tc[1])
			if got != wantArea || got.From.A == 0 {
				t.Fatalf("ChartAreaFill(%v, %v) = %+v, want %+v", tc[0], tc[1], got, wantArea)
			}
		}
	})
}
