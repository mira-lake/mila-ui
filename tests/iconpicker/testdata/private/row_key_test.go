package iconpicker

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

func TestRenderedRowKeys(t *testing.T) {
	seen := make(map[string]rowKey)
	format := regexp.MustCompile(`^icon-row-h-[0-9a-f]{16}$`)
	for _, row := range []iconRow{
		{group: 1, heading: "Tools"},
		{group: 2, heading: "Files"},
		{group: 1, names: [maxColumns]string{"folder"}},
		{group: 2, names: [maxColumns]string{"folder"}},
		{group: 1, names: [maxColumns]string{"folder-heart"}},
		{group: 1, names: [maxColumns]string{strings.Repeat("x", 200) + "\n"}},
	} {
		key := row.key()
		rendered := fmt.Sprint(key)
		if !format.MatchString(rendered) || rendered != fmt.Sprint(row.key()) {
			t.Fatalf("invalid or unstable row key %q", rendered)
		}
		if _, exists := seen[rendered]; exists {
			t.Fatalf("different rows share %q", rendered)
		}
		seen[rendered] = key
	}
}
