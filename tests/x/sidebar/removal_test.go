package sidebar_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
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

func TestClearFiltersRespectsPostedBlur(t *testing.T) {
	var st sidebar.WorkspaceFilterState
	prefs := sidebar.WorkspacePrefs{HideHibernated: true}
	blurs, enters := 0, 0

	h := testkit.New(t, func() {
		c := ui.Current()

		ui.Shortcut(0, ui.KeyEnter, func() {
			enters++
		})

		sidebar.WorkspaceSectionBar(
			&st,
			[]sidebar.WorkspaceProject{{ID: "p", Label: "Project"}},
			sidebar.WorkspaceSectionBarOptions{
				Prefs: &prefs,
				OnClearFilters: func() {
					c.Post(func() {
						c.Blur()
						blurs++
					})
				},
			},
		).Style(s.Width(320))
	}, testkit.WithSize(640, 640), testkit.WithReduceMotion(true))

	h.SetLocale("en")
	h.SettleFrames(4)
	h.MustFocus("Clear filters")

	h.Key(0, ui.KeySpace)
	h.SettleFrames(4)

	if blurs != 1 || prefs.HideHibernated || enters != 0 {
		t.Fatal("clear or blur failed")
	}

	focused := h.Focused("View and filter")

	h.Key(0, ui.KeyEnter)
	h.SettleFrames(4)

	if focused || enters != 1 || st.ViewMenuOpen {
		t.Fatalf("focused=%t shortcut=%d menu=%t",
			focused, enters, st.ViewMenuOpen)
	}
}
