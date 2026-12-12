package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/stepper"
)

func TestStepperGalleryIdentityUpdatesLocalesAndIsolation(t *testing.T) {
	for index, id := range stepperIDs {
		entry, ok := LookupCatalogID(id)
		code := fmt.Sprintf("Stepper-%02d", index+1)
		if index == 7 {
			code = "TaskChecklist-02"
		}
		if !ok || entry.Code != code || entry.Index != 174+index || entry.Legacy {
			t.Fatal("step registration")
		}
		for _, width := range []int{390, 1440} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + code)
			tt := newGalleryTester(t, s.View, float32(width), 1000)
			d := &s.Steppers.Forms[index]
			if d.Model.Items[0].Title == "" {
				t.Fatal("default locale left sample labels empty")
			}
			original := d.Model.CurrentID
			stepperClick(t, tt, width, 1000, stepCopy("zh-Hans", "Fail"))
			if d.Model.CurrentID != original {
				t.Fatal("failure moved current step")
			}
			found := false
			for _, item := range d.Model.Items {
				if item.ID == original {
					found = true
					if item.State != status.StatusFailed || item.Detail != stepCopy("zh-Hans", "Failure") {
						t.Fatal("host failure did not reach original step")
					}
				}
			}
			if !found {
				t.Fatal("original step absent")
			}
			if s.Steppers.Previews[index].Model.Items[1].State == status.StatusFailed && index != 4 {
				t.Fatal("form update changed preview owner")
			}
			tt.SetLocale("en")
			if !tt.HasText("Usage and interaction") || tt.HasText("用法与交互") || d.Model.CurrentID != original {
				t.Fatal("locale changed state or left untranslated headings")
			}
			for _, item := range d.Model.Items {
				if item.ID == original && item.Detail != stepCopy("en", "Failure") {
					t.Fatal("failure detail not localized")
				}
			}
			stepperClick(t, tt, width, 1000, "Simulate retry")
			stepperClick(t, tt, width, 1000, "Simulate completion and advance")
			for _, item := range d.Model.Items {
				if item.ID == original && item.State != status.StatusDone {
					t.Fatal("explicit completion missed target")
				}
			}
			if d.Model.CurrentID == original {
				t.Fatal("host advance did not adopt next ID")
			}
			if index == 5 {
				before := d.Model.Items[0].State
				current := d.Model.CurrentID
				stepperClick(t, tt, width, 1000, "Login")
				if d.InspectedID.Peek() != "login" || d.Model.Items[0].State != before || !tt.HasText("Viewing: Login") {
					t.Fatal("selection completed a task or lost original ID")
				}
				tt.Key(0, ui.KeyTab)
				tt.Key(0, ui.KeyTab)
				if !tt.Focused("Pay") {
					t.Fatal("Tab did not reach Pay in the horizontal sequence")
				}
				tt.Key(0, ui.KeyEnter)
				if d.InspectedID.Peek() != "pay" || d.Model.CurrentID != current || !tt.HasText("Viewing: Pay") {
					t.Fatal("keyboard inspection did not preserve the host's current step")
				}
				tt.Key(0, ui.KeyTab)
				if tt.Focused("Done") {
					t.Fatal("disabled step took focus")
				}
				stepperClick(t, tt, width, 1000, "Disable viewing actions")
				d.InspectedID.Set("")
				stepperClick(t, tt, width, 1000, "Verification")
				if d.InspectedID.Peek() != "" {
					t.Fatal("disabled selection delivered")
				}
			}
			stepperClick(t, tt, width, 1000, "Reload example")
			if d.Model.CurrentID != newStepperDemo(index).Model.CurrentID {
				t.Fatal("snapshot replacement did not restore original flow")
			}
			tt.Close()
			s.Close()
		}
	}
}

func TestStepperCodeCurrentConfigurationAndMessages(t *testing.T) {
	for index := range stepperIDs {
		d := newStepperDemo(index)
		for _, language := range []string{"zh-Hans", "en", "zh-Hans"} {
			d.localize(language)
			for _, change := range []func(){func() { d.Details.Set(!d.Details.Peek()) }, func() { d.Disabled.Set(!d.Disabled.Peek()) }, func() { d.Reduced.Set(!d.Reduced.Peek()) }, func() { d.updateCurrent(status.StatusFailed) }, d.advance} {
				change()
				code := stepperCode(index, &d, language)
				if !strings.Contains(code, "ReduceMotion: "+strconv.FormatBool(d.Reduced.Peek())) {
					t.Fatal("motion source differs from preview")
				}
				if index != 7 && !strings.Contains(code, "Disabled: "+strconv.FormatBool(d.Disabled.Peek())) {
					t.Fatal("disabled source differs")
				}
				if index == 7 && !strings.Contains(code, ").Disabled("+strconv.FormatBool(d.Disabled.Peek())+")") {
					t.Fatal("checklist disabled source differs")
				}
				if index == 1 && !strings.Contains(code, `icons.Must("user-round")`) {
					t.Fatal("icon code missing")
				}
				if !strings.Contains(code, strconv.Quote(d.Model.CurrentID)) {
					t.Fatal("source retained old current ID")
				}
				if _, err := parser.ParseFile(token.NewFileSet(), "usage.go", "package example\nfunc view(){\n"+code+"\n}", 0); err != nil {
					t.Fatal(err)
				}
				if allocations := testing.AllocsPerRun(100, func() { stepperCode(index, &d, language) }); allocations != 0 {
					t.Fatal("unchanged source regenerates")
				}
			}
		}
	}
	// Lookup success alone permits fallback; require the actual owning language.
	for _, key := range []string{"navSteppers", "stepFlowLabel", "stepTodoTitle", "stepTodoDescription", "stepInspect", "stepUsage", "stepDetails", "stepReduced", "stepDisabled", "stepUpdateLabel", "stepAdvance", "stepFail", "stepRetry", "stepReplace", "stepInspectFeedback", "stepUpdating", "stepFailure", "stepUpdatesTitle", "stepUpdatesContract", "stepContractTitle", "stepContract"} {
		for _, language := range []string{"zh-Hans", "en"} {
			if _, actual, ok := galleryCatalog.Message(language, key); !ok || actual != language {
				t.Fatalf("missing %s/%s", language, key)
			}
		}
	}
	for _, id := range stepperIDs {
		for _, suffix := range []string{"_name", "_purpose"} {
			key := "catalog_" + strings.ReplaceAll(id, "-", "_") + suffix
			for _, language := range []string{"zh-Hans", "en"} {
				if _, actual, ok := galleryCatalog.Message(language, key); !ok || actual != language {
					t.Fatalf("missing %s/%s", language, key)
				}
			}
		}
	}
}

func TestStepperClearedDetailSurvivesLocaleAndInspectionDoesNotRegenerateCode(t *testing.T) {
	d := newStepperDemo(5)
	d.localize("zh-Hans")
	d.advance()
	completed := d.Model.Items[1].ID
	d.localize("en")
	wantDetail := stepCopy("en", "Detail"+completed)
	for _, item := range d.Model.Items {
		if item.ID == completed && item.Detail != wantDetail {
			t.Fatalf("advance did not keep localized detail for %q: got %q, want %q", completed, item.Detail, wantDetail)
		}
	}
	// An explicitly cleared detail key stays cleared across locale switches.
	d.detailKeys[completed] = ""
	d.Model.Update(completed, status.StatusDone, "")
	d.localize("zh-Hans")
	for _, item := range d.Model.Items {
		if item.ID == completed && item.Detail != "" {
			t.Fatal("locale restored an explicitly cleared detail")
		}
	}
	before := stepperCode(5, &d, "en")
	if !strings.Contains(before, stepCopy("en", "Titlelogin")) || d.Model.Items[0].Title != stepCopy("zh-Hans", "Titlelogin") {
		t.Fatal("copying translated code changed the live model or missed the requested language")
	}
	d.InspectedID.Set("login")
	after := stepperCode(5, &d, "en")
	if before != after {
		t.Fatal("view feedback changed source")
	}
}

func TestStepperIconProjectionPreservesOriginalItems(t *testing.T) {
	d := newStepperDemo(1)
	d.localize("en")
	pay := d.Model.Items[2]
	if err := d.Model.Replace([]stepper.StepItem{pay, d.Model.Items[0]}, pay.ID); err != nil {
		t.Fatal(err)
	}
	masked := stepperItems(&d)
	if pay.Icon == nil || masked[0].Icon != pay.Icon || masked[0].Detail != "" || d.Model.Items[0].Detail != pay.Detail || pay.Detail == "" {
		t.Fatal("masking details lost the original item icon or changed the host model")
	}
	d.Details.Set(true)
	var shown []stepper.StepItem
	if allocs := testing.AllocsPerRun(100, func() { shown = stepperItems(&d) }); allocs != 0 {
		t.Fatalf("unmasked projection allocated %.1f objects per build", allocs)
	}
	if shown[0].Detail != pay.Detail || shown[0].Icon != pay.Icon {
		t.Fatal("unmasked projection changed the host detail or icon")
	}
}

func stepperClick(t *testing.T, tt *ui.Tester, width, height int, label string) {
	t.Helper()
	for range 4 {
		a, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok || (a.Bounds.Y >= 100 && a.Bounds.Y+a.Bounds.H <= float32(height)-24) {
			break
		}
		tt.Scroll(ui.Point{X: float32(width) / 2, Y: float32(height) / 2}, 0, a.Bounds.Y-float32(height)/2)
	}
	mustClick(t, tt, label)
}
