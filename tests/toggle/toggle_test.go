package toggle_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func motionPending(h *testkit.Harness) bool {
	return h.FrameRequested() || h.Animating() || h.Timers() > 0
}

func switchAccess(t *testing.T, h *testkit.Harness, name string) ui.AccessInfo {
	t.Helper()
	return h.MustAccessByRole(ui.RoleSwitch, name)
}

func switchClick(t *testing.T, h *testkit.Harness, name string) {
	t.Helper()
	a := switchAccess(t, h, name)
	h.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + min(float32(16), a.Bounds.H/2)})
}

func TestSwitchNativeRowInputAndNarrowHelp(t *testing.T) {
	for _, width := range []float32{220, 480} {
		on := ui.NewSignal(false)
		disabled := ui.NewSignal(false)
		changes := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(width)).Children(func() {
				toggle.SwitchRow(on, toggle.SwitchRowOptions{
					Title:       "Notifications",
					Description: "Receive task updates across your devices.",
					Error:       "Choose an option to continue",
					Card:        true,
					Switch: toggle.SwitchOptions{
						DisabledFunc: disabled.Get,
					},
				}).OnChange(func() { changes++ })
				ui.Button("Next")
			})
		}, testkit.WithSize(width, 300), testkit.WithMode(theme.AppearanceDark))
		a := switchAccess(t, h, "Notifications")
		if a.Checked || !a.Invalid || !strings.Contains(a.Description, "Receive task updates across your devices.") || !strings.Contains(a.Description, "Choose an option to continue") || a.Bounds.W > width {
			t.Fatalf("initial %+v", a)
		}
		// The title region, away from the track, is the same single native input.
		h.ClickAt(ui.Point{X: a.Bounds.X + 20, Y: a.Bounds.Y + 20})
		if !on.Peek() || changes != 1 {
			t.Fatal("row click did not toggle exactly once")
		}
		h.Key(0, ui.KeySpace)
		if on.Peek() || changes != 2 {
			t.Fatal("Space did not toggle once")
		}
		pt := ui.Point{X: a.Bounds.X + 20, Y: a.Bounds.Y + 20}
		h.Press(pt, 0)
		disabled.Set(true)
		h.Release(pt)
		h.Key(0, ui.KeyTab)
		if !h.Focused("Next") {
			t.Fatal("disabled switch retained Tab focus")
		}
		switchClick(t, h, "Notifications")
		if on.Peek() || changes != 2 {
			t.Fatal("disabled switch changed")
		}
	}
}

func TestSwitchRowLeadingIconStaysInsideSingleInput(t *testing.T) {
	for _, width := range []float32{220, 480} {
		for _, card := range []bool{false, true} {
			for _, rtl := range []bool{false, true} {
				on := ui.NewSignal(false)
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(width)).Children(func() {
						toggle.SwitchRow(on, toggle.SwitchRowOptions{
							Icon:        icons.Bell(),
							Title:       "Push notifications",
							Description: "Get notified when something needs your attention.",
							Card:        card,
						})
						ui.Button("Next")
					})
				}, testkit.WithSize(width, 180))
				if rtl {
					h.SetDirection(ui.RightToLeft)
				}
				a := switchAccess(t, h, "Push notifications")
				if a.Bounds.W > width || !strings.Contains(a.Description, "something needs your attention") {
					t.Fatalf("width=%v card=%v rtl=%v %+v", width, card, rtl, a)
				}
				// The leading icon is decoration inside the same native row, not a
				// second click target or focus stop.
				x := a.Bounds.X + 8
				if rtl {
					x = a.Bounds.X + a.Bounds.W - 8
				}
				h.ClickAt(ui.Point{X: x, Y: a.Bounds.Y + 8})
				if !on.Peek() {
					t.Fatalf("width=%v card=%v rtl=%v icon area did not toggle", width, card, rtl)
				}
				h.Key(0, ui.KeyTab)
				if !h.Focused("Next") {
					t.Fatalf("width=%v card=%v rtl=%v leading icon retained focus", width, card, rtl)
				}
			}
		}
	}
}

func TestSwitchTextWidthDirectionAndReducedMotion(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		on := ui.NewSignal(false)
		h := testkit.New(t, func() {
			toggle.Switch(on, toggle.SwitchOptions{
				Label:        "Power",
				OnText:       "On",
				OffText:      "Quite long Off",
				OnIcon:       icons.Check(),
				OffIcon:      icons.Minus(),
				TrackIcon:    true,
				ReduceMotion: true,
			})
		}, testkit.WithSize(240, 80))
		if rtl {
			h.SetDirection(ui.RightToLeft)
		}
		a := switchAccess(t, h, "Power")
		switchClick(t, h, "Power")
		b := switchAccess(t, h, "Power")
		if !on.Peek() || !b.Checked || a.Bounds != b.Bounds || a.Bounds.W >= 200 {
			t.Fatal("state changed the target width")
		}
		before := bytes.Clone(h.Image().Pix)
		h.Advance(200 * time.Millisecond)
		if !bytes.Equal(before, h.Image().Pix) {
			t.Fatal("reduced-motion switch kept animating")
		}
	}
	busy := ui.NewSignal(false)
	on := ui.NewSignal(false)
	h := testkit.New(t, func() {
		toggle.Switch(on, toggle.SwitchOptions{Label: "Saving", BusyFunc: busy.Get})
	}, testkit.WithSize(100, 80))
	a := switchAccess(t, h, "Saving")
	pt := ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2}
	h.Press(pt, 0)
	busy.Set(true)
	h.Release(pt)
	a = switchAccess(t, h, "Saving")
	if !a.Busy || !a.Disabled || a.Checked {
		t.Fatalf("busy %+v", a)
	}
	switchClick(t, h, "Saving")
	if on.Peek() {
		t.Fatal("busy toggled")
	}
	h.SetPreferences(ui.Preferences{ReduceMotion: true})
	before := bytes.Clone(h.Image().Pix)
	h.Advance(time.Second)
	if !bytes.Equal(before, h.Image().Pix) || motionPending(h) {
		t.Fatal("reduced busy spinner moved or left timers pending")
	}
}

func TestAutoSaveSwitchReceiptsRetryUnknownAndClose(t *testing.T) {
	f := status.PreferenceField[bool]{
		Ref:         status.PreferenceRef{Target: "project-a", Window: "window-a", Scope: "user"},
		ID:          "notify",
		Known:       true,
		StoredKnown: true,
	}
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }

	var requests []status.PreferenceChange
	var checks []status.PreferenceRequest
	h := testkit.New(t, func() {
		toggle.AutoSaveSwitch(&f, toggle.AutoSaveSwitchOptions{
			FieldFunc: func() *status.PreferenceField[bool] {
				rev.Get()
				return &f
			},
			Title:   "Notify",
			OnSave:  func(r status.PreferenceChange) { requests = append(requests, r) },
			OnCheck: func(r status.PreferenceRequest) { checks = append(checks, r) },
		})
	}, testkit.WithSize(360, 300))
	f.Detail = "Old receipt detail"
	bump()
	h.Frame()
	if len(requests) != 0 {
		t.Fatal("render dispatched a write")
	}
	switchClick(t, h, "Notify")
	if len(requests) != 1 || !f.Value || f.Stored || f.State != status.Saving {
		t.Fatal("intent was treated as confirmed")
	}
	if f.Detail != "" || h.HasText("Old receipt detail") {
		t.Fatal("new request displayed an old receipt detail")
	}
	first := requests[0]
	switchClick(t, h, "Notify")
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
	bump()
	h.Frame()
	if !f.Value || f.Stored {
		t.Fatal("failure lost attempted or stored value")
	}
	if err := h.Click("重试保存"); err != nil {
		t.Fatal(err)
	}
	if len(requests) != 2 || requests[1].Request == first.Request || requests[1].Value != true {
		t.Fatal("retry did not capture new request")
	}
	if f.Detail != "" || h.HasText("Offline") {
		t.Fatal("retry displayed previous failure")
	}
	second := requests[1].PreferenceRequest
	f.Receive(second, status.SaveUnknown, "Timeout", "")
	bump()
	h.Frame()
	switchClick(t, h, "Notify")
	if len(requests) != 2 {
		t.Fatal("unknown replayed write")
	}
	if err := h.Click("核对保存结果"); err != nil {
		t.Fatal(err)
	}
	if len(checks) != 1 || checks[0] != second {
		t.Fatal("check lost original request")
	}
	if !f.Receive(second, status.Confirmed, "Checked", "") || !f.Stored {
		t.Fatal("reconciliation failed")
	}
	bump()
	h.Frame()
	switchClick(t, h, "Notify")
	third := requests[2].PreferenceRequest
	// An external newer draft cannot be certified by an older version receipt.
	f.Edit(true)
	if f.Receive(third, status.Confirmed, "old", "") || f.State != status.Unsaved || f.Stored || !f.Value {
		t.Fatal("old version certified current draft")
	}
	bump()
	h.SetLocale("en")
	if !h.HasText("The previous version’s save result was checked. Your current changes are unsaved. · old") {
		t.Fatalf("English receipt lost the host detail or draft state: %v", h.Texts())
	}
	f.Detail = "The host supplied a replacement"
	bump()
	h.Frame()
	if !h.HasText(f.Detail) {
		t.Fatal("built-in copy masked an explicitly supplied detail")
	}
	f.Close()
	bump()
	h.Frame()
	if !switchAccess(t, h, "Notify").Disabled || f.Receive(third, status.Confirmed, "late", "") {
		t.Fatal("closed field accepted work")
	}
}

func TestAutoSaveSwitchUnknownReadOnlyAndEnglish(t *testing.T) {
	f := status.PreferenceField[bool]{}
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }
	writes := 0
	h := testkit.New(t, func() {
		toggle.AutoSaveSwitch(&f, toggle.AutoSaveSwitchOptions{
			FieldFunc: func() *status.PreferenceField[bool] {
				rev.Get()
				return &f
			},
			Title:  "Setting",
			OnSave: func(status.PreferenceChange) { writes++ },
		})
	}, testkit.WithSize(300, 220))
	if _, ok := h.AccessByRole(ui.RoleSwitch, "Setting"); ok {
		t.Fatal("unloaded value fabricated Off")
	}
	h.SetLocale("en")
	if !h.HasText("Current setting has not been loaded") {
		t.Fatal("missing English unknown message")
	}
	f.Known = true
	f.ReadOnly = true
	bump()
	h.Frame()
	switchClick(t, h, "Setting")
	if writes != 0 {
		t.Fatal("read-only wrote")
	}
	f.ReadOnly = false
	f.State = status.SaveFailed
	bump()
	h.Frame()
	if !h.HasText("Save failed · changes retained") || !h.HasText("Retry save") {
		t.Fatal("save feedback not localized")
	}
}

func TestAutoSaveSwitchRecoveryActionsKeepTheirIdentity(t *testing.T) {
	f := status.PreferenceField[bool]{Known: true}
	f.Edit(true)
	first := f.Begin("save")
	f.Receive(first.PreferenceRequest, status.SaveFailed, "", "")
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }
	saves, checks := 0, 0
	h := testkit.New(t, func() {
		toggle.AutoSaveSwitch(&f, toggle.AutoSaveSwitchOptions{
			FieldFunc: func() *status.PreferenceField[bool] {
				rev.Get()
				return &f
			},
			Title:        "Setting",
			ReduceMotion: true,
			OnSave:       func(status.PreferenceChange) { saves++ },
			OnCheck:      func(status.PreferenceRequest) { checks++ },
		})
	}, testkit.WithSize(300, 220))
	h.SetLocale("en")
	retry := h.MustAccessByRole(ui.RoleButton, "Retry save")
	pt := ui.Point{X: retry.Bounds.X + 10, Y: retry.Bounds.Y + retry.Bounds.H/2}
	h.Press(pt, 0)
	second := f.Begin("save")
	f.Receive(second.PreferenceRequest, status.SaveUnknown, "", "")
	bump()
	h.Frame()
	h.Release(pt)
	if saves != 0 || checks != 0 {
		t.Fatalf("replaced recovery action inherited a press: saves=%d checks=%d", saves, checks)
	}
	if err := h.Click("Check save result"); err != nil || checks != 1 {
		t.Fatalf("explicit check: err=%v checks=%d", err, checks)
	}
}

func TestSwitchLabelTipFollowsAvailability(t *testing.T) {
	on, busy, label := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal("Sync")
	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			toggle.Switch(on, toggle.SwitchOptions{LabelFunc: label.Get, BusyFunc: busy.Get})
		})
	}, testkit.WithSize(240, 160))
	box := switchAccess(t, h, "Sync").Bounds
	h.MoveTo(ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2})
	h.Advance(time.Second)
	h.MustAccessByRole(ui.RoleTooltip, "Sync")
	label.Set("Retry")
	h.Frame()
	h.MustAccessByRole(ui.RoleTooltip, "Retry")
	busy.Set(true)
	h.Advance(time.Second)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("busy switch still exposes a label tip")
	}
	busy.Set(false)
	h.Frame()
	h.Advance(time.Second)
	h.MustAccessByRole(ui.RoleTooltip, "Retry")
	h.Key(0, ui.KeyEscape)
	label.Set("Send")
	h.Advance(time.Second)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok || on.Peek() {
		t.Fatal("dismissed tip reopened or toggled its switch")
	}
}
