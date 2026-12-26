package sessioncanvas_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sessioncanvas"
	"github.com/mira-lake/mila-ui/x/todo"
)

func TestCompanionLiveAppearance(t *testing.T) {
	icon, err := ui.ParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><rect width="16" height="16" fill="currentColor"/></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	env, collab, plan := ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal(true)
	options := ui.NewSignal(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tt := panelTester(t, func() {
		theme.AdoptOptions(options)
		ui.Column().Style(s.Width(400)).Children(func() {
			sessioncanvas.EnvironmentCard(env, sessioncanvas.EnvironmentCardOptions{Summary: prop.Str("Workspace")})
			sessioncanvas.CompanionCollabCard(collab, []sessioncanvas.WorkerItem{{
				ID: "worker", Title: "Checking", KindLabel: "Task", ProviderIcon: icon,
				Duration: "00:30", TotalDuration: "02:00",
			}}, sessioncanvas.CompanionCollabCardOptions{
				OnOpenPanel:     func() {},
				ShowRuntimeTags: true,
			})
			sessioncanvas.CompanionPlanCard(plan, []todo.Item(nil), sessioncanvas.CompanionPlanCardOptions{})
		})
	}, 440, 580, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	// Keyboard focus opens the preview with the total duration.
	if err := tt.Focus("Checking"); err != nil {
		t.Fatal(err)
	}
	height := func(text string) float32 {
		t.Helper()
		r, ok := tt.Find(text)
		if !ok || r.H <= 0 {
			t.Fatalf("missing %q in %v", text, tt.Texts())
		}
		return r.H
	}
	initial := map[string]float32{}
	for _, text := range []string{"Workspace", "00:30", "02:00", "No active plan"} {
		initial[text] = height(text)
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceDark, theme.AppearanceBlack} {
		opts := theme.AppearanceOptions{Mode: mode, Typography: theme.TypographyOptions{BaseSize: 20}}
		options.Set(opts)
		tt.Frame()
		for text, old := range initial {
			if h := height(text); h <= old {
				t.Errorf("%q height=%v after larger font, originally %v", text, h, old)
			}
		}
		row, ok := tt.AccessByRole(ui.RoleButton, "Checking")
		if !ok || !row.Focused {
			t.Fatal("worker action lost focus during theme update")
		}
		got := tt.Image().RGBAAt(int(row.Bounds.X+theme.SpaceMicro+theme.IconSmall/2), int(row.Bounds.Center().Y))
		want := theme.ResolveOptions(opts, false).Text.Muted
		if got.R != want.R || got.G != want.G || got.B != want.B {
			t.Errorf("mode %v provider ink %v, want %v", mode, got, want)
		}
	}
}
