package appearance

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestBindingSourceAutomationKey(t *testing.T) {
	type source = bindingSource[SettingsState, SettingsValue]
	state := new(SettingsState)
	value := ui.NewSignal(SettingsValue{})
	original := source{state, value}
	key := fmt.Sprint(original)
	value.Set(SettingsValue{ReadingWidth: "custom"})
	if original != (source{state, value}) || fmt.Sprint(original) != key {
		t.Fatal("editing a value changed the source identity")
	}

	valid := regexp.MustCompile(`^appearance-source-[0-9a-f]{1,16}$`)
	seen := make(map[string]bool)
	for i, src := range []source{
		original, {new(SettingsState), value}, {state, ui.NewSignal(value.Peek())},
		{state, nil}, {}, {state, (*ui.Signal[SettingsValue])(nil)},
	} {
		got := fmt.Sprint(src)
		if !valid.MatchString(got) || seen[got] || got != fmt.Sprint(src) {
			t.Errorf("source %d has an unsafe, repeated or unstable automation key", i)
		}
		seen[got] = true
	}
}
