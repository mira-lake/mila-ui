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
		d := workingBarDemo{}
		for _, width := range []int{390, 1440} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + id)
			tt := ui.NewTester(s.View, width, 1000)
			status := "Running"
			if i == 8 {
				status = "Resting"
			}
			if !tt.HasText(fmt.Sprintf("Working-%02d", i+1)) || !tt.HasText(workCopy("zh-Hans", status)) {
				t.Fatal("missing working form")
			}
			if workingHasReadings(i) {
				mustClick(t, tt, workCopy("zh-Hans", "UpdateReadings"))
				if !s.WorkingBars.Forms[i].Updated || s.WorkingBars.Previews[i].Updated {
					t.Fatal("wrong specimen received update")
				}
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

func TestWorkingGalleryModuleAndEvidence(t *testing.T) {
	for _, width := range []int{390, 1440} {
		for _, dark := range []bool{false, true} {
			s := New()
			s.ComponentsOnly, s.Dark = true, dark
			s.RestoreBrowserLocation("#components/Working-05")
			tt := ui.NewTester(s.View, width, 1000)
			tt.Advance(480 * time.Millisecond)
			saveWorkingEvidence(t, tt, fmt.Sprintf("readings-%d-dark-%v", width, dark))
			s.RestoreBrowserLocation("#components/module/working-bar")
			tt.Frame()
			if s.Mode != "module" || tt.HasText(workCopy("zh-Hans", "ReduceMotion")) || tt.HasText(workCopy("zh-Hans", "Contract")) {
				t.Fatal("module stage leaked settings or contract")
			}
			if !tt.HasText("Codex Working Bar") || !tt.HasText("Gemini Working Bar") {
				t.Fatal("module lost forms")
			}
			saveWorkingEvidence(t, tt, fmt.Sprintf("module-%d-dark-%v", width, dark))
			s.RestoreBrowserLocation("#components/Working-06")
			tt.Frame()
			mustClick(t, tt, workCopy("zh-Hans", "Idle"))
			_, hasDetail := tt.AccessByRole(ui.RoleButton, "详情")
			if s.WorkingBars.Forms[5].Mode != 3 || hasDetail {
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
			for _, code := range []string{"Working-08", "Working-09", "Working-10", "Working-11", "Working-12", "Working-13"} {
				s.RestoreBrowserLocation("#components/" + code)
				tt := ui.NewTester(s.View, width, 1000)
				tt.Advance(600 * time.Millisecond)
				saveWorkingEvidence(t, tt, fmt.Sprintf("%s-%d-dark-%v", code, width, dark))
			}
			s.Close()
		}
	}
}
