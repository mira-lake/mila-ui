package changespanel_test

import (
	"testing"

	"github.com/mira-lake/mila-ui/x/changespanel"
)

func TestReviewVisibleProgress(t *testing.T) {
	d := changespanel.Data{Files: []changespanel.File{{Path: "a"}, {Path: "b", IsTest: true}}}
	var st changespanel.State
	st.SetViewed("a", "", true)
	prefs := &changespanel.Prefs{HideTests: true}
	tt, _ := reviewPanel(t, &st, &d, prefs, changespanel.Options{})
	if !tt.HasText("Reviewed 1/1") {
		t.Errorf("hidden tests in progress: %v", tt.Texts())
	}
	if _, ok := tt.AccessNamed("Reviewed 1/1 · 1 file hidden"); !ok {
		t.Error("missing hidden count")
	}
	prefs.HideTests = false
	st.Refresh()
	tt.Frame()
	if !tt.HasText("Reviewed 1/2") {
		t.Errorf("lost full count: %v", tt.Texts())
	}
}
