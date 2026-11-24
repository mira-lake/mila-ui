package timer_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/timer"
)

func TestRelativeTimeDetailRetiresWhenUnavailable(t *testing.T) {
	event := time.Date(2032, 11, 7, 1, 30, 0, 0, time.FixedZone("EST", -5*3600))
	opts := timer.RelativeTimeOptions{Label: "Updated", Time: event, Now: event.Add(time.Hour)}

	for _, mode := range []string{"ancestor-disabled", "chained-disabled", "window-hidden", "route-hidden"} {
		t.Run(mode, func(t *testing.T) {
			ancestorDisabled := false
			chainedDisabled := false
			routeHidden := false
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(16).Disabled(ancestorDisabled).Hidden(routeHidden).Children(func() {
					el := timer.RelativeTime(c.Key("event"), opts)
					if chainedDisabled {
						el.Disabled(true)
					}
				})
			}, 360, 260)
			tt.SetLocale("en")

			if err := tt.Click("Updated"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !tt.HasText("Copy full date") {
				t.Fatal("RelativeTime detail popover did not open")
			}

			switch mode {
			case "ancestor-disabled":
				ancestorDisabled = true
			case "chained-disabled":
				chainedDisabled = true
			case "window-hidden":
				tt.SetWindowHidden(true)
			case "route-hidden":
				routeHidden = true
			}
			tt.Frame()
			// Allow WatchAnchor's DrawOver probe to retire late chained-disabled or hidden-route overlays.
			_ = tt.Image()
			tt.Frame()

			if tt.HasText("Copy full date") {
				t.Fatalf("RelativeTime popover stayed open after %s", mode)
			}
			if mode == "ancestor-disabled" || mode == "chained-disabled" {
				if btn, ok := tt.AccessByRole(ui.RoleButton, "Updated"); !ok || btn.Expanded {
					t.Fatalf("disabled trigger stayed expanded (%s): %+v", mode, btn)
				}
			}

			// Restoring visibility/enablement must NOT resurrect the retired popover.
			ancestorDisabled = false
			chainedDisabled = false
			routeHidden = false
			tt.SetWindowHidden(false)
			tt.Frame()
			if tt.HasText("Copy full date") {
				t.Fatalf("retired RelativeTime popover reopened automatically after recovering from %s", mode)
			}
			if tt.Clipboard() != "" {
				t.Fatalf("unexpected clipboard write during retirement: %q", tt.Clipboard())
			}
		})
	}
}

func TestRelativeTimeCopyBlockedOnSameBuildLateDisable(t *testing.T) {
	event := time.Date(2032, 6, 18, 12, 0, 0, 0, time.UTC)
	opts := timer.RelativeTimeOptions{Label: "Updated", Time: event, Now: event.Add(time.Hour)}

	for _, tc := range []struct {
		name    string
		chained bool
		byEnter bool
	}{
		{name: "chained-disabled-click", chained: true, byEnter: false},
		{name: "late-ancestor-disabled-click", chained: false, byEnter: false},
		{name: "late-ancestor-disabled-enter", chained: false, byEnter: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			disableNow := false
			tt := ui.NewTester(func(c *ui.Context) {
				route := ui.Column(c).Fill().Padding(16)
				route.Children(func() {
					el := timer.RelativeTime(c.Key("event"), opts)
					if tc.chained && disableNow {
						el.Disabled(true)
					}
				})
				if !tc.chained && disableNow {
					route.Disabled(true)
				}
			}, 360, 260)
			tt.SetLocale("en")
			tt.SetClipboard("before")

			if err := tt.Click("Updated"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			copyBtn, ok := tt.AccessByRole(ui.RoleButton, "Copy full date")
			if !ok {
				t.Fatal("missing Copy full date button")
			}
			cx, cy := copyBtn.Bounds.X+copyBtn.Bounds.W/2, copyBtn.Bounds.Y+copyBtn.Bounds.H/2
			if tc.byEnter {
				tt.Key(0, ui.KeyTab)
				for range 6 {
					if tt.Focused("Copy full date") {
						break
					}
					tt.Key(0, ui.KeyTab)
				}
				if !tt.Focused("Copy full date") {
					t.Fatal("could not focus Copy full date button")
				}
				disableNow = true
				tt.Key(0, ui.KeyEnter)
			} else {
				tt.Press(cx, cy)
				disableNow = true
				tt.Release(cx, cy)
			}
			if got := tt.Clipboard(); got != "before" {
				t.Fatalf("%s overwrote clipboard: got %q, want %q", tc.name, got, "before")
			}
		})
	}
}
