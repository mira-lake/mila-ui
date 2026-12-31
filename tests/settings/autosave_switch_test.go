package settings_test

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func autoSaveMotionPending(h *testkit.Harness) bool {
	return h.FrameRequested() || h.Animating() || h.Timers() > 0
}

func autoSaveSwitchAccess(t *testing.T, h *testkit.Harness, name string) ui.AccessInfo {
	t.Helper()
	return h.MustAccessByRole(ui.RoleSwitch, name)
}

func autoSaveSwitchClick(t *testing.T, h *testkit.Harness, name string) {
	t.Helper()
	a := autoSaveSwitchAccess(t, h, name)
	h.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + min(float32(16), a.Bounds.H/2)})
}

func autoSaveSwitchPixel(c s.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}

func TestAutoSaveSwitchKeepsTransientStatesLegible(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		field := settings.PreferenceField[bool]{Known: true}
		disabled := ui.NewSignal(false)

		h := testkit.New(t, func() {
			settings.AutoSaveSwitch(&field, settings.AutoSaveSwitchOptions{
				Title:   prop.Str("Notifications"),
				Card:    true,
				OnSave:  func(settings.PreferenceChange) {},
				OnCheck: func(settings.PreferenceRequest) {},
			}).Disabled(disabled)
		}, testkit.WithSize(240, 180), testkit.WithMode(mode), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		tok := h.Tokens().Peek()
		row := autoSaveSwitchAccess(t, h, "Notifications").Bounds
		titleBox := image.Rect(int(row.X)+12, int(row.Y)+15, int(row.X)+135, int(row.Y)+45)
		titlePixels := func() []byte {
			var pixels []byte
			img := h.Image()
			for y := titleBox.Min.Y; y < titleBox.Max.Y; y++ {
				i := img.PixOffset(titleBox.Min.X, y)
				pixels = append(pixels, img.Pix[i:i+titleBox.Dx()*4]...)
			}
			return pixels
		}
		idleTitle := titlePixels()
		for _, tc := range []struct {
			state  status.SaveState
			label  string
			action string
			locked bool
		}{
			{status.Saving, "Saving", "", true},
			{status.SaveUnknown, "Result unknown", "Check save result", true},
			{status.SaveFailed, "Save failed", "Retry save", false},
		} {
			field.State = tc.state
			field.Refresh()
			h.Frame()
			info := autoSaveSwitchAccess(t, h, "Notifications")
			if info.Disabled != tc.locked || info.Busy != (tc.state == status.Saving) ||
				!strings.Contains(info.Description, tc.label) || !bytes.Equal(titlePixels(), idleTitle) {
				t.Fatalf("mode=%v state=%v: switch info=%+v", mode, tc.state, info)
			}
			if tc.state == status.SaveUnknown {
				got := h.Image().RGBAAt(int(row.X+row.W/2), int(row.Y))
				if want := autoSaveSwitchPixel(tok.Status.Warning.Mark); got != want {
					t.Fatalf("mode=%v: unknown card edge got %v, want %v", mode, got, want)
				}
			}
			if tc.action != "" {
				action := h.MustAccessByRole(ui.RoleButton, tc.action)
				if action.Disabled {
					t.Fatalf("mode=%v state=%v: recovery action is unavailable: %+v", mode, tc.state, action)
				}
				box := action.Bounds
				got := h.Image().RGBAAt(int(box.X+box.W/2), int(math.Round(float64(box.Y))))
				if want := autoSaveSwitchPixel(tok.Border.Control); got != want {
					t.Fatalf("mode=%v state=%v: recovery button edge got %v, want %v", mode, tc.state, got, want)
				}
			}
		}
		field.State = status.Unchanged
		disabled.Set(true)
		field.Refresh()
		h.Frame()
		if !autoSaveSwitchAccess(t, h, "Notifications").Disabled || bytes.Equal(titlePixels(), idleTitle) {
			t.Fatalf("mode=%v: actual disabled state still looks active", mode)
		}
	}
}

func TestAutoSaveSwitchReceiptsRetryUnknownAndClose(t *testing.T) {
	f := settings.PreferenceField[bool]{
		Ref:         settings.PreferenceRef{Target: "project-a", Window: "window-a", Scope: "user"},
		ID:          "notify",
		Known:       true,
		StoredKnown: true,
	}
	var requests []settings.PreferenceChange
	var checks []settings.PreferenceRequest
	h := testkit.New(t, func() {
		settings.AutoSaveSwitch(&f, settings.AutoSaveSwitchOptions{
			Title:   prop.Str("Notify"),
			OnSave:  func(r settings.PreferenceChange) { requests = append(requests, r) },
			OnCheck: func(r settings.PreferenceRequest) { checks = append(checks, r) },
		})
	}, testkit.WithSize(360, 300))
	f.Detail = "Old receipt detail"
	f.Refresh()
	h.Frame()
	if len(requests) != 0 {
		t.Fatal("render dispatched a write")
	}
	autoSaveSwitchClick(t, h, "Notify")
	if len(requests) != 1 || !f.Value || f.Stored || f.State != status.Saving {
		t.Fatal("intent was treated as confirmed")
	}
	if f.Detail != "" || h.HasText("Old receipt detail") {
		t.Fatal("new request displayed an old receipt detail")
	}
	first := requests[0]
	autoSaveSwitchClick(t, h, "Notify")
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
	h.Frame()
	autoSaveSwitchClick(t, h, "Notify")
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
	h.Frame()
	autoSaveSwitchClick(t, h, "Notify")
	third := requests[2].PreferenceRequest
	// An external newer draft cannot be certified by an older version receipt.
	f.Edit(true)
	if f.Receive(third, status.Confirmed, "old", "") || f.State != status.Unsaved || f.Stored || !f.Value {
		t.Fatal("old version certified current draft")
	}
	h.SetLocale("en")
	if !h.HasText("The previous version’s save result was checked. Your current changes are unsaved. · old") {
		t.Fatalf("English receipt lost the host detail or draft state: %v", h.Texts())
	}
	f.Detail = "The host supplied a replacement"
	f.Refresh()
	h.Frame()
	if !h.HasText(f.Detail) {
		t.Fatal("built-in copy masked an explicitly supplied detail")
	}
	f.Close()
	h.Frame()
	if !autoSaveSwitchAccess(t, h, "Notify").Disabled || f.Receive(third, status.Confirmed, "late", "") {
		t.Fatal("closed field accepted work")
	}
}

func TestAutoSaveSwitchUnknownReadOnlyAndEnglish(t *testing.T) {
	f := settings.PreferenceField[bool]{}
	writes := 0
	h := testkit.New(t, func() {
		settings.AutoSaveSwitch(&f, settings.AutoSaveSwitchOptions{
			Title:  prop.Str("Setting"),
			OnSave: func(settings.PreferenceChange) { writes++ },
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
	f.Refresh()
	h.Frame()
	autoSaveSwitchClick(t, h, "Setting")
	if writes != 0 {
		t.Fatal("read-only wrote")
	}
	f.ReadOnly = false
	f.State = status.SaveFailed
	f.Refresh()
	h.Frame()
	if !h.HasText("Save failed · changes retained") || !h.HasText("Retry save") {
		t.Fatal("save feedback not localized")
	}
}

func TestAutoSaveSwitchRecoveryActionsKeepTheirIdentity(t *testing.T) {
	f := settings.PreferenceField[bool]{Known: true}
	f.Edit(true)
	first := f.Begin("save")
	f.Receive(first.PreferenceRequest, status.SaveFailed, "", "")
	saves, checks := 0, 0
	h := testkit.New(t, func() {
		settings.AutoSaveSwitch(&f, settings.AutoSaveSwitchOptions{
			Title:   prop.Str("Setting"),
			OnSave:  func(settings.PreferenceChange) { saves++ },
			OnCheck: func(settings.PreferenceRequest) { checks++ },
		})
	}, testkit.WithSize(300, 220), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	retry := h.MustAccessByRole(ui.RoleButton, "Retry save")
	pt := ui.Point{X: retry.Bounds.X + 10, Y: retry.Bounds.Y + retry.Bounds.H/2}
	h.Press(pt, 0)
	second := f.Begin("save")
	f.Receive(second.PreferenceRequest, status.SaveUnknown, "", "")
	h.Frame()
	h.Release(pt)
	if saves != 0 || checks != 0 {
		t.Fatalf("replaced recovery action inherited a press: saves=%d checks=%d", saves, checks)
	}
	if err := h.Click("Check save result"); err != nil || checks != 1 {
		t.Fatalf("explicit check: err=%v checks=%d", err, checks)
	}
}

func TestAutoSaveSwitchDisabledContract(t *testing.T) {
	field := settings.PreferenceField[bool]{Known: true}
	saves := 0
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			return settings.AutoSaveSwitch(&field, settings.AutoSaveSwitchOptions{
				Title: prop.Str("AutoSaveContract"),
				Card:  true,
				OnSave: func(ch settings.PreferenceChange) {
					saves++
					field.Receive(ch.PreferenceRequest, status.Confirmed, "", "")
				},
			})
		},
		ChurnInternal: func(h *testkit.Harness) {
			prev := field.State
			field.State = status.SaveUnknown
			field.Refresh()
			h.Frame()
			field.State = prev
			field.Refresh()
			h.Frame()
		},
		Trigger: func(h *testkit.Harness) {
			info := h.MustAccessByRole(ui.RoleSwitch, "AutoSaveContract")
			h.ClickAt(testkit.AccessCenter(info))
		},
		Fires: func() int { return saves },
	})
}

func TestAutoSaveSwitchRetryAndCheckGestureIdentityGuards(t *testing.T) {
	t.Run("retry press on A then remount onto B blocks stale save and fresh click on B saves once", func(t *testing.T) {
		fieldA := settings.PreferenceField[bool]{Ref: settings.PreferenceRef{Target: "a"}, Known: true}
		fieldB := settings.PreferenceField[bool]{Ref: settings.PreferenceRef{Target: "b"}, Known: true}
		fieldA.Edit(true)
		reqA := fieldA.Begin("save").PreferenceRequest
		fieldA.Receive(reqA, status.SaveFailed, "fail A", "")
		fieldB.Edit(true)
		reqB := fieldB.Begin("save").PreferenceRequest
		fieldB.Receive(reqB, status.SaveFailed, "fail B", "")

		cur := ui.NewSignal(&fieldA)
		var saved []string
		h := testkit.New(t, func() {
			ui.DynamicOn(cur.Get, func(f *settings.PreferenceField[bool]) {
				settings.AutoSaveSwitch(f, settings.AutoSaveSwitchOptions{
					Title:  prop.Str("AutoSave"),
					OnSave: func(ch settings.PreferenceChange) { saved = append(saved, ch.Ref.Target) },
				})
			})
		}, testkit.WithSize(300, 180), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		retryBounds := h.MustAccessByRole(ui.RoleButton, "Retry save").Bounds
		pt := ui.Point{X: retryBounds.X + retryBounds.W/2, Y: retryBounds.Y + retryBounds.H/2}

		h.Press(pt, 0)
		cur.Set(&fieldB)
		h.Frame()
		h.Release(pt)
		if len(saved) != 0 || fieldA.State != status.SaveFailed || fieldB.State != status.SaveFailed {
			t.Fatalf("retry swap A->B dispatched stale save: saved=%v A=%v B=%v", saved, fieldA.State, fieldB.State)
		}

		h.ClickAt(pt)
		if len(saved) != 1 || saved[0] != "b" {
			t.Fatalf("fresh retry on B saved=%v, want [b]", saved)
		}
	})

	t.Run("retry blocks replaced request and closed field mid-press", func(t *testing.T) {
		fieldA := settings.PreferenceField[bool]{Ref: settings.PreferenceRef{Target: "a"}, Known: true}
		fieldA.Edit(true)
		req1 := fieldA.Begin("save").PreferenceRequest
		fieldA.Receive(req1, status.SaveFailed, "err1", "")

		var cbLog []string
		h := testkit.New(t, func() {
			settings.AutoSaveSwitch(&fieldA, settings.AutoSaveSwitchOptions{
				Title:  prop.Str("AutoSave"),
				OnSave: func(ch settings.PreferenceChange) { cbLog = append(cbLog, ch.Ref.Target) },
			})
		}, testkit.WithSize(300, 180), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		retryBounds := h.MustAccessByRole(ui.RoleButton, "Retry save").Bounds
		pt := ui.Point{X: retryBounds.X + retryBounds.W/2, Y: retryBounds.Y + retryBounds.H/2}

		h.ClickAt(pt)
		if len(cbLog) != 1 || cbLog[0] != "a" {
			t.Fatalf("initial retry: cbLog=%v, want [a]", cbLog)
		}

		// Fail the new request (Request #2), press Retry, replace with Request #3 failure mid-press -> blocked.
		req2 := fieldA.PendingRequest()
		fieldA.Receive(req2, status.SaveFailed, "err2", "")
		h.Frame()
		h.Press(pt, 0)
		req3 := fieldA.Begin("save").PreferenceRequest
		fieldA.Receive(req3, status.SaveFailed, "err3", "")
		h.Release(pt)
		if len(cbLog) != 1 {
			t.Fatalf("request replacement mid-press dispatched retry: %v", cbLog)
		}

		// Close field mid-press -> blocked.
		h.Press(pt, 0)
		fieldA.Close()
		h.Release(pt)
		if len(cbLog) != 1 {
			t.Fatalf("closed field mid-press dispatched retry: %v", cbLog)
		}
	})

	t.Run("check press on A then remount onto B blocks stale check and fresh click on B checks once", func(t *testing.T) {
		fieldA := settings.PreferenceField[bool]{Ref: settings.PreferenceRef{Target: "a"}, Known: true}
		fieldB := settings.PreferenceField[bool]{Ref: settings.PreferenceRef{Target: "b"}, Known: true}
		fieldA.Edit(true)
		reqA := fieldA.Begin("save").PreferenceRequest
		fieldA.Receive(reqA, status.SaveUnknown, "unk A", "")
		fieldB.Edit(true)
		reqB := fieldB.Begin("save").PreferenceRequest
		fieldB.Receive(reqB, status.SaveUnknown, "unk B", "")

		cur := ui.NewSignal(&fieldA)
		var checked []string

		h := testkit.New(t, func() {
			ui.DynamicOn(cur.Get, func(f *settings.PreferenceField[bool]) {
				settings.AutoSaveSwitch(f, settings.AutoSaveSwitchOptions{
					Title:   prop.Str("AutoSave"),
					OnSave:  func(settings.PreferenceChange) {},
					OnCheck: func(r settings.PreferenceRequest) { checked = append(checked, r.Ref.Target) },
				})
			})
		}, testkit.WithSize(300, 180), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		checkBounds := h.MustAccessByRole(ui.RoleButton, "Check save result").Bounds
		pt := ui.Point{X: checkBounds.X + checkBounds.W/2, Y: checkBounds.Y + checkBounds.H/2}

		h.Press(pt, 0)
		cur.Set(&fieldB)
		h.Frame()
		h.Release(pt)
		if len(checked) != 0 {
			t.Fatalf("check swap A->B dispatched stale check: %v", checked)
		}

		h.ClickAt(pt)
		if len(checked) != 1 || checked[0] != "b" {
			t.Fatalf("fresh check on B: checked=%v, want [b]", checked)
		}

		// Remount to nil mid-press -> blocked.
		h.Press(pt, 0)
		cur.Set(nil)
		h.Frame()
		h.Release(pt)
		if len(checked) != 1 {
			t.Fatalf("nil swap mid-press dispatched check: %v", checked)
		}
	})
}

func TestAutoSaveSwitchNilFieldAndZeroIdleTimers(t *testing.T) {
	h := testkit.New(t, func() {
		settings.AutoSaveSwitch(nil, settings.AutoSaveSwitchOptions{
			Title: prop.Str("Missing"),
		})
	}, testkit.WithSize(260, 120), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	if !h.HasText("Current setting has not been loaded") {
		t.Fatalf("nil AutoSaveSwitch did not show unloaded state: %v", h.Texts())
	}
	h.Advance(time.Second)
	if autoSaveMotionPending(h) {
		t.Fatalf("nil AutoSaveSwitch left motion/timers pending: timers=%d", h.Timers())
	}

	// DynamicOn swapping from nil -> known -> nil stays clean and idle.
	f := settings.PreferenceField[bool]{Known: true}
	cur := ui.NewSignal[*settings.PreferenceField[bool]](nil)
	h2 := testkit.New(t, func() {
		ui.DynamicOn(cur.Get, func(field *settings.PreferenceField[bool]) {
			settings.AutoSaveSwitch(field, settings.AutoSaveSwitchOptions{
				Title:  prop.Str("Dynamic"),
				OnSave: func(settings.PreferenceChange) {},
			})
		})
	}, testkit.WithSize(260, 140))
	if _, ok := h2.AccessByRole(ui.RoleSwitch, "Dynamic"); ok {
		t.Fatal("nil field mounted switch")
	}
	cur.Set(&f)
	h2.Frame()
	autoSaveSwitchAccess(t, h2, "Dynamic")
	cur.Set(nil)
	h2.Frame()
	if _, ok := h2.AccessByRole(ui.RoleSwitch, "Dynamic"); ok {
		t.Fatal("nil field left switch mounted")
	}
	h2.Advance(time.Second)
	if autoSaveMotionPending(h2) {
		t.Fatalf("swapped AutoSaveSwitch left timers pending: %d", h2.Timers())
	}
}

func TestAutoSaveSwitchRetryRejectsMouseAndSpaceVersionChange(t *testing.T) {
	for _, input := range []string{"mouse", "space"} {
		t.Run(input, func(t *testing.T) {
			field := settings.PreferenceField[bool]{Ref: settings.PreferenceRef{Target: "pref"}, Known: true}
			field.Edit(true)
			req1 := field.Begin("save").PreferenceRequest
			field.Receive(req1, status.SaveFailed, "save failed", "")

			var saves []settings.PreferenceChange
			h := testkit.New(t, func() {
				settings.AutoSaveSwitch(&field, settings.AutoSaveSwitchOptions{
					Title:  prop.Str("AutoSave"),
					OnSave: func(ch settings.PreferenceChange) { saves = append(saves, ch) },
				})
			}, testkit.WithSize(320, 180), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			retryBounds := h.MustAccessByRole(ui.RoleButton, "Retry save").Bounds
			pt := ui.Point{X: retryBounds.X + retryBounds.W/2, Y: retryBounds.Y + retryBounds.H/2}

			if input == "mouse" {
				h.Press(pt, 0)
			} else {
				if err := h.Focus("Retry save"); err != nil {
					t.Fatal(err)
				}
				h.KeyPress(0, ui.KeySpace)
			}

			// Edit the failed draft to a new version while Retry is held down.
			field.Edit(false)
			field.Refresh()
			h.Frame()

			if input == "mouse" {
				h.Release(pt)
			} else {
				h.KeyRelease(0, ui.KeySpace)
			}
			h.Frame()

			if len(saves) != 0 {
				t.Fatalf("%s hold across draft version edit dispatched stale save: %+v", input, saves)
			}

			// A fresh activation on the new unsaved version saves once cleanly.
			if input == "mouse" {
				h.ClickAt(pt)
			} else {
				h.KeyPress(0, ui.KeySpace)
				h.KeyRelease(0, ui.KeySpace)
			}
			h.Frame()
			if len(saves) != 1 {
				t.Fatalf("%s fresh retry after version change = %d saves, want 1", input, len(saves))
			}
		})
	}
}

func TestAutoSaveSwitchZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	pref := settings.PreferenceField[bool]{Known: true, Value: true}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360), s.Gap(12), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				settings.AutoSaveSwitch(&pref, settings.AutoSaveSwitchOptions{
					Title:       prop.Str("Sync drafts"),
					Description: prop.Str("Persist local drafts automatically."),
					OnSave:      func(settings.PreferenceChange) {},
				}).Key("settings-autosave-idle")
			})
		})
	}, testkit.WithSize(420, 200))
	h.SetLocale("en")

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}

func TestAutoSaveSwitchBusyPaintAvailability(t *testing.T) {
	reasons := []string{"inactive", "hidden", "past right", "past bottom", "ancestor", "chained", "late ancestor"}
	for _, reason := range reasons {
		t.Run(reason, func(t *testing.T) {
			field := settings.PreferenceField[bool]{Known: true, State: status.Saving}
			paused := ui.NewSignal(false)
			left := ui.NewSignal[float32](0)
			top := ui.NewSignal[float32](0)

			const clipW, clipH float32 = 160, 64
			paints := 0
			h := testkit.New(t, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).DrawOver(func(_ *ui.Painter, _ ui.Rect) {
					paints++
				}).Children(func() {
					scroll := ui.Box().
						Style(s.Width(clipW), s.Height(clipH), s.Overflow(s.ScrollBoth)).
						Scrollbars(false)
					if reason == "ancestor" {
						scroll.Disabled(paused)
					}
					scroll.Children(func() {
						el := settings.AutoSaveSwitch(&field, settings.AutoSaveSwitchOptions{
							Title:  prop.Str("Setting"),
							OnSave: func(settings.PreferenceChange) { t.Fatal("paint dispatched a save") },
						})
						el.Style(
							s.Position(s.Absolute),
							s.Dynamic(func() s.Attr { return s.Of(s.Left(left.Get()), s.Top(top.Get())) }),
						)
						if reason == "chained" {
							el.Disabled(paused)
						}
					})
					if reason == "late ancestor" {
						scroll.Disabled(paused)
					}
				})
			}, testkit.WithSize(clipW+20, clipH+24))

			paused.Set(true)
			switch reason {
			case "inactive":
				h.SetWindowActive(false)
			case "hidden":
				h.SetWindowHidden(true)
			case "past right":
				left.Set(clipW + 2)
			case "past bottom":
				top.Set(clipH + 2)
			}
			field.Value = !field.Value
			field.Refresh()
			h.Frame()
			h.Frame()
			before := paints
			h.Advance(250 * time.Millisecond)
			if paints != before || autoSaveMotionPending(h) {
				t.Fatalf("%s: %d further paints, frame=%t anim=%t timers=%d", reason, paints-before, h.FrameRequested(), h.Animating(), h.Timers())
			}

			paused.Set(false)
			left.Set(0)
			top.Set(0)
			h.SetWindowActive(true)
			h.SetWindowHidden(false)
			h.Frame()
			before = paints
			h.Advance(250 * time.Millisecond)
			if paints == before {
				t.Fatalf("%s: visible indicator did not resume", reason)
			}
		})
	}
}

func TestAutoSaveSwitchEarlyReturnResyncsVisualToggle(t *testing.T) {
	field := settings.PreferenceField[bool]{
		Known:       true,
		StoredKnown: true,
		Value:       false,
	}
	saves := 0
	h := testkit.New(t, func() {
		settings.AutoSaveSwitch(&field, settings.AutoSaveSwitchOptions{
			Title:  prop.Str("Notifications"),
			OnSave: func(settings.PreferenceChange) { saves++ },
		})
	}, testkit.WithSize(320, 140), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	// Mutate ReadOnly directly before Refresh() so the inner SwitchRow still
	// accepts the click and flips its local signal before AutoSaveSwitch rejects it.
	field.ReadOnly = true
	autoSaveSwitchClick(t, h, "Notifications")
	h.Frame()

	if saves != 0 || field.Value {
		t.Fatalf("expected save blocked and field unchanged, saves=%d value=%v", saves, field.Value)
	}
	if info := autoSaveSwitchAccess(t, h, "Notifications"); info.Checked {
		t.Fatalf("visual switch stayed checked after OnChange rejected toggle: %+v", info)
	}
}

func TestAutoSaveSwitchHostReplacementWhileHeld(t *testing.T) {
	f := settings.PreferenceField[bool]{Known: true, Value: true, State: status.SaveFailed}
	saves := 0
	h := testkit.New(t, func() {
		settings.AutoSaveSwitch(&f, settings.AutoSaveSwitchOptions{Title: prop.Str("Sync"), OnSave: func(settings.PreferenceChange) { saves++ }})
	}, testkit.WithSize(360, 200), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	h.MustFocus("Retry save")
	h.KeyPress(0, ui.KeySpace)
	f.Value = false
	f.Refresh()
	h.Frame()
	h.KeyRelease(0, ui.KeySpace)
	h.Frame()
	if saves != 0 {
		t.Error("sent a replacement draft")
	}
}

func TestAutoSaveSwitchBecomesUnknownBeforeRefresh(t *testing.T) {
	f := settings.PreferenceField[bool]{Known: true}
	h := testkit.New(t, func() {
		settings.AutoSaveSwitch(&f, settings.AutoSaveSwitchOptions{Title: prop.Str("Sync"), OnSave: func(settings.PreferenceChange) { t.Error("saved unloaded field") }})
	}, testkit.WithSize(360, 200))
	f.Known = false
	autoSaveSwitchClick(t, h, "Sync")
	h.Frame()
	if f.Value || f.Version != 0 {
		t.Error("edited unloaded field")
	}
}

func TestAutoSaveSwitchChecksHostUnknownWithoutPendingRequest(t *testing.T) {
	field := settings.PreferenceField[bool]{Known: true, State: status.SaveUnknown}
	var checked []settings.PreferenceRequest
	h := testkit.New(t, func() {
		settings.AutoSaveSwitch(&field, settings.AutoSaveSwitchOptions{
			Title:  prop.Str("Notify"),
			OnSave: func(settings.PreferenceChange) { t.Fatal("check replayed a write") },
			OnCheck: func(req settings.PreferenceRequest) {
				checked = append(checked, req)
				field.State = status.Confirmed
				field.Refresh()
			},
		})
	}, testkit.WithSize(360, 300))
	h.SetLocale("en")
	h.Frame()
	if err := h.Click("Check save result"); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	if len(checked) != 1 || checked[0] != (settings.PreferenceRequest{}) || field.State != status.Confirmed || h.HasText("Check save result") {
		t.Fatalf("checks %v, state %v", checked, field.State)
	}
}

func TestAutoSaveNewDraftWaitsForReceipt(t *testing.T) {
	field := settings.PreferenceField[bool]{Known: true, Value: true}
	req := field.Begin("save")
	h := testkit.New(t, func() {
		settings.AutoSaveSwitch(&field, settings.AutoSaveSwitchOptions{
			Title:  prop.Str("Notifications"),
			OnSave: func(settings.PreferenceChange) { t.Error("overlapping save") },
		})
	})
	h.SetLocale("en")
	field.Edit(false)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleButton, "Retry save"); ok {
		h.MustClick("Retry save")
	}
	if !autoSaveSwitchAccess(t, h, "Notifications").Busy || field.PendingRequest() != req.PreferenceRequest {
		t.Fatal("pending save lost")
	}
	field.Receive(req.PreferenceRequest, status.Confirmed, "", "")
	h.Frame()
	h.MustAccessByRole(ui.RoleButton, "Retry save")
}

func TestAutoSaveCheckBaseline(t *testing.T) {
	f := settings.PreferenceField[bool]{
		ID: "notify", Known: true,
	}
	r := f.Begin("save")
	if !f.Receive(r.PreferenceRequest, status.Confirmed, "off", "") {
		t.Fatal("initial receipt rejected")
	}
	f.State = status.SaveUnknown
	f.Refresh()
	checks := 0
	h := testkit.New(t, func() {
		settings.AutoSaveSwitch(&f, settings.AutoSaveSwitchOptions{
			Title: prop.Str("Notify"),
			OnSave: func(settings.PreferenceChange) {
				t.Error("unexpected write")
			},
			OnCheck: func(req settings.PreferenceRequest) {
				checks++
				if req.Request != 0 {
					t.Fatal("unexpected token")
				}
				f.Value, f.Stored, f.StoredKnown = true, true, true
				f.Version, f.StoredVersion = 1, 1
				f.State, f.Detail = status.Confirmed, "verified"
				f.Refresh()
			},
		})
	}, testkit.WithSize(420, 320))
	h.SetLocale("en")
	h.Frame()
	h.MustClick("Check save result")
	h.Frame()
	_, retry := h.AccessByRole(ui.RoleButton, "Retry save")
	if checks != 1 || !f.Stored || !f.Value ||
		f.State != status.Confirmed || f.Version != 1 ||
		f.Detail != "verified" || retry {
		t.Fatalf("checks=%d state=%v version=%d detail=%q retry=%t", checks, f.State, f.Version, f.Detail, retry)
	}
}

func TestAutoSaveSwitchReceiptFocus(t *testing.T) {
	for _, tc := range []struct {
		state status.SaveState
		next  string
	}{
		{status.Confirmed, "After"},
		{status.SaveFailed, "Retry save"},
		{status.SaveUnknown, "Check save result"},
	} {
		t.Run(tc.next, func(t *testing.T) {
			checks := 0
			field := settings.PreferenceField[bool]{Known: true, ID: "notify"}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					ui.Button("Before")
					settings.AutoSaveSwitch(&field, settings.AutoSaveSwitchOptions{
						Title:   prop.Str("Notify"),
						OnSave:  func(settings.PreferenceChange) {},
						OnCheck: func(settings.PreferenceRequest) { checks++ },
					})
					ui.Button("After")
				})
			}, testkit.WithSize(360, 300))
			h.SetLocale("en")
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeySpace)
			if !field.Receive(field.PendingRequest(), tc.state, "", "") {
				t.Fatalf("receipt rejected, state %v", field.State)
			}
			h.Frame()
			h.Key(0, ui.KeyTab)
			if !h.Focused(tc.next) {
				t.Fatalf("Tab after receipt missed %q", tc.next)
			}
			switch tc.state {
			case status.Confirmed:
				h.Key(ui.Shift, ui.KeyTab)
				h.Key(0, ui.KeySpace)
				h.Key(0, ui.KeyTab)
				if !field.Receive(field.PendingRequest(), status.Confirmed, "Receipt", "") {
					t.Fatal("second receipt rejected")
				}
				h.Frame()
				if !h.Focused("After") {
					t.Fatal("receipt moved focus back after Tab left the switch")
				}
				h.ClickAt(h.MustFind("Receipt").Center())
				if h.MustAccessByRole(ui.RoleGroup, "Notify").Focused || h.Focused("After") {
					t.Fatal("static feedback retained keyboard focus")
				}
				field.Detail = "Updated"
				field.Refresh()
				h.Frame()
				if autoSaveSwitchAccess(t, h, "Notify").Focused {
					t.Fatal("refresh after clicking feedback took switch focus")
				}
				return
			case status.SaveUnknown:
				h.Key(0, ui.KeySpace)
				if !h.Focused(tc.next) || checks != 1 {
					t.Fatal("starting an asynchronous check moved focus")
				}
				if !field.Receive(field.PendingRequest(), status.Confirmed, "", "") {
					t.Fatal("check result rejected")
				}
			case status.SaveFailed:
				field.Detail = "Offline"
				field.Refresh()
				h.Frame()
				if !h.Focused(tc.next) {
					t.Fatal("refresh moved focus off a visible retry button")
				}
				field.State = status.Confirmed
				field.Refresh()
			}
			h.Frame()
			if !autoSaveSwitchAccess(t, h, "Notify").Focused {
				t.Fatalf("removing %q lost switch focus", tc.next)
			}
		})
	}
}
