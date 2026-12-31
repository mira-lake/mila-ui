package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/stepper"
)

func TestStepperGalleryIdentityUpdatesLocalesAndIsolation(t *testing.T) {
	for index, id := range stepperIDs {
		entry, ok := lookupCatalogKeyForTest(id)
		code := fmt.Sprintf("Stepper-%02d", index+1)
		if index == 7 {
			code = "Checklist-02"
		}
		if !ok || entry.Code != code || entry.Legacy {
			t.Fatal("step registration")
		}
		for _, width := range []int{390, 1440} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + code)
			tt := newGalleryTester(t, s.View, float32(width), 1000)
			d := &s.Steppers.Forms[index]
			s.Steppers.Previews[index].localize("zh-Hans")
			if d.Model.StepItems()[0].Title == "" {
				t.Fatal("default locale left sample labels empty")
			}
			original := d.Model.Current()
			stepperClick(t, tt, width, 1000, stepCopy("zh-Hans", "Fail"))
			if d.Model.Current() != original {
				t.Fatal("failure moved current step")
			}
			found := false
			for _, item := range d.Model.StepItems() {
				if item.ID == original {
					found = true
					if item.State != status.Failed || item.Detail != stepCopy("zh-Hans", "Failure") {
						t.Fatal("host failure did not reach original step")
					}
				}
			}
			if !found {
				t.Fatal("original step absent")
			}
			if s.Steppers.Previews[index].Model.StepItems()[1].State == status.Failed && index != 4 {
				t.Fatal("form update changed preview owner")
			}
			tt.SetLocale("en")
			if !tt.HasText("Usage and interaction") || tt.HasText("用法与交互") || d.Model.Current() != original {
				t.Fatal("locale changed state or left untranslated headings")
			}
			for _, item := range d.Model.StepItems() {
				if item.ID == original && item.Detail != stepCopy("en", "Failure") {
					t.Fatal("failure detail not localized")
				}
			}
			stepperClick(t, tt, width, 1000, "Simulate retry")
			stepperClick(t, tt, width, 1000, "Simulate completion and advance")
			for _, item := range d.Model.StepItems() {
				if item.ID == original && item.State != status.Done {
					t.Fatal("explicit completion missed target")
				}
			}
			if d.Model.Current() == original {
				t.Fatal("host advance did not adopt next ID")
			}
			if index == 5 {
				before := d.Model.StepItems()[0].State
				current := d.Model.Current()
				stepperClick(t, tt, width, 1000, "Login")
				if d.InspectedID.Peek() != "login" || d.Model.StepItems()[0].State != before || !tt.HasText("Viewing: Login") {
					t.Fatal("selection completed a task or lost original ID")
				}
				tt.Key(0, ui.KeyTab)
				tt.Key(0, ui.KeyTab)
				if !tt.Focused("Pay") {
					t.Fatal("Tab did not reach Pay in the horizontal sequence")
				}
				tt.Key(0, ui.KeyEnter)
				if d.InspectedID.Peek() != "pay" || d.Model.Current() != current || !tt.HasText("Viewing: Pay") {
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
			fresh := newStepperDemo(index)
			fresh.localize("en")
			if d.Model.Current() != fresh.Model.Current() {
				t.Fatal("snapshot replacement did not restore original flow")
			}
			tt.Close()
			s.Close()
		}
	}
}

func TestStepperCodeCurrentConfigurationAndMessages(t *testing.T) {
	s := New()
	defer s.Close()
	for index, formCode := range stepperCodes {
		want := compiledExample(formCode)
		if index == 1 && !strings.Contains(want, "icons.UserRound()") {
			t.Fatal("icon code missing")
		}
		if _, err := parser.ParseFile(token.NewFileSet(), "usage.go", "package example\nfunc view(){\n"+want+"\n}", 0); err != nil {
			t.Fatal(err)
		}
		d := &s.Steppers.ensure().Forms[index]
		for _, language := range []string{"zh-Hans", "en", "zh-Hans"} {
			s.locale = language
			d.localize(language)
			for _, change := range []func(){func() { d.Details.Set(!d.Details.Peek()) }, func() { d.Disabled.Set(!d.Disabled.Peek()) }, func() { d.Reduced.Set(!d.Reduced.Peek()) }, func() { d.updateCurrent(status.Failed) }, d.advance} {
				change()
				detail := s.stepperSections(index)
				if detail.BuildCode != nil || detail.resolveCode() != want {
					t.Fatalf("%s (%s): expected static compiled example", formCode, language)
				}
			}
		}
	}
	for _, language := range []string{"zh-Hans", "en"} {
		detail := stepCopy(language, "Failure")
		if !strings.Contains(detail, stepCopy(language, "Retry")) || !strings.Contains(detail, galleryText(language, "documentExample01")) {
			t.Fatalf("%s failure detail should point to the retry button in settings: %q", language, detail)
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
	completed := d.Model.StepItems()[1].ID
	d.localize("en")
	wantDetail := stepCopy("en", "Detail"+completed)
	for _, item := range d.Model.StepItems() {
		if item.ID == completed && item.Detail != wantDetail {
			t.Fatalf("advance did not keep localized detail for %q: got %q, want %q", completed, item.Detail, wantDetail)
		}
	}
	// An explicitly cleared detail key stays cleared across locale switches.
	d.detailKeys[completed] = ""
	d.update(completed, status.Done, "")
	d.localize("zh-Hans")
	for _, item := range d.Model.StepItems() {
		if item.ID == completed && item.Detail != "" {
			t.Fatal("locale restored an explicitly cleared detail")
		}
	}
	s := New()
	defer s.Close()
	s.locale = "en"
	before := s.stepperSections(5).resolveCode()
	if before != compiledExample("Stepper-06") || d.Model.StepItems()[0].Title != stepCopy("zh-Hans", "Titlelogin") {
		t.Fatal("compiled code mismatch or live model mutated")
	}
	d.InspectedID.Set("login")
	after := s.stepperSections(5).resolveCode()
	if before != after {
		t.Fatal("view feedback changed source")
	}
}

func TestStepperIconProjectionPreservesOriginalItems(t *testing.T) {
	d := newStepperDemo(1)
	d.localize("en")
	items := d.Model.StepItems()
	pay := items[2]
	if err := d.replace([]stepper.StepItem{pay, items[0]}, pay.ID); err != nil {
		t.Fatal(err)
	}
	masked := stepperItems(&d)
	if pay.Icon == nil || masked[0].Icon != pay.Icon || masked[0].Detail != "" || d.Model.StepItems()[0].Detail != pay.Detail || pay.Detail == "" {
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

func TestStepperSelectableNearbyFixedViewingStatusAndProgress(t *testing.T) {
	for _, width := range []int{390, 1440} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/Stepper-06")
			tt := newGalleryTester(t, s.View, float32(width), 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")

			d := &s.Steppers.Forms[5]
			loginBefore, ok := tt.AccessByRole(ui.RoleButton, "Login")
			if !ok {
				t.Fatal("missing Login step button")
			}
			detailsBefore, ok := tt.AccessByRole(ui.RoleCheckBox, "Show descriptions")
			if !ok {
				t.Fatal("missing Show descriptions checkbox")
			}
			if tt.HasText(galleryText("en", "documentExample02")) {
				t.Fatal("Stepper-06 should not render the distant bottom Action feedback block")
			}

			if width >= 900 {
				stepperClick(t, tt, width, 1000, "Pay")
			} else {
				stepperClick(t, tt, width, 1000, "Login")
				tt.Key(0, ui.KeyTab)
				tt.Key(0, ui.KeyTab)
				if !tt.Focused("Pay") {
					t.Fatal("Tab did not reach Pay in narrow horizontal stepper")
				}
				tt.Key(0, ui.KeyEnter)
			}
			if d.InspectedID.Peek() != "pay" || d.Model.Current() != "verify" {
				t.Fatalf("viewing Pay altered progress: inspected=%q current=%q", d.InspectedID.Peek(), d.Model.Current())
			}
			if items := d.Model.StepItems(); items[0].State != status.Done || items[1].State != status.Running || items[2].State != status.Pending {
				t.Fatalf("viewing Pay changed step states: %+v", items)
			}

			viewPay, ok := tt.AccessByRole(ui.RoleStatus, "Viewing: Pay")
			if !ok || viewPay.Offscreen {
				t.Fatalf("missing nearby Viewing: Pay status: %+v", viewPay)
			}
			statePay, ok := tt.AccessByRole(ui.RoleStatus, "Pending")
			if !ok || statePay.Offscreen {
				t.Fatalf("missing nearby Pending status tag: %+v", statePay)
			}
			if viewPay.Bounds.Y < loginBefore.Bounds.Y+loginBefore.Bounds.H || viewPay.Bounds.Y+viewPay.Bounds.H > detailsBefore.Bounds.Y {
				t.Fatalf("viewing feedback is not positioned between stepper and settings: login=%+v view=%+v details=%+v", loginBefore.Bounds, viewPay.Bounds, detailsBefore.Bounds)
			}
			if statePay.Bounds.Y+statePay.Bounds.H <= viewPay.Bounds.Y || statePay.Bounds.Y >= viewPay.Bounds.Y+viewPay.Bounds.H {
				t.Fatalf("status tag is not aligned on the same row as viewing label: view=%+v tag=%+v", viewPay.Bounds, statePay.Bounds)
			}
			loginAfter, _ := tt.AccessByRole(ui.RoleButton, "Login")
			detailsAfter, _ := tt.AccessByRole(ui.RoleCheckBox, "Show descriptions")
			if loginAfter.Bounds.Y != loginBefore.Bounds.Y || detailsAfter.Bounds.Y != detailsBefore.Bounds.Y {
				t.Fatalf("revealing viewing feedback shifted layout: login %v->%v, details %v->%v", loginBefore.Bounds.Y, loginAfter.Bounds.Y, detailsBefore.Bounds.Y, detailsAfter.Bounds.Y)
			}

			if width >= 900 {
				stepperClick(t, tt, width, 1000, "Login")
			} else {
				tt.Key(ui.Shift, ui.KeyTab)
				tt.Key(ui.Shift, ui.KeyTab)
				if !tt.Focused("Login") {
					t.Fatal("Shift+Tab did not return focus to Login")
				}
				tt.Key(0, ui.KeyEnter)
			}
			viewLogin, ok := tt.AccessByRole(ui.RoleStatus, "Viewing: Login")
			stateLogin, stateOK := tt.AccessByRole(ui.RoleStatus, "Completed")
			if !ok || !stateOK || viewLogin.Bounds.Y != viewPay.Bounds.Y || d.Model.Current() != "verify" {
				t.Fatalf("viewing Login shifted slot or changed current step: view=%+v state=%+v current=%q", viewLogin, stateLogin, d.Model.Current())
			}

			// Keyboard Tab reaches Verification and Pay while skipping disabled Done.
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Verification") {
				t.Fatal("Tab from Login did not focus Verification")
			}
			tt.Key(0, ui.KeyEnter)
			if _, ok := tt.AccessByRole(ui.RoleStatus, "Viewing: Verification"); !ok {
				t.Fatal("Enter on Verification did not update viewing label")
			}
			if _, ok := tt.AccessByRole(ui.RoleStatus, "In progress"); !ok {
				t.Fatal("Enter on Verification did not show In progress status")
			}
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Pay") {
				t.Fatal("Tab from Verification did not focus Pay")
			}
			tt.Key(0, ui.KeyTab)
			if tt.Focused("Done") {
				t.Fatal("Tab focused disabled Done step")
			}

			// Host status updates refresh the viewed step's nearby status and localize cleanly.
			stepperClick(t, tt, width, 1000, "Simulate current failure")
			if _, ok := tt.AccessByRole(ui.RoleStatus, "Failed"); !ok {
				t.Fatal("viewed Verification status did not update to Failed")
			}
			tt.SetLocale("zh-Hans")
			if _, ok := tt.AccessByRole(ui.RoleStatus, "正在查看：验证"); !ok {
				t.Fatal("viewing label did not localize to zh-Hans")
			}
			if _, ok := tt.AccessByRole(ui.RoleStatus, "失败"); !ok {
				t.Fatal("viewed status did not localize to zh-Hans")
			}

			tt.SetLocale("en")
			stepperClick(t, tt, width, 1000, "Reload example")
			if d.InspectedID.Peek() != "" {
				t.Fatal("reload did not clear inspected step")
			}
			if _, ok := tt.AccessByRole(ui.RoleStatus, "Viewing: Verification"); ok {
				t.Fatal("reload left stale viewing feedback")
			}
			detailsReload, _ := tt.AccessByRole(ui.RoleCheckBox, "Show descriptions")
			if detailsReload.Bounds.Y != detailsBefore.Bounds.Y {
				t.Fatalf("clearing viewing feedback shifted settings: %v -> %v", detailsBefore.Bounds.Y, detailsReload.Bounds.Y)
			}
		})
	}
}

func TestStepperFailureHintFollowsSettings(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components?q=Stepper-05")
	tt := newGalleryTester(t, s.View, 1440, 900, reducedMotionTesterOptions)
	tt.SetLocale("en")
	checkPreview := func() {
		t.Helper()
		if !tt.HasExactText(stepCopy("en", "FailureSummary")) || tt.HasText("Simulate retry") {
			t.Fatal("preview without settings should only describe the failure")
		}
	}
	checkPreview()
	mustClick(t, tt, "Open example")
	mustClick(t, tt, "Simulate retry")
	if tt.HasText(stepCopy("en", "Failure")) {
		t.Fatal("retry left the failure hint visible")
	}
	mustClick(t, tt, "Reload example")
	if !tt.HasExactText(stepCopy("en", "Failure")) {
		t.Fatal("reloading the detail did not restore its retry hint")
	}
	mustClick(t, tt, "View all 7")
	mustClick(t, tt, "Jump to 05 · Error Stepper")
	checkPreview()
}

func TestStepperErrorNearbyRetryFeedback(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Stepper-05")
	tt := newGalleryTester(t, s.View, 1440, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")

	d := &s.Steppers.Forms[4]
	detailsBefore, ok := tt.AccessByRole(ui.RoleCheckBox, "Show descriptions")
	if !ok {
		t.Fatal("missing Show descriptions checkbox")
	}
	stepStatus, ok := tt.AccessByRole(ui.RoleStatus, "Verification")
	failedTag, tagOK := tt.AccessByRole(ui.RoleStatus, "Failed")
	if !ok || !tagOK || stepStatus.Offscreen || failedTag.Offscreen {
		t.Fatalf("missing initial nearby failure readout: label=%+v tag=%+v", stepStatus, failedTag)
	}
	if stepStatus.Bounds.Y+stepStatus.Bounds.H > detailsBefore.Bounds.Y {
		t.Fatalf("nearby status readout is not above settings: status=%+v details=%+v", stepStatus.Bounds, detailsBefore.Bounds)
	}

	stepperClick(t, tt, 1440, 1000, "Simulate retry")
	verify := d.Model.StepItems()[1]
	if verify.State != status.Running || verify.Detail != stepCopy("en", "Detailverify") {
		t.Fatalf("retry did not restore step detail: state=%v detail=%q", verify.State, verify.Detail)
	}
	if tt.HasText(stepCopy("en", "Updating")) {
		t.Fatal("Stepper-05 retry should not display host-simulation boilerplate in the step")
	}
	runningTag, ok := tt.AccessByRole(ui.RoleStatus, "In progress")
	if !ok || runningTag.Bounds.Y != failedTag.Bounds.Y {
		t.Fatalf("retry did not update nearby status tag in place: before=%+v after=%+v", failedTag.Bounds, runningTag.Bounds)
	}

	// Nearby retry feedback remains visible when inline descriptions are hidden.
	mustClick(t, tt, "Show descriptions")
	stepperClick(t, tt, 1440, 1000, "Simulate current failure")
	if _, ok := tt.AccessByRole(ui.RoleStatus, "Failed"); !ok {
		t.Fatal("nearby Failed tag disappeared when descriptions were hidden")
	}
	stepperClick(t, tt, 1440, 1000, "Simulate retry")
	if _, ok := tt.AccessByRole(ui.RoleStatus, "In progress"); !ok {
		t.Fatal("nearby In progress tag did not update on retry while descriptions were hidden")
	}

	// Advancing updates the nearby status readout and translates cleanly.
	stepperClick(t, tt, 1440, 1000, "Simulate completion and advance")
	if pay := d.Model.StepItems()[2]; pay.Detail != stepCopy("en", "Detailpay") {
		t.Fatalf("advance on Stepper-05 overwrote Pay detail with %q", pay.Detail)
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, "Pay"); !ok {
		t.Fatal("nearby readout did not follow active step Pay")
	}
	tt.SetLocale("zh-Hans")
	if _, ok := tt.AccessByRole(ui.RoleStatus, "支付"); !ok {
		t.Fatal("nearby active step did not localize to zh-Hans")
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, "处理中"); !ok {
		t.Fatal("nearby status tag did not localize to zh-Hans")
	}
}

func TestStepperDotsStayLevelWhenScrollbarAppears(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Stepper-07")
	tt := newGalleryTester(t, s.View, 1440, 900)
	level := func() float32 {
		t.Helper()
		tt.Frame()
		for _, step := range tt.AccessAll() {
			if step.Role == ui.RoleListItem && step.Current == ui.CurrentStep {
				return step.Bounds.Y
			}
		}
		t.Fatal("current step missing")
		return 0
	}
	top := level()
	tt.Resize(1024, 900)
	if got := level(); got != top {
		t.Fatalf("scrollbar moved the dot row from %g to %g", top, got)
	}
}
