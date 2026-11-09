package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"testing"
)

func TestGitAssistanceReplacementDiscardsOldUndo(t *testing.T) {
	s := New()
	s.Page = 62
	tt := ui.NewTester(s.View, 1280, 1800)
	mustClick(t, tt, "合成主稿")
	tt.Type("old draft")
	mustClick(t, tt, "提交协助")
	if s.GitPanel.InputEpoch[0] == 0 {
		t.Fatal("assistance did not replace original input")
	}
	mustClick(t, tt, "合成主稿")
	before := s.GitPanel.Inputs[0]
	tt.Key(ui.Ctrl, ui.KeyZ)
	if s.GitPanel.Inputs[0] != before {
		t.Fatal("explicit replacement resurrected old draft")
	}
}
func TestSettingsAppearanceAdoptsOnlyConfirmedValues(t *testing.T) {
	s := New()
	s.Page = 66
	tt := ui.NewTester(s.View, 390, 844)
	f := &s.SettingsAppearance.Model.Theme
	f.Edit("纯黑")
	req := f.Begin("save")
	tt.Frame()
	if s.Appearance.Theme.Background == ui.Hex("#000000") {
		t.Fatal("unsaved draft applied")
	}
	if !f.Receive(req.PreferenceRequest, mila.Confirmed, "saved", "") {
		t.Fatal("original receipt")
	}
	s.SettingsAppearance.adopt(req)
	tt.Frame()
	if s.Appearance.Theme.Background != ui.Hex("#000000") {
		t.Fatal("actual window theme not adopted")
	}
	s.SettingsAppearance.Model.FollowSystem.Stored = true
	s.SettingsAppearance.SystemKnown = false
	old := s.Appearance
	s.SettingsAppearance.adopt(req)
	tt.Frame()
	if s.Appearance != old {
		t.Fatal("unknown system appearance invented")
	}
}
func TestSettingsGalleryBoundedParents(t *testing.T) {
	for page := 65; page <= 70; page++ {
		for _, width := range []int{1024, 390} {
			s := New()
			s.Page = page
			tt := ui.NewTester(s.View, width, 844)
			tt.Frame()
			if len(tt.Texts()) < 10 {
				t.Fatalf("missing page %d", page)
			}
		}
	}
}
