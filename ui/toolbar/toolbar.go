package toolbar

import (
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Align controls horizontal placement of inline items when all items fit
// inside the toolbar's available width.
type Align uint8

const (
	// AlignStart packs items from the inline start edge.
	AlignStart Align = iota
	// AlignEnd packs items against the inline end edge.
	AlignEnd
)

// OverflowSummary controls how hidden item badges are summarized on the
// trailing overflow trigger. Hidden item counts are never combined with
// notification or status counts.
type OverflowSummary uint8

const (
	// OverflowSummaryDot marks the overflow trigger with a semantic dot when
	// at least one hidden enabled item carries a visible badge.
	OverflowSummaryDot OverflowSummary = iota
	// OverflowSummaryNone suppresses automatic badge summarization on the
	// overflow trigger while preserving individual badges inside the menu.
	OverflowSummaryNone
)

// ItemVariant selects the resting visual emphasis of an inline toolbar item.
type ItemVariant uint8

const (
	// VariantQuiet renders a low-emphasis toolbar face with hover and press states.
	VariantQuiet ItemVariant = iota
	// VariantSubtle renders a soft surface fill and hairline border at rest.
	VariantSubtle
	// VariantPrimary highlights the primary action in the toolbar.
	VariantPrimary
	// VariantDanger marks a destructive toolbar action.
	VariantDanger
	// VariantFilter underlines the checked category and sets a trailing badge
	// value as secondary text on the same baseline.
	VariantFilter
)

// State retains per-instance interaction state for one mounted Toolbar,
// including whether its overflow menu is currently open. Callers may pass nil
// when external observation or programmatic dismissal is unnecessary. A zero
// State is safe to use and initializes its internal signals lazily on the UI thread.
type State struct {
	moreOpen *ui.Signal[bool]
	closeSig *ui.Signal[uint64]
	closeGen uint64
}

// NewState constructs a ready-to-use State with initialized internal signals.
// Safe to call outside an active window.
func NewState() *State {
	return &State{
		moreOpen: ui.NewSignal(false),
		closeSig: ui.NewSignal[uint64](0),
	}
}

func (st *State) ensureMoreOpen() *ui.Signal[bool] {
	if st.moreOpen == nil {
		st.moreOpen = ui.NewSignal(false)
	}
	return st.moreOpen
}

func (st *State) ensureCloseSig() *ui.Signal[uint64] {
	if st.closeSig == nil {
		st.closeSig = ui.NewSignal(st.closeGen)
	}
	return st.closeSig
}

func (st *State) peekCloseGen() uint64 {
	if st == nil {
		return 0
	}
	return st.closeGen
}

// IsMoreOpen reports whether the overflow menu is open and registers a reactive
// dependency on the first tracked read. Safe to call on nil or outside a window.
func (st *State) IsMoreOpen() bool {
	if st == nil {
		return false
	}
	return st.ensureMoreOpen().Get()
}

// SetMoreOpen updates whether the overflow menu should be open.
// Safe to call on nil or outside a window.
func (st *State) SetMoreOpen(open bool) {
	if st == nil {
		return
	}
	st.ensureMoreOpen().Set(open)
}

// Dismiss closes open overflow and inline dropdown menus while keeping the
// toolbar state reusable across renders and remounts. Safe on a nil receiver,
// outside a window, and idempotent.
func (st *State) Dismiss() {
	if st == nil {
		return
	}
	moreSig := st.ensureMoreOpen()
	st.closeGen++
	gen := st.closeGen
	cs := st.closeSig

	if moreSig.Peek() {
		moreSig.Set(false)
	}
	if cs != nil {
		cs.Set(gen)
	}
}

// Item describes one command, persistent toggle, immediate switch, or submenu
// inside a Toolbar Group. Use a stable, unique ID for action dispatch and
// identity across edits. An unnamed item uses its source slot and label in both placements.
type Item struct {
	// ID uniquely identifies this item across dynamic edits and is passed to Options.OnAction.
	ID string
	// Label is the visible text (when ShowLabel is true or in overflow), accessible name, and tooltip fallback.
	Label string
	// Description optionally supplies secondary detail copy in the overflow menu and accessible description.
	Description string
	// Tooltip optionally overrides the hover tooltip shown on the inline toolbar button.
	Tooltip string
	// Icon optionally renders the item's SVG glyph inline and in the overflow menu.
	Icon *ui.SVG
	// IconBadge overlays a compact indicator onto Icon. Text pills and larger
	// counts occupy a separate inline slot.
	IconBadge *badge.Item
	// Badge optionally renders a trailing pill or indicator inline and in the overflow menu.
	Badge *badge.Item
	// Shortcut optionally displays a decorative shortcut hint and attaches accessibility metadata.
	Shortcut *menu.MenuShortcut
	// Variant selects the inline visual treatment; zero defaults to VariantQuiet.
	Variant ItemVariant
	// ShowLabel displays Label beside Icon on the inline row instead of collapsing to an icon-only button.
	ShowLabel bool
	// Pinned keeps the item inline ahead of unpinned items when available width forces trailing overflow.
	Pinned bool
	// Disabled marks the item unavailable inline and in the overflow menu.
	Disabled bool
	// Busy displays a busy state and blocks activation while work is in progress.
	Busy bool
	// Danger applies destructive semantic styling to the item.
	Danger bool
	// KeepOpen leaves the overflow menu open after activating this leaf item.
	KeepOpen bool
	// Checked turns the item into a persistent toggle button when non-nil,
	// or an immediate pill switch when paired with Switch: true. Pass a writable
	// *ui.Signal[bool] to allow user edits; a read-only ui.Reader[bool] renders
	// live-synced disabled state.
	Checked ui.Reader[bool]
	// Switch renders Checked as an immediate pill switch and keeps the overflow menu open on toggle.
	Switch bool
	// Children opens a dropdown inline or cascading submenu in overflow when non-empty, taking precedence over Checked.
	Children []menu.MenuGroup
	// OnClick optionally runs when this leaf item is activated, before Options.OnAction.
	OnClick func()
}

// Group clusters related toolbar items separated by visual dividers inline
// and menu separators (with optional group headings) when overflowed.
type Group struct {
	// ID uniquely identifies this group among sibling groups.
	ID string
	// Label optionally renders a group heading when items from this group overflow into More.
	Label string
	// Items lists the commands, toggles, switches, and submenus belonging to this group.
	Items []Item
}

// Options configures layout, sizing, overflow summarization, and shared
// action dispatch for a Toolbar. Disable the toolbar by chaining native
// Element.Disabled on the returned element or an ancestor, and configure
// reduced motion via theme.WithReducedMotion or motion.Adopt.
type Options struct {
	// FontSize sets the label size used for layout and rendering. Zero uses the body size.
	FontSize float32
	// Label sets the accessible name of the RoleToolbar container.
	Label prop.Text
	// MoreLabel overrides the accessible name and tooltip of the overflow trigger button; empty uses a localized default.
	MoreLabel prop.Text
	// MoreIcon overrides the default trailing overflow button SVG glyph when non-nil.
	MoreIcon *ui.SVG
	// MoreBadge optionally overrides the automatic overflow badge summary on the More trigger button.
	MoreBadge func() *badge.Item
	// OverflowSummary controls automatic severity dot summarization on More; zero defaults to OverflowSummaryDot.
	OverflowSummary OverflowSummary
	// Size selects the shared control height and icon metrics; zero defaults to theme.ControlMedium.
	Size theme.ControlSize
	// Align chooses leading or trailing alignment within the available width; zero defaults to AlignStart.
	Align Align
	// Chrome adds a padded frame around the toolbar.
	Chrome bool
	// Width sets the overflow budget in DIP when positive. With Chrome,
	// AlignStart wraps the frame within that budget and AlignEnd keeps its full width.
	// A nonpositive Width uses FillWidth and adapts reactively to the toolbar's
	// pre-transform layout box width. In a horizontal ui.Row with siblings,
	// wrap the toolbar in a Grow(1).MinWidth(0) slot or pass a positive Width.
	Width float32
	// MenuWidth sets an explicit overflow and dropdown popup width in DIP when positive; zero auto-sizes.
	MenuWidth float32
	// MenuMaxHeight caps popup scroll height in DIP when positive; zero uses the default menu height limit.
	MenuMaxHeight float32
	// OnAction runs once per confirmed leaf activation, after any Item.OnClick.
	// It receives the Item.ID or nested menu.Entry.ID, including the empty
	// string for anonymous items, both inline and in the overflow menu.
	OnAction func(id string)
}

type inlineSlotHandle struct {
	elem    ui.Element
	openSig *ui.Signal[bool]
	desired bool
}

// A trigger survives State.Dismiss. Each popup takes a fresh epoch when it opens.
type popupEpoch struct {
	closeGen uint64
}

func (e *popupEpoch) capture(host *State) {
	e.closeGen = host.peekCloseGen()
}

func (e popupEpoch) generationsMatch(core *toolbarcore.State, host *State) bool {
	return core.CheckEpoch(0, e.closeGen, host != nil, host.peekCloseGen())
}

// Toolbar renders a single-line native RoleToolbar with horizontal roving
// focus, folding non-fitting items from the trailing end into a rich overflow
// menu. Both inline items and overflow menu entries operate on the same
// caller-owned state and callbacks without index-based aliasing. A nil state
// uses element-local fallback state scoped to the mounted toolbar lifetime.
func Toolbar[V ui.ListValue[Group]](state *State, groups V, o Options) ui.Element {
	read, dynamic := readers.CloneSource(groups, cloneGroupsTopLevel)
	return mountToolbar(state, read, dynamic, o)
}

type toolbarMount struct {
	c            weak.Pointer[ui.Context]
	state        *State
	opts         Options
	readGroups   func() []Group
	root         ui.Element
	disProbe     ui.Element
	tokens       ui.Reader[*theme.Tokens]
	reduced      ui.Reader[bool]
	dirReader    ui.Reader[ui.Direction]
	availability *overlay.AvailabilityGate
	winSize      ui.Reader[ui.Size]
	rootSize     ui.Reader[ui.Size]
	firstContent ui.Reader[bool]

	barDisabled ui.Reader[bool]

	nativeBarDisabled *ui.Memo[bool]
	effDisabled       *ui.Memo[bool]
	readFontSize      *ui.Memo[float32]
	moreSig           *ui.Signal[bool]
	layoutMemo        *ui.Memo[*layoutSnapshot]
	nodeKeysMemo      ui.Reader[[]string]
	moreSlotKeyMemo   *ui.Memo[string]

	core         toolbarcore.State
	measureTable textmeasure.Table
	moreGenSig   *ui.Signal[uint64]
	activeInline *ui.Signal[toolbarcore.ItemKey]

	alive          bool
	hadFocusWithin bool
	prevMoreOpen   bool
	prevMoreFocus  bool
	prevInlineKey  toolbarcore.ItemKey
	inlineHandles  map[string]*inlineSlotHandle
	moreHandle     *ui.MenuParts
}

func (m *toolbarMount) syncUnavailable() bool {
	if !m.alive {
		return true
	}
	a := m.availability.Peek()
	if a.Hidden || (!a.BeforeLayout && !a.InView) {
		return true
	}
	ui.Flush()
	if !m.root.Valid() || !m.disProbe.Valid() {
		return true
	}
	return paintutil.DisabledNow(m.root, m.disProbe)
}

func (m *toolbarMount) blockTrigger(blocked *bool) {
	*blocked = true
	if c := m.c.Value(); c != nil {
		c.Post(func() {
			if m.alive {
				*blocked = false
			}
		})
	}
}

func (m *toolbarMount) closeInlineMenusExcept(keepKey string) {
	for k, h := range m.inlineHandles {
		if k != keepKey && h.openSig != nil {
			h.desired = false
			if h.openSig.Peek() {
				h.openSig.Set(false)
			}
		}
	}
}

func (m *toolbarMount) handleRovingKey(k ui.KeyEvent) bool {
	if !m.alive || k.Mods != 0 {
		return false
	}
	key := k.Key
	if key != ui.KeyLeft && key != ui.KeyRight && key != ui.KeyHome && key != ui.KeyEnd {
		return false
	}
	if !m.root.Valid() || !ui.Untrack(m.root.FocusWithin) || m.syncUnavailable() {
		return false
	}
	sn := m.layoutMemo.Peek()
	var first, last, prev, next ui.Element
	found := false
	for i := 0; i <= len(sn.nodes); i++ {
		var el ui.Element
		if i < len(sn.nodes) {
			nd := sn.nodes[i]
			if nd.kind != inlineNodeItem || itemMeta(nd.item).Unavailable() {
				continue
			}
			h := m.inlineHandles[nd.key]
			if h == nil || !h.elem.Valid() {
				continue
			}
			el = h.elem
		} else if sn.hasMore && m.moreHandle != nil && m.moreHandle.Trigger.Valid() && !m.effDisabled.Peek() {
			el = m.moreHandle.Trigger
		} else {
			break
		}
		if !first.Valid() {
			first = el
		}
		if found && !next.Valid() {
			next = el
		}
		if ui.Untrack(el.Focused) {
			found = true
			prev = last
		}
		last = el
	}
	if !found {
		return false
	}
	if m.dirReader.Peek() == ui.RightToLeft {
		switch key {
		case ui.KeyLeft:
			key = ui.KeyRight
		case ui.KeyRight:
			key = ui.KeyLeft
		}
	}
	var target ui.Element
	switch key {
	case ui.KeyRight:
		if next.Valid() {
			target = next
		} else {
			target = first
		}
	case ui.KeyLeft:
		if prev.Valid() {
			target = prev
		} else {
			target = last
		}
	case ui.KeyHome:
		target = first
	case ui.KeyEnd:
		target = last
	}
	target.Focus(ui.FocusOptions{FocusVisible: true})
	return true
}

func mountToolbar(state *State, readGroups func() []Group, dynamic bool, o Options) ui.Element {
	c := ui.Current()
	// Start tracking held keys before the first event so a redirected Enter
	// onto a newly mounted leaf item cannot be mistaken for assistive activation.
	ui.Untrack(c.KeysDown)
	if dynamic {
		readGroups = readers.MemoFunc(readGroups, nil).Get
	}

	root := ui.Row().Style(
		s.MinWidth(0),
		s.Align(s.Center),
		s.Gap(toolbarcore.ItemGap),
	).Role(ui.RoleToolbar).FocusGroup(ui.Horizontal)
	if o.Label != nil {
		root.Label(func() string {
			if label := o.Label(); label != "" {
				return label
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "toolbarLabel", nil)
		})
	} else {
		root.Label(func() string {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "toolbarLabel", nil)
		})
	}

	tokens := paintutil.ObserveTheme(root)
	disProbe, _ := paintutil.PassiveLeaf(root, paintutil.WatchDisabledStyle)
	disSize := disProbe.Size()
	barDisabled := ui.NewMemo(func() bool {
		return disSize.Get().Width > 0
	})

	moreSig := ui.NewSignal(false).OwnedWrite()
	if state != nil {
		moreSig = state.ensureMoreOpen()
		state.ensureCloseSig()
	}

	m := &toolbarMount{
		c:          weak.Make(c),
		state:      state,
		opts:       o,
		readGroups: readGroups,
		root:       root,
		disProbe:   disProbe,
		tokens:     tokens,
		reduced:    motion.Reduced(),
		dirReader:  mount.WatchDirection(c, root),

		winSize:  c.Size(),
		rootSize: root.Size(),

		barDisabled:  barDisabled,
		moreSig:      moreSig,
		moreGenSig:   ui.NewSignal[uint64](0).OwnedWrite(),
		activeInline: ui.NewSignal(toolbarcore.ItemKey{}).OwnedWrite(),

		alive:         true,
		inlineHandles: map[string]*inlineSlotHandle{},
	}
	if state != nil {
		m.core.CloseGen = state.peekCloseGen()
		mount.Bind(state, (*State).Dismiss)
	}
	root.OnKey(func(k ui.KeyEvent) bool {
		return m.handleRovingKey(k)
	})

	ui.OnCleanup(func() {
		m.alive = false
		m.c = weak.Pointer[ui.Context]{}
		m.root = ui.Element{}
		m.disProbe = ui.Element{}
		m.moreHandle = nil
		clear(m.inlineHandles)
	})

	m.availability = overlay.TrackAvailability(root, barDisabled, nil)
	m.nativeBarDisabled = ui.NewMemo(func() bool {
		a := m.availability.Get()
		return a.Hidden || (!a.BeforeLayout && !a.InView)
	})
	m.effDisabled = ui.NewMemo(func() bool {
		return m.nativeBarDisabled.Get() || m.barDisabled.Get()
	})
	m.readFontSize = ui.NewMemo(func() float32 {
		return toolbarcore.NormalizeFontSize(m.opts.FontSize, m.tokens.Get().Typography.Body)
	})

	if state != nil {
		closeSig := state.ensureCloseSig()
		readers.WatchUint64(closeSig.Get, func(_, _ uint64) {
			if !m.alive {
				return
			}
			liveCloseGen := state.peekCloseGen()
			reopenMore := liveCloseGen != m.core.CloseGen && m.moreSig.Peek()
			m.core.SyncHost(false, true, true, liveCloseGen)
			// Close and reopen in one event can leave both open signals true.
			// Replace the old popup and its pending presses without remounting inline items.
			if reopenMore {
				m.moreGenSig.Set(m.moreGenSig.Peek() + 1)
			}
			if m.activeInline.Peek() != (toolbarcore.ItemKey{}) {
				m.clearInline()
				m.closeInlineMenusExcept("")
			}
		})
	}

	if dynamic && toolbarcore.SanitizePositiveWidth(o.Width) == 0 {
		m.bindFirstContentFrame()
	}
	m.layoutMemo = ui.NewMemoFunc(func() *layoutSnapshot { return m.computeLayoutSnapshot() }, nil)
	m.applyRootStyle()
	m.bindDismissWatch()
	m.bindFocusWithinWatch()

	m.nodeKeysMemo = readers.MemoFunc(func() []string {
		return m.layoutMemo.Get().nodeKeys
	}, equalStringSlices)

	m.moreSlotKeyMemo = ui.NewMemo(func() string {
		if !m.layoutMemo.Get().hasMore {
			return ""
		}
		return toolbarcore.MoreElementKey(m.moreGenSig.Get())
	})

	root.Children(func() {
		mount.ForStrings(m.nodeKeysMemo.Get, func(k string) { m.mountInlineNode(k) })
		ui.DynamicOn(m.moreSlotKeyMemo.Get, func(k string) { m.mountMoreSlot(k) })
		m.bindFocusRecovery()
	})

	return root
}

func (m *toolbarMount) bindDismissWatch() {
	readers.WatchBool(func() bool {
		if !m.moreSig.Get() {
			return false
		}
		// A window-width estimate cannot rule out overflow in a narrow parent.
		if readers.Flag(m.firstContent) {
			// The previous empty frame can also report the toolbar out of view.
			return m.barDisabled.Get()
		}
		measured := toolbarcore.SanitizePositiveWidth(m.opts.Width) > 0 || !m.availability.Get().BeforeLayout
		return m.effDisabled.Get() || (measured && !m.layoutMemo.Get().hasMore)
	}, func(dismiss, _ bool) {
		if dismiss && m.alive && (!m.layoutMemo.Peek().hasMore || m.syncUnavailable()) {
			m.moreSig.Set(false)
		}
	})
	readers.WatchBool(func() bool {
		key := m.activeInline.Get()
		if key == (toolbarcore.ItemKey{}) {
			return false
		}
		node := m.layoutMemo.Get().nodeByKey[key.ElementKey()]
		return node == nil || node.inlineKind != toolbarcore.InlineSubmenu || itemMeta(node.item).Unavailable() || m.effDisabled.Get()
	}, func(dismiss, _ bool) {
		if !dismiss || !m.alive {
			return
		}
		m.clearInline()
		m.closeInlineMenusExcept("")
	})
}

func (m *toolbarMount) hasFocusTarget() bool {
	c := m.c.Value()
	return c.FocusInOverlay() || ui.Untrack(c.Root().FocusWithin)
}

func (m *toolbarMount) bindFocusWithinWatch() {
	ui.Watch(m.root.FocusWithin, func(in, _ bool) {
		if !m.alive {
			return
		}
		if in {
			m.hadFocusWithin = true
			return
		}
		if !m.hadFocusWithin || m.moreSig.Peek() || m.activeInline.Peek() != (toolbarcore.ItemKey{}) {
			return
		}
		if m.hasFocusTarget() {
			m.hadFocusWithin = false
			return
		}
		// Defer clearing hadFocusWithin so a synchronous unmount/disable inside
		// the current flush still sees hadFocusWithin == true for recovery.
		if c := m.c.Value(); c != nil {
			c.Post(func() {
				if !m.alive || !m.root.Valid() {
					return
				}
				if !ui.Untrack(m.root.FocusWithin) && !m.moreSig.Peek() && m.activeInline.Peek() == (toolbarcore.ItemKey{}) {
					m.hadFocusWithin = false
				}
			})
		}
	})
}

func (m *toolbarMount) clearInline() {
	m.activeInline.Set(toolbarcore.ItemKey{})
}
