package surface

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

var passiveOverlayStyle = s.Of(s.Position(s.Absolute), s.Insets(0), s.ZIndex(10))

func bindAction(el ui.Element, action func()) {
	guard := mount.GuardRelease(el, nil)
	// A secondary press can transfer capture without canceling the
	// previous press. A focus move alone must not invalidate the click.
	c := ui.Current()
	var primary, transferred bool
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			primary, transferred = ev.Button == 0, false
		case ui.PointerRelease:
			transferred = ev.Button == 0 && !primary
			primary = false
			if transferred {
				c.Post(func() { transferred = false })
			}
		case ui.PointerCancel:
			primary, transferred = false, false
		}
	})
	el.OnKey(func(ui.KeyEvent) bool { transferred = false; return false })
	el.OnClick(func() {
		if !guard.ConsumeBlocked() && !transferred {
			action()
		}
	})
}

type surfaceText struct {
	read    func() string
	dynamic bool
	initial string
}

func textSource(value string, fn func() string) surfaceText {
	read, dynamic, initial := readers.InitialString(value, fn)
	return surfaceText{read, dynamic, initial}
}

func (t surfaceText) text() ui.Element {
	if t.dynamic {
		return ui.Text(t.read)
	}
	return ui.Text(t.initial)
}

func (t surfaceText) optional(style s.Attr) {
	if t.dynamic {
		ui.Show(func() bool { return t.read() != "" }, func() { ui.Text(t.read).Style(style) })
	} else if t.initial != "" {
		ui.Text(t.initial).Style(style)
	}
}

func (t surfaceText) label(el ui.Element) {
	if t.dynamic {
		el.Label(t.read)
	} else {
		el.Label(t.initial)
	}
}

func namePanel(panel ui.Element, title, desc surfaceText) {
	title.label(panel)
	if desc.dynamic {
		panel.Description(desc.read)
	} else if desc.initial != "" {
		panel.Description(desc.initial)
	}
}

type combinedDisabledReader struct {
	readSync func() bool
	probe    *paintutil.HostProbe
}

// Get reads the combined disabled state and tracks dependencies.
func (r combinedDisabledReader) Get() bool {
	syncDis := r.readSync != nil && r.readSync()
	r.probe.Get()
	return syncDis || r.probe.IsDisabledSync()
}

// Peek reads the combined disabled state without subscribing.
func (r combinedDisabledReader) Peek() bool {
	syncDis := r.readSync != nil && ui.Untrack(r.readSync)
	probeDis := r.probe.IsDisabledSync()
	return syncDis || probeDis
}
