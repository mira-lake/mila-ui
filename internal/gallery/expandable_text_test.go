package gallery

import (
	"fmt"
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestExpandableTextOLEDPreviewSurface(t *testing.T) {
	routes := []string{"#components?q=ExpandableText-01", "#components/module/expandable-text"}
	for index := range expandableTextIDs {
		routes = append(routes, fmt.Sprintf("#components/ExpandableText-%02d", index+1))
	}
	for _, route := range routes {
		t.Run(route, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}))
			s.RestoreBrowserLocation(route)
			tt := ui.NewTester(s.View, 1280, 900)
			more, less := galleryText(s.locale, "etMore"), galleryText(s.locale, "etLess")
			checkSurface := func(label string) {
				t.Helper()
				b, ok := tt.Find(label)
				if !ok {
					t.Fatalf("missing disclosure %q", label)
				}
				if got := tt.Image().RGBAAt(int(b.X+b.W+8), int(b.Y+b.H/2)); got != (color.RGBA{A: 255}) {
					t.Errorf("preview surface beside %q = %v, want opaque black", label, got)
				}
			}
			checkSurface(more)
			mustClick(t, tt, more)
			tt.Advance(time.Second)
			checkSurface(less)
		})
	}
}

func TestExpandableTextGalleryRoutesSettle(t *testing.T) {
	const catalog = "#components?q=ExpandableText-01"
	routes := []string{catalog, "#components/module/expandable-text"}
	for index := range expandableTextIDs {
		routes = append(routes, fmt.Sprintf("#components/ExpandableText-%02d", index+1))
	}
	for _, route := range routes {
		t.Run(route, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation(route)
			builds := 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				s.View(c)
			}, 1280, 900)
			more, less := galleryText(s.locale, "etMore"), galleryText(s.locale, "etLess")
			mustClick(t, tt, more)
			tt.Advance(time.Second)
			if _, ok := tt.Find(less); !ok {
				t.Fatal("disclosure did not expand in the gallery")
			}
			before := builds
			tt.Advance(time.Second)
			if builds != before || tt.FramePending() {
				t.Fatal("expanded gallery preview did not settle")
			}
			tt.Key(0, ui.KeySpace)
			tt.Advance(80 * time.Millisecond)
			if !tt.FramePending() {
				t.Fatal("expected closing motion before leaving the route")
			}
			s.RestoreBrowserLocation("#components?q=NoSuchExpandableTextForm")
			tt.Frame()
			tt.Advance(time.Second)
			before = builds
			tt.Advance(time.Second)
			if builds != before || tt.FramePending() {
				t.Fatal("gallery preview kept scheduling frames after navigation")
			}
		})
	}
}

func TestExpandableTextFormsAndFullCopy(t *testing.T) {
	for _, language := range []string{"en", "zh-Hans"} {
		for index := 0; index < 3; index++ {
			t.Run(fmt.Sprintf("%s/%d", language, index), func(t *testing.T) {
				tt := ui.NewTester(func(c *ui.Context) {
					ui.Column(c).Fill().Children(func() { renderExpandableText(c, index) })
				}, 800, 1000)
				tt.SetLocale(language)
				tt.Frame()
				if !strings.Contains(expandableTextSource(index, language), fmt.Sprintf("Lines: %d", expandableTextLines(index))) {
					t.Fatal("usage density differs from preview")
				}
				if err := tt.Click(galleryText(language, "etCopy")); err != nil {
					t.Fatal(err)
				}
				if tt.Clipboard() != galleryText(language, "etBody") {
					t.Fatal("full-text copy lost body")
				}
				if err := tt.Click(galleryText(language, "etMore")); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

func TestExpandableTextDurationUsage(t *testing.T) {
	for _, language := range []string{"en", "zh-Hans"} {
		if !strings.Contains(expandableTextSourceSettings(0, language, expandableTextSettings{Duration: 180}), "Duration: 180 * time.Millisecond") {
			t.Fatal("usage did not reflect chosen duration")
		}
	}
}

func TestExpandableTextUsageCache(t *testing.T) {
	demo := expandableTextDemo{Settings: expandableTextSettings{Duration: 240}}
	for _, tc := range []struct {
		index    int
		language string
		settings expandableTextSettings
	}{
		{0, "en", expandableTextSettings{Duration: 240}},
		{0, "zh-Hans", expandableTextSettings{Duration: 240}},
		{1, "zh-Hans", expandableTextSettings{Duration: 240}},
		{1, "zh-Hans", expandableTextSettings{Duration: 240, Narrow: true}},
		{1, "zh-Hans", expandableTextSettings{Duration: 600, Narrow: true}},
	} {
		demo.Settings = tc.settings
		if got, want := demo.source(tc.index, tc.language), expandableTextSourceSettings(tc.index, tc.language, tc.settings); got != want {
			t.Fatalf("stale usage for %+v", tc)
		}
		if n := testing.AllocsPerRun(20, func() { demo.source(tc.index, tc.language) }); n != 0 {
			t.Fatalf("warm usage allocated %g times per call for %+v", n, tc)
		}
	}
}

func BenchmarkExpandableTextUsage(b *testing.B) {
	settings := expandableTextSettings{Duration: 240}
	b.Run("format", func(b *testing.B) {
		for b.Loop() {
			expandableTextSourceSettings(0, "zh-Hans", settings)
		}
	})
	b.Run("cached", func(b *testing.B) {
		demo := expandableTextDemo{Settings: settings}
		demo.source(0, "zh-Hans")
		for b.Loop() {
			demo.source(0, "zh-Hans")
		}
	})
}

func TestExpandableTextCustomizationIsOutsidePreview(t *testing.T) {
	s := New()
	s.Page = expandableTextCatalogEntry(0).Index
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() { s.expandableTextSections(0)[0].Body(c, 720) })
	}, 800, 1000)
	tt.SetLocale("en")
	tt.Frame()
	toggle, ok := tt.Find("Read more")
	if !ok {
		t.Fatal("missing preview disclosure")
	}
	heading, ok := tt.Find(galleryText("en", "documentExample01"))
	if !ok {
		t.Fatal("missing shared customization area")
	}
	control, ok := tt.Find("Transition time")
	if !ok || heading.Y < toggle.Y+toggle.H || control.Y < heading.Y {
		t.Fatalf("settings should follow preview: toggle=%+v heading=%+v slider=%+v", toggle, heading, control)
	}
	if err := tt.Click(galleryText("en", "etNarrow")); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if err := tt.Click("Copy code: Usage"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(tt.Clipboard(), "Duration: 600 * time.Millisecond") || !strings.Contains(tt.Clipboard(), ".Width(320).MaxWidthPercent(100)") {
		t.Fatal("customization did not update copyable code")
	}
	s.Browser.ModuleStageOnly = true
	tt.Frame()
	if _, ok := tt.Find("Transition time"); ok {
		t.Fatal("module stage leaked customization controls")
	}
}

func TestExpandableTextStableIdentityAndContract(t *testing.T) {
	s := New()
	for i, id := range expandableTextIDs {
		e := expandableTextCatalogEntry(i)
		if e.ID != id || expandableTextIndex(id) != i {
			t.Fatal("registered identity differs from preview identity")
		}
		e.Index = 900 + i // Stable IDs, rather than numeric positions, choose the preview.
		tt := ui.NewTester(func(c *ui.Context) { s.browserPreview(c, e) }, 800, 800)
		tt.SetLocale("en")
		tt.Frame()
		if !tt.HasText(galleryText("en", "etBody")) {
			t.Fatal("preview was coupled to numeric page slot")
		}
	}
	if expandableTextIndex("unrelated") != -1 {
		t.Fatal("unknown family ID was claimed")
	}
	sections := s.expandableTextSections(0)
	if len(sections) != 2 || sections[1].ID != "contract" {
		t.Fatal("reading contract did not use shared section mechanism")
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			for _, sec := range sections {
				c.Key(sec.ID)
				sec.Body(c, 760)
			}
		})
	}, 800, 1200)
	tt.SetLocale("en")
	tt.Frame()
	if !tt.HasText(galleryText("en", "etContract")) {
		t.Fatal("detail lost reading contract")
	}
	module := s.moduleSections("基础控件/长文本折叠")
	if len(module) != 3 {
		t.Fatal("module lost density variants")
	}
	mt := ui.NewTester(func(c *ui.Context) { module[0].Body(c, 760) }, 800, 1000)
	mt.SetLocale("en")
	mt.Frame()
	if mt.HasText(galleryText("en", "etContract")) {
		t.Fatal("module leaked detail-only reading contract")
	}
}
