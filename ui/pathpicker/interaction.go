package pathpicker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Keep the editor and scroll positions alive across updates to the listing.
type binding struct {
	c                   *ui.Context
	state               *State
	value               *ui.Signal[string]
	open                *ui.Signal[bool]
	guard               func() bool
	opts                InputOptions
	onConfirm           func(ConfirmEvent)
	gate                *gate
	reduced             ui.Reader[bool]
	view                *ui.Signal[*view]
	text                *ui.Signal[string]
	help, popup, browse *ui.Signal[bool]
	browseGen           *ui.Signal[uint64]
	editor              *ui.TextInputElement
	crumbs, places      *ui.ScrollState
	alive               bool
	activePress         *ui.Signal[bool]
	pressOwner          uint64
	pressSeq            uint64
}

type gate struct {
	c                  *ui.Context
	host               ui.Element
	tokens             ui.Reader[*theme.Tokens]
	effDis             ui.Reader[bool]
	disProbe           ui.Element
	layoutDisabled     ui.Reader[ui.Size]
	visible            ui.Reader[bool]
	offscreenConfirmed *ui.Signal[bool]
	seenVisible        bool
	offscreenQueued    bool
	alive              bool
}

func mountGate(host ui.Element) *gate {
	c := ui.Current()
	// Register InView before Size so MyGo delivers initial visibility ahead of
	// layout size on Frame 1, and guard Frame 1 with a post recheck in case an
	// outer Size reader already ran earlier in the window.
	visible := host.InView(ui.InViewOptions{})
	disProbe, _ := paintutil.PassiveLeaf(host, paintutil.WatchDisabledStyle)
	g := &gate{
		c:                  c,
		host:               host,
		tokens:             paintutil.ObserveTheme(host),
		effDis:             paintutil.EffectiveDisabled(host),
		disProbe:           disProbe,
		layoutDisabled:     disProbe.Size(),
		visible:            visible,
		offscreenConfirmed: ui.NewSignal(false),
		alive:              true,
	}
	ui.OnCleanup(func() {
		g.alive = false
		g.host = ui.Element{}
		g.disProbe = ui.Element{}
	})
	return g
}

func (g *gate) disabledSync() bool {
	if !g.alive || !g.host.Valid() {
		return true
	}
	if g.disProbe.Valid() {
		if !paintutil.DisabledNow(g.host, g.disProbe) {
			return false
		}
		_, _, ok := g.host.WindowToLocal(0, 0)
		return ok || g.effDis.Peek()
	}
	return g.effDis.Peek()
}

func (g *gate) blocked() bool {
	return !g.alive || !g.host.Valid() || g.c.WindowHidden().Peek() || g.disabledSync() || (!g.visible.Peek() && g.host.LayoutBounds().H > 0)
}

func (g *gate) unavailable() bool {
	if !g.alive {
		return true
	}
	dis := g.effDis.Get() || g.layoutDisabled.Get().Width > 0
	if g.c.WindowHidden().Get() || (dis && g.disabledSync()) {
		return true
	}
	vis := g.visible.Get()
	if vis {
		g.seenVisible = true
		if g.offscreenConfirmed.Peek() {
			g.offscreenConfirmed.Set(false)
		}
		return false
	}
	hasHeight := g.host.Size().Get().Height > 0
	if !hasHeight {
		return false
	}
	if g.seenVisible || g.offscreenConfirmed.Get() {
		return true
	}
	if !g.offscreenQueued {
		g.offscreenQueued = true
		g.c.Post(func() {
			g.offscreenQueued = false
			if !g.alive || !g.host.Valid() {
				return
			}
			if !g.visible.Peek() && g.host.Size().Peek().Height > 0 {
				g.offscreenConfirmed.Set(true)
			}
		})
	}
	return false
}

type view struct {
	title           string
	contextSubtitle string
	placeholder     string
	confirmLabel    string
	homePath        string
	shortcuts       []Place
	favorites       []Place
	recent          []Place
	label           string
	readOnly        bool
	invalid         bool
	disabled        bool
	reduced         bool
	sess            pickerSession
}

func bind(g *gate, state *State, value *ui.Signal[string], open *ui.Signal[bool], guard func() bool, o InputOptions) *binding {
	c := ui.Current()
	if state.mounted {
		state.retire()
	}
	state.generation++
	generation := state.generation
	state.mounted = true
	if value != nil {
		state.hasSyncedValue = false
	}
	reduced := motion.Reduced()
	h := &binding{
		c:         c,
		state:     state,
		value:     value,
		open:      open,
		guard:     guard,
		opts:      o,
		gate:      g,
		reduced:   reduced,
		alive:     true,
		text:      ui.NewSignal(state.inputText),
		view:      ui.NewSignal[*view](nil),
		help:      ui.NewSignal(false),
		popup:     ui.NewSignal(false),
		browse:    ui.NewSignal(false),
		browseGen: ui.NewSignal(uint64(0)),
		crumbs:    ui.NewScrollState(),
		places:    ui.NewScrollState(),
	}
	if value != nil {
		h.onConfirm = func(ev ConfirmEvent) { h.confirm(ev) }
	} else {
		h.onConfirm = o.OnConfirm
	}
	ui.OnCleanup(func() {
		h.alive = false
		h.help.Set(false)
		h.activePress = nil
		h.pressOwner = 0
		if h.editor != nil && h.editor.Valid() {
			h.editor.SetTextSelection(0, 0)
		}
		h.editor = nil
		if state.generation == generation {
			state.mounted = false
			state.retire()
		}
	})
	places := func(read func() []Place) ui.Reader[[]Place] {
		return readers.MemoFunc(func() []Place { return readPlaces(read) }, nil)
	}
	shortcuts, favorites, recent := places(o.Shortcuts), places(o.Favorites), places(o.Recent)
	readers.WatchFunc(func() *view {
		state.version().Get()
		c.Direction()

		_ = g.tokens.Get()
		unavailable := g.unavailable()
		if value != nil {
			value.Get()
		}
		return &view{
			title:           prop.ReadText(o.Title),
			contextSubtitle: prop.ReadText(o.ContextSubtitle),
			placeholder:     prop.ReadText(o.Placeholder),
			confirmLabel:    prop.ReadText(o.ConfirmLabel),
			homePath:        prop.ReadText(o.HomePath),
			shortcuts:       shortcuts.Get(),
			favorites:       favorites.Get(),
			recent:          recent.Get(),
			label:           prop.ReadText(o.Label),
			readOnly:        prop.ReadBool(o.ReadOnly),
			invalid:         prop.ReadBool(o.Invalid),
			disabled:        unavailable || state.closed,
			reduced:         reduced.Get(),
		}
	}, func(v, prev *view) {
		if !h.alive || state.generation != generation || (h.guard != nil && !h.guard()) {
			return
		}
		if state.closed {
			h.endPress()
			h.help.Set(false)
			h.popup.Set(false)
			h.browse.Set(false)
			h.browseGen.Set(0)
			v.sess = pickerSession{activeIdx: -1, listing: &emptyListing}
			if prev != nil {
				v.sess.style = prev.sess.style
				v.sess.parts = prev.sess.parts
				v.sess.target = prev.sess.target
				v.sess.buildText = prev.sess.buildText
			}
			h.view.Set(v)
			return
		}
		if v.disabled {
			h.endPress()
			state.retire()
			h.help.Set(false)
		}
		before, selected := state.currentDir, state.activeRowPath
		if value != nil {
			if state.dialogOpen && (v.readOnly || (state.hasSyncedValue && value.Peek() != state.externalValue)) {
				state.CloseDialog()
			}
			state.readInput(value.Peek())
		}

		opts := o.Options
		if v.disabled {
			opts.OnLoadDirectory = nil
		}
		v.sess = prepareSession(state, opts, v.homePath, v.shortcuts, v.favorites, value != nil)

		if !h.alive || state.generation != generation || (h.guard != nil && !h.guard()) {
			if prev == nil {
				v.disabled = true
				h.view.Set(v)
			}
			return
		}

		if state.derived != nil && (before != state.currentDir || selected != state.activeRowPath) {
			state.derived.Set(state.derived.Peek() + 1)
		}
		h.text.Set(state.inputText)
		h.view.Set(v)
		h.browse.Set(state.dialogOpen)
		if state.dialogOpen {
			h.browseGen.Set(state.dialogGen)
		} else {
			h.browseGen.Set(0)
		}
	}, nil)
	return h
}

// Check the binding independently of the text a host may have reformatted.
func (h *binding) ownsAction() bool {
	return h.alive && !h.state.closed &&
		!h.gate.blocked() &&
		(h.guard == nil || h.guard()) &&
		(h.open == nil || h.open.Peek())
}

// A stale edit must never overwrite a newer host value.
func (h *binding) allowed() bool {
	return h.ownsAction() && (h.value == nil || h.value.Peek() == h.state.externalValue)
}

func (h *binding) editable() bool {
	return h.allowed() && !readers.PeekBool(h.opts.ReadOnly)
}

func (h *binding) focus() {
	if h.allowed() && h.editor != nil && !h.editor.Focused() {
		h.editor.Focus()
	}
}

func (h *binding) commit() {
	if h.editable() {
		h.text.Set(h.state.inputText)
		if h.value != nil {
			h.state.publishEdit(h.value, h.opts.OnChange)
		}
		h.state.changed()
	}
}

func (h *binding) confirm(ev ConfirmEvent) {
	if !h.editable() {
		return
	}
	h.state.resetSelection()
	h.state.inputText = ev.Path
	h.state.lastInputText = ev.Path
	h.state.relativeBaseDir = ""
	h.state.publishInput(h.value, h.opts.OnChange)
	ui.Flush()
	// OnChange may normalize the same signal. The event still describes
	// the explicit selection, provided the binding still owns it.
	if h.ownsAction() && h.opts.OnConfirm != nil {
		h.opts.OnConfirm(ev)
	}
}

func (h *binding) click(btn ui.Element, run func()) {
	visible := btn.InView(ui.InViewOptions{})
	mount.BindGuardedClick(btn, func() bool {
		return visible.Peek() && h.editable()
	}, func() {
		run()
		h.commit()
	})
}

func (h *binding) clickTarget(btn ui.Element, capture func() func() bool, run func()) {
	visible := btn.InView(ui.InViewOptions{})
	blocked := mount.GuardTargetRelease(btn, capture)
	btn.OnClick(func() {
		if blocked() || !visible.Peek() || !h.editable() {
			return
		}
		run()
		h.commit()
	})
}

func (h *binding) endPress() {
	if h.activePress != nil {
		h.activePress.Set(false)
		h.activePress = nil
	}
	h.pressOwner = 0
}

func (h *binding) activation(btn ui.Element, pressed *ui.Signal[bool], rowDisabled ui.Reader[bool], run func(int)) {
	visible := btn.InView(ui.InViewOptions{})
	var myPress uint64
	ui.OnCleanup(func() {
		if myPress != 0 && h.pressOwner == myPress {
			h.activePress = nil
			h.pressOwner = 0
		}
	})
	if rowDisabled != nil {
		readers.WatchBool(rowDisabled.Get, func(dis, _ bool) {
			if dis && myPress != 0 && h.pressOwner == myPress {
				h.endPress()
			}
		})
	}
	var refuse bool
	var clicks int
	btn.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			h.endPress()
			if ev.Button == 0 && h.editable() && (rowDisabled == nil || !rowDisabled.Peek()) {
				h.pressSeq++
				myPress = h.pressSeq
				h.pressOwner = myPress
				h.activePress = pressed
				if pressed != nil {
					pressed.Set(true)
				}
			} else {
				myPress = 0
			}
			clicks = ev.Clicks
			refuse = true
		case ui.PointerCancel, ui.PointerRelease:
			refuse = ev.Kind == ui.PointerCancel || myPress == 0 || h.pressOwner != myPress || ev.Button != 0
			myPress = 0
			h.endPress()
		}
	})
	btn.OnKey(func(ui.KeyEvent) bool { refuse = false; clicks = 0; return false })
	btn.OnClick(func() {
		if refuse || !visible.Peek() || !h.editable() || (rowDisabled != nil && rowDisabled.Peek()) {
			return
		}
		run(clicks)
		h.commit()
	})
}
