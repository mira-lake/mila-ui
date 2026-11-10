package mila_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"github.com/mira-lake/mila-ui/icons"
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
			c.SetTheme(mila.Theme(true))
			ui.Column(c).Width(float32(width)).Children(func() {
				c.Key("setting")
				mila.SwitchRow(c, &on, mila.SwitchRowOptions{Title: "Notifications", Description: "Receive task updates across your devices.", Error: "Choose an option to continue", Card: true, Switch: mila.SwitchOptions{Disabled: disabled}}).OnChange(func() { changes++ })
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
		disabled = true
		tt.Frame()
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
func TestSwitchTextWidthDirectionAndReducedMotion(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		on := false
		tt := ui.NewTester(func(c *ui.Context) {
			c.Key("switch")
			mila.Switch(c, &on, mila.SwitchOptions{Label: "Power", OnText: "On", OffText: "Quite long Off", OnIcon: icons.Check(), OffIcon: icons.Minus(), TrackIcon: true, ReduceMotion: true})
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
	busy := true
	on := false
	tt := ui.NewTester(func(c *ui.Context) { mila.Switch(c, &on, mila.SwitchOptions{Label: "Saving", Busy: busy}) }, 100, 80)
	a := switchAccess(t, tt, "Saving")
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
	f := mila.PreferenceField[bool]{Ref: mila.PreferenceRef{Target: "project-a", Window: "window-a", Scope: "user"}, ID: "notify", Known: true, StoredKnown: true}
	var requests []mila.PreferenceChange
	var checks []mila.PreferenceRequest
	tt := ui.NewTester(func(c *ui.Context) {
		c.Key("auto")
		mila.AutoSaveSwitch(c, &f, mila.AutoSaveSwitchOptions{Title: "Notify", OnSave: func(r mila.PreferenceChange) { requests = append(requests, r) }, OnCheck: func(r mila.PreferenceRequest) { checks = append(checks, r) }})
	}, 360, 300)
	f.Detail = "Old receipt detail"
	tt.Frame()
	if len(requests) != 0 {
		t.Fatal("render dispatched a write")
	}
	switchClick(t, tt, "Notify")
	if len(requests) != 1 || !f.Value || f.Stored || f.State != mila.Saving {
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
	if f.Receive(wrong, mila.Confirmed, "", "") || f.Stored {
		t.Fatal("foreign owner accepted")
	}
	if !f.Receive(first.PreferenceRequest, mila.SaveFailed, "Offline", "") {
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
	f.Receive(second, mila.SaveUnknown, "Timeout", "")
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
	if !f.Receive(second, mila.Confirmed, "Checked", "") || !f.Stored {
		t.Fatal("reconciliation failed")
	}
	tt.Frame()
	switchClick(t, tt, "Notify")
	third := requests[2].PreferenceRequest
	// An external newer draft cannot be certified by an older version receipt.
	f.Edit(true)
	if f.Receive(third, mila.Confirmed, "old", "") || f.State != mila.Unsaved || f.Stored || !f.Value {
		t.Fatal("old version certified current draft")
	}
	f.Close()
	tt.Frame()
	if !switchAccess(t, tt, "Notify").Disabled || f.Receive(third, mila.Confirmed, "late", "") {
		t.Fatal("closed field accepted work")
	}
}
func TestAutoSaveSwitchUnknownReadOnlyAndEnglish(t *testing.T) {
	f := mila.PreferenceField[bool]{}
	writes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		mila.AutoSaveSwitch(c, &f, mila.AutoSaveSwitchOptions{Title: "Setting", OnSave: func(mila.PreferenceChange) { writes++ }})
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
	f.State = mila.SaveFailed
	tt.Frame()
	if !tt.HasText("Save failed · changes retained") || !tt.HasText("Retry save") {
		t.Fatal("save feedback not localized")
	}
}
