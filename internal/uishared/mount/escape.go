package mount

import "github.com/egoist/mygo/ui"

// RepeatEscape keeps a held dismissal from reaching the next open panel.
func RepeatEscape(k ui.KeyEvent) bool {
	return k.Repeat && k.Mods == 0 && k.Key == ui.KeyEscape
}

// EscapePress follows a dismissal back to a persistent field or trigger.
// The first event of the next press belongs to the host unless taken again.
type EscapePress struct{ taken bool }

func (p *EscapePress) Take() { p.taken = true }

func (p *EscapePress) Bind(target ui.Element) {
	target.OnKey(func(k ui.KeyEvent) bool { return p.Handle(k) })
}

// Handle allows a host-owned target to unregister the handler when the control unmounts.
func (p *EscapePress) Handle(k ui.KeyEvent) bool {
	if k.Key == ui.KeyEscape && k.Mods == 0 && !k.Repeat {
		p.taken = false
	}
	return p.taken && RepeatEscape(k)
}

// Trigger handles popovers that can leave focus on their own button.
func (p *EscapePress) Trigger(target ui.Element, open func() bool) {
	target.OnKey(func(k ui.KeyEvent) bool {
		if k.Key == ui.KeyEscape && k.Mods == 0 && open() {
			p.Take()
			return k.Repeat
		}
		return p.Handle(k)
	})
}

// Panel lets native menus handle the first Escape in their usual layer order.
func (p *EscapePress) Panel(panel ui.Element) {
	panel.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 || k.Key != ui.KeyEscape {
			return false
		}
		p.Take()
		return k.Repeat
	})
}
