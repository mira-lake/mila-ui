package gallery

import (
	"fmt"
	"image/color"
	"strings"
	"testing"
	"time"
	"unicode"
	"unicode/utf16"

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

func TestModuleExpandableTextFrameCadence(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/module/expandable-text")
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		s.View(c)
	}, 1280, 900)
	tt.Advance(time.Second)
	for _, key := range []string{"etMore", "etLess"} {
		mustClick(t, tt, galleryText(s.locale, key))
		if s.ExpandableTexts.Modules[0].Expanded != (key == "etMore") {
			t.Fatalf("%s did not toggle the first module example", key)
		}
		// Count scheduled builds after the input has been delivered.
		start, peak := builds, 0
		for range 48 {
			if !tt.FramePending() {
				break
			}
			before := builds
			tt.Advance(time.Second / 60)
			peak = max(peak, builds-before)
		}
		total, settled := builds-start, builds
		tt.Advance(3 * time.Second)
		t.Logf("%s: %d builds, peak %d, idle %d, pending %v", key, total, peak, builds-settled, tt.FramePending())
		if total < 1 || total > 20 || peak > 2 || builds != settled || tt.FramePending() {
			t.Errorf("%s exceeded the module disclosure frame budget", key)
		}
	}
}

func TestModuleExpandableTextReversalResizeAndContents(t *testing.T) {
	const route = "#components/module/expandable-text"
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation(route)
	tt := ui.NewTester(s.View, 1280, 900)
	tt.Advance(time.Second)
	d := s.activeContentsState()
	collapsed := d.moduleSections[0].height
	mustClick(t, tt, galleryText(s.locale, "etMore"))
	tt.Advance(4 * time.Second / 60)
	if !tt.FramePending() || d.moduleSections[0].height <= collapsed {
		t.Fatal("expected an expanding module section before reversal")
	}
	tt.Key(0, ui.KeySpace)
	tt.Advance(time.Second)
	if s.ExpandableTexts.Modules[0].Expanded || d.moduleSections[0].height != collapsed || tt.FramePending() {
		t.Fatal("reversed section did not settle at its original height")
	}

	mustClick(t, tt, galleryText(s.locale, "etMore"))
	tt.SetSize(390, 600)
	tt.Advance(time.Second)
	if !s.ExpandableTexts.Modules[0].Expanded || d.Width > 390 || tt.FramePending() {
		t.Fatal("expanded section did not settle at the narrower width")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	jump := func(code string) {
		t.Helper()
		entry, _ := LookupCatalogCode(code)
		mustClick(t, tt, galleryText(s.locale, "shellContents"))
		section := sidebarBadge(entry) + " · " + sidebarLabel(s.locale, entry)
		mustClick(t, tt, galleryText(s.locale, "browserContents01", map[string]any{"section": section}))
		tt.Advance(time.Second)
		heading, ok := tt.Find(displayName(s.locale, entry))
		if !ok || heading.Y < 0 || heading.Y+heading.H > 600 || d.Pending != "" ||
			d.Scroll.Y <= 0 || s.Browser.InfoOpen || s.BrowserLocation() != route || tt.FramePending() {
			t.Fatalf("jump to %s left heading=%v, pending=%q, scroll=%g, frame pending=%t", code, heading, d.Pending, d.Scroll.Y, tt.FramePending())
		}
	}
	jump("ExpandableText-02")
	if d.Active != expandableTextIDs[1] {
		t.Fatalf("middle section jump left %q active", d.Active)
	}
	mustClick(t, tt, galleryText(s.locale, "etMore"))
	tt.Advance(2 * time.Second / 60)
	if !s.ExpandableTexts.Modules[1].Expanded || tt.FramePending() {
		t.Fatal("reduced-motion disclosure did not settle after measuring the target")
	}
	jump("ExpandableText-03")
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
	defer s.Close()
	s.ComponentsOnly = true
	entry := expandableTextCatalogEntry(0)
	s.Page = entry.Index
	tt := ui.NewTester(func(c *ui.Context) {
		s.locale = c.Locale()
		detail := s.expandableTextSections(0)
		ui.Column(c).Fill().Children(func() {
			s.renderDocumentDetail(c, detail, 720)
			if !s.Browser.ModuleStageOnly {
				s.renderDocumentFooter(c, entry, detail)
			}
		})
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
	if err := tt.Click(galleryText("en", "codeAction", map[string]any{
		"action":  galleryText("en", "documentCodeCopy"),
		"example": entry.Code + " · Go",
	})); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(tt.Clipboard(), "Duration: 600 * time.Millisecond") ||
		!strings.Contains(tt.Clipboard(), ".MaxWidth(320)") ||
		!strings.Contains(tt.Clipboard(), ".Padding(12, 16)") ||
		!strings.Contains(tt.Clipboard(), ".FillWidth().MaxWidthPercent(100)") {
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
	defer s.Close()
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
	detail := s.expandableTextSections(0)
	if len(detail.Stages) != 1 || detail.Stages[0].ID != "usage" || detail.Code == "" {
		t.Fatalf("expected single typed stage with Go code, got %d stages", len(detail.Stages))
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			s.renderDocumentDetail(c, detail, 760)
		})
	}, 800, 1200)
	tt.SetLocale("en")
	tt.Frame()
	if tt.HasText(galleryText("en", "etContract")) {
		t.Fatal("minimal detail page should not render removed contract prose")
	}
	module := s.moduleSections("内容与集合/长文本折叠")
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

func TestExpandableTextPreviewLineCountAndReadingAlignment(t *testing.T) {
	for _, language := range []string{"en", "zh-Hans"} {
		t.Run(language, func(t *testing.T) {
			var th *ui.Theme
			tt := ui.NewTester(func(c *ui.Context) {
				th = c.Theme()
				ui.Column(c).Fill().Children(func() { renderExpandableText(c, 0) })
			}, 800, 1000)
			tt.SetLocale(language)
			tt.Frame()

			bodyText := galleryText(language, "etBody")
			body, ok := tt.Find(bodyText)
			if !ok {
				t.Fatal("body text missing")
			}
			copyBtn, ok := tt.AccessByRole(ui.RoleButton, galleryText(language, "etCopy"))
			if !ok {
				t.Fatal("copy button missing")
			}
			moreBtn, ok := tt.AccessByRole(ui.RoleButton, galleryText(language, "etMore"))
			if !ok {
				t.Fatal("read more button missing")
			}
			// Body text must have left padding matching the header copy action and footer toggle text.
			if body.X < 16 {
				t.Fatalf("body text flush with card edge: body=%+v", body)
			}
			if diff := body.X - (moreBtn.Bounds.X + 4); diff < -1 || diff > 1 {
				t.Fatalf("body left edge %.1f misaligned with toggle text %.1f", body.X, moreBtn.Bounds.X+4)
			}
			if diff := copyBtn.Bounds.X - moreBtn.Bounds.X; diff < -1 || diff > 1 {
				t.Fatalf("header copy button %.1f misaligned with footer toggle %.1f", copyBtn.Bounds.X, moreBtn.Bounds.X)
			}

			// Measure actual shaped lines at the rendered body width and font,
			// proving the collapsed clip exposes the first 3 non-empty lines and
			// conceals the 4th non-empty line.
			font := ui.Font{Family: th.Font, Size: th.FontSize, Weight: 400, LineHeight: 1.6, Lang: language}
			shaped := ui.ShapeText(bodyText, font, body.W).Lines()
			var nonEmpty []ui.Rect
			offset, row := 0, 0
			hasGlyph := make([]bool, len(shaped))
			for _, r := range bodyText {
				for row < len(shaped) && offset >= shaped[row].End {
					row++
				}
				if row == len(shaped) {
					break
				}
				if offset >= shaped[row].Start && !unicode.IsSpace(r) {
					hasGlyph[row] = true
				}
				offset += utf16.RuneLen(r)
			}
			for i, line := range shaped {
				if hasGlyph[i] {
					nonEmpty = append(nonEmpty, line.Rect)
				}
			}
			if len(nonEmpty) < 4 {
				t.Fatalf("expected at least 4 non-empty shaped lines, got %d (total=%d)", len(nonEmpty), len(shaped))
			}
			visibleClipH := moreBtn.Bounds.Y - body.Y - 4 // minus 4 DIP column gap
			thirdLineBottom := nonEmpty[2].Y + nonEmpty[2].H
			fourthLineTop := nonEmpty[3].Y
			if visibleClipH+0.5 < thirdLineBottom {
				t.Fatalf("collapsed preview height %.2f clips 3rd line bottom %.2f (lines=%+v)", visibleClipH, thirdLineBottom, nonEmpty[:4])
			}
			if visibleClipH > fourthLineTop+0.5 {
				t.Fatalf("collapsed preview height %.2f exposes 4th line top %.2f (lines=%+v)", visibleClipH, fourthLineTop, nonEmpty[:4])
			}
		})
	}
}
