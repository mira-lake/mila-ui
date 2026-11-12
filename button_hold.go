package mila

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/icons"
)

// HoldButtonOptions configures a deliberate, continuous press. Duration defaults
// to 1.2 seconds. ConfirmedLabel describes confirmation, not a business outcome.
// OnConfirm runs once at the threshold, after confirmed has been set to true.
// Like an inline Clicked handler, it runs during construction; defer collection
// mutations to the consuming host. It must not retain build-scoped elements.
type HoldButtonOptions struct {
	Style          ButtonStyle
	Icon           *ui.SVG
	Duration       time.Duration
	ConfirmedLabel string
	OnConfirm      func()
}

type holdGesture struct {
	start    time.Time
	duration time.Duration
	key      ui.Key
	pointer  bool
	blocked  bool
}

func (g *holdGesture) cancel() { g.start = time.Time{} }

// HoldButton builds a native button which confirms only after one uninterrupted
// primary-pointer, Space or Enter hold. Early release, leaving the button,
// Escape, blur, hiding or disabling cancels; a new press starts from zero.
// Keep confirmed with the original object and window, initially false. Reset it
// after undo/failure or to permit another confirmation. Resetting during a hold
// cannot repeat that hold. Set c.Key before construction and supply a text label.
// Use OnConfirm for the action, never the returned element's OnClick/Clicked.
// The returned element permits layout and focus configuration for this build.
func HoldButton(c *ui.Context, confirmed *bool, label string, o HoldButtonOptions) ui.Element {
	style := o.Style
	style.IconOnly = false
	style.Disabled = style.Disabled || confirmed == nil
	if confirmed != nil && *confirmed {
		style.Disabled = true
	}
	b := StyleButton(c, ui.ButtonBase(c), style).AlignSelf(ui.Start).Role(ui.RoleButton)
	g := ui.Local(b, "mila-hold", func() holdGesture { return holdGesture{} })
	duration := o.Duration
	if duration <= 0 {
		duration = 1200 * time.Millisecond
	}
	// Native capture/focus owns the gesture; the library adds only its deadline.
	pointerDown := false
	if button, ok := b.PressedButton(); ok {
		pointerDown = button == 0
	}
	keyDown := g.key != ui.KeyUnknown && c.KeyDown(g.key)
	if !pointerDown && !keyDown {
		g.blocked = false
	}
	if b.IsDisabled() || !b.InView() || !b.Focused() || c.WindowHidden() ||
		(g.pointer && !b.Pressed()) || (!g.pointer && !keyDown) ||
		g.duration != duration {
		g.cancel()
	}
	if !g.start.IsZero() {
		remaining := duration - c.Now().Sub(g.start)
		if remaining <= 0 {
			g.cancel()
			g.blocked = true
			*confirmed = true
			if o.OnConfirm != nil {
				o.OnConfirm()
			}
		} else {
			c.After(remaining)
		}
	}

	done := confirmed != nil && *confirmed
	shown, icon := label, o.Icon
	if done {
		shown, icon = o.ConfirmedLabel, icons.Check()
		if shown == "" {
			shown = componentText(c, "holdConfirmed", nil)
		}
		b.Disabled(true)
	}
	b.Label(shown).Description(componentText(c, "holdHint", map[string]any{"seconds": duration.Seconds()}))
	buttonContent(c, b, shown, ButtonOptions{Style: style, Icon: icon})
	if !g.start.IsZero() {
		holdButtonFill(c, b, g.start, duration, style)
	}
	begin := func(ev ui.InputEvent, pointer bool) {
		if g.blocked || done || style.Disabled || style.Busy || !g.start.IsZero() {
			return
		}
		g.start, g.duration, g.pointer, g.key = ev.Time, duration, pointer, ev.Key
	}
	b.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 {
				begin(ev, true)
			}
		case ui.InputPointerUp:
			if g.pointer && ev.Button == 0 {
				g.cancel()
			}
		}
	})
	b.HandleInput(func(ev ui.InputEvent) bool {
		switch ev.Kind {
		case ui.InputKeyDown:
			if ev.Key == ui.KeyEscape {
				g.cancel()
				g.blocked = true
				return true
			}
			if ev.Mods == 0 && (ev.Key == ui.KeySpace || ev.Key == ui.KeyEnter) {
				if !ev.Repeat {
					begin(ev, false)
				}
				return true
			}
		case ui.InputKeyUp:
			if ev.Key == g.key {
				g.cancel()
				return true
			}
		}
		return false
	})
	return b
}

// Paint schedules redraws, with only one view wake-up at the hold deadline.
func holdButtonFill(c *ui.Context, b ui.Element, start time.Time, duration time.Duration, style ButtonStyle) {
	color := c.Theme().Focus.Alpha(.18)
	if style.Variant == Danger {
		color = c.Theme().Danger.Alpha(.20)
	} else if style.Variant == Primary {
		color = c.Theme().AccentText.Alpha(.18)
	}
	radius := c.Theme().Radius
	b.Draw(func(p *ui.Painter, bounds ui.Rect) {
		fraction := min(max(float32(p.Now().Sub(start))/float32(duration), 0), 1)
		p.Clip(bounds, radius, func() {
			fill := bounds
			fill.W *= fraction
			p.Fill(fill, color, 0)
		})
		if fraction < 1 {
			p.AnimationFrameRate(30)
		}
	})
}
