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
	widget := menucore.EncodeWidgetKey(first)
	action := menucore.ActionItemKey("object", first)
	valid := regexp.MustCompile(`^menu-(item|action)-h-[0-9a-f]{16}$`)
	seen := make(map[string]bool)
	for i, row := range []any{
		menuItemSlot{widgetKey: widget},
		menuItemSlot{widgetKey: widget, kind: menucore.KindCheck},
		menuItemSlot{widgetKey: widget, keepOpen: true},
		menuItemSlot{widgetKey: menucore.EncodeWidgetKey(second)},
		menuItemSlot{widgetKey: menucore.EncodeWidgetKey(unusual)},
		menuItemSlot{widgetKey: menucore.EncodeWidgetKey(tracker.Next(""))},
		actionRowSlot{widgetKey: action},
		actionRowSlot{widgetKey: action, kind: actionKindHold},
		actionRowSlot{widgetKey: action, keepOpen: true},
		actionRowSlot{widgetKey: menucore.ActionItemKey("object", second)},
		actionRowSlot{widgetKey: menucore.ActionItemKey("object", unusual)},
		actionRowSlot{widgetKey: menucore.ActionItemKey("other", first)},
	} {
		got := fmt.Sprint(row)
		if !valid.MatchString(got) || seen[got] || got != fmt.Sprint(row) {
			t.Errorf("slot %d has an unsafe, repeated or unstable automation key", i)
		}
		seen[got] = true
	}
}
