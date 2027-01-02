package pathpicker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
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
	root                ui.Element
	reduced             ui.Reader[bool]
	homePath            ui.Reader[string]
	shortcuts           ui.Reader[[]Place]
	favorites           ui.Reader[[]Place]
	recent              ui.Reader[[]Place]
	style               ui.Reader[pathcore.Style]
	navDisabled         ui.Reader[bool]
	activePlaceDir      ui.Reader[placeDirKey]
	view                *ui.Signal[*view]
	text                *ui.Signal[string]
	help, popup, browse *ui.Signal[bool]
	browseGen           *ui.Signal[uint64]
	editor              *ui.TextInputElement
	escape              mount.EscapePress
	drillClicks         mount.RowClicks[string]
	undoText, undoBase  string
	undoJump            string
	crumbs, places      *ui.ScrollState
	alive               bool
	activePress         *ui.Signal[bool]
	pressOwner          uint64
	pressSeq            uint64
}

type gate struct {
	c              *ui.Context
	host           ui.Element
	tokens         ui.Reader[*theme.Tokens]
	dir            ui.Reader[ui.Direction]
	effDis         ui.Reader[bool]
	disProbe       ui.Element
	layoutDisabled ui.Reader[ui.Size]
	availability   *overlay.AvailabilityGate
	alive          bool
}

func mountGate(host ui.Element) *gate {
	c := ui.Current()
	availability := overlay.TrackAvailability(host, nil, nil)
	disProbe, _ := paintutil.PassiveLeaf(host, paintutil.WatchDisabledStyle)
	g := &gate{
		c:              c,
		host:           host,
		tokens:         paintutil.ObserveTheme(host),
		dir:            mount.WatchDirection(c, host),
		effDis:         paintutil.EffectiveDisabled(host),
		disProbe:       disProbe,
		layoutDisabled: disProbe.Size(),
		availability:   availability,
		alive:          true,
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
	if !g.alive || !g.host.Valid() {
		return true
	}
	a := g.availability.Peek()
	return a.Hidden || g.disabledSync() || (!a.InView && g.host.LayoutBounds().H > 0)
}

func (g *gate) unavailable() bool {
	if !g.alive {
		return true
	}
	dis := g.effDis.Get() || g.layoutDisabled.Get().Width > 0
	a := g.availability.Get()
	return a.Hidden || (dis && g.disabledSync()) || (!a.BeforeLayout && !a.InView && g.host.Size().Get().Height > 0)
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
	sess            pickerSession
}

func bind(g *gate, state *State, value *ui.Signal[string], open *ui.Signal[bool], guard func() bool, o InputOptions) *binding {
	c := ui.Current()
	if state.mounted != nil {
		state.retire()
	}
	state.cache.ResetFavoriteOrder()
	state.generation++
	generation := state.generation
	if value != nil {
		if !state.inlineMode || !state.hasSyncedValue || value.Peek() != state.externalValue {
			state.relativeBaseDir = ""
		}
		state.hasSyncedValue = false
	}
	reduced := ui.NewMemo(motion.Reduced().Get)
	h := &binding{
		c:         c,
		state:     state,
		value:     value,
		open:      open,
		guard:     guard,
		opts:      o,
		gate:      g,
		root:      g.host,
		reduced:   reduced,
		alive:     true,
		text:      ui.NewSignal(state.inputText),
		view:      ui.NewSignal(&view{disabled: true, sess: pickerSession{activeIdx: -1, listing: &emptyListing}}),
		help:      ui.NewSignal(false),
		popup:     ui.NewSignal(false),
		browse:    ui.NewSignal(false),
		browseGen: ui.NewSignal(uint64(0)),
		crumbs:    ui.NewScrollState(),
		places:    ui.NewScrollState(),
	}
	state.mounted = h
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
		h.root = ui.Element{}
		if state.generation == generation {
			state.mounted = nil
			state.retire()
		}
	})
	places := func(read func() []Place) ui.Reader[[]Place] {
		return readers.MemoFunc(func() []Place { return readPlaces(read) }, nil)
	}
	homePath := ui.NewMemo(func() string { return prop.ReadText(o.HomePath) })
	shortcuts, favorites, recent := places(o.Shortcuts), places(o.Favorites), places(o.Recent)
	h.homePath = homePath
	h.shortcuts = shortcuts
	h.favorites = favorites
	h.recent = recent
	readers.WatchFunc(func() *view {
		state.version().Get()
		unavailable := g.unavailable()
		if value != nil {
			value.Get()
		}
		return &view{
			title:           prop.ReadText(o.Title),
			contextSubtitle: prop.ReadText(o.ContextSubtitle),
			placeholder:     prop.ReadText(o.Placeholder),
			confirmLabel:    prop.ReadText(o.ConfirmLabel),
			homePath:        homePath.Get(),
			shortcuts:       shortcuts.Get(),
			favorites:       favorites.Get(),
			recent:          recent.Get(),
			label:           prop.ReadText(o.Label),
			readOnly:        prop.ReadBool(o.ReadOnly),
			invalid:         prop.ReadBool(o.Invalid),
			disabled:        unavailable || state.closed,
		}
	}, func(v, prev *view) {
		if !h.alive || state.generation != generation || (h.guard != nil && !h.guard()) {
			if prev == nil {
				v.disabled = true
				v.sess = pickerSession{activeIdx: -1, listing: &emptyListing}
				h.view.Set(v)
			}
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
		v.sess.offerCreate = v.sess.target.NotFound && len(v.sess.items) == 0 && h.folderDraftName(v) != ""
		if v.sess.offerCreate && state.create.Open {
			// Keep the filter intact for Escape, but preview the name that
			// the inline editor will submit.
			if state.validateCreateName(state.create.Draft, v.sess.style) == pathcore.NameOK {
				plan := pathcore.PlanCreateTarget(state.currentDir, state.create.Draft, "", v.sess.style)
				v.sess.target.Path, v.sess.target.Name = plan.FullPath, plan.Name
			} else {
				v.sess.target = resolvedTarget{}
			}
		}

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
	h.style = ui.NewMemo(func() pathcore.Style { return h.view.Get().sess.style })
	h.navDisabled = ui.NewMemo(func() bool { return h.view.Get().disabled || !state.canActivate() })
	h.activePlaceDir = ui.NewMemo(func() placeDirKey {
		v := h.view.Get()
		if v.sess.parts.Query != "" {
			return placeDirKey{style: v.sess.style}
		}
		return placeDirKey{dir: v.sess.parts.Dir, style: v.sess.style}
	})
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

func (h *binding) focusOutside() bool {
	if h.c == nil || !h.root.Valid() {
		return false
	}
	if ui.Untrack(h.root.FocusWithin) {
		return false
	}
	return ui.Untrack(h.c.Root().FocusWithin) || h.c.FocusInOverlay()
}

func (h *binding) focus() {
	if h.allowed() && h.editor != nil && !h.editor.Focused() {
		h.editor.Focus(ui.FocusOptions{PreventScroll: true})
	}
}

func (h *binding) focusAfterAction() {
	if !h.focusOutside() {
		h.focus()
	}
}

func (h *binding) focusAndJump(dir string, style pathcore.Style, valid func() bool) {
	state := h.state
	beforeDir := state.currentDir
	beforeText := state.inputText
	beforeStyle := state.style
	gen := state.generation
	h.focus()
	if !h.editable() || !state.canActivate() || state.generation != gen ||
		state.currentDir != beforeDir || state.inputText != beforeText || state.style != beforeStyle ||
		(valid != nil && !valid()) {
		return
	}
	h.jump(dir, style)
	h.focusAfterAction()
}

func (h *binding) dirEntryStillSelectable(targetPath string, style pathcore.Style, beforeListing *listing) bool {
	state := h.state
	if state.dir.Status != pathcore.LoadReady {
		return false
	}
	if beforeListing != nil && state.listing == beforeListing {
		return true
	}
	for _, e := range state.entries {
		if e.IsDir && !e.Disabled && pathcore.EqualPath(e.Path, targetPath, style) {
			return true
		}
	}
	return false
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
	h.state.relativeBaseDir = relativeBaseFor(ev.Path, h.state.style)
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

type activationGuard struct {
	alive    bool
	refuse   bool
	clicks   int
	resetGen uint64
	myPress  uint64
	pressed  *ui.Signal[bool]
	post     func(func())
	capture  func() func() bool
	valid    func() bool
}

func (g *activationGuard) onPointer(h *binding, ev ui.PointerEvent, disabled bool) {
	switch ev.Kind {
	case ui.PointerPress:
		g.resetGen++
		g.valid = nil
		h.endPress()
		if ev.Button == 0 && h.editable() && !disabled {
			h.pressSeq++
			g.myPress = h.pressSeq
			h.pressOwner = g.myPress
			h.activePress = g.pressed
			if g.pressed != nil {
				g.pressed.Set(true)
			}
			if g.capture != nil {
				g.valid = g.capture()
			}
		} else {
			g.myPress = 0
		}
		g.clicks = ev.Clicks
		g.refuse = true
	case ui.PointerCancel:
		g.resetGen++
		g.myPress = 0
		h.endPress()
		g.refuse = false
		g.clicks = 0
		g.valid = nil
	case ui.PointerRelease:
		refuse := g.myPress == 0 || h.pressOwner != g.myPress || ev.Button != 0
		idleNonPrimary := ev.Button != 0 && g.myPress == 0
		g.myPress = 0
		h.endPress()
		g.resetGen++
		if idleNonPrimary {
			g.refuse = false
			g.clicks = 0
			g.valid = nil
			return
		}
		g.refuse = refuse
		if refuse {
			g.valid = nil
		}
		gen := g.resetGen
		if g.post != nil {
			g.post(func() {
				if g.alive && g.resetGen == gen {
					g.refuse = false
					g.clicks = 0
					g.valid = nil
				}
			})
		}
	}
}

func (g *activationGuard) onKey(h *binding) {
	g.resetGen++
	if g.myPress != 0 {
		if h.pressOwner == g.myPress {
			h.endPress()
		}
		g.myPress = 0
	}
	g.refuse = false
	g.clicks = 0
	g.valid = nil
}

func (g *activationGuard) takeClick() (int, bool) {
	if g.myPress != 0 {
		return 0, false
	}
	blocked := g.refuse
	clicks := g.clicks
	valid := g.valid
	g.refuse = false
	g.clicks = 0
	g.valid = nil
	if blocked || (valid != nil && !valid()) {
		return clicks, false
	}
	return clicks, true
}

func (h *binding) activation(btn ui.Element, pressed *ui.Signal[bool], rowDisabled ui.Reader[bool], capture func() func() bool, run func(int)) {
	visible := btn.InView(ui.InViewOptions{})
	guard := activationGuard{
		alive:   true,
		pressed: pressed,
		post:    h.c.Post,
		capture: capture,
	}
	ui.OnCleanup(func() {
		guard.alive = false
		guard.valid = nil
		if guard.myPress != 0 && h.pressOwner == guard.myPress {
			h.activePress = nil
			h.pressOwner = 0
		}
		guard.myPress = 0
	})
	if rowDisabled != nil {
		readers.WatchBool(rowDisabled.Get, func(dis, _ bool) {
			if dis && guard.myPress != 0 && h.pressOwner == guard.myPress {
				h.endPress()
			}
		})
	}
	btn.OnPointer(func(ev ui.PointerEvent) {
		guard.onPointer(h, ev, rowDisabled != nil && rowDisabled.Peek())
	})
	btn.OnKey(func(ui.KeyEvent) bool { guard.onKey(h); return false })
	btn.OnClick(func() {
		clicks, ok := guard.takeClick()
		if !ok || !visible.Peek() || !h.editable() || (rowDisabled != nil && rowDisabled.Peek()) {
			return
		}
		run(clicks)
		h.commit()
	})
}
