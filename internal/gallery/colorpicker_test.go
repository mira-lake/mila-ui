package gallery

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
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
					tt := newGalleryTester(t, func() {
						c := ui.Current()
						c.SetTheme(app.Theme)
						ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20), style.Background(style.Palette.Background)).Children(func() {
							renderColorPicker(&d)
						})
					}, float32(width), 540)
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
					if !d.State.Open() {
						t.Fatal("expected gallery ColorPicker to open on trigger click")
					}
					shot(t, tt, prefix+"-open")

					// Dismiss popup via Escape and test host backfill button
					tt.Key(0, ui.KeyEscape)
					tt.Frame()
					if d.State.Open() {
						t.Fatal("expected Escape to close clean gallery ColorPicker")
					}
					mustClick(t, tt, coralBtn)
					if d.Color.Peek() != style.Hex("#d97757") {
						t.Fatalf("expected coral backfill #d97757, got %+v", d.Color.Peek())
					}
				})
			}
		}
	}
}

func TestColorPickerRoutesAndIndependentGalleryOwners(t *testing.T) {
	entry, ok := LookupCatalogCode("ColorPicker-01")
	if !ok || entry.ID != colorPickerID || entry.Index != 453 || entry.NavigationModule != "颜色选择器" {
		t.Fatalf("missing or unexpected ColorPicker-01 identity: ok=%v entry=%+v", ok, entry)
	}
	for _, route := range []string{"#components/ColorPicker-01", "#components/color-picker", "#components/453", "#components/module/color-picker"} {
		for _, vp := range [][2]int{{390, 844}, {1280, 900}} {
			width, height := vp[0], vp[1]
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation(route)
			tt := newGalleryTester(t, s.View, float32(width), float32(height))
			tt.SetLocale("zh-Hans")

			well, ok := tt.AccessByRole(ui.RoleColorWell, "强调色")
			if !ok {
				t.Fatalf("route %s %dx%d: RoleColorWell missing", route, width, height)
			}
			mustClick(t, tt, "强调色")
			tt.Advance(time.Second)
			popup, ok := tt.AccessByRole(ui.RolePopup, "强调色")
			if !ok {
				t.Fatalf("route %s %dx%d: color picker popup missing", route, width, height)
			}
			if popup.Bounds.Y+popup.Bounds.H > well.Bounds.Y && popup.Bounds.Y < well.Bounds.Y+well.Bounds.H {
				t.Fatalf("route %s %dx%d: popup %+v overlapped trigger %+v",
					route, width, height, popup.Bounds, well.Bounds)
			}
			shot(t, tt, fmt.Sprintf("colorpicker-route-%d-module-%t", width, strings.Contains(route, "module")))

			owner := &s.ColorPickers.Form
			other := &s.ColorPickers.Module
			if strings.Contains(route, "module") {
				owner, other = other, owner
			}
			if !owner.State.Open() || other.State.Open() || s.ColorPickers.Preview.State.Open() {
				t.Fatalf("route %s width %d: Form, Module, and Preview must keep independent state", route, width)
			}
			tt.Close()
			s.Close()
		}
	}
}

func TestColorPickerCopiedUsageTracksSettings(t *testing.T) {
	var source strings.Builder
	source.WriteString(`package input_test
import (
	"testing"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)
func TestCopiedColorPicker(t *testing.T) {
`)
	for _, backdrop := range []string{"paper", "dark", "unknown"} {
		for _, readOnly := range []bool{false, true} {
			for _, disabled := range []bool{false, true} {
				var d colorPickerDemo
				d.ensureSeeded()
				d.Backdrop.Set(backdrop)
				d.ReadOnly.Set(readOnly)
				d.Disabled.Set(disabled)
				fmt.Fprintf(&source, "t.Run(%q, func(t *testing.T) {\n", fmt.Sprintf("%s/ro-%t/dis-%t", backdrop, readOnly, disabled))
				source.WriteString(`
	var pickerState colorpicker.State
	accent := ui.NewSignal(style.Hex("#2f6bff"))
	savedSwatches := ui.NewSignalFunc([]style.Color{style.Hex("#2867a8"), style.Hex("#a64e35")}, nil)
	changed := 0
	applyAccent := func(next style.Color) { changed++; if accent.Peek() != next { t.Fatal("stale accent") } }
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Padding(16)).Children(func() {
` + d.source() + `
		})
	}, 380, 480)
	defer func() {
		tt.Close()
		if len(tt.Untracked())+len(tt.StaticEffects())+len(tt.OwnedWrites())+len(tt.StoreWrites()) != 0 {
			t.Fatal(tt.Untracked(), tt.StaticEffects(), tt.OwnedWrites(), tt.StoreWrites())
		}
	}()
	tt.SetLocale("en")
`)
				if disabled {
					source.WriteString(`
	_ = tt.Click("Accent")
	if pickerState.Open() || changed != 0 { t.Fatal("disabled picker opened or mutated") }
`)
				} else {
					source.WriteString(`
	if err := tt.Click("Accent"); err != nil { t.Fatal(err) }
	tt.Frame()
	if !pickerState.Open() { t.Fatal("expected copied picker to open") }
`)
				}
				source.WriteString("})\n")
			}
		}
	}
	source.WriteString("}\n")
	testCopiedUsage(t, source.String(), "TestCopiedColorPicker")
}

func TestColorPickerRetainedTokenCard(t *testing.T) {
	var d colorPickerDemo
	tt := newGalleryTester(t, func() { renderColorPicker(&d) }, 760, 640)
	tt.SetLocale("en")
	d.State.SetFormat(colorpicker.FormatRGB)
	d.Color.Set(style.Hex("#d97757"))
	tt.Frame()
	if !tt.HasExactText(colorpicker.FormatColor(d.Color.Peek(), colorpicker.FormatRGB)) {
		t.Fatal("card did not update format and accent")
	}
	d.Backdrop.Set("unknown")
	tt.Frame()
	if !tt.HasExactText(colorPickerCopy("en", "UnknownBackdropNote")) || tt.HasText("Backdrop contrast") {
		t.Fatal("unknown background reported contrast")
	}
	mustClick(t, tt, "Accent")
	tt.Resize(360, 640)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RolePopup, "Accent"); !ok || !d.State.Open() {
		t.Fatal("resizing replaced the open picker")
	}
	d.Disabled.Set(true)
	tt.Frame()
	tt.Frame()
	if d.State.Open() {
		t.Fatal("disabled picker still open")
	}
	if b, ok := tt.AccessByRole(ui.RoleButton, "Reset defaults"); !ok || !b.Disabled {
		t.Fatal("host actions not disabled")
	}
}
