package button_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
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
		tt := testkit.New(t, func() {
			ui.Row().Style(s.Padding(16), s.Gap(8), s.Align(s.Center)).Children(func() {
				button.Button("Compact", button.Options{
					Icon: icons.Filter(),
					Style: button.Style{
						Variant:      button.Neutral,
						Size:         button.Compact,
						ReduceMotion: true,
					},
				}).OnClick(func() { compactClicks++ })

				button.IconButton("Clear", icons.X(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Mini,
					Pill:         true,
					ReduceMotion: true,
				}).OnClick(func() { miniClicks++ })

				button.Button("Pill chip", button.Options{
					Style: button.Style{
						Variant:      button.Primary,
						Size:         button.Compact,
						Pill:         true,
						ReduceMotion: true,
					},
				}).OnClick(func() { pillClicks++ })
			})
		}, testkit.WithSize(360, 96), testkit.WithMode(mode))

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

		tt.MustClick("Compact")
		tt.MustClick("Clear")
		tt.MustClick("Pill chip")
		if compactClicks != 1 || miniClicks != 1 || pillClicks != 1 {
			t.Fatalf("mode=%v clicks = (%d, %d, %d), want (1, 1, 1)", mode, compactClicks, miniClicks, pillClicks)
		}
	}
}

func TestButtonPillAndSplitButtonCornersPaintDistinctly(t *testing.T) {
	// Sharp theme uses 0px square radius by default, making Pill vs non-Pill
	// corner pixels unmistakable on both Button and SplitButton.
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		splitOpen := ui.NewSignal(false)
		tt := testkit.New(t, func() {
			tokens := theme.TokensOf()
			ui.Column().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Padding(16),
				s.Gap(12),
				s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
			).Children(func() {
				ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
					button.Button("Square", button.Options{
						Style: button.Style{Variant: button.Primary, Size: button.Compact, Pill: false, ReduceMotion: true},
					})
					button.Button("Capsule", button.Options{
						Style: button.Style{Variant: button.Primary, Size: button.Compact, Pill: true, ReduceMotion: true},
					})
					button.SplitButton(splitOpen, "Deploy", "More deploy actions", button.Options{
						Style:    button.Style{Variant: button.Primary, Size: button.Compact, Pill: true, Busy: true, ReduceMotion: true},
						Progress: true,
					})
				})
			})
		}, testkit.WithSize(420, 120), testkit.WithAppearanceOptions(theme.AppearanceOptions{
			Mode:   theme.AppearanceLight,
			Radius: theme.RadiusSharp,
		}))
		tt.SetDirection(dir)
		tt.Frame()

		img := tt.Image()
		bg := img.RGBAAt(2, 2)
		sq := tt.MustAccessByRole(ui.RoleButton, "Square")
		capNode := tt.MustAccessByRole(ui.RoleButton, "Capsule")
		splitMain := tt.MustAccessByRole(ui.RoleButton, "Deploy")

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

func TestCompactMiniDensityAcrossButtonFamily(t *testing.T) {
	bold := ui.NewSignal(true)
	italic := ui.NewSignal(false)
	confirmedCompact := ui.NewSignal(false)
	confirmedMini := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
			button.SendButton(button.SendButtonOptions{
				Size:         button.Mini,
				ReduceMotion: true,
				Labels:       button.SendButtonLabels{Send: "Send"},
				OnSend:       func() {},
			})

			button.ToggleGroup([]button.ToggleItem{
				{ID: "b", Label: "Bold", On: bold},
				{ID: "i", Label: "Italic", On: italic},
			}, button.ToggleGroupOptions{Label: "Format", Size: button.Mini, ReduceMotion: true})

			button.SlideConfirm(confirmedCompact, "Compact slide", button.SlideConfirmOptions{Size: button.Compact, ReduceMotion: true})

			button.SlideConfirm(confirmedMini, "Mini slide", button.SlideConfirmOptions{Size: button.Mini, ReduceMotion: true})
		})
	}, testkit.WithSize(420, 320), testkit.WithMode(theme.AppearanceLight))

	if sendBtn, ok := tt.AccessByRole(ui.RoleButton, "Send"); !ok || sendBtn.Bounds.H != theme.ControlHeightMini {
		t.Fatalf("Mini SendButton bounds = %+v, ok=%v, want H=%.0f", sendBtn.Bounds, ok, theme.ControlHeightMini)
	}
	if boldToggle, ok := tt.AccessByRole(ui.RoleToggleButton, "Bold"); !ok || boldToggle.Bounds.H != theme.ControlHeightMini {
		t.Fatalf("Mini ToggleGroup item bounds = %+v, ok=%v, want H=%.0f", boldToggle.Bounds, ok, theme.ControlHeightMini)
	}
	if slideC, ok := tt.AccessByRole(ui.RoleSlider, "Compact slide"); !ok || slideC.Bounds.H != 48 {
		t.Fatalf("Compact SlideConfirm bounds = %+v, ok=%v, want Small floor H=48", slideC.Bounds, ok)
	}
	if slideM, ok := tt.AccessByRole(ui.RoleSlider, "Mini slide"); !ok || slideM.Bounds.H != 48 {
		t.Fatalf("Mini SlideConfirm bounds = %+v, ok=%v, want Small floor H=48", slideM.Bounds, ok)
	}
}
