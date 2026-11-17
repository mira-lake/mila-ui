package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPixelButtonCatalogRegistration(t *testing.T) {
	entry, ok := LookupCatalogPage(741)
	if !ok || entry.Code != "Button-20" || entry.NavigationGroup != "基础控件" || entry.NavigationModule != "按钮" || entry.Doc != "docs/components/button.md" {
		t.Fatalf("unexpected pixel button registration: %+v found=%v", entry, ok)
	}
	if got := browserModuleSlug("基础控件/按钮"); got != "button" {
		t.Fatalf("button module slug = %q", got)
	}
}

func TestPixelButtonDemoRunsHostCycle(t *testing.T) {
	d := pixelButtonDemo{}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		renderPixelButtonState(c, &d)
	}, 520, 160)
	tt.SetLocale("zh-Hans")

	action := pixelButtonCopy("zh-Hans", "Action")
	doneLabel := pixelButtonCopy("zh-Hans", "Done")
	idle, ok := tt.AccessByRole(ui.RoleButton, action)
	if !ok || idle.Busy || idle.Disabled {
		t.Fatalf("idle action = %+v found=%v", idle, ok)
	}
	mustClick(t, tt, action)
	if !d.Busy || d.Done {
		t.Fatalf("start state busy=%v done=%v", d.Busy, d.Done)
	}
	busy, ok := tt.AccessByRole(ui.RoleButton, action)
	if !ok || !busy.Busy || !busy.Disabled || busy.Bounds != idle.Bounds {
		t.Fatalf("busy action = %+v found=%v", busy, ok)
	}
	due := d.due
	_ = tt.Click(action)
	if d.due != due {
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
	if !d.Busy || d.Done {
		t.Fatalf("restart state busy=%v done=%v", d.Busy, d.Done)
	}
}

func TestPixelButtonLongRunKeepsWorking(t *testing.T) {
	d := pixelButtonDemo{Long: true}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		renderPixelButtonState(c, &d)
	}, 520, 160)
	tt.SetLocale("zh-Hans")
	action := pixelButtonCopy("zh-Hans", "Action")
	mustClick(t, tt, action)
	tt.Advance(8 * time.Second)
	if !d.Busy {
		t.Fatal("long run completed at the short duration")
	}
	tt.Advance(23 * time.Second)
	if d.Busy || !d.Done {
		t.Fatalf("long run did not finish: busy=%v done=%v", d.Busy, d.Done)
	}
	d.reset()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, action); !ok {
		t.Fatal("reset did not restore the idle action")
	}
}
