package mila

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestNativeConfigRawModeKeepsStructuredEditsDormant(t *testing.T) {
	f := &NativeConfigField{Supported: true, Text: PreferenceField[string]{ID: "tool_path", Known: true, StoredKnown: true, Value: "original", Stored: "original", Version: 1}}
	s := NativeConfigState{Operation: ManagedOperation{Ref: ManagedRef{ID: "config", Source: "synthetic", Window: "original-window"}}, Fields: map[string]*NativeConfigField{"tool_path": f}, Writable: true, Raw: "original raw"}
	changes := []NativeConfigChange{}
	located := map[SettingsTarget]bool{}
	options := NativeConfigOptions{Preferences: PreferencePageOptions{Width: 1100, Locate: func(target SettingsTarget, _ ui.Element, _ bool) { located[target] = true }}, Change: func(x NativeConfigChange) { changes = append(changes, x) }}
	tt := ui.NewTester(func(c *ui.Context) { ui.Scroll(c).Fill().Children(func() { NativeConfigSettings(c, &s, options) }) }, 1280, 1600)
	if err := tt.Click("工具路径"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("retained unsaved path")
	// A host mode change hides the focused editor. A prior explicit pointer
	// focus leave is a separate, legitimate short-text submit event.
	s.FullText = true
	located = map[SettingsTarget]bool{}
	tt.Frame()
	tt.Frame()
	if len(changes) != 0 {
		t.Fatal("raw-mode transition submitted hidden structured editor")
	}
	if located[SettingsTarget{Field: "tool_path"}] || located[SettingsTarget{Group: "native/permissions"}] {
		t.Fatal("hidden structured target was published")
	}
	if !located[SettingsTarget{Group: "native/memory"}] {
		t.Fatal("still-visible memory group lost its anchor")
	}
	if err := tt.Click("配置原文"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("new explicit raw")
	if err := tt.Click("保存原文"); err != nil {
		t.Fatal(err)
	}
	if len(changes) != 1 || changes[0].Preference != nil || changes[0].Text != "new explicit raw" {
		t.Fatal("raw save was disabled or replaced structured draft", changes)
	}
	if f.Text.Value != "retained unsaved path" {
		t.Fatal("raw mode discarded structured edit")
	}
}
