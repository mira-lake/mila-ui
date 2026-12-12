package colorpicker

import (
	"fmt"
	"regexp"
	"testing"

	s "github.com/egoist/mygo/style"
)

func TestSwatchAutomationKeys(t *testing.T) {
	c := s.RGB(1, 2, 3)
	colors := []s.Color{
		c, c, c.Alpha(0.5), s.Palette.Text, s.Palette.Text.Alpha(0.5), s.Palette.Accent,
		s.LightDark(c, s.Palette.Text), s.LightDark(c, s.Palette.Accent),
	}
	safe := regexp.MustCompile("^swatch-(h|pair)-[0-9a-f]{16}-[0-9]+$")
	seen := make(map[string]bool)
	for i, entry := range buildSwatchEntries(colors) {
		key := entry.key
		got := fmt.Sprint(key)
		if key != swatchKeyAt(colors, i) || key.index(colors) != i || !safe.MatchString(got) || seen[got] {
			t.Errorf("unexpected swatch key at %d: %q", i, got)
		}
		seen[got] = true
	}
	wide := s.P3(1, 0, 0)
	a, b := swatchKeyAt([]s.Color{wide}, 0), swatchKeyAt([]s.Color{wide.SRGB()}, 0)
	if a != b || fmt.Sprint(a) != fmt.Sprint(b) {
		t.Error("equivalent swatches have different keys")
	}
}
