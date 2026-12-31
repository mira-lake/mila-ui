package gallery

import (
	"bytes"
	"fmt"
	"go/parser"
	"go/token"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/working"
)

func workingFramesPending(tt *ui.Tester) bool {
	return tt.FrameRequested() || tt.Animating() || tt.Timers() != 0
}

func TestWorkingAppearanceMotionOnlyRepaints(t *testing.T) {
	for _, index := range workingAppearanceSlots {
		t.Run(workingIDs[index], func(t *testing.T) {
			var d workingBarDemo
			tt := newGalleryTester(t, func() { renderWorkingBar(index, &d) }, 360, 120)
			tt.Advance(400 * time.Millisecond)
			pixels := append([]byte(nil), tt.Image().Pix...)
			before := tt.Stats()
			tt.Advance(220 * time.Millisecond)
			after := tt.Stats()
			if bytes.Equal(pixels, tt.Image().Pix) || after.Made != before.Made || after.Measured != before.Measured || after.Arranged != before.Arranged {
				t.Fatal("running appearance stopped moving or rebuilt layout")
			}
			d.setMode(2)
			tt.Advance(time.Second)
			pixels = append(pixels[:0], tt.Image().Pix...)
			tt.Advance(time.Second)
			if !bytes.Equal(pixels, tt.Image().Pix) || workingFramesPending(tt) || d.Tick != 0 {
				t.Fatal("waiting appearance kept painting or simulating")
			}
		})
	}
}

func TestWorkingGalleryFormsAndMatchedUsage(t *testing.T) {
	for i, id := range workingIDs {
		if id == "" {
			continue
		}
		for _, width := range []int{390, 1440} {
			s := New()
			s.ComponentsOnly = true
			code := workingFormCodes[i]
			s.RestoreBrowserLocation("#components/" + code)
			tt := newGalleryTester(t, s.View, float32(width), 1000)
			status := "Running"
			if !tt.HasText(code) || !tt.HasText(workCopy("zh-Hans", status)) {
				t.Fatal("missing working form")
			}
			if workingHasReadings(i) {
				mustClick(t, tt, workCopy("zh-Hans", "DataSettings"))
				tt.Advance(250 * time.Millisecond)
				tt.Scroll(ui.Point{X: float32(width) / 2, Y: 700}, 0, 500)
				tt.Frame()
				mustClick(t, tt, workCopy("zh-Hans", "UpdateReadings"))
				if !s.WorkingBars.Forms[i].Updated || s.WorkingBars.Previews[i].Updated {
					t.Fatal("wrong specimen received update")
				}
				tt.Scroll(ui.Point{X: float32(width) / 2, Y: 500}, 0, -1000)
				tt.Frame()
				mustClick(t, tt, "详情")
				if !tt.HasText("24,900 Token") {
					t.Fatal("detail did not receive updated original readings")
				}
				tt.Key(0, ui.KeyEscape)
			}
			tt.Close()
			s.Close()
		}
		codeID := workingFormCodes[i]
		want := compiledExample(codeID)
		s := New()
		for _, language := range []string{"zh-Hans", "en"} {
			s.locale = language
			for _, changed := range []bool{false, true} {
				d := &s.WorkingBars.Forms[i]
				d.Reduced, d.All, d.Unknown, d.Updated = changed, changed, changed, changed
				d.Mode = 2
				detail := s.workingBarSections(i)
				source := detail.resolveCode()
				if detail.BuildCode != nil || source != want {
					t.Fatalf("%s (%s): expected static compiled example, dynamic=%v", codeID, language, detail.BuildCode != nil)
				}
				if _, err := parser.ParseFile(token.NewFileSet(), "usage.go", "package example\nfunc view() {\n"+source+"\n}", 0); err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(source, "working.") {
					t.Fatalf("%s compiled snippet missing working package call", codeID)
				}
			}
		}
		s.Close()
		if n := testing.AllocsPerRun(20, func() { _ = compiledExample(codeID) }); n != 0 {
			t.Fatalf("compiled example lookup allocated: %v", n)
		}
	}
}

func TestWorkingEnglishReadingsAndRoundDetails(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Working-02")
	tt := newGalleryTester(t, s.View, 1440, 900)
	tt.SetLocale("en")
	mustClick(t, tt, "Completed")
	if _, ok := tt.AccessByRole(ui.RoleStatus, "Completed"); !ok {
		t.Fatal("missing English completion status")
	}
	mustClick(t, tt, "Details")
	for _, want := range []string{"Round 4 · Completed", "Model settings", "Reasoning effort", "Elapsed", "Output speed", "Time to first token", "Token breakdown"} {
		if !tt.HasText(want) {
			t.Errorf("missing English round detail %q", want)
		}
	}
}

func revealWorkingSection(t *testing.T, tt *ui.Tester, code string) CatalogEntry {
	t.Helper()
	entry, ok := LookupCatalogCode(code)
	if !ok {
		t.Fatalf("missing working section %q", code)
	}
	title := sidebarBadge(entry) + " · " + sidebarLabel("zh-Hans", entry)
	label := galleryText("zh-Hans", "browserContents01", map[string]any{"section": title})
	if _, ok := tt.AccessByRole(ui.RoleButton, label); !ok {
		mustClick(t, tt, galleryText("zh-Hans", "shellContents"))
		tt.Advance(300 * time.Millisecond)
	}
	mustClick(t, tt, label)
	tt.Advance(300 * time.Millisecond)
	return entry
}

func TestWorkingGalleryModuleAndEvidence(t *testing.T) {
	for _, width := range []int{390, 1440} {
		for _, dark := range []bool{false, true} {
			s := New()
			s.ComponentsOnly, s.Dark = true, dark
			s.RestoreBrowserLocation("#components/Working-02")
			tt := newGalleryTester(t, s.View, float32(width), 1000)
			tt.Advance(480 * time.Millisecond)
			saveWorkingEvidence(t, tt, fmt.Sprintf("readings-%d-dark-%v", width, dark))
			s.RestoreBrowserLocation("#components/module/working-state")
			tt.Frame()
			if s.Mode != "module" || tt.HasText(workCopy("zh-Hans", "ReduceMotion")) || tt.HasText(workCopy("zh-Hans", "Contract")) {
				t.Fatal("module stage leaked settings or contract")
			}
			for _, code := range []string{"Working-03", "Working-06"} {
				entry := revealWorkingSection(t, tt, code)
				if !tt.HasText(entry.EnglishName) {
					t.Fatalf("module contents could not reveal %s", entry.EnglishName)
				}
			}
			saveWorkingEvidence(t, tt, fmt.Sprintf("module-%d-dark-%v", width, dark))
			s.RestoreBrowserLocation("#components/Working-02")
			tt.Frame()
			mustClick(t, tt, workCopy("zh-Hans", "Empty"))
			_, hasDetail := tt.AccessByRole(ui.RoleButton, "详情")
			if !s.WorkingBars.Forms[5].Empty || hasDetail {
				t.Fatal("idle retained working detail")
			}
			tt.Close()
			s.Close()
		}
	}
}

func saveWorkingEvidence(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if path := os.Getenv("WORKING_EVIDENCE"); path != "" {
		file, err := os.Create(filepath.Join(path, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		if err := png.Encode(file, tt.Image()); err != nil {
			t.Fatal(err)
		}
	}
}

func TestWorkingOrbGalleryNativeEvidence(t *testing.T) {
	for _, width := range []int{390, 1440} {
		for _, dark := range []bool{false, true} {
			s := New()
			s.ComponentsOnly, s.Dark = true, dark
			codes := []string{"Working-08", "Working-09", "ParticleOrb-01", "Working-10", "ParticleRing-01"}
			s.RestoreBrowserLocation("#components/" + codes[0])
			tt := newGalleryTester(t, s.View, float32(width), 1000)
			for i, code := range codes {
				if i > 0 {
					s.RestoreBrowserLocation("#components/" + code)
					tt.Frame()
				}
				tt.Advance(600 * time.Millisecond)
				saveWorkingEvidence(t, tt, fmt.Sprintf("%s-%d-dark-%v", code, width, dark))
			}
			tt.Close()
			s.Close()
		}
	}
}

func TestWorkingCompletedRecordAndIndicatorNavigation(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Working-02")
	tt := newGalleryTester(t, s.View, 1280, 1000)
	tt.Advance(time.Second)
	d := &s.WorkingBars.Forms[5]
	ref := d.fixture.Ref
	tick := d.Tick
	mustClick(t, tt, workCopy("zh-Hans", "Completed"))
	if !d.fixture.Terminal || d.fixture.Ref != ref {
		t.Fatal("completion lost its original observation")
	}
	if detail := s.workingBarSections(5); detail.BuildCode != nil || detail.resolveCode() != compiledExample("Working-02") {
		t.Fatal("Working-02 drifted from compiled canonical example")
	}
	mustClick(t, tt, "详情")
	tt.Advance(2 * time.Second)
	if d.Tick != tick || !tt.HasText("1m 25s") {
		t.Fatal("quiet last round lost detail or continued counting")
	}
	tt.Key(0, ui.KeyEscape)
	for _, item := range []struct{ code, id string }{{"ParticleOrb-01", "particle-orb"}, {"ParticleRing-01", "particle-ring"}} {
		e := catalogEntry(item.code)
		if e.key != item.id || e.NavigationGroup != "反馈与状态" || e.NavigationModule != "活动指示器" {
			t.Fatal("standalone figure remained in working-bar navigation")
		}
		s.RestoreBrowserLocation("#components/" + item.code)
		tt.Frame()
		if s.Code != e.Code {
			t.Fatal("original figure route changed")
		}
	}
	s.RestoreBrowserLocation("#components/module/activity-indicator")
	tt.Frame()
	if s.Mode != "module" || !tt.HasText("Standalone Particle Orb") || !tt.HasText("Standalone Particle Ring") || tt.HasText("Codex Sheen Dot") {
		t.Fatal("indicator module did not separate its real figures")
	}
}

func TestWorkingConvergenceNativeEvidence(t *testing.T) {
	for _, width := range []int{390, 1440} {
		for _, dark := range []bool{false, true} {
			s := New()
			s.ComponentsOnly = true
			s.Dark = dark
			codes := []string{"Working-03", "Working-04", "Working-05", "Working-06", "Working-02", "Working-07", "Working-08", "Working-09", "ParticleOrb-01", "Working-10", "ParticleRing-01"}
			s.RestoreBrowserLocation("#components/" + codes[0])
			tt := newGalleryTester(t, s.View, float32(width), 1000)
			for i, code := range codes {
				if i > 0 {
					s.RestoreBrowserLocation("#components/" + code)
					tt.Frame()
				}
				tt.Advance(600 * time.Millisecond)
				saveWorkingEvidence(t, tt, fmt.Sprintf("%s-%d-dark-%v", code, width, dark))
				if code == "Working-02" {
					mustClick(t, tt, workCopy("zh-Hans", "Completed"))
					tt.Advance(400 * time.Millisecond)
					saveWorkingEvidence(t, tt, fmt.Sprintf("last-round-%d-dark-%v", width, dark))
					mustClick(t, tt, "详情")
					saveWorkingEvidence(t, tt, fmt.Sprintf("last-round-details-%d-dark-%v", width, dark))
				}
				if code == "Working-08" {
					for _, label := range []string{"Waiting", "Completed"} {
						mustClick(t, tt, workCopy("zh-Hans", label))
						tt.Advance(600 * time.Millisecond)
						saveWorkingEvidence(t, tt, fmt.Sprintf("fluid-%s-%d-dark-%v", label, width, dark))
					}
				}
				if code == "Working-09" {
					for _, label := range []string{"Thinking", "Waiting", "Completed"} {
						mustClick(t, tt, workCopy("zh-Hans", label))
						tt.Advance(600 * time.Millisecond)
						saveWorkingEvidence(t, tt, fmt.Sprintf("particle-%s-%d-dark-%v", label, width, dark))
					}
				}
			}
			for _, slug := range []string{"working-state", "activity-indicator"} {
				s.RestoreBrowserLocation("#components/module/" + slug)
				tt.Frame()
				tt.Advance(600 * time.Millisecond)
				saveWorkingEvidence(t, tt, fmt.Sprintf("module-%s-%d-dark-%v", slug, width, dark))
			}
			tt.Close()
			s.Close()
		}
	}
}

func TestWorkingRoundMetricsScenarioAndActions(t *testing.T) {
	f := new(workingBarFamily).ensure()
	d := &f.RoundForm
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(style.Fill)).Children(func() {
			renderWorkingRoundMetrics(d, false)
			d.settings()
		})
	}, 820, 500, ui.TesterOptions{ReduceMotion: true})
	tt.Frame()
	label := func(key string) string { return roundMetricsCopy("zh-Hans", key) }
	mustClick(t, tt, label("ActionCopy"))
	tt.Frame()
	if tt.Clipboard() != label("ReplyLead")+"\n"+label("ReplyBody") {
		t.Fatal("copy did not include the whole reply")
	}
	mustClick(t, tt, label("ActionFork"))
	feedback := label("FeedbackForked") + " (#1)"
	if !tt.HasText(feedback) {
		t.Fatal("missing fork feedback")
	}
	for _, choice := range []struct {
		key, value string
		tone       working.MetricTone
		known      bool
	}{
		{"ScenarioWarning", "4,510 Token", working.MetricToneWarning, true},
		{"ScenarioDanger", "520 Token", working.MetricToneDanger, true},
		{"ScenarioUnknown", "19,200 Token", working.MetricToneWarning, false},
		{"ScenarioNormal", "19,200 Token", working.MetricToneDefault, true},
	} {
		mustClick(t, tt, label(choice.key))
		hit := d.snapshot("zh-Hans").Metrics[5]
		if tt.HasText(feedback) || hit.Tone != choice.tone || hit.Known != choice.known {
			t.Fatalf("stale feedback or snapshot after %s: tone=%v known=%v", choice.key, hit.Tone, hit.Known)
		}
		mustClick(t, tt, "详情")
		if !tt.HasText(choice.value) {
			t.Fatalf("%s missing %q in details", choice.key, choice.value)
		}
		tt.Key(0, ui.KeyEscape)
	}
	mustClick(t, tt, label("ActionFork"))
	if !tt.HasText(label("FeedbackForked")+" (#2)") || f.RoundModule.ForkCount != 0 || f.RoundPrv.ForkCount != 0 || f.RoundPrv.Scenario.Peek() != roundScenarioWarning {
		t.Fatal("round action ownership changed with scenario")
	}
	s := New()
	defer s.Close()
	if detail := s.workingRoundMetricsSections(); detail.BuildCode != nil || detail.resolveCode() != compiledExample("Working-11") {
		t.Fatalf("Working-11 expected static compiled example, dynamic=%v", detail.BuildCode != nil)
	}
}

func TestWorking02DisconnectedMarksLastKnownReadings(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/Working-02")
			tt := newGalleryTester(t, s.View, 1440, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(locale)
			tt.Frame()

			stale := workCopy(locale, "Stale")
			if tt.HasText("· " + stale) {
				t.Fatalf("connected bar unexpectedly showed stale marker %q", stale)
			}

			mustClick(t, tt, workCopy(locale, "Waiting"))
			mustClick(t, tt, workCopy(locale, "Disconnected"))
			tt.Frame()

			if _, ok := tt.AccessByRole(ui.RoleStatus, workCopy(locale, "Disconnected")); !ok {
				t.Fatalf("missing disconnected status in %s", locale)
			}
			count := 0
			for _, text := range tt.Texts() {
				if text == "· "+stale {
					count++
				}
			}
			if count != 1 {
				t.Fatalf("disconnected bar showed %q %d times, want once", stale, count)
			}

			d := &s.WorkingBars.Forms[5]
			snap := d.options(5, locale).Snapshot
			for _, m := range snap.Metrics {
				switch m.ID {
				case working.MetricIDModel, working.MetricIDThinking:
					if m.Quality != "" {
						t.Fatalf("static setting metric %q should not carry stale quality %q", m.ID, m.Quality)
					}
				default:
					if m.Known && m.Quality != stale {
						t.Fatalf("disconnected metric %q quality = %q, want %q", m.ID, m.Quality, stale)
					}
				}
			}

			// Unknown metrics must not claim last-known quality while disconnected.
			d.Unknown = true
			d.edits().Notify()
			tt.Frame()
			var speed, hit bool
			for _, m := range d.options(5, locale).Snapshot.Metrics {
				if !m.Known && m.Quality != "" {
					t.Fatalf("unknown metric %q carried stale quality %q", m.ID, m.Quality)
				}
				switch m.ID {
				case working.MetricIDSpeed:
					speed = !m.Known
				case working.MetricIDHit:
					hit = !m.Known
				}
			}
			if !speed || !hit {
				t.Fatal("expected unknown speed and cache hit readings")
			}
			d.Unknown = false
			d.edits().Notify()
			tt.Frame()

			detailsLabel := "Details"
			if locale == "zh-Hans" {
				detailsLabel = "详情"
			}
			mustClick(t, tt, detailsLabel)
			if !tt.HasText(stale) || !tt.HasText("≈ 42 Token/s") {
				t.Fatalf("disconnected details missing stale wording or retained speed: texts=%v", tt.Texts())
			}
			tt.Key(0, ui.KeyEscape)

			// Reconnecting clears stale wording cleanly.
			mustClick(t, tt, workCopy(locale, "Connected"))
			tt.Frame()
			if tt.HasText("· " + stale) {
				t.Fatalf("reconnected bar kept stale marker %q", stale)
			}
			for _, m := range d.options(5, locale).Snapshot.Metrics {
				if m.Quality != "" {
					t.Fatalf("reconnected metric %q kept stale quality %q", m.ID, m.Quality)
				}
			}
		})
	}
}

func TestWorking02ActivityMarkComparisonRowAndSingleLivePreview(t *testing.T) {
	for _, tc := range []struct {
		name   string
		locale string
		width  float32
		mode   theme.AppearanceMode
	}{
		{"en-wide-light", "en", 1440, theme.AppearanceLight},
		{"zh-wide-dark", "zh-Hans", 1440, theme.AppearanceDark},
		{"en-wide-black", "en", 1440, theme.AppearanceBlack},
		{"en-narrow-dark", "en", 390, theme.AppearanceDark},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode}))
			s.RestoreBrowserLocation("#components/Working-02")
			tt := newGalleryTester(t, s.View, tc.width, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(tc.locale)
			tt.Frame()

			var prev ui.Rect
			var firstY float32
			for i, slot := range workingAppearanceSlots {
				title := workCopy(tc.locale, fmt.Sprintf("Title%d", slot))
				btn, ok := tt.AccessByRole(ui.RoleButton, title)
				if !ok {
					t.Fatalf("missing activity comparison button %q", title)
				}
				if btn.Bounds.W < 35 || btn.Bounds.W > 37 || btn.Bounds.H < 35 || btn.Bounds.H > 37 {
					t.Fatalf("comparison button %q size = %+v, want 36x36", title, btn.Bounds)
				}
				if btn.Bounds.X < 0 || btn.Bounds.X+btn.Bounds.W > tc.width+1 {
					t.Fatalf("comparison button %q clipped at width %.0f: %+v", title, tc.width, btn.Bounds)
				}
				if i == 0 {
					firstY = btn.Bounds.Y
					if !btn.Checked {
						t.Fatal("default Codex activity comparison button should be selected")
					}
				} else if tc.width >= 1440 {
					if btn.Bounds.Y != firstY || btn.Bounds.X < prev.X+prev.W {
						t.Fatalf("wide comparison row wrapped or overlapped at %q: prev=%+v cur=%+v", title, prev, btn.Bounds)
					}
				}
				prev = btn.Bounds
			}

			// Clicking a comparison specimen switches the live bar and selector without resetting round data.
			d := &s.WorkingBars.Forms[5]
			origRef := d.options(5, tc.locale).Snapshot.Ref
			targetSlot := workingAppearanceSlots[4] // Mila Five-Line (Working-07)
			targetTitle := workCopy(tc.locale, fmt.Sprintf("Title%d", targetSlot))
			targetBtn, _ := tt.AccessByRole(ui.RoleButton, targetTitle)
			tt.ClickAt(targetBtn.Bounds.Center())
			if d.Activity != workingIDs[targetSlot] || d.options(5, tc.locale).Activity != working.ActivityRaster {
				t.Fatalf("clicking comparison button did not switch activity: id=%q variant=%v", d.Activity, d.options(5, tc.locale).Activity)
			}
			if d.options(5, tc.locale).Snapshot.Ref != origRef {
				t.Fatal("switching activity mark changed round ownership")
			}
			if updated, ok := tt.AccessByRole(ui.RoleButton, targetTitle); !ok || !updated.Checked {
				t.Fatalf("selected state did not move to %q: ok=%v checked=%v", targetTitle, ok, updated.Checked)
			}
			if picker, ok := tt.AccessByRole(ui.RolePopUpButton, workCopy(tc.locale, "AppearanceSettings")); !ok || picker.Value != targetTitle {
				t.Fatalf("activity selector did not sync displayed title %q", targetTitle)
			}

			// Quiet waiting mode leaves zero pending animation frames across all 8 specimens.
			mustClick(t, tt, workCopy(tc.locale, "Waiting"))
			tt.Advance(time.Second)
			if workingFramesPending(tt) {
				t.Fatal("comparison row scheduled frames while waiting")
			}
		})
	}

	// With live motion enabled, the preview bar animates while the 8 comparison tiles stay still.
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Working-02")
	tt := newGalleryTester(t, s.View, 1440, 1000)
	tt.SetLocale("en")
	tt.Advance(400 * time.Millisecond)
	firstTile, ok1 := tt.AccessByRole(ui.RoleButton, workCopy("en", fmt.Sprintf("Title%d", workingAppearanceSlots[0])))
	lastTile, ok2 := tt.AccessByRole(ui.RoleButton, workCopy("en", fmt.Sprintf("Title%d", workingAppearanceSlots[len(workingAppearanceSlots)-1])))
	if !ok1 || !ok2 {
		t.Fatal("missing comparison row bounds for live motion check")
	}
	regionPixels := func(r ui.Rect) []byte {
		im := tt.Image()
		x0, y0 := max(0, int(r.X)), max(0, int(r.Y))
		x1, y1 := min(im.Rect.Dx(), int(r.X+r.W)), min(im.Rect.Dy(), int(r.Y+r.H))
		out := make([]byte, 0, (y1-y0)*(x1-x0)*4)
		for y := y0; y < y1; y++ {
			out = append(out, im.Pix[im.PixOffset(x0, y):im.PixOffset(x1, y)]...)
		}
		return out
	}
	rowRect := ui.Rect{
		X: firstTile.Bounds.X,
		Y: firstTile.Bounds.Y,
		W: (lastTile.Bounds.X + lastTile.Bounds.W) - firstTile.Bounds.X,
		H: firstTile.Bounds.H,
	}
	beforeRow := regionPixels(rowRect)
	beforeAll := bytes.Clone(tt.Image().Pix)
	tt.Advance(240 * time.Millisecond)
	if !bytes.Equal(beforeRow, regionPixels(rowRect)) {
		t.Fatal("activity comparison tiles animated instead of staying static while preview bar plays")
	}
	if bytes.Equal(beforeAll, tt.Image().Pix) {
		t.Fatal("live preview bar stopped animating")
	}

	// All eight standalone activity pages remain registered.
	for i := 3; i <= 10; i++ {
		code := fmt.Sprintf("Working-%02d", i)
		if _, ok := LookupCatalogCode(code); !ok {
			t.Fatalf("standalone activity page %s missing", code)
		}
	}
}

func TestWorkingRoundForkHoverFitsWithoutDuplicateTooltip(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			f := new(workingBarFamily).ensure()
			d := &f.RoundForm
			tt := newGalleryTester(t, func() {
				ui.Column().Style(style.Width(style.Fill), style.Padding(16)).Children(func() {
					renderWorkingRoundMetrics(d, false)
				})
			}, 1024, 320, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(locale)
			tt.Frame()

			forkLabel := roundMetricsCopy(locale, "ActionFork")
			btn, ok := tt.AccessByRole(ui.RoleButton, forkLabel)
			if !ok {
				t.Fatalf("missing fork button %q", forkLabel)
			}
			for _, text := range []string{workCopy(locale, "Completed"), "Sol", "high", "1m 24s", "24.8k", "≈ 42", "85.7"} {
				if !tt.HasText(text) {
					t.Fatalf("missing inline reading %q: %v", text, tt.Texts())
				}
			}
			tt.MoveTo(btn.Bounds.Center())
			tt.Advance(700 * time.Millisecond)
			tt.Frame()

			expanded, ok := tt.AccessByRole(ui.RoleButton, forkLabel)
			if !ok {
				t.Fatalf("fork button disappeared on hover")
			}
			if expanded.Bounds != btn.Bounds {
				t.Fatalf("%s fork target moved on hover: %v -> %v", locale, btn.Bounds, expanded.Bounds)
			}
			labelRect, ok := tt.Find(forkLabel)
			if !ok {
				t.Fatalf("%s expanded fork caption %q not rendered", locale, forkLabel)
			}
			if labelRect.X < btn.Bounds.X+btn.Bounds.W || labelRect.W <= 0 || labelRect.W >= 200 {
				t.Fatalf("%s fork caption %q did not fit beside %v: %v", locale, forkLabel, btn.Bounds, labelRect)
			}
			if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok && !tip.Offscreen {
				t.Fatalf("%s fork hover showed duplicate tooltip %q alongside expanded caption", locale, tip.Name)
			}
		})
	}
}

func TestWorking02BeginNewRoundResetsElapsedFromZero(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Working-02")
	tt := newGalleryTester(t, s.View, 1440, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()

	tt.Advance(2100 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("1m 26s") {
		t.Fatalf("expected seeded round elapsed 1m 26s after 2s, texts=%v", tt.Texts())
	}

	mustClick(t, tt, workCopy("zh-Hans", "BeginRound"))
	tt.Frame()
	if !tt.HasText("0s") || tt.HasText("1m 24s") || tt.HasText("1m 25s") || tt.HasText("1m 26s") {
		t.Fatalf("BeginRound did not restart elapsed from 0s: texts=%v", tt.Texts())
	}

	tt.Advance(1100 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("1s") || tt.HasText("1m 25s") {
		t.Fatalf("BeginRound elapsed did not tick to 1s after 1s: texts=%v", tt.Texts())
	}

	tt.Advance(2 * time.Second)
	tt.Frame()
	if !tt.HasText("3s") {
		t.Fatalf("BeginRound elapsed did not tick to 3s after 3s: texts=%v", tt.Texts())
	}

	mustClick(t, tt, workCopy("zh-Hans", "Completed"))
	tt.Frame()
	tt.Advance(2 * time.Second)
	tt.Frame()
	if !tt.HasText("3s") {
		t.Fatalf("completed round elapsed changed after settling: texts=%v", tt.Texts())
	}
}
