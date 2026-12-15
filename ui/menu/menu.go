package menu

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/badge"
	buttonpkg "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// Placement requests a side and alignment; native attachment still flips
// and shifts the panel to keep it in the window. Start/End follow direction.
type Placement uint8

const (
	BelowStart Placement = iota
	BelowEnd
	AboveStart
	AboveEnd
	After
	Before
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
	IconBadge, Badge           *badge.Item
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
	Avatar            *badge.AvatarItem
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
type Options struct {
	Label  prop.Text
	Title  prop.Text
	Detail prop.Text
	// HeaderIcon optionally supplies a reactive header SVG icon.
	HeaderIcon func() *ui.SVG
	// TriggerIdentity replaces the ordinary button face without changing Label.
	TriggerIdentity func() *MenuIdentity
	// HeaderIdentity replaces Title/Detail/HeaderIcon in the popup.
	HeaderIdentity func() *MenuIdentity
	Footer         func() []MenuFooterAction
	Trigger        buttonpkg.Options
	Placement      Placement
	Width          float32
	MaxHeight      float32
	Hover          bool
	// TrailingIconMode configures how Entry.TrailingIcon renders at rest and on highlight.
	TrailingIconMode TrailingIconMode
	// OnDismiss runs when user interaction dismisses an open popup (Escape,
	// outside press, or hover leave-grace). Programmatic open.Set(false),
	// unavailability retirement, and leaf item activation do not invoke OnDismiss.
	OnDismiss func()
	OnAction  func(string)
}

// DropdownMenu composes native MenuBase parts and returns the mounted menu
// trigger element (or a zero Element when open is nil).
// Opening, highlighting, and hovering never invoke an action. Disabled actions
// remain readable and are skipped by native keyboard/typeahead navigation.
func DropdownMenu[V ui.ListValue[MenuGroup]](open *ui.Signal[bool], groups V, o Options) ui.Element {
	return mountDropdown(open, readers.SplitList[MenuGroup](groups), o)
}

func mountDropdown(open *ui.Signal[bool], source readers.List[MenuGroup], o Options) ui.Element {
	if open == nil {
		return ui.Element{}
	}
	c := ui.Current()
	winHidden := c.WindowHidden()

	trigBusyFn := func() bool {
		return prop.ReadBool(o.Trigger.Style.Busy)
	}
	variantFn := func() buttonpkg.Variant {
		return o.Trigger.Style.Variant
	}

	popupOpen := ui.NewSignal(false).OwnedWrite()
	hoveredSig := ui.NewSignal(false).OwnedWrite()
	alive := true
	desiredPopupOpen := false
	closedByAction := false

	setPopupOpen := func(v bool) {
		desiredPopupOpen = v
		if popupOpen.Peek() != v {
			popupOpen.Set(v)
		}
	}

	var hover *menuHoverState
	if o.Hover {
		hover = newMenuHoverState(c)
	}

	root := ui.Row().Style(s.MinWidth(0), s.Align(s.Center))
	var m *ui.MenuParts
	root.Children(func() {
		if o.TriggerIdentity == nil {
			if o.Label != nil {
				m = buttonpkg.MenuButton(popupOpen, func() string { return o.Label() }, o.Trigger)
			} else {
				m = buttonpkg.MenuButton(popupOpen, "", o.Trigger)
			}
		} else {
			m = ui.MenuBase(popupOpen)
		}
	})
	trigger := m.Trigger
	host := observeMenuTarget(trigger, true)
	dirReader := mount.WatchDirection(c, trigger)

	unavailMemo := ui.NewMemo(func() bool {
		return trigBusyFn() || winHidden.Get() || host.disabled()
	})

	trigger.OnHover(func(in bool) {
		if !alive {
			return
		}
		if hoveredSig.Peek() != in {
			hoveredSig.Set(in)
		}
		if hover != nil {
			hover.setAnchorOver(in)
		}
	})

	if o.TriggerIdentity == nil {
		styleBlackMenuTrigger(trigger, host.tokens, variantFn, popupOpen, unavailMemo, hoveredSig)
	} else {
		styleIdentityTrigger(trigger, host.tokens, func() MenuIdentity {
			if id := o.TriggerIdentity(); id != nil {
				return *id
			}
			return MenuIdentity{}
		}, o.Label, o.Trigger.Style, popupOpen, unavailMemo, hoveredSig)
	}

	anchorAvail := func() bool {
		if !alive || !trigger.Valid() {
			return false
		}
		if winHidden.Peek() || ui.Untrack(trigBusyFn) {
			return false
		}
		if host.disabledSync() {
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
		if open.Peek() {
			open.Set(false)
		}
		setPopupOpen(false)
	}

	ui.OnCleanup(func() {
		alive = false
		if open.Peek() {
			open.Set(false)
		}
		if popupOpen.Peek() {
			popupOpen.Set(false)
		}
		trigger = ui.Element{}
		host.host = ui.Element{}
		host.syncProbe = ui.Element{}
	})

	buildPopupInternal(c, m, source, o, true, nil, hover, dirReader, func() {
		closedByAction = true
	}, anchorAvail, retireAnchor)

	// Retire open when the anchor disappears, scrolls out of view, disables, or
	// the window hides.
	ui.Show(popupOpen, func() {
		overlay.WatchAnchorWith(trigger, overlay.WatchAnchorOptions{
			Open:     popupOpen,
			Disabled: unavailMemo,
			Discard: func() {
				if !alive {
					return
				}
				desiredPopupOpen = false
				hover.reset()
				if open.Peek() {
					open.Set(false)
				}
			},
		})
	})

	// Sync external open signal & unavailability -> popupOpen.
	readers.WatchInt(func() int {
		bits := 0
		if open.Get() {
			bits |= 1
		}
		if unavailMemo.Get() {
			bits |= 2
		}
		return bits
	}, func(next, _ int) {
		if !alive {
			return
		}
		if next&2 != 0 {
			hover.reset()
			if open.Peek() {
				open.Set(false)
			}
			setPopupOpen(false)
			return
		}
		setPopupOpen(next&1 != 0)
	})

	// Sync popupOpen transitions (user open/dismiss/action) -> external open + OnDismiss.
	ui.Watch(popupOpen.Get, func(cur, prev bool) {
		if !alive || cur == desiredPopupOpen {
			return
		}
		if cur && !prev {
			if !anchorAvail() {
				setPopupOpen(false)
				return
			}
			desiredPopupOpen = true
			if !open.Peek() {
				open.Set(true)
			}
			return
		}
		if prev && !cur {
			desiredPopupOpen = false
			wasAction := closedByAction
			closedByAction = false
			hover.clearSession()
			if open.Peek() {
				open.Set(false)
			}
			if !wasAction && o.OnDismiss != nil && anchorAvail() {
				o.OnDismiss()
			}
			// Reconcile if OnDismiss or OnAction synchronously reopened the menu.
			if open.Peek() && anchorAvail() {
				setPopupOpen(true)
			}
		}
	})

	// Reactive hover-open dwell & leave-grace controller.
	if hover != nil {
		hover.bind(trigger, unavailMemo, popupOpen, func() {
			if !alive || !anchorAvail() {
				return
			}
			if trigger.Valid() {
				trigger.Focus()
			}
			hover.core.MarkOpened()
			desiredPopupOpen = true
			if !open.Peek() {
				open.Set(true)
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
			if open.Peek() {
				open.Set(false)
			}
			if popupOpen.Peek() {
				popupOpen.Set(false)
			}
			if o.OnDismiss != nil && anchorAvail() {
				o.OnDismiss()
			}
			if open.Peek() && anchorAvail() {
				setPopupOpen(true)
			}
		})
	}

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
	dirReader := mount.WatchDirection(c, m.Trigger)
	trigSync := paintutil.DisabledProbe(m.Trigger)
	winHidden := c.WindowHidden()
	anchorAvail := func() bool {
		if winHidden.Peek() {
			return false
		}
		if m.Trigger.Valid() && trigSync.Valid() && paintutil.DisabledNow(m.Trigger, trigSync) {
			return false
		}
		return true
	}
	buildPopupInternal(c, m, source, o, isButton, navigate, nil, dirReader, nil, anchorAvail, func() { m.Close() })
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
		st.c = nil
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
	trigger ui.Element,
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
	var prevSnap hoverWatchSnap
	var hasPrev bool
	var seq uint64
	readers.WatchUint64(func() uint64 {
		enabled := !unavail.Get() && s.c != nil && s.c.Preferences().Hover()
		aOver := s.anchorOver.Get()
		pCnt := s.panelHovers.Get()
		isOpen := popupOpen.Get()
		outFoc := enabled && root.FocusWithin() && !trigger.FocusWithin()
		anyKey := enabled && s.c != nil && len(s.c.KeysDown()) > 0
		tk := s.keyTakeover.Get()
		next := hoverWatchSnap{
			enabled:        enabled,
			anchorOver:     aOver,
			panelHoverCnt:  pCnt,
			isOpen:         isOpen,
			outsideFocused: outFoc,
			anyKeyDown:     anyKey,
			takeover:       tk,
		}
		if !hasPrev || next != prevSnap {
			prevSnap = next
			hasPrev = true
			seq++
		}
		return seq
	}, func(_, _ uint64) {
		if !s.alive {
			return
		}
		next := prevSnap
		over := s.core.ApplySuppression(next.enabled, next.anchorOver, next.anchorOver)
		switch s.core.Before(next.enabled, over, next.isOpen, next.outsideFocused, next.anyKeyDown, s.dwell.Active()) {
		case menucore.HoverResetDwell:
			s.dwell.Reset()
		case menucore.HoverCheckDwell:
			delay := overlay.HoverDelay(overlay.HoverOpenDelay, overlay.HoverOpenFloor)
			s.dwell.StartOnWith(trigger, delay, overlay.HoverDwellOptions{Disabled: unavail}, func() {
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
