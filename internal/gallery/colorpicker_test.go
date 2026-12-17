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
	s := New()
	defer s.Close()
	want := compiledExample("ColorPicker-01")
	d := &s.ColorPickers.Form
	d.ensureSeeded()
	for _, locale := range []string{"zh-Hans", "en"} {
		s.locale = locale
		for _, backdrop := range []string{"paper", "dark", "unknown"} {
			d.Backdrop.Set(backdrop)
			d.ReadOnly.Set(backdrop == "dark")
			d.Disabled.Set(backdrop == "unknown")
			d.Reduced.Set(backdrop != "paper")
			detail := s.colorPickerSections()
			if detail.BuildCode != nil || detail.resolveCode() != want {
				t.Fatalf("ColorPicker-01 (%s/%s) expected static compiled example, dynamic=%v", locale, backdrop, detail.BuildCode != nil)
			}
		}
	}

	source := `package input_test
import (
	"testing"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)
func TestCopiedColorPicker(t *testing.T) {
	model := struct {
		Picker   colorpicker.State
		Accent   *ui.Signal[style.Color]
		Swatches *ui.Signal[[]style.Color]
	}{
		Accent:   ui.NewSignal(style.Hex("#2f6bff")),
		Swatches: ui.NewSignalFunc([]style.Color{style.Hex("#2867a8"), style.Hex("#a64e35")}, nil),
	}
	applyAccent := func(next style.Color) {
		if model.Accent.Peek() != next {
			t.Fatal("stale accent")
		}
	}
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Padding(16)).Children(func() {
` + want + `
		})
	}, 380, 480)
	defer func() {
		tt.Close()
		if len(tt.Untracked())+len(tt.StaticEffects())+len(tt.OwnedWrites())+len(tt.StoreWrites()) != 0 {
			t.Fatal(tt.Untracked(), tt.StaticEffects(), tt.OwnedWrites(), tt.StoreWrites())
		}
	}()
	tt.SetLocale("en")
	if err := tt.Click("Accent"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !model.Picker.Open() {
		t.Fatal("expected copied picker to open")
	}
}
`
	testCopiedUsage(t, source, "TestCopiedColorPicker")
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

func rectsOverlap(a, b ui.Rect) bool {
	return a.X < b.X+b.W && a.X+a.W > b.X && a.Y < b.Y+b.H && a.Y+a.H > b.Y
}

func TestColorPickerBackdropSwitcherClearsOpenPopupAndExplainsBackdrop(t *testing.T) {
	for _, tc := range []struct {
		name string
		lang string
		mode theme.AppearanceMode
	}{
		{"en-light", "en", theme.AppearanceLight},
		{"en-dark", "en", theme.AppearanceDark},
		{"zh-black", "zh-Hans", theme.AppearanceBlack},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly, s.locale = true, tc.lang
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode}))
			s.RestoreBrowserLocation("#components/ColorPicker-01")
			d := &s.ColorPickers.Form
			d.ensureSeeded()
			d.Reduced.Set(true)
			tt := newGalleryTester(t, s.View, 1280, 900)
			defer tt.Close()
			tt.SetLocale(tc.lang)
			tt.Frame()

			mustClick(t, tt, colorPickerCopy(tc.lang, "Label"))
			tt.Frame()
			popup, ok := tt.AccessByRole(ui.RolePopup, colorPickerCopy(tc.lang, "Label"))
			if !ok {
				t.Fatal("missing open color picker popup")
			}

			for _, key := range []string{"BackdropLabel", "BackdropPaper", "BackdropDark", "BackdropUnknown", "TokenCardTitle", "SamplePrimary", "SampleTinted"} {
				label := colorPickerCopy(tc.lang, key)
				r, ok := tt.Find(label)
				if !ok {
					t.Fatalf("missing %q while popup is open", label)
				}
				if rectsOverlap(popup.Bounds, r) {
					t.Fatalf("open popup %+v overlapped %q at %+v", popup.Bounds, label, r)
				}
			}
			if !tt.HasExactText("#FFFFFF") {
				t.Fatalf("expected active paper backdrop hex #FFFFFF in preview card; texts=%v", tt.Texts())
			}

			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			d.Color.Set(style.Hex("#4182bf").Alpha(.5))
			tt.Frame()
			checkSample := func(hex string) {
				t.Helper()
				label, ok := tt.Find(hex)
				if !ok || !tt.HasExactText(colorPickerCopy(tc.lang, "ContrastExplain")) {
					t.Fatalf("missing backdrop reading for %s", hex)
				}
				bg := style.Hex(hex)
				img := tt.Image()
				for i, want := range []style.Color{bg, colorpicker.Contrast(d.Color.Peek(), bg).Composited} {
					x := int(label.X-theme.SpaceMicro) - 11 + i*7
					got := img.RGBAAt(x, int(label.Center().Y))
					if got.R != want.R || got.G != want.G || got.B != want.B || got.A != 255 {
						t.Fatalf("sample %s half %d: got %v, want %v", hex, i, got, want)
					}
				}
			}
			checkSample("#FFFFFF")
			mustClick(t, tt, colorPickerCopy(tc.lang, "BackdropDark"))
			tt.Frame()
			checkSample("#272725")
			if d.Backdrop.Peek() != "dark" || !tt.HasExactText("#272725") || !tt.HasText(colorPickerCopy(tc.lang, "ContrastNote")) {
				t.Fatalf("switching to dark backdrop failed: backdrop=%q texts=%v", d.Backdrop.Peek(), tt.Texts())
			}
			mustClick(t, tt, colorPickerCopy(tc.lang, "BackdropUnknown"))
			tt.Frame()
			if d.Backdrop.Peek() != "unknown" || !tt.HasExactText(colorPickerCopy(tc.lang, "UnknownBackdropNote")) || tt.HasExactText("#272725") || tt.HasExactText(colorPickerCopy(tc.lang, "ContrastExplain")) {
				t.Fatalf("switching to unknown backdrop failed: backdrop=%q texts=%v", d.Backdrop.Peek(), tt.Texts())
			}
		})
	}
}
