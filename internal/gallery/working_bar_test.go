package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestWorkingGalleryFormsAndMatchedUsage(t *testing.T) {
	for i, id := range workingIDs {
		if id == "" {
			continue
		}
		d := workingBarDemo{}
		for _, width := range []int{390, 1440} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + id)
			tt := ui.NewTester(s.View, width, 1000)
			status := "Running"
			if !tt.HasText(catalogEntry(workingBarCatalogEntry(i).Index).Code) || !tt.HasText(workCopy("zh-Hans", status)) {
				t.Fatal("missing working form")
			}
			if workingHasReadings(i) {
				mustClick(t, tt, workCopy("zh-Hans", "DataSettings"))
				tt.Advance(250 * time.Millisecond)
				tt.Scroll(float32(width)/2, 700, 0, 500)
				tt.Frame()
				mustClick(t, tt, workCopy("zh-Hans", "UpdateReadings"))
				if !s.WorkingBars.Forms[i].Updated || s.WorkingBars.Previews[i].Updated {
					t.Fatal("wrong specimen received update")
				}
				tt.Scroll(float32(width)/2, 500, 0, -1000)
				tt.Frame()
				mustClick(t, tt, "详情")
				if !tt.HasText("24,900 Token") {
					t.Fatal("detail did not receive updated original readings")
				}
				tt.Key(0, ui.KeyEscape)
			}
			s.Close()
		}
		for _, language := range []string{"zh-Hans", "en"} {
			for _, changed := range []bool{false, true} {
				d.Reduced, d.All, d.Unknown, d.Updated = changed, changed, changed, changed
				d.Mode = 2
				source := d.source(i, language)
				if _, err := parser.ParseFile(token.NewFileSet(), "usage.go", "package example\nfunc view(c *ui.Context) {\n"+source+"\n}", 0); err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(source, fmt.Sprintf("ReduceMotion: %t", changed)) {
					t.Fatal("usage ignored motion setting")
				}
				if n := testing.AllocsPerRun(20, func() { d.source(i, language) }); n != 0 {
					t.Fatalf("cached source allocated: %v", n)
				}
			}
		}
	}
}

func TestWorkingEnglishReadingsAndRoundDetails(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Working-03")
	tt := ui.NewTester(s.View, 1440, 900)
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

func TestWorkingGalleryModuleAndEvidence(t *testing.T) {
	for _, width := range []int{390, 1440} {
		for _, dark := range []bool{false, true} {
			s := New()
			s.ComponentsOnly, s.Dark = true, dark
			s.RestoreBrowserLocation("#components/Working-03")
			tt := ui.NewTester(s.View, width, 1000)
			tt.Advance(480 * time.Millisecond)
			saveWorkingEvidence(t, tt, fmt.Sprintf("readings-%d-dark-%v", width, dark))
			s.RestoreBrowserLocation("#components/module/working-state")
			tt.Frame()
			if s.Mode != "module" || tt.HasText(workCopy("zh-Hans", "ReduceMotion")) || tt.HasText(workCopy("zh-Hans", "Contract")) {
				t.Fatal("module stage leaked settings or contract")
			}
			for _, code := range []string{"Working-04", "Working-07"} {
				entry, _ := LookupCatalogCode(code)
				s.activeContentsState().Pending = entry.ID
				tt.Frame()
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
			for _, code := range []string{"Working-09", "Working-10", "ActivityIndicator-01", "Working-11", "ActivityIndicator-02"} {
				s.RestoreBrowserLocation("#components/" + code)
				tt := ui.NewTester(s.View, width, 1000)
				tt.Advance(600 * time.Millisecond)
				saveWorkingEvidence(t, tt, fmt.Sprintf("%s-%d-dark-%v", code, width, dark))
			}
			s.Close()
		}
	}
}

func TestWorkingCompletedRecordAndIndicatorNavigation(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Working-02")
	tt := ui.NewTester(s.View, 1280, 1000)
	tt.Advance(time.Second)
	d := &s.WorkingBars.Forms[5]
	ref := d.fixture.Ref
	tick := d.Tick
	mustClick(t, tt, workCopy("zh-Hans", "Completed"))
	if !d.fixture.Terminal || d.fixture.Ref != ref || !strings.Contains(d.source(5, "zh-Hans"), "Terminal: true") {
		t.Fatal("completion lost its original observation")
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
	if os.Getenv("WORKING_EVIDENCE") == "" {
		t.Skip("native evidence requested explicitly")
	}
	for _, width := range []int{390, 1440} {
		for _, dark := range []bool{false, true} {
			s := New()
			s.ComponentsOnly = true
			s.Dark = dark
			for _, code := range []string{"Working-04", "Working-05", "Working-06", "Working-07", "Working-03", "Working-02", "Working-08", "Working-09", "Working-10", "ActivityIndicator-01", "Working-11", "ActivityIndicator-02"} {
				s.RestoreBrowserLocation("#components/" + code)
				tt := ui.NewTester(s.View, width, 1000)
				tt.Advance(600 * time.Millisecond)
				saveWorkingEvidence(t, tt, fmt.Sprintf("%s-%d-dark-%v", code, width, dark))
				if code == "Working-02" {
					mustClick(t, tt, workCopy("zh-Hans", "Completed"))
					tt.Advance(400 * time.Millisecond)
					saveWorkingEvidence(t, tt, fmt.Sprintf("last-round-%d-dark-%v", width, dark))
					mustClick(t, tt, "详情")
					saveWorkingEvidence(t, tt, fmt.Sprintf("last-round-details-%d-dark-%v", width, dark))
				}
				if code == "Working-09" {
					for _, label := range []string{"Waiting", "Completed"} {
						mustClick(t, tt, workCopy("zh-Hans", label))
						tt.Advance(600 * time.Millisecond)
						saveWorkingEvidence(t, tt, fmt.Sprintf("fluid-%s-%d-dark-%v", label, width, dark))
					}
				}
				if code == "Working-10" {
					for _, label := range []string{"Thinking", "Waiting", "Completed"} {
						mustClick(t, tt, workCopy("zh-Hans", label))
						tt.Advance(600 * time.Millisecond)
						saveWorkingEvidence(t, tt, fmt.Sprintf("particle-%s-%d-dark-%v", label, width, dark))
					}
				}
			}
			for _, slug := range []string{"working-state", "activity-indicator"} {
				s.RestoreBrowserLocation("#components/module/" + slug)
				tt := ui.NewTester(s.View, width, 1000)
				tt.Advance(600 * time.Millisecond)
				saveWorkingEvidence(t, tt, fmt.Sprintf("module-%s-%d-dark-%v", slug, width, dark))
			}
			s.Close()
		}
	}
}
