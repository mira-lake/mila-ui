package threadpanel_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestCollaborationLiveProviderInk(t *testing.T) {
	icon, err := ui.ParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><rect width="16" height="16" fill="currentColor"/></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	var state threadpanel.CollaborationState
	prefs := threadpanel.CollaborationPrefs{Filter: threadpanel.CollabFilterAll}
	data := threadpanel.CollaborationData{CurrentID: "root", Members: []threadpanel.CollabMember{
		{ID: "root", Title: "Session", Relation: session.CollabRelationCurrent},
		{ID: "done", ParentID: "root", Title: "Reviewed", Relation: session.CollabRelationSubagent, Completed: true, ProviderIcon: icon},
	}}
	mode := ui.NewSignal(theme.AppearanceLight)
	tt := panelTester(t, func() {
		theme.Adopt(mode)
		threadpanel.CollaborationPanel(&state, ui.NewSignal(&data), threadpanel.CollaborationOptions{Prefs: &prefs})
	}, 420, 340, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	clickNamed(t, tt, "Completed · 1")
	for _, appearance := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		tt.MoveTo(ui.Point{X: 1, Y: 1})
		mode.Set(appearance)
		tt.Frame()
		row, ok := tt.AccessByRole(ui.RoleTreeItem, "Reviewed")
		if !ok {
			t.Fatal("theme switch lost the expanded row")
		}
		check := func(want s.Color) {
			t.Helper()
			x := row.Bounds.X + theme.SpaceTight + theme.IconSmall/2
			got := tt.Image().RGBAAt(int(x), int(row.Bounds.Center().Y))
			if got.R != want.R || got.G != want.G || got.B != want.B {
				t.Fatalf("mode %v provider pixel %v, want %v", appearance, got, want)
			}
		}
		tok := theme.Resolve(appearance, false)
		check(tok.Text.Muted)
		tt.MoveTo(row.Bounds.Center())
		check(tok.Text.Primary)
		tt.MoveTo(ui.Point{X: 1, Y: 1})
		check(tok.Text.Muted)
	}
	tt.SetLocale("zh-Hans")
	if _, ok := tt.Find("已完成 · 1"); !ok {
		t.Fatal("completed disclosure kept its previous language")
	}
}
