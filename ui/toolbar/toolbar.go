package toolbar

import (
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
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

// Close dismisses open overflow and inline dropdown menus. Hosts retaining
// State across mounts can call Close before unmounting or replacing bound
// content to dismiss active menus even while the toolbar stays mounted.
// Safe to call on nil or outside a window.
func (st *State) Close() {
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
// identity across edits. An unnamed inline item uses its source slot and label.
type Item struct {
	ID          string
	Label       string
	Description string
	Tooltip     string
	Icon        *ui.SVG
	IconBadge   *badge.Item
	Badge       *badge.Item
	Shortcut    *menu.MenuShortcut
	Variant     ItemVariant
	ShowLabel   bool
	Pinned      bool
	Disabled    bool
	Busy        bool
	Danger      bool
	KeepOpen    bool
	// Checked turns the item into a persistent toggle button when non-nil,
	// or an immediate pill switch when paired with Switch: true. Pass a writable
	// *ui.Signal[bool] to allow user edits; a read-only ui.Reader[bool] renders
	// live-synced disabled state.
	Checked  ui.Reader[bool]
	Switch   bool
	Children []menu.MenuGroup
	OnClick  func()
}

// Group clusters related toolbar items separated by visual dividers inline
// and menu separators (with optional group headings) when overflowed.
type Group struct {
	ID    string
	Label string
	Items []Item
}

// Options configures layout, sizing, overflow summarization, and shared
// action dispatch for a Toolbar. Disable the toolbar by chaining native
// Element.Disabled on the returned element or an ancestor, and configure
// reduced motion via theme.WithReducedMotion or motion.Adopt.
type Options struct {
	// FontSize sets the label size used for layout and rendering. Zero uses the body size.
	FontSize        float32
	Label           prop.Text
	MoreLabel       prop.Text
	MoreIcon        *ui.SVG
	MoreBadge       func() *badge.Item
	OverflowSummary OverflowSummary
	Size            theme.ControlSize
	Align           Align
	Chrome          bool // Chrome adds a padded frame around the toolbar.
	// Width sets the overflow budget in DIP when positive. With Chrome,
	// AlignStart wraps the frame within that budget and AlignEnd keeps its full width.
	// A nonpositive Width uses FillWidth and adapts reactively to the toolbar's
	// pre-transform layout box width. In a horizontal ui.Row with siblings,
	// wrap the toolbar in a Grow(1).MinWidth(0) slot or pass a positive Width.
	Width         float32
	MenuWidth     float32
	MenuMaxHeight float32
	OnAction      func(id string)
}

type inlineSlotHandle struct {
	elem    ui.Element
	openSig *ui.Signal[bool]
}

// A trigger survives State.Close. Each popup takes a fresh epoch when it opens.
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
	c                 weak.Pointer[ui.Context]
	state             *State
	opts              Options
	readGroups        func() []Group
	root              ui.Element
	disProbe          ui.Element
	tokens            ui.Reader[*theme.Tokens]
	reduced           ui.Reader[bool]
	dirReader         ui.Reader[ui.Direction]
	winHidden         ui.Reader[bool]
	winSize           ui.Reader[ui.Size]
	rootSize          ui.Reader[ui.Size]
	rootInView        ui.Reader[bool]
	barDisabled       ui.Reader[bool]
	layoutHiddenMemo  *ui.Memo[bool]
	nativeBarDisabled *ui.Memo[bool]
	effDisabled       *ui.Memo[bool]
	readFontSize      *ui.Memo[float32]
	moreSig           *ui.Signal[bool]
	layoutMemo        *ui.Memo[*layoutSnapshot]
	nodeKeysMemo      ui.Reader[[]string]
	moreSlotKeyMemo   *ui.Memo[string]

	core           toolbarcore.State
	measureTable   textmeasure.Table
	moreGenSig     *ui.Signal[uint64]
	activeInline   *ui.Signal[toolbarcore.ItemKey]
	laidOutSig     *ui.Signal[bool]
	alive          bool
	syncingPopups  bool
	hadFocusWithin bool
	prevMoreOpen   bool
	prevMoreFocus  bool
	prevInlineKey  toolbarcore.ItemKey
	inlineHandles  map[string]*inlineSlotHandle
	moreHandle     *ui.MenuParts
}

func (m *toolbarMount) syncUnavailable() bool {
	if !m.alive || m.winHidden.Peek() || m.layoutHiddenMemo.Peek() {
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
		if k != keepKey && h.openSig != nil && h.openSig.Peek() {
			h.openSig.Set(false)
		}
	}
}

func mountToolbar(state *State, readGroups func() []Group, dynamic bool, o Options) ui.Element {
	c := ui.Current()
	if dynamic {
		source := readGroups
		groups := ui.NewMemoFunc(func() *[]Group {
			v := source()
			return &v
		}, nil)
		readGroups = func() []Group { return *groups.Get() }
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
		c:             weak.Make(c),
		state:         state,
		opts:          o,
		readGroups:    readGroups,
		root:          root,
		disProbe:      disProbe,
		tokens:        tokens,
		reduced:       motion.Reduced(false),
		dirReader:     mount.WatchDirection(c, root),
		winHidden:     c.WindowHidden(),
		winSize:       c.Size(),
		rootSize:      root.Size(),
		rootInView:    root.InView(ui.InViewOptions{}),
		barDisabled:   barDisabled,
		moreSig:       moreSig,
		moreGenSig:    ui.NewSignal[uint64](0).OwnedWrite(),
		activeInline:  ui.NewSignal(toolbarcore.ItemKey{}).OwnedWrite(),
		laidOutSig:    ui.NewSignal(false).OwnedWrite(),
		alive:         true,
		inlineHandles: map[string]*inlineSlotHandle{},
	}
	if state != nil {
		m.core.CloseGen = state.peekCloseGen()
	}

	ui.OnCleanup(func() {
		m.alive = false
		m.c = weak.Pointer[ui.Context]{}
		if m.state != nil {
			m.state.Close()
		}
		m.root = ui.Element{}
		m.disProbe = ui.Element{}
		m.moreHandle = nil
		clear(m.inlineHandles)
	})

	// After the first layout commit, if the toolbar mounted inside a hidden
	// ancestor (zero layout height), retire any initial MoreOpen intent without
	// disabling normal visible first frames.
	c.Post(func() {
		if !m.alive {
			return
		}
		c.Post(func() {
			if !m.alive {
				return
			}
			if !m.laidOutSig.Peek() && m.rootSize.Peek().Height <= 0 {
				if m.state != nil {
					m.state.SetMoreOpen(false)
				} else {
					m.moreSig.Set(false)
				}
			}
		})
	})

	readers.WatchBool(func() bool {
		return m.rootSize.Get().Height > 0
	}, func(laidOut, _ bool) {
		if m.alive && laidOut && !m.laidOutSig.Peek() {
			m.laidOutSig.Set(true)
		}
	})

	m.layoutHiddenMemo = ui.NewMemo(func() bool {
		h := m.rootSize.Get().Height
		iv := m.rootInView.Get()
		if m.laidOutSig.Get() {
			return h <= 0 || !iv
		}
		return false
	})

	m.nativeBarDisabled = ui.NewMemo(func() bool {
		return m.winHidden.Get() || m.layoutHiddenMemo.Get()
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
				m.syncingPopups = true
				m.activeInline.Set(toolbarcore.ItemKey{})
				m.closeInlineMenusExcept("")
				m.syncingPopups = false
			}
		})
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
	type dismissKey struct {
		dis          bool
		hasMore      bool
		moreOpen     bool
		inlineKey    toolbarcore.ItemKey
		inlineActive bool
	}
	readers.WatchChange(func() any {
		dis := m.effDisabled.Get()
		sn := m.layoutMemo.Get()
		moreOpen := m.moreSig.Get()
		curInline := m.activeInline.Get()
		inlineOK := false
		if curInline != (toolbarcore.ItemKey{}) {
			if node, kept := sn.inlineByItemKey[curInline]; kept && node.inlineKind == toolbarcore.InlineSubmenu && !itemMeta(node.item).Unavailable() {
				inlineOK = true
			}
		}
		return dismissKey{
			dis:          dis,
			hasMore:      sn.hasMore,
			moreOpen:     moreOpen,
			inlineKey:    curInline,
			inlineActive: inlineOK,
		}
	}, func() {
		if !m.alive || m.syncingPopups {
			return
		}
		sn := m.layoutMemo.Peek()
		curInline := m.activeInline.Peek()
		disNow := m.effDisabled.Peek() && m.syncUnavailable()
		if disNow || !sn.hasMore {
			if m.moreSig.Peek() {
				m.moreSig.Set(false)
			}
		}
		if disNow {
			if curInline != (toolbarcore.ItemKey{}) {
				m.syncingPopups = true
				m.activeInline.Set(toolbarcore.ItemKey{})
				m.closeInlineMenusExcept("")
				m.syncingPopups = false
			}
			return
		}
		if curInline != (toolbarcore.ItemKey{}) {
			node, kept := sn.inlineByItemKey[curInline]
			if !kept || node.inlineKind != toolbarcore.InlineSubmenu || itemMeta(node.item).Unavailable() {
				m.syncingPopups = true
				m.activeInline.Set(toolbarcore.ItemKey{})
				if h := m.inlineHandles[curInline.ElementKey()]; h != nil && h.openSig != nil && h.openSig.Peek() {
					h.openSig.Set(false)
				}
				m.syncingPopups = false
			}
		}
	})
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
