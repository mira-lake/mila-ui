package mila

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestSettingsSessionsFilesGitRenderHasNoActions(t *testing.T) {
	calls := 0
	o := PreferencePageOptions{Width: 390, Change: func(PreferenceChange) { calls++ }, Action: func(string) { calls++ }}
	s := SessionsSettingsState{}
	f := FilesSettingsState{}
	g := GitSettingsState{}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Scroll(c).Fill().Children(func() { SessionsSettings(c, &s, o); FilesSettings(c, &f, o); GitSettings(c, &g, o) })
	}, 390, 844)
	tt.Frame()
	if calls != 0 {
		t.Fatal("render executed host action")
	}
}
