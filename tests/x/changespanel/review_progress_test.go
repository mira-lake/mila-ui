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

func TestReviewAllFilesHidden(t *testing.T) {
	d := changespanel.Data{Files: []changespanel.File{{Path: "a", IsTest: true}}}
	tt, _ := reviewPanel(t, &changespanel.State{}, &d, &changespanel.Prefs{HideTests: true}, changespanel.Options{})
	if _, ok := tt.AccessNamed("Reviewed 0/0 · 1 file hidden"); !ok {
		t.Fatalf("no hidden count: %v", tt.Texts())
	}
}

func TestReviewStagingRequiresEvidence(t *testing.T) {
	for _, change := range []string{"empty", "kind", "rename"} {
		t.Run(change, func(t *testing.T) {
			f := changespanel.File{Path: "a", Kind: changespanel.FileRenamed, OldPath: "old", NewText: "after"}
			if change == "empty" {
				f = changespanel.File{Path: "a", Kind: changespanel.FileBinary}
			}
			var st changespanel.State
			tt, src := reviewPanel(t, &st, &changespanel.Data{Files: []changespanel.File{f}, AllowStaging: true}, &changespanel.Prefs{}, changespanel.Options{})
			if err := tt.Click("Mark as viewed: a"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !tt.HasText("Reviewed 1/1") {
				t.Fatal("initial mark missing")
			}
			f.Staged = true
			switch change {
			case "kind":
				f.Kind = changespanel.FileAdded
			case "rename":
				f.OldPath = "other"
			}
			src.Set(&changespanel.Data{Files: []changespanel.File{f}, AllowStaging: true})
			tt.Frame()
			if !tt.HasText("Reviewed 0/1") {
				t.Error("unverified move inherited mark")
			}
		})
	}
}
