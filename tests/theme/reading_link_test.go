package theme_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestReadingLink(t *testing.T) {
	if ink, line := (*theme.Tokens)(nil).ReadingLink(); ink != (s.Color{}) || line != (s.Color{}) {
		t.Errorf("nil tokens: got %v, %v", ink, line)
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			for _, accent := range []s.Color{{}, s.RGB(202, 70, 95), s.RGB(40, 103, 168)} {
				tok := theme.ResolveOptions(theme.AppearanceOptions{Mode: mode, HighContrast: hc, Accent: accent}, false)
				ink, line := tok.ReadingLink()
				want := tok.Native.Accent
				if mode == theme.AppearanceDark || accent.IsSet() {
					want = tok.Action.InlineText
				}
				var rule s.Color
				if mode == theme.AppearanceBlack {
					rule = s.RGB(92, 92, 92)
					if hc {
						rule = tok.Border.Hairline
					}
					if ratio := theme.ContrastRatio(rule, tok.Surface.Canvas); ratio < 3 || ratio >= theme.ContrastRatio(want, tok.Surface.Canvas) {
						t.Errorf("underline contrast %.2f against %v", ratio, want)
					}
				}
				if ink != want || ink.Themed() || line != rule || theme.ContrastRatio(ink, tok.Surface.Canvas) < 4.5 {
					t.Errorf("%s high contrast=%t accent=%v: got %v, %v, want %v, %v", mode, hc, accent, ink, line, want, rule)
				}
			}
		}
	}
}
