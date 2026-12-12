package dropzone

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

func TestRowAutomationKey(t *testing.T) {
	valid := regexp.MustCompile(`^dropzone-row-h-[0-9a-f]{16}$`)
	seen := make(map[string]bool)
	for i, row := range []rowKey{
		{}, {1, "file"}, {2, "file"}, {1, "other"},
		{^uint64(0), "\x00\r\n" + strings.Repeat("file", 1024)},
	} {
		got := fmt.Sprint(row)
		if !valid.MatchString(got) || seen[got] || got != fmt.Sprint(row) {
			t.Errorf("row %d has an unsafe, repeated or unstable automation key", i)
		}
		seen[got] = true
	}
}
