package theme_test

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSurfaceRoles(t *testing.T) {
	var empty *theme.Tokens
	if ink, draw := empty.HighlightOutline(); draw || ink != (s.Color{}) || empty.FilledSurface() != (s.Color{}) || empty.FrameStyle(8, true, true) != (s.Attr{}) {
		t.Fatal("nil tokens must not paint")
	}
	var tok theme.Tokens
	if tok.FrameStyle(8, false, false) != (s.Attr{}) || tok.FilledSurface() != tok.Surface.Base.Mix(tok.Text.Primary, .06) {
		t.Fatal("unexpected zero token frame or fill")
	}
	tok.Surface.Hover = s.Palette.Surface
	tok.Surface.Base = s.P3(1, 0, 0)
	tok.Surface.Raised = s.LightDark(s.Palette.Text, s.Palette.Surface)
	tok.Text.Primary = s.RGBA(33, 44, 55, .6)
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		tok.Mode = mode
		tok.Traits.FlatRestingSurfaces = false
		want := tok.Surface.Base.Mix(tok.Text.Primary, .06)
		if mode == theme.AppearanceDark {
			want = tok.Surface.Raised.Mix(tok.Text.Primary, .045)
		}
		if tok.FilledSurface() != want {
			t.Errorf("%s filled face mismatch", mode)
		}
		tok.Traits.FlatRestingSurfaces = true
		if tok.FilledSurface() != tok.Surface.Hover {
			t.Errorf("%s flat face mismatch", mode)
		}
	}
	for _, ring := range []s.Color{s.Transparent, s.Palette.Text, tok.Surface.Base} {
		tok.Focus.Ring = ring
		for _, strong := range []bool{true, false} {
			tok.HighContrast = !strong
			tok.Traits.StrongBorders = strong
			if ink, draw := tok.HighlightOutline(); ink != ring || draw != strong {
				t.Errorf("HighlightOutline = %v %v, want %v %v", ink, draw, ring, strong)
			}
		}
		if theme.DisabledValueColor(ring, tok.Text.Primary) != ring.Mix(tok.Text.Primary, .4) {
			t.Error("disabled value must blend from the supplied base")
		}
	}
}

func TestFrameStyleStates(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			tok := theme.Resolve(mode, hc)
			if n := testing.AllocsPerRun(100, func() {
				_ = tok.FilledSurface()
				_, _ = tok.HighlightOutline()
				_ = theme.DisabledValueColor(tok.Surface.Card, tok.Text.Primary)
				for _, r := range []float32{tok.Radius.Card, tok.Radius.Panel} {
					_ = tok.FrameStyle(r, false, false)
					_ = tok.FrameStyle(r, true, false)
					_ = tok.FrameStyle(r, true, true)
				}
			}); n != 0 {
				t.Errorf("%s HC=%v allocs = %g", mode, hc, n)
			}
			checkFrame(t, tok)
			custom := *tok
			custom.Traits.StrokeElevation = !custom.Traits.StrokeElevation
			custom.Border.Frame = s.RGB(20, 35, 80)
			custom.Border.FrameHover = s.RGB(40, 50, 90)
			custom.Border.FrameFocus = s.RGB(90, 70, 60)
			custom.Surface.Card = s.RGB(31, 14, 28)
			checkFrame(t, &custom)
		}
	}
}

func checkFrame(t *testing.T, tok *theme.Tokens) {
	t.Helper()
	edges := [3]s.Color{tok.Border.Frame, tok.Border.FrameHover, tok.Border.FrameFocus}
	face := tok.Surface.Card
	if tok.Traits.StrokeElevation {
		edges = [3]s.Color{s.Hex("#2e2e2e"), s.Hex("#454545"), s.Hex("#5c5c5c")}
		if tok.HighContrast {
			edges = [3]s.Color{tok.Border.Base, tok.Border.Strong, tok.Focus.Ring}
		}
		face = s.RGB(0, 0, 0)
	}
	shadow := tok.Shadow.Card
	if tok.Traits.StrokeElevation {
		shadow = theme.ShadowSpec{}
	}
	render := func(reference bool) []byte {
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(16), s.Gap(16)).Children(func() {
				for i, edge := range edges {
					radius := tok.Radius.Card
					var frame s.Attr
					if reference {
						frame = s.Of(s.Background(face), s.BorderWidth(1), s.BorderColor(edge), s.Radius(radius), shadow.Attr())
					} else {
						frame = tok.FrameStyle(radius, i > 0, i == 2)
					}
					ui.Box().Style(s.Size(80, 40), frame)
				}
			})
		}, testkit.WithSize(160, 200))
		defer h.Close()
		h.SettleFrames(1)
		return testkit.CloneRGBA(h.Image()).Pix
	}
	if !bytes.Equal(render(true), render(false)) {
		t.Errorf("frame mismatch for %s stroke=%t HC=%t", tok.Mode, tok.Traits.StrokeElevation, tok.HighContrast)
	}
}
