package toolbar_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

func TestToolbarZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	st := toolbar.NewState()
	t.Cleanup(st.Dismiss)

	groups := []toolbar.Group{
		{
			ID:    "primary",
			Label: "Primary",
			Items: []toolbar.Item{
				{ID: "run", Label: "Run checks", Icon: icons.Play(), ShowLabel: true},
				{ID: "branch", Label: "Switch branch", Icon: icons.GitBranch(), ShowLabel: true},
			},
		},
		{
			ID:    "extra",
			Label: "More",
			Items: []toolbar.Item{
				{ID: "logs", Label: "Export logs", Icon: icons.Download(), ShowLabel: true},
				{ID: "archive", Label: "Archive run", Icon: icons.Trash(), ShowLabel: true, Danger: true},
			},
		},
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				toolbar.Toolbar(st, groups, toolbar.Options{
					Label:     prop.Str("Workspace actions"),
					MoreLabel: prop.Str("More actions"),
					Width:     240,
					Chrome:    true,
					OnAction:  func(string) {},
				}).Key("toolbar-idle")
			})
		})
	}, testkit.WithSize(420, 320))
	h.SetLocale("en")

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Open the overflow menu, verify an overflow item appears and settles with zero idle repaints, then unmount while open.
	h.MustClick("More actions")
	testkit.Settle(t, h, 120)
	if !h.HasText("Archive run") {
		t.Fatal("Toolbar overflow menu did not open before idle/unmount check")
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
	st.Dismiss()
}
