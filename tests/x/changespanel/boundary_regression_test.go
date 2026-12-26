package changespanel_test

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/changespanel"
)

func TestChangesPanelNonFiniteDimensions(t *testing.T) {
	posInf := float32(math.Inf(1))
	var changesState changespanel.State
	changesPrefs := changespanel.Prefs{IndexWidth: posInf}
	changesData := changespanel.Data{
		Scope: changespanel.ScopeUncommitted,
		Files: []changespanel.File{
			{Path: "pkg/a.go", Revision: "r1", Added: 2, Deleted: 1, OldText: "a\n", NewText: "b\n"},
		},
	}
	ctt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}))
		changespanel.Panel(&changesState, ui.NewSignal(&changesData), changespanel.Options{
			Prefs: &changesPrefs,
			Width: 720,
		})
	}, 720, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	ctt.SetLocale("en")
	ctt.Frame()
	if !ctt.HasText("a.go") {
		t.Fatalf("Panel failed to render with +Inf IndexWidth, texts=%v", ctt.Texts())
	}
}
