package pathpicker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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
func trackOwner(read func() owner) (*ui.Memo[owner], func() owner) {
	var revision uint64
	key := ui.NewMemoFunc(func() owner {
		id := read()
		revision++
		id.revision = revision
		return id
	}, nil)
	return key, func() owner {
		// Peek refreshes the revision before the event's effects run. Also
		// compare the live pointers when a source reads non-reactive state.
		id := read()
		id.revision = key.Peek().revision
		return id
	}
}

func source[T any](v T, fn func() T) T {
	if fn != nil {
		return fn()
	}
	return v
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

type sample struct {
	disabled, override bool
	native             ui.Theme
}

type gate struct {
	c       *ui.Context
	probe   ui.Element
	sample  *ui.Signal[sample]
	visible ui.Reader[bool]
	host    ui.Element
}

func mountGate(host ui.Element) *gate {
	c := ui.Current()
	base := theme.TokensOf()
	g := &gate{c: c, host: host, sample: ui.NewSignal(sample{}), visible: host.InView(ui.InViewOptions{})}
	alive, queued := true, false
	ui.OnCleanup(func() { alive = false })
	// Always replace the pending sample, even on a return to the published
	// value before Post is drained.
	var latest sample
	host.Children(func() {
		// The pose blocks input immediately. The zero-height probe's width
		// also wakes loading clocks at layout, before the next paint sample.
		g.probe = ui.Box().Style(s.Position(s.Absolute), s.Size(0), s.Disabled(s.Width(1), s.Pose(s.Transform{SkewX: 45, SkewY: 45}))).PassThrough(true).IgnoreInput(true).AccessHidden(true)
		ui.Box().Style(s.Position(s.Absolute), s.Insets(0)).PassThrough(true).IgnoreInput(true).AccessHidden(true).Draw(func(p *ui.Painter, _ ui.Rect) {
			latest = sample{disabled: p.Disabled()}
			if nt := base.Peek().Native; nt == nil || *nt != *p.Theme() {
				latest.native = *p.Theme()
				latest.override = true
			}
			if queued || latest == g.sample.Peek() {
				return
			}
			queued = true
			c.Post(func() {
				queued = false
				if alive {
					g.sample.Set(latest)
				}
			})
		})
	})
	return g
}

func (g *gate) blocked() bool {
	if !g.probe.Valid() || g.c.WindowHidden().Peek() {
		return true
	}
	_, _, ok := g.probe.WindowToLocal(0, 0)
	return !ok || !g.visible.Peek() && g.host.LayoutBounds().H > 0
}

func (g *gate) unavailable() bool {
	visible := g.visible.Get()
	size := g.host.Size().Get()
	return g.c.WindowHidden().Get() || (g.sample.Get().disabled && g.blocked()) || (!visible && size.Height > 0)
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
	base := theme.TokensOf()
	reduced := motion.Reduced(false)
	dir := ui.NewMemo(c.Direction)
	ui.WatchFunc(func() *view {
		st.version().Get()
		i18n.ResolveLocaleIn(c)
		dir.Get()

		opts := o.resolve()
		opts.host = h
		tok := base.Get()
		if sample := g.sample.Get(); sample.override {
			tok = theme.TokensPtrFor(&sample.native)
		}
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
		!h.gate.blocked() && !source(h.opts.Disabled, h.opts.DisabledFunc) &&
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
