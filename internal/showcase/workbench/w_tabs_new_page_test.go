package workbench

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestWorkspaceLauncherLiveContextAndActions(t *testing.T) {
	appearance := ui.NewSignal(theme.AppearanceLight)
	disabled := ui.NewSignal(false)
	context := ui.NewSignal("project · main")
	var shell, session int
	tt := newWorkbenchTester(t, func() {
		theme.Adopt(appearance)
		ui.Column().Style(style.Size(style.Fill)).Disabled(disabled).Children(func() {
			renderNewTabPage("New tab", context, []b1NewTabAction{
				{ID: "shell", Title: "Shell terminal", Description: "Run commands", Icon: icons.Terminal(), OnLaunch: func() { shell++ }},
				{ID: "session", Title: "New session", Description: "Start a session", Icon: icons.MessageSquarePlus(), OnLaunch: func() { session++ }},
			}, true)
		})
	}, 740, 450, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	light := bytes.Clone(tt.Image().Pix)
	appearance.Set(theme.AppearanceDark)
	tt.Frame()
	dark := bytes.Clone(tt.Image().Pix)
	appearance.Set(theme.AppearanceBlack)
	tt.Frame()
	if bytes.Equal(light, dark) || bytes.Equal(dark, tt.Image().Pix) {
		t.Fatal("launcher appearance did not change")
	}
	card := func(title string) ui.Rect {
		t.Helper()
		item, ok := tt.AccessByRole(ui.RoleButton, title)
		if !ok || item.Bounds.H < b1NewTabCardHeight-1 || item.Bounds.W < b1NewTabCardMinWidth {
			t.Fatalf("missing or collapsed card %q: %+v", title, item.Bounds)
		}
		return item.Bounds
	}
	if !tt.HasText(context.Peek()) || card("Shell terminal").X >= card("New session").X {
		t.Fatal("missing context or incorrect initial order")
	}
	tt.SetDirection(ui.RightToLeft)
	context.Set("project · topic")
	tt.Frame()
	a, b := card("Shell terminal"), card("New session")
	if !tt.HasText(context.Peek()) || tt.HasText("project · main") || a.X <= b.X {
		t.Fatal("stale context or order after changing direction")
	}
	for _, button := range []int{1, 2} {
		tt.Press(a.Center(), 0)
		tt.PressButton(b.Center(), button, 1)
		tt.Release(b.Center())
		tt.ReleaseButton(b.Center(), button)
	}
	tt.Press(a.Center(), 0)
	disabled.Set(true)
	tt.Release(a.Center())
	disabled.Set(false)
	tt.Frame()
	if shell != 0 || session != 0 {
		t.Fatalf("launch after capture transfer or disable: shell=%d session=%d", shell, session)
	}
	if err := tt.Focus("New session"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.ClickAt(a.Center())
	if shell != 1 || session != 1 {
		t.Fatalf("expected one keyboard and one pointer launch: shell=%d session=%d", shell, session)
	}
	tt.SetFocused(false)
	tt.Frame()
	tt.Frame()
	if workbenchPending(tt) {
		t.Fatalf("inactive launcher left work pending, timers=%d", tt.Timers())
	}
}
