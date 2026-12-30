package sessioncanvas_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/sessioncanvas"
)

func TestCachePolicyReopenedOnChange(t *testing.T) {
	var st sessioncanvas.CachePolicyState
	calls := 0

	tt := panelTester(t, func() {
		sessioncanvas.CachePolicyControl(&st, sessioncanvas.CachePolicyOptions{
			Mode: func() sessioncanvas.CachePolicyMode {
				return sessioncanvas.CachePolicyAutoCompact
			},
			OnChange: func(sessioncanvas.CachePolicyMode) {
				calls++
				st.MenuOpen = calls == 1
				st.Refresh()
			},
		})
	}, 400, 360, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})

	tt.Frame()
	clickNamed(t, tt, "Choose cache policy")
	if !st.MenuOpen || !tt.HasText("Keep warm") {
		t.Fatal("setup")
	}
	clickNamed(t, tt, "Keep warm")
	tt.Frame()

	if calls != 1 || !st.MenuOpen || !tt.HasText("Keep warm") {
		t.Fatalf("calls=%d open=%v visible=%v",
			calls, st.MenuOpen, tt.HasText("Keep warm"))
	}
	clickNamed(t, tt, "Keep warm")
	if calls != 2 || st.MenuOpen {
		t.Fatal("second selection did not close menu")
	}
}

func TestConfigReopenedOnPrefsChange(t *testing.T) {
	var st sessioncanvas.CompanionState
	calls := 0

	tt := panelTester(t, func() {
		sessioncanvas.CompanionPane(&st, sessioncanvas.CompanionOptions{
			Cards: companionTestCards(nil),
			OnPrefsChange: func(sessioncanvas.CompanionPrefs) {
				calls++
				st.DismissTransient()
				st.ConfigOpen = true
				st.Refresh()
			},
		})
	}, 1060, 620, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})

	tt.Frame()
	clickNamed(t, tt, "Companion panel settings")
	a, ok := tt.AccessByRole(ui.RoleSwitch, "First")
	if !ok || !st.ConfigOpen {
		t.Fatal("setup")
	}

	p := a.Bounds.Center()
	tt.Press(p, 0)
	tt.Release(p)
	tt.Frame()

	_, show := tt.AccessByRole(ui.RoleSwitch, "First")
	if calls != 1 || !st.ConfigOpen || !show {
		t.Fatalf("calls=%d config=%v visible=%v",
			calls, st.ConfigOpen, show)
	}
	tt.Key(0, ui.KeyEscape)
	if st.ConfigOpen {
		t.Fatal("Escape did not dismiss reopened settings")
	}
}
