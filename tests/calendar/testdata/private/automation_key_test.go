package calendar

import (
	"fmt"
	"regexp"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestPickerSessionAutomationKeys(t *testing.T) {
	field, reel := new(DateFieldState), new(DateReelFieldState)
	value := ui.NewSignal(time.Time{})
	other := ui.NewSignal(time.Time{})
	keys := []any{
		dateFieldSession{},
		dateFieldSession{field, value, 1},
		dateFieldSession{new(DateFieldState), value, 1},
		dateFieldSession{field, other, 1},
		dateFieldSession{field, value, 2},
		dateFieldSession{field, ui.NewSignal(DateRange{}), 1},
		reelPickerSession{},
		reelPickerSession{reel, value, 1},
		reelPickerSession{new(DateReelFieldState), value, 1},
		reelPickerSession{reel, other, 1},
		reelPickerSession{reel, value, 2},
	}
	safe := regexp.MustCompile("^date-(field|reel)-[0-9a-f]{16}$")
	seen := make(map[string]any)
	for _, key := range keys {
		got := fmt.Sprint(key)
		if !safe.MatchString(got) || seen[got] != nil {
			t.Errorf("invalid or repeated key for %T: %q", key, got)
		}
		seen[got] = key
	}
	value.Set(time.Unix(1, 0))
	for _, key := range keys {
		if seen[fmt.Sprint(key)] != key {
			t.Errorf("editing the bound value changed a %T key", key)
		}
	}
}
