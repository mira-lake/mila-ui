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

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestUsageMeterGalleryRegistrationAndIndependentState(t *testing.T) {
	checkState := New()
	defer checkState.Close()
	for i, id := range usageMeterIDs {
		entry, registered := LookupCatalogID(usageMeterIDs[i])
		if !registered {
			t.Fatal("missing stable catalog ID")
		}
		if entry.ID != id || entry.Legacy || entry.sections == nil || navigationGroup(entry) == pendingGroup {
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
	mustClick(t, tt, usageCopy("zh-Hans", "Add"))
	if !s.UsageMeters.Forms[1].Added.Peek() || (s.UsageMeters.Previews[1].Added != nil && s.UsageMeters.Previews[1].Added.Peek()) || (s.UsageMeters.Forms[0].Added != nil && s.UsageMeters.Forms[0].Added.Peek()) {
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
	tt.ClickAt(ui.Point{X: toggle.Bounds.X + toggle.Bounds.W/2, Y: toggle.Bounds.Y + toggle.Bounds.H/2})
	tt.Advance(time.Second)
	if s.UsageMeters.Forms[6].Expanded.Peek() {
		t.Fatal("actual context disclosure did not close")
	}
	s.RestoreBrowserLocation("#components/ExpandableCard-08")
	tt.Frame()
	s.RestoreBrowserLocation("#components/Context-02")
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
		if !ok || entry.ID != usageMeterIDs[tc.index] {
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
			origin := "#components/Context-02?group=" + url.QueryEscape("AI 观测与装配") + "&q=Context-02"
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
			s.browserNavigate(targetEntry.Index, "")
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
		{"Context-02", "#components/ExpandableCard-08"},
		{"ExpandableCard-08", "#components/ExpandableCard-08?q=ExpandableCard-08"},
	} {
		t.Run(tc.query, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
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
				entry, registered := LookupCatalogID(usageMeterIDs[i])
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
	for _, route := range []string{"UsageMeter-02", "UsageMeter-05", "Context-02", "module/usage-meter"} {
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
	s.RestoreBrowserLocation("#components/Context-02")
	tt := newGalleryTester(t, s.View, 1280, 1100)
	d := &s.UsageMeters.Forms[6]
	detail := s.usageMeterDetail(6)
	wantCode := compiledExample("Context-02")
	if detail.BuildCode != nil || detail.resolveCode() != wantCode {
		t.Fatalf("Context-02 expected static compiled example, dynamic=%v", detail.BuildCode != nil)
	}
	if !strings.Contains(wantCode, "meter.ContextUsage(") || !strings.Contains(wantCode, "Remaining:") || !strings.Contains(wantCode, "SourceLabel:") || !strings.Contains(wantCode, "&buffer") || strings.Contains(wantCode, "CategoriesEstimated") || strings.Contains(wantCode, `Quality: "≈"`) || strings.Contains(wantCode, "Files:") {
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
		t.Fatal("Context-02 compiled snippet drifted across settings")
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

	// CapacityBar-01 Consume capacity button cycles through an overage (>100%) reading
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
			mustClick(t, tt, consume)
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
			s.RestoreBrowserLocation("#components/Context-02")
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
