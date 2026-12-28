package codeblock_test

import (
	"fmt"
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBlackCodeBlockHighlightsUseNativeGutter(t *testing.T) {
	parent := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Theme
	var st codeblock.State
	themeSig := ui.NewSignal[*editor.Theme](nil)
	st.SetHighlights([]codeblock.CodeLineRange{
		{First: 0, Last: 1}, {First: 2, Last: 3}, {First: 4, Last: 99}, {First: 5, Last: 5},
	})
	const source = "package sample\r\n\r\nvar answer = 42\r\n"
	tt := testkit.New(t, func() {
		ui.DynamicOn(themeSig.Get, func(custom *editor.Theme) {
			codeblock.CodeBlock(&st, source, codeblock.Options{
				Title:    prop.Str("sample.go"),
				Language: prop.Str("go"),
				Controls: true,
				Height:   140,
				Theme:    custom,
			})
		})
	}, testkit.WithSize(440, 190), testkit.WithMode(theme.AppearanceBlack))
	e := st.Editor()
	if len(e.LineBackgrounds) != 0 || len(e.GutterMarks) != 3 {
		t.Fatalf("OLED emphasis: row fills %v, marks %v", e.LineBackgrounds, e.GutterMarks)
	}
	for i, mark := range e.GutterMarks {
		if mark.Line != i+1 || mark.Color != parent.Focus {
			t.Errorf("mark %d = %v", i, mark)
		}
	}
	inset := theme.TokensFor(parent).Surface.Inset
	surface := color.RGBA{R: inset.R, G: inset.G, B: inset.B, A: 255}
	img := tt.Image()
	for _, p := range [][2]int{{200, 19}, {340, 68}, {340, 86}} {
		if got := img.RGBAAt(p[0], p[1]); got != surface {
			t.Errorf("pixel %v = %v, want shared inset %v", p, got, inset)
		}
	}
	markPainted := false
	markInk := color.RGBA{R: parent.Focus.R, G: parent.Focus.G, B: parent.Focus.B, A: 255}
	for y := 57; y < 81; y++ {
		for x := 3; x < 14; x++ {
			markPainted = markPainted || img.RGBAAt(x, y) == markInk
		}
	}
	if !markPainted {
		t.Error("native gutter mark did not paint on the blank line with line numbers hidden")
	}
	st.Select(0, len(source))
	st.SetStyle(codeblock.CodeStyleClassic)
	tt.Frame()
	if len(e.GutterMarks) != 0 || len(e.LineBackgrounds) != 1 || e.LineBackgrounds[0].First != 1 || e.LineBackgrounds[0].Last != 3 || st.SelectedSource() != source {
		t.Fatalf("named style: row fills %v, marks %v, selection %q", e.LineBackgrounds, e.GutterMarks, st.SelectedSource())
	}
	custom := &editor.Theme{Background: s.Hex("#121315")}
	st.SetStyle(codeblock.CodeStyleMila)
	themeSig.Set(custom)
	tt.Frame()
	if len(e.GutterMarks) != 0 || len(e.LineBackgrounds) != 1 || e.LineBackgrounds[0].First != 1 || e.LineBackgrounds[0].Last != 3 || e.Theme != custom {
		t.Fatalf("custom style: row fills %v, marks %v, theme %p", e.LineBackgrounds, e.GutterMarks, e.Theme)
	}
	themeSig.Set(nil)
	st.SetHighlights(nil)
	tt.Frame()
	if len(e.GutterMarks) != 0 || len(e.LineBackgrounds) != 0 {
		t.Fatal("switching back to OLED with no highlights left stale emphasis")
	}
}

func TestCodeBlockHighlightContinuityAndBrightContrast(t *testing.T) {
	const source = "line one\nline two\nline three\nline four\n"
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := theme.TokensFor(app.Theme)
			var st codeblock.State
			st.SetLineNumbers(true)
			tt := testkit.New(t, func() {
				codeblock.CodeBlock(&st, source, codeblock.Options{
					HideHeader: true,
					Height:     140,
					Highlights: []codeblock.CodeLineRange{{First: 2, Last: 3}},
				})
			}, testkit.WithSize(440, 160), testkit.WithMode(mode))
			if len(st.Editor().LineBackgrounds) != 1 {
				t.Fatalf("expected 1 line background range, got %+v", st.Editor().LineBackgrounds)
			}
			fill := st.Editor().LineBackgrounds[0].Color
			bg := st.Editor().Theme.Background
			rowColor := fill.Over(bg)
			if rowColor == bg {
				t.Fatalf("highlight wash is indistinguishable from %v", bg)
			}
			if ratio := theme.ContrastRatio(tok.Accent.Blue.Text, rowColor); ratio < theme.ContrastNormalText {
				t.Fatalf("highlighted gutter line-number contrast %.2f < %.1f", ratio, theme.ContrastNormalText)
			}
			img := tt.Image()
			wantRow := color.RGBA{R: rowColor.R, G: rowColor.G, B: rowColor.B, A: 255}
			wantBg := color.RGBA{R: bg.R, G: bg.G, B: bg.B, A: 255}
			yUn := int(st.Editor().LineTop(0)) + 10
			yHi := int(st.Editor().LineTop(1)) + 10
			if got := img.RGBAAt(380, yUn); got != wantBg {
				t.Fatalf("unhighlighted code row pixel = %v, want bg %v", got, wantBg)
			}
			if got := img.RGBAAt(380, yHi); got != wantRow {
				t.Fatalf("highlighted code row pixel = %v, want %v", got, wantRow)
			}
			if got := img.RGBAAt(8, yHi); got != wantRow {
				t.Fatalf("highlighted gutter pixel = %v, want continuous row color %v", got, wantRow)
			}
			if got := img.RGBAAt(38, yHi); got != wantRow {
				t.Fatalf("highlighted gutter seam pixel (x=38) = %v, want continuous row color %v", got, wantRow)
			}
			if got := img.RGBAAt(8, yUn); got != wantBg {
				t.Fatalf("unhighlighted gutter pixel = %v, want bg %v", got, wantBg)
			}
		})
	}
}

func TestCodeBlockFindPanelClipsHighlightedGutterAndNumber(t *testing.T) {
	source := strings.Repeat("word ", 60) + "\nsecond line\nthird line\n"
	var st codeblock.State
	st.SetLineNumbers(true)
	st.SetWrap(true)
	st.SetSource(source)
	tt := testkit.New(t, func() {
		codeblock.CodeBlock(&st, source, codeblock.Options{
			HideHeader: true,
			Controls:   false,
			Height:     160,
			Highlights: []codeblock.CodeLineRange{{First: 1, Last: 3}},
		})
	}, testkit.WithSize(260, 180))
	st.Editor().Find("word")
	tt.Frame()
	panel, ok := findBarPanel(tt.Tester)
	if !ok || panel.Bounds.H <= 0 {
		t.Fatalf("expected open native find panel, got %+v", panel)
	}
	img := tt.Image()
	fill := st.Editor().LineBackgrounds[0].Color.Over(st.Editor().Theme.Background)
	wantRow := color.RGBA{R: fill.R, G: fill.G, B: fill.B, A: 255}
	rail := theme.TokensFor(theme.Theme(false)).Accent.Blue.Mark
	wantRail := color.RGBA{R: rail.R, G: rail.G, B: rail.B, A: 255}
	py := int(panel.Bounds.Y) + 8
	for x := int(panel.Bounds.X) + 4; x < min(int(panel.Bounds.X+panel.Bounds.W)-4, 38); x++ {
		if got := img.RGBAAt(x, py); got == wantRow || got == wantRail {
			t.Fatalf("gutter highlight leaked over open find panel at (%d,%d): %v", x, py, got)
		}
	}
}

func TestCodeBlockScrollToRecomputesAfterWrapAndResize(t *testing.T) {
	var b strings.Builder
	for i := 1; i <= 600; i++ {
		fmt.Fprintf(&b, "const longLine%04d = %q;\n", i, strings.Repeat("alpha ", 12))
	}
	source := b.String()
	height := ui.NewSignal[float32](220)
	var st codeblock.State
	st.SetLineNumbers(true)
	tt := testkit.New(t, func() {
		ui.DynamicOn(height.Get, func(h float32) {
			codeblock.CodeBlock(&st, source, codeblock.Options{Height: h, HideHeader: true})
		})
	}, testkit.WithSize(320, 420))
	st.ScrollTo(300)
	st.SetWrap(true)
	height.Set(300)
	tt.Frame()
	tt.Frame()
	viewH := st.Editor().ViewportHeight()
	lineY := st.Editor().LineTop(299) - st.Editor().ScrollY()
	if viewH <= 0 || lineY < viewH*0.18 || lineY > viewH*0.48 {
		t.Fatalf("ScrollTo(300) after wrap+resize landed at y=%v (viewH=%v), want upper third", lineY, viewH)
	}
	// User scrolling afterwards must stay free (pendingScrollLine cleared).
	before := st.Editor().ScrollY()
	st.Editor().SetScrollY(before + 120)
	tt.Frame()
	if got := st.Editor().ScrollY(); math.Abs(got-(before+120)) > 1 {
		t.Fatalf("manual scroll after ScrollTo was overridden: got %v, want %v", got, before+120)
	}
}

func TestCodeBlockPulseDoesNotRebuildStaticGutterMarksOnOLED(t *testing.T) {
	var b strings.Builder
	for i := 1; i <= 500; i++ {
		fmt.Fprintf(&b, "line %d\n", i)
	}
	source := b.String()
	var st codeblock.State
	st.SetLineNumbers(true)
	tt := testkit.New(t, func() {
		codeblock.CodeBlock(&st, source, codeblock.Options{
			Height:     200,
			HideHeader: true,
			Highlights: []codeblock.CodeLineRange{{First: 1, Last: 500}},
		})
	}, testkit.WithSize(440, 240), testkit.WithMode(theme.AppearanceBlack))
	if len(st.Editor().GutterMarks) != 500 {
		t.Fatalf("expected 500 static OLED gutter marks, got %d", len(st.Editor().GutterMarks))
	}
	markPtr := &st.Editor().GutterMarks[0]
	st.ScrollTo(250)
	tt.Frame()
	tt.Advance(theme.DurationSlow + 50*time.Millisecond)
	if len(st.Editor().GutterMarks) != 500 || &st.Editor().GutterMarks[0] != markPtr {
		t.Fatal("pulse animation rebuilt static OLED gutter marks")
	}
	tt.Advance(2*theme.DurationRelease + 50*time.Millisecond)
	if len(st.Editor().LineBackgrounds) != 0 || len(st.Editor().GutterMarks) != 500 || tt.MotionPending() {
		t.Fatalf("pulse did not settle cleanly on OLED: bgs=%d marks=%d pending=%t", len(st.Editor().LineBackgrounds), len(st.Editor().GutterMarks), tt.MotionPending())
	}
}

func TestCodeBlockScrollToUpperThirdAndLocatePulse(t *testing.T) {
	var b strings.Builder
	for i := 1; i <= 1000; i++ {
		fmt.Fprintf(&b, "export const item%04d = %d;\n", i, i)
	}
	source := b.String()

	for _, reduced := range []bool{false, true} {
		name := "standard"
		if reduced {
			name = "reduced-motion"
		}
		t.Run(name, func(t *testing.T) {
			var st codeblock.State
			st.SetLineNumbers(true)
			tt := testkit.New(t, func() {
				codeblock.CodeBlock(&st, source, codeblock.Options{Height: 240, HideHeader: true})
			}, testkit.WithSize(480, 260), testkit.WithReduceMotion(reduced))

			st.ScrollTo(500)
			tt.Frame()
			viewH := st.Editor().ViewportHeight()
			lineOffset := st.Editor().LineTop(499) - st.Editor().ScrollY()
			if viewH <= 0 || lineOffset < viewH*0.20 || lineOffset > viewH*0.45 {
				t.Fatalf("ScrollTo(500) landed at viewport y=%v (viewH=%v), want upper third", lineOffset, viewH)
			}
			if len(st.Editor().LineBackgrounds) != 1 || st.Editor().LineBackgrounds[0].First != 499 {
				t.Fatalf("ScrollTo(500) did not activate locate pulse on line 500: %+v", st.Editor().LineBackgrounds)
			}
			view := st.Editor()
			bg := view.Theme.Background
			peak := theme.ContrastRatio(view.LineBackgrounds[0].Color, bg)
			if peak <= 1 {
				t.Fatal("locate pulse started without a visible wash")
			}
			if reduced {
				tt.Advance(2 * theme.DurationRelease)
				if len(st.Editor().LineBackgrounds) == 0 {
					t.Fatal("reduced-motion pulse ended before hold completed")
				}
				tt.Advance(theme.DurationSlow + 50*time.Millisecond)
			} else {
				tt.Advance(theme.DurationSlow + theme.DurationRelease)
				if len(view.LineBackgrounds) == 1 {
					if faded := theme.ContrastRatio(view.LineBackgrounds[0].Color, bg); faded >= peak {
						t.Fatalf("pulse did not fade during release: wash contrast %.4f, peak %.4f", faded, peak)
					}
				}
				tt.Advance(theme.DurationRelease + 100*time.Millisecond)
			}
			if len(st.Editor().LineBackgrounds) != 0 {
				t.Fatalf("locate pulse did not clear after completion: %+v", st.Editor().LineBackgrounds)
			}
			if tt.MotionPending() {
				t.Fatal("settled locate pulse left a pending animation frame")
			}

			// Boundary clamping: first line and last line clamp naturally and trigger pulse.
			st.ScrollTo(1)
			tt.Frame()
			if st.Editor().ScrollY() != 0 || len(st.Editor().LineBackgrounds) != 1 || st.Editor().LineBackgrounds[0].First != 0 {
				t.Fatalf("ScrollTo(1) scroll=%v bgs=%+v", st.Editor().ScrollY(), st.Editor().LineBackgrounds)
			}
			st.ScrollTo(1000)
			tt.Frame()
			first, last := st.Editor().VisibleLines()
			if first > 999 || last < 999 || len(st.Editor().LineBackgrounds) != 1 || st.Editor().LineBackgrounds[0].First != 999 {
				t.Fatalf("ScrollTo(1000) visible=%d..%d bgs=%+v", first, last, st.Editor().LineBackgrounds)
			}
		})
	}
}

func TestCodeBlockStaticSingleLineHighlightRailSurvivesPulseTailFrame(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tok := theme.TokensFor(app.Theme)
	source := "line 1\nline 2\nline 3\nline 4\n"
	var st codeblock.State
	st.SetLineNumbers(true)
	tt := testkit.New(t, func() {
		codeblock.CodeBlock(&st, source, codeblock.Options{
			HideHeader: true,
			Height:     140,
			Highlights: []codeblock.CodeLineRange{{First: 2, Last: 2}},
		})
	}, testkit.WithSize(440, 160), testkit.WithMode(theme.AppearanceLight))
	st.ScrollTo(3)
	tt.Frame()
	if len(st.Editor().LineBackgrounds) != 2 {
		t.Fatalf("expected static + pulse backgrounds during peak, got %+v", st.Editor().LineBackgrounds)
	}
	tailWait := theme.DurationSlow + 2*theme.DurationRelease - 40*time.Millisecond
	tt.Advance(tailWait)
	if len(st.Editor().LineBackgrounds) != 1 {
		t.Fatalf("expected only static background at pulse tail (A==0), got %+v", st.Editor().LineBackgrounds)
	}
	if !tt.MotionPending() {
		t.Fatal("expected pulse animation still active on tail frame")
	}
	img := tt.Image()
	rail := tok.Accent.Blue.Mark
	wantRail := color.RGBA{R: rail.R, G: rail.G, B: rail.B, A: 255}
	yHi := int(st.Editor().LineTop(1)) + 10
	if got := img.RGBAAt(1, yHi); got != wantRail {
		t.Fatalf("static single-line highlight rail faded during pulse tail: pixel(1,%d)=%v, want %v", yHi, got, wantRail)
	}
}

func TestCodeBlockWashPreservesResolvedSyntaxContrast(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		presets := theme.PresetsFor(mode)
		if mode == theme.AppearanceBlack {
			presets = []theme.PresetInfo{{ID: theme.PresetMoon}}
		}
		for _, preset := range presets {
			t.Run(fmt.Sprintf("%s/%s", mode, preset.ID), func(t *testing.T) {
				var state codeblock.State
				state.SetLineNumbers(true)
				const source = "package demo\n// note\nvar sample = 1\nvar other = 2"
				tt := testkit.New(t, func() {
					codeblock.CodeBlock(&state, source, codeblock.Options{
						HideHeader: true, Language: prop.Str("go"), Height: 116,
						Highlights: []codeblock.CodeLineRange{{First: 2, Last: 2}, {First: 2, Last: 3}},
					})
				}, testkit.WithSize(360, 132), testkit.WithAppearanceOptions(theme.AppearanceOptions{
					Mode: mode, LightPreset: preset.ID, DarkPreset: preset.ID,
				}))
				view := state.Editor()
				assertLine := func(line int) {
					t.Helper()
					palette := view.Theme
					bg := palette.Background
					for _, wash := range view.LineBackgrounds {
						if line >= wash.First && line <= wash.Last {
							bg = theme.Composite(wash.Color, bg)
						}
					}
					check := func(ink s.Color, label string) {
						for _, face := range []s.Color{bg, theme.Composite(palette.ActiveLine, bg)} {
							if got := theme.ContrastRatio(ink, face); got < theme.ContrastNormalText {
								t.Errorf("line %d %s contrast %.4f against %v", line+1, label, got, face)
							}
						}
					}
					check(palette.LineNumber, "line number")
					check(palette.Text, "plain text")
					for kind, token := range palette.Tokens {
						if token.Color.A != 0 {
							check(token.Color, fmt.Sprintf("token %d", kind))
						}
					}
					y := int(view.LineTop(line)-view.ScrollY()) + 10
					if got := tt.Image().RGBAAt(300, y); got != (color.RGBA{R: bg.R, G: bg.G, B: bg.B, A: bg.A}) {
						t.Errorf("line %d rendered background = %v, want %v", line+1, got, bg)
					}
				}
				assertLine(1)
				for _, line := range []int{1, 3} {
					state.ScrollTo(line + 1)
					tt.Frame()
					assertLine(line)
					if preset.ID == theme.PresetMoon && line == 1 {
						saveCodeBlockRender(t, tt.Tester, fmt.Sprintf("locate-%s", mode))
					}
					tt.Advance(theme.DurationSlow + theme.DurationRelease)
					assertLine(line)
				}
			})
		}
	}
}

func TestCodeThemeOLEDActiveLineCursorAndDarkHighlight(t *testing.T) {
	oled := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Theme
	code := codeblock.CodeTheme(oled)
	activeBg := theme.Composite(code.ActiveLine, code.Background)
	if code.ActiveLine.A == 0 || activeBg == code.Background {
		t.Fatalf("OLED ActiveLine is invisible: activeLine=%v bg=%v", code.ActiveLine, code.Background)
	}
	marked := theme.Composite(code.Text.Alpha(0.1), code.Background)
	if theme.Composite(code.ActiveLine, marked) == activeBg {
		t.Fatal("active line completely obscures source annotations")
	}
	if ratio := theme.ContrastRatio(code.Cursor, activeBg); ratio < theme.ContrastNormalText {
		t.Fatalf("OLED cursor contrast on active line %.2f < %.1f (cursor=%v activeBg=%v)", ratio, theme.ContrastNormalText, code.Cursor, activeBg)
	}

	var st codeblock.State
	st.SetLineNumbers(true)
	testkit.New(t, func() {
		codeblock.CodeBlock(&st, "line 1\nline 2\nline 3\n", codeblock.Options{
			HideHeader: true,
			Height:     120,
			Highlights: []codeblock.CodeLineRange{{First: 2, Last: 2}},
		})
	}, testkit.WithSize(400, 140), testkit.WithMode(theme.AppearanceDark))
	if len(st.Editor().LineBackgrounds) != 1 {
		t.Fatalf("expected 1 dark highlight, got %+v", st.Editor().LineBackgrounds)
	}
	bg := st.Editor().Theme.Background
	row := st.Editor().LineBackgrounds[0].Color.Over(bg)
	diff := absInt(int(row.R)-int(bg.R)) + absInt(int(row.G)-int(bg.G)) + absInt(int(row.B)-int(bg.B))
	if diff < 20 {
		t.Fatalf("dark highlight tint is too faint: bg=%v row=%v delta=%d", bg, row, diff)
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func TestCodeBlockTrailingNewlineHidesPhantomLineNumber(t *testing.T) {
	const source = "first line\nsecond line\n"
	var st codeblock.State
	st.SetLineNumbers(true)
	tt := testkit.New(t, func() {
		codeblock.CodeBlock(&st, source, codeblock.Options{
			HideHeader: true,
			Height:     120,
		})
	}, testkit.WithSize(360, 140), testkit.WithMode(theme.AppearanceLight))
	if st.Source() != source || st.Editor().Buffer.LineCount() != 3 {
		t.Fatalf("trailing newline buffer contract changed: source=%q lines=%d", st.Source(), st.Editor().Buffer.LineCount())
	}
	img := tt.Image()
	bg := st.Editor().Theme.Background
	wantBg := color.RGBA{R: bg.R, G: bg.G, B: bg.B, A: 255}
	yLine2Start := int(st.Editor().LineTop(1))
	yLine2End := int(st.Editor().LineTop(2))
	sawLine2 := false
	for y := yLine2Start + 2; y < yLine2End-2; y++ {
		for x := 4; x < 34; x++ {
			if img.RGBAAt(x, y) != wantBg {
				sawLine2 = true
			}
		}
	}
	if !sawLine2 {
		t.Fatal("expected line 2 gutter number to paint")
	}
	yTrailStart := int(st.Editor().LineTop(2))
	yTrailEnd := int(st.Editor().LineTop(3))
	for y := yTrailStart + 2; y < yTrailEnd-2; y++ {
		for x := 4; x < 34; x++ {
			if got := img.RGBAAt(x, y); got != wantBg {
				t.Fatalf("phantom trailing line number painted at (%d,%d): got %v, want bg %v", x, y, got, wantBg)
			}
		}
	}
}

func TestCodeBlockTrailingNewlineHidesPhantomNumberWhenHighlightedPulsedOrMarked(t *testing.T) {
	const source = "first line\nsecond line\n"

	t.Run("highlighted and pulsed", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		tok := theme.TokensFor(app.Theme)
		var st codeblock.State
		st.SetLineNumbers(true)
		tt := testkit.New(t, func() {
			codeblock.CodeBlock(&st, source, codeblock.Options{
				HideHeader: true,
				Height:     120,
				Highlights: []codeblock.CodeLineRange{{First: 2, Last: 3}},
			})
		}, testkit.WithSize(360, 140), testkit.WithMode(theme.AppearanceLight))
		e := st.Editor()
		bg := e.Theme.Background
		rowColor := e.LineBackgrounds[0].Color.Over(bg)
		wantRow := color.RGBA{R: rowColor.R, G: rowColor.G, B: rowColor.B, A: 255}
		rail := tok.Accent.Blue.Mark
		wantRail := color.RGBA{R: rail.R, G: rail.G, B: rail.B, A: 255}

		checkTrailing := func(label string, expectedRow color.RGBA, numberLeft int) {
			t.Helper()
			img := tt.Image()
			yStart := int(e.LineTop(2))
			yEnd := int(e.LineTop(3))
			if got := img.RGBAAt(1, (yStart+yEnd)/2); got != wantRail {
				t.Fatalf("%s: expected static highlight rail at (1,%d), got %v, want %v", label, (yStart+yEnd)/2, got, wantRail)
			}
			for y := yStart + 2; y < yEnd-2; y++ {
				for x := numberLeft; x < 36; x++ {
					if got := img.RGBAAt(x, y); got != expectedRow {
						t.Fatalf("%s: phantom trailing line number painted at (%d,%d): got %v, want row fill %v", label, x, y, got, expectedRow)
					}
				}
			}
		}

		checkTrailing("static highlight", wantRow, 5)

		st.ScrollTo(3)
		tt.Frame()
		pulsedBg := bg
		for _, lb := range e.LineBackgrounds {
			if 2 >= lb.First && 2 <= lb.Last {
				pulsedBg = theme.Composite(lb.Color, pulsedBg)
			}
		}
		wantPulsed := color.RGBA{R: pulsedBg.R, G: pulsedBg.G, B: pulsedBg.B, A: 255}
		checkTrailing("static+pulse highlight", wantPulsed, 7)
	})

	t.Run("gutter mark on OLED", func(t *testing.T) {
		oled := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Theme
		var st codeblock.State
		st.SetLineNumbers(true)
		tt := testkit.New(t, func() {
			codeblock.CodeBlock(&st, source, codeblock.Options{
				HideHeader: true,
				Height:     120,
				Highlights: []codeblock.CodeLineRange{{First: 1, Last: 3}},
			})
		}, testkit.WithSize(360, 140), testkit.WithMode(theme.AppearanceBlack))
		e := st.Editor()
		if len(e.GutterMarks) != 3 || e.GutterMarks[2].Line != 2 {
			t.Fatalf("expected OLED gutter mark on trailing line 2, got %+v", e.GutterMarks)
		}
		img := tt.Image()
		bg := e.Theme.Background
		wantBg := color.RGBA{R: bg.R, G: bg.G, B: bg.B, A: 255}
		markInk := color.RGBA{R: oled.Focus.R, G: oled.Focus.G, B: oled.Focus.B, A: 255}
		yStart := int(e.LineTop(2))
		yEnd := int(e.LineTop(3))
		sawMark := false
		for y := yStart + 2; y < yEnd-2; y++ {
			for x := 3; x <= 14; x++ {
				if img.RGBAAt(x, y) == markInk {
					sawMark = true
				}
			}
			for x := 16; x < 36; x++ {
				if got := img.RGBAAt(x, y); got != wantBg {
					t.Fatalf("phantom trailing line number painted beside gutter mark at (%d,%d): got %v, want bg %v", x, y, got, wantBg)
				}
			}
		}
		if !sawMark {
			t.Fatal("gutter mark on trailing empty line was erased instead of preserved")
		}
	})
}

func TestBlackCodeBlockZeroFocusRingStillUsesGutterMarks(t *testing.T) {
	custom := *theme.Resolve(theme.AppearanceBlack, false)
	nativeCopy := *custom.Native
	nativeCopy.Focus = s.Color{}
	custom.Native = &nativeCopy
	custom.Focus.Ring = s.Color{}
	tokSig := ui.NewSignal(&custom)

	var st codeblock.State
	st.SetHighlights([]codeblock.CodeLineRange{{First: 1, Last: 2}})
	const source = "line one\nline two\nline three\n"
	tt := testkit.New(t, func() {
		theme.WithTokens(tokSig, func() {
			codeblock.CodeBlock(&st, source, codeblock.Options{
				HideHeader: true,
				Height:     120,
			})
		})
	}, testkit.WithSize(360, 140), testkit.WithMode(theme.AppearanceBlack))

	e := st.Editor()
	if len(e.LineBackgrounds) != 0 || len(e.GutterMarks) != 2 {
		t.Fatalf("zero Focus.Ring on flat resting surface switched away from gutter marks: row fills=%v marks=%v", e.LineBackgrounds, e.GutterMarks)
	}
	for i, mark := range e.GutterMarks {
		if mark.Line != i || mark.Color != (s.Color{}) {
			t.Errorf("mark %d = %+v, want line %d zero color", i, mark, i)
		}
	}

	// Switching to a light token set must clear the zero-color gutter marks
	// and restore full-line washes.
	tokSig.Set(theme.Resolve(theme.AppearanceLight, false))
	tt.Frame()
	if len(e.GutterMarks) != 0 || len(e.LineBackgrounds) != 1 {
		t.Fatalf("after switching to light: row fills=%v marks=%v", e.LineBackgrounds, e.GutterMarks)
	}

	// Switching back must re-enter gutter-mark mode even with zero Focus.Ring.
	tokSig.Set(&custom)
	tt.Frame()
	if len(e.LineBackgrounds) != 0 || len(e.GutterMarks) != 2 {
		t.Fatalf("after switching back to zero Focus.Ring: row fills=%v marks=%v", e.LineBackgrounds, e.GutterMarks)
	}
}
