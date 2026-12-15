package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPixelButtonCatalogRegistration(t *testing.T) {
	entry, ok := LookupCatalogPage(741)
	if !ok || entry.Code != "Button-18" || entry.NavigationGroup != "操作与导航" || entry.NavigationModule != "按钮" || entry.Topic != "button" {
		t.Fatalf("unexpected pixel button registration: %+v found=%v", entry, ok)
	}
	if got := browserModuleSlug("操作与导航/按钮"); got != "button" {
		t.Fatalf("button module slug = %q", got)
	}
	s := New()
	defer s.Close()
	detail := entry.sections(s)
	if detail.BuildCode != nil || detail.resolveCode() != compiledExample("Button-18") {
		t.Fatalf("Button-18 code mismatch (dynamic=%v)", detail.BuildCode != nil)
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
	const route = "#components/Button-18"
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
		t.Fatalf("hidden Button-18 woke the gallery: %d extra builds", builds-before)
	}
	s.RestoreBrowserLocation(route)
	tt.Frame()
	done, ok := tt.AccessByRole(ui.RoleButton, pixelButtonCopy("zh-Hans", "Done"))
	if !ok || done.Busy || done.Disabled || !d.Done.Peek() {
		t.Fatalf("gallery did not reconcile the elapsed deadline on return: %+v found=%v", done, ok)
	}
}
