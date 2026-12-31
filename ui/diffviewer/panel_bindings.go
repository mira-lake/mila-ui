package diffviewer

import (
	"runtime"
	"slices"
	"sync"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/diffviewercore"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

type panelRenderers struct {
	find       func(ui.Element, *editor.FindBar)
	line       func(ui.Element, *editor.GoToLineBar)
	separator  func(ui.Element, *editor.DiffSeparator)
	annotation func(editor.DiffAnnotation)
	actions    func(ui.Element, editor.DiffLineAction)
}

// A source may also be mounted in a full viewer. Unwrap only the hooks
// still owned by that viewer, leaving later host replacements intact.
func hostRenderers(d *editor.DiffState) panelRenderers {
	r := panelRenderers{d.RenderFindBar, d.RenderGoToLine, d.RenderSeparator, d.RenderAnnotation, d.RenderLineActions}
	if v := mountedViewer(d); v != nil {
		p := &v.panels
		if codechrome.SameFunc(r.find, p.installed.find) {
			r.find = p.host.find
		}
		if codechrome.SameFunc(r.line, p.installed.line) {
			r.line = p.host.line
		}
		if codechrome.SameFunc(r.separator, p.installed.separator) {
			r.separator = p.host.separator
		}
		if codechrome.SameFunc(r.annotation, p.installed.annotation) {
			r.annotation = p.host.annotation
		}
		if codechrome.SameFunc(r.actions, p.installed.actions) {
			r.actions = p.host.actions
		}
	}
	return r
}

// Each side has its own native panel. Keep only mounted parts, including
// while their default controls are suspended out of view.
type panels struct {
	host, installed panelRenderers
	find            *ui.Signal[[]*editor.FindBar]
	findFrom        editor.DiffSide
	line            *ui.Signal[[]*editor.GoToLineBar]
	blocked         *ui.Signal[bool]
	epoch           *ui.Signal[uint64]
	findInset       *ui.Signal[float32]
	stripID         uint64
	independent     ui.Element
	resetScope      bool
	separators      map[*editor.DiffSeparator]ui.Element
	placedOrigin    float64
	jump            *lineJump
	afterExpansion  func()
	editAnchor      editAnchor
}

func (p *panels) init() {
	p.find = ui.NewSignalFunc[[]*editor.FindBar](nil, nil).OwnedWrite()
	p.line = ui.NewSignalFunc[[]*editor.GoToLineBar](nil, nil).OwnedWrite()
	p.blocked = ui.NewSignal(false)
	p.epoch = ui.NewSignal(uint64(0))
	p.findInset = ui.NewSignal(float32(0)).OwnedWrite()
}

// BarOpen can include a detached side after changing layouts.
func (p *panels) open() bool {
	return len(p.find.Peek())+len(p.line.Peek()) != 0
}

// Only a docked find strip reserves space above the editor content.
func (p *panels) floating() bool {
	return len(p.line.Get()) > 0 || len(p.find.Get()) > 0 && p.findInset.Get() == 0
}

func register[T comparable](list *ui.Signal[[]T], item T) {
	list.Set(append(slices.Clone(list.Peek()), item))
	ui.OnCleanup(func() {
		cur := list.Peek()
		out := make([]T, 0, len(cur))
		for _, existing := range cur {
			if existing != item {
				out = append(out, existing)
			}
		}
		list.Set(out)
	})
}

// A split search belongs to the new editor even when it was opened
// from the old pane. Only a current new match overrides that origin.
func (v *viewer) closeFind(f *editor.FindBar) {
	d := v.d
	if d.Layout != editor.DiffSplit || v.panels.findFrom == editor.DiffNew || v.newMatch(f, true) {
		f.Close()
		// Visiting the old pane can scroll the returning insertion point
		// off screen without moving it.
		if d.Editable && !d.FitContent {
			y := d.LineTop(editor.DiffNew, d.CursorPos().Line)
			if y < d.ScrollY() || y >= d.ScrollY()+d.ViewportHeight() {
				v.showLine(y)
			}
		}
		return
	}
	// The native API cannot refocus the old pane once a manual click
	// has activated the new one. Do not leave an unrelated edit armed.
	dismiss := func() {
		f.Close()
		v.stage.Focus(ui.FocusOptions{PreventScroll: true})
	}
	before := len(v.panels.line.Peek())
	if d.ActiveSide() != editor.DiffOld || !d.Run(editor.Cancel) {
		dismiss()
		return
	}
	if !d.BarOpen() {
		return
	}
	// The old pane cancels its own line bar before its mirrored finder.
	// Let native panels unmount before checking which bar consumed Cancel.
	v.c.Post(func() {
		if !v.live() || d.ActiveSide() != editor.DiffOld || !slices.Contains(v.panels.find.Peek(), f) {
			return
		}
		if len(v.panels.line.Peek()) < before && d.Run(editor.Cancel) {
			return
		}
		dismiss()
	})
}

func (v *viewer) togglePanel(cmd editor.Command) {
	find, line := v.panels.find.Peek(), v.panels.line.Peek()
	for _, f := range find {
		v.closeFind(f)
	}
	if cmd == editor.Find && len(find) != 0 {
		return
	}
	for _, g := range line {
		g.Close()
	}
	if cmd == editor.Find || len(line) == 0 {
		v.d.Run(cmd)
	}
}

// The detached viewport must not keep the comparison or its buffers alive.
type viewerMount struct {
	active     *viewer
	old, new   weak.Pointer[editor.Buffer]
	cleanup    runtime.Cleanup
	layout     editor.DiffLayout
	resetOther bool
	cursor     int
	selection  editor.DiffLineRange
	selected   bool
	scroll     float64
}

// MyGo runs every window's UI on the main thread. Only the cleanup
// callback runs concurrently, and it touches the map but no entry fields.
var (
	mountedMu sync.Mutex
	mounted   = make(map[weak.Pointer[editor.DiffState]]*viewerMount)
)

func mountedViewer(d *editor.DiffState) *viewer {
	mountedMu.Lock()
	defer mountedMu.Unlock()
	if m := mounted[weak.Make(d)]; m != nil {
		return m.active
	}
	return nil
}

func forgetMount(key weak.Pointer[editor.DiffState]) {
	mountedMu.Lock()
	delete(mounted, key)
	mountedMu.Unlock()
}

func (v *viewer) claim() *viewerMount {
	d := v.d
	key := weak.Make(d)
	mountedMu.Lock()
	m := mounted[key]
	retained := m != nil
	if !retained {
		m = &viewerMount{}
		mounted[key] = m
	}
	mountedMu.Unlock()
	if retained {
		m.cleanup.Stop()
		if m.old != weak.Make(d.Old) || m.new != weak.Make(d.New) {
			// A native view may have already selected or scrolled the
			// replacement comparison while this viewer was detached.
			if r, ok := d.SelectedLines(); ok && m.selected && r == m.selection {
				d.SetSelectedLines(editor.DiffLineRange{}, false)
			}
			if y := d.ScrollY(); y != 0 && y == m.scroll && d.Cursor() == m.cursor {
				d.SetScrollY(0)
			}
			v.resetOther = true
			v.panels.resetScope = m.new != weak.Make(d.New)
		} else {
			v.resetOther = m.resetOther
			if d.Layout != m.layout {
				v.enterLayout()
			}
		}
	}
	m.active = v
	v.installed = true
	return m
}

func (v *viewer) detach(m *viewerMount) {
	v.installed = false
	m.active = nil
	key := weak.Make(v.d)
	// The inactive layout may still be scrolled when this one is at the top.
	if v.preview != nil {
		forgetMount(key)
		return
	}
	cfg := v.config.Peek()
	m.old, m.new = weak.Make(cfg.old), weak.Make(cfg.new)
	m.layout, m.resetOther = cfg.layout, v.resetOther
	m.selection, m.selected = v.d.SelectedLines()
	m.scroll, m.cursor = v.d.ScrollY(), v.d.Cursor()
	m.cleanup = runtime.AddCleanup(v.d, forgetMount, key)
}

func (v *viewer) syncFont(themeFont string) {
	if !v.installed {
		return
	}
	if v.d.Font.Family == "" || (v.installedFont != "" && v.d.Font.Family == v.installedFont) {
		v.d.Font.Family = themeFont
		v.installedFont = themeFont
	} else {
		v.installedFont = ""
	}
}

func (v *viewer) install() {
	d := v.d
	if old := mountedViewer(d); old != nil {
		old.release()
	}
	v.panels.host = hostRenderers(d)
	owner := v.claim()
	hostTheme := d.Theme
	installedTheme := hostTheme
	hunk := d.RenderHunkActions
	// A split view builds both bars before it mirrors the search. Let
	// every bar in that batch drop its old scope before the host runs.
	ui.Effect(func() {
		if len(v.panels.find.Get()) != 0 {
			v.panels.resetScope = false
		}
	})
	d.RenderFindBar = func(bar ui.Element, f *editor.FindBar) {
		if v.panels.resetScope {
			f.InSelection().Set(false)
		}
		v.panels.findFrom = d.ActiveSide()
		// Reopening from either document focuses the existing field without
		// mounting a new bar. Clicking the close button keeps the old origin.
		ui.Watch(bar.FocusWithin, func(in, _ bool) {
			if in && v.c.FocusTakesText() {
				v.panels.findFrom = d.ActiveSide()
			}
		})
		register(v.panels.find, f)
		v.independentInput(bar)
		if find := v.panels.host.find; find != nil {
			find(bar, f)
			return
		}
		v.findBar(bar, bar, f)
	}
	d.RenderGoToLine = func(bar ui.Element, g *editor.GoToLineBar) {
		register(v.panels.line, g)
		v.independentInput(bar)
		if line := v.panels.host.line; line != nil {
			line(bar, g)
			return
		}
		renderLineBar(v, bar, g)
	}
	d.RenderSeparator = func(sep ui.Element, ds *editor.DiffSeparator) {
		// The native gutter includes original file coordinates. Headers are
		// virtualized, so keep the largest range seen for these buffers.
		if ds.Header != "" {
			v.patchLine.Set(max(v.patchLine.Peek(), diffviewercore.PatchLastLine(ds.Header)))
		}
		if ds.Lines > 0 {
			if v.panels.separators == nil {
				v.panels.separators = make(map[*editor.DiffSeparator]ui.Element)
			}
			v.panels.separators[ds] = sep
			ui.OnCleanup(func() { delete(v.panels.separators, ds) })
		}
		if render := v.panels.host.separator; render != nil {
			v.independentInput(sep)
			render(sep, ds)
		} else {
			renderSeparator(v, sep, ds)
		}
	}
	if render := v.panels.host.annotation; render != nil {
		d.RenderAnnotation = func(a editor.DiffAnnotation) {
			slot := ui.Box().Style(s.Size(s.Fill))
			v.independentInput(slot)
			slot.Children(func() { render(a) })
		}
	}
	if render := v.panels.host.actions; render != nil {
		d.RenderLineActions = func(bar ui.Element, a editor.DiffLineAction) {
			v.independentInput(bar)
			render(bar, a)
		}
	}
	v.hunk.render = hunk
	d.RenderHunkActions = func(el ui.Element, a *editor.DiffHunkActions) {
		v.observeHunk(el, a)
	}
	v.panels.installed = panelRenderers{d.RenderFindBar, d.RenderGoToLine, d.RenderSeparator, d.RenderAnnotation, d.RenderLineActions}
	installedHunk := d.RenderHunkActions
	v.release = func() {
		if !v.installed {
			return
		}
		r := hostRenderers(d)
		d.RenderFindBar, d.RenderGoToLine, d.RenderSeparator = r.find, r.line, r.separator
		d.RenderAnnotation, d.RenderLineActions = r.annotation, r.actions
		v.detach(owner)
		// Preserve the resolved default for callers that started without a
		// theme. Restore an explicit host palette only while we own the slot.
		if hostTheme != nil && d.Theme == installedTheme {
			d.Theme = hostTheme
		}
		if codechrome.SameFunc(d.RenderHunkActions, installedHunk) {
			d.RenderHunkActions = hunk
		}
		if v.installedFont != "" && d.Font.Family == v.installedFont {
			d.Font.Family = ""
		}
		v.installedFont = ""
	}
	ui.OnCleanup(func() { v.release() })
	ui.Watch(v.app.Get, func(a, prev *appearance) {
		if !v.installed {
			return
		}
		v.syncFont(a.font)
		if d.Theme == installedTheme {
			installedTheme, d.Theme = a.syntax, a.syntax
		}
		if prev != nil {
			d.Refresh()
		}
	})
}

func renderLineBar(v *viewer, bar ui.Element, g *editor.GoToLineBar) {
	v.panel(bar, "codeEditorGoToLine", func() {
		codechrome.PanelRenderer{}.GoToLineWithReveal(bar, g, func(target editor.Pos) {
			v.revealLine(target, false)
		})
	})
}

func (v *viewer) panelLineHeight() float32 {
	return codechrome.LineHeight(v.d.Font, v.d.LineHeight, v.c.Scale().Peek()*ui.Untrack(v.c.Zoom))
}

func (v *viewer) panel(bar ui.Element, key string, build func()) {
	bar.Role(ui.RoleToolbar).Label(label(key))
	ui.Show(func() bool { return !v.panels.blocked.Get() }, func() {
		ui.DynamicOn(v.panels.epoch.Get, func(uint64) { build() })
	})
}

// Panels and annotations share the native input subtree but own their
// compositions. Focus can leave and return between presented frames.
func (v *viewer) independentInput(slot ui.Element) {
	slot.OnFocusLeave(func() { v.composing = false })
	mount.ObserveInput(slot, func(ev ui.InputEvent) {
		if ev.Kind == ui.InputCompose {
			v.composing = false
		}
	})
	ui.Watch(slot.FocusWithin, func(in, _ bool) {
		if in {
			v.panels.independent = slot
			v.composing = false
		}
	})
}

// The divider and the other pane can take focus without leaving the view.
func (v *viewer) checkComposition() {
	if !v.composing {
		return
	}
	d := v.d
	editable := d.Editable
	if v.composeSide == editor.DiffOld {
		editable = d.Layout == editor.DiffSplit && d.EditableOriginal
	}
	if !editable || d.ActiveSide() != v.composeSide || !v.c.FocusTakesText() {
		v.composing = false
	}
}

func (v *viewer) bindPanels(input ui.Element, size ui.Reader[ui.Size]) {
	p := &v.panels
	input.Style(s.PaddingTop(p.findInset))
	ui.AfterFrame(func() {
		if !input.Valid() || !v.installed {
			return
		}
		if v.o.ShowScopeContext {
			v.scope.BeginFrame()
		}
		if len(p.separators) != 0 {
			// Record the translation of the presented layout. A pending
			// preview or scroll can move the model before the next one.
			r := input.LayoutBounds()
			p.placedOrigin = float64(r.Y+r.H) - v.d.ViewportHeight() - v.d.ScrollY()
		}
		if p.afterExpansion != nil {
			restore := p.afterExpansion
			p.afterExpansion = nil
			restore()
		}
		if p.jump != nil {
			v.finishJump()
		}
		v.checkComposition()
		v.keepEditLine(false)
	})
	// File notes may keep the stage visible after the input scrolls away.
	avail := overlay.TrackAvailability(input, v.dis.eff, nil)

	var down, space, pending bool
	ui.Watch(func() bool {
		a := avail.Get()
		return size.Get().Width > 0 || a.Hidden || a.Inactive || a.IgnoreInput || (!a.InView && !a.BeforeLayout)
	}, func(blocked, _ bool) { p.blocked.Set(blocked) })
	ui.Watch(p.blocked.Get, func(next, prev bool) {
		if next {
			p.jump = nil
		} else if prev {
			v.d.Refresh()
		}
	})
	ui.Watch(v.config.Get, func(next, prev *viewConfig) {
		if prev != nil && prev.old != nil && (down || space) {
			down, space = false, false
			p.epoch.Set(p.epoch.Peek() + 1)
		}
	})
	ui.OnCleanup(func() { v.composing = false })
	input.OnFocusLeave(func() { v.composing = false })
	input.OnPointerMove(func(_, _ float32) {
		if cursor := v.d.Cursor(); cursor != v.hunk.pointerCursor {
			v.hunk.pointerCursor = cursor
			v.syncBar()
		}
	})
	mount.ObserveInput(input, func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputCompose:
			v.composeSide = v.d.ActiveSide()
			v.composing = ev.Text != ""
			v.checkComposition()
		case ui.InputText:
			v.composing = false
		case ui.InputPointerUp, ui.InputKeyUp:
			// A press can focus the divider or old pane and the next
			// press can return to the editor before the next frame.
			v.checkComposition()
		}
		if len(p.line.Peek())+len(p.find.Peek()) == 0 {
			down, space = false, false
			return
		}
		switch ev.Kind {
		case ui.InputPointerDown:
			down = ev.Button == 0
		case ui.InputPointerUp:
			down = false
		case ui.InputKeyDown:
			if ev.Key == ui.KeySpace && !ev.Repeat {
				space = !v.c.FocusTakesText()
			}
		case ui.InputKeyUp:
			if ev.Key == ui.KeySpace {
				space = false
			}
		case ui.InputText:
			if !pending {
				pending = true
				v.c.Post(func() {
					pending = false
					if input.Valid() {
						ui.Flush()
					}
				})
			}
		}
	})
}
