package numberinput_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/numberinput"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestNumberDecimalAndAutoValueFieldSurfaceAcrossModes(t *testing.T) {
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			numVal := ui.NewSignal("12")
			numFillVal := ui.NewSignal("12")
			numROVal := ui.NewSignal("12")
			numDisVal := ui.NewSignal("12")
			decVal := ui.NewSignal("1.50")
			decDisVal := ui.NewSignal("1.50")
			autoVal := ui.NewSignal("")
			autoROVal := ui.NewSignal("")

			var decEl, decDisEl, autoEl, autoROEl ui.Element
			h := testkit.New(t, func() {
				toks := theme.TokensOf()
				ui.Column().Style(
					s.Size(s.Fill),
					s.Padding(12),
					s.Gap(8),
					s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
				).Children(func() {
					numberinput.NumberInput(numVal, numberinput.NumberOptions{Label: prop.Str("NumEdit")})
					numberinput.NumberInput(numFillVal, numberinput.NumberOptions{Label: prop.Str("NumFilled"), Appearance: input.Filled})
					numberinput.NumberInput(numROVal, numberinput.NumberOptions{Label: prop.Str("NumRO"), ReadOnly: prop.True})
					numberinput.NumberInput(numDisVal, numberinput.NumberOptions{Label: prop.Str("NumDis")}).Disabled(true)
					decEl = numberinput.DecimalInput(decVal, numberinput.DecimalInputOptions{Label: prop.Str("DecEdit"), Step: "0.25"})
					decDisEl = numberinput.DecimalInput(decDisVal, numberinput.DecimalInputOptions{Label: prop.Str("DecDis"), Step: "0.25"}).Disabled(true)
					autoEl = numberinput.AutoValue(autoVal, numberinput.AutoValueOptions{Label: prop.Str("AutoEdit"), AutoValue: prop.Str("default")})
					autoROEl = numberinput.AutoValue(autoROVal, numberinput.AutoValueOptions{Label: prop.Str("AutoRO"), AutoValue: prop.Str("default"), ReadOnly: prop.True})
				})
			}, testkit.WithSize(320, 420), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			tok := h.Tokens().Peek()
			img := h.Image()
			inset := testkit.ColorFromStyle(tok.Surface.Inset)
			dis := testkit.ColorFromStyle(tok.Disabled.Surface)
			filled := testkit.ColorFromStyle(theme.Composite(tok.FilledSurface(), tok.Surface.Canvas))
			wantEdit := inset
			if mode == theme.AppearanceLight {
				wantEdit = white
			}

			sampleField := func(name string) color.RGBA {
				t.Helper()
				info := h.MustAccessByRole(ui.RoleTextField, name)
				return img.RGBAAt(int(info.Bounds.X+info.Bounds.W-10), int(info.Bounds.Y+4))
			}
			sampleBox := func(el ui.Element) color.RGBA {
				b := el.Bounds()
				return img.RGBAAt(int(b.X+b.W/2), int(b.Y+3))
			}

			if got := sampleField("NumEdit"); got != wantEdit {
				t.Errorf("%s editable NumberInput = %v, want %v", mode, got, wantEdit)
			}
			if got := sampleField("NumFilled"); got != filled {
				t.Errorf("%s filled NumberInput = %v, want FilledSurface %v", mode, got, filled)
			}
			if got := sampleField("NumRO"); got != dis {
				t.Errorf("%s readonly NumberInput = %v, want Disabled.Surface %v", mode, got, dis)
			}
			if got := sampleField("NumDis"); got != dis {
				t.Errorf("%s disabled NumberInput = %v, want Disabled.Surface %v", mode, got, dis)
			}
			if got := sampleBox(decEl); got != wantEdit {
				t.Errorf("%s editable DecimalInput = %v, want %v", mode, got, wantEdit)
			}
			if got := sampleBox(decDisEl); got != dis {
				t.Errorf("%s disabled DecimalInput = %v, want Disabled.Surface %v", mode, got, dis)
			}
			if got := sampleBox(autoEl); got != wantEdit {
				t.Errorf("%s editable AutoValue = %v, want %v", mode, got, wantEdit)
			}
			if got := sampleBox(autoROEl); got != dis {
				t.Errorf("%s readonly AutoValue = %v, want Disabled.Surface %v", mode, got, dis)
			}
		})
	}
}
