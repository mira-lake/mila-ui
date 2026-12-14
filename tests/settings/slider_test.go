package settings_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSliderEditKeepsSettingsChromeOnCommittedValue(t *testing.T) {
	value := ui.NewSignal(60.0)
	var edit settings.SliderEdit
	var saves []float64

	h := testkit.New(t, func() {
		modified := ui.NewMemo(func() bool { return value.Get() != 60 })
		count := ui.NewMemo(func() int {
			if modified.Get() {
				return 1
			}
			return 0
		})
		ui.Button("Reset all").Disabled(func() bool { return !modified.Get() })
		settings.Section(settings.SectionOptions{
			Title:             "General",
			ModifiedCountFunc: count.Get,
			ResetLabel:        "Reset group",
			ReduceMotion:      true,
			OnReset:           func() { value.Set(60) },
		}, func(sc *settings.Scope) {
			sc.StackedRow(settings.StackedRowOptions{
				Title:        "Budget",
				ValueFunc:    func() string { return fmt.Sprintf("%.0f%%", edit.Preview(value.Get())) },
				ModifiedFunc: modified.Get,
				ResetLabel:   "Reset budget",
				ReduceMotion: true,
				OnReset:      func() { value.Set(60) },
			}, func() {
				edit.ElasticSlider(value, 20, 100, slider.ElasticSliderOptions{
					Label:    prop.Str("Budget"),
					Step:     5,
					OnCommit: func() { saves = append(saves, value.Peek()) },
				})
			})
		})
	}, testkit.WithSize(600, 300), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	a, ok := h.AccessByRole(ui.RoleSlider, "Budget")
	if !ok {
		t.Fatal("missing budget slider")
	}
	r := a.Bounds
	x := func(v float32) float32 { return r.X + r.W*(v-20)/80 }
	y := r.Y + r.H/2

	check := func(live float32, committed float64, writes ...float64) {
		t.Helper()
		h.Frame()
		if value.Peek() != committed || !slices.Equal(saves, writes) || !h.HasText(fmt.Sprintf("%.0f%%", live)) {
			t.Fatalf("draft=%v, committed=%v, saves=%v, texts=%v", edit.Preview(value.Peek()), value.Peek(), saves, h.Texts())
		}
		_, row := h.AccessByRole(ui.RoleButton, "Budget · Reset budget")
		_, group := h.AccessByRole(ui.RoleButton, "Reset group")
		page, ok := h.AccessByRole(ui.RoleButton, "Reset all")
		mod := committed != 60
		if !ok || row != mod || group != mod || page.Disabled == mod {
			t.Fatalf("at preview %v and committed %v: reset row=%t group=%t page disabled=%t", live, committed, row, group, page.Disabled)
		}
	}

	h.Press(ui.Point{X: x(60), Y: y}, 0)
	for _, v := range []float32{75, 60, 45, 60, 80} {
		h.MoveTo(ui.Point{X: x(v), Y: y})
		check(v, 60)
	}
	h.Release(ui.Point{X: x(85), Y: y})
	check(85, 85, 85)
	h.Press(ui.Point{X: x(85), Y: y}, 0)
	for _, v := range []float32{60, 40, 80, 60} {
		h.MoveTo(ui.Point{X: x(v), Y: y})
		check(v, 85, 85)
	}
	h.Release(ui.Point{X: x(60), Y: y})
	check(60, 60, 85, 60)
	h.ClickAt(ui.Point{X: x(35), Y: y})
	check(35, 35, 85, 60, 35)
	h.Key(0, ui.KeyRight)
	check(40, 40, 85, 60, 35, 40)

	h.Press(ui.Point{X: x(90), Y: y}, 0)
	check(90, 40, 85, 60, 35, 40)
	value.Set(60)
	h.Frame()
	h.Release(ui.Point{X: x(95), Y: y})
	check(60, 60, 85, 60, 35, 40)
}
