package codeeditor

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// A dynamic mount can take over a State before the old mount cleans up.
// Retire our hooks first so they never wrap each other or retain old panels.
// Like editor.State, this registry belongs to the UI thread.
var mounted = make(map[*editor.State]*view)

// An existing view cannot subscribe to a peer that mounts later.
// Only a composing peer joining or leaving affects the shared save gate.
var peerMarks ui.Signal[struct{}]

func (v *view) clearMarkSnapshot() {
	v.beforeBuffer = nil
	v.beforeMark = editor.Snapshot{}
}

// The native finder keeps its selection flag even while the bar is closed.
func (v *view) resetFindScope() {
	if v.resetScope && v.find != nil {
		v.find.InSelection().Set(false)
		v.resetScope = false
	}
}

type findDock struct {
	inset, row float32
}

func (v *view) installRenderers(frame ui.Element, dock *ui.Signal[findDock]) {
	st := v.st
	if old := mounted[st]; old != nil {
		old.release()
	} else {
		// A live takeover keeps its input session. Only a detached client
		// can leave an orphaned mark mapped through a reload.
		codechrome.ReleaseDetachedMark(st)
	}
	mounted[st] = v
	size := frame.Size()
	width := ui.NewMemo(func() float32 { return size.Get().Width })
	// A late IME commit follows focus on some platforms. Do not transfer
	// a composing panel field to an input in another document.
	track := func(field *ui.TextInputElement) {
		clear := func() {
			if v.panelMark == field {
				v.panelMark = nil
			}
		}
		ui.OnCleanup(clear)
		readers.WatchBool(field.Composing, func(active, _ bool) {
			if active {
				v.panelMark = field
			} else {
				clear()
			}
		})
	}
	panels := codechrome.PanelRenderer{TrackField: track, Generation: func() uint64 {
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
		v.find = f
		v.resetFindScope()
		v.refreshTools()
		ui.OnCleanup(func() {
			if v.find == f {
				v.find = nil
				v.refreshTools()
			}
		})
		if find != nil {
			find(bar, f)
			return
		}
		// Permission changes leave the query and its edit history intact.
		var (
			lastBuf    *editor.Buffer
			keyGen     uint64
			query      *ui.TextInputElement
			restore    bool
			start, end int
		)
		ui.OnCleanup(func() { lastBuf = nil })
		mount.KeyedUint64(func() uint64 {
			buf := v.source().buffer
			if buf != lastBuf {
				restore = v.panelMark == nil && query != nil && query.Valid() && ui.Untrack(bar.FocusWithin)
				if restore {
					start, end = query.TextSelection()
				}
				lastBuf = buf
				keyGen++
			}
			return keyGen
		}, func(uint64) {
			var panel ui.Element
			query, panel = panels.EditorFindBar(bar, f, width, func() { v.findRequested = true })
			if restore {
				query.SetTextSelection(start, end)
				v.restoreLostFocus(query.Element)
			}
			v.revealFindMatch(bar, panel, f, dock)
		})
	}
	st.RenderGoToLine = func(bar ui.Element, g *editor.GoToLineBar) {
		v.line = g
		v.refreshTools()
		ui.OnCleanup(func() {
			if v.line == g {
				v.line = nil
				v.refreshTools()
			}
		})
		if line != nil {
			line(bar, g)
			return
		}
		panels.GoToLine(bar, g)
	}
	st.RenderCompletions = func(panel ui.Element, m *editor.CompletionMenu) {
		// A completion queued before mounting can build with the native
		// editor, before its availability gate exists.
		if v.gate == nil {
			m.Close()
			return
		}
		// The popup is outside the editor's disabled and input ancestry.
		v.completion = m
		v.requested = source{owner{st.Buffer, v.revisionPeek()}, st.Buffer.Version()}
		ui.OnCleanup(func() {
			if v.completion == m {
				v.completion = nil
				v.requested = source{}
			}
		})
		ui.Watch(func() bool {
			return v.source() != v.requested || v.readOnly() || !v.gate.Get().CanAct()
		}, func(expired, _ bool) {
			if expired && v.completion == m {
				v.closeCompletion()
			}
		})
		mount.ObserveInput(panel, func(ev ui.InputEvent) {
			if v.completion == m && (ev.Kind == ui.InputPointerDown && ev.Button != 0 || !v.completionValid()) {
				v.closeCompletion()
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
		v.clearMarkSnapshot()
		if ui.Untrack(st.Composing) {
			peerMarks.OwnedWrite().Notify()
		}
		v.restorePanelKeys()
		v.input = ui.Element{}
		v.disabledNow = nil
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
func (v *view) revealFindMatch(bar, surface ui.Element, f *editor.FindBar, dock *ui.Signal[findDock]) {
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
	// A release outside the editor still ends a press. Touch clears hover
	// on release, so keep the cause of this frame separate from hover.
	var pressed, pointer, inside bool
	hover := func(in bool) {
		inside = in
		if !in {
			v.findScroll = -1
			v.input.Relayout()
		}
	}
	surface.OnHover(hover)
	window := v.c.Root()
	mount.ObserveInput(window, func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			pressed = true
		case ui.InputPointerUp:
			pressed = false
			x, y := window.LocalToWindow(ev.X, ev.Y)
			pointer = surface.Bounds().Contains(ui.Point{X: x, Y: y})
			hover(pointer)
		}
	})
	ui.AfterFrame(func() {
		if mounted[v.st] != v || !bar.Valid() || !v.input.Valid() {
			return
		}
		requested, clicked := v.findRequested, pointer
		v.findRequested, pointer = false, false
		if v.st.FitContent {
			reset()
			last = placement{}
			return
		}
		view, panel := v.input.LayoutBounds(), bar.LayoutBounds()
		panel.X -= view.X
		panel.Y -= view.Y
		space := dock.Peek()
		docked := space.inset > 0
		if docked {
			panel.Y -= float32(v.st.ViewportHeight())
		}
		next := placement{panel, view.H, f.Query().Peek(), f.Status().Peek()}
		resized := panel != last.panel || view.H != last.height
		// Keyboard navigation can try the top again. A pointer action
		// must keep the entire row under the pointer.
		if docked && !clicked && (next.query != last.query && !requested || requested && !resized) {
			reset()
			docked = false
			space = findDock{}
		}
		manual := !requested && next == last
		if manual && (pressed || inside || v.findScroll == v.st.ScrollY()) || docked && !resized {
			return
		}
		if !docked && !requested && !manual && !bar.FocusWithin() && !clicked {
			return
		}
		last, v.findScroll = next, v.st.ScrollY()
		sel := v.st.Selection()
		start, ok := v.st.Rect(sel.Start())
		reserve := panel.H + 2*panel.Y
		if !ok || reserve+start.H >= view.H {
			reset()
			return
		}
		if !docked {
			if n, _ := f.Matches(); n == 0 || !matchUnderPanel(v.st, sel, start, panel) {
				return
			}
			// Never undo a user's scroll to reveal a stationary match.
			if y := v.findScroll - float64(reserve-start.Y); y >= 0 && !manual {
				v.st.SetScrollY(y)
				return
			}
			if clicked {
				return
			}
			bar.Style(s.Attach(s.AnchorBottomEnd, s.AnchorTopEnd))
		}
		// A docked panel expands downward. Keep its controls at the same
		// height when the replacement row opens or closes.
		full := reserve + theme.ControlHeightSmall + theme.ControlHeightCompact + 2*theme.SpaceMicro
		if f.CanReplace() && !f.Replacing().Peek() && full+start.H < view.H {
			reserve = full
		}
		changed := space.inset != reserve
		space.inset, space.row = reserve, start.H
		dock.Set(space)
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
	v.root = root
	readers.WatchUint64(v.version.Get, func(_, _ uint64) {
		next := v.current
		if next.owner != v.owner {
			if v.owner.buffer != nil && next.buffer != v.owner.buffer {
				v.resetScope = true
				v.resetFindScope()
			}
			v.owner = next.owner
			v.generation++
			if next.buffer != nil {
				v.syncedVer = next.buffer.Version()
			} else {
				v.syncedVer = 0
			}
		} else {
			v.syncSharedPeers(next.buffer, next.version)
		}
		// Each provisional edit clears redo. If undo restored a previous
		// version, the native client still targets the old marked span.
		// End that mark through its focus hook before the next keystroke.
		if ui.Untrack(v.st.Composing) && next.buffer != nil && next.buffer.CanRedo() {
			v.endComposition(true)
		}
	})
	// Losing focus while a tool is held invalidates the press, even if
	// the input is re-enabled before the next layout.
	root.OnFocusLeave(func() { v.generation++ })
	ui.Watch(v.st.Composing, func(active, _ bool) {
		if active {
			peerMarks.Notify()
		} else {
			if v.beforeBuffer != nil && v.beforeBuffer != v.st.Buffer {
				v.endComposition(false)
			}
			v.clearMarkSnapshot()
		}
	})
	// The first mouse move after a tap enters the editor without a panel leave.
	root.OnHover(func(in bool) {
		if in && v.find != nil {
			v.findScroll = -1
			v.input.Relayout()
		}
	})
	var pending bool
	mount.ObserveInput(root, func(ev ui.InputEvent) {
		if ev.Kind == ui.InputCompose && ev.Text != "" && v.st.Focused() && !v.st.ReadOnly && !v.st.Composing() {
			v.beforeBuffer = v.st.Buffer
			v.beforeMark = v.st.Buffer.Snapshot()
			// Input rejected after observation has no composition end event.
			v.c.Post(func() {
				if !v.st.Composing() {
					v.clearMarkSnapshot()
				}
			})
		}
		if v.completion != nil && !v.completionValid() {
			v.closeCompletion()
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
		if ev.Kind == ui.InputText && (v.line != nil || v.find != nil) {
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
	find := func() bool { v.changed.Get(); return v.find != nil }
	replacing := func() bool { return find() && v.find.Replacing().Get() }
	line := func() bool { v.changed.Get(); return v.line != nil }
	toggle := func(cmd editor.Command) {
		if f := v.find; f != nil {
			if cmd == editor.Find || cmd == editor.FindReplace && f.Replacing().Peek() {
				f.Close()
				return
			}
			if cmd == editor.GoToLine {
				f.Close()
			}
		}
		if g := v.line; g != nil {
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
			if v.find != nil && findKey(st.Bindings, k) {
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

// End the native mark through the focus hook. A host focus-leave handler
// may have moved focus elsewhere.
// After replacing the document, keep the old input session unfocused
// so a late commit cannot be inserted as fresh typing.
func (v *view) endComposition(restoreFocus bool) {
	// Reading the new buffer can clear the native mark before the
	// composition watcher releases the old input session.
	swapped := v.beforeBuffer != nil && v.beforeBuffer != v.st.Buffer
	if (!swapped && !ui.Untrack(v.st.Composing)) || !ui.Untrack(v.input.Focused) {
		return
	}
	if swapped {
		v.clearMarkSnapshot()
	}
	mount.Blur(v.root)
	if restoreFocus && v.available() && !v.c.Root().FocusWithin() && !v.c.FocusTakesText() {
		v.input.Focus(ui.FocusOptions{PreventScroll: true})
	}
}

func (v *view) closeCompletion() {
	if m := v.completion; m != nil {
		v.completion = nil
		v.requested = source{}
		m.Close()
	} else if v.st.Buffer != nil {
		// ShowCompletions queues the menu until the next layout.
		v.st.ShowCompletions(0, nil)
	}
}

func (v *view) completionValid() bool {
	return v.available() && v.requested.owner == v.owner && v.st.Buffer.Version() == v.requested.version && !ui.Untrack(func() bool { return v.readOnly() })
}

func (v *view) bindAvailability(frame ui.Element) {
	v.bindPanelKeys()
	// The native editor does not size the disabled probe. Sample its
	// transform after layout and observe visibility on the outer frame.
	_, check := mount.ObserveHostDisabled(v.input)
	v.disabledNow = check
	disabled := ui.NewSignal(false)
	ui.AfterFrame(func() {
		if mounted[v.st] == v {
			disabled.Set(check())
		}
	})
	v.gate = overlay.TrackAvailability(frame, disabled, nil)
	ui.Watch(func() bool { return v.gate.Get().CanAct() }, func(ok, _ bool) {
		if !ok {
			v.generation++
		}
	})
	ui.Watch(func() bool { return v.gate.Get().Disabled }, func(disabled, _ bool) {
		v.inputDisabled.Set(disabled)
	})
}

func (v *view) available() bool {
	return mounted[v.st] == v && v.gate != nil && v.gate.Peek().CanAct() && v.owner == (owner{v.st.Buffer, v.revisionPeek()}) && !v.disabledNow()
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

// The host may have moved focus while replacing or disabling a control.
func (v *view) restoreLostFocus(target ui.Element) {
	v.c.Post(func() { v.focusIfVacant(target) })
}

func (v *view) focusIfVacant(target ui.Element) {
	if target.Valid() && v.available() && !v.c.Root().FocusWithin() && !v.c.FocusInOverlay() {
		target.Focus(ui.FocusOptions{PreventScroll: true})
	}
}
