package floatinput_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/floatinput"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFloatInputInsideAndNotchSurfacesAcrossModes(t *testing.T) {
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			inVal := ui.NewSignal("")
			inFillVal := ui.NewSignal("")
			inROVal := ui.NewSignal("")
			inDisVal := ui.NewSignal("")
			notchVal := ui.NewSignal("")

			h := testkit.New(t, func() {
				toks := theme.TokensOf()
				ui.Column().Style(
					s.Size(s.Fill),
					s.Padding(14),
					s.Gap(10),
					s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
				).Children(func() {
					floatinput.Input(inVal, floatinput.Options{Label: prop.Str("InsideEdit"), Style: floatinput.Inside})
					floatinput.Input(inFillVal, floatinput.Options{Label: prop.Str("InsideFilled"), Style: floatinput.Inside, Appearance: input.Filled})
					floatinput.Input(inROVal, floatinput.Options{Label: prop.Str("InsideRO"), Style: floatinput.Inside, ReadOnly: prop.True})
					floatinput.Input(inDisVal, floatinput.Options{Label: prop.Str("InsideDis"), Style: floatinput.Inside}).Disabled(true)
					floatinput.Input(notchVal, floatinput.Options{Label: prop.Str("NotchEdit"), Style: floatinput.Notch})
				})
			}, testkit.WithSize(320, 360), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			h.Frame()

			tok := h.Tokens().Peek()
			img := h.Image()
			inset := testkit.ColorFromStyle(tok.Surface.Inset)
			dis := testkit.ColorFromStyle(tok.Disabled.Surface)
			wantNotch := testkit.ColorFromStyle(tok.Surface.Canvas)
			filled := testkit.ColorFromStyle(theme.Composite(tok.FilledSurface(), tok.Surface.Canvas))
			wantEdit := inset
			if mode == theme.AppearanceLight {
				wantEdit, wantNotch = white, white
			}

			sample := func(label string) color.RGBA {
				t.Helper()
				info := h.MustAccessByRole(ui.RoleTextField, label)
				return img.RGBAAt(int(info.Bounds.X+info.Bounds.W-10), int(info.Bounds.Y+6))
			}

			if got := sample("InsideEdit"); got != wantEdit {
				t.Errorf("%s Inside editable = %v, want %v", mode, got, wantEdit)
			}
			if got := sample("InsideFilled"); got != filled {
				t.Errorf("%s Inside filled = %v, want FilledSurface %v", mode, got, filled)
			}
			if got := sample("InsideRO"); got != dis {
				t.Errorf("%s Inside readonly = %v, want Disabled.Surface %v", mode, got, dis)
			}
			if got := sample("InsideDis"); got != dis {
				t.Errorf("%s Inside disabled = %v, want Disabled.Surface %v", mode, got, dis)
			}
			if got := sample("NotchEdit"); got != wantNotch {
				t.Errorf("%s Notch editable = %v, want %v", mode, got, wantNotch)
			}
		})
	}
}
