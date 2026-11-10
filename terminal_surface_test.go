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

func TestTerminalHeaderDismissesPresentationWithoutReleasingSource(t *testing.T) {
	for _, width := range []int{390, 1280} {
		ref := TerminalRef{Source: "original-source", Window: "original-window"}
		s := NewTerminalSurface(ref, nil)
		expanded, hidden := false, false
		var fit TerminalRef
		tt := ui.NewTester(func(c *ui.Context) {
			s.View(c, TerminalSurfaceOptions{Ref: ref, Title: "fallback", Header: PanelHeaderOptions{
				Title: "环境 Shell", Narrow: width < 720, Expanded: expanded,
				Expand: func() { expanded = !expanded }, Close: func() { hidden = true },
			}, Fit: func(original TerminalRef) { fit = original }})
		}, width, 844)
		if _, ok := tt.Find("查看完整标题：环境 Shell"); !ok {
			t.Fatal("owning panel header was not adopted")
		}
		for _, label := range []string{"放大面板", "恢复面板", "适配尺寸", "关闭面板"} {
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
		}
		if expanded || !hidden || s.Session.closed || fit != ref {
			t.Fatalf("presentation actions changed source lifecycle: expanded=%v hidden=%v closed=%v fit=%+v", expanded, hidden, s.Session.closed, fit)
		}
		s.Close()
	}
}
