package sidebar_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestActionRowBehaviorAndModes(t *testing.T) {
	modes := []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack}
	for _, mode := range modes {
		clicks := 0
		selected := false
		disabled := false
		var data hostChanges
		tt := testkit.New(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
			ui.Column().Style(s.Width(240), s.Padding(8)).Children(func() {

				sidebar.ActionRow("新会话", icons.SquarePen(), sidebar.ActionRowOptions{
					SelectedFunc: func() bool { data.track(); return selected },
					DisabledFunc: func() bool { data.track(); return disabled },
					Tooltip:      "新建会话",
					Trailing: func() {
						ui.Text("Ctrl+N").Style(s.SingleLine(true))
					},
					OnClick: func() {
						clicks++
						selected = !selected
						data.refresh()
					},
				})
			})
		}, testkit.WithoutTheme(), testkit.WithSize(280, 120)).Tester

		row, ok := tt.AccessByRole(ui.RoleButton, "新会话")
		if !ok {
			t.Fatalf("mode=%v missing ActionRow button", mode)
		}
		if row.Bounds.H != 32 {
			t.Fatalf("mode=%v ActionRow height = %.0f, want 32", mode, row.Bounds.H)
		}
		if !tt.HasText("Ctrl+N") {
			t.Fatalf("mode=%v missing trailing slot content", mode)
		}
		if err := tt.Click("新会话"); err != nil {
			t.Fatalf("mode=%v click ActionRow: %v", mode, err)
		}
		if clicks != 1 || !selected {
			t.Fatalf("mode=%v clicks=%d selected=%v, want 1/true", mode, clicks, selected)
		}
		row, _ = tt.AccessByRole(ui.RoleButton, "新会话")
		if !row.Checked {
			t.Fatalf("mode=%v expected Checked=true after click, got %+v", mode, row)
		}

		disabled = true
		data.publish()
		tt.Frame()
		_ = tt.Click("新会话")
		if clicks != 1 {
			t.Fatalf("mode=%v disabled ActionRow fired click (%d)", mode, clicks)
		}
	}
}
