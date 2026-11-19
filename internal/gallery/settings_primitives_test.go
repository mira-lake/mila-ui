package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSettingsPrimitivesCatalogEntries(t *testing.T) {
	want := []struct {
		code string
		id   string
		idx  int
	}{
		{"Settings-01", "settings-sections", 761},
		{"Settings-02", "settings-subnav", 762},
	}
	for _, w := range want {
		e, ok := LookupCatalogCode(w.code)
		if !ok {
			t.Fatalf("missing catalog entry %s", w.code)
		}
		if e.ID != w.id || e.Index != w.idx || e.NavigationGroup != "基础控件" || e.NavigationModule != "设置原语" {
			t.Fatalf("unexpected metadata for %s: %+v", w.code, e)
		}
	}
}

func TestSettings01SectionsAndInlineResets(t *testing.T) {
	if err := galleryfont.Register(); err != nil {
		t.Fatal(err)
	}
	var d settingsPrimitivesDemo
	th := theme.Theme(true)
	th.Font = galleryfont.Family

	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(th)
		ui.Column(c).Fill().Background(th.Background).Padding(20).Children(func() {
			d.renderSectionsShowcase(c)
		})
	}, 860, 1080, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")

	if !tt.HasText("Workspace preferences") || !tt.HasText("General & behavior") {
		t.Fatalf("missing Settings-01 copy: %v", tt.Texts())
	}
	// Untouched defaults must not display inline reset or section Reset (N).
	if tt.HasText("Reset all") || tt.HasText("Reset (1)") {
		t.Fatalf("untouched Settings-01 should stay quiet: %v", tt.Texts())
	}
	shot(t, tt, "settings01-dark-default")

	// Simulate 3 edits -> Reset all + Reset (2) + Reset (1) appear.
	mustClick(t, tt, "Simulate 3 edits")
	if !tt.HasText("Reset all") || !tt.HasText("Reset (2)") || !tt.HasText("Reset (1)") {
		t.Fatalf("expected modified reset affordances after Simulate 3 edits: %v", tt.Texts())
	}
	shot(t, tt, "settings01-dark-modified")

	// Click inline reset on Auto-save row -> count drops from 2 to 1.
	btn, ok := tt.AccessByRole(ui.RoleButton, "Auto-save setting changes · Reset to default")
	if !ok {
		t.Fatal("missing Auto-save inline reset button")
	}
	tt.ClickAt(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
	if !d.autoSave || d.generalModifiedCount() != 1 {
		t.Fatalf("inline row reset failed: autoSave=%v count=%d", d.autoSave, d.generalModifiedCount())
	}

	// Switch to Flat dividers surface and capture light theme screenshot too.
	flat, ok := tt.AccessByRole(ui.RoleRadio, "Flat dividers")
	if !ok {
		t.Fatal("missing Flat dividers radio")
	}
	tt.ClickAt(flat.Bounds.X+flat.Bounds.W/2, flat.Bounds.Y+flat.Bounds.H/2)
	if d.surfaceMode != "flat" {
		t.Fatalf("expected flat mode, got %q", d.surfaceMode)
	}
	th = theme.Theme(false)
	th.Font = galleryfont.Family
	tt.SetLocale("zh-Hans")
	tt.Frame()
	shot(t, tt, "settings01-light-flat-zh")
}

func TestSettings02SubNavAndPinnedStage(t *testing.T) {
	if err := galleryfont.Register(); err != nil {
		t.Fatal(err)
	}
	var d settingsPrimitivesDemo
	th := theme.Theme(true)
	th.Font = galleryfont.Family

	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(th)
		ui.Column(c).Fill().Background(th.Background).Padding(20).Children(func() {
			d.renderSubNavShowcase(c)
		})
	}, 960, 820, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")

	if !tt.HasText("Models & runtime") || !tt.HasText("Reasoning & sampling") {
		t.Fatalf("missing Settings-02 initial tab copy: %v", tt.Texts())
	}
	shot(t, tt, "settings02-dark-vertical-models")

	// Switch to Appearance tab -> PinnedStage starts pinned.
	tab, ok := tt.AccessByRole(ui.RoleTab, "Appearance")
	if !ok {
		t.Fatal("missing Appearance subnav tab")
	}
	tt.ClickAt(tab.Bounds.X+tab.Bounds.W/2, tab.Bounds.Y+tab.Bounds.H/2)
	if d.activeTab != "appearance" || !d.pinnedPreview {
		t.Fatalf("expected appearance tab with pinned preview, tab=%q pinned=%v", d.activeTab, d.pinnedPreview)
	}
	shot(t, tt, "settings02-dark-pinned-appearance")

	// Release pinned preview with one click.
	unpin, ok := tt.AccessByRole(ui.RoleButton, "Unpin preview")
	if !ok {
		t.Fatal("missing Unpin preview button on Settings-02 Appearance")
	}
	tt.ClickAt(unpin.Bounds.X+unpin.Bounds.W/2, unpin.Bounds.Y+unpin.Bounds.H/2)
	if d.pinnedPreview {
		t.Fatal("expected preview to unpin on click")
	}

	// Switch to Horizontal pills and light theme zh-Hans.
	horiz, ok := tt.AccessByRole(ui.RoleRadio, "Horizontal pills")
	if !ok {
		t.Fatal("missing Horizontal pills orientation radio")
	}
	tt.ClickAt(horiz.Bounds.X+horiz.Bounds.W/2, horiz.Bounds.Y+horiz.Bounds.H/2)
	if d.subNavMode != "horizontal" {
		t.Fatalf("expected horizontal mode, got %q", d.subNavMode)
	}
	th = theme.Theme(false)
	th.Font = galleryfont.Family
	tt.SetLocale("zh-Hans")
	tt.Frame()
	shot(t, tt, "settings02-light-horizontal-zh")
}
