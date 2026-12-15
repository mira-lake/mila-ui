package imageviewerexamples_test

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	imageviewerexamples "github.com/mira-lake/mila-ui/examples/imageviewer"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestImageViewerExamplesSmoke(t *testing.T) {
	t.Run("ImageViewer-01", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var model imageviewerexamples.Model
		defer model.Close()
		bmp := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 320, 200)))
		pins := 0

		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				imageviewerexamples.ImageViewer01(&model, "win-1", bmp, func() { pins++ })
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		tt.SetLocale("en")

		if err := tt.Click("Inspect image: Render Pipeline Frame Timing Schematic"); err != nil {
			t.Fatalf("open thumbnail: %v", err)
		}
		tt.Advance(time.Second)
		if !model.Viewer.IsOpen() {
			t.Fatal("ImageViewer-01 did not open")
		}
		if err := tt.Click("Pin figure"); err != nil {
			t.Fatalf("click Pin figure: %v", err)
		}
		if pins != 1 {
			t.Fatalf("pins = %d, want 1", pins)
		}
		tt.Key(0, ui.KeyEscape)
		tt.Advance(time.Second)
		if model.Viewer.IsOpen() {
			t.Fatal("ImageViewer-01 did not close on Escape")
		}
	})

	t.Run("ImageViewer-02", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var model imageviewerexamples.Model
		defer model.Close()
		bmp := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 120, 360)))

		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				imageviewerexamples.ImageViewer02(&model, "win-1", bmp)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		tt.SetLocale("en")

		if err := tt.Click("Inspect image: Vertical Multi-Stage Execution Trace"); err != nil {
			t.Fatalf("open tall thumbnail: %v", err)
		}
		tt.Advance(time.Second)
		if !model.Viewer.IsOpen() {
			t.Fatal("ImageViewer-02 did not open")
		}
		tt.Key(0, ui.KeyEscape)
		tt.Advance(time.Second)
		if model.Viewer.IsOpen() {
			t.Fatal("ImageViewer-02 did not close on Escape")
		}
	})
}
