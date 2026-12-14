package gallery

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRadioCardsGalleryPrimaryFormsReorderAndRevisit(t *testing.T) {
	forms := []struct {
		code, first, last string
	}{
		{"RadioCards-01", "Compact", "Focus"},
		{"RadioCards-02", "Compact", "Focus"},
		{"RadioCards-03", "Local", "Dedicated"},
	}
	for i, form := range forms {
		t.Run(form.code, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			route := "#components/" + form.code
			s.RestoreBrowserLocation(route)
			tt := newGalleryTester(t, s.View, 1280, 1000)
			label := func(key string) string { return radioCopy("zh-Hans", key) }
			demo := &s.RadioCards.Forms[i]
			mustClick(t, tt, label(form.first))
			mustClick(t, tt, label("Reverse"))
			if demo.Selected.Peek() != "compact" || !demo.Reversed.Peek() {
				t.Fatalf("reorder lost original ID: selected %q, reversed %v", demo.Selected.Peek(), demo.Reversed.Peek())
			}
			mustClick(t, tt, label(form.first))
			tt.Key(0, ui.KeyHome)
			if demo.Selected.Peek() != "focus" || !tt.Focused(label(form.last)) {
				t.Fatalf("Home did not choose the new first option: %q", demo.Selected.Peek())
			}
			mustClick(t, tt, label("Disable"))
			info, ok := tt.AccessByRole(ui.RoleRadio, label(form.last))
			if !ok || !info.Disabled || !info.Checked {
				t.Fatalf("disabled group lost checked semantics: %+v", info)
			}
			s.RestoreBrowserLocation("#components")
			tt.Frame()
			tt.Advance(time.Second)
			if choiceMotionPending(tt) {
				t.Fatal("radio motion kept the catalog active after leaving the form")
			}
			s.RestoreBrowserLocation(route)
			tt.Frame()
			info, ok = tt.AccessByRole(ui.RoleRadio, label(form.last))
			if !ok || !info.Checked || !info.Disabled || s.RadioCards.Previews[i].Selected.Peek() != "balanced" {
				t.Fatalf("state after revisiting the form: radio %+v, preview %q", info, s.RadioCards.Previews[i].Selected.Peek())
			}
		})
	}
}

func TestRadioCardsGalleryFormsUsageAndIsolation(t *testing.T) {
	for i, id := range radioCardIDs {
		entry, registered := LookupCatalogID(id)
		if !registered {
			t.Fatal("missing stable catalog ID")
		}
		if entry.ID != id || entry.Legacy || entry.sections == nil || navigationGroup(entry) == pendingGroup {
			t.Fatalf("registration incomplete: %+v", entry)
		}
		for _, width := range []int{390, 1440} {
			for _, dark := range []bool{false, true} {
				s := New()
				s.ComponentsOnly = true
				s.Dark = dark
				s.RestoreBrowserLocation("#components/" + entry.Code)
				tt := newGalleryTester(t, s.View, float32(width), 1000)
				if !tt.HasText(entry.Code) || !tt.HasText(radioCopy("zh-Hans", "Usage")) {
					t.Fatalf("missing form %s at %d", id, width)
				}
				if s.RadioCards.Forms[i].Selected.Peek() != "balanced" || s.RadioCards.Previews[i].Selected.Peek() != "balanced" {
					t.Fatal("render modified selection")
				}
				tt.Close()
				s.Close()
			}
		}
	}
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/RadioCards-02")
	tt := newGalleryTester(t, s.View, 1280, 1000)
	mustClick(t, tt, "紧凑")
	if s.RadioCards.Forms[1].Selected.Peek() != "compact" || s.RadioCards.Previews[1].Selected.Peek() != "balanced" || s.RadioCards.Forms[0].Selected.Peek() != "balanced" {
		t.Fatal("independent state crossed forms/previews")
	}
	mustClick(t, tt, radioCopy("zh-Hans", "Reverse"))
	if !s.RadioCards.Forms[1].Reversed.Peek() || s.RadioCards.Forms[1].Selected.Peek() != "compact" {
		t.Fatal("reordering changed selection")
	}
	for i := range radioCardIDs {
		d := &s.RadioCards.Forms[i]
		source := radioCardCode(i, d, "zh-Hans")
		d.Selected.Set("focus")
		d.Mode = theme.AppearanceBlack
		if source != radioCardCode(i, d, "zh-Hans") {
			t.Fatal("selection regenerated static source")
		}
		d.Disabled.Set(true)
		wantDisabled := ".Disabled(true)"
		wantReduced := "theme.WithReducedMotion(ui.NewSignal(true)"
		if i == 6 {
			wantDisabled = "Disabled: true"
			wantReduced = "ReduceMotion: true"
		}
		if !strings.Contains(radioCardCode(i, d, "zh-Hans"), wantDisabled) {
			t.Fatal("usage did not follow disabled setting")
		}
		d.Reduced.Set(true)
		if !strings.Contains(radioCardCode(i, d, "zh-Hans"), wantReduced) {
			t.Fatal("usage did not follow the reduced-motion setting")
		}
		d.Reversed.Set(!d.Reversed.Peek())
		if i < 6 {
			source = radioCardCode(i, d, "zh-Hans")
			options := radioOptions(i, d, "zh-Hans")
			if strings.Index(source, fmt.Sprintf("ID: %q", options[0].ID)) > strings.Index(source, fmt.Sprintf("ID: %q", options[2].ID)) {
				t.Fatal("usage order stale")
			}
		}
	}
	s.RadioCards.Forms[6].Disabled.Set(false)
	s.RestoreBrowserLocation("#components/AppearanceCards-01")
	tt.Frame()
	if s.RadioCards.Forms[6].ThemePicker.PreviewExpanded.Peek() || tt.HasText("检索 Token") {
		t.Fatal("AppearanceCards-01 live preview must start collapsed")
	}
	mustClick(t, tt, "月之亮面")
	if s.Dark || s.RadioCards.Forms[6].Mode != theme.AppearanceLight || s.RadioCards.Modules[6].Mode != theme.AppearanceLight {
		t.Fatal("theme cards did not switch the real gallery")
	}
	mustClick(t, tt, "暖纸石板")
	if s.currentAppearanceOptions().LightPreset != theme.PresetPaperSlate {
		t.Fatalf("light preset = %v, want PresetPaperSlate", s.currentAppearanceOptions().LightPreset)
	}
	s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}))
	tt.Frame()
	if s.RadioCards.Forms[6].Mode != theme.AppearanceBlack || s.RadioCards.Modules[6].Mode != theme.AppearanceBlack {
		t.Fatal("external window adoption did not synchronize the cards")
	}
	if _, ok := tt.AccessByRole(ui.RoleRadio, "素雅暗"); ok {
		t.Fatal("OLED mode must not render dark preset radio cards")
	}
	// Browser thumbnails use independent state and cannot change the real window.
	preview := newGalleryTester(t, func() { s.renderRadioCards(6, &s.RadioCards.Previews[6], false) }, 600, 350)
	mustClick(t, preview, "月之亮面")
	if s.RadioCards.Forms[6].Mode != theme.AppearanceBlack || s.RadioCards.Modules[6].Mode != theme.AppearanceBlack {
		t.Fatal("thumbnail changed the adopted selection")
	}
}

// Render into a temporary directory unless a destination was requested.
func TestRadioCardsRenderEvidence(t *testing.T) {
	dir := os.Getenv("MILA_RADIO_EVIDENCE")
	if dir == "" {
		dir = t.TempDir()
	}
	for _, width := range []int{390, 1440} {
		for _, dark := range []bool{false, true} {
			for _, route := range []string{"RadioCards-04", "RadioCards-05", "RadioCards-06", "AppearanceCards-01"} {
				s := New()
				s.ComponentsOnly = true
				s.Dark = dark
				s.RestoreBrowserLocation("#components/" + route)
				tt := newGalleryTester(t, s.View, float32(width), 1000)
				file, err := os.Create(filepath.Join(dir, fmt.Sprintf("%s-%d-%t.png", route, width, dark)))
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
				tt.Close()
				s.Close()
			}
		}
	}
}

func TestCopiedAppearanceChangePreservesWindowOptions(t *testing.T) {
	family := newRadioCardFamily()
	source := `package input_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type appearanceHost struct {
	Appearance *theme.Appearance
	Options *ui.Signal[theme.AppearanceOptions]
	reject bool
}

func (h *appearanceHost) AdoptAppearance(a *theme.Appearance) {
	if h.reject {
		return
	}
	h.Appearance = a
	h.Options.Set(a.Options)
}

func TestCopiedAppearance(t *testing.T) {
	want := theme.AppearanceOptions{
		Mode: theme.AppearanceDark, HighContrast: true,
		HighContrastDiff: true, PanelMaterial: theme.PanelTranslucent,
	}
	host := appearanceHost{Appearance: theme.NewAppearance(want), Options: ui.NewSignal(want), reject: true}
	model := struct{ Picker appearance.ThemePickerState }{}
	tt := ui.NewTester(func() {
` + radioCardCode(6, &family.Forms[6], "en") + `
	}, 680, 420)
	defer tt.Close()
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Click("Moon bright"); err != nil {
		t.Fatal(err)
	}
	if card, ok := tt.AccessByRole(ui.RoleRadio, "Moon bright"); !ok || card.Checked || host.Appearance.Options != want {
		t.Fatalf("rejected appearance changed the controlled selection: %+v", card)
	}
	host.reject = false
	if err := tt.Click("Moon bright"); err != nil {
		t.Fatal(err)
	}
	if card, ok := tt.AccessByRole(ui.RoleRadio, "Moon bright"); !ok || !card.Checked {
		t.Fatalf("adopted appearance did not reach the card: %+v", card)
	}
	want.Mode = theme.AppearanceLight
	if host.Appearance.Options != want {
		t.Fatalf("window options = %+v, want %+v", host.Appearance.Options, want)
	}
}
`
	testCopiedUsage(t, source, "TestCopiedAppearance")
}
