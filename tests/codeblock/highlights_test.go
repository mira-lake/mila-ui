package codeblock_test

import (
	"fmt"
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBlackCodeBlockHighlightsUseNativeGutter(t *testing.T) {
	parent := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Theme
	var s codeblock.State
	o := codeblock.Options{
		Title: "sample.go", Language: "go", Controls: true, Height: 140,
		Highlights: []codeblock.CodeLineRange{{First: 0, Last: 1}, {First: 2, Last: 3}, {First: 4, Last: 99}, {First: 5, Last: 5}},
	}
	const source = "package sample\r\n\r\nvar answer = 42\r\n"
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(parent)
		codeblock.CodeBlock(c, &s, source, o)
	}, 440, 190)
	e := s.Editor()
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
	s.Select(0, len(source))
	o.Style = codeblock.CodeStyleClassic
	tt.Frame()
	if len(e.GutterMarks) != 0 || len(e.LineBackgrounds) != 2 || s.SelectedSource() != source {
		t.Fatalf("named style: row fills %v, marks %v, selection %q", e.LineBackgrounds, e.GutterMarks, s.SelectedSource())
	}
	o.Style = codeblock.CodeStyleMila
	o.Theme = &editor.Theme{Background: ui.Hex("#121315")}
	tt.Frame()
	if len(e.GutterMarks) != 0 || len(e.LineBackgrounds) != 2 || e.Theme != o.Theme {
		t.Fatalf("custom style: row fills %v, marks %v, theme %p", e.LineBackgrounds, e.GutterMarks, e.Theme)
	}
	o.Theme = nil
	o.Highlights = nil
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
			s := codeblock.State{LineNumbers: true}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(app.Theme)
				codeblock.CodeBlock(c, &s, source, codeblock.Options{
					HideHeader: true,
					Height:     140,
					Highlights: []codeblock.CodeLineRange{{First: 2, Last: 3}},
				})
			}, 440, 160)
			if len(s.Editor().LineBackgrounds) != 1 {
				t.Fatalf("expected 1 line background range, got %+v", s.Editor().LineBackgrounds)
			}
			fill := s.Editor().LineBackgrounds[0].Color
			bg := s.Editor().Theme.Background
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
			// Row 0 is unhighlighted; row 1 (line 2) is highlighted across both gutter and code column.
			yUn := int(s.Editor().LineTop(0)) + 10
			yHi := int(s.Editor().LineTop(1)) + 10
			if got := img.RGBAAt(380, yUn); got != wantBg {
				t.Fatalf("unhighlighted code row pixel = %v, want bg %v", got, wantBg)
			}
			if got := img.RGBAAt(380, yHi); got != wantRow {
				t.Fatalf("highlighted code row pixel = %v, want %v", got, wantRow)
			}
			if got := img.RGBAAt(8, yHi); got != wantRow {
				t.Fatalf("highlighted gutter pixel = %v, want continuous row color %v", got, wantRow)
			}
			// Sample right at the gutter seam (x=37..39 for 3-digit 40-DIP gutter) so
			// any width shortfall leaves an unhighlighted vertical strip.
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
	// Line 1 wraps across multiple visual rows so the open Find panel intersects
	// part of its gutter while Controls=false and HideHeader=true.
	source := strings.Repeat("word ", 60) + "\nsecond line\nthird line\n"
	s := codeblock.State{LineNumbers: true, Wrap: true}
	s.SetSource(source)
	tt := ui.NewTester(func(c *ui.Context) {
		codeblock.CodeBlock(c, &s, source, codeblock.Options{
			HideHeader: true,
			Controls:   false,
			Height:     160,
			Highlights: []codeblock.CodeLineRange{{First: 1, Last: 3}},
		})
	}, 260, 180)
	s.Editor().Find("word")
	tt.Frame()
	panel, ok := tt.AccessByRole(ui.RoleToolbar, "Find")
	if !ok {
		panel, ok = tt.AccessByRole(ui.RoleToolbar, "查找")
	}
	if !ok || panel.Bounds.H <= 0 {
		t.Fatalf("expected open native find panel, got %+v", panel)
	}
	img := tt.Image()
	// Sample inside the panel interior overlapping the gutter column (x=12..36):
	// neither the highlight row wash nor line-number ink may paint over the panel.
	fill := s.Editor().LineBackgrounds[0].Color.Over(s.Editor().Theme.Background)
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
	height := float32(220)
	s := codeblock.State{LineNumbers: true, Wrap: false}
	tt := ui.NewTester(func(c *ui.Context) {
		codeblock.CodeBlock(c, &s, source, codeblock.Options{Height: height, HideHeader: true})
	}, 320, 420)
	// ScrollTo(300) followed immediately by toggling Wrap and resizing viewport before next frame.
	s.ScrollTo(300)
	s.Wrap = true
	height = 300
	tt.Frame()
	tt.Frame()
	viewH := s.Editor().ViewportHeight()
	lineY := s.Editor().LineTop(299) - s.Editor().ScrollY()
	if viewH <= 0 || lineY < viewH*0.18 || lineY > viewH*0.48 {
		t.Fatalf("ScrollTo(300) after wrap+resize landed at y=%v (viewH=%v), want upper third", lineY, viewH)
	}
	// User scrolling afterwards must stay free (pendingScrollLine cleared).
	before := s.Editor().ScrollY()
	s.Editor().SetScrollY(before + 120)
	tt.Frame()
	if got := s.Editor().ScrollY(); math.Abs(got-(before+120)) > 1 {
		t.Fatalf("manual scroll after ScrollTo was overridden: got %v, want %v", got, before+120)
	}
}

func TestCodeBlockPulseDoesNotRebuildStaticGutterMarksOnOLED(t *testing.T) {
	parent := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Theme
	var b strings.Builder
	for i := 1; i <= 500; i++ {
		fmt.Fprintf(&b, "line %d\n", i)
	}
	source := b.String()
	s := codeblock.State{LineNumbers: true}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(parent)
		codeblock.CodeBlock(c, &s, source, codeblock.Options{
			Height:     200,
			HideHeader: true,
			Highlights: []codeblock.CodeLineRange{{First: 1, Last: 500}},
		})
	}, 440, 240)
	if len(s.Editor().GutterMarks) != 500 {
		t.Fatalf("expected 500 static OLED gutter marks, got %d", len(s.Editor().GutterMarks))
	}
	markPtr := &s.Editor().GutterMarks[0]
	s.ScrollTo(250)
	tt.Frame()
	tt.Advance(theme.DurationSlow + 50*time.Millisecond)
	if len(s.Editor().GutterMarks) != 500 || &s.Editor().GutterMarks[0] != markPtr {
		t.Fatal("pulse animation rebuilt static OLED gutter marks")
	}
	tt.Advance(2*theme.DurationRelease + 50*time.Millisecond)
	if len(s.Editor().LineBackgrounds) != 0 || len(s.Editor().GutterMarks) != 500 || tt.FramePending() {
		t.Fatalf("pulse did not settle cleanly on OLED: bgs=%d marks=%d pending=%t", len(s.Editor().LineBackgrounds), len(s.Editor().GutterMarks), tt.FramePending())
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
			s := codeblock.State{LineNumbers: true}
			tt := ui.NewTesterWith(func(c *ui.Context) {
				codeblock.CodeBlock(c, &s, source, codeblock.Options{Height: 240, HideHeader: true})
			}, 480, 260, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: reduced}})

			s.ScrollTo(500)
			tt.Frame()
			viewH := s.Editor().ViewportHeight()
			lineOffset := s.Editor().LineTop(499) - s.Editor().ScrollY()
			if viewH <= 0 || lineOffset < viewH*0.20 || lineOffset > viewH*0.45 {
				t.Fatalf("ScrollTo(500) landed at viewport y=%v (viewH=%v), want upper third", lineOffset, viewH)
			}
			if len(s.Editor().LineBackgrounds) != 1 || s.Editor().LineBackgrounds[0].First != 499 {
				t.Fatalf("ScrollTo(500) did not activate locate pulse on line 500: %+v", s.Editor().LineBackgrounds)
			}
			view := s.Editor()
			bg := view.Theme.Background
			peak := theme.ContrastRatio(view.LineBackgrounds[0].Color, bg)
			if peak <= 1 {
				t.Fatal("locate pulse started without a visible wash")
			}
			// Advance into fade phase and verify pulse weakens then clears with zero pending frames.
			if reduced {
				tt.Advance(2 * theme.DurationRelease)
				if len(s.Editor().LineBackgrounds) == 0 {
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
			if len(s.Editor().LineBackgrounds) != 0 {
				t.Fatalf("locate pulse did not clear after completion: %+v", s.Editor().LineBackgrounds)
			}
			if tt.FramePending() {
				t.Fatal("settled locate pulse left a pending animation frame")
			}

			// Boundary clamping: first line and last line clamp naturally and trigger pulse.
			s.ScrollTo(1)
			tt.Frame()
			if s.Editor().ScrollY() != 0 || len(s.Editor().LineBackgrounds) != 1 || s.Editor().LineBackgrounds[0].First != 0 {
				t.Fatalf("ScrollTo(1) scroll=%v bgs=%+v", s.Editor().ScrollY(), s.Editor().LineBackgrounds)
			}
			s.ScrollTo(1000)
			tt.Frame()
			first, last := s.Editor().VisibleLines()
			if first > 999 || last < 999 || len(s.Editor().LineBackgrounds) != 1 || s.Editor().LineBackgrounds[0].First != 999 {
				t.Fatalf("ScrollTo(1000) visible=%d..%d bgs=%+v", first, last, s.Editor().LineBackgrounds)
			}
		})
	}
}

func TestCodeBlockStaticSingleLineHighlightRailSurvivesPulseTailFrame(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tok := theme.TokensFor(app.Theme)
	source := "line 1\nline 2\nline 3\nline 4\n"
	s := codeblock.State{LineNumbers: true}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(app.Theme)
		codeblock.CodeBlock(c, &s, source, codeblock.Options{
			HideHeader: true,
			Height:     140,
			Highlights: []codeblock.CodeLineRange{{First: 2, Last: 2}},
		})
	}, 440, 160)
	s.ScrollTo(3)
	tt.Frame()
	if len(s.Editor().LineBackgrounds) != 2 {
		t.Fatalf("expected static + pulse backgrounds during peak, got %+v", s.Editor().LineBackgrounds)
	}
	// Advance to the very tail of the fade where pulseStrength > 0 but pulseColor.A rounds to 0,
	// so LineBackgrounds shrinks back to the single static highlight on line 2.
	tailWait := theme.DurationSlow + 2*theme.DurationRelease - 5*time.Millisecond
	tt.Advance(tailWait)
	if len(s.Editor().LineBackgrounds) != 1 {
		t.Fatalf("expected only static background at pulse tail (A==0), got %+v", s.Editor().LineBackgrounds)
	}
	if !tt.FramePending() {
		t.Fatal("expected pulse animation still active on tail frame")
	}
	img := tt.Image()
	rail := tok.Accent.Blue.Mark
	wantRail := color.RGBA{R: rail.R, G: rail.G, B: rail.B, A: 255}
	yHi := int(s.Editor().LineTop(1)) + 10
	// The 2-DIP static rail starts at the left edge of the editor body (inside the 1-DIP border).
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
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, LightPreset: preset.ID, DarkPreset: preset.ID})
				state := codeblock.State{LineNumbers: true}
				const source = "package demo\n// note\nvar sample = 1\nvar other = 2"
				tt := ui.NewTester(func(c *ui.Context) {
					theme.Adopt(c, app)
					codeblock.CodeBlock(c, &state, source, codeblock.Options{
						HideHeader: true, Language: "go", Height: 116,
						Highlights: []codeblock.CodeLineRange{{First: 2, Last: 2}, {First: 2, Last: 3}},
					})
				}, 360, 132)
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
					check := func(ink ui.Color, label string) {
						for _, face := range []ui.Color{bg, theme.Composite(palette.ActiveLine, bg)} {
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
						saveCodeBlockRender(t, tt, fmt.Sprintf("locate-%s", mode))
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
	if ratio := theme.ContrastRatio(code.Cursor, activeBg); ratio < theme.ContrastNormalText {
		t.Fatalf("OLED cursor contrast on active line %.2f < %.1f (cursor=%v activeBg=%v)", ratio, theme.ContrastNormalText, code.Cursor, activeBg)
	}

	dark := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Theme
	s := codeblock.State{LineNumbers: true}
	ui.NewTester(func(c *ui.Context) {
		c.SetTheme(dark)
		codeblock.CodeBlock(c, &s, "line 1\nline 2\nline 3\n", codeblock.Options{
			HideHeader: true,
			Height:     120,
			Highlights: []codeblock.CodeLineRange{{First: 2, Last: 2}},
		})
	}, 400, 140)
	if len(s.Editor().LineBackgrounds) != 1 {
		t.Fatalf("expected 1 dark highlight, got %+v", s.Editor().LineBackgrounds)
	}
	bg := s.Editor().Theme.Background
	row := s.Editor().LineBackgrounds[0].Color.Over(bg)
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
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	const source = "first line\nsecond line\n"
	s := codeblock.State{LineNumbers: true}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(app.Theme)
		codeblock.CodeBlock(c, &s, source, codeblock.Options{
			HideHeader: true,
			Height:     120,
		})
	}, 360, 140)
	if s.Source() != source || s.Editor().Buffer.LineCount() != 3 {
		t.Fatalf("trailing newline buffer contract changed: source=%q lines=%d", s.Source(), s.Editor().Buffer.LineCount())
	}
	img := tt.Image()
	bg := s.Editor().Theme.Background
	wantBg := color.RGBA{R: bg.R, G: bg.G, B: bg.B, A: 255}
	// Line 2 (index 1) must have visible line number ink in the gutter.
	yLine2Start := int(s.Editor().LineTop(1))
	yLine2End := int(s.Editor().LineTop(2))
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
	// Trailing empty line (index 2) must not paint a phantom line number "3" in the gutter.
	yTrailStart := int(s.Editor().LineTop(2))
	yTrailEnd := int(s.Editor().LineTop(3))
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
		s := codeblock.State{LineNumbers: true}
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(app.Theme)
			codeblock.CodeBlock(c, &s, source, codeblock.Options{
				HideHeader: true,
				Height:     120,
				Highlights: []codeblock.CodeLineRange{{First: 2, Last: 3}},
			})
		}, 360, 140)
		e := s.Editor()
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

		// Static highlight covering the trailing empty line must keep the row wash and rail without painting "3".
		checkTrailing("static highlight", wantRow, 5)

		// Locate pulse on the trailing empty line must still hide "3" while keeping the pulsed row fill.
		s.ScrollTo(3)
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
		s := codeblock.State{LineNumbers: true}
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(oled)
			codeblock.CodeBlock(c, &s, source, codeblock.Options{
				HideHeader: true,
				Height:     120,
				Highlights: []codeblock.CodeLineRange{{First: 1, Last: 3}},
			})
		}, 360, 140)
		e := s.Editor()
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
			// Right side of the gutter holds line numbers; "3" must not appear.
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
