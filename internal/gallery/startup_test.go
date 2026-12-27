package gallery

import (
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func BenchmarkGalleryHomeColdFirstFrame(b *testing.B) {
	ui.TakeTurn(b)
	b.ReportAllocs()
	for b.Loop() {
		s := New()
		s.ComponentsOnly, s.Mode = true, "home"
		tt := ui.NewTester(s.View, 1280, 900)
		b.StopTimer()
		closeGalleryTester(b, tt)
		s.Close()
		b.StartTimer()
	}
}

func TestGalleryDefersDemoFamilies(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly, s.Mode = true, "home"
	s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
	if !reflect.ValueOf(s.Compare).IsZero() {
		t.Fatal("compare initialized before mounting its home preview")
	}
	tt := newGalleryTester(t, s.View, 1280, 900)
	if s.Compare.SliderPreview.Position == nil || s.Compare.Slider.Position != nil || s.Compare.LivePreview.Position != nil || s.Compare.WipePreview.Pane != nil {
		t.Fatal("home should mount only the featured comparison slider")
	}
	for _, name := range []string{
		"Shortcuts", "Metadata", "Skeletons", "Layouts", "Segmented", "PageTransitions",
		"PanelReveals", "TextMotions", "MorphIcons", "Backdrops", "ActionClusters",
		"FloatingPanels", "ToggleGroup", "Steppers", "Tabs", "Tags", "SlideConfirms",
		"FloatInputs", "AutoValueInputs", "CheckboxCards", "RadioCards", "Badges", "Links",
		"Menus", "HoldMenus", "WorktreeMenus", "Sliders", "Selects", "Switches", "Checkboxes",
		"TaskChecklist", "WorkingBars", "LineCharts", "Sparklines",
	} {
		if !reflect.ValueOf(s).Elem().FieldByName(name).IsZero() {
			t.Errorf("%s initialized on home page", name)
		}
	}

	visit := func(code string) {
		s.RestoreBrowserLocation("#components/" + code)
		tt.Frame()
	}
	visit("AppearanceCards-01")
	if s.RadioCards.Forms[6].Mode != theme.AppearanceLight || s.RadioCards.Modules[6].Mode != theme.AppearanceLight {
		t.Fatal("appearance cards missed the mode selected before first visit")
	}
	visit("ActionCluster-01")
	count := s.ActionClusters.Forms[0].FanCount
	if count == nil {
		t.Fatal("missing action cluster state")
	}
	count.Set(3)
	visit("Sparkline-01")
	visit("ActionCluster-01")
	if got := s.ActionClusters.Forms[0].FanCount; got != count || got.Peek() != 3 {
		t.Fatal("revisiting action cluster reset its state")
	}
}

func TestCloseLeavesUnusedFamiliesDormant(t *testing.T) {
	s := New()
	s.Close()
	s.Close()
	if !reflect.ValueOf(s.WorkingBars).IsZero() || !reflect.ValueOf(s.Switches).IsZero() || !reflect.ValueOf(s.Shortcuts).IsZero() {
		t.Fatal("closing an unused gallery changed dormant demo states")
	}
}
