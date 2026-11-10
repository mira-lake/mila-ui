package mila

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestTerminalSurfaceUnavailableAndClose(t *testing.T) {
	ref := TerminalRef{Source: "one", Window: "original"}
	s := NewTerminalSurface(ref, nil)
	tt := ui.NewTester(func(c *ui.Context) {
		s.View(c, TerminalSurfaceOptions{Ref: ref, Title: "终端", Unavailable: "official terminal unsupported"})
	}, 390, 844)
	tt.Frame()
	s.Session.Hidden = true
	tt.Frame()
	s.Session.Hidden = false
	tt.Frame()
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	s.Close()
}
func TestTerminalThemeUsesMilaRoles(t *testing.T) {
	for _, dark := range []bool{false, true} {
		u := Theme(dark)
		th := TerminalTheme(u)
		if th.Background != u.Background || th.Foreground != u.Text || th.Palette[1] != u.Danger || th.Palette[4] != u.Accent {
			t.Fatal("parallel palette")
		}
	}
}
