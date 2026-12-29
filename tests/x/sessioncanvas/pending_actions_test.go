package sessioncanvas_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/x/sessioncanvas"
)

func TestCompanionDismissBeforeFocusReturn(t *testing.T) {
	var st sessioncanvas.CompanionState
	width := ui.NewSignal(float32(600))
	var other ui.Element
	tt := panelTester(t, func() {
		ui.Box().Style(s.Size(s.Fill)).Children(func() {
			other = button.Button("Other", button.Options{})
			c := ui.Current()
			ui.Watch(width.Get, func(w, _ float32) {
				if w > 900 {
					c.Post(func() { st.DismissTransient(); other.Focus() })
				}
			})
			sessioncanvas.CompanionPane(&st, sessioncanvas.CompanionOptions{AvailableWidth: width.Get, Cards: companionTestCards(func() { ui.Text("Content") })})
		})
	}, 1060, 620, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	clickNamed(t, tt, "Open companion panel overlay")
	width.Set(1000)
	tt.Frame()
	tt.Frame()
	if !tt.Focused("Other") {
		t.Errorf("focus after dismiss %v", formatAccess(tt))
	}
}

func TestSessionUnusedLabels(t *testing.T) {
	var st sessioncanvas.CachePolicyState
	var cs sessioncanvas.CompanionState
	counts := map[string]int{}
	label := func(k string) func() string { return func() string { counts[k]++; return k } }
	tt := panelTester(t, func() {
		ui.Box().Style(s.Size(s.Fill)).Children(func() {
			sessioncanvas.CachePolicyControl(&st, sessioncanvas.CachePolicyOptions{Labels: sessioncanvas.CachePolicyLabels{EnableKeepWarm: label("keep")}})
			sessioncanvas.CompanionPane(&cs, sessioncanvas.CompanionOptions{Cards: companionTestCards(nil), Labels: sessioncanvas.CompanionLabels{DragHint: label("drag")}})
		})
	}, 1060, 620)
	tt.Frame()
	tt.Frame()
	if len(counts) != 0 {
		t.Errorf("unused labels read: %v", counts)
	}
}

func holdSessionButton(t *testing.T, tt *ui.Tester, label string, space bool) func() {
	t.Helper()
	if space {
		if err := tt.Focus(label); err != nil {
			t.Fatal(err)
		}
		tt.KeyPress(0, ui.KeySpace)
		return func() { tt.KeyRelease(0, ui.KeySpace) }
	}
	a, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok {
		t.Fatalf("missing %q", label)
	}
	pt := a.Bounds.Center()
	tt.Press(pt, 0)
	return func() { tt.Release(pt) }
}

func TestCachePolicyHeldAction(t *testing.T) {
	for _, space := range []bool{false, true} {
		for _, change := range []string{"off", "restored", "disabled", "hidden", "strategy"} {
			t.Run(fmt.Sprintf("space=%t/%s", space, change), func(t *testing.T) {
				var state sessioncanvas.CachePolicyState
				mode := ui.NewSignal(sessioncanvas.CachePolicyAutoCompact)
				disabled := ui.NewSignal(false)
				calls := 0
				tt := panelTester(t, func() {
					sessioncanvas.CachePolicyControl(&state, sessioncanvas.CachePolicyOptions{
						Mode: mode.Get, OnChange: func(sessioncanvas.CachePolicyMode) { calls++ },
					}).Disabled(disabled)
				}, 400, 360)
				tt.Frame()
				release := holdSessionButton(t, tt, "Disable cache policy", space)
				switch change {
				case "off":
					mode.Set(sessioncanvas.CachePolicyOff)
				case "strategy":
					mode.Set(sessioncanvas.CachePolicyKeepWarm)
				case "restored":
					mode.Set(sessioncanvas.CachePolicyOff)
					tt.Frame()
					mode.Set(sessioncanvas.CachePolicyAutoCompact)
				case "disabled":
					disabled.Set(true)
					tt.Frame()
					disabled.Set(false)
				case "hidden":
					tt.SetWindowHidden(true)
					tt.Frame()
					tt.SetWindowHidden(false)
				}
				tt.Frame()
				release()
				tt.Frame()
				if calls != 0 {
					t.Errorf("stale action delivered %d times", calls)
				}
				label := "Disable cache policy"
				if change == "off" {
					label = "Enable auto compact"
				}
				if err := tt.Focus(label); err != nil {
					t.Fatal(err)
				}
				calls = 0
				tt.KeyPress(0, ui.KeyEnter)
				if calls != 1 {
					t.Errorf("Enter delivered %d times on key down", calls)
				}
				tt.KeyRelease(0, ui.KeyEnter)
				tt.Key(0, ui.KeySpace)
				if calls != 2 {
					t.Errorf("fresh activation count=%d", calls)
				}
			})
		}
	}
}

func TestCompanionHeldAction(t *testing.T) {
	for _, space := range []bool{false, true} {
		for _, change := range []string{"narrow", "restored", "collapsed", "disabled", "hidden"} {
			t.Run(fmt.Sprintf("space=%t/%s", space, change), func(t *testing.T) {
				var st sessioncanvas.CompanionState
				var prefs sessioncanvas.CompanionPrefs
				width := ui.NewSignal(float32(1000))
				disabled := ui.NewSignal(false)
				calls := 0
				tt := panelTester(t, func() {
					sessioncanvas.CompanionPane(&st, sessioncanvas.CompanionOptions{
						AvailableWidth: width.Get, Prefs: &prefs, Cards: companionTestCards(nil),
						OnPrefsChange: func(sessioncanvas.CompanionPrefs) { calls++ },
					}).Disabled(disabled)
				}, 1060, 620)
				tt.Frame()
				release := holdSessionButton(t, tt, "Collapse companion panel", space)
				switch change {
				case "narrow":
					width.Set(600)
				case "restored":
					width.Set(600)
					tt.Frame()
					width.Set(1000)
				case "collapsed":
					prefs.UserClosed = true
					st.Refresh()
				case "disabled":
					disabled.Set(true)
					tt.Frame()
					disabled.Set(false)
				case "hidden":
					tt.SetWindowHidden(true)
					tt.Frame()
					tt.SetWindowHidden(false)
				}
				tt.Frame()
				release()
				tt.Frame()
				if st.OverlayOpen || calls != 0 || prefs.UserClosed != (change == "collapsed") {
					t.Errorf("stale action opened=%t calls=%d closed=%t", st.OverlayOpen, calls, prefs.UserClosed)
				}
			})
		}
	}
}

func TestCompanionDismissKeepsExternalFocus(t *testing.T) {
	for _, label := range []string{"Open companion panel overlay", "Companion panel settings"} {
		for _, closeBy := range []string{"escape", "dock"} {
			t.Run(label+"/"+closeBy, func(t *testing.T) {
				var st sessioncanvas.CompanionState
				width := ui.NewSignal(float32(600))
				tt := panelTester(t, func() {
					ui.Box().Style(s.Size(s.Fill)).Children(func() {
						button.Button("Other", button.Options{})
						sessioncanvas.CompanionPane(&st, sessioncanvas.CompanionOptions{AvailableWidth: width.Get, Cards: companionTestCards(func() { ui.Text("Content") })})
					})
				}, 1060, 620, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				tt.Frame()
				clickNamed(t, tt, label)
				tt.Frame()
				if !st.ConfigOpen && !st.OverlayOpen {
					t.Fatal("popover did not open")
				}
				if err := tt.Focus("Other"); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
				if closeBy == "escape" {
					tt.Key(0, ui.KeyEscape)
				} else {
					width.Set(1000)
				}
				tt.Frame()
				tt.Frame()
				if st.ConfigOpen || st.OverlayOpen || !tt.Focused("Other") {
					t.Fatal("dismissal lost external focus or kept popover open")
				}
			})
		}
	}
}
