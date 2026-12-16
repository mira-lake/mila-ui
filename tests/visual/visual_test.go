package visual_test

import (
	"image"
	"os"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const visualGoldenDir = "testdata"

var fixedVisualTime = time.Date(2026, time.May, 15, 10, 30, 0, 0, time.UTC)

type visualAppearance struct {
	slug string
	mode theme.AppearanceMode
}

var visualAppearances = []visualAppearance{
	{slug: "light", mode: theme.AppearanceLight},
	{slug: "dark", mode: theme.AppearanceDark},
	{slug: "oled", mode: theme.AppearanceBlack},
}

type visualScene struct {
	name    string
	width   float32
	height  float32
	padding float32
	build   func(t *testing.T) (render func(), prepare func(t *testing.T, h *testkit.Harness))
}

func visualScenes() []visualScene {
	var scenes []visualScene
	scenes = append(scenes, controlScenes()...)
	scenes = append(scenes, contentScenes()...)
	scenes = append(scenes, pickerAndSurfaceScenes()...)
	scenes = append(scenes, domainScenes()...)
	return scenes
}

func renderVisualScene(t *testing.T, scene visualScene, mode theme.AppearanceMode, family string) *image.RGBA {
	t.Helper()
	render, prepare := scene.build(t)
	pad := scene.padding
	if pad <= 0 {
		pad = theme.SpaceGroup
	}
	textShaped := false

	h := testkit.NewCanvas(
		t,
		func() {
			if !textShaped {
				shape := ui.Current().ShapeText("Mila 0123", s.Of(s.Font(family), s.FontSize(14)), 0)
				textShaped = shape != nil && shape.Width > 0 && shape.Height > 0
			}
			ui.Column().Style(
				s.Size(s.Fill),
				s.Padding(pad),
				s.Gap(theme.SpaceControl),
				s.MinWidth(0),
				s.MinHeight(0),
			).Children(render)
		},
		testkit.WithSize(scene.width, scene.height),
		testkit.WithAppearanceOptions(theme.AppearanceOptions{
			Mode:         mode,
			ReduceMotion: true,
			Typography: theme.TypographyOptions{
				UIFont:      family,
				MonoFont:    family,
				ReadingFont: family,
			},
		}),
		testkit.WithReduceMotion(true),
		testkit.WithNow(fixedVisualTime),
	)

	h.SetLocale("en")
	h.Frame()
	if !textShaped {
		t.Fatal("visual regression baseline requires an active native text shaping engine (empty metrics)")
	}
	if prepare != nil {
		prepare(t, h)
	}
	h.SettleMotion(2 * time.Second)
	h.Frame()

	img := testkit.SnapshotRGBA(h)
	wantRect := image.Rect(0, 0, int(scene.width), int(scene.height))
	if img.Bounds() != wantRect {
		t.Fatalf("unexpected rendered framebuffer bounds for %s: got %v, want %v (Scale must be 1)", scene.name, img.Bounds(), wantRect)
	}
	return img
}

func TestVisualBaselines(t *testing.T) {
	family := requireVisualFontFamily(t)
	update := os.Getenv("MILA_VISUAL_UPDATE") == "1"

	scenes := visualScenes()
	if len(scenes) < 18 || len(scenes) > 20 {
		t.Fatalf("expected 18-20 visual baseline scenes, got %d", len(scenes))
	}
	seen := make(map[string]bool, len(scenes))
	for _, scene := range scenes {
		if scene.name == "" {
			t.Fatal("visual scene has empty name")
		}
		if seen[scene.name] {
			t.Fatalf("duplicate visual scene name %q", scene.name)
		}
		seen[scene.name] = true

		for _, ap := range visualAppearances {
			t.Run(scene.name+"/"+ap.slug, func(t *testing.T) {
				got := renderVisualScene(t, scene, ap.mode, family)
				assertVisualBaseline(t, visualGoldenDir, scene.name+"-"+ap.slug, got, update)
			})
		}
	}
}
