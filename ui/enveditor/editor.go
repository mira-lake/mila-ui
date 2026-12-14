package enveditor

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/envcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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
// Non-nil Func fields override their static counterparts reactively.
type Options struct {
	Title, Description                          string
	Environment, ReadOnly, Disabled             bool
	OnChange                                    func([]Variable)
	StateFunc                                   func() *State
	TitleFunc, DescriptionFunc                  func() string
	EnvironmentFunc, ReadOnlyFunc, DisabledFunc func() bool
	OnChangeFunc                                func() func([]Variable)
}

func flag(value bool, read func() bool) bool {
	if read != nil {
		return read()
	}
	return value
}

func (o Options) change() func([]Variable) {
	if o.OnChangeFunc != nil {
		return o.OnChangeFunc()
	}
	return o.OnChange
}

type editor struct {
	locale func() string
	Options
	owner                       func() *State
	state                       *State
	values                      ui.Reader[[]Variable]
	rows                        map[string]*rowState
	order                       *ui.Signal[[]string]
	valid, importing            *ui.Signal[bool]
	pasteText, problem, content *ui.Signal[string]
	issues                      *ui.Signal[int]
	export                      envcore.ExportCache
	add, paste, pasteInput      ui.Element
	probe                       *paintutil.HostProbe
	hidden                      ui.Reader[bool]
	alive                       bool
}

func (e *editor) text(key string) string           { return i18n.TextFor(e.locale(), "env"+key, nil) }
func (e *editor) message(key string) func() string { return func() string { return e.text(key) } }
func (e *editor) environment() bool                { return flag(e.Environment, e.EnvironmentFunc) }
func (e *editor) disabled() bool                   { return flag(e.Disabled, e.DisabledFunc) }
func (e *editor) readOnly() bool                   { return flag(e.ReadOnly, e.ReadOnlyFunc) || e.change() == nil }
func (e *editor) blocked() bool                    { return e.readOnly() || !e.valid.Get() || e.hidden.Get() }

func (e *editor) available() bool {
	if !e.alive || e.owner() != e.state || e.disabled() || e.hidden.Peek() {
		return false
	}
	return !e.probe.IsDisabledSync()
}

func (e *editor) writable() bool { return e.available() && !e.readOnly() && e.valid.Peek() }

var full = s.Of(s.Width(s.Fill), s.MinWidth(0))

func divider() s.Attr {
	return s.Of(full, s.BorderWidth(1, 0, 0, 0), s.BorderColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Border.Base })))
}

func caption() s.Attr {
	return theme.Style(func(t *theme.Tokens) s.Attr { return s.Of(s.FontSize(t.Typography.Caption), s.TextColor(t.Text.Muted)) })
}

func danger() s.Attr {
	return theme.Style(func(t *theme.Tokens) s.Attr {
		return s.Of(s.FontSize(t.Typography.Caption), s.TextColor(t.Status.Danger.Text))
	})
}

// Editor mounts keyed native fields for values. Publish changes with Set or
// Notify, using unique, nonempty Variable IDs. Surviving fields keep selection,
// composition and undo. Use a separate State per mount. A nil reader supplies no rows.
// StateFunc takes precedence over state. A nil effective state panics.
func Editor(state *State, values ui.Reader[[]Variable], o Options) ui.Element {
	if state == nil && o.StateFunc == nil {
		panic("enveditor: Editor requires a non-nil *State")
	}
	if values == nil {
		values = ui.NewSignalFunc([]Variable(nil), nil)
	}
	owner := o.StateFunc
	if owner == nil {
		owner = func() *State { return state }
	}
	root := ui.Column().Style(full, theme.Style(func(t *theme.Tokens) s.Attr {
		return s.Of(s.Radius(t.Radius.Card), s.Background(t.Surface.Canvas), s.BorderWidth(1), s.BorderColor(t.Border.Base))
	}))
	root.Children(func() {
		ui.DynamicOn(owner, func(st *State) {
			if st == nil {
				panic("enveditor: Editor requires a non-nil *State")
			}
			e := &editor{
				Options: o, owner: owner, state: st, values: values,
				locale: ui.Current().Locale, alive: true,
				rows:  make(map[string]*rowState),
				order: ui.NewSignalFunc([]string(nil), slices.Equal),
				valid: ui.NewSignal(false), importing: ui.NewSignal(false),
				pasteText: ui.NewSignal(""), problem: ui.NewSignal(""), content: ui.NewSignal(""), issues: ui.NewSignal(0),
				hidden: ui.Current().WindowHidden(),
			}
			ui.OnCleanup(func() { e.alive = false; st.store.Retire() })
			host := ui.Column().Style(full).Disabled(e.disabled)
			e.probe = paintutil.ObserveHost(host)
			host.Children(e.mount)
		})
	})
	return root
}

func (e *editor) mount() {
	readers.WatchFunc(func() []Variable { e.environment(); return e.values.Get() }, func(v, _ []Variable) { e.sync(v) }, nil)
	e.header()
	ui.Show(e.valid, func() {
		ui.For[string, string](e.order.Get, func(id string) string { return id }, func(id string) { e.row(e.rows[id]) })
	}, func() {
		ui.Text(e.message("IDs")).Role(ui.RoleAlert).Style(s.Padding(12, 16), s.TextColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Status.Danger.Text })))
	})
	show := ui.NewMemo(func() bool {
		return e.importing.Get() && e.environment() && !e.blocked() && !e.probe.Get() && !e.disabled()
	})
	ui.Show(show, e.importPanel)
	ui.Row().Style(divider(), s.Wrap(true), s.Gap(8), s.Padding(10, 16)).Children(func() {
		e.add = button.Button(e.message("Add"), button.Options{Icon: icons.Plus, Style: button.Style{Variant: button.Neutral, Size: button.Small}}).Disabled(e.blocked)
		e.action(e.add, func() {
			n, at := coreVariablesAt(e.values.Peek())
			if next, _, ok := e.state.store.ProposeAdd(n, at); ok {
				e.emit(fromCoreVariables(next))
			}
		})
		ui.Show(e.environment, func() {
			e.paste = button.Button(e.message("Paste"), button.Options{Icon: icons.ClipboardPaste, Style: button.Style{Variant: button.Quiet, Size: button.Small}}).Disabled(e.blocked).Expanded(show)
			e.action(e.paste, func() {
				if !e.environment() {
					return
				}
				if e.importing.Peek() {
					e.closeImport()
					return
				}
				e.importing.Set(e.state.store.ToggleImport())
				ui.Flush()
				if e.writable() {
					e.pasteInput.Focus()
				}
			})
		})
	})
}

// A release can arrive at a different button after a secondary press.
func (e *editor) action(b ui.Element, fn func()) {
	guard := mount.GuardPress(b, e.probe, nil, func() bool { return !e.writable() })
	b.OnClick(func() {
		if guard.AllowClick() {
			fn()
		}
	})
}

func (e *editor) sync(values []Variable) {
	store := &e.state.store
	n, at := coreVariablesAt(values)
	source := store.Sync(n, at, func(id string) { delete(e.rows, id) }, nil, func(id string, d *envcore.RowDraft) {
		e.rows[id] = &rowState{id: id, draft: d, key: ui.NewSignal(""), value: ui.NewSignal(""), issue: ui.NewSignal(""), index: ui.NewSignal(0)}
	})
	e.valid.Set(source.ValidIDs)
	if e.environment() && source.ValidIDs {
		e.export.Prepare(source, n, at)
	} else {
		e.export.Reset()
	}
	e.content.Set(e.export.Text)
	e.issues.Set(len(e.export.Issues))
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

func (e *editor) emit(next []Variable) {
	store := &e.state.store
	store.MarkResync()
	change := e.change()
	if change == nil {
		return
	}
	change(next)
	if !e.alive || e.owner() != e.state {
		return
	}
	values := e.values.Peek()
	e.sync(values)
	n, at := coreVariablesAt(values)
	outcome := store.ReconcilePendingImport(n, at)
	if outcome == envcore.ImportAdopted {
		e.closeImport()
	} else if outcome == envcore.ImportRejected {
		e.importError(e.text("NotAdopted"))
	}
	focus := store.TakeFocus(e.writable(), e.valid.Peek())
	if focus.TargetID != "" || focus.RemovedID != "" {
		ui.Flush()
		if !e.writable() {
			return
		}
		if r := e.rows[focus.TargetID]; r != nil {
			r.field.Focus()
		} else if focus.TargetID == "" {
			e.add.Focus()
		}
	}
}

func (e *editor) row(r *rowState) {
	edit := func() {
		// Commit the native buffer before a synchronous rejection restores its prior value.
		ui.Flush()
		if !e.alive || e.owner() != e.state {
			return
		}
		if !e.writable() || e.rows[r.id] != r {
			e.sync(e.values.Peek())
			return
		}
		d := r.draft
		d.Key, d.Value, d.Deferred = r.key.Peek(), r.value.Peek(), false
		cur := e.values.Peek()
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
	label := func() string { return fmt.Sprintf("%s %d", e.text("Key"), r.index.Get()) }
	keyInvalid := func() bool { code := r.issue.Get(); return code != "" && code != "text" }
	valueInvalid := func() bool { return r.issue.Get() == "text" }
	problem := func() string { return e.text(envcore.ProblemLabelKey(r.issue.Get())) }
	ui.Column().Style(divider(), s.Gap(5), s.Padding(8, 16)).Children(func() {
		ui.Row().Style(full, s.Gap(8), s.Align(s.Start)).Children(func() {
			ui.Column().Style(s.Basis(0), s.Grow(1), s.MinWidth(0)).Children(func() {
				key := input.Input(r.key, input.Options{Label: label, Placeholder: prop.Str("KEY"), Size: button.Small, ReadOnly: e.readOnly, Invalid: keyInvalid})
				// Retiring a focused native editor otherwise leaves one pending blink.
				ui.OnCleanup(func() { key.ReadOnly(true) })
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
				ui.Watch(r.key.Get, func(next, _ string) {
					if !inOnChange && next != r.syncedKey {
						edit()
					}
				})
				ui.Watch(r.field.Focused, func(focused, was bool) {
					if was && !focused && r.draft.Deferred {
						r.draft.Deferred = false
						e.sync(e.values.Peek())
					}
				})
			})
			ui.Column().Style(s.Basis(0), s.Grow(1.8), s.MinWidth(0)).Children(func() {
				value := textarea.TextArea(r.value, textarea.Options{Size: theme.ControlSmall, MinLines: 1, MaxLines: 3,
					Label: func() string { return fmt.Sprintf("%s %d", e.text("Value"), r.index.Get()) }, Placeholder: prop.Str("value"), ReadOnly: e.readOnly, Invalid: valueInvalid})
				ui.OnCleanup(func() { value.ReadOnly(true) })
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
				ui.Watch(r.value.Get, func(next, _ string) {
					if !inValueOnChange && next != r.syncedValue {
						edit()
					}
				})
			})
			remove := button.IconButton(func() string { return e.text("Remove") + ": " + label() }, icons.Trash2(), button.Style{Variant: button.Quiet, Size: button.Small}).Disabled(e.blocked)
			e.action(remove, func() {
				n, at := coreVariablesAt(e.values.Peek())
				if next, ok := e.state.store.ProposeRemove(n, at, r.id); ok {
					e.emit(fromCoreVariables(next))
				}
			})
		})
		ui.Show(func() bool { return r.issue.Get() != "" }, func() { ui.Text(problem).Style(danger()).Role(ui.RoleAlert) })
	})
}
