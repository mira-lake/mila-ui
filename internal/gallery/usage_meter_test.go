package gallery

import (
	"bytes"
	"fmt"
	"image/color"
	"image/png"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestUsageMeterGalleryRegistrationAndIndependentState(t *testing.T) {
	checkState := New()
	defer checkState.Close()
	for i, id := range usageMeterIDs {
		entry, registered := lookupCatalogKeyForTest(usageMeterIDs[i])
		if !registered {
			t.Fatal("missing stable catalog ID")
		}
		if entry.key != id || entry.Legacy || entry.sections == nil || navigationGroup(entry) == pendingGroup {
			t.Fatalf("bad registration: %+v", entry)
		}
		wantCode := compiledExample(usageMeterCodes[i])
		if !strings.Contains(wantCode, "meter.") {
			t.Fatal("missing public usage")
		}
		for _, locale := range []string{"zh-Hans", "en"} {
			checkState.locale = locale
			detail := checkState.usageMeterDetail(i)
			if detail.BuildCode != nil || detail.resolveCode() != wantCode {
				t.Fatalf("%s expected static compiled example in %s: dynamic=%v", usageMeterCodes[i], locale, detail.BuildCode != nil)
			}
		}
	}
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/UsageMeter-02")
	tt := newGalleryTester(t, s.View, 1280, 1000)
	higher := usageCopy("zh-Hans", "HigherUsage")
	mustClick(t, tt, higher)
	if !s.UsageMeters.Forms[1].Added.Peek() || (s.UsageMeters.Previews[1].Added != nil && s.UsageMeters.Previews[1].Added.Peek()) || (s.UsageMeters.Forms[0].Added != nil && s.UsageMeters.Forms[0].Added.Peek()) {
		t.Fatal("state crossed form/preview boundaries")
	}
	if mode, ok := tt.AccessByRole(ui.RoleCheckBox, higher); !ok || !mode.Checked || !tt.HasText("82.0%") {
		t.Fatalf("higher usage not reflected in control and meter: %+v", mode)
	}
	s.RestoreBrowserLocation("#components/ContextMeter-02")
	tt.Frame()
	if !tt.HasText("64.0%") {
		t.Fatal("missing context summary")
	}
	toggle, ok := tt.AccessByRole(ui.RoleDisclosure, "上下文")
	if !ok {
		t.Fatal("missing context disclosure")
	}
	tt.ClickAt(ui.Point{X: toggle.Bounds.X + toggle.Bounds.W/2, Y: toggle.Bounds.Y + toggle.Bounds.H/2})
	tt.Advance(time.Second)
	if s.UsageMeters.Forms[6].Expanded.Peek() {
		t.Fatal("actual context disclosure did not close")
	}
	s.RestoreBrowserLocation("#components/ExpandableCard-08")
	tt.Frame()
	s.RestoreBrowserLocation("#components/ContextMeter-02")
	tt.Frame()
	if s.UsageMeters.Forms[6].Expanded.Peek() || !tt.HasText("320.0k / 500.0k") {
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
		if !ok || entry.key != usageMeterIDs[tc.index] {
			t.Fatalf("missing slim catalog registration for %s", tc.code)
		}
		code := compiledExample(tc.code)
		if !strings.Contains(code, "meter.CapacityBarCompact") {
			t.Fatalf("%s compiled source omitted CapacityBarCompact: %s", tc.code, code)
		}
	}
}

func TestContextUsageReuseLinkPreservesTheSourceDetail(t *testing.T) {
	for _, tc := range []struct {
		locale, disclosure, setting, heading, link, copy string
		width                                            int
		keyboard                                         bool
	}{
		{"zh-Hans", "上下文", "用量统计未知", "复用组件", "带摘要条的卡片 · ExpandableCard-08", "复制", 1440, false},
		{"en", "Context", "Usage unknown", "Used components", "Summary Strip Card · ExpandableCard-08", "Copy", 390, true},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			origin := "#components/ContextMeter-02?group=" + url.QueryEscape("AI 观测与装配") + "&q=ContextMeter-02"
			s.RestoreBrowserLocation(origin)
			tt := newGalleryTester(t, s.View, float32(tc.width), 540, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(tc.locale)
			disclosure, ok := tt.AccessByRole(ui.RoleDisclosure, tc.disclosure)
			if !ok {
				t.Fatal("missing original context preview disclosure")
			}
			tt.ClickAt(ui.Point{X: disclosure.Bounds.X + disclosure.Bounds.W/2, Y: disclosure.Bounds.Y + disclosure.Bounds.H/2})
			preview := &s.UsageMeters.Forms[6]
			if preview.Expanded.Peek() {
				t.Fatal("expected the original context preview to fold")
			}
			document := s.documentState()
			tt.Scroll(ui.Point{X: float32(tc.width) / 2, Y: 420}, 0, 210)
			setting, hasSetting := tt.AccessByRole(ui.RoleCheckBox, tc.setting)
			code, hasCode := tt.Find(tc.copy)
			if !hasSetting || !hasCode || setting.Bounds.Y >= code.Y {
				t.Fatalf("settings must remain above footer code row: setting=%+v code=%+v", setting, code)
			}
			if _, hasHeading := tt.AccessByRole(ui.RoleHeading, tc.heading); hasHeading {
				t.Fatalf("minimal detail page should not render removed reuse section %q", tc.heading)
			}
			if _, hasLink := tt.AccessByRole(ui.RoleLink, tc.link); hasLink {
				t.Fatalf("minimal detail page should not render removed reuse link %q", tc.link)
			}
			offset := document.Scroll.Y()
			if offset <= 0 {
				t.Fatal("test did not establish a scroll position to restore")
			}
			targetEntry, _ := LookupCatalogCode("ExpandableCard-08")
			s.browserNavigate(targetEntry.Code, "")
			tt.Frame()
			if got := s.BrowserLocation(); !strings.HasPrefix(got, "#components/ExpandableCard-08") {
				t.Fatalf("navigation opened %q", got)
			}
			s.BrowserBack()
			tt.Frame()
			if s.BrowserLocation() != origin || s.documentState() != document || document.Scroll.Y() != offset || preview.Expanded.Peek() {
				t.Fatalf("back did not restore the original filter, scroll or preview: route %q, scroll %g (want %g), options %+v", s.BrowserLocation(), document.Scroll.Y(), offset, preview)
			}
			s.BrowserForward()
			tt.Frame()
			if !strings.HasPrefix(s.BrowserLocation(), "#components/ExpandableCard-08") {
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
		{"ContextMeter-02", "#components/ExpandableCard-08"},
		{"ExpandableCard-08", "#components/ExpandableCard-08?q=ExpandableCard-08"},
	} {
		t.Run(tc.query, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			origin := "#components/ContextMeter-02?q=" + tc.query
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
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/UsageMeter-06")
	tt := newGalleryTester(t, s.View, 390, 980)
	wantCode := compiledExample("UsageMeter-06")
	control := usageCopy("zh-Hans", "Known")
	for step, known := range []bool{false, true, false} {
		reading, hasRange := tt.AccessByRole(ui.RoleMeter, "")
		unavailable := !known
		if hasRange != known || tt.HasText("用量未知") != unavailable {
			t.Fatalf("known=%t: missing and measured readings are conflated", known)
		}
		detail := s.usageMeterDetail(5)
		if detail.BuildCode != nil || detail.resolveCode() != wantCode || !strings.Contains(wantCode, "meter.UsageMeter(0, 20,") || !strings.Contains(wantCode, "Unknown: prop.True") {
			t.Fatalf("known=%t: UsageMeter-06 compiled snippet mismatch:\n%s", known, detail.resolveCode())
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
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + tc.route)
			tt := newGalleryTester(t, s.View, 1280, 1100)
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
			mustClick(t, tt, "Copy: "+tc.route+" · Go")
			code := tt.Clipboard()
			wantCode := compiledExample(tc.route)
			if code != wantCode || strings.Contains(code, "Reference: func() *float64 { return &reference }") != tc.reference {
				t.Fatalf("copied usage differed from compiled example: %s", code)
			}
			mustClick(t, tt, "Observation unavailable")
			checkKnown()
		})
	}
}

func TestContextUsageGalleryExactBudgetAlignment(t *testing.T) {
	for _, alternate := range []bool{false, true} {
		d := usageDemo{}
		d.init()
		d.Added.Set(alternate)
		v := usageContext(&d, "en")
		sum := 0.0
		for _, category := range v.Categories {
			sum += category.Value.Amount
			if category.Value.Quality != "" {
				t.Fatalf("category %q unexpectedly marked estimated (%q)", category.ID, category.Value.Quality)
			}
		}
		if sum != v.Used.Amount || v.CategoriesEstimated || len(v.Categories) != 7 ||
			v.Buffer == nil || !v.Buffer.Known || v.Buffer.Amount != usageContextBuffer ||
			v.Used.Amount+v.Remaining.Amount+v.Buffer.Amount != v.Window.Amount {
			t.Fatalf("context budget misaligned: sum=%g used=%g rem=%g buf=%+v win=%g est=%v",
				sum, v.Used.Amount, v.Remaining.Amount, v.Buffer, v.Window.Amount, v.CategoriesEstimated)
		}
	}
}

func TestUsageMeterGalleryLayoutsAndEvidence(t *testing.T) {
	dir := os.Getenv("MILA_USAGE_EVIDENCE")
	for _, width := range []int{390, 1280} {
		for _, dark := range []bool{false, true} {
			for i := range usageMeterIDs {
				entry, registered := lookupCatalogKeyForTest(usageMeterIDs[i])
				if !registered {
					t.Fatal("missing stable catalog ID")
				}
				s := New()
				s.ComponentsOnly = true
				s.Dark = dark
				s.RestoreBrowserLocation("#components/" + entry.Code)
				tt := newGalleryTester(t, s.View, float32(width), 1000)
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
				tt.Close()
				s.Close()
			}
		}
	}
}

func TestUsageMeterIdleAndHidden(t *testing.T) {
	for _, route := range []string{"UsageMeter-02", "UsageMeter-05", "ContextMeter-02", "module/usage-meter"} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/" + route)
		builds := 0
		tt := newGalleryTester(t, func() { builds++; s.View() }, 1280, 1000)
		tt.Advance(time.Second)
		before := builds
		tt.Advance(time.Second)
		if builds != before || galleryPending(tt) {
			t.Fatalf("idle %s did not settle", route)
		}
		s.RestoreBrowserLocation("#components/Button-01")
		tt.Frame()
		tt.Advance(time.Second)
		before = builds
		tt.Advance(time.Second)
		if builds != before || galleryPending(tt) {
			t.Fatalf("hidden %s did not settle", route)
		}
		tt.Close()
		s.Close()
	}
}

func TestContextUsagePanelDemoOptionsAndSource(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ContextMeter-02")
	tt := newGalleryTester(t, s.View, 1280, 1100)
	d := &s.UsageMeters.Forms[6]
	detail := s.usageMeterDetail(6)
	wantCode := compiledExample("ContextMeter-02")
	if detail.BuildCode != nil || detail.resolveCode() != wantCode {
		t.Fatalf("ContextMeter-02 expected static compiled example, dynamic=%v", detail.BuildCode != nil)
	}
	if !strings.Contains(wantCode, "contextmeter.ContextUsage(") || !strings.Contains(wantCode, "Remaining:") || !strings.Contains(wantCode, "SourceLabel:") || !strings.Contains(wantCode, "&buffer") || strings.Contains(wantCode, "CategoriesEstimated") || strings.Contains(wantCode, `Quality: "≈"`) || strings.Contains(wantCode, "Files:") {
		t.Fatalf("panel snippet omitted provenance/buffer or retained estimate metadata:\n%s", wantCode)
	}
	contextPanelEvidence(t, tt, "context-native")
	mustClick(t, tt, usageCopy("zh-Hans", "SwitchSnapshot"))
	if !d.Added.Peek() || (s.UsageMeters.Previews[6].Added != nil && s.UsageMeters.Previews[6].Added.Peek()) || !tt.HasText("92.0%") {
		t.Fatal("switching snapshots changed the wrong state or left the reading stale")
	}
	contextPanelEvidence(t, tt, "context-alternate")
	mustClick(t, tt, usageCopy("zh-Hans", "UnknownContext"))
	if !tt.HasText("总量未知") {
		t.Fatal("unknown setting fabricated a known total")
	}
	if got := s.usageMeterDetail(6).resolveCode(); got != wantCode {
		t.Fatal("ContextMeter-02 compiled snippet drifted across settings")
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
	// ReadingRow-01 and ReadingRow-02 give wide English labels enough width to avoid truncation,
	// keep narrow viewports compact, and match their copied source.
	for _, tc := range []struct {
		route    string
		index    int
		fontSize float32
	}{
		{"ReadingRow-01", 8, theme.TokensFor(nil).Typography.Body},
		{"ReadingRow-02", 11, theme.TokensFor(nil).Typography.Caption},
	} {
		t.Run(tc.route, func(t *testing.T) {
			label := usageCopy("en", "Storage")

			// Wide desktop viewport (1440px): label column fits measured text without truncation.
			sWide := New()
			t.Cleanup(sWide.Close)
			sWide.ComponentsOnly = true
			sWide.locale = "en"
			sWide.RestoreBrowserLocation("#components/" + tc.route)
			var fontFamily string
			ttWide := newGalleryTester(t, func() {
				c := ui.Current()
				fontFamily = ui.Untrack(c.Theme).Font
				sWide.View()
			}, 1440, 900)
			ttWide.SetLocale("en")
			ttWide.Frame()

			wantW := ui.ShapeText(label, style.Of(style.Font(fontFamily), style.FontSize(tc.fontSize), style.FontWeight(400)), 0).Width
			wideBounds, ok := ttWide.Find(label)
			if !ok {
				t.Fatalf("%s: missing label %q on wide viewport", tc.route, label)
			}
			if wideBounds.W+0.5 < wantW {
				t.Fatalf("%s: label %q truncated on 1440px viewport: renderedW=%.2f < measuredW=%.2f", tc.route, label, wideBounds.W, wantW)
			}
			code := compiledExample(tc.route)
			if !strings.Contains(code, "LabelWidth:") {
				t.Fatalf("%s: compiled example missing LabelWidth:\n%s", tc.route, code)
			}

			// Narrow 390px viewport uses the compact default column width (<= 96 DIP).
			sNarrow := New()
			t.Cleanup(sNarrow.Close)
			sNarrow.ComponentsOnly = true
			sNarrow.locale = "en"
			sNarrow.RestoreBrowserLocation("#components/" + tc.route)
			ttNarrow := newGalleryTester(t, sNarrow.View, 390, 900)
			ttNarrow.SetLocale("en")
			ttNarrow.Frame()
			narrowBounds, ok := ttNarrow.Find(label)
			if !ok {
				t.Fatalf("%s: missing label %q on 390px viewport", tc.route, label)
			}
			if narrowBounds.W > 96.5 {
				t.Fatalf("%s: narrow 390px viewport kept wide label column: %+v", tc.route, narrowBounds)
			}
		})
	}

	// The next reading button cycles through an overage (>100%) reading
	// whose painted fill clamps strictly to the track's right boundary.
	t.Run("CapacityBar-01-overage", func(t *testing.T) {
		s := New()
		t.Cleanup(s.Close)
		s.ComponentsOnly = true
		s.locale = "en"
		s.RestoreBrowserLocation("#components/CapacityBar-01")
		tt := newGalleryTester(t, s.View, 1280, 1100)
		tt.SetLocale("en")
		tt.Frame()
		label := usageCopy("en", "Storage")
		next := usageCopy("en", "NextReading")
		if _, ok := tt.AccessByRole(ui.RoleButton, next); !ok {
			t.Fatalf("missing action button %q", next)
		}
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
			if want.val > 100 {
				img := tt.Image()
				midY := int(m.Bounds.Y + m.Bounds.H/2)
				insideRight := img.RGBAAt(int(m.Bounds.X+m.Bounds.W-3), midY)
				outsideBg := img.RGBAAt(int(m.Bounds.X+m.Bounds.W+12), midY)
				if insideRight == outsideBg {
					t.Fatalf("112%% capacity bar did not paint full track to right edge: inside=%v bg=%v bounds=%+v", insideRight, outsideBg, m.Bounds)
				}
				for _, dx := range []int{2, 6} {
					if px := img.RGBAAt(int(m.Bounds.X+m.Bounds.W)+dx, midY); px != outsideBg {
						t.Fatalf("112%% capacity bar fill overflowed %d DIP past track right edge: px=%v bg=%v bounds=%+v", dx, px, outsideBg, m.Bounds)
					}
				}
			}
			mustClick(t, tt, next)
		}
	})
}

func TestUsageMeterMountedSamplesAndSource(t *testing.T) {
	for i, id := range usageMeterIDs {
		t.Run(id, func(t *testing.T) {
			var d usageDemo
			tt := newGalleryTester(t, func() { renderUsageMeterAtWidth(i, &d, 660) }, 660, 740, ui.TesterOptions{ReduceMotion: true})
			tt.SetLocale("en")
			snippet := compiledExample(usageMeterCodes[i])
			if strings.Contains(snippet, "&reference") && !strings.Contains(snippet, "var reference float64") {
				t.Fatal("an integer-valued reference needs an explicit floating-point type")
			}
			switch {
			case i == 5:
				d.Known.Set(true)
				tt.Frame()
				reading, ok := tt.AccessByRole(ui.RoleMeter, "")
				if !ok || reading.Now != 0 || reading.Max != 20 {
					t.Fatalf("missing known zero: %+v", reading)
				}
			case i == 6:
				d.Added.Set(true)
				tt.Frame()
				if !tt.HasText("92.0%") {
					t.Fatalf("stale context summary: %v", tt.Texts())
				}
				d.Expanded.Set(false)
				tt.Frame()
				if d.Expanded.Peek() {
					t.Fatal("collapse did not update expanded state")
				}
			case id == "capacity-projection", id == "reading-reset", id == "reading-stacked":
				d.Added.Set(true)
				tt.Frame()
				want, constant := "81 GB", "Projected 78 GB"
				if id == "reading-reset" || id == "reading-stacked" {
					want, constant = "19%", "Resets in 2h"
				}
				if !tt.HasText(want) || !tt.HasText(constant) {
					t.Fatalf("missing %q or %q: %v", want, constant, tt.Texts())
				}
				d.Unknown.Set(true)
				tt.Frame()
				if _, ok := tt.AccessByRole(ui.RoleMeter, ""); ok || tt.HasText(want) || !tt.HasText(constant) {
					t.Fatalf("unknown observation lost independent data or kept its value: %v", tt.Texts())
				}
			case id == "bar-strip":
				d.Added.Set(true)
				tt.Frame()
				if !tt.HasText("31.4×") {
					t.Fatalf("bar strip did not reflect updated value: %v", tt.Texts())
				}
				d.Unknown.Set(true)
				tt.Frame()
				if !tt.HasText("—") {
					t.Fatalf("bar strip did not show em dash for unknown bucket: %v", tt.Texts())
				}
			case capacityReadingBaseKind(i) == 7:
				d.Step.Set(2)
				tt.Frame()
				if m, ok := tt.AccessByRole(ui.RoleMeter, ""); !ok || !strings.Contains(m.Name, "112 / 100 GB") {
					t.Fatalf("missing overage: ok=%v meter=%+v", ok, m)
				}
				d.Unknown.Set(true)
				tt.Frame()
				if _, ok := tt.AccessByRole(ui.RoleMeter, ""); ok {
					t.Fatal("unavailable observation retained an old range")
				}
			case i >= 7:
				d.Added.Set(true)
				tt.Frame()
				want := "78 / 100 GB"
				if capacityReadingBaseKind(i) == 9 {
					want = "1.8%"
				}
				if !tt.HasText(want) {
					t.Fatalf("stale reading %q: %v", want, tt.Texts())
				}
				tt.Resize(320, 740)
				if d.labelWidth.Peek() != 0 {
					t.Fatalf("narrow row retained wide label width %v", d.labelWidth.Peek())
				}
			default:
				d.Added.Set(true)
				tt.Frame()
				r, ok := tt.AccessByRole(ui.RoleMeter, "")
				if !ok || r.Now != usageOptions(i, &d, "en").Used {
					t.Fatalf("stale reading: %+v", r)
				}
			}
		})
	}
}

func TestContextUsageSnapshotSwitchKeepsProvenanceAndControlsStationary(t *testing.T) {
	if err := galleryfont.Register(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		locale, disclosure, switchLabel, unknownLabel, meta0900, meta0915 string
	}{
		{
			"en", "Context", "Switch usage snapshot", "Usage unknown",
			"Editor · Captured request · 2025-01-01 09:00 UTC · Request trace",
			"Editor · Captured request · 2025-01-01 09:15 UTC · Request trace",
		},
		{
			"zh-Hans", "上下文", "切换用量快照", "用量统计未知",
			"Editor · 已保存请求 · 2025-01-01 09:00 UTC · 请求追踪",
			"Editor · 已保存请求 · 2025-01-01 09:15 UTC · 请求追踪",
		},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.locale = tc.locale
			s.ConfigureTypeface(galleryfont.Family)
			s.RestoreBrowserLocation("#components/ContextMeter-02")
			tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{ReduceMotion: true})
			tt.SetLocale(tc.locale)
			tt.Frame()

			d := &s.UsageMeters.Forms[6]
			checkCycle := func(stateName string) {
				t.Helper()
				meta0, okM0 := tt.Find(tc.meta0900)
				sw0, okS0 := tt.AccessByRole(ui.RoleToggleButton, tc.switchLabel)
				unk0, okU0 := tt.AccessByRole(ui.RoleCheckBox, tc.unknownLabel)
				if !okM0 || !okS0 || !okU0 {
					t.Fatalf("%s 09:00 missing controls: meta=%v switch=%v unknown=%v", stateName, okM0, okS0, okU0)
				}
				mustClick(t, tt, tc.switchLabel)
				meta1, okM1 := tt.Find(tc.meta0915)
				sw1, _ := tt.AccessByRole(ui.RoleToggleButton, tc.switchLabel)
				unk1, _ := tt.AccessByRole(ui.RoleCheckBox, tc.unknownLabel)
				if !okM1 || meta1 != meta0 || sw1.Bounds != sw0.Bounds || unk1.Bounds != unk0.Bounds {
					t.Fatalf("%s 09:00->09:15 shifted layout: meta %+v->%+v switch %+v->%+v unknown %+v->%+v",
						stateName, meta0, meta1, sw0.Bounds, sw1.Bounds, unk0.Bounds, unk1.Bounds)
				}
				inPlace := ui.Point{X: unk0.Bounds.X + 20, Y: unk0.Bounds.Y + unk0.Bounds.H/2}
				tt.ClickAt(inPlace)
				tt.Frame()
				if !d.Unknown.Peek() {
					t.Fatalf("%s in-place click at %+v missed %q after switching to 09:15", stateName, inPlace, tc.unknownLabel)
				}
				mustClick(t, tt, tc.unknownLabel)
				mustClick(t, tt, tc.switchLabel)
				meta2, okM2 := tt.Find(tc.meta0900)
				sw2, _ := tt.AccessByRole(ui.RoleToggleButton, tc.switchLabel)
				unk2, _ := tt.AccessByRole(ui.RoleCheckBox, tc.unknownLabel)
				if !okM2 || meta2 != meta0 || sw2.Bounds != sw0.Bounds || unk2.Bounds != unk0.Bounds {
					t.Fatalf("%s 09:15->09:00 did not restore bounds: meta %+v->%+v switch %+v->%+v unknown %+v->%+v",
						stateName, meta0, meta2, sw0.Bounds, sw2.Bounds, unk0.Bounds, unk2.Bounds)
				}
			}

			checkCycle("expanded")
			disc, ok := tt.AccessByRole(ui.RoleDisclosure, tc.disclosure)
			if !ok {
				t.Fatalf("missing disclosure %q", tc.disclosure)
			}
			tt.ClickAt(ui.Point{X: disc.Bounds.X + disc.Bounds.W/2, Y: disc.Bounds.Y + disc.Bounds.H/2})
			tt.Frame()
			if d.Expanded.Peek() {
				t.Fatal("failed to collapse context breakdown")
			}
			checkCycle("collapsed")
		})
	}
}

func TestUsageMeter06UnknownToggleKeepsTitleTopAligned(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		for _, width := range []float32{390, 1280} {
			t.Run(fmt.Sprintf("%s/w=%.0f", locale, width), func(t *testing.T) {
				s := New()
				t.Cleanup(s.Close)
				s.ComponentsOnly = true
				s.locale = locale
				s.RestoreBrowserLocation("#components/UsageMeter-06")
				tt := newGalleryTester(t, s.View, width, 900, ui.TesterOptions{ReduceMotion: true})
				tt.SetLocale(locale)
				tt.Frame()

				storage := usageCopy(locale, "Storage")
				toggle := usageCopy(locale, "Known")
				titleBefore, ok := tt.Find(storage)
				if !ok {
					t.Fatalf("missing title %q before toggle", storage)
				}
				toggleBefore, ok := tt.Find(toggle)
				if !ok {
					t.Fatalf("missing setting %q before toggle", toggle)
				}

				mustClick(t, tt, toggle)
				titleAfter, ok := tt.Find(storage)
				if !ok {
					t.Fatalf("missing title %q after toggle", storage)
				}
				toggleAfter, ok := tt.Find(toggle)
				if !ok {
					t.Fatalf("missing setting %q after toggle", toggle)
				}
				wantRem := "20.0 GB remaining"
				if locale == "zh-Hans" {
					wantRem = "剩余 20.0 GB"
				}
				if !tt.HasText(wantRem) {
					t.Fatalf("known zero missing remaining line %q: %v", wantRem, tt.Texts())
				}
				if math.Abs(float64(titleAfter.Y-titleBefore.Y)) > 0.5 {
					t.Fatalf("UsageMeter-06 title shifted vertically on toggle: before=%.2f after=%.2f", titleBefore.Y, titleAfter.Y)
				}
				if math.Abs(float64(toggleAfter.Y-toggleBefore.Y)) > 0.5 {
					t.Fatalf("UsageMeter-06 settings shifted vertically on toggle: before=%.2f after=%.2f", toggleBefore.Y, toggleAfter.Y)
				}

				mustClick(t, tt, toggle)
				titleBack, ok := tt.Find(storage)
				if !ok || math.Abs(float64(titleBack.Y-titleBefore.Y)) > 0.5 {
					t.Fatalf("UsageMeter-06 title did not stay pinned on return to unknown: before=%.2f back=%.2f ok=%v", titleBefore.Y, titleBack.Y, ok)
				}
			})
		}
	}
}

func TestCapacityBar02LabelsReferenceMarkNearBar(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.locale = locale
			s.RestoreBrowserLocation("#components/CapacityBar-02")
			tt := newGalleryTester(t, s.View, 1280, 900, ui.TesterOptions{ReduceMotion: true})
			tt.SetLocale(locale)
			tt.Frame()

			meterNode, ok := tt.AccessByRole(ui.RoleMeter, "")
			if !ok {
				t.Fatal("missing CapacityBar-02 meter node")
			}
			targetLabel := galleryText(locale, "barTarget")
			refBounds, ok := tt.Find(targetLabel)
			if !ok {
				t.Fatalf("CapacityBar-02 missing reference label %q: texts=%v", targetLabel, tt.Texts())
			}
			barBottom := meterNode.Bounds.Y + meterNode.Bounds.H
			if refBounds.Y < barBottom-1 || refBounds.Y-barBottom > 16 {
				t.Fatalf("CapacityBar-02 reference label not placed near bar: bar=%+v label=%+v", meterNode.Bounds, refBounds)
			}
			barCenter := meterNode.Bounds.X + meterNode.Bounds.W/2
			refCenter := refBounds.X + refBounds.W/2
			if math.Abs(float64(refCenter-barCenter)) > 2 {
				t.Fatalf("CapacityBar-02 reference label not centered under 50%% mark: barCenter=%.2f refCenter=%.2f", barCenter, refCenter)
			}

			mustClick(t, tt, usageCopy(locale, "ReadingUnknown"))
			if !tt.HasText(targetLabel) {
				t.Fatalf("CapacityBar-02 lost reference label %q in unknown state", targetLabel)
			}
		})
	}
}

func TestReadingRowCycleMeterWeeklyDualReadingNarrowFallbackAndMarkAlignment(t *testing.T) {
	for _, tc := range []struct {
		code  string
		index int
	}{
		{"ReadingRow-03", 9},
		{"ReadingRow-04", 12},
	} {
		for _, locale := range []string{"en", "zh-Hans"} {
			t.Run(tc.code+"/"+locale, func(t *testing.T) {
				wantUsedInit := "95.8% used"
				wantLeftInit := "4.2% left"
				wantUsedConsumed := "98.2% used"
				wantLeftConsumed := "1.8% left"
				if locale == "zh-Hans" {
					wantUsedInit = "已用 95.8%"
					wantLeftInit = "剩余 4.2%"
					wantUsedConsumed = "已用 98.2%"
					wantLeftConsumed = "剩余 1.8%"
				}

				s := New()
				t.Cleanup(s.Close)
				s.ComponentsOnly = true
				s.locale = locale
				s.RestoreBrowserLocation("#components/" + tc.code)
				tt := newGalleryTester(t, s.View, 1280, 900, ui.TesterOptions{Preferences: ui.Preferences{AlwaysShowScrollbars: true}})
				tt.SetLocale(locale)
				tt.Frame()

				// Primary row retains its original single remaining reading.
				if !tt.HasText("61%") {
					t.Fatalf("Primary row lost 61%% reading: %v", tt.Texts())
				}
				// Weekly row shows both used and remaining side by side when wide.
				usedBounds, okUsed := tt.Find(wantUsedInit + " ·")
				leftBounds, okLeft := tt.Find(wantLeftInit)
				if !okUsed || !okLeft {
					t.Fatalf("wide %s missing dual weekly reading (%q=%v, %q=%v): texts=%v", tc.code, wantUsedInit+" ·", okUsed, wantLeftInit, okLeft, tt.Texts())
				}
				if usedBounds.X+usedBounds.W >= leftBounds.X {
					t.Fatalf("weekly used and left phrases overlapped: used=%+v left=%+v", usedBounds, leftBounds)
				}
				if galleryPending(tt) {
					t.Fatalf("wide %s did not settle after initial layout", tc.code)
				}

				// Cycle detail aligns near the 30% mark without colliding with Meta.
				weeklyMeterName := usageCopy(locale, "Weekly") + " · 95.8% · " + usageCopy(locale, "CycleMeaning")
				weeklyBar, ok := tt.AccessByRole(ui.RoleMeter, weeklyMeterName)
				if !ok {
					t.Fatalf("missing Weekly meter node %q in %s", weeklyMeterName, tc.code)
				}
				detailText := usageCopy(locale, "CycleElapsed")
				metaText := usageCopy(locale, "CycleReset")
				detailBounds, okDetail := tt.Find(detailText)
				metaBounds, okMeta := tt.Find(metaText)
				if !okDetail || !okMeta {
					t.Fatalf("missing cycle footer (%q=%v, %q=%v)", detailText, okDetail, metaText, okMeta)
				}
				markX := weeklyBar.Bounds.X + weeklyBar.Bounds.W*0.30
				if math.Abs(float64(detailBounds.X-markX)) > 2 {
					t.Fatalf("cycle detail not aligned near 30%% mark: detailX=%.2f markX=%.2f bar=%+v", detailBounds.X, markX, weeklyBar.Bounds)
				}
				if detailBounds.X+detailBounds.W >= metaBounds.X {
					t.Fatalf("cycle detail collided with meta: detail=%+v meta=%+v", detailBounds, metaBounds)
				}

				track := func() []byte {
					r := weeklyBar.Bounds
					return galleryRegionPixels(tt, int(r.X), int(r.Y), int(r.X+r.W), int(r.Y+r.H))
				}
				before := track()
				// Higher usage updates both values and preserves the fill transition.
				higher := usageCopy(locale, "HigherUsage")
				mustClick(t, tt, higher)
				mode, ok := tt.AccessByRole(ui.RoleCheckBox, higher)
				if !ok || !mode.Checked || !tt.HasText(wantUsedConsumed) || !tt.HasText(wantLeftConsumed) {
					t.Fatalf("higher usage mode = %+v, weekly readings = %v", mode, tt.Texts())
				}
				tt.Advance(80 * time.Millisecond)
				middle := track()
				tt.Advance(400 * time.Millisecond)
				after := track()
				if bytes.Equal(before, middle) || bytes.Equal(middle, after) || bytes.Equal(before, after) {
					t.Fatalf("weekly track did not interpolate on %s", tc.code)
				}

				// Unavailable hides stale used/remaining percentages while keeping cycle metadata.
				mustClick(t, tt, usageCopy(locale, "ReadingUnknown"))
				if tt.HasText(wantUsedConsumed) || tt.HasText(wantLeftConsumed) {
					t.Fatalf("unknown state leaked stale weekly percentages: texts=%v", tt.Texts())
				}
				if !tt.HasText(detailText) || !tt.HasText(metaText) {
					t.Fatalf("unknown state hid cycle detail/meta: texts=%v", tt.Texts())
				}
				mustClick(t, tt, usageCopy(locale, "ReadingUnknown"))
				if !tt.HasText(wantUsedConsumed) || !tt.HasText(wantLeftConsumed) {
					t.Fatalf("restoring observations lost higher usage: %v", tt.Texts())
				}
				mustClick(t, tt, higher)
				if !tt.HasText(wantUsedInit) || !tt.HasText(wantLeftInit) {
					t.Fatalf("clearing higher usage did not restore both readings: %v", tt.Texts())
				}

				// Narrow container prioritizes the complete remaining phrase and prevents footer overlap.
				var narrowDemo usageDemo
				var fontFamily string
				ttNarrow := newGalleryTester(t, func() {
					c := ui.Current()
					fontFamily = ui.Untrack(c.Theme).Font
					renderUsageMeterAtWidth(tc.index, &narrowDemo, 210)
				}, 210, 260, ui.TesterOptions{ReduceMotion: true})
				ttNarrow.SetLocale(locale)
				ttNarrow.Frame()
				ttNarrow.Frame()

				if ttNarrow.HasText(wantUsedInit) {
					t.Fatalf("narrow %s kept used phrase instead of prioritizing remaining: texts=%v", tc.code, ttNarrow.Texts())
				}
				narrowLeft, ok := ttNarrow.Find(wantLeftInit)
				if !ok {
					t.Fatalf("narrow %s missing remaining phrase %q: texts=%v", tc.code, wantLeftInit, ttNarrow.Texts())
				}
				valFontSize := readingRowLabelFontSize(tc.index, theme.TokensFor(nil).Typography)
				wantLeftW := ui.ShapeText(wantLeftInit, style.Of(style.Font(fontFamily), style.FontSize(valFontSize), style.FontWeight(style.Semibold), style.FontFeatures("tnum")), 0).Width
				if narrowLeft.W+0.5 < wantLeftW {
					t.Fatalf("narrow %s truncated remaining phrase %q: renderedW=%.2f < measuredW=%.2f", tc.code, wantLeftInit, narrowLeft.W, wantLeftW)
				}
				narrowDetail, okD := ttNarrow.Find(detailText)
				narrowMeta, okM := ttNarrow.Find(metaText)
				if !okD || !okM || narrowDetail.X+narrowDetail.W > narrowMeta.X+0.5 {
					t.Fatalf("narrow %s footer overlapped or missing: detail=%+v(%v) meta=%+v(%v)", tc.code, narrowDetail, okD, narrowMeta, okM)
				}
			})
		}
	}

}

func TestCapacityBar01ShowsAlwaysVisibleReadingAtRest(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.locale = locale
			s.RestoreBrowserLocation("#components/CapacityBar-01")
			tt := newGalleryTester(t, s.View, 1280, 900, ui.TesterOptions{ReduceMotion: true})
			tt.SetLocale(locale)
			tt.MoveTo(ui.Point{X: 2, Y: 2})
			tt.Frame()

			storage := usageCopy(locale, "Storage")
			nextLabel := usageCopy(locale, "NextReading")
			for _, tc := range []struct {
				pct, detail string
			}{
				{"62%", "62 / 100 GB"},
				{"78%", "78 / 100 GB"},
				{"112%", "112 / 100 GB"},
			} {
				if !tt.HasExactText(storage) || !tt.HasExactText(tc.pct) || !tt.HasExactText(tc.detail) {
					t.Fatalf("resting CapacityBar-01 missing always-visible readout (%q, %q, %q); texts=%v",
						storage, tc.pct, tc.detail, tt.Texts())
				}
				if tc.pct != "112%" {
					nextBtn, ok := tt.AccessByRole(ui.RoleButton, nextLabel)
					if !ok {
						t.Fatalf("missing %q button", nextLabel)
					}
					tt.ClickAt(ui.Point{X: nextBtn.Bounds.X + nextBtn.Bounds.W - 4, Y: nextBtn.Bounds.Center().Y})
					tt.MoveTo(ui.Point{X: 2, Y: 2})
					tt.Frame()
				}
			}

			// Unavailable hides stale percentage and amount while keeping label and em dash.
			mustClick(t, tt, usageCopy(locale, "ReadingUnknown"))
			if !tt.HasExactText(storage) || !tt.HasExactText("—") || tt.HasExactText("112%") || tt.HasExactText("112 / 100 GB") {
				t.Fatalf("unavailable CapacityBar-01 leaked stale readout or lost em dash; texts=%v", tt.Texts())
			}
		})
	}
}

func TestReadingRow05AlignsWeeklyRowWithCopyableSnippet(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.locale = locale
			s.RestoreBrowserLocation("#components/ReadingRow-05")
			tt := newGalleryTester(t, s.View, 1280, 900, ui.TesterOptions{ReduceMotion: true})
			tt.SetLocale(locale)
			tt.Frame()

			if !tt.HasText("35%") || !tt.HasText("46%") {
				t.Fatalf("ReadingRow-05 default rows did not align Weekly to 35%% left (65%% used) while keeping Primary 46%%; texts=%v", tt.Texts())
			}
			if !tt.HasText(usageCopy(locale, "ResetShort")) || !tt.HasText(usageCopy(locale, "ResetLong")) {
				t.Fatalf("ReadingRow-05 lost reset time column; texts=%v", tt.Texts())
			}
			weeklyName := usageCopy(locale, "Weekly") + " · 65.0% · " + usageCopy(locale, "Elapsed") + " 40%"
			if _, ok := tt.AccessByRole(ui.RoleMeter, weeklyName); !ok {
				t.Fatalf("Weekly bar did not align to 65%% used / 40%% elapsed (%q)", weeklyName)
			}

			mustClick(t, tt, usageCopy(locale, "HigherUsage"))
			if !tt.HasText("19%") || !tt.HasText("8%") {
				t.Fatalf("Higher usage did not update Primary (19%%) and Weekly (8%%); texts=%v", tt.Texts())
			}
		})
	}
}

func TestReadingRow06LegendMatchesNormalAndNearLimitBarColors(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.locale = "en"
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
			s.RestoreBrowserLocation("#components/ReadingRow-06")
			tt := newGalleryTester(t, s.View, 1280, 900, ui.TesterOptions{ReduceMotion: true})
			tt.SetLocale("en")
			tt.MoveTo(ui.Point{X: 2, Y: 2})
			tt.Frame()

			tok := theme.NewAppearance(theme.AppearanceOptions{Mode: mode}).Tokens()
			usedLabel, okU := tt.Find(usageCopy("en", "Actual"))
			nearLabel, okN := tt.Find(usageCopy("en", "NearLimitLegend"))
			if !okU || !okN {
				t.Fatalf("ReadingRow-06 missing legend labels: used=%v near=%v; texts=%v", okU, okN, tt.Texts())
			}

			img := tt.Image()
			wantNormal := color.RGBA{R: tok.Text.Secondary.R, G: tok.Text.Secondary.G, B: tok.Text.Secondary.B, A: 255}
			wantWarn := color.RGBA{R: tok.Status.Warning.Mark.R, G: tok.Status.Warning.Mark.G, B: tok.Status.Warning.Mark.B, A: 255}
			hasSwatchColor := func(label ui.Rect, want color.RGBA) bool {
				yMid := int(label.Y + label.H/2)
				for y := yMid - 4; y <= yMid+4; y++ {
					for x := max(0, int(label.X)-30); x < int(label.X); x++ {
						if img.RGBAAt(x, y) == want {
							return true
						}
					}
				}
				return false
			}
			if !hasSwatchColor(usedLabel, wantNormal) {
				t.Fatalf("Used legend swatch beside %+v did not match normal bar color %v", usedLabel, wantNormal)
			}
			if !hasSwatchColor(nearLabel, wantWarn) {
				t.Fatalf("Near-limit legend swatch beside %+v did not match warning color %v", nearLabel, wantWarn)
			}

			barHasFill := func(barName string, want color.RGBA) {
				t.Helper()
				curImg := tt.Image()
				node, ok := tt.AccessByRole(ui.RoleMeter, barName)
				if !ok {
					t.Fatalf("missing ReadingRow-06 meter %q", barName)
				}
				probeX := int(node.Bounds.X + node.Bounds.W*0.25)
				for y := int(node.Bounds.Y); y < int(node.Bounds.Y+node.Bounds.H); y++ {
					if curImg.RGBAAt(probeX, y) == want {
						return
					}
				}
				t.Fatalf("bar %q at x=%d (bounds=%+v) did not paint legend color %v", barName, probeX, node.Bounds, want)
			}
			// Default usage: Primary (54% used, 46% left) matches normal legend; Weekly (93% used, 7% left) matches near-limit legend.
			barHasFill("Primary · Used 54% · Elapsed 60%", wantNormal)
			barHasFill("Weekly · Used 93% · Elapsed 43%", wantWarn)

			// Higher usage: Primary (81% used, 19% left) stays normal legend color; Weekly (100% used, 0% left) stays near-limit warning color.
			mustClick(t, tt, usageCopy("en", "HigherUsage"))
			tt.MoveTo(ui.Point{X: 2, Y: 2})
			tt.Frame()
			barHasFill("Primary · Used 81% · Elapsed 60%", wantNormal)
			barHasFill("Weekly · Used 100% · Elapsed 43%", wantWarn)
		})
	}
}
