package colorpicker_test

import (
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestColorPickerDraftExitShellMatchesLiveFieldSurface(t *testing.T) {
	lightWhite := color.RGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}

	cases := []struct {
		name           string
		initialRO      bool
		flipROOnClose  bool
		closeViaEscape bool
	}{
		{name: "editable-close", initialRO: false},
		{name: "readonly-close", initialRO: true, closeViaEscape: true},
		{name: "readonly-callback-clears-readonly", initialRO: true, flipROOnClose: true},
		{name: "editable-callback-sets-readonly", initialRO: false, flipROOnClose: true},
	}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, tc := range cases {
			t.Run(string(mode)+"/"+tc.name, func(t *testing.T) {
				st := colorpicker.NewState(false, colorpicker.FormatHex)
				col := ui.NewSignal(s.Hex("#2563EB"))
				ro := ui.NewSignal(tc.initialRO)
				tt := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
						colorpicker.ColorPicker(st, col, colorpicker.Options{
							Label:    prop.Str("Accent"),
							ReadOnly: ro.Get,
							OnOpenChange: func(open bool) {
								if !open && tc.flipROOnClose {
									ro.Set(!tc.initialRO)
								}
							},
						})
					})
				}, testkit.WithSize(440, 560), testkit.WithMode(mode))
				tt.SetLocale("en")
				tt.Frame()

				st.SetOpen(true)
				tt.Frame()
				tt.Advance(time.Second)

				field := pickerPart(t, tt, ui.RoleTextField, "Color value")
				pxX := int(field.Bounds.X + field.Bounds.W - 6)
				pxY := int(field.Bounds.Y + field.Bounds.H/2)

				tok := tt.Tokens().Peek()
				inset := color.RGBA{R: tok.Surface.Inset.R, G: tok.Surface.Inset.G, B: tok.Surface.Inset.B, A: 0xFF}
				dis := color.RGBA{R: tok.Disabled.Surface.R, G: tok.Disabled.Surface.G, B: tok.Disabled.Surface.B, A: 0xFF}
				editFace := inset
				if mode == theme.AppearanceLight {
					editFace = lightWhite
				} else if mode == theme.AppearanceBlack {
					editFace = color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 0xFF}
				}

				wantLive := editFace
				wantExit := editFace
				if tc.initialRO {
					wantLive = dis
					// Read-only exit retains Surface.Inset across modes so Light does not flash white
					// and Dark/Black keep their original exit fill.
					wantExit = inset
				}

				livePx := tt.Image().RGBAAt(pxX, pxY)
				if livePx != wantLive {
					t.Fatalf("live draft input pixel = %v, want %v", livePx, wantLive)
				}

				if tc.closeViaEscape {
					tt.Key(0, ui.KeyEscape)
				} else {
					st.SetOpen(false)
				}
				tt.Frame()

				exitPx := tt.Image().RGBAAt(pxX, pxY)
				if exitPx != wantExit {
					t.Fatalf("first exit frame draft input pixel = %v, want %v (live=%v)", exitPx, wantExit, livePx)
				}
			})
		}
	}
}
