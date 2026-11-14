package button_test

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestButtonSizeChangesSpacingWithoutChangingTextScale(t *testing.T) {
	var textWidths, iconWidths []float32
	for _, size := range []button.Size{button.Small, button.Medium, button.Large} {
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Padding(20).Gap(12).AlignItems(ui.Start).Children(func() {
				button.Button(c, "Save", button.ButtonOptions{Style: button.ButtonStyle{Size: size}})
				button.Button(c, "Add", button.ButtonOptions{Style: button.ButtonStyle{Size: size}, Icon: icons.Plus()})
				button.IconButton(c, "Copy", icons.Copy(), button.ButtonStyle{Size: size})
			})
		}, 400, 240)
		text, _ := tt.Find("Save")
		icon, _ := tt.Find("Add")
		square, _ := tt.Find("Copy")
		if text.H != size.Height() || square.W != size.Height() || square.H != size.Height() {
			t.Fatal("size presets lost their height or square icon target")
		}
		textWidths, iconWidths = append(textWidths, text.W), append(iconWidths, icon.W)
	}
	for i := 1; i < 3; i++ {
		if math.Abs(float64(textWidths[i]-textWidths[i-1]-8)) > 1 {
			t.Fatalf("text buttons did not gain 4 DIP padding per side: %v", textWidths)
		}
	}
	if math.Abs(float64(iconWidths[1]-iconWidths[0]-12)) > 1 || math.Abs(float64(iconWidths[2]-iconWidths[1]-14)) > 1 {
		t.Fatalf("icon/text gaps did not follow size: %v", iconWidths)
	}
}

func TestModeButtonStableWidthAcrossSizePresets(t *testing.T) {
	for _, size := range []button.Size{button.Small, button.Medium, button.Large} {
		second := false
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).AlignItems(ui.Start).Children(func() {
				button.ModeButton(c, &second, button.ButtonMode{Label: "Plan", Icon: icons.Eye()}, button.ButtonMode{Label: "Build changes", Icon: icons.Wrench()}, button.ButtonStyle{Size: size, ReduceMotion: true})
			})
		}, 400, 120)
		before, _ := tt.Find("Plan，切换到Build changes")
		if err := tt.Click("Plan，切换到Build changes"); err != nil {
			t.Fatal(err)
		}
		after, ok := tt.Find("Build changes，切换到Plan")
		if !ok || before != after || !second {
			t.Fatalf("mode resized at size %v: %v -> %v", size, before, after)
		}
	}
}

func TestMenuTriggerKeepsExpandedFeedbackAfterPointerLeaves(t *testing.T) {
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(20).Children(func() {
			menu := button.MenuButton(c, &open, "Actions", button.ButtonOptions{Style: button.ButtonStyle{ReduceMotion: true}})
			menu.Popup(func(panel ui.Element) {
				panel.Width(120).Background(c.Theme().Surface)
				menu.Item().Label("Open").Children(func() { ui.Text(c, "Open") })
			})
		})
	}, 400, 240)
	r, _ := tt.Find("Actions")
	idle := tt.Image().RGBAAt(int(r.X+5), int(r.Y+r.H/2))
	if err := tt.Click("Actions"); err != nil {
		t.Fatal(err)
	}
	tt.Move(380, 220)
	tt.Advance(time.Second)
	info, _ := tt.AccessByRole(ui.RoleMenuButton, "Actions")
	if !open || !info.Expanded || tt.Image().RGBAAt(int(r.X+5), int(r.Y+r.H/2)) == idle {
		t.Fatal("expanded trigger lost its visible or native open state")
	}
	tt.Key(0, ui.KeyEscape)
	if open || tt.Image().RGBAAt(int(r.X+5), int(r.Y+r.H/2)) != idle {
		t.Fatal("dismissed trigger did not restore its idle face")
	}
}
