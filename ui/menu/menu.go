package menu

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/badge"
	buttonpkg "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Placement requests a side and alignment; native attachment still flips
// and shifts the panel to keep it in the window. Start/End follow direction.
type Placement uint8

const (
	MenuBelowStart Placement = iota
	MenuBelowEnd
	MenuAboveStart
	MenuAboveEnd
	MenuAfter
	MenuBefore
)

// TrailingIconMode controls how decorative trailing source or vendor icons
// appear on menu items. The zero value renders a quiet hairline watermark at
// rest that brightens cleanly when the row is hovered or focused.
type TrailingIconMode uint8

const (
	// TrailingIconWatermark renders trailing icons as a quiet watermark at rest
	// and brightens them on row hover or keyboard highlight.
	TrailingIconWatermark TrailingIconMode = iota
	// TrailingIconHoverOnly hides trailing icons at rest and reveals them only
	// when the row is hovered or focused.
	TrailingIconHoverOnly
	// TrailingIconOff omits trailing icons completely.
	TrailingIconOff
)

// MenuHighlight customizes the pointer and keyboard highlight in light and dark appearances.
// Supply contrasting text/background colors from the host's semantic palette.
type MenuHighlight struct{ Background, Text s.Color }

// MenuShortcut describes a real host binding. Hint is its caller-formatted visual
// text. Modifiers/Key expose the same binding to native accessibility. The host
// registers it in its original object/window scope; a hint registers no command.
type MenuShortcut struct {
	Hint      string
	Modifiers ui.Modifiers
	Key       ui.Key
}

// Entry is one finite action, checkbox, radio choice, or submenu. IDs must be
// stable and unique for distinct actions throughout this menu. Prefix is
// secondary command notation. When Checked is a writable *ui.Signal[bool], an
// enabled checkable leaf toggles it before calling OnAction and remains
// available even when OnAction is nil. When Checked is a read-only
// ui.Reader[bool], the host updates state in OnAction. Children open a native
// submenu and do not invoke the parent action.
type Entry struct {
	ID, Label, Prefix, Description string
	// Value displays a concise current-value or active-count readout near the
	// trailing edge (for example the active sort order or filter count).
	Value string
	// InlineDescription puts Description after Label on the same baseline.
	// Both use body size; weight and color distinguish their roles.
	InlineDescription          bool
	Icon, TrailingIcon         *ui.SVG
	IconBadge, Badge           *badge.Options
	Shortcut                   *MenuShortcut
	Disabled, Danger, KeepOpen bool
	// Active highlights a modified or currently filtered entry with subtle
	// accent ink on its icon, label, value, and trailing chevron.
	Active bool
	// Control selects the inline control presentation for checkable entries
	// (Switch, Checkbox, or Visibility eye toggle).
	Control MenuControl
	Checked ui.Reader[bool]
	// Selected is a read-only radio state; OnAction owns exclusive selection.
	// Checked takes precedence when both are supplied.
	Selected ui.Reader[bool]
	// SearchPlaceholder mounts a compact live-filter input at the top of this
	// entry's submenu panel when non-empty. Matching ignores case across Label,
	// Value and Description. Each opener has its own query, reset when the panel unmounts.
	// Escape clears the query before returning focus to the panel.
	SearchPlaceholder string
	Avatar            *badge.PresenceAvatarOptions
	Highlight         *MenuHighlight
	Children          []MenuGroup
}

// MenuGroup separates actions with optional headings. IDs are stable among
// sibling groups. Empty groups produce neither headings nor separators.
// ActionLabel and OnAction optionally place a quiet trailing header action
// (such as "Reset" or "Show all") beside Label without closing the menu. Both are required for the action.
// A blank Label permits an action-only header; two empty labels omit the header.
type MenuGroup struct {
	ID, Label   string
	ActionLabel string
	OnAction    func()
	Items       []Entry
}

// Options configures one menu instance. The host owns open, data, and actions.
// OnAction observes the updated Checked value; do not toggle it again.
// Width zero fits short vertical menus to content; rich or side-opening menus
// start at 280 DIP. MaxHeight defaults to 360; both respect the current window.
// Hover adds delayed pointer entry/leave while retaining native click/keys.
// Title/Detail optionally identify the original target, without selecting it.
// Optional *Func fields override their static counterparts reactively when non-nil.
type Options struct {
	Label      string
	LabelFunc  func() string
	Title      string
	TitleFunc  func() string
	Detail     string
	DetailFunc func() string
	HeaderIcon *ui.SVG
	// HeaderIconFunc optionally overrides HeaderIcon reactively.
	HeaderIconFunc func() *ui.SVG
	// TriggerIdentity replaces the ordinary button face without changing Label.
	TriggerIdentity     *MenuIdentity
	TriggerIdentityFunc func() *MenuIdentity
	// HeaderIdentity replaces Title/Detail/HeaderIcon in the popup.
	HeaderIdentity     *MenuIdentity
	HeaderIdentityFunc func() *MenuIdentity
	Footer             []MenuFooterAction
	FooterFunc         func() []MenuFooterAction
	Trigger            buttonpkg.Options
	Placement          Placement
	PlacementFunc      func() Placement
	Width              float32
	WidthFunc          func() float32
	MaxHeight          float32
	MaxHeightFunc      func() float32
	Hover              bool
	HoverFunc          func() bool
	ReduceMotion       bool
	ReduceMotionFunc   func() bool
	// TrailingIconMode configures how Entry.TrailingIcon renders at rest and on highlight.
	TrailingIconMode     TrailingIconMode
	TrailingIconModeFunc func() TrailingIconMode
	// OpenFunc optionally swaps the bound *ui.Signal[bool] reactively while mounted.
	OpenFunc func() *ui.Signal[bool]
	// OnDismiss runs when user interaction dismisses an open popup (Escape,
	// outside press, or hover leave-grace). Programmatic open.Set(false),
	// unavailability retirement, and leaf item activation do not invoke OnDismiss.
	OnDismiss func()
	OnAction  func(string)
}

// DropdownMenu composes native MenuBase parts and returns the mounted menu
// trigger element (or a zero Element when open is nil and OpenFunc is unset).
// When OpenFunc is supplied, the returned trigger element remains stable across
// open-signal swaps and nil gaps (hiding its layout slot while unbound).
// Opening, highlighting, and hovering never invoke an action. Disabled actions
// remain readable and are skipped by native keyboard/typeahead navigation.
func DropdownMenu[V ui.ListValue[MenuGroup]](open *ui.Signal[bool], groups V, o Options) ui.Element {
	return mountDropdown(open, readers.SplitList[MenuGroup](groups), o)
}

func mountDropdown(open *ui.Signal[bool], source readers.List[MenuGroup], o Options) ui.Element {
	if open == nil && o.OpenFunc == nil {
		return ui.Element{}
	}
	readOpen, openDyn := readers.Option(open, o.OpenFunc)
	readGroups := readers.Replacement(source.Static, source.Live)
	return mountDropdownInstance(readOpen, openDyn, readGroups, o)
}

func mountDropdownInstance(readOpen func() *ui.Signal[bool], openDyn bool, readGroups func() []MenuGroup, o Options) ui.Element {
	c := ui.Current()
	readLabel, labelDyn := readers.Option(o.Label, o.LabelFunc)
	readHover, _ := readers.Option(o.Hover, o.HoverFunc)
	readTrigID, _ := readers.Replace(o.TriggerIdentity, o.TriggerIdentityFunc)
	reduced := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)
	winHidden := c.WindowHidden()

	trigDisFn := func() bool {
		if o.Trigger.Style.DisabledFunc != nil {
			return o.Trigger.Style.DisabledFunc()
		}
		return o.Trigger.Style.Disabled
	}
	trigBusyFn := func() bool {
		if o.Trigger.Style.BusyFunc != nil {
			return o.Trigger.Style.BusyFunc()
		}
		return o.Trigger.Style.Busy
	}
	variantFn := func() buttonpkg.Variant {
		if o.Trigger.Style.VariantFunc != nil {
			return o.Trigger.Style.VariantFunc()
		}
		return o.Trigger.Style.Variant
	}

	root := ui.Row().Style(s.MinWidth(0), s.Align(s.Center))
	if openDyn {
		root.Hidden(func() bool { return readOpen() == nil })
	}
	probe := observeMenuHost(root, true)
	tokens := probe.Tokens()
	dirReader := mount.WatchDirection(c, root)

	unavailMemo := ui.NewMemo(func() bool {
		return readOpen() == nil || trigDisFn() || trigBusyFn() || winHidden.Get() || probe.Get()
	})

	popupOpen := ui.NewSignal(false).OwnedWrite()
	alive := true
	desiredPopupOpen := false
	closedByAction := false

	setPopupOpen := func(v bool) {
		desiredPopupOpen = v
		if popupOpen.Peek() != v {
			popupOpen.Set(v)
		}
	}

	peekOpen := func() *ui.Signal[bool] {
		return readers.UntrackValue(readOpen)
	}

	ui.OnCleanup(func() {
		alive = false
		if op := peekOpen(); op != nil && op.Peek() {
			op.Set(false)
		}
		if popupOpen.Peek() {
			popupOpen.Set(false)
		}
	})

	hover := newMenuHoverState(c)
	var trigger ui.Element
	var anchor ui.Element
	var trigProbe *paintutil.HostProbe

	anchorAvail := func() bool {
		if !alive || !trigger.Valid() || !anchor.Valid() || peekOpen() == nil {
			return false
		}
		if winHidden.Peek() || ui.Untrack(trigDisFn) || ui.Untrack(trigBusyFn) {
			return false
		}
		if probe.IsDisabledSync() || trigProbe.IsDisabledSync() || unavailMemo.Peek() {
			return false
		}
		return true
	}

	retireAnchor := func() {
		if !alive {
			return
		}
		desiredPopupOpen = false
		hover.reset()
		if op := peekOpen(); op != nil && op.Peek() {
			op.Set(false)
		}
		setPopupOpen(false)
	}

	root.Children(func() {
		anchor = ui.Box().Style(s.MinWidth(0))
		anchor.OnHover(func(in bool) {
			if alive {
				hover.setAnchorOver(in)
			}
		})
		anchor.Children(func() {
			trigOpts := o.Trigger
			if o.ReduceMotionFunc != nil || o.ReduceMotion || trigOpts.Style.ReduceMotionFunc != nil {
				baseTrigReduce := trigOpts.Style.ReduceMotion
				baseTrigReduceFn := trigOpts.Style.ReduceMotionFunc
				trigOpts.Style.ReduceMotion = false
				trigOpts.Style.ReduceMotionFunc = func() bool {
					if baseTrigReduceFn != nil {
						return baseTrigReduceFn() || reduced.Get()
					}
					return baseTrigReduce || reduced.Get()
				}
			}
			var m *ui.MenuParts
			if o.TriggerIdentity == nil && o.TriggerIdentityFunc == nil {
				if labelDyn {
					m = buttonpkg.MenuButton(popupOpen, readLabel, trigOpts)
				} else {
					m = buttonpkg.MenuButton(popupOpen, o.Label, trigOpts)
				}
				styleBlackMenuTrigger(m.Trigger, tokens, variantFn, popupOpen, unavailMemo)
			} else {
				m = ui.MenuBase(popupOpen)
				styleIdentityTrigger(m.Trigger, tokens, func() MenuIdentity {
					if id := readTrigID(); id != nil {
						return *id
					}
					return MenuIdentity{}
				}, readLabel, labelDyn, trigOpts.Style, popupOpen, unavailMemo)
			}
			trigger = m.Trigger
			trigProbe = observeMenuHost(trigger, false)
			buildPopupInternal(c, m, readGroups, o, true, nil, hover, dirReader, func() {
				closedByAction = true
			}, anchorAvail, retireAnchor)
		})
	})

	// Retire open when the anchor disappears, scrolls out of view, disables, or
	// the window hides.
	ui.Show(popupOpen, func() {
		overlay.WatchAnchorWith(anchor, overlay.WatchAnchorOptions{
			Open:     popupOpen,
			Disabled: unavailMemo,
			Discard: func() {
				if !alive {
					return
				}
				desiredPopupOpen = false
				hover.reset()
				if op := peekOpen(); op != nil && op.Peek() {
					op.Set(false)
				}
			},
		})
	})

	// Sync external open signal (including OpenFunc swaps) & unavailability -> popupOpen.
	type dropdownSyncSnap struct {
		open    *ui.Signal[bool]
		isOpen  bool
		unavail bool
	}
	readers.WatchSnapshot(func() dropdownSyncSnap {
		op := readOpen()
		unavail := unavailMemo.Get()
		isOpen := false
		if op != nil {
			isOpen = op.Get()
		}
		return dropdownSyncSnap{open: op, isOpen: isOpen, unavail: unavail}
	}, func(next, prev dropdownSyncSnap) {
		if !alive {
			return
		}
		if prev.open != nil && prev.open != next.open {
			hover.reset()
			if prev.open.Peek() {
				prev.open.Set(false)
			}
			setPopupOpen(false)
		}
		if next.open == nil || next.unavail {
			hover.reset()
			if next.open != nil && next.open.Peek() {
				next.open.Set(false)
			}
			setPopupOpen(false)
			return
		}
		setPopupOpen(next.isOpen)
	})

	// Sync popupOpen transitions (user open/dismiss/action) -> external open + OnDismiss.
	ui.Watch(popupOpen.Get, func(cur, prev bool) {
		if !alive || cur == desiredPopupOpen {
			return
		}
		op := peekOpen()
		if cur && !prev {
			if op == nil || !anchorAvail() {
				setPopupOpen(false)
				return
			}
			desiredPopupOpen = true
			if !op.Peek() {
				op.Set(true)
			}
			return
		}
		if prev && !cur {
			desiredPopupOpen = false
			wasAction := closedByAction
			closedByAction = false
			hover.clearSession()
			if op != nil && op.Peek() {
				op.Set(false)
			}
			if !wasAction && o.OnDismiss != nil && anchorAvail() {
				o.OnDismiss()
			}
			// Reconcile if OnDismiss or OnAction synchronously reopened the menu.
			if op := peekOpen(); op != nil && op.Peek() && anchorAvail() {
				setPopupOpen(true)
			}
		}
	})

	// Reactive hover-open dwell & leave-grace controller.
	hover.bind(anchor, trigger, readHover, unavailMemo, popupOpen, func() {
		op := peekOpen()
		if !alive || op == nil || !anchorAvail() {
			return
		}
		if trigger.Valid() {
			trigger.Focus()
		}
		hover.core.MarkOpened()
		desiredPopupOpen = true
		if !op.Peek() {
			op.Set(true)
		}
		if !popupOpen.Peek() {
			popupOpen.Set(true)
		}
	}, func() {
		if !alive {
			return
		}
		hover.core.ClearSession()
		desiredPopupOpen = false
		if op := peekOpen(); op != nil && op.Peek() {
			op.Set(false)
		}
		if popupOpen.Peek() {
			popupOpen.Set(false)
		}
		if o.OnDismiss != nil && anchorAvail() {
			o.OnDismiss()
		}
		if op := peekOpen(); op != nil && op.Peek() && anchorAvail() {
			setPopupOpen(true)
		}
	})

	return trigger
}

// BuildPopup builds grouped menu content in the native menu popup.
// When isButton is true, it places the popup relative to m.Trigger using the
// configured placement with a 4 DIP offset and 12 DIP edge margin.
func BuildPopup[V ui.ListValue[MenuGroup]](m *ui.MenuParts, groups V, o Options, isButton bool) {
	mountPopup(m, readers.SplitList[MenuGroup](groups), o, isButton, nil)
}

// BuildPopupNavigation builds the popup as BuildPopup does, invoking navigate
// once when the root panel mounts. The callback receives the panel and whether
// the highlighted root entry opens a submenu.
func BuildPopupNavigation[V ui.ListValue[MenuGroup]](m *ui.MenuParts, groups V, o Options, isButton bool, navigate func(ui.Element, bool)) {
	mountPopup(m, readers.SplitList[MenuGroup](groups), o, isButton, navigate)
}

func mountPopup(m *ui.MenuParts, source readers.List[MenuGroup], o Options, isButton bool, navigate func(ui.Element, bool)) {
	if m == nil {
		return
	}
	c := ui.Current()
	readGroups := readers.Replacement(source.Static, source.Live)
	dirReader := mount.WatchDirection(c, m.Trigger)
	trigProbe := observeMenuHost(m.Trigger, false)
	winHidden := c.WindowHidden()
	anchorAvail := func() bool {
		if winHidden.Peek() {
			return false
		}
		if m.Trigger.Valid() && trigProbe.IsDisabledSync() {
			return false
		}
		return true
	}
	buildPopupInternal(c, m, readGroups, o, isButton, navigate, nil, dirReader, nil, anchorAvail, m.Close)
}

type popupLevelEnv struct {
	rootReadGroups  func() []MenuGroup
	rootSource      overlay.SubmenuSource[MenuGroup]
	prefixSteps     []menucore.PathStep
	onAction        func(string)
	onItemClose     func()
	anchorAvail     func() bool
	onAnchorRetired func()
}

type menuGroupSlice []MenuGroup

// GroupCount returns the number of menu groups.
func (s menuGroupSlice) GroupCount() int { return len(s) }

// GroupID returns the identifier of group gi.
func (s menuGroupSlice) GroupID(gi int) string { return s[gi].ID }

// EntryCount returns the number of items in group gi.
func (s menuGroupSlice) EntryCount(gi int) int { return len(s[gi].Items) }

// EntryID returns the identifier of entry ii in group gi.
func (s menuGroupSlice) EntryID(gi, ii int) string { return s[gi].Items[ii].ID }

// EntryDisabled reports whether entry ii in group gi is disabled.
func (s menuGroupSlice) EntryDisabled(gi, ii int) bool { return s[gi].Items[ii].Disabled }

// EntryChildren returns the submenu groups of entry ii in group gi, or nil.
func (s menuGroupSlice) EntryChildren(gi, ii int) menucore.GroupList {
	ch := s[gi].Items[ii].Children
	if len(ch) == 0 {
		return nil
	}
	return menuGroupSlice(ch)
}

// SliceKey returns the backing array pointer for cycle detection.
func (s menuGroupSlice) SliceKey() any {
	if len(s) == 0 {
		return nil
	}
	return &s[0]
}

func resolveMenuEntry(groups []MenuGroup, path menucore.EntryPath) (*Entry, bool) {
	gl, gi, ii, ancDis := menucore.ResolveEntryPath(menuGroupSlice(groups), path)
	if gi < 0 || ii < 0 {
		return nil, ancDis
	}
	return &gl.(menuGroupSlice)[gi].Items[ii], ancDis
}

func resolveMenuEntryWithIndex(groups []MenuGroup, step menucore.PathStep) (*Entry, int, int, bool) {
	gi := menucore.FindOccurrenceIndex(len(groups), step.Group, func(i int) string { return groups[i].ID })
	if gi < 0 {
		return nil, -1, -1, false
	}
	items := groups[gi].Items
	ii := menucore.FindOccurrenceIndex(len(items), step.Entry, func(i int) string { return items[i].ID })
	if ii < 0 {
		return nil, -1, -1, false
	}
	return &groups[gi].Items[ii], gi, ii, true
}

func resolveMenuGroup(groups []MenuGroup, ancestors []menucore.PathStep, targetGroup menucore.IdentityKey) *MenuGroup {
	gl, gi := menucore.ResolveGroupPath(menuGroupSlice(groups), ancestors, targetGroup)
	if gi < 0 {
		return nil
	}
	return &gl.(menuGroupSlice)[gi]
}

// resolveLiveLevel walks prefixSteps from the live root groups and root
// SubmenuSource, resolving every ancestor by identity and CURRENT live (gi, ii)
// indices so parent insertions or reorders never route to a sibling branch.
func (e *popupLevelEnv) resolveLiveLevel(tracked bool) ([]MenuGroup, overlay.SubmenuSource[MenuGroup], bool) {
	var curGroups []MenuGroup
	if tracked {
		curGroups = e.rootReadGroups()
	} else {
		curGroups = readers.UntrackValue(e.rootReadGroups)
	}
	curSrc := e.rootSource
	for _, step := range e.prefixSteps {
		anc, gi, ii, ok := resolveMenuEntryWithIndex(curGroups, step)
		if !ok || anc == nil || anc.Disabled || len(anc.Children) == 0 {
			return nil, nil, false
		}
		if curSrc != nil {
			curGroups, curSrc = curSrc(gi, ii)
		} else {
			curGroups = anc.Children
		}
		if len(curGroups) == 0 {
			return nil, nil, false
		}
	}
	return curGroups, curSrc, true
}

func resolveMenuPathLive(
	rootGroups []MenuGroup,
	rootSrc overlay.SubmenuSource[MenuGroup],
	path menucore.EntryPath,
) (*Entry, bool) {
	if rootSrc == nil {
		return resolveMenuEntry(rootGroups, path)
	}
	curGroups := rootGroups
	curSrc := rootSrc
	if len(path.Deep) == 0 {
		ent, _, _, ok := resolveMenuEntryWithIndex(curGroups, path.Root)
		if !ok {
			return nil, false
		}
		return ent, false
	}
	ancDisabled := false
	step := path.Root
	for i := range len(path.Deep) {
		anc, gi, ii, ok := resolveMenuEntryWithIndex(curGroups, step)
		if !ok || anc == nil || len(anc.Children) == 0 {
			return nil, ancDisabled
		}
		if anc.Disabled {
			ancDisabled = true
		}
		if curSrc != nil {
			curGroups, curSrc = curSrc(gi, ii)
		} else {
			curGroups = anc.Children
		}
		if len(curGroups) == 0 {
			return nil, ancDisabled
		}
		step = path.Deep[i]
	}
	ent, _, _, ok := resolveMenuEntryWithIndex(curGroups, step)
	if !ok {
		return nil, ancDisabled
	}
	return ent, ancDisabled
}

func (e *popupLevelEnv) dispatchEntry(path menucore.EntryPath) {
	if e.anchorAvail != nil && !e.anchorAvail() {
		if e.onAnchorRetired != nil {
			e.onAnchorRetired()
		}
		return
	}
	fullPath := menucore.PrependEntryPath(e.prefixSteps, path)
	cur, ancestorDisabled := resolveMenuPathLive(readers.UntrackValue(e.rootReadGroups), e.rootSource, fullPath)
	if cur == nil {
		return
	}
	hasWritableChk := readers.Writable(cur.Checked)
	toggle, invoke := menucore.CanDispatchEntry(ancestorDisabled, cur.Disabled, len(cur.Children) > 0, hasWritableChk, e.onAction != nil)
	if toggle {
		toggleBoolReader(cur.Checked)
	}
	if invoke {
		e.onAction(cur.ID)
	}
}

func (e *popupLevelEnv) dispatchGroupAction(groupKey menucore.IdentityKey) {
	if e.anchorAvail != nil && !e.anchorAvail() {
		if e.onAnchorRetired != nil {
			e.onAnchorRetired()
		}
		return
	}
	liveGroups, _, ok := e.resolveLiveLevel(false)
	if !ok {
		return
	}
	g := resolveMenuGroup(liveGroups, nil, groupKey)
	if g == nil {
		return
	}
	if menucore.CanDispatchGroupAction(g.ActionLabel != "", g.OnAction != nil) {
		g.OnAction()
	}
}

func buildPopupInternal(
	c *ui.Context,
	m *ui.MenuParts,
	readGroups func() []MenuGroup,
	o Options,
	isButton bool,
	navigate func(ui.Element, bool),
	hover *menuHoverState,
	dirReader ui.Reader[ui.Direction],
	onItemClose func(),
	anchorAvail func() bool,
	onAnchorRetired func(),
) {
	readLabel, labelDyn := readers.Option(o.Label, o.LabelFunc)
	readTitle, _ := readers.Option(o.Title, o.TitleFunc)
	readDetail, _ := readers.Option(o.Detail, o.DetailFunc)
	readHeaderIcon, _ := readers.Option(o.HeaderIcon, o.HeaderIconFunc)
	readHeaderID, _ := readers.Replace(o.HeaderIdentity, o.HeaderIdentityFunc)
	readFooter, _ := readers.Replace(o.Footer, o.FooterFunc)
	readPlacement, placementDyn := readers.Option(o.Placement, o.PlacementFunc)
	readWidth, _ := readers.Option(o.Width, o.WidthFunc)
	readMaxHeight, _ := readers.Option(o.MaxHeight, o.MaxHeightFunc)
	readTrailing, _ := readers.Option(o.TrailingIconMode, o.TrailingIconModeFunc)
	reduced := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)

	var capturedSource overlay.SubmenuSource[MenuGroup]
	if m.Trigger.Valid() {
		capturedSource = *overlay.SubmenuSourceFor[MenuGroup](m.Trigger)
	}

	offset := float32(0)
	if isButton {
		offset = 4
	}

	mountPopup := func(place ui.Placement) {
		m.Popup(func(panel ui.Element) {
			panel.FocusRing(false)
			panel.Direction(dirReader.Peek())
			readers.WatchSnapshot(dirReader.Get, func(next, _ ui.Direction) {
				if panel.Valid() {
					panel.Direction(next)
				}
			})

			panelProbe := observeMenuHost(panel, false)
			panelTokens := panelProbe.Tokens()
			sizeReader := c.Size()
			sideClampDX := attachSideClamp(c, panel, 12)
			var anchorLayout *overlay.AnchorLayout
			if isButton && m.Trigger.Valid() {
				anchorLayout = overlay.WatchAnchorLayout(m.Trigger)
			}

			panel.MaterialFunc(func() ui.Material {
				return panelTokens.Get().FloatingMaterial()
			})

			panel.Style(s.Dynamic(func() s.Attr {
				tok := panelTokens.Get()
				sz := sizeReader.Get()
				groups := readGroups()
				trailMode := readTrailing()
				pl := readPlacement()
				reqH := readMaxHeight()
				if !(reqH > 0) {
					reqH = 360
				}
				rootPrefixW, commandPanelW := menuCommandLayout(c, tok, groups, trailMode)
				reqW := readWidth()
				if !(reqW > 0) && !simpleMenu(groups, readTitle() != "", readDetail() != "", readHeaderIcon() != nil, readHeaderID() != nil, len(readFooter()) > 0, pl) {
					reqW = max(float32(280), commandPanelW)
				}
				nested := reqW > 0 && menuHasChildren(groups)
				width := reqW
				if width > 0 {
					width = menucore.PanelWidthWithFloor(sz.Width, width, menucore.CommandMinPanelWidth(rootPrefixW, menuHasLeadingSlot(groups)), nested)
				}
				var trigRect ui.Rect
				if isButton && pl != MenuAfter && pl != MenuBefore {
					if anchorLayout != nil {
						trigRect = anchorLayout.Bounds().Get()
					}
					if trigRect == (ui.Rect{}) && m.Trigger.Valid() {
						trigRect = m.Trigger.Bounds()
					}
				}
				maxH := menucore.PopupMaxHeight(sz.Height, toCoreRect(trigRect), isButton, toCorePlacement(pl), reqH)
				clampedW, minW, maxHClamped := menucore.ClampPopupBounds(sz.Width, sz.Height, width, maxH)
				defMinW, defMaxW := menucore.StylePanelWidthLimits(sz.Width)

				pad := s.Padding(6)
				if readHeaderID() != nil || readTitle() != "" || readDetail() != "" {
					pad = s.Padding(0, 6, 6, 6)
				}
				attrs := []s.Attr{
					tok.FloatingStyle(),
					pad,
					s.Overflow(s.Scroll),
					s.MaxHeight(maxHClamped),
				}
				if clampedW > 0 {
					attrs = append(attrs, s.Width(clampedW), s.MinWidth(minW), s.MaxWidth(clampedW))
				} else {
					attrs = append(attrs, s.MinWidth(defMinW), s.MaxWidth(defMaxW))
				}
				dx := sideClampDX.Get()
				if dx == 0 && (place.Side == ui.SideRight || place.Side == ui.SideLeft) && m.Trigger.Valid() {
					wEst := clampedW
					if wEst <= 0 {
						wEst = defMinW
					}
					dx = overlay.SideClampShift(sz.Width, 12, offset, wEst, m.Trigger.Bounds(), place.Side)
				}
				if dx != 0 {
					attrs = append(attrs, s.X(dx))
				}
				return s.Of(attrs...)
			}))

			bindLabelOpt(panel, readLabel, labelDyn)
			hover.observePanel(panel)
			var press entryPress

			// Sticky header identity or title/detail header.
			ui.Show(func() bool { return readHeaderID() != nil }, func() {
				ui.Column().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.NoShrink(true),
					s.Position(s.Sticky),
					s.Top(0),
					s.Padding(6, 0, 0, 0),
					s.Dynamic(func() s.Attr {
						tok := panelTokens.Get()
						r := theme.NestedRadius(tok.Radius.Panel, theme.BorderWidthBase)
						return s.Of(s.Background(menuStickySurface(tok)), s.Radius(r, r, 0, 0))
					}),
				).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(10), s.Gap(10), s.Align(s.Center)).Children(func() {
						menuIdentityContent(panelTokens, func() MenuIdentity {
							if id := readHeaderID(); id != nil {
								return *id
							}
							return MenuIdentity{}
						}, 36, nil)
					})
					menuSeparator()
				})
			}, func() {
				menuHeader(panelTokens, readTitle, readDetail, readHeaderIcon)
			})

			var rootSubmenuFocused bool
			var rootSource overlay.SubmenuSource[MenuGroup]
			var buildLevel func(
				parts *ui.MenuParts,
				levelPanel, levelAnchor ui.Element,
				levelTokens ui.Reader[*theme.Tokens],
				root bool,
				readSearchPlaceholder func() string,
				prefixSteps []menucore.PathStep,
			)

			buildLevel = func(
				parts *ui.MenuParts,
				levelPanel, levelAnchor ui.Element,
				levelTokens ui.Reader[*theme.Tokens],
				root bool,
				readSearchPlaceholder func() string,
				prefixSteps []menucore.PathStep,
			) {
				var hasSearch *ui.Memo[bool]
				var queryReader ui.Reader[string]
				if !root {
					hasSearch = ui.NewMemo(func() bool { return readSearchPlaceholder() != "" })
					qSig := ui.NewSignal("").OwnedWrite()
					queryReader = qSig
					ui.Show(hasSearch, func() {
						innerQ := renderSubmenuSearchBar(c, levelPanel, levelAnchor, levelTokens, readSearchPlaceholder, reduced)
						ui.Watch(innerQ.Get, func(next, _ string) {
							if qSig.Peek() != next {
								qSig.Set(next)
							}
						})
						ui.OnCleanup(func() {
							if qSig.Peek() != "" {
								qSig.Set("")
							}
						})
					})
				}

				kbGuard := attachKBRevealGuard(levelPanel)
				env := &popupLevelEnv{
					rootReadGroups:  readGroups,
					rootSource:      rootSource,
					prefixSteps:     prefixSteps,
					onAction:        o.OnAction,
					onItemClose:     onItemClose,
					anchorAvail:     anchorAvail,
					onAnchorRetired: onAnchorRetired,
				}

				scratch := &menucore.SearchScratch{}
				ui.OnCleanup(scratch.Reset)

				level := ui.NewMemo(func() *menuLevelSnapshot {
					gs, source, _ := env.resolveLiveLevel(true)
					q := ""
					if queryReader != nil && hasSearch.Get() {
						q = menucore.NormalizeQuery(queryReader.Get())
					}
					return buildMenuLevel(gs, source, scratch, q, menuPrefixWidth(c, levelTokens.Get(), gs))
				})

				ui.Show(func() bool { return level.Get().noMatches }, func() {
					ui.Text(func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "menuNoMatches", nil)
					}).Style(
						s.Padding(8, 10),
						paintutil.Caption(levelTokens),
					)
				})

				mountRows(func() []rowSlot { return level.Get().groups.order }, func(gs rowSlot) {
					group := func() menuGroupData { return level.Get().groups.data[gs] }
					groupBox := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(2))
					headerReader := readers.Func[groupHeaderSnap](func() groupHeaderSnap { return group().header })
					ui.Watch(func() string { return headerReader.Get().label }, func(lbl, _ string) {
						if !groupBox.Valid() {
							return
						}
						if lbl != "" {
							groupBox.Role(ui.RoleGroup).Label(lbl)
						} else {
							groupBox.Role(ui.RoleNone).Label("")
						}
					})

					groupBox.Children(func() {
						ui.Show(func() bool { return group().separator }, menuSeparator)
						renderMenuGroupHeader(parts, levelTokens, headerReader, func() {
							env.dispatchGroupAction(gs.key)
						})

						mountRows(func() []rowSlot { return group().items.order }, func(sl rowSlot) {
							data := func() menuItemData { return group().items.data[sl] }
							isDisabled := ui.NewMemo(func() bool {
								d := data()
								hasChildren := len(d.entry.Children) > 0
								hasWritableChk := readers.Writable(d.entry.Checked)
								return menucore.EntryDisabled(d.entry.Disabled, hasChildren, hasWritableChk, o.OnAction != nil)
							})

							item, subParts := sl.item(parts, isDisabled)
							switch sl.kind {
							case menucore.KindCheck:
								item.Role(ui.RoleMenuItemCheckBox).Checked(func() bool {
									return readers.Flag(data().entry.Checked)
								})
							case menucore.KindRadio:
								item.Role(ui.RoleMenuItemRadio).Checked(func() bool {
									return readers.Flag(data().entry.Selected)
								})
							}
							kbGuard.watchItem(item)
							pressedSig := ui.NewSignal(false).OwnedWrite()

							renderSnap := ui.NewMemoFunc(func() *entryRenderSnap {
								snapshot := level.Get()
								d := snapshot.groups.data[gs].items.data[sl]
								return &entryRenderSnap{
									entry:          d.entry,
									submenu:        sl.kind == menucore.KindSubmenu,
									leadingSlot:    snapshot.leadingSlot,
									prefixWidth:    snapshot.prefixWidth,
									searchCategory: d.searchCategory,
									trailingMode:   readTrailing(),
									disabled:       isDisabled.Get(),
								}
							}, nil)

							menuEntryContent(c, item, renderSnap, levelTokens, dirReader, pressedSig, reduced, nil)

							click := func() {}
							if subParts != nil {
								if root {
									ui.Watch(func() bool { return item.Focused() && !isDisabled.Get() }, func(on, _ bool) {
										if on {
											rootSubmenuFocused = true
										}
									})
								}
								placement := ui.Placement{Side: ui.SideRight, Align: s.Start, Offset: 2, EdgeMargin: 12}
								mountSubmenu(subParts, levelPanel, isDisabled, placement, func(subPanel ui.Element) {
									subPanel.Direction(dirReader.Peek())
									readers.WatchSnapshot(dirReader.Get, func(next, _ ui.Direction) {
										if subPanel.Valid() {
											subPanel.Direction(next)
										}
									})

									subProbe := observeMenuHost(subPanel, false)
									subTokens := subProbe.Tokens()
									subClampDX := attachSideClamp(c, subPanel, 12)
									subPlaceholderFn := func() string { return data().entry.SearchPlaceholder }

									// Resolve live child groups from root by identity and CURRENT
									// indices at every level so parent reorders never route to siblings.
									initD := readers.UntrackValue(data)
									nextPrefix := append(prefixSteps[:len(prefixSteps):len(prefixSteps)], initD.path.Root)
									subStyleEnv := &popupLevelEnv{
										rootReadGroups: readGroups,
										rootSource:     rootSource,
										prefixSteps:    nextPrefix,
									}
									subGroupsFn := func() []MenuGroup {
										gs, _, ok := subStyleEnv.resolveLiveLevel(true)
										if !ok {
											return nil
										}
										return gs
									}

									subPanel.MaterialFunc(func() ui.Material {
										return subTokens.Get().FloatingMaterial()
									})
									subPanel.Style(s.Dynamic(func() s.Attr {
										tok := subTokens.Get()
										sz := sizeReader.Get()
										sgs := subGroupsFn()
										sp := subPlaceholderFn()
										reqH := readMaxHeight()
										if !(reqH > 0) {
											reqH = 360
										}
										trailMode := readTrailing()
										var requested, minFloor float32
										if isControlSubmenu(sgs, sp) {
											pw := menuPrefixWidth(c, tok, sgs)
											capW := menucore.PanelWidthWithFloor(sz.Width, 1e6, 0, true)
											requested = menuControlSubmenuWidth(c, tok, sgs, pw, sp, capW, trailMode)
										} else {
											pw, cmdW := menuCommandLayout(c, tok, sgs, trailMode)
											requested = readWidth()
											if !(requested > 0) {
												requested = max(float32(280), cmdW)
											}
											minFloor = menucore.CommandMinPanelWidth(pw, menuHasLeadingSlot(sgs))
										}
										w := menucore.PanelWidthWithFloor(sz.Width, requested, minFloor, true)
										clampedW, minW, maxHClamped := menucore.ClampPopupBounds(sz.Width, sz.Height, w, reqH)
										pad := s.Padding(6)
										if sp != "" {
											pad = s.Padding(0, 6, 6, 6)
										}
										attrs := []s.Attr{
											tok.FloatingStyle(),
											pad,
											s.Overflow(s.Scroll),
											s.MaxHeight(maxHClamped),
										}
										if clampedW > 0 {
											attrs = append(attrs, s.Width(clampedW), s.MinWidth(minW), s.MaxWidth(clampedW))
										}
										dx := subClampDX.Get()
										if dx == 0 && clampedW > 0 && item.Valid() {
											side := ui.SideRight
											if dirReader.Get() == ui.RightToLeft {
												side = ui.SideLeft
											}
											dx = overlay.SideClampShift(sz.Width, 12, 2, clampedW, item.Bounds(), side)
										}
										if dx != 0 {
											attrs = append(attrs, s.X(dx))
										}
										return s.Of(attrs...)
									}))

									hover.observePanel(subPanel)
									buildLevel(
										subParts, subPanel, item, subTokens,
										false, subPlaceholderFn, nextPrefix,
									)
								})
							} else {
								click = func() {
									if env.anchorAvail != nil && !env.anchorAvail() {
										if env.onAnchorRetired != nil {
											env.onAnchorRetired()
										}
										return
									}
									if !sl.keepOpen && env.onItemClose != nil {
										env.onItemClose()
									}
									d := readers.UntrackValue(data)
									env.dispatchEntry(d.path)
								}
							}
							press.bind(item, pressedSig, click)
						})
					})
				})
			}

			rootSource = capturedSource
			if m.Trigger.Valid() {
				if live := *overlay.SubmenuSourceFor[MenuGroup](m.Trigger); live != nil {
					rootSource = live
				}
			}
			buildLevel(m, panel, m.Trigger, panelTokens, true, func() string { return "" }, nil)
			var footerOnAction func(string)
			if o.OnAction != nil {
				footerOnAction = func(id string) {
					if onItemClose != nil {
						onItemClose()
					}
					o.OnAction(id)
				}
			}
			menuFooter(panelTokens, m, readFooter, footerOnAction, anchorAvail, onAnchorRetired)
			if navigate != nil {
				navigate(panel, rootSubmenuFocused)
			}
		}, place)
	}

	initPl := readers.UntrackValue(readPlacement)
	if !placementDyn && initPl != MenuAfter && initPl != MenuBefore {
		mountPopup(toUIPlacement(initPl, dirReader.Peek() == ui.RightToLeft, offset, 12))
		return
	}
	placeMemo := readers.Memo(func() ui.Placement {
		return toUIPlacement(readPlacement(), dirReader.Get() == ui.RightToLeft, offset, 12)
	})
	readers.WatchSnapshot(placeMemo.Get, func(pl, _ ui.Placement) {
		mountPopup(pl)
	})
}

func simpleMenu(groups []MenuGroup, hasTitle, hasDetail, hasHeaderIcon, hasHeaderIdentity, hasFooter bool, placement Placement) bool {
	if !menucore.IsSimpleMenuHeader(menucore.SimpleMenuHeader{
		HasTitle:          hasTitle,
		HasDetail:         hasDetail,
		HasHeaderIcon:     hasHeaderIcon,
		HasHeaderIdentity: hasHeaderIdentity,
		HasFooter:         hasFooter,
		Placement:         toCorePlacement(placement),
	}) {
		return false
	}
	for _, group := range groups {
		if group.Label != "" || group.ActionLabel != "" {
			return false
		}
		for _, item := range group.Items {
			if !menucore.IsSimpleEntry(
				item.Description != "",
				item.Value != "",
				toCoreControl(item.Control),
				item.SearchPlaceholder != "",
				item.Avatar != nil,
				item.Prefix != "",
				item.Shortcut != nil,
				item.Badge != nil,
				item.IconBadge != nil,
				len(item.Children) > 0,
			) {
				return false
			}
		}
	}
	return true
}

func menuHasLeadingSlot(groups []MenuGroup) bool {
	for _, group := range groups {
		for _, item := range group.Items {
			if menuEntryHasLeadingSlot(item) {
				return true
			}
		}
	}
	return false
}

func menuHasChildren(groups []MenuGroup) bool {
	for _, g := range groups {
		for _, e := range g.Items {
			if len(e.Children) > 0 {
				return true
			}
		}
	}
	return false
}

func menuStickySurface(tok *theme.Tokens) s.Color {
	return tok.RestingSurface(tok.Surface.Overlay)
}

func menuHeader(
	tokens ui.Reader[*theme.Tokens],
	readTitle func() string,
	readDetail func() string,
	readIcon func() *ui.SVG,
) {
	ui.Show(func() bool {
		return readTitle() != "" || readDetail() != ""
	}, func() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.NoShrink(true),
			s.Position(s.Sticky),
			s.Top(0),
			s.Padding(6, 0, 0, 0),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				r := theme.NestedRadius(tok.Radius.Panel, theme.BorderWidthBase)
				return s.Of(s.Background(menuStickySurface(tok)), s.Radius(r, r, 0, 0))
			}),
		).Children(func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Padding(8, 10),
				s.Align(s.Center),
				s.Gap(menucore.ItemGap),
			).Children(func() {
				ui.Show(func() bool { return readIcon() != nil }, func() {
					ui.Dynamic(func() {
						svg := readIcon()
						if svg == nil {
							return
						}
						ui.Icon(svg).Style(s.Width(theme.IconDefault), s.Height(theme.IconDefault), s.NoShrink(true)).AccessHidden(true)
					})
				})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceMicro)).Children(func() {
					ui.Show(func() bool { return readTitle() != "" }, func() {
						ui.Text(readTitle).Style(
							s.FontWeight(s.Semibold),
							s.SingleLine(true),
							s.MinWidth(0),
							paintutil.BodySize(tokens),
						)
					})
					hasDetail := ui.NewMemo(func() bool { return readDetail() != "" })
					ui.Show(hasDetail, func() {
						ui.Text(readDetail).Style(
							s.LineHeight(1.5),
							paintutil.Caption(tokens),
						)
					})
				})
			})
			menuSeparator()
		})
	})
}

func menuSeparator() {
	ui.Column().Style(s.Margin(6, 4), s.NoShrink(true)).Children(func() {
		divider.Divider(divider.Options{Hairline: true})
	})
}

type menuHoverState struct {
	c           *ui.Context
	core        menucore.HoverSession
	dwell       *overlay.HoverDwell
	leaveGrace  *overlay.LeaveGrace
	anchorOver  *ui.Signal[bool]
	panelHovers *ui.Signal[int]
	keyTakeover *ui.Signal[uint64]
	alive       bool
}

func newMenuHoverState(c *ui.Context) *menuHoverState {
	st := &menuHoverState{
		c:           c,
		dwell:       overlay.NewHoverDwell(),
		leaveGrace:  overlay.NewLeaveGrace(),
		anchorOver:  ui.NewSignal(false).OwnedWrite(),
		panelHovers: ui.NewSignal(0).OwnedWrite(),
		keyTakeover: ui.NewSignal[uint64](0).OwnedWrite(),
		alive:       true,
	}
	ui.OnCleanup(func() {
		st.alive = false
		st.reset()
	})
	return st
}

func (s *menuHoverState) setAnchorOver(in bool) {
	if s != nil && s.anchorOver.Peek() != in {
		s.anchorOver.Set(in)
	}
}

func (s *menuHoverState) reset() {
	if s == nil {
		return
	}
	s.dwell.Reset()
	s.leaveGrace.Reset()
	s.core.ClearSession()
}

func (s *menuHoverState) clearSession() {
	if s == nil {
		return
	}
	s.leaveGrace.Reset()
	s.core.ClearSession()
}

func (s *menuHoverState) observePanel(panel ui.Element) {
	if s == nil || !panel.Valid() {
		return
	}
	hovered := false
	panel.OnHover(func(in bool) {
		if !s.alive || in == hovered {
			return
		}
		hovered = in
		if in {
			s.panelHovers.Set(s.panelHovers.Peek() + 1)
		} else {
			s.panelHovers.Set(max(0, s.panelHovers.Peek()-1))
		}
	})
	ui.OnCleanup(func() {
		if hovered {
			hovered = false
			s.panelHovers.Set(max(0, s.panelHovers.Peek()-1))
		}
	})
	panel.OnKey(func(k ui.KeyEvent) bool {
		if !s.alive || !s.core.SessionActive() {
			return false
		}
		if s.core.ObserveKeyDown(toCoreNavKey(k.Key), k.Mods&^ui.Shift != 0) {
			s.leaveGrace.Reset()
			s.keyTakeover.Set(s.keyTakeover.Peek() + 1)
		}
		return false
	})
}

func (s *menuHoverState) bind(
	anchor, trigger ui.Element,
	readHover func() bool,
	unavail ui.Reader[bool],
	popupOpen *ui.Signal[bool],
	onOpen func(),
	onLeaveClose func(),
) {
	type hoverWatchSnap struct {
		enabled        bool
		anchorOver     bool
		panelHoverCnt  int
		isOpen         bool
		outsideFocused bool
		anyKeyDown     bool
		takeover       uint64
	}

	root := s.c.Root()
	readers.WatchSnapshot(func() hoverWatchSnap {
		enabled := readHover() && !unavail.Get() && s.c.Preferences().Hover()
		aOver := s.anchorOver.Get()
		pCnt := s.panelHovers.Get()
		isOpen := popupOpen.Get()
		outFoc := enabled && root.FocusWithin() && !anchor.FocusWithin()
		anyKey := enabled && len(s.c.KeysDown()) > 0
		tk := s.keyTakeover.Get()
		return hoverWatchSnap{
			enabled:        enabled,
			anchorOver:     aOver,
			panelHoverCnt:  pCnt,
			isOpen:         isOpen,
			outsideFocused: outFoc,
			anyKeyDown:     anyKey,
			takeover:       tk,
		}
	}, func(next, _ hoverWatchSnap) {
		if !s.alive {
			return
		}
		over := s.core.ApplySuppression(next.enabled, next.anchorOver, next.anchorOver)
		switch s.core.Before(next.enabled, over, next.isOpen, next.outsideFocused, next.anyKeyDown, s.dwell.Active()) {
		case menucore.HoverResetDwell:
			s.dwell.Reset()
		case menucore.HoverCheckDwell:
			delay := overlay.HoverDelay(overlay.HoverOpenDelay, overlay.HoverOpenFloor)
			s.dwell.StartOnWith(anchor, delay, overlay.HoverDwellOptions{Disabled: unavail}, func() {
				if !s.alive || popupOpen.Peek() || unavail.Peek() || !s.anchorOver.Peek() {
					return
				}
				onOpen()
			})
		}

		inside := next.anchorOver || next.panelHoverCnt > 0
		if s.core.After(next.enabled, next.isOpen, inside) == menucore.HoverAfterReset {
			s.leaveGrace.Reset()
		} else {
			s.leaveGrace.Start(overlay.HoverPanelCloseDelay, func() {
				if !s.alive || !popupOpen.Peek() || !s.core.SessionActive() {
					return
				}
				if s.anchorOver.Peek() || s.panelHovers.Peek() > 0 {
					return
				}
				onLeaveClose()
			})
		}
	})
}
