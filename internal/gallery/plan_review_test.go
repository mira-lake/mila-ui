package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestPlanReviewWorkflow(t *testing.T) {
	st := New()
	t.Cleanup(st.Close)
	st.ComponentsOnly = true
	st.RestoreBrowserLocation("#components/PlanReview-01")
	tt := newGalleryTester(t, st.View, 1510, 1060, reducedMotionTesterOptions)
	tt.SetLocale("en")
	tt.Frame()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	wait := func() {
		for range 20 {
			tt.Advance(350 * time.Millisecond)
			tt.Frame()
		}
	}
	if !tt.HasText("Which fields should we save?") || !tt.HasText("Edited · Compare") {
		t.Fatal("missing sample review")
	}
	if !tt.HasText("export.go") || tt.HasText("lastOffset") {
		t.Fatal("expected the first read before the search")
	}
	wait()
	if !tt.HasText("progress.go") || !tt.HasText("lastOffset") {
		t.Fatal("missing inspection tools")
	}
	click("Open plan")
	wait()
	if !tt.HasText("Record progress") {
		t.Fatal("missing plan")
	}
	click("Ask AI to revise")
	wait()
	if !tt.HasText("Revision requested") {
		t.Fatal("missing history")
	}
	if !tt.HasText("Recovery drill") || !tt.HasText("v2") {
		t.Fatal("new version did not replace the open panel")
	}
	click("Run plan")
	wait()
	if head, ok := tt.AccessByRole(ui.RoleDisclosure, "Plan Resume interrupted exports Execution started"); !ok || head.Expanded {
		t.Fatal("missing collapsed result")
	}
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, "Edit export.go Done"); !ok {
		t.Fatal("missing completed edit")
	}
	click("Allow")
	if !tt.HasText("Both reconnect tests passed.") {
		t.Fatal("missing command result")
	}
	click("Replay")
	if tt.HasText("Both reconnect tests passed.") || st.planReview.step.Peek() != readExport || st.planReview.open.Peek() != nil {
		t.Fatal("replay retained the prior execution")
	}
	wait()
	click("Run plan")
	wait()
	click("Reject")
	if !tt.HasText("Command skipped. No tests were run.") || tt.HasText("Both reconnect tests passed.") {
		t.Fatal("missing rejected command result")
	}
	click("Replay")
	if tt.HasText("Command skipped. No tests were run.") {
		t.Fatal("retained rejected command")
	}
	discarded := st.planReview
	click("Replay")
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if discarded.step.Peek() != readExport || st.planReview.step.Peek() != readProgress {
		t.Fatal("only the mounted conversation should advance")
	}
}

func TestPlanReviewWorkbench(t *testing.T) {
	st := New()
	t.Cleanup(st.Close)
	st.ComponentsOnly = true
	st.RestoreBrowserLocation("#components/PlanReview-01")
	tt := newGalleryTester(t, st.View, 1720, 1100, reducedMotionTesterOptions)
	tt.SetLocale("en")
	settle := func() {
		for range 5 {
			tt.Frame()
		}
	}
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		settle()
	}
	settle()
	if _, ok := tt.AccessByRole(ui.RoleSplitter, "Navigation divider"); !ok {
		t.Fatal("missing conversation list")
	}
	for range 4 {
		tt.Advance(400 * time.Millisecond)
		tt.Frame()
	}
	click("Open plan")
	if _, ok := tt.AccessByRole(ui.RoleSplitter, "Tool divider"); !ok {
		t.Fatal("missing plan divider")
	}
	demo := st.planReview
	if demo == nil || demo.open.Peek() == nil {
		t.Fatal("missing current review")
	}
	click("Original-size preview")
	if st.planReview != demo || !tt.HasText("Back to details") || demo.open.Peek() == nil {
		t.Fatal("preview lost the open plan")
	}
	for range 20 {
		tt.Advance(350 * time.Millisecond)
		tt.Frame()
	}
	if !tt.HasText("Record progress") {
		t.Fatal("preview lost the streaming plan")
	}
	click("Back to details")
	if st.planReview != demo || demo.open.Peek() == nil || !tt.HasText("Record progress") {
		t.Fatal("return lost the review")
	}
	tt.Resize(1280, 1100)
	settle()
	if _, ok := tt.AccessByRole(ui.RoleSplitter, "Navigation divider"); ok {
		t.Fatal("session list did not collapse")
	}
	if _, ok := tt.AccessByRole(ui.RoleSplitter, "Tool divider"); !ok {
		t.Fatal("expected two panes")
	}
	click("Toggle conversations")
	if _, ok := tt.AccessByRole(ui.RoleSplitter, "Tool divider"); ok || !tt.HasText("Record progress") {
		t.Fatal("a narrow review must cover the conversation")
	}
	click("Close panel")
	tt.Resize(1720, 1100)
	settle()
	if field, ok := tt.AccessByRole(ui.RoleTextField, "Message"); !ok || field.Bounds.W > 600 {
		t.Fatalf("missing or unbounded composer: %+v", field)
	}
}

func TestPlanOverlayBlocksConversation(t *testing.T) {
	st := New()
	t.Cleanup(st.Close)
	st.ComponentsOnly = true
	st.RestoreBrowserLocation("#components/PlanReview-01")
	tt := newGalleryTester(t, st.View, 519, 900, reducedMotionTesterOptions)
	tt.SetLocale("en")
	for range 24 {
		tt.Advance(350 * time.Millisecond)
		tt.Frame()
	}
	if err := tt.Click("Open plan"); err != nil {
		t.Fatal(err)
	}
	for range 5 {
		tt.Frame()
	}
	if !tt.HasText("Record progress") {
		t.Fatal("missing plan")
	}
	for range 10 {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		for _, label := range []string{"Reject", "Run plan", "Message", "Open plan"} {
			if tt.Focused(label) {
				t.Fatalf("focus reached %s behind plan", label)
			}
		}
	}
}
