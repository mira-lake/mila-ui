package gallery

import (
	"fmt"
	"image/png"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestUsageMeterGalleryRegistrationAndIndependentState(t *testing.T) {
	for i, id := range usageMeterIDs {
		entry, registered := LookupCatalogID(usageMeterIDs[i])
		if !registered {
			t.Fatal("missing stable catalog ID")
		}
		if entry.ID != id || entry.Legacy || entry.sections == nil || navigationGroup(entry) == pendingGroup {
			t.Fatalf("bad registration: %+v", entry)
		}
		d := usageDemo{}
		source := usageMeterSource(i, &d, "zh-Hans")
		if !strings.Contains(source, "meter.") {
			t.Fatal("missing public usage")
		}
		if a := testing.AllocsPerRun(20, func() { usageMeterSource(i, &d, "zh-Hans") }); a != 0 {
			t.Fatalf("cached source allocated %g", a)
		}
		d.Added = true
		if source == usageMeterSource(i, &d, "zh-Hans") {
			t.Fatal("source did not follow sample values")
		}
	}
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/UsageMeter-02")
	tt := ui.NewTester(s.View, 1280, 1000)
	mustClick(t, tt, usageCopy("zh-Hans", "Add"))
	if !s.UsageMeters.Forms[1].Added || s.UsageMeters.Previews[1].Added || s.UsageMeters.Forms[0].Added {
		t.Fatal("state crossed form/preview boundaries")
	}
	if !tt.HasText("82.0%") {
		t.Fatal("actual meter did not update")
	}
	s.RestoreBrowserLocation("#components/Context-02")
	tt.Frame()
	if !tt.HasText("64.0%") {
		t.Fatal("missing context summary")
	}
	toggle, ok := tt.AccessByRole(ui.RoleDisclosure, "上下文")
	if !ok {
		t.Fatal("missing context disclosure")
	}
	tt.ClickAt(toggle.Bounds.X+toggle.Bounds.W/2, toggle.Bounds.Y+toggle.Bounds.H/2)
	tt.Advance(time.Second)
	if s.UsageMeters.Forms[6].Expanded {
		t.Fatal("actual context disclosure did not close")
	}
	s.RestoreBrowserLocation("#components/ExpandableCard-08")
	tt.Frame()
	s.RestoreBrowserLocation("#components/Context-02")
	tt.Frame()
	if s.UsageMeters.Forms[6].Expanded || !tt.HasText("320.0k / 500.0k") {
		t.Fatal("returning to context reset its local disclosure or lost the larger reading")
	}
	for _, tc := range []struct {
		code  string
		index int
	}{
		{"CapacityBar-02", 10},
		{"ReadingRow-02", 11},
		{"ReadingRow-04", 12},
	} {
		entry, ok := LookupCatalogCode(tc.code)
		if !ok || entry.ID != usageMeterIDs[tc.index] {
			t.Fatalf("missing slim catalog registration for %s", tc.code)
		}
		code := usageMeterSource(tc.index, &usageDemo{}, "zh-Hans")
		if !strings.Contains(code, "meter.CapacityBarCompact") {
			t.Fatalf("%s generated source omitted CapacityBarCompact: %s", tc.code, code)
		}
	}
}

func TestContextUsageReuseLinkPreservesTheSourceDetail(t *testing.T) {
	for _, tc := range []struct {
		locale, disclosure, setting, heading, link, copy string
		width                                            int
		keyboard                                         bool
	}{
		{"zh-Hans", "上下文", "用量统计未知", "复用组件", "带摘要条的卡片 · ExpandableCard-08", "复制代码", 1440, false},
		{"en", "Context", "Usage unknown", "Used components", "Summary Strip Card · ExpandableCard-08", "Copy code", 390, true},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			origin := "#components/Context-02?group=" + url.QueryEscape("AI 组件") + "&q=Context-02"
			s.RestoreBrowserLocation(origin)
			tt := ui.NewTesterWith(s.View, tc.width, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(tc.locale)
			disclosure, ok := tt.AccessByRole(ui.RoleDisclosure, tc.disclosure)
			if !ok {
				t.Fatal("missing original context preview disclosure")
			}
			tt.ClickAt(disclosure.Bounds.X+disclosure.Bounds.W/2, disclosure.Bounds.Y+disclosure.Bounds.H/2)
			preview := &s.UsageMeters.Forms[6]
			if preview.Expanded {
				t.Fatal("expected the original context preview to fold")
			}
			document := s.documentState()
			tt.Scroll(float32(tc.width)/2, 680, 0, 210)
			setting, hasSetting := tt.AccessByRole(ui.RoleCheckBox, tc.setting)
			heading, hasHeading := tt.AccessByRole(ui.RoleHeading, tc.heading)
			link, hasLink := tt.AccessByRole(ui.RoleLink, tc.link)
			code, hasCode := tt.Find(tc.copy)
			if !hasSetting || !hasHeading || !hasLink || !hasCode || !link.Focusable || link.Offscreen ||
				setting.Bounds.Y >= heading.Bounds.Y || heading.Bounds.Y >= link.Bounds.Y || link.Bounds.Y >= code.Y ||
				link.Bounds.X < 0 || link.Bounds.X+link.Bounds.W > float32(tc.width) {
				t.Fatalf("reuse entry must be visible between settings and code: setting=%+v heading=%+v link=%+v code=%+v", setting, heading, link, code)
			}
			if tc.keyboard {
				mustClick(t, tt, tc.setting)
				tt.Key(0, ui.KeyTab)
				if !tt.Focused(tc.link) {
					t.Fatal("Tab from the settings did not reach the reuse link")
				}
			}
			offset := document.Scroll.Y
			if offset <= 0 {
				t.Fatal("test did not establish a scroll position to restore")
			}
			if tc.keyboard {
				tt.Key(0, ui.KeyEnter)
			} else {
				tt.ClickAt(link.Bounds.X+link.Bounds.W/2, link.Bounds.Y+link.Bounds.H/2)
			}
			if got := s.BrowserLocation(); got != "#components/ExpandableCard-08" {
				t.Fatalf("reuse link opened %q", got)
			}
			s.BrowserBack()
			tt.Frame()
			if s.BrowserLocation() != origin || s.documentState() != document || document.Scroll.Y != offset || preview.Expanded || preview.Unknown != tc.keyboard {
				t.Fatalf("back did not restore the original filter, scroll or preview: route %q, scroll %g (want %g), options %+v", s.BrowserLocation(), document.Scroll.Y, offset, preview)
			}
			s.BrowserForward()
			tt.Frame()
			if s.BrowserLocation() != "#components/ExpandableCard-08" {
				t.Fatal("forward lost the linked destination")
			}
			s.RestoreBrowserLocation("#components/module/context")
			tt.Frame()
			if s.Mode != "module" || tt.HasText(tc.heading) {
				t.Fatal("the module stage should show the specimen without the reuse section")
			}
		})
	}
}

func TestBrowserReferenceKeepsMatchingFiltersAndRecordsThePlatformOrigin(t *testing.T) {
	for _, tc := range []struct{ query, destination string }{
		{"Context-02", "#components/ExpandableCard-08"},
		{"ExpandableCard-08", "#components/ExpandableCard-08?q=ExpandableCard-08"},
	} {
		t.Run(tc.query, func(t *testing.T) {
			s := New()
			defer s.Close()
			origin := "#components/Context-02?q=" + tc.query
			s.RestoreBrowserLocation(origin)
			type movement struct {
				fragment string
				replace  bool
			}
			var history []movement
			s.ConfigureBrowserNavigation(func(fragment string, replace bool) {
				history = append(history, movement{fragment, replace})
			}, func(int) {})
			target, _ := LookupCatalogCode("ExpandableCard-08")
			s.browserNavigateReference(target)
			if len(history) != 2 || history[0] != (movement{origin, true}) || history[1] != (movement{tc.destination, false}) {
				t.Fatalf("platform history = %+v, want original detail followed by %q", history, tc.destination)
			}
		})
	}
}

func TestUsageMeterGalleryUnknownAndMeasuredZero(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/UsageMeter-06")
	tt := ui.NewTester(s.View, 390, 980)
	d := &s.UsageMeters.Forms[5]
	control := usageCopy("zh-Hans", "Known")
	for step, known := range []bool{false, true, false} {
		reading, hasRange := tt.AccessByRole(ui.RoleMeter, "")
		unavailable := !known
		if hasRange != known || tt.HasText("用量未知") != unavailable {
			t.Fatalf("known=%t: missing and measured readings are conflated", known)
		}
		code := usageMeterSource(5, d, "zh-Hans")
		if !strings.Contains(code, "Used: 0, Limit: 20") || strings.Contains(code, "Unknown: true") != unavailable {
			t.Fatalf("known=%t: copied usage differs from the live state", known)
		}
		if known && (reading.Now != 0 || reading.Max != 20) {
			t.Fatalf("measured zero lost its native range: %+v", reading)
		}
		if step < 2 {
			mustClick(t, tt, control)
		}
	}
}

func TestCapacityBarGalleryUnavailableClearsObservedText(t *testing.T) {
	for _, tc := range []struct {
		route     string
		reference bool
	}{{"CapacityBar-01", false}, {"CapacityBar-02", true}} {
		t.Run(tc.route, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + tc.route)
			tt := ui.NewTester(s.View, 1280, 1100)
			tt.SetLocale("en")
			label := usageCopy("en", "Storage")
			const amount = "62 / 100 GB"
			checkKnown := func() {
				t.Helper()
				meter, ok := tt.AccessByRole(ui.RoleMeter, label+" · 62.0% · "+amount)
				if !ok || meter.Now != 62 || meter.Max != 100 {
					t.Fatalf("known storage reading = %+v", meter)
				}
			}
			checkKnown()
			mustClick(t, tt, "Observation unavailable")
			if _, ok := tt.AccessByRole(ui.RoleGroup, label+" · —"); !ok {
				stale, _ := tt.AccessByRole(ui.RoleGroup, label+" · — · "+amount)
				t.Fatalf("missing unavailable reading without stale text: %+v", stale)
			}
			if meter, ok := tt.AccessByRole(ui.RoleMeter, ""); ok {
				t.Fatalf("unavailable storage still exposed a native range: %+v", meter)
			}
			mustClick(t, tt, "Copy code")
			code := tt.Clipboard()
			if !strings.Contains(code, "Unknown: true") || strings.Contains(code, amount) ||
				strings.Contains(code, "Reference: &reference") != tc.reference {
				t.Fatalf("copied usage differed from the unavailable reading: %s", code)
			}
			mustClick(t, tt, "Observation unavailable")
			checkKnown()
		})
	}
}

func TestContextUsageGalleryCategoryEstimates(t *testing.T) {
	for _, alternate := range []bool{false, true} {
		d := usageDemo{Added: alternate}
		v, o := usageContext(&d, "en"), usageContextOptions(&d)
		sum := 0.0
		for _, category := range v.Categories {
			sum += category.Value.Amount
		}
		if sum >= v.Used.Amount || !v.CategoriesEstimated || len(v.Categories) != 7 || v.Used.Amount+v.Remaining.Amount != v.Window.Amount || o.Buffer != nil {
			t.Fatal("category estimates must stay below the reported total without changing the reserve")
		}
	}
}

func TestUsageMeterGalleryLayoutsAndEvidence(t *testing.T) {
	dir := os.Getenv("MILA_USAGE_EVIDENCE")
	for _, width := range []int{390, 1280} {
		for _, dark := range []bool{false, true} {
			for i := range usageMeterIDs {
				entry, registered := LookupCatalogID(usageMeterIDs[i])
				if !registered {
					t.Fatal("missing stable catalog ID")
				}
				s := New()
				s.ComponentsOnly = true
				s.Dark = dark
				s.RestoreBrowserLocation("#components/" + entry.Code)
				tt := ui.NewTester(s.View, width, 1000)
				exampleKey := "Example"
				if i >= 7 {
					exampleKey = "ReadingExample"
				}
				if !tt.HasText(entry.Code) || !tt.HasText(usageCopy("zh-Hans", exampleKey)) {
					t.Fatalf("missing detail %s at %d", entry.Code, width)
				}
				if dir != "" && (i == 1 || i == 4 || i == 6) {
					file, err := os.Create(filepath.Join(dir, fmt.Sprintf("%s-%d-%t.png", entry.Code, width, dark)))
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
				}
				s.Close()
			}
		}
	}
}

func TestUsageMeterIdleAndHidden(t *testing.T) {
	for _, route := range []string{"UsageMeter-02", "UsageMeter-05", "Context-02", "module/usage-meter"} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/" + route)
		builds := 0
		tt := ui.NewTester(func(c *ui.Context) { builds++; s.View(c) }, 1280, 1000)
		tt.Advance(time.Second)
		before := builds
		tt.Advance(time.Second)
		if builds != before || tt.FramePending() {
			t.Fatalf("idle %s did not settle", route)
		}
		s.RestoreBrowserLocation("#components/Button-01")
		tt.Frame()
		tt.Advance(time.Second)
		before = builds
		tt.Advance(time.Second)
		if builds != before || tt.FramePending() {
			t.Fatalf("hidden %s did not settle", route)
		}
		s.Close()
	}
}

func TestContextUsagePanelDemoOptionsAndSource(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Context-02")
	tt := ui.NewTester(s.View, 1280, 1100)
	d := &s.UsageMeters.Forms[6]
	code := usageMeterSource(6, d, "zh-Hans")
	if !strings.Contains(code, "ContextUsagePanel") || !strings.Contains(code, "Remaining:") || !strings.Contains(code, "SourceLabel:") || !strings.Contains(code, "CategoriesEstimated: true") || !strings.Contains(code, `Quality: "≈"`) || strings.Contains(code, "Files:") || strings.Contains(code, "Buffer:") {
		t.Fatal("panel snippet omitted provenance or retained unsupported metadata")
	}
	contextPanelEvidence(t, tt, "context-native")
	mustClick(t, tt, usageCopy("zh-Hans", "SwitchSnapshot"))
	if !d.Added || s.UsageMeters.Previews[6].Added || !tt.HasText("92.0%") || code == usageMeterSource(6, d, "zh-Hans") {
		t.Fatal("switching snapshots changed the wrong state or left the reading or example stale")
	}
	contextPanelEvidence(t, tt, "context-alternate")
	mustClick(t, tt, usageCopy("zh-Hans", "UnknownContext"))
	if !tt.HasText("总量未知") || !strings.Contains(usageMeterSource(6, d, "zh-Hans"), "Used: meter.ContextAmount{Known: false") {
		t.Fatal("unknown setting fabricated a known total")
	}
	contextPanelEvidence(t, tt, "context-unknown")
}

func contextPanelEvidence(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("MILA_USAGE_EVIDENCE")
	if dir == "" {
		return
	}
	file, err := os.Create(filepath.Join(dir, name+".png"))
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
}

func TestUsageMeterReadingRowWideLabelWidthAndCapacityBarOverage(t *testing.T) {
	// ReadingRow-01 and ReadingRow-02 give wide English labels enough width to avoid truncation.
	for _, route := range []string{"ReadingRow-01", "ReadingRow-02"} {
		t.Run(route, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.locale = "en"
			s.RestoreBrowserLocation("#components/" + route)
			tt := ui.NewTester(s.View, 1440, 900)
			tt.SetLocale("en")
			tt.Frame()
			label := usageCopy("en", "Storage")
			bounds, ok := tt.Find(label)
			if !ok {
				t.Fatalf("%s: missing label %q", route, label)
			}
			if bounds.W < 104 {
				t.Fatalf("%s: label %q too narrow on 1440px viewport: %+v", route, label, bounds)
			}
		})
	}

	// CapacityBar-01 Consume capacity button cycles through an overage (>100%) reading.
	t.Run("CapacityBar-01-overage", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.locale = "en"
		s.RestoreBrowserLocation("#components/CapacityBar-01")
		tt := ui.NewTester(s.View, 1280, 1100)
		tt.SetLocale("en")
		tt.Frame()
		label := usageCopy("en", "Storage")
		consume := usageCopy("en", "Consume")
		for _, want := range []struct {
			pct  string
			val  float64
			maxV float64
		}{
			{"62.0% · 62 / 100 GB", 62, 100},
			{"78.0% · 78 / 100 GB", 78, 100},
			{"112.0% · 112 / 100 GB", 112, 112},
			{"62.0% · 62 / 100 GB", 62, 100},
		} {
			m, ok := tt.AccessByRole(ui.RoleMeter, label+" · "+want.pct)
			if !ok || m.Now != want.val || m.Max != want.maxV {
				t.Fatalf("meter reading = %+v (ok=%t), want %q now=%g max=%g", m, ok, want.pct, want.val, want.maxV)
			}
			mustClick(t, tt, consume)
		}
	})
}
