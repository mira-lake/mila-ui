package gallery

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
)

func TestBreadcrumbGalleryVisualStates(t *testing.T) {
	directory := os.Getenv("MILA_BREADCRUMB_EVIDENCE")
	if directory == "" {
		t.Skip("explicit visual capture only")
	}
	if !withGalleryTypeface(t) {
		return
	}
	for _, dark := range []bool{false, true} {
		for _, width := range []int{390, 1440} {
			for index, id := range breadcrumbIDs {
				s := New()
				s.ConfigureTypeface(galleryfont.Family)
				s.ComponentsOnly, s.Dark = true, dark
				s.RestoreBrowserLocation("#components/" + codeForKeyForTest(id))
				tt := newGalleryTester(t, s.View, float32(width), 900)
				label, role := breadcrumbCopy("zh-Hans", "Components"), ui.RoleLink
				if index == 3 {
					role = ui.RoleMenuButton
				} else if index == 4 {
					label, role = "更多层级", ui.RoleMenuButton
				}
				a, ok := tt.AccessByRole(role, label)
				if !ok {
					t.Fatalf("missing form %s target %s", id, label)
				}
				if a.Bounds.H != 28 {
					t.Fatalf("%s target height with the interface font: %v", id, a.Bounds.H)
				}
				tt.MoveTo(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
				save := func(state string) {
					t.Helper()
					name := fmt.Sprintf("breadcrumb-%02d-%d-dark%t-%s.png", index+1, width, dark, state)
					f, err := os.Create(filepath.Join(directory, name))
					if err != nil {
						t.Fatal(err)
					}
					err = png.Encode(f, tt.Image())
					f.Close()
					if err != nil {
						t.Fatal(err)
					}
				}
				save("hover")
				if role == ui.RoleMenuButton {
					mustClick(t, tt, label)
					tt.MoveTo(ui.Point{X: 0, Y: 0})
					save("open")
					tt.Key(0, ui.KeyEscape)
				}
				s.Breadcrumbs.Forms[index].disabled().Set(true)
				tt.Frame()
				tt.MoveTo(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
				save("disabled")
				tt.Close()
				s.Close()
			}
		}
	}
}

func TestBreadcrumbGalleryTypefaceTargetHeights(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	for index := range breadcrumbIDs {
		for _, locale := range []string{"zh-Hans", "en"} {
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				th := ui.LightTheme()
				th.Font = galleryfont.Family
				c.SetTheme(th)
				renderBreadcrumb(index, &breadcrumbDemo{}, "main")
			}, 390, 100)
			tt.SetLocale(locale)
			for _, role := range []ui.AccessRole{ui.RoleLink, ui.RoleMenuButton} {
				if item, ok := tt.AccessByRole(role, ""); ok && item.Bounds.H != 28 {
					t.Fatalf("form %d / %s: %s height = %v", index+1, locale, item.Name, item.Bounds.H)
				}
			}
		}
	}
}
