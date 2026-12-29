package motion_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
)

func TestSwapPendingPrefs(t *testing.T) {
	type prefs struct {
		reduced bool
		ink     s.Color
	}

	var src *ui.AsyncSource[*prefs]
	label := ui.NewSignal("Ready")
	success := s.RGB(0, 140, 60)
	var got s.Color

	h := testkit.New(t, func() {
		p, supply := ui.NewAsyncSource[*prefs]()
		src = supply

		owner := ui.Box()
		ctrl := motion.NewTextSwap(
			owner, label,
			motion.TextSwapStepOptions{
				Color:    func() s.Color { return success },
				Suppress: func() bool { return p.Get().reduced },
			},
		)

		owner.Children(func() {
			ctrl.Render(motion.TextSwapOptions{
				Color: func() s.Color { return p.Get().ink },
				Build: func(text string, ink s.Color, _ bool) ui.Element {
					got = ink
					return ui.Text(text)
				},
			})
		})
	})

	if got != success || !h.HasText("Ready") {
		t.Fatal("pending motion preferences hid available content")
	}
	src.Resolve(&prefs{ink: s.RGB(1, 2, 3)})
	h.Frame()

	if got != success || !h.HasText("Ready") || h.Animating() {
		t.Fatalf("got color %v, ready=%v",
			got, h.HasText("Ready"))
	}
	label.Set("Done")
	h.Frame()
	if !h.HasText("Done") || !h.Animating() {
		t.Fatal("swap did not resume after preferences resolved")
	}
}

func TestSwapPendingFallback(t *testing.T) {
	var source *ui.AsyncSource[s.Color]
	var builds int
	var got s.Color
	h := testkit.New(t, func() {
		color, supply := ui.NewAsyncSource[s.Color]()
		source = supply
		owner := ui.Box()
		ctrl := motion.NewTextSwap(owner, "Label", motion.TextSwapStepOptions{})
		owner.Children(func() {
			ctrl.Render(motion.TextSwapOptions{
				Color: color.Get,
				Build: func(text string, ink s.Color, _ bool) ui.Element {
					builds++
					got = ink
					return ui.Text(text)
				},
			})
		})
	})
	if builds != 0 {
		t.Fatal("built before fallback was ready")
	}
	want := s.RGB(24, 40, 10)
	source.Resolve(want)
	h.Frame()
	if builds != 1 || got != want || !h.HasText("Label") {
		t.Fatalf("builds=%d ink=%v", builds, got)
	}
}

func TestReloadPrefsAfterStatus(t *testing.T) {
	label := ui.NewSignal("Saving")
	var reload func()
	var ready *ui.AsyncSource[bool]

	h := testkit.New(t, func() {
		first, src := ui.NewAsyncSource[bool]()
		src.Resolve(false)

		current := ui.NewSignal(first)
		next, src2 := ui.NewAsyncSource[bool]()
		reload = func() { current.Set(next) }
		ready = src2

		box := ui.Box()
		ctrl := motion.NewTextSwap(box, label, motion.TextSwapStepOptions{
			Suppress: func() bool {
				return current.Get().Get()
			},
			Color: func() s.Color {
				if label.Get() == "Saving" {
					return s.RGB(220, 0, 0)
				}
				return s.RGB(0, 180, 0)
			},
		})

		box.Children(func() {
			ctrl.Render(motion.TextSwapOptions{})
		})
	}, testkit.WithSize(180, 60), testkit.WithReduceMotion(false))

	ink := func() (red, green int) {
		p := h.Image().Pix
		for i := 0; i < len(p); i += 4 {
			d := int(p[i]) - int(p[i+1])
			if d > 80 {
				red++
			}
			if d < -80 {
				green++
			}
		}
		return
	}

	h.Advance(time.Second)
	if r, _ := ink(); r == 0 {
		t.Fatal("Saving missing")
	}

	reload()
	h.Frame()

	label.Set("Saved")
	h.Frame()
	h.Advance(time.Second)

	r0, g0 := ink()

	ready.Resolve(false)
	h.Frame()

	r1, g1 := ink()
	t.Logf("red/green %d/%d -> %d/%d", r0, g0, r1, g1)

	if r0 != 0 || g0 == 0 || r1 != 0 || g1 == 0 || h.Animating() {
		t.Fatal("Saved must stay visible without replay when preferences resolve")
	}

	h.Advance(time.Second)

	if r, g := ink(); r != 0 || g == 0 {
		t.Fatal("did not settle on Saved")
	}
}
