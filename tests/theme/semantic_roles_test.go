package theme_test

import (
	"fmt"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSemanticRolesParityAndContrast(t *testing.T) {
	for _, opts := range allPresetCombos() {
		if opts.HighContrastDiff {
			continue
		}
		for _, material := range []theme.PanelMaterial{theme.PanelSolid, theme.PanelTranslucent} {
			opts.PanelMaterial = material
			t.Run(fmt.Sprintf("%s/material=%d", comboName(opts), material), func(t *testing.T) {
				tok := theme.ResolveOptions(opts, false)

				// Border semantic roles match existing helper contracts.
				if tok.Border.Frame != tok.PanelBorder() {
					t.Errorf("Border.Frame = %v, want PanelBorder %v", tok.Border.Frame, tok.PanelBorder())
				}
				if tok.Border.Separator != tok.SeparatorInk(false) {
					t.Errorf("Border.Separator = %v, want SeparatorInk %v", tok.Border.Separator, tok.SeparatorInk(false))
				}
				if tok.Border.Quiet != tok.InsetBorder() || tok.Border.Quiet != tok.QuietBorder(false) {
					t.Errorf("Border.Quiet = %v, want InsetBorder/QuietBorder %v", tok.Border.Quiet, tok.InsetBorder())
				}
				if tok.Border.ControlInset != tok.ControlInsetBorder() {
					t.Errorf("Border.ControlInset = %v, want ControlInsetBorder %v", tok.Border.ControlInset, tok.ControlInsetBorder())
				}
				if tok.Mode == theme.AppearanceBlack {
					if tok.Border.Frame != tok.OLEDFrameBorder(theme.OLEDFrameRest) {
						t.Errorf("OLED Border.Frame = %v, want OLEDFrameRest %v", tok.Border.Frame, tok.OLEDFrameBorder(theme.OLEDFrameRest))
					}
					if tok.Border.FrameHover != tok.OLEDFrameBorder(theme.OLEDFrameHover) {
						t.Errorf("OLED Border.FrameHover = %v, want OLEDFrameHover %v", tok.Border.FrameHover, tok.OLEDFrameBorder(theme.OLEDFrameHover))
					}
					if tok.Border.FrameFocus != tok.OLEDFrameBorder(theme.OLEDFrameFocus) {
						t.Errorf("OLED Border.FrameFocus = %v, want OLEDFrameFocus %v", tok.Border.FrameFocus, tok.OLEDFrameBorder(theme.OLEDFrameFocus))
					}
					if tok.FloatingFrameBorder() != tok.Border.Floating {
						t.Errorf("OLED FloatingFrameBorder = %v, want Border.Floating %v", tok.FloatingFrameBorder(), tok.Border.Floating)
					}
				} else {
					if tok.Border.FrameFocus != tok.Border.Strong {
						t.Errorf("%s Border.FrameFocus = %v, want Border.Strong %v", tok.Mode, tok.Border.FrameFocus, tok.Border.Strong)
					}
					if tok.FloatingFrameBorder() != tok.Border.Frame {
						t.Errorf("%s FloatingFrameBorder = %v, want Border.Frame %v", tok.Mode, tok.FloatingFrameBorder(), tok.Border.Frame)
					}
				}
				if tok.Mode == theme.AppearanceDark {
					if tok.Border.TopHighlight.A == 0 {
						t.Error("Dark Border.TopHighlight must be visible")
					}
				} else if tok.Border.TopHighlight != s.Transparent {
					t.Errorf("%s Border.TopHighlight = %v, want Transparent", tok.Mode, tok.Border.TopHighlight)
				}

				// Surface semantic roles.
				if tok.Surface.Well.A != 255 || tok.Surface.WellHighlight.A != 255 {
					t.Errorf("Surface.Well/WellHighlight must be opaque: %v / %v", tok.Surface.Well, tok.Surface.WellHighlight)
				}
				if tok.Surface.Well == tok.Surface.Canvas || tok.Surface.Well == tok.Surface.WellHighlight {
					t.Errorf("Surface.Well (%v) / WellHighlight (%v) must remain distinct from Canvas (%v)",
						tok.Surface.Well, tok.Surface.WellHighlight, tok.Surface.Canvas)
				}
				if ratio := theme.ContrastRatio(tok.Text.Primary, tok.Surface.Well); ratio < theme.ContrastNormalText {
					t.Errorf("Text.Primary on Surface.Well contrast = %.2f:1, want >= 4.5:1", ratio)
				}
				if tok.Mode == theme.AppearanceBlack {
					if tok.Surface.Well.R != tok.Surface.Well.G || tok.Surface.Well.G != tok.Surface.Well.B {
						t.Errorf("OLED Surface.Well must be neutral gray, got %v", tok.Surface.Well)
					}
					if tok.HighContrast {
						if ratio := theme.ContrastRatio(tok.Surface.Well, tok.Surface.Canvas); ratio < theme.ContrastNonText {
							t.Errorf("OLED HC Surface.Well contrast vs Canvas = %.2f:1, want >= 3.0:1", ratio)
						}
					}
				}
				wantCard := tok.Surface.Raised
				if tok.Mode == theme.AppearanceDark {
					wantCard = tok.Surface.Base
				} else if tok.Mode == theme.AppearanceBlack {
					wantCard = tok.Surface.Canvas
				}
				if tok.Surface.Card != wantCard {
					t.Errorf("Surface.Card = %v, want %v", tok.Surface.Card, wantCard)
				}
				wantPill := tok.Surface.Raised
				if tok.Mode == theme.AppearanceDark {
					wantPill = theme.Composite(tok.Selection.Surface, tok.Surface.Raised)
				} else if tok.Mode == theme.AppearanceBlack {
					wantPill = tok.Selection.Surface
				}
				if tok.Surface.ActivePill != wantPill {
					t.Errorf("Surface.ActivePill = %v, want %v", tok.Surface.ActivePill, wantPill)
				}
				if ratio := theme.ContrastRatio(tok.Selection.Text, tok.Surface.ActivePill); ratio < theme.ContrastNormalText {
					t.Errorf("Selection.Text on Surface.ActivePill contrast = %.2f:1, want >= 4.5:1", ratio)
				}
				if tok.Surface.OverlayOpaque.A != 255 {
					t.Errorf("Surface.OverlayOpaque alpha = %d, want 255", tok.Surface.OverlayOpaque.A)
				}
				if tok.Mode == theme.AppearanceBlack && tok.Surface.OverlayOpaque != s.RGB(0, 0, 0) {
					t.Errorf("OLED Surface.OverlayOpaque = %v, want #000000", tok.Surface.OverlayOpaque)
				}

				// Selection semantic roles.
				if tok.Selection.Outline != tok.SelectionOutline() {
					t.Errorf("Selection.Outline = %v, want SelectionOutline %v", tok.Selection.Outline, tok.SelectionOutline())
				}
				wantOptionSelBorder := tok.Selection.Border
				if tok.Mode == theme.AppearanceBlack && !tok.HighContrast {
					wantOptionSelBorder = s.Transparent
				}
				if tok.OptionSelectionBorder() != wantOptionSelBorder {
					t.Errorf("%s/hc=%t OptionSelectionBorder = %v, want %v", tok.Mode, tok.HighContrast, tok.OptionSelectionBorder(), wantOptionSelBorder)
				}
				checkFill, checkInk := tok.CheckFill()
				if tok.Selection.ControlFill != checkFill || tok.Selection.ControlInk != checkInk {
					t.Errorf("Selection.ControlFill/Ink = (%v,%v), want CheckFill (%v,%v)",
						tok.Selection.ControlFill, tok.Selection.ControlInk, checkFill, checkInk)
				}
				if ratio := theme.ContrastRatio(tok.Selection.ControlInk, tok.Selection.ControlFill); ratio < theme.ContrastNormalText {
					t.Errorf("Selection.ControlInk on ControlFill contrast = %.2f:1, want >= 4.5:1", ratio)
				}
				if tok.Mode == theme.AppearanceBlack {
					if tok.Selection.MatchSurface.A != 255 || tok.Selection.MatchSurface == tok.Surface.Canvas {
						t.Errorf("OLED Selection.MatchSurface = %v, want opaque lifted wash", tok.Selection.MatchSurface)
					}
					if ratio := theme.ContrastRatio(tok.Text.Primary, tok.Selection.MatchSurface); ratio < theme.ContrastNormalText {
						t.Errorf("OLED Text.Primary on MatchSurface contrast = %.2f:1, want >= 4.5:1", ratio)
					}
					if ratio := theme.ContrastRatio(tok.Selection.Text, tok.Selection.MatchSurface); ratio < theme.ContrastNormalText {
						t.Errorf("OLED Selection.Text on MatchSurface contrast = %.2f:1, want >= 4.5:1", ratio)
					}
				} else if tok.Selection.MatchSurface != tok.Selection.TextSurface {
					t.Errorf("%s Selection.MatchSurface = %v, want TextSurface %v", tok.Mode, tok.Selection.MatchSurface, tok.Selection.TextSurface)
				}

				// Focus.CompactWidth.
				wantCompact := theme.BorderWidthBase
				if tok.Focus.Width > theme.BorderWidthStrong {
					wantCompact = tok.Focus.Width
				}
				if tok.Focus.CompactWidth != wantCompact {
					t.Errorf("Focus.CompactWidth = %g, want %g", tok.Focus.CompactWidth, wantCompact)
				}

				// Shadow.LightSubtle.
				if tok.Mode == theme.AppearanceLight {
					if tok.Shadow.LightSubtle != tok.Shadow.Subtle {
						t.Errorf("Light Shadow.LightSubtle = %+v, want Subtle %+v", tok.Shadow.LightSubtle, tok.Shadow.Subtle)
					}
				} else if tok.Shadow.LightSubtle != (theme.ShadowSpec{}) {
					t.Errorf("%s Shadow.LightSubtle = %+v, want zero", tok.Mode, tok.Shadow.LightSubtle)
				}
			})
		}
	}
}

func TestInlineWashContrastAndZeroAllocs(t *testing.T) {
	// Nil pointer receiver falls back safely to default light tokens.
	var nilTok *theme.Tokens
	if got := nilTok.InlineWash(theme.Resolve(theme.AppearanceLight, false).Status.Info); got != theme.Resolve(theme.AppearanceLight, false).Status.Info.Surface {
		t.Fatalf("nil InlineWash = %v, want fallback Info.Surface", got)
	}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			tok := theme.Resolve(mode, hc)
			tones := []struct {
				name string
				tone theme.Tone
			}{
				{"Status.Neutral", tok.Status.Neutral},
				{"Status.Info", tok.Status.Info},
				{"Status.Success", tok.Status.Success},
				{"Status.Warning", tok.Status.Warning},
				{"Status.Danger", tok.Status.Danger},
				{"Accent.Brand", tok.Accent.Brand},
				{"Accent.Blue", tok.Accent.Blue},
				{"Accent.Indigo", tok.Accent.Indigo},
				{"Accent.Purple", tok.Accent.Purple},
				{"Accent.Teal", tok.Accent.Teal},
				{"Accent.Green", tok.Accent.Green},
				{"Accent.Amber", tok.Accent.Amber},
				{"Accent.Rose", tok.Accent.Rose},
			}
			for _, tc := range tones {
				wash := tok.InlineWash(tc.tone)
				if mode != theme.AppearanceBlack {
					if wash != tc.tone.Surface {
						t.Errorf("%s/hc=%t %s InlineWash = %v, want tone.Surface %v", mode, hc, tc.name, wash, tc.tone.Surface)
					}
					continue
				}
				if wash.A != 255 || wash == tok.Surface.Canvas {
					t.Errorf("OLED/hc=%t %s InlineWash = %v, want opaque color distinct from #000000", hc, tc.name, wash)
				}
				if r := theme.ContrastRatio(tc.tone.Text, wash); r < theme.ContrastNormalText {
					t.Errorf("OLED/hc=%t %s tone.Text on InlineWash contrast = %.2f:1, want >= 4.5:1", hc, tc.name, r)
				}
				if r := theme.ContrastRatio(tok.Text.Primary, wash); r < theme.ContrastNormalText {
					t.Errorf("OLED/hc=%t %s Text.Primary on InlineWash contrast = %.2f:1, want >= 4.5:1", hc, tc.name, r)
				}
			}
		}
	}

	// Custom gray, dark, and bright ToneFromSeed inputs on OLED (standard + HC)
	// must maintain WCAG AA contrast (>= 4.5:1) against both tone.Text and Text.Primary.
	customSeeds := []string{
		"#898989", "#767676", "#666666", "#404040",
		"#202020", "#000000", "#ffffff", "#808080",
		"#a0a0a0", "#4b5563", "#3b2f63", "#7c2d12",
	}
	for _, hc := range []bool{false, true} {
		tok := theme.Resolve(theme.AppearanceBlack, hc)
		for _, hex := range customSeeds {
			tone := tok.ToneFromSeed(s.Hex(hex))
			wash := tok.InlineWash(tone)
			if wash.A != 255 || wash == tok.Surface.Canvas {
				t.Errorf("OLED/hc=%t ToneFromSeed(%s) InlineWash = %v, want opaque color distinct from #000000", hc, hex, wash)
			}
			if r := theme.ContrastRatio(tone.Text, wash); r < theme.ContrastNormalText {
				t.Errorf("OLED/hc=%t ToneFromSeed(%s) tone.Text (%s) on InlineWash (%s) = %.3f:1, want >= 4.5:1",
					hc, hex, theme.FormatHex(tone.Text), theme.FormatHex(wash), r)
			}
			if r := theme.ContrastRatio(tok.Text.Primary, wash); r < theme.ContrastNormalText {
				t.Errorf("OLED/hc=%t ToneFromSeed(%s) Text.Primary on InlineWash (%s) = %.3f:1, want >= 4.5:1",
					hc, hex, theme.FormatHex(wash), r)
			}
		}
	}

	// Hand-built dim tone text also shrinks wash weight cleanly toward Canvas.
	oled := theme.Resolve(theme.AppearanceBlack, false)
	dimTone := theme.Tone{Mark: s.Hex("#ffffff"), Text: s.Hex("#767676")}
	if wash := oled.InlineWash(dimTone); theme.ContrastRatio(dimTone.Text, wash) < theme.ContrastNormalText ||
		theme.ContrastRatio(oled.Text.Primary, wash) < theme.ContrastNormalText {
		t.Errorf("OLED dimTone InlineWash = %s failed AA contrast (tone=%.3f, primary=%.3f)",
			theme.FormatHex(wash), theme.ContrastRatio(dimTone.Text, wash), theme.ContrastRatio(oled.Text.Primary, wash))
	}

	if got := oled.InlineWash(theme.Tone{}); got != oled.Surface.Well {
		t.Fatalf("OLED InlineWash(zero Tone) = %v, want Surface.Well %v", got, oled.Surface.Well)
	}
	var sink s.Color
	if allocs := testing.AllocsPerRun(100, func() {
		sink = oled.InlineWash(oled.Accent.Blue)
	}); allocs != 0 || sink.A != 255 {
		t.Fatalf("InlineWash fast-path allocs = %g (sink=%v), want 0 allocs and opaque color", allocs, sink)
	}
	grayTone := oled.ToneFromSeed(s.Hex("#898989"))
	if allocs := testing.AllocsPerRun(100, func() {
		sink = oled.InlineWash(grayTone)
	}); allocs != 0 || sink.A != 255 {
		t.Fatalf("InlineWash contrast-backoff allocs = %g (sink=%v), want 0 allocs and opaque color", allocs, sink)
	}
}

func TestStructureRecipesValidityAndBindCompactControl(t *testing.T) {
	baseTok := theme.ResolveOptions(theme.AppearanceOptions{Mode: theme.AppearanceDark}, false)
	for _, tc := range []struct {
		name   string
		mutate func(*theme.Tokens)
	}{
		{"Surface.OverlayOpaque", func(m *theme.Tokens) { m.Surface.OverlayOpaque = s.RGB(9, 8, 7) }},
		{"Border.Frame", func(m *theme.Tokens) { m.Border.Frame = s.RGB(9, 8, 7) }},
		{"Border.TopHighlight", func(m *theme.Tokens) { m.Border.TopHighlight = s.RGBA(255, 255, 255, .2) }},
		{"Selection.Outline", func(m *theme.Tokens) { m.Selection.Outline = s.RGB(9, 8, 7) }},
		{"Focus.CompactWidth", func(m *theme.Tokens) { m.Focus.CompactWidth = 4 }},
		{"Shadow.Modal", func(m *theme.Tokens) { m.Shadow.Modal.Blur += 2 }},
		{"Shadow.LightSubtle", func(m *theme.Tokens) { m.Shadow.LightSubtle.Blur += 2 }},
	} {
		copyTok := *baseTok
		tc.mutate(&copyTok)
		if copyTok.Recipes.ValidFor(&copyTok) {
			t.Fatalf("Recipes.ValidFor returned true after mutating %s", tc.name)
		}
	}

	// CompactControlStyle nil-safe and live BindCompactControl switches native focus ring
	// off in OLED and restores it in Light/Dark.
	var nilTok *theme.Tokens
	_ = nilTok.CompactControlStyle(false, false)

	var btn ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Background(theme.Color(func(tok *theme.Tokens) s.Color {
			return tok.Surface.Canvas
		}))).Children(func() {
			btn = theme.BindCompactControl(
				ui.ButtonBase().Label("Compact").Style(s.Size(80, 24)),
				nil,
				true,
				false,
			)
		})
	}, testkit.WithSize(160, 80), testkit.WithMode(theme.AppearanceLight))
	h.Key(0, ui.KeyTab)
	h.Frame()
	if !h.Focused("Compact") {
		t.Fatal("Tab did not focus compact control")
	}

	// In Light mode the native outer focus ring renders outside the button box.
	bounds := btn.Bounds()
	lightTok := theme.Resolve(theme.AppearanceLight, false)
	img := h.Image()
	midX, topY := int(bounds.X+bounds.W/2), int(bounds.Y)
	foundOuterLight := false
	for dy := 1; dy <= int(lightTok.Focus.Offset+lightTok.Focus.Width)+2; dy++ {
		if img.RGBAAt(midX, topY-dy) == rgbaOf(lightTok.Focus.Ring) {
			foundOuterLight = true
			break
		}
	}
	if !foundOuterLight {
		t.Error("BindCompactControl missing outer native focus ring in Light mode")
	}

	// Hot-switching to OLED turns off the native outer ring and draws the inset focus stroke.
	h.SetMode(theme.AppearanceBlack)
	h.Frame()
	oledTok := theme.Resolve(theme.AppearanceBlack, false)
	img = h.Image()
	for dy := 1; dy <= int(oledTok.Focus.Offset+oledTok.Focus.Width)+2; dy++ {
		if img.RGBAAt(midX, topY-dy) == rgbaOf(oledTok.Focus.Ring) {
			t.Errorf("BindCompactControl leaked outer focus ring in OLED at dy=%d", dy)
			break
		}
	}
	if got, want := img.RGBAAt(midX, topY), rgbaOf(oledTok.Focus.Ring); got != want {
		t.Errorf("BindCompactControl OLED inset focus stroke = %v, want %v", got, want)
	}

	// Hot-switching back to Dark restores the native outer focus ring.
	h.SetMode(theme.AppearanceDark)
	h.Frame()
	darkTok := theme.Resolve(theme.AppearanceDark, false)
	img = h.Image()
	foundOuterDark := false
	for dy := 1; dy <= int(darkTok.Focus.Offset+darkTok.Focus.Width)+2; dy++ {
		if img.RGBAAt(midX, topY-dy) == rgbaOf(darkTok.Focus.Ring) {
			foundOuterDark = true
			break
		}
	}
	if !foundOuterDark {
		t.Error("BindCompactControl did not restore outer native focus ring in Dark mode")
	}
}

type constantTokensReader struct {
	tok *theme.Tokens
}

func (r constantTokensReader) Get() *theme.Tokens  { return r.tok }
func (r constantTokensReader) Peek() *theme.Tokens { return r.tok }

type countingTokensReader struct {
	src  *ui.Signal[*theme.Tokens]
	gets int
}

func (r *countingTokensReader) Get() *theme.Tokens {
	r.gets++
	return r.src.Get()
}

func (r *countingTokensReader) Peek() *theme.Tokens { return r.src.Peek() }

func TestBindCompactControlStaticReaderAndUnmountCleanup(t *testing.T) {
	lightTok := theme.Resolve(theme.AppearanceLight, false)
	darkTok := theme.Resolve(theme.AppearanceDark, false)
	oledTok := theme.Resolve(theme.AppearanceBlack, false)

	// 1. Constant read-only Reader[*theme.Tokens] must produce zero StaticEffects
	// and configure the focus ring synchronously on initial mount.
	var oledBtn ui.Element
	hConst := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Background(theme.Color(func(tok *theme.Tokens) s.Color {
			return tok.Surface.Canvas
		}))).Children(func() {
			oledBtn = theme.BindCompactControl(
				ui.ButtonBase().Label("ConstOLED").Style(s.Size(80, 24)),
				constantTokensReader{tok: oledTok},
				true,
				false,
			)
		})
	}, testkit.WithSize(160, 80), testkit.WithMode(theme.AppearanceLight))

	if got := hConst.StaticEffects(); len(got) != 0 {
		t.Fatalf("constant reader triggered StaticEffects: %v", got)
	}
	hConst.Key(0, ui.KeyTab)
	hConst.Frame()
	if !hConst.Focused("ConstOLED") {
		t.Fatal("Tab did not focus constant-reader compact control")
	}
	bounds := oledBtn.Bounds()
	midX, topY := int(bounds.X+bounds.W/2), int(bounds.Y)
	img := hConst.Image()
	for dy := 1; dy <= int(lightTok.Focus.Offset+lightTok.Focus.Width)+2; dy++ {
		if img.RGBAAt(midX, topY-dy) == rgbaOf(lightTok.Focus.Ring) || img.RGBAAt(midX, topY-dy) == rgbaOf(oledTok.Focus.Ring) {
			t.Errorf("constant OLED reader leaked outer focus ring at dy=%d", dy)
			break
		}
	}
	if got, want := img.RGBAAt(midX, topY), rgbaOf(oledTok.Focus.Ring); got != want {
		t.Errorf("constant OLED reader inset focus stroke = %v, want %v", got, want)
	}
	// Window mode changes must not trigger StaticEffects or alter the constant binding.
	hConst.SetMode(theme.AppearanceDark)
	hConst.Frame()
	if got := hConst.StaticEffects(); len(got) != 0 {
		t.Fatalf("constant reader triggered StaticEffects after mode switch: %v", got)
	}

	// 2. Unmounting a BindCompactControl subtree disposes its watcher cleanly.
	show := ui.NewSignal(true)
	sig := ui.NewSignal(lightTok)
	counter := &countingTokensReader{src: sig}
	hCleanup := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			ui.Show(show, func() {
				theme.BindCompactControl(
					ui.ButtonBase().Label("Mounted").Style(s.Size(80, 24)),
					counter,
					true,
					false,
				)
			})
		})
	}, testkit.WithSize(160, 80), testkit.WithMode(theme.AppearanceLight))

	initialGets := counter.gets
	if initialGets == 0 {
		t.Fatal("expected initial mount read on reactive reader")
	}
	sig.Set(oledTok)
	hCleanup.Frame()
	if counter.gets <= initialGets {
		t.Fatalf("reactive reader did not re-read after signal update (gets=%d, initial=%d)", counter.gets, initialGets)
	}

	show.Set(false)
	hCleanup.Frame()
	getsAfterUnmount := counter.gets

	sig.Set(darkTok)
	hCleanup.Frame()
	hCleanup.SetMode(theme.AppearanceBlack)
	hCleanup.Frame()
	if counter.gets != getsAfterUnmount {
		t.Fatalf("unmounted BindCompactControl watcher still ran: gets=%d, want %d", counter.gets, getsAfterUnmount)
	}
}

func TestThreeThemeZeroPixelRegressionAndNewRecipes(t *testing.T) {
	// Expected canonical legacy pixel colors for unmodified default Light, Dark,
	// and OLED Pure Black themes, verified via ui.Tester.Image().
	cases := []struct {
		mode           theme.AppearanceMode
		wantCanvas     color.RGBA
		wantPanelFace  color.RGBA
		wantInsetFace  color.RGBA
		wantPanelEdge  color.RGBA
		wantCardFace   color.RGBA
		wantOverlayOp  color.RGBA
		wantDialogEdge color.RGBA
	}{
		{
			mode:           theme.AppearanceLight,
			wantCanvas:     rgbaOf(s.Hex("#f7f6f2")),
			wantPanelFace:  rgbaOf(s.Hex("#eeede8")),
			wantInsetFace:  rgbaOf(s.Hex("#eeece6")),
			wantPanelEdge:  rgbaOf(theme.Composite(s.Hex("#d2cec3").Alpha(.72), s.Hex("#eeede8"))),
			wantCardFace:   rgbaOf(s.Hex("#fcfbf9")),
			wantOverlayOp:  rgbaOf(s.Hex("#ffffff")),
			wantDialogEdge: rgbaOf(theme.Composite(s.Hex("#d2cec3").Alpha(.82), theme.Composite(s.Hex("#ffffff").Alpha(.84), s.Hex("#f7f6f2")))),
		},
		{
			mode:           theme.AppearanceDark,
			wantCanvas:     rgbaOf(s.Hex("#1e1e1c")),
			wantPanelFace:  rgbaOf(s.Hex("#272725")),
			wantInsetFace:  rgbaOf(s.Hex("#191918")),
			wantPanelEdge:  rgbaOf(theme.Composite(s.Hex("#41413b").Alpha(.65), s.Hex("#272725"))),
			wantCardFace:   rgbaOf(s.Hex("#272725")),
			wantOverlayOp:  rgbaOf(s.Hex("#2a2a27")),
			wantDialogEdge: rgbaOf(s.Hex("#41413b")),
		},
		{
			mode:           theme.AppearanceBlack,
			wantCanvas:     rgbaOf(s.Hex("#000000")),
			wantPanelFace:  rgbaOf(s.Hex("#000000")),
			wantInsetFace:  rgbaOf(s.Hex("#000000")),
			wantPanelEdge:  rgbaOf(s.Hex("#2e2e2e")),
			wantCardFace:   rgbaOf(s.Hex("#000000")),
			wantOverlayOp:  rgbaOf(s.Hex("#000000")),
			wantDialogEdge: rgbaOf(s.Hex("#5c5c5c")),
		},
	}

	for _, tc := range cases {
		t.Run(string(tc.mode), func(t *testing.T) {
			var panelEl, insetEl, cardEl, wellEl, opaqueEl, dialogEl, quietEl ui.Element
			h := testkit.New(t, func() {
				ui.Column().Style(
					s.Size(s.Fill),
					s.Padding(12),
					s.Gap(8),
					theme.Style(func(tok *theme.Tokens) s.Attr { return tok.Recipes.SurfaceCanvas }),
				).Children(func() {
					panelEl = ui.Box().Style(s.Size(120, 24), theme.Style(func(tok *theme.Tokens) s.Attr { return tok.Recipes.Panel }))
					insetEl = ui.Box().Style(s.Size(120, 24), theme.Style(func(tok *theme.Tokens) s.Attr { return tok.Recipes.Inset }))
					cardEl = ui.Box().Style(s.Size(120, 24), s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Surface.Card })))
					wellEl = ui.Box().Style(s.Size(120, 24), s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Surface.Well })))
					quietEl = ui.ButtonBase().Label("Quiet").Style(s.Size(120, 24), theme.Style(func(tok *theme.Tokens) s.Attr { return tok.Recipes.QuietInteractive }))
					// Place elevated surfaces in a separate row with generous gap so
					// drop shadows do not overlap the non-shadowed samples above.
					ui.Row().Style(s.Margin(40, 0, 0, 0), s.Gap(60)).Children(func() {
						opaqueEl = ui.Box().Style(s.Size(100, 28), theme.Style(func(tok *theme.Tokens) s.Attr { return tok.Recipes.FloatingOpaque }))
						dialogEl = ui.Box().Style(s.Size(100, 28), theme.Style(func(tok *theme.Tokens) s.Attr { return tok.Recipes.Dialog }))
					})
				})
			}, testkit.WithSize(360, 320), testkit.WithAppearanceOptions(theme.AppearanceOptions{
				Mode:          tc.mode,
				PanelMaterial: theme.PanelTranslucent,
			}))

			tok := h.Tokens().Peek()
			img := h.Image()

			centerOf := func(el ui.Element) color.RGBA {
				b := el.Bounds()
				return img.RGBAAt(int(b.X+b.W/2), int(b.Y+b.H/2))
			}
			topEdgeOf := func(el ui.Element) color.RGBA {
				b := el.Bounds()
				return img.RGBAAt(int(b.X+b.W/2), int(b.Y))
			}

			// Verify unmodified canvas, panel, and inset pixels stay exact (zero pixel drift).
			if got := img.RGBAAt(4, 4); got != tc.wantCanvas {
				t.Errorf("canvas pixel = %v, want %v", got, tc.wantCanvas)
			}
			if got := centerOf(panelEl); got != tc.wantPanelFace {
				t.Errorf("Panel interior = %v, want %v", got, tc.wantPanelFace)
			}
			if got := topEdgeOf(panelEl); got != tc.wantPanelEdge {
				t.Errorf("Panel top border = %v, want %v", got, tc.wantPanelEdge)
			}
			if got := centerOf(insetEl); got != tc.wantInsetFace {
				t.Errorf("Inset interior = %v, want %v", got, tc.wantInsetFace)
			}

			// Verify new semantic surface roles & structure recipes render exact pixels.
			if got := centerOf(cardEl); got != tc.wantCardFace {
				t.Errorf("Surface.Card interior = %v, want %v", got, tc.wantCardFace)
			}
			if got := centerOf(wellEl); got != rgbaOf(tok.Surface.Well) {
				t.Errorf("Surface.Well interior = %v, want %v", got, rgbaOf(tok.Surface.Well))
			}
			// FloatingOpaque must stay fully opaque even when PanelMaterial == PanelTranslucent.
			if got := centerOf(opaqueEl); got != tc.wantOverlayOp {
				t.Errorf("Recipes.FloatingOpaque interior = %v, want opaque %v", got, tc.wantOverlayOp)
			}
			if got := topEdgeOf(dialogEl); got != tc.wantDialogEdge {
				t.Errorf("Recipes.Dialog top border = %v, want %v", got, tc.wantDialogEdge)
			}
			// QuietInteractive starts transparent/canvas at rest.
			if got := centerOf(quietEl); got != tc.wantCanvas {
				t.Errorf("Recipes.QuietInteractive resting interior = %v, want canvas %v", got, tc.wantCanvas)
			}
		})
	}
}

func TestCustomTokensFloatingFrameAndOptionSelectionBorder(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		custom := *theme.Resolve(mode, false)
		custom.Traits.StrokeElevation = true
		custom.Border.Frame = s.RGB(214, 92, 48)
		custom.Border.Floating = s.RGB(48, 168, 112)
		custom.Selection.Border = s.RGB(224, 152, 40)
		if got := custom.FloatingFrameBorder(); got != custom.Border.Frame {
			t.Errorf("%s custom StrokeElevation=true FloatingFrameBorder = %v, want Border.Frame %v", mode, got, custom.Border.Frame)
		}
		if got := custom.OptionSelectionBorder(); got != custom.Selection.Border {
			t.Errorf("%s custom StrokeElevation=true OptionSelectionBorder = %v, want Selection.Border %v", mode, got, custom.Selection.Border)
		}
	}

	// Zero-Mode custom tokens also default to Border.Frame and Selection.Border.
	bare := theme.Tokens{
		Traits: theme.AppearanceTraits{StrokeElevation: true},
		Border: theme.BorderTokens{
			Frame:    s.RGB(200, 100, 50),
			Floating: s.RGB(50, 150, 100),
		},
		Selection: theme.SelectionTokens{Border: s.RGB(180, 120, 40)},
	}
	if got := bare.FloatingFrameBorder(); got != bare.Border.Frame {
		t.Errorf("bare custom FloatingFrameBorder = %v, want Border.Frame %v", got, bare.Border.Frame)
	}
	if got := bare.OptionSelectionBorder(); got != bare.Selection.Border {
		t.Errorf("bare custom OptionSelectionBorder = %v, want Selection.Border %v", got, bare.Selection.Border)
	}

	// Pure Black OLED without StrokeElevation falls back to Border.Frame and Selection.Border.
	blackFlat := *theme.Resolve(theme.AppearanceBlack, false)
	blackFlat.Traits.StrokeElevation = false
	if got := blackFlat.FloatingFrameBorder(); got != blackFlat.Border.Frame {
		t.Errorf("OLED StrokeElevation=false FloatingFrameBorder = %v, want Border.Frame %v", got, blackFlat.Border.Frame)
	}
	if got := blackFlat.OptionSelectionBorder(); got != blackFlat.Selection.Border {
		t.Errorf("OLED StrokeElevation=false OptionSelectionBorder = %v, want Selection.Border %v", got, blackFlat.Selection.Border)
	}
}
