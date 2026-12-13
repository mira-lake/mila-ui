package button_test

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestButtonSizeChangesSpacingWithoutChangingTextScale(t *testing.T) {
	var textWidths, iconWidths []float32
	for _, size := range []button.Size{button.Small, button.Medium, button.Large} {
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(20), s.Gap(12), s.Align(s.Start)).Children(func() {
				button.Button("Save", button.Options{Style: button.Style{Size: size}})
				button.Button("Add", button.Options{Style: button.Style{Size: size}, Icon: icons.Plus})
				button.IconButton("Copy", icons.Copy(), button.Style{Size: size})
			})
		}, testkit.WithSize(400, 240), testkit.WithMode(theme.AppearanceLight))
		text := tt.MustFind("Save")
		icon := tt.MustFind("Add")
		square := tt.MustFind("Copy")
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
		second := ui.NewSignal(false)
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Align(s.Start)).Children(func() {
				button.ModeButton(second, [2]button.ButtonMode{
					{Label: prop.Str("Plan"), Icon: icons.Eye},
					{Label: prop.Str("Build changes"), Icon: icons.Wrench},
				}, button.Style{Size: size})
			})
		}, testkit.WithSize(400, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		before := tt.MustFind("Plan，切换到Build changes")
		tt.MustClick("Plan，切换到Build changes")
		after, ok := tt.Find("Build changes，切换到Plan")
		if !ok || before != after || !second.Peek() {
			t.Fatalf("mode resized at size %v: %v -> %v", size, before, after)
		}
	}
}

func TestMenuTriggerKeepsExpandedFeedbackAfterPointerLeaves(t *testing.T) {
	open := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		tokens := theme.TokensOf()
		ui.Column().Style(s.Padding(20)).Children(func() {
			menu := button.MenuButton(open, "Actions", button.Options{})
			menu.Popup(func(panel ui.Element) {
				panel.Style(s.Width(120), s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Raised) }))
				menu.Item().Label("Open").Children(func() { ui.Text("Open") })
			})
		})
	}, testkit.WithSize(400, 240), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	r := tt.MustFind("Actions")
	idle := tt.Image().RGBAAt(int(r.X+5), int(r.Y+r.H/2))
	tt.MustClick("Actions")
	tt.MoveTo(ui.Point{X: 380, Y: 220})
	tt.Advance(time.Second)
	info := tt.MustAccessByRole(ui.RoleMenuButton, "Actions")
	if !open.Peek() || !info.Expanded || tt.Image().RGBAAt(int(r.X+5), int(r.Y+r.H/2)) == idle {
		t.Fatal("expanded trigger lost its visible or native open state")
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || tt.Image().RGBAAt(int(r.X+5), int(r.Y+r.H/2)) != idle {
		t.Fatal("dismissed trigger did not restore its idle face")
	}
}

func TestButtonRenderContentTruncatesWhenConstrainedWithoutShrinkingNaturalWidth(t *testing.T) {
	const longLabel = "feature/very-long-git-branch-name-for-composer-footer"
	bg := s.Hex("#11161d")
	openNatural := ui.NewSignal(false)
	openMax := ui.NewSignal(false)
	openShrink := ui.NewSignal(false)

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12), s.Background(bg), s.Align(s.Start)).Children(func() {
			// Unconstrained row keeps natural full width.
			ui.Row().Style(s.Gap(8)).Children(func() {
				button.MenuButton(openNatural, longLabel, button.Options{
					Style: button.Style{Variant: button.Quiet, Size: button.Small},
					Icon:  icons.FolderGit,
				})
			})
			// Explicit MaxWidth clamps trigger while keeping leading icon and trailing chevron intact.
			ui.Row().Style(s.Gap(8)).Children(func() {
				p := button.MenuButton(openMax, longLabel, button.Options{
					Style: button.Style{Variant: button.Neutral, Size: button.Small},
					Icon:  icons.FolderGit,
				})
				p.Trigger.Style(s.MaxWidth(140)).Label("Maxed trigger")
			})
			// Narrow row with Shrink(1) + MinWidth(0) shares space with a fixed sibling without overflowing.
			ui.Row().Style(s.Width(200), s.Gap(8)).Children(func() {
				p := button.MenuButton(openShrink, longLabel, button.Options{
					Style: button.Style{Variant: button.Neutral, Size: button.Small},
					Icon:  icons.FolderGit,
				})
				p.Trigger.Style(s.MinWidth(0), s.Shrink(1)).Label("Shrunk trigger")
				ui.Box().Style(s.Width(80), s.Height(28), s.NoShrink(true)).Label("Fixed sibling")
			})
		})
	}, testkit.WithSize(600, 200), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

	natural := tt.MustFind(longLabel)
	if natural.W <= 220 {
		t.Fatalf("unconstrained MenuButton lost its natural width: bounds=%+v", natural)
	}

	maxed := tt.MustFind("Maxed trigger")
	if maxed.W != 140 {
		t.Fatalf("MaxWidth trigger bounds = %+v, want W=140", maxed)
	}

	// Verify nothing overflowed past the right edge of the MaxWidth button.
	img := tt.Image()
	for y := int(maxed.Y); y < int(maxed.Y+maxed.H); y++ {
		for x := int(maxed.X+maxed.W) + 2; x < int(maxed.X+maxed.W)+40; x++ {
			got := img.RGBAAt(x, y)
			if got.R != bg.R || got.G != bg.G || got.B != bg.B {
				t.Fatalf("constrained button painted past its right edge at (%d,%d): got %v, want background %v", x, y, got, bg)
			}
		}
	}

	// Verify the trailing chevron still renders inside the right end of the constrained button.
	surface := tt.Tokens().Peek().Action.Secondary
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

	shrunk := tt.MustFind("Shrunk trigger")
	sibling := tt.MustFind("Fixed sibling")
	if shrunk.W > 112 || sibling.W != 80 || shrunk.X+shrunk.W > sibling.X {
		t.Fatalf("shrunk trigger overflowed narrow row: shrunk=%+v sibling=%+v", shrunk, sibling)
	}
}
