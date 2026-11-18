package radiocard_test

import (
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
