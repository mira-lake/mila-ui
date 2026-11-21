package radiocard_test

import (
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
			tok := theme.TokensForAppearance(a)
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
