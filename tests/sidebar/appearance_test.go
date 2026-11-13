package sidebar_test

import (
	"fmt"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSessionSidebarUsesHostTextRoles(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/contrast=%t", mode, highContrast), func(t *testing.T) {
				appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: highContrast})
				assertSessionSidebarTextRoles(t, appearance.Theme)
			})
		}
	}
	t.Run("custom", func(t *testing.T) {
		theme := theme.Theme(false)
		theme.Text = ui.Hex("#783b26")
		theme.TextMuted = ui.Hex("#2e5278")
		assertSessionSidebarTextRoles(t, theme)
	})
}

func assertSessionSidebarTextRoles(t *testing.T, palette *ui.Theme) {
	t.Helper()
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(palette)
		sidebar.SessionSidebar(c, nil, sidebar.SessionSidebarOptions{
			BrandTitle: "Workspace", ProjectsHeading: "Projects",
		}).Width(320).Height(520)
	}, 340, 540)
	background := tt.Image().RGBAAt(2, 250)
	bg := theme.RelativeLuminance(ui.Color{R: background.R, G: background.G, B: background.B, A: background.A})
	fg := theme.RelativeLuminance(palette.TextMuted)
	if contrast := (max(fg, bg) + .05) / (min(fg, bg) + .05); contrast < 4.5 {
		t.Errorf("small secondary text contrast = %.3f, want at least 4.5", contrast)
	}
	for label, want := range map[string]ui.Color{"Workspace": palette.Text, "Projects": palette.TextMuted} {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("missing %q", label)
		}
		found := false
		for y := int(r.Y); y < int(math.Ceil(float64(r.Y+r.H))); y++ {
			for x := int(r.X); x < int(math.Ceil(float64(r.X+r.W))); x++ {
				pixel := tt.Image().RGBAAt(x, y)
				distance := abs(int(pixel.R)-int(want.R)) + abs(int(pixel.G)-int(want.G)) + abs(int(pixel.B)-int(want.B))
				if distance <= 24 {
					found = true
				}
			}
		}
		if !found {
			t.Errorf("%q ignores the host text role %v", label, want)
		}
	}
	if dir := os.Getenv("MILA_SIDEBAR_EVIDENCE"); dir != "" {
		path := filepath.Join(dir, filepath.FromSlash(t.Name())+".png")
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		file, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(file, tt.Image())
		closeErr := file.Close()
		if err != nil {
			t.Fatal(err)
		}
		if closeErr != nil {
			t.Fatal(closeErr)
		}
	}
}

func abs(value int) int {
	if value < 0 {
		return -value
	}
	return value
}
