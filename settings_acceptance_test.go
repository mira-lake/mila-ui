package mila

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestSettingsUnknownDraftCannotReplaceRequest(t *testing.T) {
	f := PreferenceField[string]{Known: true, ID: "address", Value: "original"}
	var changes []PreferenceChange
	tt := ui.NewTester(func(c *ui.Context) {
		settingsCoreText(c, "地址", &f, PreferencePageOptions{Width: 390, Change: func(x PreferenceChange) { changes = append(changes, x) }}, nil, false)
	}, 390, 844)
	tt.Click("地址")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("first")
	tt.Key(0, ui.KeyEnter)
	if len(changes) != 1 {
		t.Fatal("initial submit")
	}
	first := changes[0]
	f.Receive(first.PreferenceRequest, SaveUnknown, "unknown", "")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("newer")
	tt.Key(0, ui.KeyEnter)
	if len(changes) != 1 || f.State != SaveUnknown || f.pending != first.PreferenceRequest {
		t.Fatal("unknown request overwritten by draft edit")
	}
	if f.Receive(first.PreferenceRequest, Confirmed, "original confirmed", "") {
		t.Fatal("old receipt confirmed current draft")
	}
	if f.Value != "newer" || f.State != Unsaved || !f.StoredKnown || f.Stored != "first" {
		t.Fatal("lost newer draft or original stored fact")
	}
	tt.Key(0, ui.KeyEnter)
	if len(changes) != 2 || changes[1].Value != "newer" {
		t.Fatal("new draft cannot save after original resolved")
	}
}
func TestSettingsConnectionPendingAndNewerDraft(t *testing.T) {
	s := NotificationConnectionSettings{ID: "email", Enabled: PreferenceField[bool]{Ref: PreferenceRef{Target: "settings", Window: "w"}}, Secret: PreferenceField[SecretEdit]{Value: SecretEdit{NewValue: "synthetic"}}}
	first := s.Begin("save")
	for _, op := range []string{"test", "save", "clear"} {
		if next := s.Begin(op); next.Request != 0 {
			t.Fatal("running original request replaced", op)
		}
	}
	if !s.Receive(first, SaveUnknown, "unknown") {
		t.Fatal("unknown reply rejected")
	}
	if next := s.Begin("clear"); next.Request != 0 {
		t.Fatal("unknown cleared without reconciliation")
	}
	s.Secret.Edit(SecretEdit{NewValue: "newer"})
	if s.Receive(first, Confirmed, "old confirmed") {
		t.Fatal("old receipt confirmed newer credentials")
	}
	if s.Secret.Value.NewValue != "newer" || s.ConfigState != Unsaved || s.pending.Request != 0 {
		t.Fatal("new draft or resolved operation lost")
	}
	if next := s.Begin("save"); next.Request == 0 || next.Draft.Secret.NewValue != "newer" {
		t.Fatal("new config cannot save")
	}
}
