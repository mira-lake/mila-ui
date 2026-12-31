package mount

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestStatusEntryLifetime(t *testing.T) {
	for _, name := range []string{"reduce", "empty style", "hidden window", "hide during exit", "hidden parent"} {
		t.Run(name, func(t *testing.T) {
			visible := ui.NewSignal(name != "empty style")
			blur := ui.NewSignal(false)
			mounted := false
			h := newTester(t, func() {
				ui.Row().Hidden(name == "hidden parent").Children(func() {
					slot := StatusEntry(ui.Box(), visible.Get, false, func(face *ui.Memo[bool]) {
						if !face.Peek() {
							t.Error("mounted an empty entry")
						}
						mounted = true
						ui.OnCleanup(func() { mounted = false })
						ui.Box().Style(s.Size(24, 24))
					})
					slot.Style(s.When(blur, s.Blur(4)))
				})
			})
			h.Frame()
			if mounted != visible.Peek() {
				t.Fatal("incorrect initial presence")
			}
			switch name {
			case "reduce":
				h.SetReduceMotion(true)
				visible.Set(false)
				ui.Flush()
				h.SetReduceMotion(false)
			case "empty style":
				blur.Set(true)
				h.Frame()
				h.Frame()
			case "hidden window":
				h.SetWindowHidden(true)
				visible.Set(false)
			case "hide during exit":
				visible.Set(false)
				h.Frame()
				h.Frame()
				if !mounted || !h.Animating() {
					t.Fatal("missing exit before hide")
				}
				h.SetWindowHidden(true)
			case "hidden parent":
				visible.Set(false)
			}
			ui.Flush()
			if mounted {
				t.Error("retained an empty entry without a visible exit")
			}
			if name == "hidden window" || name == "hide during exit" {
				if h.Animating() {
					t.Error("transition still active while hidden")
				}
				h.SetWindowHidden(false)
				h.Frame()
				if h.Animating() || mounted {
					t.Error("replayed exit on restore")
				}
			}
		})
	}
}
