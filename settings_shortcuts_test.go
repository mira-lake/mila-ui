package mila

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestSettingsShortcutsAtomicExchange(t *testing.T) {
	a := SettingsBinding{ui.Ctrl, ui.KeyK}
	b := SettingsBinding{ui.Ctrl, ui.KeyS}
	s := ShortcutsSettingsState{Known: true, Actions: []SettingsShortcut{{ID: "searchConversations", Label: "搜索", Current: a, Version: 5}, {ID: "saveFile", Label: "保存", Current: b, Version: 8}}}
	if s.Propose("searchConversations", b) || s.Conflict != "saveFile" {
		t.Fatal("conflict lost original id")
	}
	r, ok := s.Assign(true)
	if !ok || r.Before[0].Version != 5 || r.Before[1].Version != 8 || r.After[0].Current != b || r.After[1].Current != a {
		t.Fatal("not atomic")
	}
	if s.Actions[0].Current != a {
		t.Fatal("intent changed active binding")
	}
	wrong := r
	wrong.Ref.Window = "other"
	if s.Receive(wrong, Confirmed, "") {
		t.Fatal("wrong window")
	}
	if !s.Receive(r, SaveFailed, "failed") || s.Actions[0].Current != a {
		t.Fatal("failed save changed active map")
	}
	r, ok = s.Assign(true)
	if !ok || !s.Receive(r, Confirmed, "") || s.Actions[1].Current != a {
		t.Fatal("exchange receipt lost")
	}
}
func TestSettingsShortcutsNativeCompositionCancel(t *testing.T) {
	s := ShortcutsSettingsState{Known: true, Actions: []SettingsShortcut{{ID: "send", Label: "发送消息"}}}
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			ShortcutsSettings(c, &s, ShortcutsSettingsOptions{Width: 390, Change: func(SettingsShortcutChange) { calls++ }})
		})
	}, 390, 844)
	if err := tt.Click("未绑定"); err != nil {
		t.Fatal(err)
	}
	tt.Compose("中文", 2)
	tt.Key(0, ui.KeyEnter)
	if calls != 0 {
		t.Fatal("IME entered binding")
	}
	tt.Compose("", 0)
	tt.Key(0, ui.KeyEscape)
	if s.Recording != "" {
		t.Fatal("Esc did not cancel")
	}
	tt.Click("未绑定")
	tt.Key(ui.Ctrl, ui.KeyK)
	if calls != 1 {
		t.Fatalf("native recorder emitted %d", calls)
	}
}
