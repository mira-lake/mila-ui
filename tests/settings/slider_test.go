package settings_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSliderEditKeepsSettingsChromeOnCommittedValue(t *testing.T) {
	value := 60.0
	var edit settings.SliderEdit
	var saves []float64
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		modified := value != 60
		count := 0
		if modified {
			count = 1
		}
		ui.Button(c, "Reset all").Disabled(!modified)
		settings.Section(c.Key("general"), settings.SectionOptions{
			Title: "General", ModifiedCount: count, ResetLabel: "Reset group", OnReset: func() { value = 60 },
		}, func(s *settings.Scope) {
			s.StackedRow(c.Key("budget"), settings.StackedRowOptions{
				Title: "Budget", Value: fmt.Sprintf("%.0f%%", edit.Preview(value)),
				Modified: modified, ResetLabel: "Reset budget", OnReset: func() { value = 60 },
			}, func() {
				edit.ElasticSlider(c.Key("slider"), &value, 20, 100, slider.ElasticSliderOptions{
					Label: "Budget", Step: 5, ReduceMotion: true,
					OnCommit: func() { saves = append(saves, value) },
				})
			})
		})
	}, 600, 300)
	a, ok := tt.AccessByRole(ui.RoleSlider, "Budget")
	if !ok {
		t.Fatal("missing budget slider")
	}
	r := a.Bounds
	x := func(v float32) float32 { return r.X + r.W*(v-20)/80 }
	y := r.Y + r.H/2

	check := func(live float32, committed float64, writes ...float64) {
		t.Helper()
		if value != committed || !slices.Equal(saves, writes) || !tt.HasText(fmt.Sprintf("%.0f%%", live)) {
			t.Fatalf("draft=%v, committed=%v, saves=%v, texts=%v", edit.Preview(value), value, saves, tt.Texts())
		}
		_, row := tt.AccessByRole(ui.RoleButton, "Budget · Reset budget")
		_, group := tt.AccessByRole(ui.RoleButton, "Reset group")
		page, ok := tt.AccessByRole(ui.RoleButton, "Reset all")
		modified := committed != 60
		if !ok || row != modified || group != modified || page.Disabled == modified {
			t.Fatalf("at preview %v and committed %v: reset row=%t group=%t page disabled=%t", live, committed, row, group, page.Disabled)
		}
	}

	tt.Press(x(60), y)
	for _, v := range []float32{75, 60, 45, 60, 80} {
		tt.Move(x(v), y)
		check(v, 60)
	}
	tt.Release(x(80), y)
	check(80, 80, 80)
	tt.Press(x(80), y)
	for _, v := range []float32{60, 40, 80, 60} {
		tt.Move(x(v), y)
		check(v, 80, 80)
	}
	tt.Release(x(60), y)
	check(60, 60, 80, 60)
	tt.ClickAt(x(35), y)
	check(35, 35, 80, 60, 35)
	tt.Key(0, ui.KeyRight)
	check(40, 40, 80, 60, 35, 40)

	tt.Press(x(90), y)
	check(90, 40, 80, 60, 35, 40)
	value = 60
	tt.Frame()
	tt.Release(x(95), y)
	check(60, 60, 80, 60, 35, 40)
}
