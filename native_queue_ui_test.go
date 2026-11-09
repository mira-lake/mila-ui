package mila

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestNativeQueuePreferencesAndOriginalIntent(t *testing.T) {
	s := NativeQueueState{}
	ref := NativeQueueRef{Program: "native", Session: "A", Window: "w", Source: "native-only", Version: "1"}
	var intent NativeQueueIntent
	var pref NativePreferenceIntent
	tt := ui.NewTester(func(c *ui.Context) {
		NativeQueue(c, &s, NativeQueueOptions{Ref: ref, Entries: []NativeQueueEntry{{ID: "native-entry", Raw: "native original", Actions: []NativeQueueAction{{ID: "inspect", Label: "native inspect"}}}}, Preferences: []NativePreference{{ID: "direct", Label: "原生直通", Known: true, CanChange: true}}, Intent: func(i NativeQueueIntent) { intent = i }, Preference: func(i NativePreferenceIntent) { pref = i }})
	}, 600, 900)
	if tt.Click("native inspect") != nil || intent.Ref != ref || intent.Entry != "native-entry" {
		t.Fatal("native identity lost")
	}
	if tt.Click("原生直通") != nil || pref.ID != "direct" || !pref.Value {
		t.Fatal("preference failed")
	}
	if tt.HasText("撤回编辑此条") || tt.HasText("立即发送整组") {
		t.Fatal("native gained Mila controls")
	}
}
