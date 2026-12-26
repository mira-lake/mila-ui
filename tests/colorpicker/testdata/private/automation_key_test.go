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
	store := newSwatchStore(func() []s.Color { return colors })
	snap := store.buildSnapshot(colors)
	if len(snap.entries) != len(colors) || len(snap.keys) != len(colors) {
		t.Fatalf("unexpected snapshot lengths: entries=%d keys=%d want=%d", len(snap.entries), len(snap.keys), len(colors))
	}
	for i, key := range snap.entries {
		got := fmt.Sprint(key)
		if key != swatchKeyAt(colors, i) || key.index(colors) != i || snap.keys[i] != got || !safe.MatchString(got) || seen[got] {
			t.Errorf("unexpected swatch key at %d: %q (cached %q)", i, got, snap.keys[i])
		}
		seen[got] = true
	}
	wide := s.P3(1, 0, 0)
	a, b := swatchKeyAt([]s.Color{wide}, 0), swatchKeyAt([]s.Color{wide.SRGB()}, 0)
	if a != b || fmt.Sprint(a) != fmt.Sprint(b) {
		t.Error("equivalent swatches have different keys")
	}
}
