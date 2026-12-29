package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPixelButtonCatalogRegistration(t *testing.T) {
	entry, ok := LookupCatalogCode("PixelButton-01")
	if !ok || entry.Code != "PixelButton-01" || entry.NavigationGroup != "操作与导航" || entry.NavigationModule != "按钮" || entry.Topic != "button" {
		t.Fatalf("unexpected pixel button registration: %+v found=%v", entry, ok)
	}
	if got := browserModuleSlug("操作与导航/按钮"); got != "button" {
		t.Fatalf("button module slug = %q", got)
	}
	s := New()
	defer s.Close()
	detail := entry.sections(s)
	if detail.BuildCode != nil || detail.resolveCode() != compiledExample("PixelButton-01") {
		t.Fatalf("PixelButton-01 code mismatch (dynamic=%v)", detail.BuildCode != nil)
	}
}

func TestPixelButtonDemoRunsHostCycle(t *testing.T) {
	d := pixelButtonDemo{}
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(false))

		renderPixelButtonState(&d)
	}, 520, 160)
	tt.SetLocale("zh-Hans")

	action := pixelButtonCopy("zh-Hans", "Action")
	doneLabel := pixelButtonCopy("zh-Hans", "Done")
	idle, ok := tt.AccessByRole(ui.RoleButton, action)
	if !ok || idle.Busy || idle.Disabled {
		t.Fatalf("idle action = %+v found=%v", idle, ok)
	}
	mustClick(t, tt, action)
	if !d.busy() || d.Done.Peek() {
		t.Fatalf("start state busy=%v done=%v", d.busy(), d.Done.Peek())
	}
	busy, ok := tt.AccessByRole(ui.RoleButton, action)
	if !ok || !busy.Busy || !busy.Disabled || busy.Bounds != idle.Bounds {
		t.Fatalf("busy action = %+v found=%v", busy, ok)
	}
	due := d.due.Peek()
	_ = tt.Click(action)
	if d.due.Peek() != due {
		t.Fatal("a second press restarted the host action")
	}
	tt.Advance(7 * time.Second)
	if pending, ok := tt.AccessByRole(ui.RoleButton, action); !ok || !pending.Busy {
		t.Fatal("completed before its host result")
	}
	tt.Advance(1500 * time.Millisecond)
	done, ok := tt.AccessByRole(ui.RoleButton, doneLabel)
	if !ok || done.Busy || done.Disabled {
		t.Fatalf("done action = %+v found=%v", done, ok)
	}
	tt.Advance(5 * time.Second)
	if _, ok := tt.AccessByRole(ui.RoleButton, doneLabel); !ok {
		t.Fatal("done receipt disappeared")
	}
	mustClick(t, tt, doneLabel)
	if !d.busy() || d.Done.Peek() {
		t.Fatalf("restart state busy=%v done=%v", d.busy(), d.Done.Peek())
	}
}

func TestPixelButtonLongRunKeepsWorking(t *testing.T) {
	d := pixelButtonDemo{}
	d.init()
	d.Long.Set(true)
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(true))

		renderPixelButtonState(&d)
	}, 520, 160)
	tt.SetLocale("zh-Hans")
	action := pixelButtonCopy("zh-Hans", "Action")
	mustClick(t, tt, action)
	tt.Advance(8 * time.Second)
	if !d.busy() {
		t.Fatal("long run completed at the short duration")
	}
	tt.Advance(23 * time.Second)
	if d.busy() || !d.Done.Peek() {
		t.Fatalf("long run did not finish: busy=%v done=%v", d.busy(), d.Done.Peek())
	}
	d.reset()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, action); !ok {
		t.Fatal("reset did not restore the idle action")
	}
}

func TestPixelButtonGalleryStopsHiddenAndReconcilesOnReturn(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	const route = "#components/PixelButton-01"
	s.RestoreBrowserLocation(route)
	builds := 0
	var now func() time.Time
	tt := newGalleryTester(t, func() {
		now = ui.Current().Now
		builds++
		s.View()
	}, 1280, 900)
	tt.SetLocale("zh-Hans")
	mustClick(t, tt, pixelButtonCopy("zh-Hans", "LongRun"))
	started := now()
	mustClick(t, tt, pixelButtonCopy("zh-Hans", "Action"))
	d := &s.PixelButtons.Form
	if !d.busy() || d.Done.Peek() || d.due.Peek().Sub(started) != 30*time.Second {
		t.Fatalf("long run was not started by the real gallery: busy=%v done=%v remaining=%s", d.busy(), d.Done.Peek(), d.due.Peek().Sub(started))
	}
	tt.Advance(time.Second)
	due := d.due.Peek()
	mustClick(t, tt, galleryText("zh-Hans", "shellBack"))
	tt.Advance(time.Second)
	s.RestoreBrowserLocation(route)
	tt.Frame()
	if resumed, ok := tt.AccessByRole(ui.RoleButton, pixelButtonCopy("zh-Hans", "Action")); !ok || !resumed.Busy || d.due.Peek() != due {
		t.Fatalf("return restarted or dropped the running action: %+v found=%v", resumed, ok)
	}
	mustClick(t, tt, galleryText("zh-Hans", "shellBack"))
	tt.Advance(time.Second) // settle navigation and shared press feedback
	before := builds
	assertButtonStageIdle(t, tt, 30*time.Second)
	if builds != before {
		t.Fatalf("hidden PixelButton-01 woke the gallery: %d extra builds", builds-before)
	}
	s.RestoreBrowserLocation(route)
	tt.Frame()
	done, ok := tt.AccessByRole(ui.RoleButton, pixelButtonCopy("zh-Hans", "Done"))
	if !ok || done.Busy || done.Disabled || !d.Done.Peek() {
		t.Fatalf("gallery did not reconcile the elapsed deadline on return: %+v found=%v", done, ok)
	}
}

func TestPixelButtonGalleryPositionStableAcrossStatesAndWidths(t *testing.T) {
	for _, tc := range []struct {
		name   string
		locale string
		width  float32
		mode   theme.AppearanceMode
	}{
		{"en/wide/light", "en", 1440, theme.AppearanceLight},
		{"en/narrow/dark", "en", 390, theme.AppearanceDark},
		{"zh-Hans/wide/black", "zh-Hans", 1440, theme.AppearanceBlack},
		{"zh-Hans/narrow/light", "zh-Hans", 390, theme.AppearanceLight},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.locale = tc.locale
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode}))
			s.RestoreBrowserLocation("#components/PixelButton-01")
			tt := newGalleryTester(t, s.View, tc.width, 900)
			tt.SetLocale(tc.locale)

			action := pixelButtonCopy(tc.locale, "Action")
			doneLabel := pixelButtonCopy(tc.locale, "Done")
			idle, ok := tt.AccessByRole(ui.RoleButton, action)
			if !ok {
				t.Fatalf("missing idle button %q", action)
			}
			status, ok := tt.AccessByRole(ui.RoleStatus, pixelButtonCopy(tc.locale, "ReadyHint"))
			if !ok {
				t.Fatalf("missing ready status %q", pixelButtonCopy(tc.locale, "ReadyHint"))
			}
			if status.Bounds.Y < idle.Bounds.Y+idle.Bounds.H {
				t.Fatalf("status is not below button: button=%+v status=%+v", idle.Bounds, status.Bounds)
			}

			center := idle.Bounds.Center()
			tt.ClickAt(center)
			busy, ok := tt.AccessByRole(ui.RoleButton, action)
			if !ok || !busy.Busy || busy.Bounds != idle.Bounds {
				t.Fatalf("busy moved button or missed click: idle=%+v busy=%+v ok=%v", idle.Bounds, busy, ok)
			}
			busyStatus, ok := tt.AccessByRole(ui.RoleStatus, pixelButtonCopy(tc.locale, "BusyHint"))
			if !ok || busyStatus.Bounds.Y < busy.Bounds.Y+busy.Bounds.H {
				t.Fatalf("busy status is not below button: button=%+v status=%+v ok=%v", busy.Bounds, busyStatus, ok)
			}

			tt.Advance(8500 * time.Millisecond)
			done, ok := tt.AccessByRole(ui.RoleButton, doneLabel)
			if !ok || done.Busy || done.Bounds != idle.Bounds {
				t.Fatalf("done moved button or missing: idle=%+v done=%+v ok=%v", idle.Bounds, done, ok)
			}

			tt.ClickAt(center)
			restarted, ok := tt.AccessByRole(ui.RoleButton, action)
			if !ok || !restarted.Busy || restarted.Bounds != idle.Bounds {
				t.Fatalf("re-clicking original center failed or moved: idle=%+v restarted=%+v ok=%v", idle.Bounds, restarted, ok)
			}

			mustClick(t, tt, pixelButtonCopy(tc.locale, "Reset"))
			if afterReset, ok := tt.AccessByRole(ui.RoleButton, action); !ok || afterReset.Bounds != idle.Bounds {
				t.Fatalf("reset moved button: idle=%+v afterReset=%+v ok=%v", idle.Bounds, afterReset, ok)
			}

			for _, toggle := range []string{"LongRun", "ReduceMotion", "Disabled", "Disabled"} {
				mustClick(t, tt, pixelButtonCopy(tc.locale, toggle))
				cur, ok := tt.AccessByRole(ui.RoleButton, action)
				if !ok || cur.Bounds != idle.Bounds {
					t.Fatalf("toggling %s moved button: idle=%+v cur=%+v ok=%v", toggle, idle.Bounds, cur, ok)
				}
			}
		})
	}
}
