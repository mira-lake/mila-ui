package radiocard_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/radiocard"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDisabledSelectionKeepsItsMarkWithoutAnActiveAccent(t *testing.T) {
	for _, dark := range []bool{false, true} {
		selected, disabled := "a", false
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(dark))
			ui.Column(c).Fill().Padding(16).Children(func() {
				radiocard.RadioCards(c, &selected, []radiocard.RadioCardOption{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}, radiocard.RadioCardsOptions{Label: "Plan", Disabled: disabled, ReduceMotion: true})
			})
		}, 460, 150)
		accentPixels := func() int {
			img := tt.Image()
			r := radioMotionBounds(t, tt, "Alpha")
			count := 0
			for y := int(r.Y); y < int(r.Y)+3; y++ {
				for x := int(r.X) + 12; x < int(r.X+r.W)-12; x++ {
					p := img.RGBAAt(x, y)
					if int(p.B) > int(p.R)+30 {
						count++
					}
				}
			}
			return count
		}
		if accentPixels() < 20 {
			t.Fatal("enabled selection has no visible accent edge")
		}
		disabled = true
		tt.Frame()
		if accentPixels() != 0 {
			t.Fatal("disabled card still carries an active blue edge")
		}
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
	}
}
