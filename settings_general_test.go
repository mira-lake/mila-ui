package mila

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestSettingsGeneralOriginalReceipts(t *testing.T) {
	f := PreferenceField[string]{Ref: PreferenceRef{Target: "prefs", Window: "window-1", Scope: "device", Source: "fixture"}, ID: "home", Value: "欢迎页", Known: true}
	f.Edit("新建会话")
	r := f.Begin("save")
	f.Edit("欢迎页")
	if f.Receive(r.PreferenceRequest, Confirmed, "old", "") {
		t.Fatal("old receipt confirmed newer draft")
	}
	next := f.Begin("save")
	bad := next.PreferenceRequest
	bad.Ref.Window = "window-2"
	if f.Receive(bad, Confirmed, "wrong", "") {
		t.Fatal("wrong incarnation accepted")
	}
	if !f.Receive(next.PreferenceRequest, SaveFailed, "disk failure", "") || f.Value != "欢迎页" {
		t.Fatal("failure lost draft")
	}
}
func TestSettingsGeneralSecretLifecycle(t *testing.T) {
	f := PreferenceField[SecretEdit]{Known: true, ID: "key", Value: SecretEdit{NewValue: "synthetic-only"}}
	r := f.Begin("save")
	if !f.Receive(r.PreferenceRequest, SaveUnknown, "uncertain", "") || f.Value.NewValue == "" {
		t.Fatal("unknown cleared draft")
	}
	if !f.Receive(r.PreferenceRequest, Confirmed, "confirmed", "") || f.Value.Intent() != KeepSecret || f.secretEpoch != 1 {
		t.Fatal("confirmation retained secret/undo epoch")
	}
	if f.Receive(r.PreferenceRequest, Confirmed, "duplicate", "") {
		t.Fatal("duplicate receipt accepted")
	}
}
func TestSettingsGeneralNativeUndoAndNoRenderWrites(t *testing.T) {
	f := PreferenceField[string]{Known: true, ID: "text", Value: "original"}
	count := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(Theme(false))
		ui.Column(c).Fill().Children(func() {
			settingsCoreText(c, "名称", &f, PreferencePageOptions{Width: 390, Change: func(PreferenceChange) { count++ }}, nil, false)
		})
	}, 390, 844)
	tt.Frame()
	if count != 0 {
		t.Fatal("render saved")
	}
	if err := tt.Click("名称"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("新稿")
	tt.Key(0, ui.KeyEnter)
	if count != 1 || f.Value != "新稿" {
		t.Fatalf("submission %d %q", count, f.Value)
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if f.Value == "新稿" {
		t.Fatal("native undo lost")
	}
}

func TestSettingsGeneralFocusLeftOnce(t *testing.T) {
	f := PreferenceField[string]{Known: true, ID: "address", Value: "original"}
	var changes []PreferenceChange
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			settingsCoreText(c, "地址", &f, PreferencePageOptions{Width: 390, Change: func(x PreferenceChange) { changes = append(changes, x) }}, nil, false)
			ui.Button(c, "外部")
		})
	}, 390, 844)
	tt.Click("地址")
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if len(changes) != 0 {
		t.Fatal("unchanged blur saved")
	}
	tt.Click("地址")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("new draft")
	v := f.Version
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	tt.Frame()
	if len(changes) != 1 || changes[0].Value != "new draft" || changes[0].Version != v || f.Version != v {
		t.Fatalf("blur identity/dedup: %#v version %d/%d", changes, f.Version, v)
	}
	tt.Click("地址")
	tt.Click("外部")
	tt.Frame()
	if len(changes) != 1 {
		t.Fatal("pending blur repeated write")
	}
	tt.Click("地址")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("window draft")
	tt.SetFocused(false)
	tt.Frame()
	tt.Frame()
	if len(changes) != 2 || changes[1].Value != "window draft" {
		t.Fatal("window blur lost exact bound draft")
	}
	tt.SetFocused(true)
	tt.Frame()
	f.ReadOnly = true
	tt.Frame()
	tt.Click("地址")
	tt.Click("外部")
	tt.Frame()
	if len(changes) != 2 {
		t.Fatal("read-only blur saved")
	}
}

func TestSettingsGeneralAttachedFocusDoesNotEndEdit(t *testing.T) {
	f := PreferenceField[string]{Known: true, ID: "original", Value: "old"}
	calls := 0
	open, focus := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			settingsCoreText(c, "原字段", &f, PreferencePageOptions{Width: 390, Change: func(PreferenceChange) { calls++ }}, nil, false)
			ui.Button(c, "外部按钮")
		})
		field := c.Resolve(f.editor)
		if open {
			ui.Overlay(c, func() {
				ui.Column(c).AttachTo(field, ui.AnchorBottomLeft, ui.AnchorTopLeft).Children(func() {
					b := ui.Button(c, "附属候选")
					if focus {
						b.AutoFocus()
					}
				})
			})
		}
	}, 390, 844)
	tt.Click("原字段")
	tt.Type("新稿")
	open, focus = true, true
	tt.Frame()
	tt.Frame()
	if calls != 0 {
		t.Fatal("attached dropdown ended original edit")
	}
	focus = false
	tt.Click("外部按钮")
	tt.Frame()
	tt.Frame()
	if calls != 1 {
		t.Fatalf("outside focus should save once: %d", calls)
	}
}
