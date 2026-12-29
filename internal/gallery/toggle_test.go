package gallery

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSwitchCatalogFormsCodeAndIsolation(t *testing.T) {
	for index, id := range switchIDs {
		e, ok := lookupCatalogKeyForTest(id)
		if !ok || e.Legacy || e.Code != switchCodes[index] {
			t.Fatalf("entry %s", id)
		}
		for _, width := range []int{390, 1440} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + codeForKeyForTest(id))
			tt := newGalleryTester(t, s.View, float32(width), 844)
			if !tt.HasText(galleryText("zh-Hans", "switchUsage")) {
				t.Fatal("missing actual page")
			}
			d := &s.Switches.Forms[index]
			before := choiceValues(d.Values)
			if err := tt.Click(galleryText("zh-Hans", "switchDisable")); err != nil {
				t.Fatal(err)
			}
			if !d.Disabled.Peek() || before != choiceValues(d.Values) || s.Switches.Forms[(index+1)%10].Disabled.Peek() || s.Switches.Previews[index].Disabled.Peek() {
				t.Fatal("settings leaked or reset values")
			}
			detail := s.switchDetail(index)
			code := detail.resolveCode()
			want := compiledExample(switchCodes[index])
			if detail.BuildCode != nil || code != want {
				t.Fatalf("%s expected static compiled example, dynamic=%v", switchCodes[index], detail.BuildCode != nil)
			}
			if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\nfunc view(){\n"+code+"\n}", 0); err != nil {
				t.Fatal(err)
			}
			s.locale = "en"
			tt.SetLocale("en")
			tt.Frame()
			if choiceValues(d.Values) != before {
				t.Fatal("language reset state")
			}
			if got := s.switchDetail(index).resolveCode(); got != want {
				t.Fatalf("%s snippet changed under English locale", switchCodes[index])
			}
			tt.Close()
			s.Close()
		}
	}
}

func TestSwitchMoodKeepsNameAndFocus(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Switch-06")
	tt := newGalleryTester(t, s.View, 1280, 900)
	for _, tc := range []struct{ locale, name string }{
		{"zh-Hans", "开心状态"},
		{"en", "Happy mood"},
	} {
		tt.SetLocale(tc.locale)
		if a, ok := tt.AccessByRole(ui.RoleSwitch, tc.name); !ok || !a.Checked {
			t.Fatalf("initial %q switch = %+v, found %t", tc.name, a, ok)
		}
		mustClick(t, tt, tc.name)
		if a, ok := tt.AccessByRole(ui.RoleSwitch, tc.name); !ok || a.Checked || !a.Focused {
			t.Fatalf("%q after click = %+v, found %t", tc.name, a, ok)
		}
		tt.Key(0, ui.KeySpace)
		if a, ok := tt.AccessByRole(ui.RoleSwitch, tc.name); !ok || !a.Checked || !a.Focused {
			t.Fatalf("%q after Space = %+v, found %t", tc.name, a, ok)
		}
	}
}

func TestSwitchLeadingIconExample(t *testing.T) {
	s := New()
	defer s.Close()
	hasSection := func(index int, id string) bool {
		for _, stage := range s.switchDetail(index).Stages {
			if stage.ID == id {
				return true
			}
		}
		return false
	}
	if !hasSection(3, "icon-row") || hasSection(2, "icon-row") {
		t.Fatal("leading-icon example is not scoped to Switch-04")
	}
	code := s.switchDetail(3).resolveCode()
	if code != compiledExample("Switch-04") || !strings.Contains(code, "Icon:        icons.Bell") || !strings.Contains(code, "Card:        true") {
		t.Fatalf("leading-icon code missed its contract:\n%s", code)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\nfunc view(){\n"+code+"\n}", 0); err != nil {
		t.Fatal(err)
	}
}

func TestSwitchMockAutoSaveClockAndWindowDisposal(t *testing.T) {
	s := New()
	d := &s.Switches.ensure().Forms[7]
	tt := newGalleryTester(t, func() { renderSwitch(7, d, false) }, 420, 400)
	click := func() {
		a, ok := tt.AccessByRole(ui.RoleSwitch, galleryText("zh-Hans", "switchNotifications"))
		if !ok {
			t.Fatal("missing switch")
		}
		tt.ClickAt(ui.Point{X: a.Bounds.X + 10, Y: a.Bounds.Y + 20})
	}
	click()
	if d.Field.State != status.Saving || d.Field.Stored {
		t.Fatal("no pending intent")
	}
	tt.Advance(600 * time.Millisecond)
	if d.Field.State != status.Saving {
		t.Fatal("premature receipt")
	}
	tt.Advance(200 * time.Millisecond)
	if d.Field.State != status.Confirmed || !d.Field.Stored {
		t.Fatal("missing mock receipt")
	}
	d.Unknown.Set(true)
	click()
	if d.Unknown.Peek() {
		t.Fatal("next-save override was not consumed")
	}
	tt.Advance(time.Second)
	if d.Field.State != status.SaveUnknown {
		t.Fatal("unknown was confirmed")
	}
	if d.unacknowledged != d.Field.PendingRequest() || !d.Field.Stored {
		t.Fatal("fixture lost the original write or certified it before reconciliation")
	}
	if err := tt.Click("核对保存结果"); err != nil {
		t.Fatal(err)
	}
	if d.Field.State != status.Confirmed || d.Field.Stored || d.unacknowledged.Request != 0 {
		t.Fatal("check did not reconcile")
	}
	d.Fail.Set(true)
	click()
	if d.Fail.Peek() {
		t.Fatal("next-save failure was not consumed")
	}
	tt.Advance(time.Second)
	if d.Field.State != status.SaveFailed || d.Field.Stored {
		t.Fatal("failure changed the stored value")
	}
	if err := tt.Click("重试保存"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if d.Field.State != status.Confirmed || !d.Field.Stored {
		t.Fatal("retry inherited a previous outcome override")
	}
	click()
	pending := d.pending
	s.Close()
	if d.Field.Receive(pending, status.Confirmed, "late", "") {
		t.Fatal("disposed demo accepted receipt")
	}
}

func TestSwitchMockCheckRequiresAnAppliedWrite(t *testing.T) {
	demo := newSwitchDemo(7, "check")
	d := &demo
	defer d.Field.Close()
	d.Field.Edit(true)
	request := d.Field.Begin("save").PreferenceRequest
	d.Field.Receive(request, status.SaveUnknown, "", "")
	tt := newGalleryTester(t, func() { renderSwitch(7, d, false) }, 420, 320)
	if err := tt.Click("核对保存结果"); err != nil {
		t.Fatal(err)
	}
	if d.Field.State != status.SaveUnknown || d.Field.Stored || d.Field.PendingRequest() != request {
		t.Fatal("check certified a request with no matching applied write")
	}
}

func TestSwitchMockReplyPausesWhileHiddenAndResumesOnce(t *testing.T) {
	family := new(switchFamily).ensure()
	defer family.close()
	d := &family.Forms[7]
	show := ui.NewSignal(true)
	tt := newGalleryTester(t, func() {
		ui.Show(show, func() { renderSwitch(7, d, false) })
	}, 480, 400)
	label := galleryText("zh-Hans", "switchNotifications")
	mustClick(t, tt, label)
	request := d.pending
	a, ok := tt.AccessByRole(ui.RoleSwitch, label)
	if !ok || !a.Busy || !a.Disabled || request.Request == 0 || d.cancelReply == nil {
		t.Fatalf("missing busy state or pending reply: %+v", a)
	}
	show.Set(false)
	tt.Frame()
	if tt.Timers() != 0 || d.cancelReply != nil {
		t.Fatalf("hidden switch retained %d timers", tt.Timers())
	}
	tt.Advance(time.Second)
	if d.Field.State != status.Saving || d.pending != request {
		t.Fatal("hidden switch consumed its receipt")
	}
	show.Set(true)
	tt.Frame()
	tt.Frame()
	a, ok = tt.AccessByRole(ui.RoleSwitch, label)
	if !ok || a.Busy || a.Disabled || !a.Checked || d.Field.State != status.Confirmed || d.pending.Request != 0 || d.cancelReply != nil {
		t.Fatalf("reopened switch lost the original receipt: %+v, state=%v", a, d.Field.State)
	}
	mustClick(t, tt, label)
	next := d.pending
	if d.cancelReply == nil || next.Request == 0 || next == request {
		t.Fatal("no new request and timer for the next edit")
	}
	family.close()
	if d.cancelReply != nil || tt.Timers() != 0 || d.Field.Receive(next, status.Confirmed, "", "") {
		t.Fatal("disposed switch retained an active request")
	}
}

func TestSwitchMockReplyPausesInHiddenWindow(t *testing.T) {
	family := new(switchFamily).ensure()
	defer family.close()
	d := &family.Forms[7]
	tt := newGalleryTester(t, func() { renderSwitch(7, d, false) }, 480, 400)
	label := galleryText("zh-Hans", "switchNotifications")
	mustClick(t, tt, label)
	pending, due := d.pending, d.due
	if pending.Request == 0 || d.cancelReply == nil {
		t.Fatal("no pending save")
	}
	tt.SetWindowHidden(true)
	if tt.Timers() != 0 || d.cancelReply != nil {
		t.Errorf("hidden window kept %d timers", tt.Timers())
	}
	tt.Advance(time.Second)
	if d.Field.State != status.Saving || d.pending != pending || d.due != due || d.Field.Stored {
		t.Fatalf("hidden window consumed the receipt: state=%v stored=%t", d.Field.State, d.Field.Stored)
	}
	tt.SetWindowHidden(false)
	a, ok := tt.AccessByRole(ui.RoleSwitch, label)
	if !ok || a.Busy || !a.Checked || d.Field.State != status.Confirmed || !d.Field.Stored || d.pending.Request != 0 || d.cancelReply != nil || tt.Timers() != 0 {
		t.Fatalf("original receipt did not settle on show: %+v state=%v timers=%d", a, d.Field.State, tt.Timers())
	}
	tt.SetWindowHidden(true)
	tt.SetWindowHidden(false)
	if d.pending.Request != 0 || d.cancelReply != nil || tt.Timers() != 0 || !d.Field.Stored {
		t.Fatal("show scheduled a second receipt")
	}

	mustClick(t, tt, label)
	next, deadline := d.pending, d.due
	tt.Advance(200 * time.Millisecond)
	tt.SetWindowHidden(true)
	tt.Advance(200 * time.Millisecond)
	tt.SetWindowHidden(false)
	if next.Request == 0 || next == pending || d.pending != next || d.due != deadline || d.Field.State != status.Saving || d.cancelReply == nil {
		t.Fatal("show before the deadline replaced or finished the original request")
	}
	tt.Advance(300 * time.Millisecond)
	if d.Field.State != status.Confirmed || d.Field.Stored || d.pending.Request != 0 || d.cancelReply != nil {
		t.Fatal("show restarted the full save delay")
	}
}

func TestSwitchBasicRowNarrowsWhileDescriptiveStaysWide(t *testing.T) {
	measureRow := func(t *testing.T, s *State, tt *ui.Tester, route, label string, width, height float32) ui.Rect {
		t.Helper()
		s.RestoreBrowserLocation(route)
		tt.Resize(width, height)
		tt.Frame()
		_, full := requireControlInViewport(t, tt, ui.RoleSwitch, label, width, height)
		return full
	}

	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.locale = locale
			s.RestoreBrowserLocation("#components/Switch-01")
			tt := newGalleryTester(t, s.View, 1440, 900)
			tt.SetLocale(locale)

			basicLabel := galleryText(locale, "switchLabel")
			descLabel := galleryText(locale, "switchNotifications")

			basic := measureRow(t, s, tt, "#components/Switch-01", basicLabel, 1440, 900)
			desc := measureRow(t, s, tt, "#components/Switch-07", descLabel, 1440, 900)
			t.Logf("Switch-01 width=%.2f Switch-07 width=%.2f", basic.W, desc.W)

			if basic.W < 300 || basic.W > 330 {
				t.Fatalf("Switch-01 row width = %.2f, want ~320 (two-thirds of 480)", basic.W)
			}
			if desc.W < 460 || desc.W > 490 {
				t.Fatalf("Switch-07 descriptive row width = %.2f, want ~480", desc.W)
			}
			if desc.W-basic.W < 140 {
				t.Fatalf("expected Switch-01 (%.2f) to be noticeably narrower than Switch-07 (%.2f)", basic.W, desc.W)
			}

			// Narrow viewport must stay unclipped within bounds and remain interactive.
			narrow := measureRow(t, s, tt, "#components/Switch-01", basicLabel, 390, 844)
			if narrow.W > 320.5 {
				t.Fatalf("Switch-01 narrow width = %.2f, want <= 320", narrow.W)
			}
			before := s.Switches.Forms[0].Values[0].Peek()
			mustClick(t, tt, basicLabel)
			if s.Switches.Forms[0].Values[0].Peek() == before {
				t.Fatal("Switch-01 did not toggle on click")
			}
		})
	}
}

func TestSettingSwitchFirstRowStaysAnchoredAcrossFeedbackStates(t *testing.T) {
	t.Run("setting-switch-01-autosave", func(t *testing.T) {
		for _, tc := range []struct {
			mode   theme.AppearanceMode
			locale string
			retry  string
			check  string
		}{
			{theme.AppearanceLight, "en", "Retry save", "Check save result"},
			{theme.AppearanceDark, "zh-Hans", "重试保存", "核对保存结果"},
		} {
			s := New()
			s.ComponentsOnly = true
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode}))
			s.RestoreBrowserLocation("#components/AutoSaveSwitch-01")
			tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(tc.locale)
			tt.Frame()

			label := galleryText(tc.locale, "switchNotifications")
			initial, ok := tt.AccessByRole(ui.RoleSwitch, label)
			if !ok {
				t.Fatalf("%v/%s: missing AutoSaveSwitch-01 switch", tc.mode, tc.locale)
			}
			assertAnchored := func(phase string, node ui.AccessInfo, want status.SaveState) {
				t.Helper()
				if state := s.Switches.Forms[7].Field.State; state != want || node.Bounds.Empty() {
					t.Fatalf("%s: save state %v, want %v with a visible switch", phase, state, want)
				}
				if delta := node.Bounds.Y - initial.Bounds.Y; delta < -0.5 || delta > 0.5 {
					t.Fatalf("%v/%s AutoSaveSwitch-01 %s shifted Y from %.1f to %.1f (delta %.1f)",
						tc.mode, tc.locale, phase, initial.Bounds.Y, node.Bounds.Y, delta)
				}
				if delta := node.Bounds.Center().Y - initial.Bounds.Center().Y; delta < -0.5 || delta > 0.5 {
					t.Fatalf("%v/%s AutoSaveSwitch-01 %s shifted center Y from %.1f to %.1f (delta %.1f)",
						tc.mode, tc.locale, phase, initial.Bounds.Center().Y, node.Bounds.Center().Y, delta)
				}
			}

			// Saving -> Failed (+ Retry save) -> Retrying -> Confirmed.
			mustClick(t, tt, galleryText(tc.locale, "switchSimulateFailure"))
			tt.ClickAt(initial.Bounds.Center())
			saving, ok := tt.AccessByRole(ui.RoleSwitch, label)
			if !ok || !saving.Busy {
				t.Fatalf("%v/%s: expected busy switch during save: ok=%v node=%+v", tc.mode, tc.locale, ok, saving)
			}
			assertAnchored("saving", saving, status.Saving)

			tt.Advance(800 * time.Millisecond)
			failed, ok := tt.AccessByRole(ui.RoleSwitch, label)
			if !ok || !failed.Invalid {
				t.Fatalf("%v/%s: expected invalid switch after failure: ok=%v node=%+v", tc.mode, tc.locale, ok, failed)
			}
			assertAnchored("failed", failed, status.SaveFailed)
			retryBtn, ok := tt.AccessByRole(ui.RoleButton, tc.retry)
			if !ok || retryBtn.Bounds.Y < failed.Bounds.Y+failed.Bounds.H {
				t.Fatalf("%v/%s: retry button should expand below switch row: switch=%+v btn=%+v", tc.mode, tc.locale, failed.Bounds, retryBtn.Bounds)
			}

			tt.ClickAt(retryBtn.Bounds.Center())
			retrying, _ := tt.AccessByRole(ui.RoleSwitch, label)
			assertAnchored("retrying", retrying, status.Saving)

			tt.Advance(800 * time.Millisecond)
			confirmed, _ := tt.AccessByRole(ui.RoleSwitch, label)
			assertAnchored("confirmed", confirmed, status.Confirmed)

			// Saving -> Unknown (+ Check save result) -> Confirmed.
			mustClick(t, tt, galleryText(tc.locale, "switchSimulateUnknown"))
			tt.ClickAt(initial.Bounds.Center())
			savingUnknown, _ := tt.AccessByRole(ui.RoleSwitch, label)
			assertAnchored("saving-unknown", savingUnknown, status.Saving)

			tt.Advance(800 * time.Millisecond)
			unknown, _ := tt.AccessByRole(ui.RoleSwitch, label)
			assertAnchored("unknown", unknown, status.SaveUnknown)
			checkBtn, ok := tt.AccessByRole(ui.RoleButton, tc.check)
			if !ok || checkBtn.Bounds.Y < unknown.Bounds.Y+unknown.Bounds.H {
				t.Fatalf("%v/%s: check button should expand below switch row: switch=%+v btn=%+v", tc.mode, tc.locale, unknown.Bounds, checkBtn.Bounds)
			}
			tt.ClickAt(checkBtn.Bounds.Center())
			reconciled, _ := tt.AccessByRole(ui.RoleSwitch, label)
			assertAnchored("reconciled", reconciled, status.Confirmed)

			if _, present := tt.AccessByRole(ui.RoleButton, tc.check); present {
				t.Fatal("reconciliation action remained after confirmation")
			}

			tt.Close()
			s.Close()
		}
	})

	t.Run("setting-switch-03-error", func(t *testing.T) {
		for _, tc := range []struct {
			mode   theme.AppearanceMode
			locale string
			width  float32
			height float32
		}{
			{theme.AppearanceBlack, "en", 1440, 900},
			{theme.AppearanceLight, "zh-Hans", 1440, 900},
			{theme.AppearanceDark, "en", 390, 844},
		} {
			s := New()
			s.ComponentsOnly = true
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode}))
			s.RestoreBrowserLocation("#components/SwitchRow-02")
			tt := newGalleryTester(t, s.View, tc.width, tc.height, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(tc.locale)
			tt.Frame()

			label := galleryText(tc.locale, "switchRequired")
			initial, ok := tt.AccessByRole(ui.RoleSwitch, label)
			if !ok || !initial.Invalid {
				t.Fatalf("%v/%s: expected initial invalid SwitchRow-02: ok=%v node=%+v", tc.mode, tc.locale, ok, initial)
			}
			errRect, okErr := tt.Find(galleryText(tc.locale, "switchRequiredError"))
			if !okErr || errRect.Y <= initial.Bounds.Y {
				t.Fatalf("%v/%s: expected error below title line: switch=%+v err=%+v", tc.mode, tc.locale, initial.Bounds, errRect)
			}

			// Repeated clicks at the same first-row switch coordinate toggle cleanly without vertical drift.
			clickPt := ui.Point{X: initial.Bounds.X + initial.Bounds.W - 20, Y: initial.Bounds.Y + 18}
			tt.ClickAt(clickPt)
			accepted, ok := tt.AccessByRole(ui.RoleSwitch, label)
			if !ok || accepted.Invalid || !accepted.Checked {
				t.Fatalf("%v/%s: expected accepted SwitchRow-02: ok=%v node=%+v", tc.mode, tc.locale, ok, accepted)
			}
			if delta := accepted.Bounds.Y - initial.Bounds.Y; delta < -0.5 || delta > 0.5 {
				t.Fatalf("%v/%s: SwitchRow-02 shifted Y on clearing error from %.1f to %.1f (delta %.1f)",
					tc.mode, tc.locale, initial.Bounds.Y, accepted.Bounds.Y, delta)
			}

			tt.ClickAt(clickPt)
			reopened, ok := tt.AccessByRole(ui.RoleSwitch, label)
			if !ok || !reopened.Invalid || reopened.Checked {
				t.Fatalf("%v/%s: second click at same coordinates did not restore error: ok=%v node=%+v", tc.mode, tc.locale, ok, reopened)
			}
			if delta := reopened.Bounds.Y - initial.Bounds.Y; delta < -0.5 || delta > 0.5 {
				t.Fatalf("%v/%s: SwitchRow-02 shifted Y on restoring error from %.1f to %.1f (delta %.1f)",
					tc.mode, tc.locale, initial.Bounds.Y, reopened.Bounds.Y, delta)
			}

			tt.Close()
			s.Close()
		}
	})
}

func TestSettingSwitchSimulationTargets(t *testing.T) {
	for _, size := range []string{"desktop", "wrapped"} {
		t.Run(size, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}))
			s.RestoreBrowserLocation("#components/AutoSaveSwitch-01")
			tt := newGalleryTester(t, s.View, 1440, 900)
			tt.SetLocale("en")
			d := &s.Switches.Forms[7]
			box := func(key string) ui.AccessInfo {
				return validationTarget(t, tt, ui.RoleCheckBox, galleryText("en", key))
			}
			if size == "wrapped" {
				s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: theme.BaseSizeMax}}))
				tt.Resize(960, 1160)
				tt.SetZoom(1.15)
				tt.Frame()
			}
			row := validationTarget(t, tt, ui.RoleSwitch, galleryText("en", "switchNotifications"))
			fail, unknown := box("switchSimulateFailure"), box("switchSimulateUnknown")
			reduce := box("switchReduced")
			click := func(target ui.AccessInfo) {
				t.Helper()
				b := target.Bounds
				tt.ClickAt(ui.Point{X: b.X + b.H/3, Y: b.Y + b.H/3})
				if !tt.Focused(target.Name) {
					t.Fatalf("click at original %q bounds %v missed", target.Name, b)
				}
			}
			check := func(want status.SaveState, stored bool) {
				t.Helper()
				if d.Field.State != want || d.Field.Stored != stored {
					t.Fatalf("got state %v stored %t, want %v %t", d.Field.State, d.Field.Stored, want, stored)
				}
				checkValidationTargets(t, tt, fail, unknown, reduce)
				assertStableY(t, row.Name, row.Bounds.Y, validationTarget(t, tt, row.Role, row.Name).Bounds.Y)
				if want != status.Saving {
					detail := validationTarget(t, tt, ui.RoleText, d.Field.Detail)
					if detail.Bounds.Y < row.Bounds.Y+row.Bounds.H || detail.Bounds.Y+detail.Bounds.H >= reduce.Bounds.Y {
						t.Fatalf("receipt %v outside switch %v and settings %v", detail.Bounds, row.Bounds, reduce.Bounds)
					}
				}
			}
			before := d.Field.Stored
			tt.ClickAt(row.Bounds.Center())
			check(status.Saving, before)
			click(reduce)
			tt.Advance(time.Second)
			check(status.Confirmed, !before)
			click(fail)
			if !d.Fail.Peek() {
				t.Fatal("failure simulation did not arm")
			}
			tt.ClickAt(row.Bounds.Center())
			tt.Advance(time.Second)
			check(status.SaveFailed, !before)
			if d.Fail.Peek() || d.Field.Value != before {
				t.Fatal("failure simulation was not consumed or lost the draft")
			}
			click(unknown)
			tt.Key(0, ui.KeySpace)
			retry := validationTarget(t, tt, ui.RoleButton, "Retry save")
			if retry.Bounds.Y+retry.Bounds.H >= reduce.Bounds.Y {
				t.Fatal("retry overlapped settings")
			}
			tt.ClickAt(retry.Bounds.Center())
			check(status.Saving, !before)
			tt.Advance(time.Second)
			check(status.Confirmed, before)
			click(unknown)
			tt.ClickAt(row.Bounds.Center())
			tt.Advance(time.Second)
			check(status.SaveUnknown, before)
			if d.Unknown.Peek() || d.unacknowledged != d.Field.PendingRequest() {
				t.Fatal("unknown request not retained for reconciliation")
			}
			click(reduce)
			mustClick(t, tt, "Check save result")
			check(status.Confirmed, !before)
			if d.unacknowledged.Request != 0 || !tt.HasExactText(galleryText("en", "switchMockChecked")) {
				t.Fatal("check did not reconcile the original save")
			}
		})
	}
}

func TestSettingSwitchRetryAfterLocaleChange(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/AutoSaveSwitch-01")
	tt := newGalleryTester(t, s.View, 1100, 850)
	tt.SetLocale("en")
	mustClick(t, tt, galleryText("en", "switchSimulateFailure"))
	mustClick(t, tt, galleryText("en", "switchNotifications"))
	tt.Advance(time.Second)
	tt.SetLocale("zh-Hans")
	fail := validationTarget(t, tt, ui.RoleCheckBox, galleryText("zh-Hans", "switchSimulateFailure"))
	if !tt.HasExactText(galleryText("en", "switchMockReceipt")) {
		t.Fatal("switching languages replaced the original receipt")
	}
	mustClick(t, tt, "重试保存")
	checkValidationTargets(t, tt, fail)
	tt.Advance(time.Second)
	checkValidationTargets(t, tt, fail)
	if !tt.HasExactText(galleryText("zh-Hans", "switchMockReceipt")) {
		t.Fatal("retry did not show the new receipt in the active language")
	}
	tt.ClickAt(fail.Bounds.Center())
	if !tt.Focused(fail.Name) || !s.Switches.Forms[7].Fail.Peek() {
		t.Fatal("failure simulation missed after retrying a receipt in another language")
	}
}

func TestSettingSwitchConstrainedStage(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	width := ui.NewSignal[float32](660)
	tt := newGalleryTester(t, func() {
		s.documentState().contentWidth = ui.NewMemo(width.Get)
		ui.Column().Style(style.Width(width.Get)).Children(func() {
			s.renderDocumentStage(s.switchDetail(7).Stages[0], width.Peek())
		})
	}, 1200, 900, reducedMotionTesterOptions)
	tt.SetLocale("en")
	d := &s.Switches.Forms[7]
	row := func() ui.AccessInfo {
		return validationTarget(t, tt, ui.RoleSwitch, galleryText("en", "switchNotifications"))
	}
	resize := func(w float32) ui.AccessInfo {
		t.Helper()
		width.Set(w)
		tt.Frame()
		a := row()
		if a.Bounds.W != min(w, 480) || a.Bounds.Center().X != w/2 {
			t.Fatalf("switch not centered in %v: %v", w, a.Bounds)
		}
		return a
	}
	// Find where the actual card starts wrapping with the test window's font.
	full := resize(660)
	low, high := 240, 480
	for high-low > 1 {
		mid := (low + high) / 2
		if resize(float32(mid)).Bounds.H > full.Bounds.H {
			low = mid
		} else {
			high = mid
		}
	}
	if high >= 480 || resize(float32(low)).Bounds.H <= full.Bounds.H {
		t.Fatalf("no card wrap boundary below the stage cap: %d", high)
	}
	for _, w := range []int{high - 2, high - 1, high, 300} {
		target := resize(float32(w))
		heading := validationTarget(t, tt, ui.RoleText, galleryText("en", "documentExample01"))
		box := func(key string) ui.AccessInfo {
			return validationTarget(t, tt, ui.RoleCheckBox, galleryText("en", key))
		}
		disable, unknown := box("switchDisable"), box("switchSimulateUnknown")
		blocked := func(want status.SaveState) {
			t.Helper()
			request, value := d.Field.PendingRequest(), d.Field.Value
			tt.ClickAt(target.Bounds.Center())
			if !row().Disabled || d.Field.State != want || d.Field.PendingRequest() != request || d.Field.Value != value {
				t.Fatalf("switch accepted input in state %v", want)
			}
		}
		tt.ClickAt(disable.Bounds.Center())
		blocked(d.Field.State)
		tt.ClickAt(disable.Bounds.Center())
		tt.ClickAt(unknown.Bounds.Center())
		tt.ClickAt(target.Bounds.Center())
		blocked(status.Saving)
		checkValidationTargets(t, tt, heading, disable, unknown)
		tt.Advance(time.Second)
		blocked(status.SaveUnknown)
		checkValidationTargets(t, tt, heading, disable, unknown)
		action := validationTarget(t, tt, ui.RoleButton, "Check save result")
		detail := validationTarget(t, tt, ui.RoleText, d.Field.Detail)
		if detail.Bounds.Y < target.Bounds.Y+target.Bounds.H || action.Bounds.Y < detail.Bounds.Y+detail.Bounds.H ||
			action.Bounds.Y+action.Bounds.H >= heading.Bounds.Y || action.Bounds.X != target.Bounds.X {
			t.Fatalf("overlapping or misaligned switch at %d: %v, %v, %v, %v", w, target.Bounds, detail.Bounds, action.Bounds, heading.Bounds)
		}
		tt.ClickAt(action.Bounds.Center())
		if d.Field.State != status.Confirmed || d.unacknowledged.Request != 0 {
			t.Fatal("check action did not reconcile the original save")
		}
		checkValidationTargets(t, tt, heading, disable, unknown)
	}
}

func TestSwitchTrackTextFollowsLocale(t *testing.T) {
	d := newSwitchDemo(4, "switch-gallery")
	t.Cleanup(d.Field.Close)
	tt := newGalleryTester(t, func() { renderSwitch(4, &d, false) }, 420, 240)
	check := func(name, numeric, text, digit string, on, focused bool) {
		t.Helper()
		first := validationTarget(t, tt, ui.RoleSwitch, name)
		second := validationTarget(t, tt, ui.RoleSwitch, numeric)
		if first.Checked != on || first.Focused != focused || second.Checked != (digit == "1") ||
			!tt.HasExactText(text) || !tt.HasExactText(digit) {
			t.Fatalf("want %q and %q, got %q, switches = %+v, %+v", text, digit, tt.Texts(), first, second)
		}
	}
	tt.SetLocale("en")
	check("Wrap lines", "Numeric state", "On", "0", true, false)
	mustClick(t, tt, "Wrap lines")
	check("Wrap lines", "Numeric state", "Off", "0", false, true)
	tt.SetLocale("zh-Hans")
	check("自动换行", "数字状态", "关", "0", false, true)
	tt.Key(0, ui.KeySpace)
	check("自动换行", "数字状态", "开", "0", true, true)
	mustClick(t, tt, "数字状态")
	check("自动换行", "数字状态", "开", "1", true, false)
	tt.SetLocale("en")
	tt.Key(0, ui.KeySpace)
	check("Wrap lines", "Numeric state", "On", "0", true, false)
}
