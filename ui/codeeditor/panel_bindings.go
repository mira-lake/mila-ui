package codeeditor

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// A dynamic mount can take over a State before the old mount cleans up.
// Retire our hooks first so they never wrap each other or retain old panels.
// Like editor.State, this registry belongs to the UI thread.
var mounted = make(map[*editor.State]*view)

type findDock struct{ inset, row float32 }

func (v *view) installRenderers(frame ui.Element, dock *ui.Signal[findDock]) {
	st := v.st
	if old := mounted[st]; old != nil {
		old.release()
	}
	mounted[st] = v
	size := frame.Size()
	width := ui.NewMemo(func() float32 { return size.Get().Width })
	panels := codechrome.PanelRenderer{Generation: func() uint64 {
		// A release can arrive inside a host update before the owner
		// watcher has advanced the generation.
		ui.Flush()
		if !v.available() {
			return 0
		}
		return v.generation
	}}
	find, line, completions := st.RenderFindBar, st.RenderGoToLine, st.RenderCompletions
	st.RenderFindBar = func(bar ui.Element, f *editor.FindBar) {
		v.find.Set(f)
		ui.OnCleanup(func() {
			if v.find.Peek() == f {
				v.find.Set(nil)
			}
		})
		if find != nil {
			find(bar, f)
			return
		}
		// Keep the native fields and their editing history for the same
		// document. Read-only changes alter the available panel fields.
		var (
			lastBuf *editor.Buffer
			lastRO  bool
			hasKey  bool
			keyGen  uint64
		)
		ui.OnCleanup(func() { lastBuf = nil })
		mount.KeyedUint64(func() uint64 {
			buf := v.version.Get().buffer
			ro := v.readOnly()
			if !hasKey || buf != lastBuf || ro != lastRO {
				hasKey = true
				lastBuf = buf
				lastRO = ro
				keyGen++
			}
			return keyGen
		}, func(uint64) {
			panels.EditorFindBar(bar, f, width, func() { v.findRequested = true })
			v.revealFindMatch(bar, f, dock)
		})
	}
	st.RenderGoToLine = func(bar ui.Element, g *editor.GoToLineBar) {
		v.line.Set(g)
		ui.OnCleanup(func() {
			if v.line.Peek() == g {
				v.line.Set(nil)
			}
		})
		if line != nil {
			line(bar, g)
			return
		}
		panels.GoToLine(bar, g)
	}
	st.RenderCompletions = func(panel ui.Element, m *editor.CompletionMenu) {
		// The popup is outside the editor's disabled and input ancestry.
		buffer := st.Buffer
		panel.ObserveInput(func(ev ui.InputEvent) {
			if !v.available() || buffer != st.Buffer || ui.Untrack(func() bool { return v.readOnly() }) || ev.Kind == ui.InputPointerDown && ev.Button != 0 {
				m.Close()
			}
		})
		if completions != nil {
			completions(panel, m)
			return
		}
		editor.DefaultCompletions(panel, m)
	}
	installedFind, installedLine, installedCompletions := st.RenderFindBar, st.RenderGoToLine, st.RenderCompletions
	v.release = func() {
		if mounted[st] != v {
			return
		}
		delete(mounted, st)
		v.restorePanelKeys()
		v.input = ui.Element{}
		v.disSentinel = ui.Element{}
		// A host can install its own callback or font during this mount.
		if codechrome.SameFunc(st.RenderFindBar, installedFind) {
			st.RenderFindBar = find
		}
		if codechrome.SameFunc(st.RenderGoToLine, installedLine) {
			st.RenderGoToLine = line
		}
		if codechrome.SameFunc(st.RenderCompletions, installedCompletions) {
			st.RenderCompletions = completions
		}
		if v.installedFont != "" && st.Font.Family == v.installedFont {
			st.Font.Family = ""
		}
	}
	ui.OnCleanup(v.release)
}

// Check the selection after native reveal and layout. Manual scrolling and
// pointer activity in a field must not bring a previous match back into view.
func (v *view) revealFindMatch(bar ui.Element, f *editor.FindBar, dock *ui.Signal[findDock]) {
	reset := func() {
		if dock.Peek().inset > 0 {
			dock.Set(findDock{})
			bar.Style(s.Attach(s.AnchorTopEnd, s.AnchorTopEnd))
		}
	}
	ui.OnCleanup(func() {
		v.findRequested = false
		reset()
	})
	type placement struct {
		panel         ui.Rect
		height        float32
		query, status string
	}
	var last placement
	ui.AfterFrame(func() {
		if mounted[v.st] != v || !bar.Valid() || !v.input.Valid() {
			return
		}
		requested := v.findRequested
		v.findRequested = false
		if v.st.FitContent {
			reset()
			last = placement{}
			return
		}
		view, panel := v.input.LayoutBounds(), bar.LayoutBounds()
		panel.X -= view.X
		panel.Y -= view.Y
		docked := dock.Peek().inset > 0
		if docked {
			panel.Y -= float32(v.st.ViewportHeight())
		}
		next := placement{panel, view.H, f.Query().Peek(), f.Status().Peek()}
		resized := panel != last.panel || view.H != last.height
		if !requested && next == last || docked && !resized {
			return
		}
		if !docked && !requested && !bar.FocusWithin() {
			return
		}
		last = next
		if !docked {
			if next.query == "" {
				return
			}
			if n, _ := f.Matches(); n == 0 {
				return
			}
		}
		sel := v.st.Selection()
		start, ok := v.st.Rect(sel.Start())
		reserve := panel.H + 2*panel.Y
		if !ok || reserve+start.H >= view.H {
			reset()
			return
		}
		if !docked {
			if !matchUnderPanel(v.st, sel, start, panel) {
				return
			}
			if y := v.st.ScrollY() - float64(reserve-start.Y); y >= 0 {
				v.st.SetScrollY(y)
				return
			}
		}

		// The native bar's parent spans the text viewport. Attaching to its
		// bottom moves the panel together with the inset in the same layout.
		if !docked {
			bar.Style(s.Attach(s.AnchorBottomEnd, s.AnchorTopEnd))
		}
		changed := dock.Peek().inset != reserve
		dock.Set(findDock{reserve, start.H})
		if delta := start.Y + start.H - (view.H - reserve); delta > 0 && (requested || bar.FocusWithin()) {
			if changed {
				// The shorter viewport has new scroll limits after layout.
				last = placement{}
				v.findRequested = true
			} else {
				v.st.SetScrollY(v.st.ScrollY() + float64(delta))
			}
		}
	})
}

// Use only the first selected row. A wrapped row may stop well short of
// the panel, so ask the editor for a text position inside their overlap.
func matchUnderPanel(st *editor.State, sel editor.Selection, start, panel ui.Rect) bool {
	if sel.Empty() || start.Y >= panel.Y+panel.H || start.Y+start.H <= panel.Y {
		return false
	}
	text := st.Buffer.Snapshot()
	stop := min(sel.End(), text.LineEnd(text.LineOf(sel.Start())))
	if stop <= sel.Start() {
		return false
	}
	end, ok := st.Rect(stop)
	if ok && end.Y != start.Y {
		if !start.Intersect(panel).Empty() {
			return true
		}
		off, over := st.OffsetAt(ui.Point{X: panel.X + panel.W/2, Y: start.Y + start.H/2})
		if !over || off <= sel.Start() || off > stop {
			return false
		}
		end, ok = st.Rect(off)
	}
	left, right := min(start.X, end.X), max(start.X, end.X)
	return ok && start.Y == end.Y && right > left && right > panel.X && left < panel.X+panel.W
}

// Buttons check the generation at press and release. A host revision
// invalidates a hold even when the host returns to the original buffer.
func (v *view) bindInput(root ui.Element) {
	var composing *editor.Buffer
	ui.OnCleanup(func() {
		composing = nil
	})
	readers.WatchSnapshot(v.version.Get, func(next, prev *source) {
		if prev == nil || next.owner != prev.owner {
			composing = nil
			v.owner = next.owner
			v.generation++
			if next.buffer != nil {
				v.syncedVer = next.buffer.Version()
			} else {
				v.syncedVer = 0
			}
			return
		}
		if next.version != prev.version {
			v.syncSharedPeers(next.buffer, next.version)
		}
		// Each provisional edit clears redo. If undo restored a previous
		// version, the native client still targets the old marked span.
		// End that mark through its focus hook before the next keystroke.
		if composing != nil && next.buffer == composing && composing.CanRedo() {
			composing = nil
			if v.available() && v.input.Focused() {
				root.IgnoreInput(true)
				root.IgnoreInput(false)
				// A host focus-leave handler may have moved focus elsewhere.
				if v.available() && !v.c.Root().FocusWithin() && !v.c.FocusTakesText() {
					v.input.Focus(ui.FocusOptions{PreventScroll: true})
				}
			}
		}
	})
	var pending bool
	root.OnFocusLeave(func() { composing = nil }).ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputText || ev.Kind == ui.InputCompose {
			composing = nil
			if ev.Kind == ui.InputCompose && ev.Text != "" && v.st.Focused() && !ui.Untrack(func() bool { return v.readOnly() }) {
				composing = v.st.Buffer
			}
		}
		// Menu commands can edit and sync the buffer without notifying
		// State.Version. Publish an actual history step after dispatch.
		if ev.Kind == ui.InputCommand && (ev.Text == "undo" || ev.Text == "redo") && v.st.Focused() {
			buf := v.st.Buffer
			before := buf.Version()
			v.c.Post(func() {
				if v.available() && v.st.Buffer == buf && buf.Version() != before {
					v.st.Refresh()
				}
			})
		}
		if ev.Kind == ui.InputText && (v.line.Peek() != nil || v.find.Peek() != nil) {
			// A commit and Enter can arrive in the same host event. Publish
			// the native text before submit reads the replacement or line.
			if !pending {
				pending = true
				v.c.Post(func() {
					pending = false
					if root.Valid() {
						ui.Flush()
					}
				})
			}
		}
	})
}

func (v *view) panelTools() {
	find := func() bool { return v.find.Get() != nil }
	replacing := func() bool { f := v.find.Get(); return f != nil && f.Replacing().Get() }
	line := func() bool { return v.line.Get() != nil }
	toggle := func(cmd editor.Command) {
		if f := v.find.Peek(); f != nil {
			if cmd == editor.Find || cmd == editor.FindReplace && f.Replacing().Peek() {
				f.Close()
				return
			}
			if cmd == editor.GoToLine {
				f.Close()
			}
		}
		if g := v.line.Peek(); g != nil {
			g.Close()
			if cmd == editor.GoToLine {
				return
			}
		}
		v.st.Run(cmd)
	}
	v.panelButton("codeBlockFind", editor.Find, find, toggle)
	v.panelButton("codeEditorReplace", editor.FindReplace, replacing, toggle)
	v.panelButton("codeEditorGoToLine", editor.GoToLine, line, toggle)
}

func (v *view) restorePanelKeys() {
	if v.restoreBindings != nil {
		v.restoreBindings()
		v.restoreBindings = nil
	}
}

var defaultBindings = editor.DefaultBindings()

// From the document, a single key can reselect the same match without a
// status change. Observe the host's bindings before the platform defaults.
func findKey(bindings []editor.Binding, k ui.KeyEvent) bool {
	for _, list := range [][]editor.Binding{bindings, defaultBindings} {
		for _, b := range list {
			if b.Mods == k.Mods && b.Key == k.Key {
				switch b.Command {
				case editor.Find, editor.FindReplace, editor.FindNext, editor.FindPrevious:
					return b.ThenKey == 0
				}
				return false
			}
		}
	}
	return false
}

// Unclaimed panel keys bubble through the native input. Its handler reads
// Bindings after OnKey, so mask just the incoming key, including any chord
// prefix. The window can still route shortcuts, move focus and activate
// buttons. Preserve a host keymap replaced while a panel has focus.
func (v *view) bindPanelKeys() {
	st := v.st
	mask := make([]editor.Binding, 1)
	masked := func() bool { return len(st.Bindings) == 1 && &st.Bindings[0] == &mask[0] }
	v.input.OnKey(func(k ui.KeyEvent) bool {
		if v.input.Focused() {
			v.restorePanelKeys()
			if v.find.Peek() != nil && findKey(st.Bindings, k) {
				v.findRequested = true
			}
			return false
		}
		if !masked() {
			host := st.Bindings
			st.Bindings = mask
			v.restoreBindings = func() {
				if masked() {
					st.Bindings = host
				}
			}
		}
		mask[0] = editor.Binding{Key: k.Key, Mods: k.Mods, Command: editor.NoCommand}
		return false
	})
	ui.Watch(func() bool { return v.input.FocusWithin() && !v.input.Focused() }, func(inside, _ bool) {
		if !inside {
			v.restorePanelKeys()
		}
	})
}

// The caller can disable the returned native input independently from its
// ancestors. Unidirectionally mirror its effective disabled state onto sibling
// header, toolbar, and status rows, and sample the synchronous probe for
// zero-frame event guards without writing Disabled back onto v.input or root.
func (v *view) bindAvailability(frame ui.Element) {
	v.bindPanelKeys()
	v.disSentinel = paintutil.DisabledProbe(v.input)
	var (
		lastDis      bool
		publishedDis bool
		pending      bool
	)
	flush := func() {
		pending = false
		if mounted[v.st] != v || !v.input.Valid() {
			return
		}
		next := lastDis
		if next != publishedDis {
			publishedDis = next
			v.inputDisabled.Set(next)
		}
	}
	frame.DrawOver(func(p *ui.Painter, _ ui.Rect) {
		if mounted[v.st] != v || !v.input.Valid() {
			return
		}
		dis := p.Disabled() || v.inputDisabledNow()
		if dis && !lastDis {
			v.generation++
		}
		lastDis = dis
		if !pending && dis != publishedDis {
			pending = true
			v.c.Post(flush)
		}
	})
}

func (v *view) inputDisabledNow() bool {
	if !v.input.Valid() {
		return true
	}
	return paintutil.DisabledNow(v.input, v.disSentinel)
}

func (v *view) available() bool {
	if mounted[v.st] != v || !v.input.Valid() || v.hidden.Peek() || v.owner != (owner{v.st.Buffer, v.revisionPeek()}) {
		return false
	}
	return !v.inputDisabledNow()
}

var onSyncSharedPeersScan func(scanned int)

// syncSharedPeers refreshes mounted peer editors in the same context that share
// buf whenever a mutation advances buf.Version(). This keeps peer status bars
// and history buttons current even if layout or text-input queries synced the
// peer before its deferred buffer callback ran.
func (v *view) syncSharedPeers(buf *editor.Buffer, ver uint64) {
	if v.c == nil || buf == nil {
		return
	}
	if v.owner.buffer == buf && v.syncedVer == ver {
		return
	}
	v.syncedVer = ver
	if onSyncSharedPeersScan != nil {
		onSyncSharedPeersScan(len(mounted))
	}
	var peers []*view
	for _, other := range mounted {
		if other == v || other.c != v.c || !other.input.Valid() || other.st.Buffer != buf || (other.owner.buffer == buf && other.syncedVer == ver) {
			continue
		}
		peers = append(peers, other)
	}
	for _, other := range peers {
		if mounted[other.st] != other || !other.input.Valid() || other.st.Buffer != buf || (other.owner.buffer == buf && other.syncedVer == ver) {
			continue
		}
		other.syncedVer = ver
		other.st.Refresh()
	}
}
