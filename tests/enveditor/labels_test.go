package enveditor_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/enveditor"
)

func TestTranslatedHeaderKeepsRowFocusAndUndo(t *testing.T) {
	var state enveditor.State
	rows := ui.NewSignalFunc([]enveditor.Variable{{ID: "a", Key: "A", Value: "initial"}}, nil)
	mounts := 0
	tt := testkit.New(t, func() {
		mounts++
		c := ui.Current()
		enveditor.Editor(&state, rows, enveditor.Options{
			Environment: true, Title: "static title", Description: "static description",
			TitleFunc: func() string {
				if c.Locale() == "en" {
					return "Environment"
				}
				return "环境"
			},
			DescriptionFunc: func() string {
				if c.Locale() == "en" {
					return "Local variables"
				}
				return ""
			},
			OnChange: func(next []enveditor.Variable) { rows.Set(next) },
		})
	}, testkit.WithSize(680, 500)).Tester
	tt.SetLocale("en")
	if !tt.HasText("Environment") || !tt.HasText("Local variables") || tt.HasText("static title") || tt.HasText("static description") {
		t.Fatal("the reactive labels did not override the initial text")
	}
	click(t, tt, "Variable value 1")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("edited")
	if rows.Peek()[0].Value != "edited" {
		t.Fatal("edit was not adopted")
	}
	before := mounts
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !tt.HasText("环境") || tt.HasText("Local variables") || !tt.Focused("变量值 1") || mounts != before {
		t.Fatalf("translation changed the mounted editor: mounts %d to %d, texts %q", before, mounts, tt.Texts())
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if got := rows.Peek()[0].Value; got != "initial" {
		t.Fatalf("undo restored %q", got)
	}
	tt.SetLocale("en")
	if !tt.HasText("Local variables") || !tt.Focused("Variable value 1") {
		t.Fatal("the description did not return with the focused row")
	}
}
