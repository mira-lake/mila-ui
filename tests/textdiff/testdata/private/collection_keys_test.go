package textdiff

import (
	"regexp"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/diffspans"
)

func TestMarkerCollectionKeys(t *testing.T) {
	body := strings.Repeat("change\n\x00", 128)
	markers := []diffspans.Marker{
		{ID: 0, Role: ui.RoleDeletion, Label: body, StartRune: 0, EndRune: len(body)},
		{ID: 1, Role: ui.RoleDeletion, Label: body, StartRune: 0, EndRune: len(body)},
		{ID: 0, Role: ui.RoleInsertion, Label: body, StartRune: 0, EndRune: len(body)},
		{ID: 0, Role: ui.RoleDeletion, Label: body, StartRune: 1, EndRune: len(body) + 1},
		{ID: 0, Role: ui.RoleDeletion, Label: strings.Repeat("x", len(body)), StartRune: 0, EndRune: len(body)},
	}
	valid := regexp.MustCompile(`^textdiff-marker-h-[0-9a-f]{16}$`)
	seen := make(map[string]bool)
	for _, m := range markers {
		got := markerKey(m)
		if !valid.MatchString(got) || seen[got] || got != markerKey(m) {
			t.Errorf("invalid or repeated marker key %q", got)
		}
		seen[got] = true
	}
}
