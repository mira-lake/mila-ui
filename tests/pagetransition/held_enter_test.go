package pagetransition_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	p "github.com/mira-lake/mila-ui/ui/pagetransition"
)

func TestHeldEnter(t *testing.T) {
	for name, effect := range map[string]p.Effect{"none": p.None, "fade": p.Fade, "slide": p.Slide, "rise": p.Rise} {
		t.Run(name, func(t *testing.T) {
			page := ui.NewSignal("Open")
			var calls []string
			h := testkit.New(t, func() {
				p.Region(page.Get, p.Options{Effect: effect}, func(id string) {
					ui.Button(id).OnClick(func() {
						calls = append(calls, id)
						if id == "Open" {
							if effect != p.None {
								ui.Current().DisableAnimations()
							}
							page.Set("Confirm")
						}
					})
				}).Style(s.Grow(1))
			}, testkit.WithSize(480, 320))
			h.Key(0, ui.KeyTab)
			if !h.Focused("Open") {
				t.Fatal("Tab missed Open")
			}
			h.KeyPress(0, ui.KeyEnter)
			h.Advance(500 * time.Millisecond)
			h.MustAccessByRole(ui.RoleButton, "Confirm")
			focus, before := h.Focused("Confirm"), len(calls)
			h.KeyRepeat(0, ui.KeyEnter)
			repeat := len(calls)
			h.KeyRelease(0, ui.KeyEnter)
			if focus || before != 1 || len(calls) != 1 {
				t.Errorf("focus=%v before=%d repeat=%d calls=%v", focus, before, repeat, calls)
			}
		})
	}
}
