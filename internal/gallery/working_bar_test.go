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
	"github.com/mira-lake/mila-ui/ui/working"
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
			s.RestoreBrowserLocation("#components/" + id)
			tt := newGalleryTester(t, s.View, float32(width), 1000)
			status := "Running"
			if !tt.HasText(catalogEntry(workingBarCatalogEntry(i).Index).Code) || !tt.HasText(workCopy("zh-Hans", status)) {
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
			codes := []string{"Working-08", "Working-09", "ActivityIndicator-01", "Working-10", "ActivityIndicator-02"}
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
	for _, id := range []string{"particle-orb", "particle-ring"} {
		e := catalogEntry(workingIndex(id) + 215)
		if e.ID != id || e.NavigationGroup != "反馈与状态" || e.NavigationModule != "活动指示器" {
			t.Fatal("standalone figure remained in working-bar navigation")
		}
		s.RestoreBrowserLocation("#components/" + id)
		tt.Frame()
		if s.Page != e.Index {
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
			codes := []string{"Working-03", "Working-04", "Working-05", "Working-06", "Working-02", "Working-07", "Working-08", "Working-09", "ActivityIndicator-01", "Working-10", "ActivityIndicator-02"}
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
	f := newWorkingBarFamily()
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
