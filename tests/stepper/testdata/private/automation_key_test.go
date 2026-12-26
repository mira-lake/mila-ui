package stepper

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

func TestStepAutomationKeys(t *testing.T) {
	long := strings.Repeat("x", 512) + "\x00\r\n"
	items := []StepItem{{}, {ID: "sample"}, {ID: "sample"}, {ID: long}, {ID: long + "x"}}
	snap := buildStepSnapshot(items)
	safe := regexp.MustCompile("^stepper-step-h-[0-9a-f]{16}-[0-9]+$")
	seen := make(map[string]bool)
	for i, key := range snap.keys {
		got := fmt.Sprint(key)
		if index, ok := snap.byKey[key]; !ok || index != i || !safe.MatchString(got) || seen[got] {
			t.Errorf("unexpected step key at %d: %q", i, got)
		}
		seen[got] = true
	}
	items[0], items[1] = items[1], items[0]
	moved := buildStepSnapshot(items).keys[0]
	if moved != snap.keys[1] || fmt.Sprint(moved) != fmt.Sprint(snap.keys[1]) {
		t.Error("reordering changed the step key")
	}
}
