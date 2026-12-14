package codechrome

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// PanelOptions configures shared native find, go-to-line, and completion panel
// dispatch for a mounted editor.State.
type PanelOptions struct {
	// HostWidth optionally caps overlay find-bar width to the host frame width.
	HostWidth ui.Reader[float32]
	// Generation optionally returns the current document/host generation or zero
	// while panel actions should be suppressed.
	Generation func() uint64
	// OverlayFind mounts the default find bar as a top-end overlay instead of an
	// inline panel.
	OverlayFind bool
	// RenderFind optionally replaces the default find-bar renderer.
	RenderFind func(ui.Element, *editor.FindBar)
	// RenderGoToLine optionally replaces the default go-to-line renderer.
	RenderGoToLine func(ui.Element, *editor.GoToLineBar)
	// RenderCompletions optionally replaces the default completion menu renderer.
	RenderCompletions func(ui.Element, *editor.CompletionMenu)
	// CloseCompletionsWhen optionally returns true to dismiss an open completion
	// popup on input events (for example while disabled or read-only).
	CloseCompletionsWhen func(ui.InputEvent) bool
}

// PanelDispatcher manages native editor panel hooks and panel key masking for
// a single mounted editor.State without reflection or stacked closures.
type PanelDispatcher struct {
	st         *editor.State
	findSig    *ui.Signal[*editor.FindBar]
	lineSig    *ui.Signal[*editor.GoToLineBar]
	findOpen   *ui.Memo[bool]
	replacing  *ui.Memo[bool]
	goLineOpen *ui.Memo[bool]

	hostFind        func(ui.Element, *editor.FindBar)
	hostLine        func(ui.Element, *editor.GoToLineBar)
	hostCompletions func(ui.Element, *editor.CompletionMenu)

	restoreBindings func()
	released        bool
}

// UI-thread registry of mounted PanelDispatchers keyed by *editor.State.
var mountedEditorDispatchers = map[*editor.State]*PanelDispatcher{}

// MountEditorPanels attaches a single bounded PanelDispatcher to st and masks
// st.Bindings while focus resides inside a child panel of input. While mounted,
// the dispatcher holds exclusive ownership of st.RenderFindBar,
// st.RenderGoToLine, and st.RenderCompletions (callers should not overwrite
// those fields externally while mounted). Repeated mounts on the same st retire
// the prior dispatcher first so host callbacks never stack and the exact
// pre-mount hooks are restored cleanly on Release or cleanup.
func MountEditorPanels(st *editor.State, input ui.Element, o PanelOptions) *PanelDispatcher {
	d := &PanelDispatcher{
		st:      st,
		findSig: ui.NewSignal[*editor.FindBar](nil).OwnedWrite(),
		lineSig: ui.NewSignal[*editor.GoToLineBar](nil).OwnedWrite(),
	}
	d.findOpen = ui.NewMemo(func() bool { return d.findSig.Get() != nil })
	d.replacing = ui.NewMemo(func() bool {
		f := d.findSig.Get()
		return f != nil && f.Replacing().Get()
	})
	d.goLineOpen = ui.NewMemo(func() bool { return d.lineSig.Get() != nil })
	if st == nil {
		d.released = true
		return d
	}

	if old := mountedEditorDispatchers[st]; old != nil {
		old.Release()
	}
	mountedEditorDispatchers[st] = d
	d.hostFind = st.RenderFindBar
	d.hostLine = st.RenderGoToLine
	d.hostCompletions = st.RenderCompletions

	panels := PanelRenderer{Generation: o.Generation}

	st.RenderFindBar = func(bar ui.Element, f *editor.FindBar) {
		if !d.released {
			d.findSig.Set(f)
			ui.OnCleanup(func() {
				if d.findSig.Peek() == f {
					d.findSig.Set(nil)
				}
			})
		}
		if d.hostFind != nil {
			d.hostFind(bar, f)
			return
		}
		if o.RenderFind != nil {
			o.RenderFind(bar, f)
			return
		}
		if o.OverlayFind {
			panels.OverlayFindBar(bar, f, o.HostWidth)
			return
		}
		FindBar(bar, f)
	}

	st.RenderGoToLine = func(bar ui.Element, g *editor.GoToLineBar) {
		if !d.released {
			d.lineSig.Set(g)
			ui.OnCleanup(func() {
				if d.lineSig.Peek() == g {
					d.lineSig.Set(nil)
				}
			})
		}
		if d.hostLine != nil {
			d.hostLine(bar, g)
			return
		}
		if o.RenderGoToLine != nil {
			o.RenderGoToLine(bar, g)
			return
		}
		panels.GoToLine(bar, g)
	}

	st.RenderCompletions = func(panel ui.Element, m *editor.CompletionMenu) {
		if o.CloseCompletionsWhen != nil && panel.Valid() {
			closeWhen := o.CloseCompletionsWhen
			panel.ObserveInput(func(ev ui.InputEvent) {
				if closeWhen(ev) {
					m.Close()
				}
			})
		}
		if d.hostCompletions != nil {
			d.hostCompletions(panel, m)
			return
		}
		if o.RenderCompletions != nil {
			o.RenderCompletions(panel, m)
			return
		}
		editor.DefaultCompletions(panel, m)
	}

	if input.Valid() {
		bindEditorPanelKeyMask(d, st, input)
	}

	ui.OnCleanup(func() {
		d.Release()
	})
	return d
}

// bindEditorPanelKeyMask prevents unclaimed panel keys from editing the editor
// buffer while focus is inside a panel descendant of input, while preserving
// any host keymap replaced while the panel held focus.
func bindEditorPanelKeyMask(d *PanelDispatcher, st *editor.State, input ui.Element) {
	mask := make([]editor.Binding, 1)
	masked := func() bool { return len(st.Bindings) == 1 && &st.Bindings[0] == &mask[0] }
	restore := func() {
		if d.restoreBindings != nil {
			d.restoreBindings()
			d.restoreBindings = nil
		}
	}
	input.OnKey(func(k ui.KeyEvent) bool {
		if d.released || input.Focused() {
			restore()
			return false
		}
		if !masked() {
			host := st.Bindings
			st.Bindings = mask
			d.restoreBindings = func() {
				if masked() {
					st.Bindings = host
				}
			}
		}
		mask[0] = editor.Binding{Key: k.Key, Mods: k.Mods, Command: editor.NoCommand}
		return false
	})
	ui.Watch(func() bool { return input.FocusWithin() && !input.Focused() }, func(inside, _ bool) {
		if !inside {
			restore()
		}
	})
}

// FindOpen reports reactively whether the native find panel is mounted.
func (d *PanelDispatcher) FindOpen() ui.Reader[bool] {
	if d == nil || d.findOpen == nil {
		return staticBoolReader(false)
	}
	return d.findOpen
}

// Replacing reports reactively whether the native find panel has replacement
// controls expanded.
func (d *PanelDispatcher) Replacing() ui.Reader[bool] {
	if d == nil || d.replacing == nil {
		return staticBoolReader(false)
	}
	return d.replacing
}

// GoToLineOpen reports reactively whether the native go-to-line panel is mounted.
func (d *PanelDispatcher) GoToLineOpen() ui.Reader[bool] {
	if d == nil || d.goLineOpen == nil {
		return staticBoolReader(false)
	}
	return d.goLineOpen
}

// CloseAll closes any active find or go-to-line panels managed by d.
func (d *PanelDispatcher) CloseAll() {
	if d == nil {
		return
	}
	if f := d.findSig.Peek(); f != nil {
		f.Close()
	}
	if g := d.lineSig.Peek(); g != nil {
		g.Close()
	}
}

// Toggle toggles cmd (editor.Find, editor.FindReplace, or editor.GoToLine),
// closing any conflicting open panel first.
func (d *PanelDispatcher) Toggle(cmd editor.Command) {
	if d == nil || d.st == nil || d.released {
		return
	}
	if f := d.findSig.Peek(); f != nil {
		if cmd == editor.Find || (cmd == editor.FindReplace && f.Replacing().Peek()) {
			f.Close()
			return
		}
		if cmd == editor.GoToLine {
			f.Close()
		}
	}
	if g := d.lineSig.Peek(); g != nil {
		g.Close()
		if cmd == editor.GoToLine {
			return
		}
	}
	d.st.Run(cmd)
}

// Release restores the exact pre-mount st.RenderFindBar, st.RenderGoToLine,
// and st.RenderCompletions hooks and key bindings if d is still the active
// dispatcher for its editor.State.
func (d *PanelDispatcher) Release() {
	if d == nil || d.released {
		return
	}
	d.released = true
	if d.restoreBindings != nil {
		d.restoreBindings()
		d.restoreBindings = nil
	}
	d.findSig.Set(nil)
	d.lineSig.Set(nil)
	if d.st != nil && mountedEditorDispatchers[d.st] == d {
		delete(mountedEditorDispatchers, d.st)
		d.st.RenderFindBar = d.hostFind
		d.st.RenderGoToLine = d.hostLine
		d.st.RenderCompletions = d.hostCompletions
	}
}
