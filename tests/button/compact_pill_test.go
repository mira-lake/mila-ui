package button_test

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestButtonCompactMiniSizesAndPillAcrossAppearances(t *testing.T) {
	if got := button.Compact.Height(); got != theme.ControlHeightCompact {
		t.Fatalf("Compact.Height() = %.0f, want %.0f", got, theme.ControlHeightCompact)
	}
	if got := button.Mini.Height(); got != theme.ControlHeightMini {
		t.Fatalf("Mini.Height() = %.0f, want %.0f", got, theme.ControlHeightMini)
	}
	if got := button.Compact.IconSize(); got != theme.IconMicro {
		t.Fatalf("Compact.IconSize() = %.0f, want %.0f", got, theme.IconMicro)
	}
	if got := button.Mini.IconSize(); got != theme.IconMicro {
		t.Fatalf("Mini.IconSize() = %.0f, want %.0f", got, theme.IconMicro)
	}

	modes := []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack}
	for _, mode := range modes {
		compactClicks := 0
		miniClicks := 0
		pillClicks := 0
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
			ui.Row(c).Padding(16).Gap(8).AlignItems(ui.Center).Children(func() {
				c.Key("compact-btn")
				button.Button(c, "Compact", button.Options{
					Icon: icons.Filter(),
					Style: button.Style{
						Variant:      button.Neutral,
						Size:         button.Compact,
						ReduceMotion: true,
					},
				}).OnClick(func() { compactClicks++ })

				c.Key("mini-icon")
				button.IconButton(c, "Clear", icons.X(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Mini,
					Pill:         true,
					ReduceMotion: true,
				}).OnClick(func() { miniClicks++ })

				c.Key("pill-btn")
				button.Button(c, "Pill chip", button.Options{
					Style: button.Style{
						Variant:      button.Primary,
						Size:         button.Compact,
						Pill:         true,
						ReduceMotion: true,
					},
				}).OnClick(func() { pillClicks++ })
			})
		}, 360, 96)

		compactNode, ok := tt.AccessByRole(ui.RoleButton, "Compact")
		if !ok || compactNode.Bounds.H != theme.ControlHeightCompact {
			t.Fatalf("mode=%v Compact button bounds = %+v, want H=%.0f", mode, compactNode.Bounds, theme.ControlHeightCompact)
		}
		miniNode, ok := tt.AccessByRole(ui.RoleButton, "Clear")
		if !ok || miniNode.Bounds.W != theme.ControlHeightMini || miniNode.Bounds.H != theme.ControlHeightMini {
			t.Fatalf("mode=%v Mini IconButton bounds = %+v, want %.0fx%.0f", mode, miniNode.Bounds, theme.ControlHeightMini, theme.ControlHeightMini)
		}
		pillNode, ok := tt.AccessByRole(ui.RoleButton, "Pill chip")
		if !ok || pillNode.Bounds.H != theme.ControlHeightCompact {
			t.Fatalf("mode=%v Pill Compact button bounds = %+v, want H=%.0f", mode, pillNode.Bounds, theme.ControlHeightCompact)
		}

		if err := tt.Click("Compact"); err != nil {
			t.Fatalf("mode=%v click Compact: %v", mode, err)
		}
		if err := tt.Click("Clear"); err != nil {
			t.Fatalf("mode=%v click Clear: %v", mode, err)
		}
		if err := tt.Click("Pill chip"); err != nil {
			t.Fatalf("mode=%v click Pill chip: %v", mode, err)
		}
		if compactClicks != 1 || miniClicks != 1 || pillClicks != 1 {
			t.Fatalf("mode=%v clicks = (%d, %d, %d), want (1, 1, 1)", mode, compactClicks, miniClicks, pillClicks)
		}
	}
}

func TestButtonPillAndSplitButtonCornersPaintDistinctly(t *testing.T) {
	// Sharp theme uses 0px square radius by default, making Pill vs non-Pill
	// corner pixels unmistakable on both Button and SplitButton.
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, Radius: theme.RadiusSharp})
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		splitOpen := false
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, app)
			ui.Column(c).Fill().Background(app.Tokens().Surface.Canvas).Padding(16).Gap(12).Children(func() {
				c.Key("row")
				ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
					c.Key("square")
					button.Button(c, "Square", button.Options{
						Style: button.Style{Variant: button.Primary, Size: button.Compact, Pill: false, ReduceMotion: true},
					})
					c.Key("capsule")
					button.Button(c, "Capsule", button.Options{
						Style: button.Style{Variant: button.Primary, Size: button.Compact, Pill: true, ReduceMotion: true},
					})
					c.Key("split")
					button.SplitButton(c, &splitOpen, "Deploy", "More deploy actions", button.Options{
						Style:    button.Style{Variant: button.Primary, Size: button.Compact, Pill: true, Busy: true, ReduceMotion: true},
						Progress: true,
					})
				})
			})
		}, 420, 120)
		tt.SetDirection(dir)
		tt.Frame()

		img := tt.Image()
		bg := img.RGBAAt(2, 2)
		sq, ok := tt.AccessByRole(ui.RoleButton, "Square")
		if !ok {
			t.Fatalf("dir=%v missing Square button", dir)
		}
		capNode, ok := tt.AccessByRole(ui.RoleButton, "Capsule")
		if !ok {
			t.Fatalf("dir=%v missing Capsule button", dir)
		}
		splitMain, ok := tt.AccessByRole(ui.RoleButton, "Deploy")
		if !ok {
			t.Fatalf("dir=%v missing SplitButton main action", dir)
		}

		sqCorner := img.RGBAAt(int(sq.Bounds.X)+1, int(sq.Bounds.Y)+1)
		capCorner := img.RGBAAt(int(capNode.Bounds.X)+1, int(capNode.Bounds.Y)+1)
		if sqCorner == bg {
			t.Fatalf("dir=%v non-Pill Sharp button top-left corner should paint fill, got canvas %+v", dir, sqCorner)
		}
		if capCorner != bg {
			t.Fatalf("dir=%v Pill button top-left corner should stay canvas %+v, got %+v", dir, bg, capCorner)
		}

		var outerX, seamX int
		if dir == ui.RightToLeft {
			outerX = int(splitMain.Bounds.X+splitMain.Bounds.W) - 2
			seamX = int(splitMain.Bounds.X) + 1
		} else {
			outerX = int(splitMain.Bounds.X) + 1
			seamX = int(splitMain.Bounds.X+splitMain.Bounds.W) - 2
		}
		outerPx := img.RGBAAt(outerX, int(splitMain.Bounds.Y)+1)
		seamPx := img.RGBAAt(seamX, int(splitMain.Bounds.Y)+1)
		if outerPx != bg {
			t.Fatalf("dir=%v SplitButton Pill outer corner should stay canvas %+v, got %+v", dir, bg, outerPx)
		}
		if seamPx == bg {
			t.Fatalf("dir=%v SplitButton seam corner should stay square and painted, got canvas %+v", dir, color.RGBA(seamPx))
		}
	}
}

func TestCompactMiniDensityAcrossButtonFamilyAndSegmented(t *testing.T) {
	bold := true
	italic := false
	choice := "a"
	confirmedCompact := false
	confirmedMini := false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		ui.Column(c).Padding(12).Gap(8).Children(func() {
			c.Key("send-mini")
			button.SendButton(c, button.SendButtonOptions{
				Size:         button.Mini,
				ReduceMotion: true,
				Labels:       button.SendButtonLabels{Send: "Send"},
				OnSend:       func() {},
			})

			c.Key("toggles")
			button.ToggleGroup(c, []button.ToggleItem{
				{ID: "b", Label: "Bold", On: &bold},
				{ID: "i", Label: "Italic", On: &italic},
			}, button.ToggleGroupOptions{Label: "Format", Size: button.Mini, ReduceMotion: true})

			c.Key("seg")
			segmented.Segmented(c, &choice, []segmented.SegmentOption{
				{ID: "a", Label: "Alpha"},
				{ID: "b", Label: "Beta"},
			}, segmented.Options{Label: "View", Size: button.Mini, ReduceMotion: true})

			c.Key("slide-compact")
			button.SlideConfirm(c, &confirmedCompact, "Compact slide", button.SlideConfirmOptions{Size: button.Compact, ReduceMotion: true})

			c.Key("slide-mini")
			button.SlideConfirm(c, &confirmedMini, "Mini slide", button.SlideConfirmOptions{Size: button.Mini, ReduceMotion: true})
		})
	}, 420, 320)

	if sendBtn, ok := tt.AccessByRole(ui.RoleButton, "Send"); !ok || sendBtn.Bounds.H != theme.ControlHeightMini {
		t.Fatalf("Mini SendButton bounds = %+v, ok=%v, want H=%.0f", sendBtn.Bounds, ok, theme.ControlHeightMini)
	}
	if boldToggle, ok := tt.AccessByRole(ui.RoleToggleButton, "Bold"); !ok || boldToggle.Bounds.H != theme.ControlHeightMini {
		t.Fatalf("Mini ToggleGroup item bounds = %+v, ok=%v, want H=%.0f", boldToggle.Bounds, ok, theme.ControlHeightMini)
	}
	if alphaRadio, ok := tt.AccessByRole(ui.RoleRadio, "Alpha"); !ok || alphaRadio.Bounds.H > theme.ControlHeightMini+1 {
		t.Fatalf("Mini Segmented item bounds = %+v, ok=%v, want H<=%.0f", alphaRadio.Bounds, ok, theme.ControlHeightMini)
	}
	if slideC, ok := tt.AccessByRole(ui.RoleSlider, "Compact slide"); !ok || slideC.Bounds.H != 48 {
		t.Fatalf("Compact SlideConfirm bounds = %+v, ok=%v, want Small floor H=48", slideC.Bounds, ok)
	}
	if slideM, ok := tt.AccessByRole(ui.RoleSlider, "Mini slide"); !ok || slideM.Bounds.H != 48 {
		t.Fatalf("Mini SlideConfirm bounds = %+v, ok=%v, want Small floor H=48", slideM.Bounds, ok)
	}
}
