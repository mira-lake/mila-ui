package theme_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSegmentedRecess(t *testing.T) {
	var empty *theme.Tokens
	if track, backing, hover, press, ink := empty.SegmentedRecess(); track.IsSet() || backing.IsSet() || hover.IsSet() || press.IsSet() || ink.IsSet() {
		t.Fatal("nil tokens should leave all fills unset")
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		tok := theme.Resolve(mode, false)
		track, backing, hover, press, ink := tok.SegmentedRecess()
		if backing.A != 255 || backing != theme.Composite(track, tok.Surface.Base) {
			t.Errorf("%s: thumb backing %v does not match track %v", mode, backing, track)
		}
		if mode == theme.AppearanceBlack {
			if track != tok.Surface.Canvas || hover != tok.Surface.Hover || press != tok.Surface.Pressed || ink != tok.Text.Secondary {
				t.Errorf("black: got track %v, hover %v and press %v", track, hover, press)
			}
			continue
		}
		for _, base := range []s.Color{tok.Surface.Base, tok.Surface.Inset, tok.Surface.Hover} {
			bg := theme.Composite(track, base)
			checkInk(t, "hover", ink, theme.Composite(hover, bg), theme.ContrastNormalText)
			checkInk(t, "press", tok.Text.Primary, theme.Composite(press, bg), theme.ContrastNormalText)
		}
	}
}
