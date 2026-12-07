package radiocard_test

import (
	"fmt"
	"image/color"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/radiocard"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRadioCardsOptionDisabledBeforeRelease(t *testing.T) {
	selected := "a"
	var changes []string
	accept := false
	options := []radiocard.RadioCardOption{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}
	tt := ui.NewTester(func(c *ui.Context) {
		radiocard.RadioCards(c, &selected, options, radiocard.RadioCardsOptions{
			Label: "Plan",
			OnChange: func(id string) {
				if selected != id {
					t.Fatalf("callback ran before the binding updated: selected %q, callback %q", selected, id)
				}
				changes = append(changes, id)
				if !accept {
					selected = "a"
				}
			},
		})
	}, 460, 150)
	b := radioMotionBounds(t, tt, "Beta")
	x, y := b.X+b.W/2, b.Y+b.H/2
	tt.Press(x, y)
	// Availability can change before the frame that handles the release.
	options[1].DisabledReason = "No longer available"
	tt.Release(x, y)
	info, ok := tt.AccessByRole(ui.RoleRadio, "Beta")
	if selected != "a" || len(changes) != 0 || !ok || !info.Disabled || info.Checked {
		t.Fatalf("disabled option accepted release: selected %q, callbacks %v, radio %+v", selected, changes, info)
	}
	options[1].DisabledReason = ""
	tt.Frame()
	if err := tt.Click("Beta"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	info, ok = tt.AccessByRole(ui.RoleRadio, "Beta")
	if selected != "a" || !slices.Equal(changes, []string{"b"}) || !ok || info.Checked || !tt.Focused("Beta") {
		t.Fatalf("host rejection did not preserve the model and focus: selected %q, callbacks %v, radio %+v", selected, changes, info)
	}
	accept = true
	tt.Key(0, ui.KeySpace)
	if selected != "b" || !slices.Equal(changes, []string{"b", "b"}) {
		t.Fatalf("re-enabled option failed to accept Space: selected %q, callbacks %v", selected, changes)
	}
}

func TestDisabledSelectionKeepsItsMarkWithoutAnActiveAccent(t *testing.T) {
	for _, o := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight}, {Mode: theme.AppearanceDark}, {Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		name := string(o.Mode)
		if o.HighContrast {
			name += "-high-contrast"
		}
		t.Run(name, func(t *testing.T) {
			a := theme.NewAppearance(o)
			tok := a.Tokens()
			selected, disabled := "a", false
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(a.Theme)
				ui.Column(c).Fill().Padding(16).Children(func() {
					radiocard.RadioCards(c, &selected, []radiocard.RadioCardOption{
						{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"},
					}, radiocard.RadioCardsOptions{Label: "Plan", Disabled: disabled, ReduceMotion: true})
				})
			}, 460, 150)
			r := radioMotionBounds(t, tt, "Alpha")
			b := radioMotionBounds(t, tt, "Beta")
			check := func(label string, x, y float32, c ui.Color) {
				t.Helper()
				want := color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
				got := tt.Image().RGBAAt(int(x), int(y))
				// The software rasterizer can round source-over blending by one byte.
				dr, dg, db := int(got.R)-int(want.R), int(got.G)-int(want.G), int(got.B)-int(want.B)
				if got.A != want.A || max(dr, dg, db) > 1 || min(dr, dg, db) < -1 {
					t.Errorf("%s = %v, want %v", label, got, want)
				}
			}
			check("unselected edge", b.X+b.W/2, b.Y, tok.Border.Control)
			check("selected edge", r.X+r.W/2, r.Y, tok.Selection.Border)
			check("selected face", r.X+r.W/2, r.Y+8, theme.Composite(tok.Selection.Surface, tok.Surface.Canvas))
			disabled = true
			tt.Frame()
			check("disabled edge", r.X+r.W/2, r.Y, theme.Composite(tok.Disabled.Border, tok.Disabled.Surface))
			// The first child in the content row is the 16 DIP radio mark.
			check("disabled mark", r.X+25, r.Y+27, tok.Disabled.Icon)
			info, _ := tt.AccessByRole(ui.RoleRadio, "Alpha")
			if !info.Disabled || !info.Checked {
				t.Fatal("disabled presentation erased checked semantics")
			}
			if err := tt.Click("Beta"); err != nil {
				t.Fatal(err)
			}
			if selected != "a" {
				t.Fatal("disabled card group accepted a new choice")
			}
		})
	}
}

func TestRadioCardDisabledTitleOutranksSupportAndMeta(t *testing.T) {
	for _, o := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		t.Run(fmt.Sprintf("%s/hc=%t", o.Mode, o.HighContrast), func(t *testing.T) {
			app := theme.NewAppearance(o)
			tok := app.Tokens()
			selected := "a"
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Padding(16).Children(func() {
					radiocard.RadioCards(c, &selected, []radiocard.RadioCardOption{
						{ID: "a", Label: "Desktop plan", Description: "Immediate notifications", Meta: "Included"},
						{ID: "b", Label: "Mobile push", Description: "Deliver reminders away", Meta: "Locked", DisabledReason: "Bind mobile device"},
					}, radiocard.RadioCardsOptions{Layout: radiocard.RadioCardsList, ReduceMotion: true})
				})
			}, 560, 260)
			enabledCard := radioMotionBounds(t, tt, "Desktop plan")
			disabledCard := radioMotionBounds(t, tt, "Mobile push")
			img := tt.Image()
			peakContrast := func(box ui.Rect, bg ui.Color) float64 {
				best := 1.0
				for y := int(box.Y); y < int(box.Y+box.H); y++ {
					for x := int(box.X); x < int(box.X+box.W); x++ {
						px := img.RGBAAt(x, y)
						best = max(best, theme.ContrastRatio(ui.RGB(px.R, px.G, px.B), bg))
					}
				}
				return best
			}
			bgDisabled := tok.Disabled.Surface
			bgEnabled := theme.Composite(tok.Selection.Surface, tok.Surface.Canvas)
			enabledTitle := peakContrast(ui.Rect{X: enabledCard.X + 44, Y: enabledCard.Y + 14, W: 160, H: 22}, bgEnabled)
			disabledTitle := peakContrast(ui.Rect{X: disabledCard.X + 44, Y: disabledCard.Y + 14, W: 160, H: 22}, bgDisabled)
			disabledDesc := peakContrast(ui.Rect{X: disabledCard.X + 44, Y: disabledCard.Y + 38, W: 220, H: 22}, bgDisabled)
			disabledMeta := peakContrast(ui.Rect{X: disabledCard.X + disabledCard.W - 120, Y: disabledCard.Y + 14, W: 100, H: 24}, bgDisabled)
			if disabledTitle <= disabledDesc || disabledTitle <= disabledMeta {
				t.Fatalf("disabled title contrast %.2f must exceed description %.2f and meta %.2f", disabledTitle, disabledDesc, disabledMeta)
			}
			if disabledTitle >= enabledTitle {
				t.Fatalf("disabled title contrast %.2f must stay quieter than enabled title %.2f", disabledTitle, enabledTitle)
			}
		})
	}
}

func TestRadioCardHoverStaysQuieterThanSelected(t *testing.T) {
	colorDist := func(a color.RGBA, b ui.Color) int {
		dr := int(a.R) - int(b.R)
		dg := int(a.G) - int(b.G)
		db := int(a.B) - int(b.B)
		return dr*dr + dg*dg + db*db
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			selected := "a"
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Padding(16).Background(tok.Surface.Canvas).Children(func() {
					radiocard.RadioCards(c, &selected, []radiocard.RadioCardOption{
						{ID: "a", Label: "Alpha"},
						{ID: "b", Label: "Beta"},
					}, radiocard.RadioCardsOptions{Label: "Plan", ReduceMotion: true})
				})
			}, 460, 150)

			selBox := radioMotionBounds(t, tt, "Alpha")
			hovBox := radioMotionBounds(t, tt, "Beta")
			tt.Move(hovBox.X+hovBox.W/2, hovBox.Y+hovBox.H/2)
			tt.Frame()

			img := tt.Image()
			selFace := img.RGBAAt(int(selBox.X+selBox.W/2), int(selBox.Y+8))
			hovFace := img.RGBAAt(int(hovBox.X+hovBox.W/2), int(hovBox.Y+8))
			if colorDist(hovFace, tok.Surface.Canvas) >= colorDist(selFace, tok.Surface.Canvas) {
				t.Fatalf("hovered unselected face %v must stay quieter from canvas %v than selected face %v",
					hovFace, tok.Surface.Canvas, selFace)
			}
			if mode == theme.AppearanceBlack && (hovFace.R != 0 || hovFace.G != 0 || hovFace.B != 0) {
				t.Fatalf("OLED hovered unselected face must stay pure black, got %v", hovFace)
			}
			selEdge := img.RGBAAt(int(selBox.X+selBox.W/2), int(selBox.Y))
			hovEdge := img.RGBAAt(int(hovBox.X+hovBox.W/2), int(hovBox.Y))
			if colorDist(hovEdge, tok.Surface.Canvas) >= colorDist(selEdge, tok.Surface.Canvas) {
				t.Fatalf("hovered unselected border %v must stay quieter than selected border %v", hovEdge, selEdge)
			}
		})
	}
}
