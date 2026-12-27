package threadpanel_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestPanelHeaderOverflowReachable(t *testing.T) {
	for _, mode := range []string{"keyboard", "wheel", "resize"} {
		t.Run(mode, func(t *testing.T) {
			tabs := workbenchPanelTabs("en")
			active := ui.NewSignal("")
			width := float32(136)
			if mode == "resize" {
				width = 720
			}
			tt := panelTester(t, func() {
				threadpanel.PanelHeader(active, tabs, threadpanel.PanelHeaderOptions{
					OnSelect:      func(id string) { active.Set(id) },
					OnCollapse:    func() {},
					CollapseLabel: prop.Str("Hide inspector"),
				})
			}, width, 60, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			settle := func() { tt.Frame(); tt.Frame() }
			settle()
			bounds := func(label string) ui.Rect {
				info, ok := tt.AccessByRole(ui.RoleButton, label)
				if !ok {
					t.Fatalf("missing button %s", label)
				}
				return info.Bounds
			}
			if mode == "wheel" {
				tt.Wheel(bounds("Overview").Center(), 400, 0, false, 0)
				settle()
			} else {
				for range tabs {
					tt.Key(0, ui.KeyTab)
					settle()
				}
				if !tt.Focused("Git") {
					t.Fatal("Tab did not focus Git")
				}
				if mode == "resize" {
					tt.Resize(136, 60)
					settle()
				}
			}
			tail, collapse := bounds("Git"), bounds("Hide inspector")
			if tail.X < 0 || tail.W < button.Compact.Height() || tail.X+tail.W > collapse.X || collapse.X+collapse.W > 136 {
				t.Fatalf("last tab clipped or overlaps collapse: %v, collapse %v", tail, collapse)
			}
			if mode == "wheel" {
				tt.ClickAt(tail.Center())
			} else {
				tt.Key(0, ui.KeyEnter)
			}
			settle()
			if active.Peek() != "git" {
				t.Fatalf("selected %q, want git", active.Peek())
			}
			if mode == "wheel" {
				tt.Wheel(tail.Center(), -400, 0, false, 0)
			} else {
				for i := 1; i < len(tabs); i++ {
					tt.Key(ui.Shift, ui.KeyTab)
					settle()
				}
			}
			settle()
			if head := bounds("Overview"); head.X < 0 || head.W < button.Compact.Height() || head.X+head.W > collapse.X {
				t.Fatalf("first tab clipped after return: %v", head)
			}
		})
	}
}

func TestPanelHeaderRevealsRetainedFocusAfterInsert(t *testing.T) {
	tabs := workbenchPanelTabs("en")
	live := ui.NewSignalFunc(tabs, slices.Equal)
	tt := panelTester(t, func() {
		threadpanel.PanelHeader("", live, threadpanel.PanelHeaderOptions{
			OnSelect:      func(string) {},
			OnCollapse:    func() {},
			CollapseLabel: prop.Str("Hide inspector"),
		})
	}, 136, 60, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	settle := func() { tt.Frame(); tt.Frame() }
	settle()
	for range tabs {
		tt.Key(0, ui.KeyTab)
		settle()
	}
	check := func() {
		t.Helper()
		git, ok := tt.AccessByRole(ui.RoleButton, "Git")
		collapse, hasCollapse := tt.AccessByRole(ui.RoleButton, "Hide inspector")
		if !ok || !hasCollapse || !tt.Focused("Git") || git.Bounds.W < button.Compact.Height() || git.Bounds.X+git.Bounds.W > collapse.Bounds.X {
			t.Fatalf("Git should retain focus and remain fully visible: focused=%t bounds=%v collapse=%v", tt.Focused("Git"), git.Bounds, collapse.Bounds)
		}
	}
	check()
	extra := threadpanel.PanelTab{ID: "extra", Label: "Extra", Icon: tabs[0].Icon}
	inserted := append([]threadpanel.PanelTab{extra}, tabs...)
	live.Set(inserted)
	settle()
	check()

	// Reordering changes neither the number of slots nor the total label width.
	last := len(inserted) - 1
	live.Set(append([]threadpanel.PanelTab{inserted[last]}, inserted[:last]...))
	settle()
	check()
}
