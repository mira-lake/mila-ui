package tag

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type animatedHost struct {
	tokens   scopedTokensReader
	disabled *ui.Signal[bool]
	sentinel ui.Element
	visible  bool
	alive    bool
}

func newAnimatedHost(root ui.Element) *animatedHost {
	c := ui.Current()
	h := &animatedHost{
		tokens:   scopedTokensReader{base: theme.TokensOf(), override: ui.NewSignal[*ui.Theme](nil)},
		disabled: ui.NewSignal(false),
		alive:    true,
	}
	ui.OnCleanup(func() { h.alive = false })
	root.Children(func() {
		// A singular disabled pose lets input handlers check the entire
		// ancestor chain before its next paint, without moving focus.
		h.sentinel = ui.Box().Style(s.Position(s.Absolute), s.Size(1, 1), s.Disabled(s.Skew(45, 45))).
			PassThrough(true).IgnoreInput(true).AccessHidden(true).DimDisabled(false)

		var pending, disabled bool
		var override *ui.Theme
		ui.Box().Style(passiveProbeStyle).PassThrough(true).IgnoreInput(true).AccessHidden(true).DimDisabled(false).
			Draw(func(p *ui.Painter, r ui.Rect) {
				h.visible = paintutil.VisibleOverlap(r, p.Visible())
				disabled = p.Disabled()
				override = nil
				tok := h.tokens.base.Peek()
				if nt := p.Theme(); nt != nil && (tok.Native == nil || *tok.Native != *nt) {
					override = nt
				}
				// Always replace the pending sample, including a change back
				// to the committed value before the post runs.
				if pending || (disabled == h.disabled.Peek() && override == h.tokens.override.Peek()) {
					return
				}
				pending = true
				c.Post(func() {
					pending = false
					if h.alive {
						h.disabled.Set(disabled)
						h.tokens.override.Set(override)
					}
				})
			})
	})
	return h
}

func (rt *animatedTagsRuntime) blocked() bool {
	if rt.selected == nil || !rt.probe.alive || !rt.probe.sentinel.Valid() || rt.readDisabled() {
		return true
	}
	_, _, ok := rt.probe.sentinel.WindowToLocal(0, 0)
	return !ok
}

// Keep the press tied to the action the user saw, even if the same button
// changes zones or another mouse button takes capture before release.
func bindAnimatedAction[T comparable](rt *animatedTagsRuntime, btn ui.Element, action func() T, act func(pointer bool)) {
	var generation, primary, space uint64
	ui.Watch(action, func(_, _ T) { generation++ })
	var released, enter bool
	var release, lastPoint ui.Point
	var lastTransfer time.Time
	btn.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			primary, released = 0, false
			if ev.Button != 0 || rt.blocked() {
				return
			}
			// Reject a double tap on the departing face, but let a user
			// grab the moving button at its new position immediately.
			if !lastTransfer.IsZero() && rt.c.Now().Sub(lastTransfer) < theme.DurationPress && !rt.readReduced() {
				dx, dy := ev.Window.X-lastPoint.X, ev.Window.Y-lastPoint.Y
				if dx*dx+dy*dy <= theme.SpaceMicro*theme.SpaceMicro {
					return
				}
			}
			primary = generation
		case ui.PointerRelease:
			released, release = ev.Button == 0, ev.Window
			if released {
				// An off-element release has no following click.
				rt.c.Post(func() { released = false })
			}
		case ui.PointerCancel:
			primary, released = 0, false
		}
	})
	btn.OnFocus(func(focused bool) {
		if !focused {
			space = 0
		}
	})
	btn.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 || k.Key != ui.KeyEnter && k.Key != ui.KeySpace {
			return false
		}
		if k.Repeat {
			return true
		}
		released = false
		enter = k.Key == ui.KeyEnter
		if !enter {
			space = generation
		}
		return false
	})
	btn.OnClick(func() {
		ui.Flush()
		pointer := released
		if pointer {
			released = false
			if primary != generation {
				return
			}
			lastTransfer, lastPoint = rt.c.Now(), release
		} else if enter {
			enter = false
		} else if space != 0 {
			armed := space
			space = 0
			if armed != generation {
				return
			}
		}
		if btn.Valid() && !rt.blocked() {
			act(pointer)
		}
	})
}
