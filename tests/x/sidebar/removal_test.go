package sidebar_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func TestClearFiltersReturnsToMenu(t *testing.T) {
	h := testkit.New(t, func() {
		sidebar.WorkspaceSectionBar(&sidebar.WorkspaceFilterState{}, []sidebar.WorkspaceProject{{ID: "p", Label: "Core"}}, sidebar.WorkspaceSectionBarOptions{
			Title:       prop.Str("Projects"),
			Collapsible: true,
			Prefs:       &sidebar.WorkspacePrefs{HideHibernated: true},
		})
	}, testkit.WithSize(640, 640), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(4)

	h.MustFocus("Clear filters")
	h.Key(0, ui.KeyEnter)
	h.SettleFrames(4)
	if !h.Focused("View and filter") {
		t.Fatal("expected focus on View and filter")
	}
}
