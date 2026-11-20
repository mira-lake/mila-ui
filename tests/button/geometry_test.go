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

func TestButtonRenderContentTruncatesWhenConstrainedWithoutShrinkingNaturalWidth(t *testing.T) {
	const longLabel = "feature/very-long-git-branch-name-for-composer-footer"
	bg := ui.Hex("#11161d")
	bgRGBA := bg
	openNatural, openMax, openShrink := false, false, false

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Padding(16).Gap(12).Background(bg).AlignItems(ui.Start).Children(func() {
			// Unconstrained row keeps natural full width.
			ui.Row(c).Gap(8).Children(func() {
				c.Key("natural")
				button.MenuButton(c, &openNatural, longLabel, button.ButtonOptions{
					Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, ReduceMotion: true},
					Icon:  icons.FolderGit(),
				})
			})
			// Explicit MaxWidth clamps trigger while keeping leading icon and trailing chevron intact.
			ui.Row(c).Gap(8).Children(func() {
				c.Key("maxed")
				p := button.MenuButton(c, &openMax, longLabel, button.ButtonOptions{
					Style: button.ButtonStyle{Variant: button.Neutral, Size: button.Small, ReduceMotion: true},
					Icon:  icons.FolderGit(),
				})
				p.Trigger.MaxWidth(140).Label("Maxed trigger")
			})
			// Narrow row with Shrink(1) + MinWidth(0) shares space with a fixed sibling without overflowing.
			ui.Row(c).Width(200).Gap(8).Children(func() {
				c.Key("shrunk")
				p := button.MenuButton(c, &openShrink, longLabel, button.ButtonOptions{
					Style: button.ButtonStyle{Variant: button.Neutral, Size: button.Small, ReduceMotion: true},
					Icon:  icons.FolderGit(),
				})
				p.Trigger.MinWidth(0).Shrink(1).Label("Shrunk trigger")
				ui.Box(c).Width(80).Height(28).Shrink(0).Label("Fixed sibling")
			})
		})
	}, 600, 200)

	natural, ok := tt.Find(longLabel)
	if !ok || natural.W <= 220 {
		t.Fatalf("unconstrained MenuButton lost its natural width: bounds=%+v found=%v", natural, ok)
	}

	maxed, ok := tt.Find("Maxed trigger")
	if !ok || maxed.W != 140 {
		t.Fatalf("MaxWidth trigger bounds = %+v, want W=140", maxed)
	}

	// Verify nothing overflowed past the right edge of the MaxWidth button.
	img := tt.Image()
	for y := int(maxed.Y); y < int(maxed.Y+maxed.H); y++ {
		for x := int(maxed.X+maxed.W) + 2; x < int(maxed.X+maxed.W)+40; x++ {
			got := img.RGBAAt(x, y)
			if got.R != bgRGBA.R || got.G != bgRGBA.G || got.B != bgRGBA.B {
				t.Fatalf("constrained button painted past its right edge at (%d,%d): got %v, want background %v", x, y, got, bgRGBA)
			}
		}
	}

	// Verify the trailing chevron still renders inside the right end of the constrained button.
	surface := theme.Theme(true).Surface
	chevronInk := false
	for y := int(maxed.Y) + 6; y < int(maxed.Y+maxed.H)-6 && !chevronInk; y++ {
		for x := int(maxed.X+maxed.W) - 22; x < int(maxed.X+maxed.W)-6; x++ {
			got := img.RGBAAt(x, y)
			if got.R != surface.R || got.G != surface.G || got.B != surface.B {
				chevronInk = true
				break
			}
		}
	}
	if !chevronInk {
		t.Fatal("trailing chevron disappeared inside MaxWidth button")
	}

	shrunk, ok := tt.Find("Shrunk trigger")
	sibling, okSib := tt.Find("Fixed sibling")
	if !ok || !okSib {
		t.Fatalf("shrunk trigger or sibling missing: trigger=%v sibling=%v", ok, okSib)
	}
	if shrunk.W > 112 || sibling.W != 80 || shrunk.X+shrunk.W > sibling.X {
		t.Fatalf("shrunk trigger overflowed narrow row: shrunk=%+v sibling=%+v", shrunk, sibling)
	}
}
