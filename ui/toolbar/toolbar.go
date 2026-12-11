package toolbar

import (
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/menu"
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
// State is safe to use and initializes its internal signals lazily.
type State struct {
	MoreOpen *ui.Signal[bool]

	mu       sync.Mutex
	closeSig *ui.Signal[uint64]
	closeGen uint64
}

// NewState constructs a ready-to-use State with an initialized MoreOpen signal.
// Safe to call outside an active window.
func NewState() *State {
	return &State{
		MoreOpen: ui.NewSignal(false),
		closeSig: ui.NewSignal[uint64](0),
	}
}

func (st *State) ensureMoreOpen() *ui.Signal[bool] {
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.MoreOpen == nil {
		st.MoreOpen = ui.NewSignal(false)
	}
	return st.MoreOpen
}

func (st *State) ensureCloseSig() *ui.Signal[uint64] {
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closeSig == nil {
		st.closeSig = ui.NewSignal(st.closeGen)
	}
	return st.closeSig
}

func (st *State) peekCloseGen() uint64 {
	if st == nil {
		return 0
	}
	st.mu.Lock()
	defer st.mu.Unlock()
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
	st.mu.Lock()
	if st.MoreOpen == nil {
		st.MoreOpen = ui.NewSignal(false)
	}
	moreSig := st.MoreOpen
	st.closeGen++
	gen := st.closeGen
	cs := st.closeSig
	st.mu.Unlock()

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
	IconBadge   *badge.Options
	Badge       *badge.Options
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
// action dispatch for a Toolbar. Optional *Func fields override their static
// counterparts reactively when non-nil.
type Options struct {
	// StateFunc optionally supplies the active *State reactively when non-nil,
	// overriding the state argument passed to Toolbar.
	StateFunc func() *State
	// FontSize sets the label size used for layout and rendering. Zero uses the body size.
	FontSize            float32
	FontSizeFunc        func() float32
	Label               string
	LabelFunc           func() string
	MoreLabel           string
	MoreLabelFunc       func() string
	MoreIcon            *ui.SVG
	MoreIconFunc        func() *ui.SVG
	MoreBadge           *badge.Options
	MoreBadgeFunc       func() *badge.Options
	OverflowSummary     OverflowSummary
	OverflowSummaryFunc func() OverflowSummary
	Size                theme.ControlSize
	SizeFunc            func() theme.ControlSize
	Align               Align
	AlignFunc           func() Align
	Chrome              bool // Chrome adds a padded frame around the toolbar.
	ChromeFunc          func() bool
	Disabled            bool
	DisabledFunc        func() bool
	ReduceMotion        bool
	ReduceMotionFunc    func() bool
	// Width sets the overflow budget in DIP when positive. With Chrome,
	// AlignStart wraps the frame within that budget and AlignEnd keeps its full width.
	// A nonpositive Width uses FillWidth and adapts reactively to the toolbar's
	// pre-transform layout box width. In a horizontal ui.Row with siblings,
	// wrap the toolbar in a Grow(1).MinWidth(0) slot or pass a positive Width.
	Width             float32
	WidthFunc         func() float32
	MenuWidth         float32
	MenuWidthFunc     func() float32
	MenuMaxHeight     float32
	MenuMaxHeightFunc func() float32
	OnAction          func(id string)
	OnActionFunc      func() func(id string)
}

type inlineNodeKind uint8

const (
	inlineNodeDivider inlineNodeKind = iota
	inlineNodeItem
)

type inlineNodeSnap struct {
	key        string
	kind       inlineNodeKind
	itemKey    toolbarcore.ItemKey
	flatIdx    int
	groupIdx   int
	itemIdx    int
	width      float32
	compact    bool
	item       Item
	inlineKind toolbarcore.InlineItemKind
}

type foldedItemSnap struct {
	key      string
	itemKey  toolbarcore.ItemKey
	flatIdx  int
	groupIdx int
	itemIdx  int
	item     Item
}

type foldedGroupSnap struct {
	key       string
	label     string
	separator bool
	leadSlot  bool
	items     []foldedItemSnap
}

type layoutSnapshot struct {
	hostGen          uint64
	budget           float32
	moreW            float32
	collapseChrome   bool
	hasMore          bool
	nodes            []inlineNodeSnap
	nodeKeys         []string
	nodeByKey        map[string]inlineNodeSnap
	inlineByItemKey  map[toolbarcore.ItemKey]inlineNodeSnap
	foldedGroups     []foldedGroupSnap
	foldedGroupByKey map[string]foldedGroupSnap
	foldedItemByKey  map[string]foldedItemSnap
	foldedByItemKey  map[toolbarcore.ItemKey]foldedItemSnap
}

type inlineSlotHandle struct {
	itemKey toolbarcore.ItemKey
	flatIdx int
	elem    ui.Element
	openSig *ui.Signal[bool]
	parts   *ui.MenuParts
}

// Toolbar renders a single-line native RoleToolbar with horizontal roving
// focus, folding non-fitting items from the trailing end into a rich overflow
// menu. Both inline items and overflow menu entries operate on the same
// caller-owned state and callbacks without index-based aliasing. A nil state
// uses element-local fallback state scoped to the mounted toolbar lifetime.
func Toolbar[V ui.ListValue[Group]](state *State, groups V, o Options) ui.Element {
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	var stateReader ui.Reader[*State]
	if o.StateFunc != nil {
		stateReader = ui.NewMemo(o.StateFunc)
	} else {
		stateReader = ui.NewSignal(state)
	}

	readGroups, _ := groupsSource[V](groups)
	readFontSizeOpt, _ := optFloat32(o.FontSize, o.FontSizeFunc)
	readLabelRaw, _ := optString(o.Label, o.LabelFunc)
	readMoreLabel, _ := optString(o.MoreLabel, o.MoreLabelFunc)
	readMoreIcon, _ := optSVG(o.MoreIcon, o.MoreIconFunc)
	readMoreBadge, _ := optBadge(o.MoreBadge, o.MoreBadgeFunc)
	readSummary, _ := optOverflowSummary(o.OverflowSummary, o.OverflowSummaryFunc)
	readSize, _ := optControlSize(o.Size, o.SizeFunc)
	readAlign, _ := optAlign(o.Align, o.AlignFunc)
	readChrome, _ := optBool(o.Chrome, o.ChromeFunc)
	readDisOpt, disOptDyn := optBool(o.Disabled, o.DisabledFunc)
	reduced := combineReduce(o.ReduceMotion, o.ReduceMotionFunc)
	readWidthOpt, _ := optFloat32(o.Width, o.WidthFunc)
	readMenuWidth, _ := optFloat32(o.MenuWidth, o.MenuWidthFunc)
	readMenuMaxHeight, _ := optFloat32(o.MenuMaxHeight, o.MenuMaxHeightFunc)
	readOnAction := optActionFn(o.OnAction, o.OnActionFunc)

	readBarLabel := ui.NewMemo(func() string {
		if l := readLabelRaw(); l != "" {
			return l
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "toolbarLabel", nil)
	})

	root := ui.Row().Style(
		s.MinWidth(0),
		s.Align(s.Center),
		s.Gap(toolbarcore.ItemGap),
	).Role(ui.RoleToolbar).Label(readBarLabel.Get).FocusGroup(ui.Horizontal)
	if disOptDyn {
		root.AccessDisabled(readDisOpt)
	} else if o.Disabled {
		root.AccessDisabled(true)
	}

	rootProbe := attachHostProbe(root, nil)
	tokens := rootProbe.Tokens()
	dirReader := watchElementDir(c, root)
	winHidden := c.WindowHidden()
	winSize := c.Size()
	rootSize := root.Size()
	rootInView := root.InView(ui.InViewOptions{})

	var (
		core           toolbarcore.State
		measureTable   textmeasure.Table
		curHost        = ui.Untrack(stateReader.Get)
		localMoreOpen  = ui.NewSignal(false).OwnedWrite()
		hostGenSig     = ui.NewSignal[uint64](0).OwnedWrite()
		activeInline   = ui.NewSignal(toolbarcore.ItemKey{}).OwnedWrite()
		laidOutSig     = ui.NewSignal(false).OwnedWrite()
		syncingPopups  bool
		hadFocusWithin bool
		prevMoreOpen   bool
		prevMoreFocus  bool
		prevInlineKey  toolbarcore.ItemKey
		inlineHandles  = map[string]*inlineSlotHandle{}
		moreHandle     *ui.MenuParts
	)

	if curHost != nil {
		curHost.ensureMoreOpen()
		curHost.ensureCloseSig()
		core.CloseGen = curHost.peekCloseGen()
	}

	// Retire host State on unmount or StateFunc swap.
	if o.StateFunc != nil {
		mount.BindReader(stateReader, (*State).Close)
	} else if state != nil {
		mount.Bind(state, (*State).Close)
	}

	// After the first layout commit, if the toolbar mounted inside a hidden
	// ancestor (zero layout height), retire any initial MoreOpen intent without
	// disabling normal visible first frames.
	c.Post(func() {
		if !alive {
			return
		}
		c.Post(func() {
			if !alive {
				return
			}
			if !laidOutSig.Peek() && rootSize.Peek().Height <= 0 {
				if st := stateReader.Peek(); st != nil {
					st.SetMoreOpen(false)
				}
				localMoreOpen.Set(false)
			}
		})
	})

	ui.Watch(rootSize.Get, func(sz, _ ui.Size) {
		if !alive {
			return
		}
		if sz.Height > 0 && !laidOutSig.Peek() {
			laidOutSig.Set(true)
		}
	})

	layoutHiddenMemo := ui.NewMemo(func() bool {
		h := rootSize.Get().Height
		iv := rootInView.Get()
		if laidOutSig.Get() {
			return h <= 0 || !iv
		}
		return false
	})

	nativeBarDisabled := ui.NewMemo(func() bool {
		return readDisOpt() || winHidden.Get() || layoutHiddenMemo.Get()
	})
	effDisabled := ui.NewMemo(func() bool {
		return nativeBarDisabled.Get() || rootProbe.Disabled().Get()
	})
	syncUnavailable := func() bool {
		if ui.Untrack(readDisOpt) || winHidden.Peek() || ui.Untrack(layoutHiddenMemo.Get) || rootProbe.SyncDisabled() {
			return true
		}
		return false
	}

	readFontSize := ui.NewMemo(func() float32 {
		return toolbarcore.NormalizeFontSize(readFontSizeOpt(), tokens.Get().Typography.Body)
	})

	activeMoreSig := ui.NewMemo(func() *ui.Signal[bool] {
		if st := stateReader.Get(); st != nil {
			return st.ensureMoreOpen()
		}
		return localMoreOpen
	})

	// Reconcile StateFunc swaps and State.Close() generation bumps.
	ui.Watch(func() [2]any {
		st := stateReader.Get()
		var cg uint64
		if st != nil {
			cg = st.ensureCloseSig().Get()
		}
		return [2]any{st, cg}
	}, func(_ [2]any, _ [2]any) {
		if !alive {
			return
		}
		st := stateReader.Peek()
		hostChanged := st != curHost
		hadHost := curHost != nil
		var liveCloseGen uint64
		if st != nil {
			st.ensureMoreOpen()
			liveCloseGen = st.peekCloseGen()
		}
		core.SyncHost(hostChanged, hadHost, st != nil, liveCloseGen)
		curHost = st
		if hostChanged {
			hostGenSig.Set(core.HostGen)
		}
		if hostChanged || activeInline.Peek() != (toolbarcore.ItemKey{}) {
			syncingPopups = true
			activeInline.Set(toolbarcore.ItemKey{})
			for _, h := range inlineHandles {
				if h.openSig != nil && h.openSig.Peek() {
					h.openSig.Set(false)
				}
			}
			syncingPopups = false
		}
		if st == nil {
			localMoreOpen.Set(false)
		}
	})

	// Compute partition layout snapshot reactively via toolbarcore.Layout.
	layoutMemo := ui.NewMemoFunc(func() layoutSnapshot {
		tok := tokens.Get()
		vg := readGroups()
		grps := vg.groups
		hGen := hostGenSig.Get()
		explicitW := toolbarcore.SanitizePositiveWidth(readWidthOpt())
		var boundsW float32
		if explicitW <= 0 {
			boundsW = rootSize.Get().Width
		}
		wW := winSize.Get().Width
		sz := readSize()
		chrome := readChrome()
		fs := readFontSize.Get()

		budgetRes := core.ResolveBudget(toolbarcore.BudgetInput{
			ExplicitWidth: explicitW,
			BoundsW:       boundsW,
			WindowW:       wW,
			ControlHeight: sz.Height(),
			Chrome:        chrome,
		})
		partitionToolbar(c, &measureTable, tok, &core.Layout, grps, budgetRes.Budget, budgetRes.MoreW, fs, sz)
		layout := &core.Layout

		focusID := core.FocusKey.ID
		if ik := activeInline.Peek(); ik.ID != "" {
			focusID = ik.ID
		}
		core.SlotIndex.IndexInlineSlots(layout, focusID, func(gi, ii int) string {
			return grps[gi].Items[ii].ID
		})
		defer core.SlotIndex.Reset()

		nodes := make([]inlineNodeSnap, 0, len(grps)*2)
		nodeKeys := make([]string, 0, len(grps)*2)
		nodeByKey := make(map[string]inlineNodeSnap, len(grps)*2)
		inlineByItemKey := make(map[toolbarcore.ItemKey]inlineNodeSnap, len(grps)*2)

		var sepTracker toolbarcore.GroupSeparatorTracker
		for gi := range layout.GroupCount() {
			span := layout.Group(gi)
			grp := &grps[gi]
			if _, sep, seq := sepTracker.Next(span.Kept() > 0); sep {
				k := toolbarcore.ScopedKey("sep", grp.ID, seq)
				sn := inlineNodeSnap{key: k, kind: inlineNodeDivider}
				nodes = append(nodes, sn)
				nodeKeys = append(nodeKeys, k)
				nodeByKey[k] = sn
			}
			for ii := range span.Count {
				flatIdx := span.Start + ii
				fit := layout.Item(flatIdx)
				if !fit.Kept {
					continue
				}
				src := grp.Items[ii]
				ik := toolbarcore.InlineItemKey(hGen, src.ID, src.Label, flatIdx, core.SlotIndex.FirstSlot(src.ID))
				if fit.Compact {
					src.ShowLabel = false
				}
				k := ik.ElementKey()
				sn := inlineNodeSnap{
					key:        k,
					kind:       inlineNodeItem,
					itemKey:    ik,
					flatIdx:    flatIdx,
					groupIdx:   gi,
					itemIdx:    ii,
					width:      fit.Width,
					compact:    fit.Compact,
					item:       src,
					inlineKind: itemMeta(src).InlineKind(),
				}
				nodes = append(nodes, sn)
				nodeKeys = append(nodeKeys, k)
				nodeByKey[k] = sn
				inlineByItemKey[ik] = sn
			}
		}

		hasMore := layout.HasOverflow()
		var foldedGroups []foldedGroupSnap
		var foldedGroupByKey map[string]foldedGroupSnap
		var foldedItemByKey map[string]foldedItemSnap
		var foldedByItemKey map[toolbarcore.ItemKey]foldedItemSnap

		if hasMore {
			core.OverflowGroups.Reset()
			core.OverflowItems.Reset()
			defer core.OverflowGroups.Reset()
			defer core.OverflowItems.Reset()

			foldedGroups = make([]foldedGroupSnap, 0, layout.GroupCount())
			foldedGroupByKey = make(map[string]foldedGroupSnap, layout.GroupCount())
			foldedItemByKey = make(map[string]foldedItemSnap, 8)
			foldedByItemKey = make(map[toolbarcore.ItemKey]foldedItemSnap, 8)

			var ovfSep toolbarcore.GroupSeparatorTracker
			for gi := range layout.GroupCount() {
				span := layout.Group(gi)
				show, sep, _ := ovfSep.Next(span.Folded > 0)
				if !show {
					continue
				}
				grp := &grps[gi]
				gKey := toolbarcore.EncodeScopedKey("ovf-grp", core.OverflowGroups.Next(grp.ID))
				leadSlot := toolbarcore.GroupUsesLeadingSlot(layout, gi, func(ii int) bool {
					return itemMeta(grp.Items[ii]).UsesLeadingSlot()
				})
				fItems := make([]foldedItemSnap, 0, span.Folded)
				for ii := range span.Count {
					flatIdx := span.Start + ii
					if layout.Item(flatIdx).Kept {
						continue
					}
					src := grp.Items[ii]
					ik := toolbarcore.InlineItemKey(hGen, src.ID, src.Label, flatIdx, core.SlotIndex.FirstSlot(src.ID))
					iKey := toolbarcore.EncodeScopedKey("ovf-item", core.OverflowItems.Next(src.ID))
					fi := foldedItemSnap{
						key:      iKey,
						itemKey:  ik,
						flatIdx:  flatIdx,
						groupIdx: gi,
						itemIdx:  ii,
						item:     src,
					}
					fItems = append(fItems, fi)
					foldedItemByKey[iKey] = fi
					foldedByItemKey[ik] = fi
				}
				fg := foldedGroupSnap{
					key:       gKey,
					label:     grp.Label,
					separator: sep,
					leadSlot:  leadSlot,
					items:     fItems,
				}
				foldedGroups = append(foldedGroups, fg)
				foldedGroupByKey[gKey] = fg
			}
		}

		return layoutSnapshot{
			hostGen:          hGen,
			budget:           budgetRes.Budget,
			moreW:            budgetRes.MoreW,
			collapseChrome:   budgetRes.CollapseChrome,
			hasMore:          hasMore,
			nodes:            nodes,
			nodeKeys:         nodeKeys,
			nodeByKey:        nodeByKey,
			inlineByItemKey:  inlineByItemKey,
			foldedGroups:     foldedGroups,
			foldedGroupByKey: foldedGroupByKey,
			foldedItemByKey:  foldedItemByKey,
			foldedByItemKey:  foldedByItemKey,
		}
	}, nil)

	root.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		sn := layoutMemo.Get()
		fs := readFontSize.Get()
		explicitW := toolbarcore.SanitizePositiveWidth(readWidthOpt())
		align := readAlign()
		chrome := readChrome()

		attrs := []s.Attr{s.FontSize(fs)}
		if explicitW > 0 {
			if chrome && align == AlignStart {
				attrs = append(attrs, s.MaxWidth(explicitW), s.AlignSelf(s.Start), s.NoShrink(true))
			} else {
				attrs = append(attrs, s.Width(explicitW), s.NoShrink(true))
			}
		} else {
			attrs = append(attrs, s.Width(s.Fill))
		}
		if align == AlignEnd {
			attrs = append(attrs, s.Justify(s.End))
		}
		if chrome {
			attrs = append(attrs,
				s.Radius(theme.OuterRadius(tok.Radius.Control, 2)),
				s.Background(tok.Surface.Base),
			)
			if sn.collapseChrome {
				attrs = append(attrs, s.Padding(0), s.BorderWidth(0), s.BorderColor(tok.Border.Subtle))
			} else {
				attrs = append(attrs, s.Padding(3), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Border.Subtle))
			}
		}
		return s.Of(attrs...)
	}))

	// Dismiss open popups when disabled, hidden, overflow disappears, or active inline folds/disables.
	type dismissEnv struct {
		dis          bool
		hasMore      bool
		moreOpen     bool
		inlineKey    toolbarcore.ItemKey
		inlineActive bool
	}
	ui.Watch(func() dismissEnv {
		dis := effDisabled.Get()
		sn := layoutMemo.Get()
		moreOpen := activeMoreSig.Get().Get()
		curInline := activeInline.Get()
		inlineOK := false
		if curInline != (toolbarcore.ItemKey{}) {
			if node, kept := sn.inlineByItemKey[curInline]; kept && node.inlineKind == toolbarcore.InlineSubmenu && !itemMeta(node.item).Unavailable() {
				inlineOK = true
			}
		}
		return dismissEnv{
			dis:          dis,
			hasMore:      sn.hasMore,
			moreOpen:     moreOpen,
			inlineKey:    curInline,
			inlineActive: inlineOK,
		}
	}, func(next, _ dismissEnv) {
		if !alive || syncingPopups {
			return
		}
		disNow := next.dis && syncUnavailable()
		if disNow || !next.hasMore {
			if moreSig := activeMoreSig.Peek(); moreSig.Peek() {
				moreSig.Set(false)
			}
		}
		if disNow {
			if next.inlineKey != (toolbarcore.ItemKey{}) {
				syncingPopups = true
				activeInline.Set(toolbarcore.ItemKey{})
				for _, h := range inlineHandles {
					if h.openSig != nil && h.openSig.Peek() {
						h.openSig.Set(false)
					}
				}
				syncingPopups = false
			}
			return
		}
		if next.inlineKey != (toolbarcore.ItemKey{}) && !next.inlineActive {
			syncingPopups = true
			activeInline.Set(toolbarcore.ItemKey{})
			if h := inlineHandles[next.inlineKey.ElementKey()]; h != nil && h.openSig != nil && h.openSig.Peek() {
				h.openSig.Set(false)
			}
			syncingPopups = false
		}
	})

	// Track live focus inside the toolbar so layout/disable changes recover focus
	// while explicit focus exit (Tab/outside click) never steals focus back.
	ui.Watch(root.FocusWithin, func(in, _ bool) {
		if !alive {
			return
		}
		if in {
			hadFocusWithin = true
			return
		}
		// Defer clearing hadFocusWithin so a synchronous unmount/disable inside
		// the current flush still sees hadFocusWithin == true for recovery.
		c.Post(func() {
			if !alive || !root.Valid() {
				return
			}
			if !ui.Untrack(root.FocusWithin) && !activeMoreSig.Peek().Peek() && activeInline.Peek() == (toolbarcore.ItemKey{}) {
				hadFocusWithin = false
			}
		})
	})

	nodeKeysMemo := ui.NewMemoFunc(func() []string {
		return layoutMemo.Get().nodeKeys
	}, equalStringSlices)

	moreSlotKeyMemo := ui.NewMemo(func() string {
		sn := layoutMemo.Get()
		if !sn.hasMore {
			return ""
		}
		return toolbarcore.MoreElementKey(sn.hostGen)
	})

	root.Children(func() {
		ui.For(nodeKeysMemo, func(k string) string { return k }, func(nodeKey string) {
			readNode := ui.NewMemoFunc(func() inlineNodeSnap {
				return layoutMemo.Get().nodeByKey[nodeKey]
			}, nil)
			initNode := ui.Untrack(readNode.Get)
			if initNode.kind == inlineNodeDivider {
				ui.DynamicOn(readSize, func(sz theme.ControlSize) {
					divider.Divider(divider.Options{
						Orientation: ui.Vertical,
						Hairline:    true,
						Length:      toolbarcore.DividerLength(coreSize(sz)),
						Decorative:  true,
					}).Style(s.Margin(0, 2))
				})
				return
			}

			readItem := ui.NewMemoFunc(func() Item { return readNode.Get().item }, nil)
			readItemW := func() float32 { return readNode.Get().width }
			readItemNativeDis := ui.NewMemo(func() bool {
				return nativeBarDisabled.Get() || itemMeta(readItem.Get()).Disabled
			})
			readItemVisualDis := ui.NewMemo(func() bool {
				return effDisabled.Get() || itemMeta(readItem.Get()).Disabled
			})
			readItemBusy := ui.NewMemo(func() bool {
				return readItem.Get().Busy
			})
			inlineKindMemo := ui.NewMemo(func() toolbarcore.InlineItemKind {
				return readNode.Get().inlineKind
			})

			ui.DynamicOn(inlineKindMemo.Get, func(ik toolbarcore.InlineItemKind) {
				builtHostGen := core.HostGen
				builtHost := ui.Untrack(stateReader.Get)
				openHost := builtHost
				openCloseGen := core.CloseGen
				itemHostValid := func() bool {
					return alive && core.HostGen == builtHostGen && ui.Untrack(stateReader.Get) == builtHost && !winHidden.Peek() && !syncUnavailable()
				}
				canOpenInline := func() bool {
					return alive && core.HostGen == builtHostGen && ui.Untrack(stateReader.Get) == builtHost && !syncUnavailable()
				}
				popupEpochValid := func() bool {
					st := ui.Untrack(stateReader.Get)
					return alive && st == openHost && core.CheckEpoch(builtHostGen, openCloseGen, st != nil, st.peekCloseGen()) && !syncUnavailable()
				}

				handle := &inlineSlotHandle{
					itemKey: initNode.itemKey,
					flatIdx: initNode.flatIdx,
				}
				inlineHandles[nodeKey] = handle
				ui.OnCleanup(func() {
					if inlineHandles[nodeKey] == handle {
						delete(inlineHandles, nodeKey)
					}
					if handle.openSig != nil && handle.openSig.Peek() {
						handle.openSig.Set(false)
					}
				})

				var elem ui.Element
				switch ik {
				case toolbarcore.InlineSubmenu:
					openSig := ui.NewSignal(false).OwnedWrite()
					handle.openSig = openSig
					var trigBlock bool
					parts := renderInlineMenuTrigger(
						c,
						&alive,
						openSig,
						readItem.Get,
						readItemW,
						readItemNativeDis.Get,
						readItemVisualDis.Get,
						readItemBusy.Get,
						readChrome,
						readSize,
						readFontSize.Get,
						reduced,
						tokens,
						func() bool {
							return canOpenInline() && !itemMeta(ui.Untrack(readItem.Get)).Unavailable()
						},
						func() {
							trigBlock = true
							c.Post(func() {
								if alive {
									trigBlock = false
								}
							})
						},
					)
					handle.parts = parts
					elem = parts.Trigger

					// Track trigger visibility & dismiss inline popup if scrolled out of view.
					trigInView := elem.InView(ui.InViewOptions{})
					seenTrigInView := ui.Untrack(trigInView.Get)
					ui.Watch(trigInView.Get, func(iv, _ bool) {
						if iv {
							seenTrigInView = true
							return
						}
						if seenTrigInView && openSig.Peek() {
							openSig.Set(false)
						}
					})

					ui.Watch(openSig.Get, func(open, prev bool) {
						if !alive || syncingPopups || open == prev {
							return
						}
						if open {
							if trigBlock || !canOpenInline() || itemMeta(ui.Untrack(readItem.Get)).Unavailable() || (seenTrigInView && !trigInView.Peek()) {
								syncingPopups = true
								openSig.Set(false)
								syncingPopups = false
								return
							}
							openHost = ui.Untrack(stateReader.Get)
							openCloseGen = openHost.peekCloseGen()
							syncingPopups = true
							for k, other := range inlineHandles {
								if k != nodeKey && other.openSig != nil && other.openSig.Peek() {
									other.openSig.Set(false)
								}
							}
							if ms := activeMoreSig.Peek(); ms.Peek() {
								ms.Set(false)
							}
							activeInline.Set(ui.Untrack(readNode.Get).itemKey)
							core.InlineKey = ui.Untrack(readNode.Get).itemKey
							hadFocusWithin = true
							syncingPopups = false
							return
						}
						if activeInline.Peek() == ui.Untrack(readNode.Get).itemKey {
							syncingPopups = true
							activeInline.Set(toolbarcore.ItemKey{})
							core.InlineKey = toolbarcore.ItemKey{}
							syncingPopups = false
						}
					})

					buildInlinePopup(
						c,
						&measureTable,
						parts,
						openSig,
						readItem.Get,
						readMenuWidth,
						readMenuMaxHeight,
						readOnAction,
						reduced,
						tokens,
						func() bool {
							if !popupEpochValid() || !elem.Valid() {
								return false
							}
							if seenTrigInView && !trigInView.Peek() {
								return false
							}
							return !itemMeta(ui.Untrack(readItem.Get)).Unavailable()
						},
					)
				case toolbarcore.InlineSwitch:
					elem = renderInlineSwitch(
						c,
						&alive,
						readItem.Get,
						readItemW,
						readItemNativeDis.Get,
						readItemVisualDis.Get,
						readItemBusy.Get,
						readChrome,
						readSize,
						readFontSize.Get,
						readOnAction,
						reduced,
						tokens,
						itemHostValid,
					)
				case toolbarcore.InlineToggle:
					elem = renderInlineActionOrToggle(
						c,
						&alive,
						readItem.Get,
						readItemW,
						readItemNativeDis.Get,
						readItemVisualDis.Get,
						readItemBusy.Get,
						readChrome,
						readSize,
						readFontSize.Get,
						readOnAction,
						reduced,
						tokens,
						itemHostValid,
						true,
					)
				default:
					elem = renderInlineActionOrToggle(
						c,
						&alive,
						readItem.Get,
						readItemW,
						readItemNativeDis.Get,
						readItemVisualDis.Get,
						readItemBusy.Get,
						readChrome,
						readSize,
						readFontSize.Get,
						readOnAction,
						reduced,
						tokens,
						itemHostValid,
						false,
					)
				}

				handle.elem = elem
				elem.OnFocus(func(in bool) {
					if !alive || !in {
						return
					}
					sn := ui.Untrack(readNode.Get)
					handle.flatIdx = sn.flatIdx
					handle.itemKey = sn.itemKey
					core.FocusIndex = sn.flatIdx
					core.FocusKey = sn.itemKey
					core.MoreFocused = false
					prevMoreFocus = false
					hadFocusWithin = true
				})
			})
		})

		// Trailing More overflow trigger & popup, keyed by HostGen so host swap
		// cleanly cancels any in-flight press or open overflow menu.
		ui.DynamicOn(moreSlotKeyMemo.Get, func(moreKey string) {
			if moreKey == "" {
				moreHandle = nil
				return
			}
			builtHostGen := core.HostGen
			builtHost := ui.Untrack(stateReader.Get)
			openHost := builtHost
			openCloseGen := core.CloseGen
			moreOpenSig := ui.NewSignal(false).OwnedWrite()

			ui.Watch(func() [3]bool {
				hostSig := activeMoreSig.Get()
				return [3]bool{hostSig.Get(), effDisabled.Get(), layoutMemo.Get().hasMore}
			}, func(_ [3]bool, _ [3]bool) {
				if !alive || syncingPopups {
					return
				}
				want := activeMoreSig.Peek().Peek() && !syncUnavailable() && ui.Untrack(layoutMemo.Get).hasMore
				if moreOpenSig.Peek() != want {
					syncingPopups = true
					if want {
						openHost = ui.Untrack(stateReader.Get)
						openCloseGen = openHost.peekCloseGen()
						for _, h := range inlineHandles {
							if h.openSig != nil && h.openSig.Peek() {
								h.openSig.Set(false)
							}
						}
						activeInline.Set(toolbarcore.ItemKey{})
						core.InlineKey = toolbarcore.ItemKey{}
						hadFocusWithin = true
					}
					moreOpenSig.Set(want)
					syncingPopups = false
				}
			})

			var trigBlock bool
			canOpenMore := func() bool {
				if !alive || core.HostGen != builtHostGen || ui.Untrack(stateReader.Get) != builtHost || syncUnavailable() || !ui.Untrack(layoutMemo.Get).hasMore {
					return false
				}
				return true
			}
			moreEpochValid := func() bool {
				st := ui.Untrack(stateReader.Get)
				if !alive || st != openHost || syncUnavailable() || !ui.Untrack(layoutMemo.Get).hasMore {
					return false
				}
				return core.CheckEpoch(builtHostGen, openCloseGen, st != nil, st.peekCloseGen())
			}

			parts := renderMoreTrigger(
				c,
				&alive,
				moreOpenSig,
				layoutMemo.Get,
				readMoreLabel,
				readMoreIcon,
				readMoreBadge,
				readSummary,
				readSize,
				readChrome,
				nativeBarDisabled.Get,
				effDisabled.Get,
				reduced,
				tokens,
				canOpenMore,
				func() {
					trigBlock = true
					c.Post(func() {
						if alive {
							trigBlock = false
						}
					})
				},
			)
			moreHandle = parts
			ui.OnCleanup(func() {
				if moreHandle == parts {
					moreHandle = nil
				}
				if moreOpenSig.Peek() {
					moreOpenSig.Set(false)
				}
			})

			parts.Trigger.OnFocus(func(in bool) {
				if !alive || !in {
					return
				}
				core.MoreFocused = true
				prevMoreFocus = true
				hadFocusWithin = true
			})

			moreInView := parts.Trigger.InView(ui.InViewOptions{})
			seenMoreInView := ui.Untrack(moreInView.Get)
			ui.Watch(moreInView.Get, func(iv, _ bool) {
				if iv {
					seenMoreInView = true
					return
				}
				if seenMoreInView && moreOpenSig.Peek() {
					moreOpenSig.Set(false)
					activeMoreSig.Peek().Set(false)
				}
			})

			ui.Watch(moreOpenSig.Get, func(open, prev bool) {
				if !alive || syncingPopups || open == prev {
					return
				}
				if open {
					if trigBlock || !canOpenMore() || (seenMoreInView && !moreInView.Peek()) {
						syncingPopups = true
						moreOpenSig.Set(false)
						syncingPopups = false
						return
					}
					openHost = ui.Untrack(stateReader.Get)
					openCloseGen = openHost.peekCloseGen()
					syncingPopups = true
					for _, h := range inlineHandles {
						if h.openSig != nil && h.openSig.Peek() {
							h.openSig.Set(false)
						}
					}
					activeInline.Set(toolbarcore.ItemKey{})
					core.InlineKey = toolbarcore.ItemKey{}
					activeMoreSig.Peek().Set(true)
					hadFocusWithin = true
					syncingPopups = false
					return
				}
				syncingPopups = true
				if hostSig := activeMoreSig.Peek(); hostSig.Peek() {
					hostSig.Set(false)
				}
				syncingPopups = false
			})

			ovf := &overflowMenu{
				c:                 c,
				mt:                &measureTable,
				alive:             &alive,
				dirReader:         dirReader,
				readFontSize:      readFontSize.Get,
				readMenuWidth:     readMenuWidth,
				readMenuMaxHeight: readMenuMaxHeight,
				readDisabled:      effDisabled.Get,
				readOnAction:      readOnAction,
				reduced:           reduced,
				available: func() bool {
					if !moreEpochValid() || !parts.Trigger.Valid() {
						return false
					}
					if seenMoreInView && !moreInView.Peek() {
						return false
					}
					return true
				},
			}
			buildOverflowPopup(ovf, parts, layoutMemo.Get, readMoreLabel)
		})

		// Synchronous post-update focus recovery using toolbarcore.FocusPass.
		// Layered two memos past nodeKeysMemo/moreSlotKeyMemo so ui.For and
		// DynamicOn always mount/unmount children BEFORE this Watch runs in the
		// same reactive flush, with zero OwnedWrites on .Focus().
		var focusTick uint64
		focusStage1 := ui.NewMemoFunc(func() uint64 {
			_ = nodeKeysMemo.Get()
			_ = moreSlotKeyMemo.Get()
			sn := layoutMemo.Get()
			_ = nativeBarDisabled.Get()
			_ = effDisabled.Get()
			_ = activeMoreSig.Get().Get()
			_ = activeInline.Get()
			for _, nd := range sn.nodes {
				if nd.kind == inlineNodeItem {
					_ = itemMeta(nd.item).Unavailable()
				}
			}
			focusTick++
			return focusTick
		}, nil)
		focusStage2 := ui.NewMemo(func() uint64 {
			return focusStage1.Get()
		})
		ui.Watch(focusStage2.Get, func(_, _ uint64) {
			if !alive {
				return
			}
			sn := ui.Untrack(layoutMemo.Get)
			dis := ui.Untrack(nativeBarDisabled.Get) || rootProbe.SyncDisabled()
			moreOpen := activeMoreSig.Peek().Peek() && sn.hasMore && !dis
			curInline := activeInline.Peek()

			focusPass := core.BeginFocusPass(prevInlineKey)
			if fi, folded := sn.foldedByItemKey[focusPass.PrevFocusKey]; folded {
				focusPass.ObserveFolded(fi.itemKey, itemMeta(fi.item).Unavailable())
			}

			var nearInline, lastInline ui.Element
			prevInlineAvail := false
			for _, nd := range sn.nodes {
				if nd.kind != inlineNodeItem {
					continue
				}
				h := inlineHandles[nd.key]
				if h == nil || !h.elem.Valid() {
					continue
				}
				itemUnavail := dis || itemMeta(nd.item).Unavailable()
				if nd.itemKey == prevInlineKey && !itemUnavail && nd.inlineKind == toolbarcore.InlineSubmenu {
					prevInlineAvail = true
				}
				focused := ui.Untrack(h.elem.Focused)
				becameNear, becameLast := focusPass.ObserveInline(nd.flatIdx, nd.itemKey, itemUnavail, focused, &core)
				if becameNear {
					nearInline = h.elem
				}
				if becameLast {
					lastInline = h.elem
				}
			}
			if sn.hasMore && moreHandle != nil && moreHandle.Trigger.Valid() {
				focusPass.ObserveMore(ui.Untrack(moreHandle.Trigger.Focused), &core)
			}

			switch target := focusPass.ResolveRecovery(
				dis, moreOpen, curInline != (toolbarcore.ItemKey{}),
				hadFocusWithin, prevMoreOpen, prevMoreFocus, sn.hasMore,
				prevInlineKey, prevInlineAvail,
			); target.Kind {
			case toolbarcore.FocusMore:
				if moreHandle != nil && moreHandle.Trigger.Valid() {
					moreHandle.Trigger.Focus()
					core.MoreFocused = true
					hadFocusWithin = true
				}
			case toolbarcore.FocusInline:
				if target.UseLast && lastInline.Valid() {
					lastInline.Focus()
					hadFocusWithin = true
				} else if nearInline.Valid() {
					nearInline.Focus()
					hadFocusWithin = true
				}
			}

			prevMoreOpen = moreOpen
			prevMoreFocus = core.MoreFocused
			prevInlineKey = curInline
		})
	})

	return root
}
