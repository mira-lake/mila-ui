package pathpicker

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Rotate the static spinner with a single cancellable clock. The picker
// freezes on reduced motion, including the spinner's stepped animation.
func (h *binding) loadingIndicator() {
	angle := ui.NewSignal(float32(0))
	var glyph ui.Element
	theme.WithReducedMotion(readers.FlagOf(prop.True), func() {
		glyph = spinner.Spinner(spinner.Options{Size: spinner.Small}).Disabled(true).DimDisabled(false).AccessHidden(true).Style(s.Rotate(angle))
	})
	visible := glyph.InView(ui.InViewOptions{})
	pace := motion.PaceOf(motion.CadenceAmbient)
	c := h.c
	ui.Watch(func() float32 {
		v := h.view.Get()
		if v.reduced || v.Disabled || h.gate.layoutDisabled.Get().Width > 0 || !visible.Get() || !c.WindowActive().Get() || c.WindowHidden().Get() {
			return 0
		}
		return min(motion.FPS60, pace.Get().EffectiveFPS(false))
	}, func(fps, _ float32) {
		if fps <= 0 {
			return
		}
		step := time.Duration(float64(time.Second) / float64(fps))
		var cancel func()
		var tick func()
		start := c.Now()
		tick = func() {
			if !glyph.Valid() || !h.allowed() {
				return
			}
			angle.Set(float32(c.Now().Sub(start)%time.Second) / float32(time.Second) * 360)
			cancel = c.After(step, tick)
		}
		cancel = c.After(step, tick)
		ui.OnCleanup(func() { cancel() })
	})
}
