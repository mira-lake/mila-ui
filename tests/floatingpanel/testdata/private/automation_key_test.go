package floatingpanel

import (
	"fmt"
	"regexp"
	"testing"
)

func TestSessionAutomationKeys(t *testing.T) {
	keys := []any{
		overlaySessionKey{},
		overlaySessionKey{keyToken: 1},
		overlaySessionKey{openGen: 1},
		textEditorKey{},
		textEditorKey{gen: 1},
		textEditorKey{epoch: 1},
		textEditorKey{multiline: true},
		textEditorKey{gen: ^uint64(0), epoch: ^uint64(0), multiline: true},
	}
	safe := regexp.MustCompile("^fp-(session|editor)-[a-z0-9-]{1,64}$")
	seen := make(map[string]bool)
	for _, k := range keys {
		got := fmt.Sprint(k)
		if !safe.MatchString(got) || seen[got] || fmt.Sprint(k) != got {
			t.Errorf("invalid or repeated key for %T: %q", k, got)
		}
		seen[got] = true
	}
}
