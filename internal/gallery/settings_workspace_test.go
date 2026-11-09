package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestG12WorkspaceConsumer(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, w := range []int{1280, 390} {
			t.Run(fmt.Sprintf("%d-%t", w, dark), func(t *testing.T) {
				d := newSettingsWorkspaceDemo()
				h := 900
				if w == 390 {
					h = 844
				}
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(mila.NewAppearance(mila.AppearanceOptions{Mode: func() mila.AppearanceMode {
						if dark {
							return mila.AppearanceDark
						}
						return mila.AppearanceLight
					}()}).Theme)
					ui.Column(c).Fill().Children(func() { d.View(c) })
				}, w, h)
				tt.Frame()
				tt.Frame()
				if dir := os.Getenv("G12_SHOTS"); dir != "" {
					f, err := os.Create(filepath.Join(dir, fmt.Sprintf("workspace-%d-%t.png", w, dark)))
					if err != nil {
						t.Fatal(err)
					}
					defer f.Close()
					if err = png.Encode(f, tt.Image()); err != nil {
						t.Fatal(err)
					}
				}
			})
		}
	}
}
