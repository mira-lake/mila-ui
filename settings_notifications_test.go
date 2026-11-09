package mila

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestSettingsNotificationsMatrixAccessibility(t *testing.T) {
	s := NotificationsSettingsState{}
	for i := 0; i < 8; i++ {
		r := NotificationRouteSettings{ID: string(rune('a' + i)), Label: string(rune('A' + i)), Normal: i < 2, Enabled: PreferenceField[bool]{Known: true, Value: true}}
		for j := range r.Outlets {
			r.Outlets[j] = PreferenceField[bool]{Known: true}
		}
		s.Routes = append(s.Routes, r)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Scroll(c).Fill().Children(func() { NotificationsSettings(c, &s, PreferencePageOptions{Width: 310}) })
	}, 390, 844)
	for i := 0; i < 8; i++ {
		for j, label := range []string{"收件箱", "系统通知", "响铃", "Bark", "邮件"} {
			a, ok := tt.AccessByRole(ui.RoleCheckBox, string(rune('A'+i))+" · "+label)
			if !ok {
				t.Fatalf("cell %d/%d absent", i, j)
			}
			if i < 2 && j == 0 && !a.Disabled {
				t.Fatal("normal inbox actionable")
			}
		}
	}
}
func TestSettingsNotificationsConnectionIsolation(t *testing.T) {
	s := NotificationConnectionSettings{ID: "email", Enabled: PreferenceField[bool]{Ref: PreferenceRef{Target: "pref", Window: "original"}}, Secret: PreferenceField[SecretEdit]{Value: SecretEdit{NewValue: "synthetic-only"}}}
	saved := s.Begin("save")
	s.Secret.Edit(SecretEdit{NewValue: "newer-synthetic"})
	if s.Receive(saved, Confirmed, "old") {
		t.Fatal("old credential receipt consumed newer draft")
	}
	test := s.Begin("test")
	if test.Draft.Secret.NewValue != "" {
		t.Fatal("test sent unsaved credential")
	}
	if !s.Receive(test, Confirmed, "accepted only") || s.Secret.Value.NewValue != "newer-synthetic" {
		t.Fatal("test cleared draft")
	}
	current := s.Begin("save")
	if !s.Receive(current, SaveFailed, "bad config") || s.Secret.Value.NewValue == "" {
		t.Fatal("failure lost credentials")
	}
}

func TestSettingsNotificationsCommandNoticeRetainsEditor(t *testing.T) {
	s := NotificationConnectionSettings{ID: "email", Open: true, Enabled: PreferenceField[bool]{Known: true, Value: true}, Mode: PreferenceField[string]{Known: true, Value: "命令"}, Command: PreferenceField[string]{Known: true, Value: "original", ID: "command"}}
	writes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Scroll(c).Fill().Children(func() {
			settingsNotificationsConnection(c, &s, PreferencePageOptions{Width: 310, Change: func(PreferenceChange) { writes++ }}, true)
		})
	}, 390, 844)
	if e := tt.Click("可执行命令"); e != nil {
		t.Fatal(e)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("new command")
	s.Mode.Edit("notice")
	tt.Frame()
	if e := tt.Click("可执行命令"); e != nil {
		t.Fatal(e)
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if s.Command.Value == "new command" {
		t.Fatal("mode switch replaced native undo")
	}
	if writes != 0 {
		t.Fatal("partial connection saved on blur")
	}
}
