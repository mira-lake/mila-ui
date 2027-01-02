package codeeditor

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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

func (v *view) installRenderers(slot ui.Element) {
	st := v.st
	if old := mounted[st]; old != nil {
		old.release()
	} else {
		// A live takeover keeps its input session. Only a detached client
		// can leave an orphaned mark mapped through a reload.
		codechrome.ReleaseDetachedMark(st)
	}
	mounted[st] = v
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
		bar.Hidden(true).AccessHidden(true).IgnoreInput(true).PassThrough(true)
	}
	if find == nil {
		slot.Children(func() {
			mount.Keyed(func() *editor.FindBar { v.changed.Get(); return v.find }, func(f *editor.FindBar) {
				if f == nil {
					return
				}
				// Permission changes leave the query and its edit history intact.
				var (
					query      *ui.TextInputElement
					restore    bool
					start, end int
				)
				mount.Keyed(func() *editor.Buffer {
					restore = v.panelMark == nil && query != nil && query.Valid() && ui.Untrack(slot.FocusWithin)
					if restore {
						start, end = query.TextSelection()
					}
					return v.source().buffer
				}, func(*editor.Buffer) {
					query = panels.DockedFindBar(f, v.o.Controls || !v.o.HideHeader)
					if restore {
						query.SetTextSelection(start, end)
						v.restoreLostFocus(query.Element)
					}
				})
			})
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

// codeViewport shares the height requested on the native input between
// two siblings. The editor still receives pointer positions from its own origin.
type codeViewport struct {
	*view
	slot          ui.Element
	height, inset float32
	lastSelection editor.Selection
}

// ContentSize reports the combined height of the strip and the code.
func (p *codeViewport) ContentSize() (float32, float32) { return 0, p.height }

// Place keeps visible lines anchored as the strip opens, wraps or closes.
func (p *codeViewport) Place(w, _ float32) {
	_, strip := p.slot.MeasureWithin(w, 1e30)
	_, total := p.input.MeasureWithin(w, 1e30)
	p.slot.Place(0, 0, w, strip)
	sel := p.st.Selection()
	row, shown := p.st.Rect(sel.Start())
	body := total
	if !p.st.FitContent {
		body = max(total-strip, row.H)
	}
	oldBody, delta := p.height-p.inset, strip-p.inset
	adjust := p.inset >= 0 && !p.st.FitContent && (delta != 0 || strip > 0 && body != oldBody)
	// FitContent and very short viewports can grow the enclosing frame.
	if body+strip != p.height {
		p.root.Relayout()
	}
	p.height, p.inset = body+strip, strip
	if !adjust {
		p.input.Place(0, strip, w, body)
		return
	}

	// The last laid-out line is an anchor only if a host hasn't already
	// scrolled to a different line since layout.
	first, _ := p.st.VisibleLines()
	before := p.st.ScrollY()
	offset := before - p.st.LineTop(first)
	anchored := offset >= 0 && before < p.st.LineTop(first+1)
	visible := shown && !sel.Empty() && row.Y >= 0
	if visible {
		end, ok := p.st.Rect(sel.End())
		visible = ok && end.Y+end.H <= oldBody
	}
	p.input.Place(0, strip, w, body)

	// Find and GoTo from the host move the selection before layout. Opening
	// the strip seeds its match during layout, without requesting a jump.
	match := p.st.Selection()
	seed := delta > 0 && sel == p.lastSelection && !match.Empty()
	scroll := p.st.ScrollY()
	anchor := p.st.LineTop(first) + offset
	if !anchored || scroll != anchor && !seed {
		return
	}
	target := anchor
	if target > 0 {
		target = max(0, target+float64(delta))
	}
	if seed || visible && match == sel {
		// A match may span wrapped rows. Move only as far as the nearer
		// edge requires, preferring its start if it no longer fits.
		start, startOK := p.st.Rect(match.Start())
		end, endOK := p.st.Rect(match.End())
		top, bottom := scroll+float64(start.Y), scroll+float64(end.Y+end.H)
		if match != sel {
			visible = top >= anchor && bottom <= anchor+float64(oldBody)
		}
		if visible && startOK && endOK {
			target = min(top, max(target, bottom-float64(body)))
		}
	}
	if target != scroll {
		p.st.SetScrollY(target)
	}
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
	if restoreFocus && v.available() && !v.c.Root().FocusWithin() && !v.c.FocusInOverlay() && !v.c.FocusTakesText() {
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

func (v *view) bindAvailability(frame, slot ui.Element) {
	v.bindPanelKeys()
	// The native editor does not size the disabled probe. Sample its
	// transform after layout and observe visibility on the outer frame.
	_, check := mount.ObserveHostDisabled(v.input)
	v.disabledNow = check
	disabled := ui.NewSignal(false)
	syncDisabled := func() {
		if mounted[v.st] == v {
			disabled.Set(check())
		}
	}
	ui.AfterFrame(syncDisabled)
	// A host can disable the input between frames. Its sibling strip must
	// inherit that change before the focused field receives the next event.
	mount.ObserveInput(slot, func(ui.InputEvent) { syncDisabled() })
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
