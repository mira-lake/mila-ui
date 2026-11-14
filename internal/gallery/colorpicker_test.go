package gallery

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestColorPickerGalleryInteractionAndEvidence(t *testing.T) {
	for _, language := range []string{"zh-Hans", "en"} {
		for _, dark := range []bool{false, true} {
			for _, width := range []int{360, 760} {
				t.Run(fmt.Sprintf("%s/dark-%t/%d", language, dark, width), func(t *testing.T) {
					var d colorPickerDemo
					mode := theme.AppearanceLight
					if dark {
						mode = theme.AppearanceDark
					}
					app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(app.Theme)
						ui.Column(c).Fill().Padding(20).Background(c.Theme().Background).Children(func() {
							renderColorPicker(c, &d, app)
						})
					}, width, 540)
					tt.SetLocale(language)

					triggerLabel := "强调色"
					coralBtn := "回填珊瑚色"
					if language == "en" {
						triggerLabel = "Accent"
						coralBtn = "Backfill coral"
					}

					prefix := fmt.Sprintf("colorpicker-%s-%d-dark-%t", language, width, dark)
					shot(t, tt, prefix+"-closed")

					mustClick(t, tt, triggerLabel)
					tt.Frame()
					if !d.State.Open {
						t.Fatal("expected gallery ColorPicker to open on trigger click")
					}
					shot(t, tt, prefix+"-open")

					// Dismiss popup via Escape and test host backfill button
					tt.Key(0, ui.KeyEscape)
					tt.Frame()
					if d.State.Open {
						t.Fatal("expected Escape to close clean gallery ColorPicker")
					}
					mustClick(t, tt, coralBtn)
					if d.Color != ui.Hex("#d97757") {
						t.Fatalf("expected coral backfill #d97757, got %+v", d.Color)
					}
				})
			}
		}
	}
}

func TestColorPickerRoutesAndIndependentGalleryOwners(t *testing.T) {
	entry, ok := LookupCatalogCode("ColorPicker-01")
	if !ok || entry.ID != colorPickerID || entry.Index != 450 || entry.NavigationModule != "颜色选择器" {
		t.Fatalf("missing or unexpected ColorPicker-01 identity: ok=%v entry=%+v", ok, entry)
	}
	for _, route := range []string{"#components/ColorPicker-01", "#components/color-picker", "#components/450", "#components/module/color-picker"} {
		for _, vp := range [][2]int{{390, 844}, {1280, 900}} {
			width, height := vp[0], vp[1]
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation(route)
			tt := ui.NewTester(s.View, width, height)
			tt.SetLocale("zh-Hans")

			well, ok := tt.AccessByRole(ui.RoleColorWell, "强调色")
			if !ok {
				t.Fatalf("route %s %dx%d: RoleColorWell missing", route, width, height)
			}
			mustClick(t, tt, "强调色")
			tt.Advance(time.Second)
			hdr, ok := tt.AccessByRole(ui.RoleButton, "收起颜色选择器")
			if !ok {
				t.Fatalf("route %s %dx%d: collapse header missing", route, width, height)
			}
			if dx, dy := hdr.Bounds.X-well.Bounds.X, hdr.Bounds.Y-well.Bounds.Y; dx < -2 || dx > 2 || dy < -2 || dy > 2 {
				t.Fatalf("route %s %dx%d: header %+v not flush over trigger %+v (dx=%.2f dy=%.2f)",
					route, width, height, hdr.Bounds, well.Bounds, dx, dy)
			}
			shot(t, tt, fmt.Sprintf("colorpicker-route-%d-module-%t", width, strings.Contains(route, "module")))

			owner := &s.ColorPickers.Form
			other := &s.ColorPickers.Module
			if strings.Contains(route, "module") {
				owner, other = other, owner
			}
			if !owner.State.Open || other.State.Open || s.ColorPickers.Preview.State.Open {
				t.Fatalf("route %s width %d: Form, Module, and Preview must keep independent state", route, width)
			}
			s.Close()
		}
	}
}

func TestColorPickerCopiedUsageTracksSettings(t *testing.T) {
	var source strings.Builder
	source.WriteString(`package input_test
import (
	"testing"
	"github.com/egoist/mygo/ui"
)
func TestCopiedColorPicker(t *testing.T) {
`)
	for _, backdrop := range []string{"paper", "dark", "unknown"} {
		for _, readOnly := range []bool{false, true} {
			for _, disabled := range []bool{false, true} {
				var d colorPickerDemo
				d.ensureSeeded()
				d.Backdrop = backdrop
				d.ReadOnly = readOnly
				d.Disabled = disabled
				fmt.Fprintf(&source, "t.Run(%q, func(t *testing.T) {\n", fmt.Sprintf("%s/ro-%t/dis-%t", backdrop, readOnly, disabled))
				source.WriteString(`
	var pickerState colorpicker.ColorPickerState
	accent := ui.Hex("#2f6bff")
	savedSwatches := []ui.Color{ui.Hex("#2867a8"), ui.Hex("#a64e35")}
	changed := 0
	applyAccent := func(next ui.Color) { changed++; accent = next }
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Padding(16).Children(func() {
` + d.source() + `
		})
	}, 380, 480)
	tt.SetLocale("en")
`)
				if disabled {
					source.WriteString(`
	_ = tt.Click("Accent")
	if pickerState.Open || changed != 0 { t.Fatal("disabled picker opened or mutated") }
`)
				} else {
					source.WriteString(`
	if err := tt.Click("Accent"); err != nil { t.Fatal(err) }
	tt.Frame()
	if !pickerState.Open { t.Fatal("expected copied picker to open") }
`)
				}
				source.WriteString("})\n")
			}
		}
	}
	source.WriteString("}\n")
	testCopiedUsage(t, source.String(), "TestCopiedColorPicker")
}
