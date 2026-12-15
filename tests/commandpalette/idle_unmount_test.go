package commandpalette_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestCommandPaletteZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	st := commandpalette.NewState()

	scopes := []commandpalette.Scope{
		{ID: "", Label: "All"},
		{ID: "files", Label: "Files"},
		{ID: "actions", Label: "Actions"},
	}
	items := []commandpalette.Item{
		{ID: "readme", Label: "Open README", Group: "Files", Scope: "files", Icon: icons.Terminal(), Shortcut: []string{"G", "R"}},
		{ID: "deploy", Label: "Run build", Group: "Actions", Scope: "actions", Icon: icons.Sparkles(), Detail: "Compile project"},
		{ID: "settings", Label: "Open settings", Group: "Actions", Scope: "actions", Shortcut: []string{"G", "S"}},
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			ui.Button("Outside").Key("outside")
			ui.Show(mounted, func() {
				commandpalette.Palette(st, items, commandpalette.Options{
					Title:       prop.Str("Command palette"),
					Placeholder: prop.Str("Search commands..."),
					Scopes:      func() []commandpalette.Scope { return scopes },
					OnChoose:    func(string) {},
				}).Key("commandpalette-idle")
			})
		})
	}, testkit.WithSize(720, 520))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Open palette, switch scope and filter query, then close and verify return to zero idle repaints.
	st.Open.Set(true)
	h.SettleFrames(4)
	if !h.HasText("Open README") {
		t.Fatal("CommandPalette did not open")
	}
	st.Scope.Set("actions")
	st.Query.Set("build")
	h.SettleFrames(4)
	if !h.HasText("Run build") {
		t.Fatal("CommandPalette did not show filtered scoped item")
	}
	st.Open.Set(false)
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Reopen palette and verify clean unmount while open and focused.
	st.Open.Set(true)
	h.SettleFrames(2)
	testkit.AssertCleanUnmount(t, h, mounted)
}
