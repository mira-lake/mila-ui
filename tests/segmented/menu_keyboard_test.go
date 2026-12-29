package segmented_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/segmented"
)

func TestSegmentedNavigationFromMenuTrigger(t *testing.T) {
	selected, open := ui.NewSignal("chat"), ui.NewSignal(false)
	var changes []string
	h := testkit.New(t, func() {
		segmented.Segmented(selected, []segmented.SegmentOption{
			{ID: "chat", Label: "Chat"},
			{
				ID: "terminal", Label: "Terminal", MenuOpen: open, MenuLabel: "Mode",
				RenderMenu: func(m *ui.MenuParts) {
					m.Popup(func(panel ui.Element) {
						panel.Style(testMenuPanelStyle(120))
						m.Item().Label("Shell").OnClick(func() {
							selected.Set("terminal")
							changes = append(changes, "shell")
						}).Children(func() { ui.Text("Shell") })
					})
				},
			},
		}, segmented.Options{OnChange: func(id string) { changes = append(changes, id) }})
	}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))

	h.MustClick("Mode")
	h.MustClick("Shell")
	if open.Peek() || !h.Focused("Mode") {
		t.Fatal("menu did not return focus to trigger")
	}
	h.Key(0, ui.KeyHome)
	if !h.Focused("Chat") || selected.Peek() != "chat" || !slices.Equal(changes, []string{"shell", "chat"}) {
		t.Fatalf("Home: selected=%q changes=%v", selected.Peek(), changes)
	}
	h.MustFocus("Mode")
	h.Key(0, ui.KeyEnd)
	if !h.Focused("Terminal") || selected.Peek() != "terminal" || !slices.Equal(changes, []string{"shell", "chat", "terminal"}) {
		t.Fatalf("End: selected=%q changes=%v", selected.Peek(), changes)
	}
}
