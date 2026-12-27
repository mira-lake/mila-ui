package menu

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
)

func TestMenuAutomationKeys(t *testing.T) {
	var tracker menucore.OccurrenceTracker
	first := tracker.Next("command")
	second := tracker.Next("command")
	unusual := tracker.Next("\x00\r\n" + strings.Repeat("command", 1024))
	valid := regexp.MustCompile(`^menu-(item|action)-h-[0-9a-f]{16}$`)
	seen := make(map[string]bool)
	for i, row := range []any{
		rowSlot{key: first},
		rowSlot{key: first, shortcut: 1},
		rowSlot{key: first, shortcut: 1<<32 | 1},
		rowSlot{key: first, kind: menucore.KindCheck},
		rowSlot{key: first, keepOpen: true},
		rowSlot{key: second},
		rowSlot{key: unusual},
		rowSlot{key: tracker.Next("")},
		rowSlot{action: true, objectID: "object", key: first},
		rowSlot{action: true, objectID: "object", key: first, hold: true},
		rowSlot{action: true, objectID: "object", key: first, keepOpen: true},
		rowSlot{action: true, objectID: "object", key: second},
		rowSlot{action: true, objectID: "object", key: unusual},
		rowSlot{action: true, objectID: "other", key: first},
		rowSlot{action: true, objectID: "object", key: first, section: 1},
		rowSlot{action: true, key: first},
	} {
		got := fmt.Sprint(row)
		if !valid.MatchString(got) || seen[got] || got != fmt.Sprint(row) {
			t.Errorf("slot %d has an unsafe, repeated or unstable automation key", i)
		}
		seen[got] = true
	}
}
