package toggle_test

import (
	"bytes"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
	"strings"
	"testing"
	"time"
)

func switchAccess(t *testing.T, tt *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleSwitch, name)
	if !ok {
		t.Fatalf("missing switch %q", name)
	}
	return a
}
func switchClick(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	a := switchAccess(t, tt, name)
	tt.ClickAt(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+min(float32(16), a.Bounds.H/2))
}
func TestSwitchNativeRowInputAndNarrowHelp(t *testing.T) {
	for _, width := range []int{220, 480} {
		on, disabled := false, false
		changes := 0
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Column(c).Width(float32(width)).Children(func() {
				c.Key("setting")
				toggle.SwitchRow(c, &on, toggle.SwitchRowOptions{Title: "Notifications", Description: "Receive task updates across your devices.", Error: "Choose an option to continue", Card: true, Switch: toggle.SwitchOptions{Disabled: disabled}}).OnChange(func() { changes++ })
				ui.Button(c, "Next")
			})
		}, width, 300)
		a := switchAccess(t, tt, "Notifications")
		if a.Checked || !a.Invalid || !strings.Contains(a.Description, "Receive task updates across your devices.") || !strings.Contains(a.Description, "Choose an option to continue") || a.Bounds.W > float32(width) {
			t.Fatalf("initial %+v", a)
		}
		// The title region, away from the track, is the same single native input.
		tt.ClickAt(a.Bounds.X+20, a.Bounds.Y+20)
		if !on || changes != 1 {
			t.Fatal("row click did not toggle exactly once")
		}
		tt.Key(0, ui.KeySpace)
		if on || changes != 2 {
			t.Fatal("Space did not toggle once")
		}
		x, y := a.Bounds.X+20, a.Bounds.Y+20
		tt.Press(x, y)
		disabled = true
		tt.Release(x, y)
		tt.Key(0, ui.KeyTab)
		if !tt.Focused("Next") {
			t.Fatal("disabled switch retained Tab focus")
		}
		switchClick(t, tt, "Notifications")
		if on || changes != 2 {
			t.Fatal("disabled switch changed")
		}
	}
}
func TestSwitchRowLeadingIconStaysInsideSingleInput(t *testing.T) {
	for _, width := range []int{220, 480} {
		for _, card := range []bool{false, true} {
			for _, rtl := range []bool{false, true} {
				on := false
				tt := ui.NewTester(func(c *ui.Context) {
					c.Key("setting")
					toggle.SwitchRow(c, &on, toggle.SwitchRowOptions{
						Icon:        icons.Bell(),
						Title:       "Push notifications",
						Description: "Get notified when something needs your attention.",
						Card:        card,
					})
					ui.Button(c, "Next")
				}, width, 180)
				if rtl {
					tt.SetDirection(ui.RightToLeft)
				}
				a := switchAccess(t, tt, "Push notifications")
				if a.Bounds.W > float32(width) || !strings.Contains(a.Description, "something needs your attention") {
					t.Fatalf("width=%d card=%v rtl=%v %+v", width, card, rtl, a)
				}
				// The leading icon is decoration inside the same native row, not a
				// second click target or focus stop.
				x := a.Bounds.X + 8
				if rtl {
					x = a.Bounds.X + a.Bounds.W - 8
				}
				tt.ClickAt(x, a.Bounds.Y+8)
				if !on {
					t.Fatalf("width=%d card=%v rtl=%v icon area did not toggle", width, card, rtl)
				}
				tt.Key(0, ui.KeyTab)
				if !tt.Focused("Next") {
					t.Fatalf("width=%d card=%v rtl=%v leading icon retained focus", width, card, rtl)
				}
			}
		}
	}
}

func TestSwitchTextWidthDirectionAndReducedMotion(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		on := false
		tt := ui.NewTester(func(c *ui.Context) {
			c.Key("switch")
			toggle.Switch(c, &on, toggle.SwitchOptions{Label: "Power", OnText: "On", OffText: "Quite long Off", OnIcon: icons.Check(), OffIcon: icons.Minus(), TrackIcon: true, ReduceMotion: true})
		}, 240, 80)
		if rtl {
			tt.SetDirection(ui.RightToLeft)
		}
		a := switchAccess(t, tt, "Power")
		switchClick(t, tt, "Power")
		b := switchAccess(t, tt, "Power")
		if !on || !b.Checked || a.Bounds != b.Bounds || a.Bounds.W >= 200 {
			t.Fatal("state changed the target width")
		}
		before := bytes.Clone(tt.Image().Pix)
		tt.Advance(200 * time.Millisecond)
		if !bytes.Equal(before, tt.Image().Pix) {
			t.Fatal("reduced-motion switch kept animating")
		}
	}
	busy, on := false, false
	tt := ui.NewTester(func(c *ui.Context) { toggle.Switch(c, &on, toggle.SwitchOptions{Label: "Saving", Busy: busy}) }, 100, 80)
	a := switchAccess(t, tt, "Saving")
	x, y := a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2
	tt.Press(x, y)
	busy = true
	tt.Release(x, y)
	a = switchAccess(t, tt, "Saving")
	if !a.Busy || !a.Disabled || a.Checked {
		t.Fatalf("busy %+v", a)
	}
	switchClick(t, tt, "Saving")
	if on {
		t.Fatal("busy toggled")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	before := bytes.Clone(tt.Image().Pix)
	tt.Advance(time.Second)
	if !bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("reduced busy spinner moved")
	}
}
func TestAutoSaveSwitchReceiptsRetryUnknownAndClose(t *testing.T) {
	f := status.PreferenceField[bool]{Ref: status.PreferenceRef{Target: "project-a", Window: "window-a", Scope: "user"}, ID: "notify", Known: true, StoredKnown: true}
	var requests []status.PreferenceChange
	var checks []status.PreferenceRequest
	tt := ui.NewTester(func(c *ui.Context) {
		c.Key("auto")
		toggle.AutoSaveSwitch(c, &f, toggle.AutoSaveSwitchOptions{Title: "Notify", OnSave: func(r status.PreferenceChange) { requests = append(requests, r) }, OnCheck: func(r status.PreferenceRequest) { checks = append(checks, r) }})
	}, 360, 300)
	f.Detail = "Old receipt detail"
	tt.Frame()
	if len(requests) != 0 {
		t.Fatal("render dispatched a write")
	}
	switchClick(t, tt, "Notify")
	if len(requests) != 1 || !f.Value || f.Stored || f.State != status.Saving {
		t.Fatal("intent was treated as confirmed")
	}
	if f.Detail != "" || tt.HasText("Old receipt detail") {
		t.Fatal("new request displayed an old receipt detail")
	}
	first := requests[0]
	switchClick(t, tt, "Notify")
	if len(requests) != 1 {
		t.Fatal("duplicate write during save")
	}
	wrong := first.PreferenceRequest
	wrong.Ref.Target = "project-b"
	if f.Receive(wrong, status.Confirmed, "", "") || f.Stored {
		t.Fatal("foreign owner accepted")
	}
	if !f.Receive(first.PreferenceRequest, status.SaveFailed, "Offline", "") {
		t.Fatal("failure not accepted")
	}
	tt.Frame()
	if !f.Value || f.Stored {
		t.Fatal("failure lost attempted or stored value")
	}
	if err := tt.Click("重试保存"); err != nil {
		t.Fatal(err)
	}
	if len(requests) != 2 || requests[1].Request == first.Request || requests[1].Value != true {
		t.Fatal("retry did not capture new request")
	}
	if f.Detail != "" || tt.HasText("Offline") {
		t.Fatal("retry displayed previous failure")
	}
	second := requests[1].PreferenceRequest
	f.Receive(second, status.SaveUnknown, "Timeout", "")
	tt.Frame()
	switchClick(t, tt, "Notify")
	if len(requests) != 2 {
		t.Fatal("unknown replayed write")
	}
	if err := tt.Click("核对保存结果"); err != nil {
		t.Fatal(err)
	}
	if len(checks) != 1 || checks[0] != second {
		t.Fatal("check lost original request")
	}
	if !f.Receive(second, status.Confirmed, "Checked", "") || !f.Stored {
		t.Fatal("reconciliation failed")
	}
	tt.Frame()
	switchClick(t, tt, "Notify")
	third := requests[2].PreferenceRequest
	// An external newer draft cannot be certified by an older version receipt.
	f.Edit(true)
	if f.Receive(third, status.Confirmed, "old", "") || f.State != status.Unsaved || f.Stored || !f.Value {
		t.Fatal("old version certified current draft")
	}
	tt.SetLocale("en")
	if !tt.HasText("The previous version’s save result was checked. Your current changes are unsaved. · old") {
		t.Fatalf("English receipt lost the host detail or draft state: %v", tt.Texts())
	}
	f.Detail = "The host supplied a replacement"
	tt.Frame()
	if !tt.HasText(f.Detail) {
		t.Fatal("built-in copy masked an explicitly supplied detail")
	}
	f.Close()
	tt.Frame()
	if !switchAccess(t, tt, "Notify").Disabled || f.Receive(third, status.Confirmed, "late", "") {
		t.Fatal("closed field accepted work")
	}
}
func TestAutoSaveSwitchUnknownReadOnlyAndEnglish(t *testing.T) {
	f := status.PreferenceField[bool]{}
	writes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		toggle.AutoSaveSwitch(c, &f, toggle.AutoSaveSwitchOptions{Title: "Setting", OnSave: func(status.PreferenceChange) { writes++ }})
	}, 300, 220)
	if _, ok := tt.AccessByRole(ui.RoleSwitch, "Setting"); ok {
		t.Fatal("unloaded value fabricated Off")
	}
	tt.SetLocale("en")
	if !tt.HasText("Current setting has not been loaded") {
		t.Fatal("missing English unknown message")
	}
	f.Known = true
	f.ReadOnly = true
	tt.Frame()
	switchClick(t, tt, "Setting")
	if writes != 0 {
		t.Fatal("read-only wrote")
	}
	f.ReadOnly = false
	f.State = status.SaveFailed
	tt.Frame()
	if !tt.HasText("Save failed · changes retained") || !tt.HasText("Retry save") {
		t.Fatal("save feedback not localized")
	}
}

func TestAutoSaveSwitchRecoveryActionsKeepTheirIdentity(t *testing.T) {
	f := status.PreferenceField[bool]{Known: true}
	f.Edit(true)
	first := f.Begin("save")
	f.Receive(first.PreferenceRequest, status.SaveFailed, "", "")
	saves, checks := 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		toggle.AutoSaveSwitch(c, &f, toggle.AutoSaveSwitchOptions{
			Title: "Setting", ReduceMotion: true,
			OnSave:  func(status.PreferenceChange) { saves++ },
			OnCheck: func(status.PreferenceRequest) { checks++ },
		})
	}, 300, 220)
	tt.SetLocale("en")
	retry, ok := tt.AccessByRole(ui.RoleButton, "Retry save")
	if !ok {
		t.Fatal("missing retry action")
	}
	x, y := retry.Bounds.X+10, retry.Bounds.Y+retry.Bounds.H/2
	tt.Press(x, y)
	second := f.Begin("save")
	f.Receive(second.PreferenceRequest, status.SaveUnknown, "", "")
	tt.Frame()
	tt.Release(x, y)
	if saves != 0 || checks != 0 {
		t.Fatalf("replaced recovery action inherited a press: saves=%d checks=%d", saves, checks)
	}
	if err := tt.Click("Check save result"); err != nil || checks != 1 {
		t.Fatalf("explicit check: err=%v checks=%d", err, checks)
	}
}
