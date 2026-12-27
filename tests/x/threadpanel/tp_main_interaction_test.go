package threadpanel_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestCollaborationActionInvalidation(t *testing.T) {
	for _, action := range []string{"Hold to stop", "Unsubscribe", "Subscribe", "Round trip", "Keyboard stop", "Keyboard unsubscribe"} {
		t.Run(action, func(t *testing.T) {
			keyboard := action == "Keyboard stop" || action == "Keyboard unsubscribe"
			if action == "Keyboard stop" {
				action = "Hold to stop"
			} else if action == "Keyboard unsubscribe" {
				action = "Unsubscribe"
			}
			var state threadpanel.CollaborationState
			m := threadpanel.CollabMember{ID: "w", Title: "Worker", Relation: session.CollabRelationChildSession, Tone: session.Running, CanStop: action == "Hold to stop", Subscription: session.CollabSubscriptionSubscribed}
			if action == "Subscribe" {
				m.Subscription = session.CollabSubscriptionUnwatched
			}
			snapshot := func() *threadpanel.CollaborationData {
				return &threadpanel.CollaborationData{CurrentID: "cur", Members: []threadpanel.CollabMember{m}}
			}
			sig := ui.NewSignal(snapshot())
			calls := 0
			tt := panelTester(t, func() {
				threadpanel.CollaborationPanel(&state, sig, threadpanel.CollaborationOptions{OnStop: func(string) { calls++ }, OnToggleSubscription: func(string, bool) { calls++ }})
			}, 420, 440)
			tt.SetLocale("en")
			tt.Frame()
			press := func(label string) ui.Point {
				row, ok := tt.AccessByRole(ui.RoleTreeItem, "Worker")
				if !ok {
					t.Fatal("worker missing")
				}
				tt.MoveTo(row.Bounds.Center())
				tt.Frame()
				r, ok := tt.Find(label + ": Worker")
				if !ok {
					t.Fatal(formatAccess(tt))
				}
				p := r.Center()
				if keyboard {
					if err := tt.Focus(label + ": Worker"); err != nil {
						t.Fatal(err)
					}
					tt.KeyPress(0, ui.KeySpace)
				} else {
					tt.Press(p, 0)
				}
				return p
			}
			release := func(p ui.Point) {
				if keyboard {
					tt.KeyRelease(0, ui.KeySpace)
				} else {
					tt.Release(p)
				}
			}
			label := action
			if action == "Round trip" {
				label = "Unsubscribe"
			}
			p := press(label)
			tt.Advance(300 * time.Millisecond)
			if m.CanStop {
				state.Reset()
				state.Refresh()
			} else {
				if action == "Subscribe" {
					m.Subscription = session.CollabSubscriptionSubscribed
					label = "Unsubscribe"
				} else {
					m.Subscription = session.CollabSubscriptionUnwatched
					label = "Subscribe"
				}
				sig.Set(snapshot())
				tt.Frame()
				if action == "Round trip" {
					m.Subscription = session.CollabSubscriptionSubscribed
					label = "Unsubscribe"
					sig.Set(snapshot())
				}
			}
			tt.Frame()
			tt.Advance(400 * time.Millisecond)
			release(p)
			tt.Frame()
			if calls != 0 {
				t.Fatalf("stale press issued %d actions", calls)
			}
			p = press(label)
			tt.Advance(700 * time.Millisecond)
			release(p)
			tt.Frame()
			if calls != 1 {
				t.Fatalf("fresh press issued %d actions", calls)
			}
		})
	}
}

func TestCollaborationResetFit(t *testing.T) {
	checkCollaborationFit(t, true)
}
func checkCollaborationFit(t *testing.T, reset bool) {
	var state threadpanel.CollaborationState
	var d threadpanel.CollaborationData
	for i := range 12 {
		d.Members = append(d.Members, threadpanel.CollabMember{ID: fmt.Sprint(i), Title: fmt.Sprint(i), Relation: session.CollabRelationSibling})
	}
	sig := ui.NewSignal(&d)
	tt := panelTester(t, func() {
		ui.Column().Style(s.Height(245), s.Width(460)).Children(func() {
			threadpanel.CollaborationPanel(&state, sig, threadpanel.CollaborationOptions{FitViewport: true})
		})
	}, 460, 800)
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	n, _, _ := state.CollaborationAutoLimits()
	if n <= 0 || n >= 12 {
		t.Fatalf("initial limit %d", n)
	}
	sig.Set(nil)
	tt.Frame()
	tt.Frame()
	if got, _, _ := state.CollaborationAutoLimits(); got != 0 {
		t.Errorf("empty limit %d", got)
	}
	sig.Set(&d)
	tt.Frame()
	tt.Frame()
	if reset {
		state.Reset()
		state.Refresh()
		tt.Frame()
		tt.Frame()
		if got, _, _ := state.CollaborationAutoLimits(); got != n {
			t.Errorf("limit after reset %d, want %d", got, n)
		}
		return
	}
	state.SectionExpanded = nil
	state.Refresh()
	tt.Frame()
	tt.Frame()
	clickNamed(t, tt, fmt.Sprintf("Show %d more", 12-n))
	if !state.SectionExpanded["context"] {
		t.Fatal("section did not expand")
	}
}

func TestGitMenuHoldBranchIdentity(t *testing.T) {
	for _, branches := range [][2]string{{"", "git-panel"}, {"git-panel", ""}, {"main", "new"}, {"main", "main"}} {
		t.Run(branches[0]+"_to_"+branches[1], func(t *testing.T) {
			d := sampleGitData()
			d.Branch = branches[0]
			d.MenuActions = []threadpanel.GitMenuAction{{ID: "discard", Label: "Discard", Danger: true, HoldDuration: 600 * time.Millisecond}}
			sig := ui.NewSignal(&d)
			var state threadpanel.GitState
			calls := 0
			tt := panelTester(t, func() {
				threadpanel.GitPanel(&state, sig, threadpanel.GitOptions{Width: 420, OnMenuAction: func(string) { calls++ }})
			}, 420, 640)
			tt.SetLocale("en")
			tt.Frame()
			clickNamed(t, tt, "More Git actions")
			item, ok := tt.AccessByRole(ui.RoleMenuItem, "Discard")
			if !ok {
				t.Fatal("missing menu item")
			}
			p := item.Bounds.Center()
			tt.MoveTo(p)
			tt.Press(p, 0)
			tt.Advance(150 * time.Millisecond)
			next := d
			next.Now = d.Now.Add(time.Second)
			next.Branch = branches[1]
			sig.Set(&next)
			tt.Frame()
			for range 7 {
				tt.Advance(100 * time.Millisecond)
			}
			tt.Release(p)
			tt.Frame()
			want := 0
			if branches[0] == branches[1] {
				want = 1
			}
			if calls != want {
				t.Fatalf("calls %d want %d", calls, want)
			}
		})
	}
}

func TestPanelFeedbackLocale(t *testing.T) {
	tt := panelTester(t, func() {
		threadpanel.PanelFeedbackBar("Done", threadpanel.PanelFeedbackBarOptions{OnDismiss: func() {}})
	}, 400, 60)
	tt.SetLocale("en")
	tt.Frame()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if _, ok := tt.Find("关闭"); !ok {
		t.Fatal(formatAccess(tt))
	}
}
