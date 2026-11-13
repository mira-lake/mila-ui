package gallery

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/status"
)

func TestProjectNavigationCompositionAndEvidence(t *testing.T) {
	for _, width := range []int{390, 1440} {
		for _, dark := range []bool{false, true} {
			s := New()
			s.ComponentsOnly, s.Dark = true, dark
			s.RestoreBrowserLocation("#components/ProjectNavigation-01")
			tt := ui.NewTesterWith(s.View, width, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			d := &s.Sidebar.Forms[projectNavigationFormIndex]
			if !tt.HasText("studio-app") || !tt.HasText("侧栏留白与层级") {
				t.Fatal("project/conversation composition is absent")
			}
			if r, ok := tt.Find("studio-app"); ok {
				tt.Move(r.X+r.W/2, r.Y+r.H/2)
			} else {
				t.Fatal("project missing")
			}
			if err := tt.Click("新建会话 · studio-app"); err != nil {
				t.Fatal(err)
			}
			if d.Last != "new · project-studio" || !d.Nodes[0].Expanded || d.Changes != 0 {
				t.Fatal("project action folded or selected its row")
			}
			if r, ok := tt.Find("设计记录与整理"); ok {
				tt.Move(r.X+r.W/2, r.Y+r.H/2)
			} else {
				t.Fatal("conversation missing")
			}
			if err := tt.Click("归档 · 设计记录与整理"); err != nil {
				t.Fatal(err)
			}
			if d.Archives["conversation-notes"].Phase() != button.UndoPending || d.Last != "new · project-studio" || d.Selected != "conversation-spacing" || !d.Observations["conversation-notes"].Unread {
				t.Fatal("archive action changed selection or acknowledged unread")
			}
			if err := tt.Click("撤销归档 · 设计记录与整理"); err != nil {
				t.Fatal(err)
			}
			if s.Sidebar.Previews[projectNavigationFormIndex].Last != "" {
				t.Fatal("detail actions leaked into the card preview")
			}
			original := d.Observations["conversation-guide"]
			delete(d.Observations, "conversation-guide")
			if err := tt.Click("docs-site"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if r, ok := tt.Find("使用指南"); ok {
				tt.Move(r.X+r.W/2, r.Y+r.H/2)
			} else {
				t.Fatalf("expanded=%t label=%q", d.Nodes[1].Expanded, d.ItemLabels["conversation-guide"])
			}
			if err := tt.Click("归档 · 使用指南"); err != nil {
				t.Fatal(err)
			}
			if d.Archives["conversation-guide"].Phase() != button.UndoPending || d.Selected != "conversation-spacing" {
				t.Fatal("a conversation without observations lost its archive action")
			}
			if err := tt.Click("撤销归档 · 使用指南"); err != nil {
				t.Fatal(err)
			}
			if _, ok := tt.Find("新建会话 · 使用指南"); ok {
				t.Fatal("unknown conversation exposed a project action")
			}
			if err := tt.Click("docs-site"); err != nil {
				t.Fatal(err)
			}
			d.Observations["conversation-guide"] = original
			tt.Frame()
			tt.Move(float32(width)-2, 60)
			shot(t, tt, fmt.Sprintf("project-list-%d-dark-%t-rest", width, dark))
			row, _ := tt.AccessByRole(ui.RoleTreeItem, "studio-app")
			tt.Move(row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2)
			shot(t, tt, fmt.Sprintf("project-list-%d-dark-%t-project-hover", width, dark))
			r, ok := tt.Find("设计记录与整理")
			if !ok {
				t.Fatal("conversation missing after actions")
			}
			tt.Move(r.X+r.W/2, r.Y+r.H/2)
			shot(t, tt, fmt.Sprintf("project-list-%d-dark-%t-session-hover", width, dark))
			s.Close()
		}
	}
}

func TestProjectNavigationStatusPaintsWithoutRebuildAndStopsHidden(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ProjectNavigation-01")
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) { builds++; s.View(c) }, 1280, 900)
	tt.Advance(time.Second)
	before := builds
	tt.Advance(2 * time.Second)
	if builds != before || !tt.FramePending() {
		t.Fatal("the composed running status stopped or rebuilt the view")
	}
	s.RestoreBrowserLocation("#components/Sidebar-07")
	tt.Frame()
	tt.Advance(time.Second)
	before = builds
	tt.Advance(time.Second)
	if builds != before || tt.FramePending() {
		t.Fatal("hidden project list kept requesting frames")
	}
}

func TestProjectNavigationArchiveUndoAndLifecycle(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ProjectNavigation-01")
	tt := ui.NewTesterWith(s.View, 1440, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	d := &s.Sidebar.Forms[projectNavigationFormIndex]
	reveal := func() {
		t.Helper()
		r, ok := tt.Find("复核组件交互")
		if !ok {
			t.Fatal("conversation missing")
		}
		tt.Move(r.X+r.W/2, r.Y+r.H/2)
	}
	start := func() {
		t.Helper()
		reveal()
		if err := tt.Click("归档 · 复核组件交互"); err != nil {
			t.Fatal(err)
		}
	}
	state := func() *button.UndoButtonState { return d.Archives["conversation-review"] }
	start()
	tt.Move(1438, 60)
	tt.Advance(time.Second)
	if state().Phase() != button.UndoPending || d.Last != "" {
		t.Fatal("pointer leave canceled or committed the undo window")
	}
	shot(t, tt, "archive-pending-outside")
	if err := tt.Click("撤销归档 · 复核组件交互"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(3 * time.Second)
	if state().Phase() != button.UndoIdle || d.Last != "" || d.Selected != "conversation-spacing" {
		t.Fatal("undo committed or changed navigation")
	}
	start()
	if err := tt.Click("studio-app"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(3 * time.Second)
	if state().Phase() != button.UndoIdle || d.Last != "" {
		t.Fatal("collapsed project submitted its hidden archive")
	}
	if err := tt.Click("studio-app"); err != nil {
		t.Fatal(err)
	}
	start()
	d.Disabled = true
	tt.Frame()
	tt.Advance(3 * time.Second)
	if state().Phase() != button.UndoIdle || d.Last != "" {
		t.Fatal("disabled archive committed")
	}
	d.Disabled = false
	tt.Frame()
	reveal()
	// Focusing the selected row then moving down uses the native tree keyboard path.
	if err := tt.Click("侧栏留白与层级"); err != nil {
		t.Fatal(err)
	}
	beforeKeyboard := d.Last
	tt.Move(1438, 60)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if state().Phase() != button.UndoPending {
		t.Fatal("keyboard did not start archive")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(3 * time.Second)
	if state().Phase() != button.UndoIdle || d.Last != beforeKeyboard || d.Selected != "conversation-spacing" {
		t.Fatal("keyboard undo committed or navigated")
	}
	start()
	tt.Advance(2499 * time.Millisecond)
	if state().Phase() != button.UndoPending {
		t.Fatal("archive submitted early")
	}
	tt.Advance(time.Millisecond)
	if state().Phase() != button.UndoSucceeded || d.Last != "archive · conversation-review" || !tt.HasText("复核组件交互") {
		t.Fatal("archive lost its receipt or removed before feedback")
	}
	shot(t, tt, "archive-success")
	tt.Advance(600 * time.Millisecond)
	tt.Advance(time.Millisecond)
	_, reviewShown := tt.Find("复核组件交互")
	_, selectedShown := tt.Find("侧栏留白与层级")
	if reviewShown || len(d.Nodes[0].Children) != 2 || !selectedShown || d.Selected != "conversation-spacing" {
		t.Fatalf("archive exit: visible=%t children=%d selected=%s removed=%v", reviewShown, len(d.Nodes[0].Children), d.Selected, d.Archived)
	}
	if err := tt.Click(holdCopy("zh-Hans", "Reset")); err != nil {
		t.Fatal(err)
	}
	_, restored := tt.Find("复核组件交互")
	if len(d.Nodes[0].Children) != 3 || !restored || len(d.Archived) != 0 {
		t.Fatal("reset did not restore the demonstration")
	}
}

func TestProjectNavigationUnreadIsIndependentOfExecutionAndSelection(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprintf("dark=%t", dark), func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly, s.Dark = true, dark
			s.RestoreBrowserLocation("#components/ProjectNavigation-01")
			tt := ui.NewTesterWith(s.View, 1440, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			d := &s.Sidebar.Forms[projectNavigationFormIndex]
			title := "侧栏留白与层级"
			row, ok := tt.AccessByRole(ui.RoleTreeItem, title+" · 正在执行 · 有未读回复")
			if !ok {
				t.Fatal("running and unread were not both announced")
			}
			text, ok := tt.Find(title)
			if !ok {
				t.Fatal("conversation title missing")
			}
			icon := ui.Rect{X: text.X - 28, Y: text.Y + (text.H-16)/2, W: 16, H: 16}
			dot := ui.Rect{X: row.Bounds.X + row.Bounds.W - 64, Y: row.Bounds.Y + row.Bounds.H/2 - 7, W: 12, H: 14}
			pixels := func(r ui.Rect) []byte {
				var out []byte
				for y := int(r.Y); y < int(r.Y+r.H); y++ {
					for x := int(r.X); x < int(r.X+r.W); x++ {
						v := tt.Image().RGBAAt(x, y)
						out = append(out, v.R, v.G, v.B, v.A)
					}
				}
				return out
			}
			unreadIcon, runningDot := pixels(icon), pixels(dot)
			shot(t, tt, fmt.Sprintf("unread-running-dark-%t", dark))
			if err := tt.Click(title); err != nil {
				t.Fatal(err)
			}
			tt.Move(1438, 60)
			for range 2 {
				if err := tt.Click("studio-app"); err != nil {
					t.Fatal(err)
				}
			}
			tt.Move(1438, 60)
			if !d.Observations["conversation-spacing"].Unread || d.Selected != "conversation-spacing" {
				t.Fatal("selection or folding acknowledged the reply")
			}
			observation := d.Observations["conversation-spacing"]
			observation.Unread = false // Simulate a caller-confirmed read; navigation is not a read receipt.
			d.Observations["conversation-spacing"] = observation
			tt.Frame()
			readRow, ok := tt.AccessByRole(ui.RoleTreeItem, title+" · 正在执行")
			if !ok || readRow.Bounds != row.Bounds {
				t.Fatal("read update moved or renamed the running session incorrectly")
			}
			if bytes.Equal(unreadIcon, pixels(icon)) || !bytes.Equal(runningDot, pixels(dot)) {
				t.Fatal("unread did not independently change the provider mark while retaining the blue execution dot")
			}
			if d.Nodes[0].Children[0].IconColor != ui.Transparent {
				t.Fatal("confirmed read retained the unread override")
			}
			shot(t, tt, fmt.Sprintf("read-running-dark-%t", dark))
			observation.Unread, observation.Tone = true, status.SessionWaiting
			d.Observations["conversation-spacing"] = observation
			tt.Frame()
			if !bytes.Equal(unreadIcon, pixels(icon)) || bytes.Equal(runningDot, pixels(dot)) {
				t.Fatal("waiting replaced unread or failed to change primary status")
			}
			shot(t, tt, fmt.Sprintf("unread-waiting-dark-%t", dark))
		})
	}
}
