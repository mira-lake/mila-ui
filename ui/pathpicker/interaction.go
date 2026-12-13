package pathpicker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type owner struct {
	state    *State
	value    *ui.Signal[string]
	open     *ui.Signal[bool]
	revision uint64
}

// An invalidated source can return the original pointer after several writes
// in one event. Give each recomputation its own key, so even a round trip
// retires the old editor, modal and press handlers.
func trackOwner(read func() owner) (func() owner, func() owner) {
	var revision uint64
	key := ui.NewMemoFunc(func() *owner {
		id := read()
		revision++
		id.revision = revision
		return &id
	}, nil)
	return func() owner { return *key.Get() }, func() owner {
		// Peek refreshes the revision before the event's effects run. Also
		// compare the live pointers when a source reads non-reactive state.
		id := read()
		id.revision = key.Peek().revision
		return id
	}
}

// Keep the editor and scroll positions alive across updates to the listing.
type binding struct {
	c *ui.Context
	owner
	current              func() owner
	opts                 InputOptions
	gate                 *gate
	view                 *ui.Signal[*view]
	text                 *ui.Signal[string]
	help, popup, browse  *ui.Signal[bool]
	editor               *ui.TextInputElement
	list, crumbs, places *ui.ScrollState
	alive                bool
	press                *pressTicket
}

type gate struct {
	c              *ui.Context
	probe          *paintutil.HostProbe
	layoutDisabled ui.Reader[ui.Size]
	visible        ui.Reader[bool]
	host           ui.Element
}

func mountGate(host ui.Element) *gate {
	// Stop loading clocks at layout, before paint notifications are posted.
	indicator, _ := paintutil.PassiveCanvas(host, paintutil.WatchDisabledStyle)
	return &gate{c: ui.Current(), host: host, probe: paintutil.ObserveHost(host), visible: host.InView(ui.InViewOptions{}), layoutDisabled: indicator.Size()}
}

func (g *gate) blocked() bool {
	return !g.host.Valid() || g.c.WindowHidden().Peek() || g.probe.IsDisabledSync() || !g.visible.Peek() && g.host.LayoutBounds().H > 0
}

func (g *gate) unavailable() bool {
	return g.c.WindowHidden().Get() || g.probe.Get() && g.blocked() || !g.visible.Get() && g.host.Size().Get().Height > 0
}

type view struct {
	InputOptions
	tok           *theme.Tokens
	reduced, high bool
	sess          pickerSession
}

func bind(g *gate, id owner, current func() owner, o InputOptions) *binding {
	c := ui.Current()
	st := id.state
	if st.mounted {
		st.retire()
	}
	st.generation++
	generation := st.generation
	st.mounted = true
	st.closed = false
	if id.value != nil {
		st.hasSyncedValue = false
	}
	h := &binding{c: c, owner: id, current: current, opts: o, gate: g, alive: true,
		text: ui.NewSignal(st.inputText), view: ui.NewSignal[*view](nil), help: ui.NewSignal(false), popup: ui.NewSignal(false), browse: ui.NewSignal(false),
		list: ui.NewScrollState(), crumbs: ui.NewScrollState(), places: ui.NewScrollState()}
	ui.OnCleanup(func() {
		h.alive = false
		if h.editor != nil && h.editor.Valid() {
			h.editor.SetTextSelection(0, 0)
		}
		if st.generation == generation {
			st.mounted = false
			st.retire()
		}
	})
	base := g.probe.Tokens()
	reduced := motion.Reduced(false)
	readers.WatchFunc(func() *view {
		st.version().Get()
		i18n.ResolveLocaleIn(c)
		c.Direction()

		opts := o.resolve()
		opts.host = h
		tok := base.Get()
		unavailable := g.unavailable()
		opts.Disabled = opts.Disabled || unavailable || st.closed
		if id.value != nil {
			id.value.Get()
		}
		return &view{InputOptions: opts, tok: tok, reduced: reduced.Get() || opts.ReduceMotion, high: tok.HighContrast || c.Preferences().HighContrast}
	}, func(v, prev *view) {
		if !h.alive || st.generation != generation || h.current() != id {
			return
		}
		if v.Disabled {
			st.retire()
			h.help.Set(false)
		}
		before, selected := st.currentDir, st.activeRowPath
		if id.value != nil {
			if st.dialogOpen && st.hasSyncedValue && id.value.Peek() != st.externalValue {
				st.CloseDialog()
			}
			st.readInput(id.value.Peek())
			v.OnConfirm = h.confirm
		}

		if !v.Disabled {
			v.sess = prepareSession(st, v.Options, id.value != nil)
			if prev != nil && prev.sess.parts.Dir != v.sess.parts.Dir {
				h.list.ScrollTo(0, 0)
			}
		} else {
			opts := v.Options
			opts.OnLoadDirectory = nil
			v.sess = prepareSession(st, opts, id.value != nil)
		}
		if h.current() != id {
			if prev == nil {
				v.Disabled = true
				h.view.Set(v)
			}
			return
		}

		if before != st.currentDir || selected != st.activeRowPath {
			st.changed()
		}
		h.text.Set(st.inputText)

		h.view.Set(v)
		h.browse.Set(st.dialogOpen)
	}, nil)
	return h
}

// Check the binding independently of the text a host may have reformatted.
func (h *binding) ownsAction() bool {
	return h.alive && h.current() == h.owner && !h.state.closed &&
		!h.gate.blocked() && !readers.Resolve(h.opts.Disabled, h.opts.DisabledFunc) &&
		(h.open == nil || h.open.Peek())
}

// A stale edit must never overwrite a newer host value.
func (h *binding) allowed() bool {
	return h.ownsAction() && (h.value == nil || h.value.Peek() == h.state.externalValue)
}

func (h *binding) focus() {
	if h.allowed() && h.editor != nil && !h.editor.Focused() {
		h.editor.Focus()
	}
}

func (h *binding) commit() {
	if h.allowed() {
		h.text.Set(h.state.inputText)
		if h.value != nil {
			h.state.publishEdit(h.value, h.opts.OnChange)
		}
		h.state.changed()
	}
}

func (h *binding) confirm(ev ConfirmEvent) {
	if !h.allowed() {
		return
	}
	h.state.inputText = ev.Path
	h.state.lastInputText = ev.Path
	h.state.relativeBaseDir = ""
	h.state.publishInput(h.value, h.opts.OnChange)
	// OnChange may normalize the same signal. The event still describes
	// the explicit selection, provided the binding still owns it.
	if h.ownsAction() && h.opts.OnConfirm != nil {
		h.opts.OnConfirm(ev)
	}
}

func (h *binding) click(btn ui.Element, run func()) {
	h.activation(btn, nil, func(int) { run() })
}

// One primary press may own the row feedback and the next release.
// A sibling press replaces that capture even when the SDK omits cancel.
type pressTicket struct {
	row *ui.Signal[bool]
}

func (h *binding) endPress() {
	if h.press != nil && h.press.row != nil {
		h.press.row.Set(false)
	}
	h.press = nil
}

func (h *binding) activation(btn ui.Element, pressed *ui.Signal[bool], run func(int)) {
	visible := btn.InView(ui.InViewOptions{})
	// A secondary press can replace the SDK capture before the primary
	// release. Only a primary press on this exact button arms its click.
	ticket := &pressTicket{row: pressed}
	ui.OnCleanup(func() {
		if h.press == ticket {
			h.press = nil
		}
	})
	var refuse bool
	var clicks int
	btn.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			h.endPress()
			if ev.Button == 0 && h.allowed() {
				h.press = ticket
				if pressed != nil {
					pressed.Set(true)
				}
			}
			clicks = ev.Clicks
			refuse = true
		case ui.PointerCancel, ui.PointerRelease:
			refuse = ev.Kind == ui.PointerCancel || h.press != ticket || ev.Button != 0
			h.endPress()
		}
	})
	btn.OnKey(func(ui.KeyEvent) bool { refuse = false; clicks = 0; return false })
	btn.OnClick(func() {
		if refuse || !visible.Peek() || !h.allowed() {
			return
		}
		run(clicks)
		h.commit()
	})
}
