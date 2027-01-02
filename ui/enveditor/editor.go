package enveditor

import (
	"slices"
	"strconv"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/envcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/inputframe"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options describes a controlled editor. OnChange receives a detached replacement
// list. Publish it synchronously to adopt the edit. Only exact adoption closes an
// import. A nil callback leaves the fields read-only. Environment enables .env
// validation and interchange. Other pairs are unrestricted plaintext.
// Disable the editor using native Element.Disabled on the returned element or an
// ancestor container.
type Options struct {
	// Title is an optional heading displayed in the editor header.
	Title prop.Text
	// Description is optional supporting text displayed below Title.
	Description prop.Text
	// Environment enables .env validation, export copying, and batch import.
	Environment bool
	// ReadOnly makes fields non-editable while preserving copy and selection.
	ReadOnly prop.Bool
	// OnChange receives proposed row lists after edits, additions, removals, or imports.
	OnChange func([]Variable)
}

type editor struct {
	removals mount.RowClicks[string]
	ctx      weak.Pointer[ui.Context]
	Options
	state                        *State
	values                       func() []Variable
	valuesLive                   bool
	tokens                       ui.Reader[*theme.Tokens]
	effDis                       ui.Reader[bool]
	rows                         map[string]*rowState
	order                        *ui.Signal[[]string]
	valid, importing             *ui.Signal[bool]
	pasteText                    *ui.Signal[string]
	importDiag                   importProblem
	importDiagRev                *ui.Signal[int]
	issues                       *ui.Signal[int]
	exportRev                    *ui.Signal[int]
	export                       envcore.ExportCache
	emitSyncedRev                *envcore.Revision
	root, add, paste, pasteInput ui.Element
	hidden                       ui.Reader[bool]
	alive                        bool
}

func (e *editor) locale() string {
	return i18n.ResolveLocaleIn(e.ctx.Value())
}

func (e *editor) text(key string) string {
	return i18n.TextFor(e.locale(), "env"+key, nil)
}

func (e *editor) message(key string) prop.Text {
	return func() string { return e.text(key) }
}

func (e *editor) readOnly() bool {
	return prop.ReadBool(e.ReadOnly) || e.OnChange == nil
}

func (e *editor) readOnlyPeek() bool {
	return readers.PeekBool(e.ReadOnly) || e.OnChange == nil
}

func (e *editor) blocked() bool {
	return e.readOnly() || !e.valid.Get() || e.hidden.Get()
}

func (e *editor) available() bool {
	if !e.alive || e.hidden.Peek() {
		return false
	}
	return readers.IsNil(e.effDis) || !e.effDis.Peek()
}

func (e *editor) writable() bool {
	return e.available() && !e.readOnlyPeek() && e.valid.Peek()
}

func (e *editor) peekValues() []Variable {
	if e.values == nil {
		return nil
	}
	return ui.Untrack(e.values)
}

var full = s.Of(s.Width(s.Fill), s.MinWidth(0))

func (e *editor) dividerAttr() s.Attr {
	return s.Of(full, s.BorderWidth(theme.BorderWidthBase, 0, 0, 0), paintutil.BorderBase(e.tokens))
}

// Editor mounts keyed native fields for values. Pass a live list source (such as
// a signal, memo, or getter) for interactive edits; a static slice keeps only
// its initial snapshot. Publish changes with Set or Notify using unique,
// nonempty Variable IDs. Surviving fields keep selection, composition, and undo.
// Use a separate State per mount; a nil state panics.
func Editor[V ui.ListValue[Variable]](state *State, values V, o Options) ui.Element {
	if state == nil {
		panic("enveditor: Editor requires a non-nil *State")
	}
	list := readers.ListOf[Variable](values)
	return mountEditor(state, list.Getter(), list.Live != nil, o)
}

func mountEditor(state *State, values func() []Variable, valuesLive bool, o Options) ui.Element {
	c := ui.Current()
	root := ui.Column().Style(full)
	tokens := paintutil.ObserveTheme(root)
	root.Style(
		paintutil.CardRadius(tokens),
		paintutil.HairlineBorder(tokens),
		s.Background(func() s.Color { return tokens.Get().Surface.Canvas }),
	)
	e := &editor{
		ctx:           weak.Make(c),
		Options:       o,
		state:         state,
		values:        values,
		valuesLive:    valuesLive,
		tokens:        tokens,
		effDis:        paintutil.EffectiveDisabled(root),
		rows:          make(map[string]*rowState),
		order:         ui.NewSignalFunc([]string(nil), slices.Equal).OwnedWrite(),
		valid:         ui.NewSignal(false).OwnedWrite(),
		importing:     ui.NewSignal(false).OwnedWrite(),
		pasteText:     ui.NewSignal("").OwnedWrite(),
		importDiagRev: ui.NewSignal(0).OwnedWrite(),
		issues:        ui.NewSignal(0).OwnedWrite(),
		exportRev:     ui.NewSignal(0).OwnedWrite(),
		root:          root,
		hidden:        c.WindowHidden(),
		alive:         true,
	}
	if state.active != nil {
		state.active.alive = false
		state.store.Retire()
	}
	state.active = e
	ui.OnCleanup(func() {
		e.alive = false
		e.root = ui.Element{}
		e.add = ui.Element{}
		e.paste = ui.Element{}
		e.pasteInput = ui.Element{}
		for _, r := range e.rows {
			r.field = ui.Element{}
		}
		clear(e.rows)
		if state.active == e {
			state.active = nil
			state.store.Retire()
		}
	})
	root.Children(func() { e.mount() })
	return root
}

func (e *editor) mount() {
	if e.valuesLive {
		readers.WatchFunc(e.values, func(v, _ []Variable) { e.syncFromWatch(v) }, nil)
	} else {
		e.sync(e.peekValues())
	}
	e.header()
	ui.Show(e.valid, func() {
		mount.ForStrings(e.order.Get, func(id string) { e.row(e.rows[id]) })
	}, func() {
		ui.Text(e.message("IDs")).Role(ui.RoleAlert).Style(s.Padding(12, 16), paintutil.DangerText(e.tokens))
	})
	var showImport *ui.Memo[bool]
	if e.Environment {
		readers.WatchString(e.pasteText.Get, func(next, prev string) {
			if next != prev {
				e.clearImportProblem()
			}
		})
		showImport = ui.NewMemo(func() bool {
			return e.importing.Get() && !e.blocked() && !e.effDis.Get()
		})
		ui.Show(showImport, func() { e.importPanel() })
	}
	ui.Row().Style(e.dividerAttr(), s.Wrap(true), s.Gap(8), s.Padding(10, 16)).Children(func() {
		e.add = button.Button(e.message("Add"), button.Options{
			Icon:  icons.Plus,
			Style: button.Style{Variant: button.Neutral, Size: button.Small},
		}).Disabled(func() bool { return e.blocked() })
		e.bindAction(e.add, func() {
			n, at := coreVariablesAt(e.peekValues())
			if next, _, ok := e.state.store.ProposeAdd(n, at); ok {
				e.emit(fromCoreVariables(next))
			}
		})
		if e.Environment {
			e.paste = button.Button(e.message("Paste"), button.Options{
				Icon:  icons.ClipboardPaste,
				Style: button.Style{Variant: button.Quiet, Size: button.Small},
			}).Disabled(func() bool { return e.blocked() }).Expanded(showImport)
			e.bindAction(e.paste, func() {
				if e.importing.Peek() {
					e.closeImport()
					return
				}
				e.importing.Set(e.state.store.ToggleImport())
				ui.Flush()
				if e.writable() && e.pasteInput.Valid() {
					e.pasteInput.Focus()
				}
			})
		}
	})
}

// bindAction guards an internal button against mid-press disable transitions
// and secondary-button releases arriving from another press target.
func (e *editor) bindAction(b ui.Element, fn func()) {
	if !b.Valid() || fn == nil {
		return
	}
	var primaryDown, mixedReject bool
	mount.ObserveRelease(b, func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			primaryDown = ev.Button == 0
			mixedReject = false
		case ui.InputPointerUp:
			if ev.Button == 0 {
				mixedReject = !primaryDown
				primaryDown = false
				if mixedReject {
					if c := e.ctx.Value(); c != nil {
						c.Post(func() {
							if e.alive {
								mixedReject = false
							}
						})
					}
				}
			}
		case ui.InputKeyDown, ui.InputKeyUp:
			primaryDown = false
			mixedReject = false
		}
	})
	mount.BindFocusedClick(b, func() bool {
		if mixedReject {
			mixedReject = false
			return false
		}
		return e.writable()
	}, fn)
}

func newRowState(id string, d *envcore.RowDraft) *rowState {
	return &rowState{
		id:    id,
		draft: d,
		key:   ui.NewSignal("").OwnedWrite(),
		value: ui.NewSignal("").OwnedWrite(),
		issue: ui.NewSignal("").OwnedWrite(),
		index: ui.NewSignal(0).OwnedWrite(),
	}
}

func (e *editor) syncValues(values []Variable, skipRev *envcore.Revision) *envcore.Revision {
	e.emitSyncedRev = nil
	n, at := coreVariablesAt(values)
	source := e.state.store.Sync(n, at, func(id string) { delete(e.rows, id) }, nil, func(id string, d *envcore.RowDraft) {
		e.rows[id] = newRowState(id, d)
	})
	if skipRev != nil && source == skipRev {
		return source
	}
	e.applySynced(values, n, at, source)
	return source
}

func (e *editor) syncFromWatch(values []Variable) {
	e.syncValues(values, e.emitSyncedRev)
}

func (e *editor) sync(values []Variable) *envcore.Revision {
	return e.syncValues(values, nil)
}

func (e *editor) applySynced(values []Variable, n int, at func(int) envcore.Variable, source *envcore.Revision) {
	e.valid.Set(source.ValidIDs)
	if e.Environment && source.ValidIDs {
		if e.export.Validate(source, n, at) {
			e.exportRev.Set(e.exportRev.Peek() + 1)
		}
	} else if e.export.Source != nil {
		e.export.Reset()
		e.exportRev.Set(e.exportRev.Peek() + 1)
	}
	e.issues.Set(len(e.export.Issues))
	if e.importDiag.kind == importProblemConflict && source.ValidIDs {
		stillExists := false
		for _, v := range values {
			if v.Key == e.importDiag.key {
				stillExists = true
				break
			}
		}
		if !stillExists {
			e.clearImportProblem()
		}
	}
	if !source.ValidIDs {
		e.order.Set(nil)
		return
	}
	// A rejected local edit can require fresh field values even when the
	// host snapshot is unchanged. Only copy the order if a row moves.
	order := e.order.Peek()
	var next []string
	if len(order) != len(values) {
		next = make([]string, len(values))
	}
	issues := e.export.Issues
	for i, v := range values {
		r := e.rows[v.ID]
		if next == nil && order[i] != v.ID {
			next = slices.Clone(order)
		}
		if next != nil {
			next[i] = v.ID
		}
		r.index.Set(i + 1)
		r.syncedKey = v.Key
		r.syncedValue = v.Value
		r.key.Set(v.Key)
		r.value.Set(v.Value)
		var code string
		code, issues = envcore.RowIssueCode(i, v.Key, r.draft.Deferred, issues)
		r.issue.Set(code)
	}
	if next != nil {
		e.order.Set(next)
	}
}

func (e *editor) focusMovedOutside() bool {
	c := e.ctx.Value()
	if c == nil || !e.root.Valid() {
		return false
	}
	return !ui.Untrack(e.root.FocusWithin) && (ui.Untrack(c.Root().FocusWithin) || c.FocusInOverlay())
}

func (e *editor) emit(next []Variable) {
	store := &e.state.store
	store.MarkResync()
	change := e.OnChange
	if change == nil {
		return
	}
	change(next)
	if !e.alive {
		return
	}
	values := e.peekValues()
	rev := e.sync(values)
	e.emitSyncedRev = rev
	n, at := coreVariablesAt(values)
	outcome := store.ReconcilePendingImport(n, at)
	if outcome == envcore.ImportAdopted {
		e.finishImport()
	} else if outcome == envcore.ImportRejected {
		e.setImportProblem(importProblem{kind: importProblemNotAdopted})
	}
	focus := store.TakeFocus(e.writable(), e.valid.Peek())
	if outcome == envcore.ImportAdopted || outcome == envcore.ImportRejected || focus.TargetID != "" || focus.RemovedID != "" {
		ui.Flush()
		if !e.alive || !e.writable() {
			return
		}
		if outcome == envcore.ImportAdopted {
			if e.Environment && e.paste.Valid() && !e.focusMovedOutside() {
				e.paste.Focus()
			}
		} else if outcome == envcore.ImportRejected {
			if e.Environment && e.pasteInput.Valid() && !e.focusMovedOutside() {
				e.pasteInput.Focus()
			}
		}
		if focus.TargetID != "" || focus.RemovedID != "" {
			// The host may have moved focus while accepting the change.
			if c := e.ctx.Value(); focus.RemovedID != "" && c != nil && (ui.Untrack(c.Root().FocusWithin) || c.FocusInOverlay()) {
				return
			}
			if e.focusMovedOutside() {
				return
			}
			if r := e.rows[focus.TargetID]; r != nil && r.field.Valid() {
				r.field.Focus()
			} else if focus.RemovedID != "" && e.add.Valid() {
				e.add.Focus()
			}
		}
	}
}

func (e *editor) row(r *rowState) {
	edit := func() {
		// Commit the native buffer before a synchronous rejection restores its prior value.
		ui.Flush()
		if !e.alive {
			return
		}
		if !e.writable() || e.rows[r.id] != r {
			e.sync(e.peekValues())
			return
		}
		d := r.draft
		d.Key, d.Value, d.Deferred = r.key.Peek(), r.value.Peek(), false
		cur := e.peekValues()
		n, at := coreVariablesAt(cur)
		next := make([]Variable, len(cur))
		copy(next, cur)
		if _, ok := e.state.store.ApplyProposal(n, at, r.id, func(i int, setKey bool, key string, setValue bool, value string) {
			if setKey {
				next[i].Key = key
			}
			if setValue {
				next[i].Value = value
			}
		}); ok {
			e.emit(next)
		} else {
			e.state.store.MarkResync()
			e.sync(cur)
		}
	}
	label := func() string { return e.text("Key") + " " + strconv.Itoa(r.index.Get()) }
	readOnly := func() bool { return e.readOnly() }
	keyInvalid := func() bool { code := r.issue.Get(); return code != "" && code != "text" }
	valueInvalid := func() bool { return r.issue.Get() == "text" }
	problem := func() string { return e.text(envcore.ProblemLabelKey(r.issue.Get())) }
	ui.Column().Style(e.dividerAttr(), s.Gap(5), s.Padding(8, 16)).Children(func() {
		ui.Row().Style(full, s.Gap(8), s.Align(s.Start)).Children(func() {
			column := ui.Column().Style(s.Basis(0), s.Grow(1), s.MinWidth(0))
			column.Children(func() {
				key := input.Input(r.key, input.Options{
					Label:       label,
					Placeholder: prop.Str("KEY"),
					Size:        button.Small,
					ReadOnly:    readOnly,
					Invalid:     keyInvalid,
				})
				e.keyPreview(column, key.Element, r.key)
				// Retiring a focused native editor otherwise leaves one pending blink.
				ui.OnCleanup(func() {
					key.ReadOnly(true)
					if r.field == key.Element {
						r.field = ui.Element{}
					}
				})
				var inOnChange bool
				r.field = key.OnChange(func() {
					inOnChange = true
					edit()
					inOnChange = false
				}).Description(func() string {
					if keyInvalid() {
						return problem()
					}
					return ""
				})
				// Forward signal updates from undo/redo that bypass OnChange.
				readers.WatchString(r.key.Get, func(next, _ string) {
					if !inOnChange && next != r.syncedKey {
						edit()
					}
				})
				readers.WatchBool(r.field.Focused, func(focused, was bool) {
					if was && !focused && r.draft.Deferred {
						r.draft.Deferred = false
						e.sync(e.peekValues())
					}
				})
			})
			ui.Column().Style(s.Basis(0), s.Grow(1.8), s.MinWidth(0)).Children(func() {
				value := textarea.TextArea(r.value, textarea.Options{
					Size:        theme.ControlSmall,
					MinLines:    1,
					MaxLines:    3,
					Label:       func() string { return e.text("Value") + " " + strconv.Itoa(r.index.Get()) },
					Placeholder: prop.Str("value"),
					ReadOnly:    readOnly,
					Invalid:     valueInvalid,
				})
				var inValueOnChange bool
				value.OnChange(func() {
					inValueOnChange = true
					edit()
					inValueOnChange = false
				}).Description(func() string {
					if valueInvalid() {
						return problem()
					}
					return ""
				})
				// Forward signal updates from undo/redo that bypass OnChange.
				readers.WatchString(r.value.Get, func(next, _ string) {
					if !inValueOnChange && next != r.syncedValue {
						edit()
					}
				})
			})
			remove := button.IconButton(
				func() string { return e.text("Remove") + ": " + label() },
				icons.Trash2(),
				button.Style{Variant: button.Quiet, Size: button.Small},
			).Disabled(func() bool { return e.blocked() })
			e.bindAction(remove, e.removals.Guard(remove, r.id, func() bool {
				n, at := coreVariablesAt(e.peekValues())
				if next, ok := e.state.store.ProposeRemove(n, at, r.id); ok {
					e.emit(fromCoreVariables(next))
					// The host may publish the removal on a later frame.
					return true
				}
				return false
			}))
		})
		ui.Show(func() bool { return r.issue.Get() != "" }, func() {
			ui.Text(problem).Style(paintutil.DangerCaption(e.tokens)).Role(ui.RoleAlert)
		})
	})
}

// A native editor scrolls horizontally instead of ellipsizing. Keep it mounted
// for hit testing and show a passive single line only while clipped and idle.
func (e *editor) keyPreview(column, key ui.Element, value ui.Reader[string]) {
	pad, _ := inputframe.FieldPadding(button.Small, inputframe.Outlined)
	var preview ui.Element
	ui.Column().Style(s.Position(s.Absolute), s.Insets(theme.BorderWidthBase), s.PaddingX(pad), s.Justify(s.Center)).IgnoreInput(true).AccessHidden(true).Children(func() {
		preview = ui.Text(value.Get).Style(s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.FontSize(func() float32 { return inputframe.FieldFontSize(e.tokens.Get(), button.Small) }), paintutil.EditorInk(e.tokens)).IgnoreInput(true).AccessHidden(true)
	})
	cut := preview.Truncated()
	// A drawn context menu takes focus but leaves the selection active.
	c := ui.Current()
	editing := ui.NewSignal(false)
	type focusState struct{ field, menu bool }
	ui.Watch(func() focusState { return focusState{key.Focused(), c.PopoverMenuOpen()} }, func(f, _ focusState) {
		if f.field || !f.menu {
			editing.Set(f.field)
		}
	})
	show := func() bool { return cut.Get() && !editing.Get() }
	preview.Style(s.Opacity(func() float32 {
		if show() {
			return 1
		}
		return 0
	}))
	// The editor still needs its blur paint to reset horizontal scrolling.
	key.Style(s.Dynamic(func() s.Attr {
		if show() {
			return s.Of(s.TextColor(s.Transparent), s.Disabled(s.TextColor(s.Transparent)))
		}
		return s.Attr{}
	}))
	// Tooltips on the field itself also become part of its error description.
	column.Tooltip(func() string {
		if show() {
			return value.Get()
		}
		return ""
	})
}
