package textdiff

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestMarkerCollectionKeys(t *testing.T) {
	body := strings.Repeat("change\n\x00", 128)
	keys := []diffMarkerSpec{
		{0, ui.RoleDeletion, body, 0, len(body)},
		{1, ui.RoleDeletion, body, 0, len(body)},
		{0, ui.RoleInsertion, body, 0, len(body)},
		{0, ui.RoleDeletion, body, 1, len(body) + 1},
		{0, ui.RoleDeletion, strings.Repeat("x", len(body)), 0, len(body)},
	}
	valid := regexp.MustCompile(`^textdiff-marker-h-[0-9a-f]{16}$`)
	seen := make(map[string]bool)
	for _, k := range keys {
		got := fmt.Sprint(k)
		if !valid.MatchString(got) || seen[got] || got != fmt.Sprint(k) {
			t.Errorf("invalid or repeated marker key %q", got)
		}
		seen[got] = true
	}
}
