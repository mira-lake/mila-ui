package overlaychrome_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlaychrome"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestOverlayChromePrimitives(t *testing.T) {
	ui.TakeTurn(t)
	mode := ui.NewSignal(theme.AppearanceDark)
	title := ui.NewSignal("Confirm action")
	subtitle := ui.NewSignal("")
	scroll := ui.NewScrollState()
	closed := 0
	var closeBtn ui.Element

	tt := ui.NewTester(func() {
		tokens := theme.Adopt(mode)
		ui.Column().Style(s.Width(360), s.Height(280)).Children(func() {
			header := ui.Row().Style(s.Width(s.Fill), s.Padding(12, 16), s.Gap(10), s.Align(s.Center))
			header.Children(func() {
				overlaychrome.IconTile(tokens, icons.TriangleAlert(), true, 0)
				overlaychrome.IconTile(tokens, icons.Info(), false, 28)
				overlaychrome.TitleStack(title.Get, subtitle.Get, tokens)
				closeBtn = overlaychrome.CloseButton(ui.Current(), "dialogClose", func() { closed++ })
			})
			overlaychrome.ScrolledHairline(header, scroll, tokens)

			ui.ScrollView().TrackScroll(scroll).Style(s.Grow(1), s.MinHeight(0)).Children(func() {
				ui.Box().Style(s.Width(320), s.Height(600))
			})

			overlaychrome.ActionFooter(tokens, func() float32 { return 16 }, func() {
				button.Button("Cancel", button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}})
			})
		})
	}, 400, 320)
	defer tt.Close()
	tt.Frame()

	if !closeBtn.Valid() {
		t.Fatal("CloseButton returned invalid element")
	}
	b := closeBtn.Bounds()
	tt.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	if closed != 1 {
		t.Fatalf("CloseButton clicks = %d, want 1", closed)
	}

	// Reveal subtitle, scroll body, and switch theme to exercise reactive updates.
	subtitle.Set("Additional context")
	scroll.ScrollTo(0, 24)
	mode.Set(theme.AppearanceBlack)
	tt.Frame()

	// Exercise nil title/subtitle and nil padH defaults safely.
	tt2 := ui.NewTester(func() {
		tokens := theme.Adopt(mode)
		overlaychrome.TitleStack(nil, prop.Str("Only subtitle"), tokens)
		overlaychrome.ActionFooter(tokens, nil, nil)
	}, 320, 200)
	defer tt2.Close()
	tt2.Frame()
}

func TestOverlayChromeCloseButtonBlocksMidPressAncestorDisabledRelease(t *testing.T) {
	ui.TakeTurn(t)
	mode := ui.NewSignal(theme.AppearanceDark)
	parentDisabled := ui.NewSignal(false)
	closed := 0
	var closeBtn ui.Element

	tt := ui.NewTester(func() {
		theme.Adopt(mode)
		ui.Column().Style(s.Width(200), s.Padding(12)).Disabled(parentDisabled).Children(func() {
			closeBtn = overlaychrome.CloseButton(ui.Current(), "dialogClose", func() { closed++ })
		})
	}, 240, 120)
	defer tt.Close()
	tt.Frame()

	center := closeBtn.Bounds().Center()
	tt.Press(center, 0)
	parentDisabled.Set(true)
	tt.Release(center)
	tt.Frame()
	if closed != 0 {
		t.Fatalf("mid-press ancestor-disabled release fired CloseButton: closed=%d", closed)
	}

	parentDisabled.Set(false)
	tt.Frame()
	tt.ClickAt(center)
	tt.Frame()
	if closed != 1 {
		t.Fatalf("click after re-enabling ancestor failed: closed=%d", closed)
	}
}
