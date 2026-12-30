package hovercard_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/hovercard"
)

func TestHoverCardPreservesTriggerClick(t *testing.T) {
	for _, tc := range []struct {
		w, h              float32
		interactive, show bool
	}{
		{180, 52, false, true},
		{180, 80, true, false},
		{700, 500, true, true},
		{390, 700, true, true},
	} {
		var main, nav int
		var panel ui.Reader[ui.Element]
		h := testkit.New(t, func() {
			b := ui.Button("Main").Style(s.Width(tc.w), s.Height(tc.h)).OnClick(func() { main++ })
			panel = hovercard.HoverCard(b, hovercard.Options{Width: 400, Interactive: tc.interactive}, func() {
				if tc.interactive {
					ui.Button("Navigate").Style(s.Height(480), s.Width(s.Fill)).OnClick(func() { nav++ })
				} else {
					ui.Text("Preview")
				}
			})
		}, testkit.WithSize(tc.w, tc.h))
		p := h.MustAccessByRole(ui.RoleButton, "Main").Bounds.Center()
		h.MoveTo(p)
		h.Advance(time.Second)
		h.Advance(time.Second)
		r := panel.Peek().Bounds()
		h.ClickAt(p)
		if r.Empty() == tc.show || tc.interactive && r.Contains(p) || main != 1 || nav != 0 {
			t.Errorf("%v: panel=%v main=%d nav=%d", tc, r, main, nav)
		}
	}
}

func TestOverlapKeyboardPreview(t *testing.T) {
	h := testkit.New(t, func() {
		b := ui.Button("Main").Style(s.Width(180), s.Height(80))
		hovercard.HoverCard(b, hovercard.Options{}, func() { ui.Text("Preview") })
	}, testkit.WithSize(180, 80), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	h.MustAccessByRole(ui.RoleTooltip, "")
	if h.MustAccessByRole(ui.RoleButton, "Main").Description == "" {
		t.Fatal("missing preview description")
	}
	h.Key(0, ui.KeyEscape)
	if !h.Focused("Main") || h.HasText("Preview") {
		t.Fatal("Escape did not close the preview and retain focus")
	}
}

func TestOverlapFocusResize(t *testing.T) {
	h := testkit.New(t, func() {
		b := ui.Button("Main").Style(s.Width(180), s.Height(80))
		hovercard.HoverCard(b, hovercard.Options{Interactive: true}, func() { ui.Button("Nav") })
	}, testkit.WithSize(500, 320), testkit.WithReduceMotion(true))
	h.MoveTo(ui.Point{X: 90, Y: 40})
	h.Advance(time.Second)
	h.MustFocus("Nav")
	h.Resize(180, 80)
	h.SettleFrames(4)
	if !h.Focused("Main") {
		t.Error("focus lost")
	}
}
