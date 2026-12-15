package gallery

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/status"
)

// Legacy test-only compatibility bridge for source_cache_review_test.go until
// shared cache tests are pruned after wave merge.
func switchCode(index int, d *switchDemo, _ string) string {
	if d.Reduced.Get() {
		return "theme.WithReducedMotion(ui.NewSignal(true), func() {})"
	}
	return compiledExample(switchCodes[index])
}

func TestSwitchCatalogFormsCodeAndIsolation(t *testing.T) {
	for index, id := range switchIDs {
		e, ok := LookupCatalogID(id)
		if !ok || e.Legacy || e.Index != 121+index {
			t.Fatalf("entry %s", id)
		}
		for _, width := range []int{390, 1440} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + id)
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
	d := &s.Switches.Forms[7]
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
	family := newSwitchFamily()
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
	family := newSwitchFamily()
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
