package sidebar_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/sidebar"
)

func TestSidebarCommandsAndNativeDisclosureMotion(t *testing.T) {
	selected, calls, activations := "a", 0, 0
	nodes := []sidebar.SidebarNode{{ID: "project", Label: "Project", Expanded: true, Children: []sidebar.SidebarNode{
		{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"},
		{ID: "more", Label: "Show more", OnActivate: func() { activations++ }},
	}}, {ID: "next", Label: "Next"}}
	var data hostChanges
	tt := testkit.New(t, func() {
		sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
			data.track()
			return nodes
		}, sidebar.Options{
			SelectedID:    func() string { data.track(); return selected },
			SelectOnFocus: true, TreeGuides: true, HideDisclosure: true, AnimateChanges: true,
			OnSelect: func(id string) { defer data.refresh(); selected = id; calls++ },
		}).Style(style.Width(320)).Style(style.Height(360))
	}, testkit.WithoutTheme(), testkit.WithSize(340, 380)).Tester
	if err := tt.Click("Alpha"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	if selected != "b" || calls != 1 {
		t.Fatal("native focus navigation did not select the next destination")
	}
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("Show more") || selected != "b" || calls != 1 || activations != 0 {
		t.Fatal("focusing the command navigated or activated it")
	}
	tt.Key(0, ui.KeyEnter)
	if activations != 1 || selected != "b" || calls != 1 {
		t.Fatal("command activation leaked into navigation")
	}
	if err := tt.Click("Project"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.Find("Beta"); ok {
		t.Fatal("the exiting native copy still exposed an input target")
	}
	tt.Advance(80 * time.Millisecond)
	midway := bytes.Clone(tt.Image().Pix)
	if !tt.FrameRequested() {
		t.Fatal("collapse had no finite animation")
	}
	tt.Advance(250 * time.Millisecond)
	if bytes.Equal(midway, tt.Image().Pix) || tt.FrameRequested() {
		t.Fatal("collapse did not finish or kept scheduling frames")
	}
	for range 5 {
		if err := tt.Click("Project"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(30 * time.Millisecond)
	}
	tt.Advance(300 * time.Millisecond)
	if !nodes[0].Expanded || selected != "b" || calls != 1 {
		t.Fatal("reversing disclosure lost caller state")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	if err := tt.Click("Project"); err != nil {
		t.Fatal(err)
	}
	if tt.FrameRequested() || nodes[0].Expanded {
		t.Fatal("reduced motion kept a disclosure animation")
	}
}
