package gallery

import (
	"fmt"
	"image/color"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestGalleryAppearancePickerAdoptsAndRetainsAllThreeModes(t *testing.T) {
	for _, width := range []int{360, 1440} {
		for _, locale := range []string{"zh-Hans", "en"} {
			t.Run(fmt.Sprintf("%d/%s", width, locale), func(t *testing.T) {
				s := New()
				defer s.Close()
				s.ComponentsOnly = true
				s.RestoreBrowserLocation("#components/Button-01")
				tt := ui.NewTester(s.View, width, 900)
				tt.SetLocale(locale)

				label := func(key string) string { return galleryText(locale, key) }
				assertMode := func(want theme.AppearanceMode, textKey string, canvas color.RGBA) {
					t.Helper()
					trigger, ok := tt.AccessByRole(ui.RolePopUpButton, label("shellAppearance"))
					if !ok || trigger.Value != label(textKey) || trigger.Expanded ||
						trigger.Bounds.W < 45 || trigger.Bounds.X+trigger.Bounds.W > float32(width) {
						t.Fatalf("appearance trigger at %d: %+v", width, trigger)
					}
					if got := tt.Image().RGBAAt(width-2, 50); got != canvas {
						t.Errorf("%s painted canvas = %v, want %v", want, got, canvas)
					}
					if theme.ModeOf(s.Appearance.Theme) != want || s.RadioCards.Forms[6].Mode != want ||
						s.Dark != (want != theme.AppearanceLight) {
						t.Fatalf("window and Appearance Cards disagree with %s", want)
					}
				}

				dark := color.RGBA{30, 30, 28, 255}
				light := color.RGBA{247, 246, 242, 255}
				black := color.RGBA{0, 0, 0, 255}
				assertMode(theme.AppearanceDark, "shellDark", dark)
				mustClick(t, tt, label("shellAppearance"))
				for _, key := range []string{"shellLight", "shellDark", "shellBlack"} {
					option, ok := tt.AccessByRole(ui.RoleOption, label(key))
					if !ok || option.Bounds.W <= 0 || option.Bounds.X < 0 ||
						option.Bounds.X+option.Bounds.W > float32(width) {
						t.Errorf("option %s missing or clipped: %+v", label(key), option)
					}
				}
				tt.Key(0, ui.KeyEnd)
				tt.Key(0, ui.KeyEnter)
				assertMode(theme.AppearanceBlack, "shellBlack", black)
				mustClick(t, tt, label("shellAppearance"))
				mustClick(t, tt, label("shellLight"))
				assertMode(theme.AppearanceLight, "shellLight", light)

				entry, _ := LookupCatalogCode("AppearanceCards-01")
				s.browserNavigate(entry.Index, "~")
				tt.Frame()
				current, ok := tt.AccessByRole(ui.RoleRadio, label("shellLight"))
				if !ok || !current.Checked {
					t.Fatalf("Appearance Cards did not reflect the toolbar choice: %+v", current)
				}
				mustClick(t, tt, label("shellBlack"))
				assertMode(theme.AppearanceBlack, "shellBlack", black)
				s.BrowserBack()
				tt.Frame()
				if s.BrowserLocation() != "#components/Button-01" {
					t.Fatalf("Back returned to %s", s.BrowserLocation())
				}
				assertMode(theme.AppearanceBlack, "shellBlack", black)
				mustClick(t, tt, label("shellAppearance"))
				mustClick(t, tt, label("shellDark"))
				assertMode(theme.AppearanceDark, "shellDark", dark)
			})
		}
	}
}

func TestGalleryBlackAppearancePaintsVisibleControlBoundaries(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}))
	s.RestoreBrowserLocation("#components/Input-01")
	tt := ui.NewTester(s.View, 1280, 900)
	tt.SetLocale("en")
	field, ok := tt.AccessByRole(ui.RoleTextField, "Project name")
	if !ok {
		t.Fatal("missing actual input example")
	}
	assertPixel := func(x, y int, want color.RGBA) {
		t.Helper()
		if got := tt.Image().RGBAAt(x, y); got != want {
			t.Errorf("pixel (%d,%d) = %v, want %v", x, y, got, want)
		}
	}
	border := color.RGBA{107, 107, 107, 255}
	floating := color.RGBA{32, 32, 32, 255}
	fieldX, fieldY := int(field.Bounds.X+field.Bounds.W/2), int(field.Bounds.Y)
	assertPixel(fieldX, fieldY-1, border)
	tt.ClickAt(field.Bounds.X+field.Bounds.W/2, field.Bounds.Y+field.Bounds.H/2)
	if !tt.Focused("Project name") {
		t.Fatal("project name did not receive focus")
	}
	assertPixel(fieldX, fieldY-1, color.RGBA{136, 185, 240, 255})

	s.RestoreBrowserLocation("#components/Dialog-01")
	tt.Frame()
	open := dialogCopy("en", "Open")
	trigger, ok := tt.AccessByRole(ui.RoleButton, open)
	if !ok {
		t.Fatal("missing actual dialog opener")
	}
	assertPixel(int(trigger.Bounds.X+trigger.Bounds.W/2), int(trigger.Bounds.Y)+1, border)
	assertPixel(int(trigger.Bounds.X+trigger.Bounds.W/2), int(trigger.Bounds.Y+3), color.RGBA{21, 21, 21, 255})
	mustClick(t, tt, open)
	dialog, ok := tt.AccessByRole(ui.RoleDialog, dialogCopy("en", "Heading0"))
	if !ok {
		t.Fatal("missing actual dialog")
	}
	x, y := int(dialog.Bounds.X+dialog.Bounds.W/2), int(dialog.Bounds.Y)
	assertPixel(x, y, border)
	assertPixel(x, y+4, floating)
	tt.Key(0, ui.KeyEscape)

	mustClick(t, tt, "Appearance")
	option, ok := tt.AccessByRole(ui.RoleOption, "Bright Side of the Moon")
	if !ok {
		t.Fatal("missing actual appearance popup")
	}
	// The first row is inset by the minimal popup's padding plus its border.
	x, y = int(option.Bounds.X+option.Bounds.W/2), int(option.Bounds.Y)-6
	assertPixel(x, y, border)
	overlay := s.Appearance.Overlay
	popupFace := color.RGBA{overlay.R, overlay.G, overlay.B, overlay.A}
	assertPixel(x, y+4, popupFace)
	tt.Key(0, ui.KeyEscape)

	s.RestoreBrowserLocation("#components/Menu-01")
	tt.Frame()
	mustClick(t, tt, menuCopy("en", "Trigger"))
	menu, ok := tt.AccessByRole(ui.RoleMenu, "")
	if !ok {
		t.Fatal("missing actual dropdown menu")
	}
	x, y = int(menu.Bounds.X+menu.Bounds.W/2), int(menu.Bounds.Y)
	assertPixel(x, y, border)
	assertPixel(x, y+3, popupFace)
}

func TestGalleryPopupHighlightFollowsKeyboardAndPointer(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			a := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			s.AdoptAppearance(a)
			s.RestoreBrowserLocation("#components/Menu-01")
			tt := ui.NewTester(s.View, 1440, 900)
			tt.SetLocale("en")

			black := mode == theme.AppearanceBlack
			checkRow := func(role ui.Role, label string, pointed bool) ui.AccessInfo {
				t.Helper()
				row, ok := tt.AccessByRole(role, label)
				if !ok {
					t.Fatalf("missing popup row %q", label)
				}
				b := row.Bounds
				want := a.Overlay
				if pointed && !black {
					want = a.Theme.SurfaceHover
				}
				img := tt.Image()
				pixel := img.RGBAAt(int(b.X+b.W-34), int(b.Y+b.H/2))
				if pixel != (color.RGBA{want.R, want.G, want.B, want.A}) {
					t.Errorf("%s row %q: painted %v, want %v", mode, label, pixel, want)
				}
				if black {
					if pointed {
						want = a.Theme.TextMuted
					}
					edge := img.RGBAAt(int(b.X+b.W/2), int(math.Round(float64(b.Y))))
					if edge != (color.RGBA{want.R, want.G, want.B, want.A}) {
						t.Errorf("OLED row %q at %v: edge = %v, want %v", label, b, edge, want)
					}
				}
				return row
			}

			mustClick(t, tt, menuCopy("en", "Trigger"))
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyDown)
			if !tt.Focused("Rename") {
				t.Fatal("Down did not move menu focus to Rename")
			}
			checkRow(ui.RoleMenuItem, "Rename", true)
			export := checkRow(ui.RoleMenuItem, "Export session", false).Bounds
			tt.Move(export.X+export.W-34, export.Y+export.H/2)
			checkRow(ui.RoleMenuItem, "Export session", true)
			checkRow(ui.RoleMenuItem, "Rename", false)
			tt.Key(0, ui.KeyEscape)

			mustClick(t, tt, "Appearance")
			tt.Key(0, ui.KeyHome)
			bright := "Bright Side of the Moon"
			brightRow := checkRow(ui.RoleOption, bright, true).Bounds
			oled := "Pure Black (OLED)"
			if black && !checkRow(ui.RoleOption, oled, false).Selected {
				t.Fatal("moving the highlight removed the current appearance mark")
			}
			tt.Key(0, ui.KeyEnd)
			checkRow(ui.RoleOption, oled, true)
			tt.Move(brightRow.X+brightRow.W-34, brightRow.Y+brightRow.H/2)
			checkRow(ui.RoleOption, bright, true)
			tt.Key(0, ui.KeyEscape)
			if theme.ModeOf(s.Appearance.Theme) != mode {
				t.Fatal("highlighting another option changed the adopted mode")
			}
		})
	}
}
