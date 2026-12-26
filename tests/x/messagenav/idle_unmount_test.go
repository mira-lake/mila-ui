package messagenav_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/messagenav"
)

func TestMessageNavZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	var navState messagenav.NavigatorState
	prefs := ui.NewSignal(messagenav.NavigatorPrefs{})
	entries := []messagenav.Entry{
		{ID: "m1", Round: 1, Label: "First prompt", Detail: "Outline architecture goals"},
		{ID: "m2", Round: 2, Label: "Second prompt", Detail: "Verify layout constraints"},
		{ID: "m3", Round: 3, Label: "Third prompt", Detail: "Summarize test coverage"},
	}
	navigated := ""

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				messagenav.Navigator(&navState, entries, messagenav.NavigatorOptions{
					Options: messagenav.Options{
						OnNavigate: func(id string) { navigated = id },
					},
					Prefs: prefs,
				}).Key("messagenav-idle")
			})
		})
	}, testkit.WithSize(640, 480))
	h.SetLocale("en")

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Open the navigator directory overlay; move focus from the auto-focused search input
	// into the entry list so the native caret blink timer stops, then verify zero idle repaints.
	navState.SetOpen(true)
	h.SettleFrames(12)
	if !navState.Open() || !h.HasText("First prompt") {
		t.Fatalf("Navigator did not open: open=%t texts=%v", navState.Open(), h.Texts())
	}
	h.Key(0, ui.KeyDown)
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Filter, navigate to an item, settle, and re-verify zero idle repaints.
	navState.Directory.SetQuery("Second")
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	navState.Directory.SetQuery("")
	h.Frame()
	testkit.Settle(t, h, 120)
	h.MustClick("Second prompt")
	testkit.Settle(t, h, 120)
	if navigated != "m2" {
		t.Fatalf("navigated = %q, want m2", navigated)
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Re-open (activating the search input caret timer) and unmount while open to verify full teardown.
	navState.SetOpen(true)
	h.SettleFrames(6)
	testkit.AssertCleanUnmount(t, h, mounted)
}

func TestDisabledRailSettlesAfterPaint(t *testing.T) {
	var state messagenav.State
	entries := []messagenav.Entry{{ID: "a", Label: "First"}}
	h := testkit.New(t, func() {
		ui.Column().Disabled(true).Children(func() {
			messagenav.Rail(&state, entries, messagenav.Options{})
		})
	})
	h.Frame()
	h.Frame()
	h.AssertZeroIdleRepaints(30)
}
