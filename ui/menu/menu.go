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
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// Placement requests a side and alignment; native attachment still flips
// and shifts the panel to keep it in the window. Start/End follow direction.
type Placement uint8

const (
	// BelowStart anchors the menu below the trigger aligned to its leading edge.
	BelowStart Placement = iota
	// BelowEnd anchors the menu below the trigger aligned to its trailing edge.
	BelowEnd
	// AboveStart anchors the menu above the trigger aligned to its leading edge.
	AboveStart
	// AboveEnd anchors the menu above the trigger aligned to its trailing edge.
	AboveEnd
	// After anchors the menu beside the trigger's trailing edge.
	After
	// Before anchors the menu beside the trigger's leading edge.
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
type MenuHighlight struct {
	// Background is the highlight fill color used for hovered or focused menu rows.
	Background s.Color
	// Text is the foreground ink color paired with Background on highlighted rows.
	Text s.Color
}

// MenuShortcut describes a real host binding. Hint is its caller-formatted visual
// text. Modifiers/Key expose the same binding to native accessibility. The host
// registers it in its original object/window scope; a hint registers no command.
type MenuShortcut struct {
	// Hint is the caller-formatted shortcut text rendered at the trailing edge of the row.
	Hint string
	// Modifiers exposes the shortcut's modifier keys to native accessibility.
	Modifiers ui.Modifiers
	// Key exposes the shortcut's primary key to native accessibility.
	Key ui.Key
}

// Entry is one finite action, checkbox, radio choice, or submenu. IDs must be
// stable and unique for distinct actions throughout this menu. Prefix is
// secondary command notation. When Checked is a writable *ui.Signal[bool], an
// enabled checkable leaf toggles it before calling OnAction and remains
// available even when OnAction is nil. When Checked is a read-only
// ui.Reader[bool], the host updates state in OnAction. Children open a native
// submenu and do not invoke the parent action.
type Entry struct {
	// ID uniquely identifies this entry within the menu and is passed to OnAction.
	ID string
	// Label is the primary visible text and accessible name of the menu item.
	Label string
	// Prefix optionally renders leading secondary command notation before Label.
	Prefix string
	// Description optionally renders secondary copy below Label (or inline when InlineDescription is true).
	Description string
	// Value displays a concise current-value or active-count readout near the
	// trailing edge (for example the active sort order or filter count).
	Value string
	// InlineDescription puts Description after Label on the same baseline.
	// Both use body size; weight and color distinguish their roles.
	InlineDescription bool
	// Icon optionally renders a leading 16-DIP SVG glyph.
	Icon *ui.SVG
	// TrailingIcon optionally renders a secondary trailing source or vendor SVG glyph.
	TrailingIcon *ui.SVG
	// IconBadge optionally overlays a compact corner indicator on Icon.
	IconBadge *badge.Item
	// Badge optionally renders a trailing pill or indicator on the row.
	Badge *badge.Item
	// Shortcut displays a decorative shortcut hint and attaches accessibility metadata.
	Shortcut *MenuShortcut
	// Disabled keeps the row readable while excluding it from activation and keyboard navigation.
	Disabled bool
	// Danger applies destructive semantic styling to the row.
	Danger bool
	// KeepOpen leaves the menu open after activating this leaf entry.
	KeepOpen bool
	// Active highlights a modified or currently filtered entry with subtle
	// accent ink on its icon, label, value, and trailing chevron.
	Active bool
	// Control selects the inline control presentation for checkable entries
	// (Switch, Checkbox, or Visibility eye toggle).
	Control MenuControl
	// Checked binds a toggleable check state; a writable *ui.Signal[bool] auto-toggles before OnAction.
	Checked ui.Reader[bool]
	// Selected is a read-only radio state; OnAction owns exclusive selection.
	// Checked takes precedence when both are supplied.
	Selected ui.Reader[bool]
	// SearchPlaceholder mounts a compact live-filter input at the top of this
	// entry's submenu panel when non-empty. Matching ignores case across Label,
	// Value and Description. Each opener has its own query, reset when the panel unmounts.
	// Escape clears the query before returning focus to the panel.
	SearchPlaceholder string
	// Avatar optionally renders a leading avatar badge in place of Icon.
	Avatar *badge.AvatarItem
	// Highlight optionally overrides the pointer and keyboard highlight colors for this row.
	Highlight *MenuHighlight
	// Children opens a native cascading submenu when non-empty without invoking parent OnAction.
	Children []MenuGroup
}

// MenuGroup separates actions with optional headings. IDs are stable among
// sibling groups. Empty groups produce neither headings nor separators.
// ActionLabel and OnAction optionally place a quiet trailing header action
// (such as "Reset" or "Show all") beside Label without closing the menu. Both are required for the action.
// A blank Label permits an action-only header; two empty labels omit the header.
type MenuGroup struct {
	// ID uniquely identifies this group among sibling groups.
	ID string
	// Label optionally renders a non-interactive section heading above Items.
	Label string
	// ActionLabel optionally names a quiet trailing header action beside Label; requires OnAction.
	ActionLabel string
	// OnAction runs when the group header action is activated without closing the menu.
	OnAction func()
	// Items lists the entries rendered inside this group; empty groups render nothing.
	Items []Entry
}

// Options configures one menu instance. The host owns open, data, and actions.
// OnAction observes the updated Checked value; do not toggle it again.
// Width zero fits short vertical menus to content; rich or side-opening menus
// start at 280 DIP. MaxHeight defaults to 360; both respect the current window.
// For DropdownMenu, Hover adds delayed pointer entry/leave while retaining native click/keys.
// Title/Detail optionally identify the original target, without selecting it.
type Options struct {
	// Label sets the visible label and accessible name of the menu trigger and popup.
	Label prop.Text
	// Title optionally renders a header title inside the popup identifying the target.
	Title prop.Text
	// Detail optionally renders supporting target copy beneath Title.
	Detail prop.Text
	// HeaderIcon optionally supplies a reactive header SVG icon.
	HeaderIcon func() *ui.SVG
	// TriggerIdentity replaces the ordinary button face without changing Label.
	TriggerIdentity func() *MenuIdentity
	// HeaderIdentity replaces Title/Detail/HeaderIcon in the popup.
	HeaderIdentity func() *MenuIdentity
	// Footer optionally supplies leaf commands rendered in a separated bottom footer strip.
	Footer func() []MenuFooterAction
	// Trigger configures the mounted menu trigger button appearance and icons.
	Trigger buttonpkg.Options
	// Placement requests the preferred popup side and alignment; zero defaults to BelowStart.
	Placement Placement
	// Width sets an explicit popup width in DIP when positive and finite. Other values fit simple vertical menus to content while rich or side-opening menus (with headers, descriptions, commands, or submenus) start at 280 DIP.
	Width float32
	// MaxHeight caps popup scroll height in DIP when positive and finite. Other values default to 360 DIP clamped to viewport.
	MaxHeight float32
	// Hover enables delayed pointer open and leave-grace closing for DropdownMenu.
	Hover bool
	// TrailingIconMode configures how Entry.TrailingIcon renders at rest and on highlight.
	TrailingIconMode TrailingIconMode
	// OnDismiss runs when user interaction dismisses DropdownMenu (Escape, Tab,
	// outside press, or hover leave-grace). Programmatic open.Set(false),
	// unavailability retirement, and leaf item activation do not invoke OnDismiss.
	OnDismiss func()
	// OnAction receives the activated Entry.ID or MenuFooterAction.ID after leaf activation.
	OnAction func(string)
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

	var hover *menuHoverState
	if o.Hover {
		hover = newMenuHoverState(c)
	}

	state := newPopupState(open, hover)
	popupOpen := state.popup
	root := ui.Row().Style(s.MinWidth(0), s.Align(s.Center))

	var m *ui.MenuParts
	root.Children(func() {
		if o.TriggerIdentity == nil {
			triggerOpts := o.Trigger
			if !triggerOpts.Style.IconOnly && triggerOpts.EndIcon == nil && (o.Placement == After || o.Placement == Before) {
				rootDir := mount.WatchDirection(c, root)
				triggerOpts.EndIcon = func() *ui.SVG {
					rtl := rootDir.Get() == ui.RightToLeft
					if (o.Placement == After) != rtl {
						return icons.ChevronRight()
					}
					return icons.ChevronLeft()
				}
			}
			if o.Label != nil {
				m = buttonpkg.MenuButton(popupOpen, func() string { return o.Label() }, triggerOpts)
			} else {
				m = buttonpkg.MenuButton(popupOpen, "", triggerOpts)
			}
		} else {
			m = ui.MenuBase(popupOpen)
		}
	})
	trigger := m.Trigger.OnKey(mount.RepeatActivation)
	host := observeMenuTarget(trigger, o.TriggerIdentity != nil)
	dirReader := mount.WatchDirection(c, trigger)

	unavailMemo := ui.NewMemo(func() bool {
		return prop.ReadBool(o.Trigger.Style.Busy) || winHidden.Get() || host.disabled()
	})

	if hover != nil {
		paintutil.HoverLayer(trigger, 0, func(in bool) { hover.setAnchorOver(in) }, nil)
	}
	if o.TriggerIdentity != nil {
		styleIdentityTrigger(trigger, host.tokens, func() MenuIdentity {
			if id := o.TriggerIdentity(); id != nil {
				return *id
			}
			return MenuIdentity{}
		}, o.Label, o.Trigger.Style, popupOpen, unavailMemo, host.effDis)
	}

	anchorAvail := func() bool {
		if !state.alive || !trigger.Valid() {
			return false
		}
		if winHidden.Peek() || readers.PeekBool(o.Trigger.Style.Busy) {
			return false
		}
		if host.disabledSync() {
			return false
		}
		return true
	}

	retireAnchor := func() { state.retire() }

	ui.OnCleanup(func() {
		state.close()
		trigger = ui.Element{}
		host.host = ui.Element{}
		host.syncProbe = ui.Element{}
	})

	buildPopupInternal(c, m, source, o, popupNavigation{isButton: true, setBeforeClose: state.setBeforeClose}, hover, dirReader, func() { state.actionClose() }, anchorAvail, retireAnchor)

	// MenuButton owns its anchor watcher. Identity triggers are bare MenuBase
	// triggers, so only they need a watcher here.
	onDismiss := o.OnDismiss
	if o.TriggerIdentity != nil {
		ui.Show(popupOpen, func() {
			overlay.WatchAnchorWith(trigger, overlay.WatchAnchorOptions{Open: popupOpen, Disabled: unavailMemo, Discard: func() { state.discard() }})
		})
	} else if onDismiss != nil {
		gate := overlay.TrackAvailability(trigger, unavailMemo, nil)
		onDismiss = func() {
			if gate.Peek().InView {
				o.OnDismiss()
			}
		}
	}
	state.watch(unavailMemo, nil, anchorAvail, onDismiss)

	// Reactive hover-open dwell & leave-grace controller.
	if hover != nil {
		hover.bind(trigger, unavailMemo, popupOpen, func() {
			if !state.alive || !anchorAvail() {
				return
			}
			// Preserve existing focus (such as a toolbar editor), but seed the
			// trigger as the native layer's return target when the window has no
			// live focus so keyboard typeahead and activation restore focus there.
			if (!c.Root().Valid() || !ui.Untrack(c.Root().FocusWithin)) && !c.FocusInOverlay() {
				trigger.Focus(ui.FocusOptions{PreventScroll: true})
				if !state.alive || !anchorAvail() {
					return
				}
			}
			hover.core.MarkOpened()
			state.set(true)
			if !open.Peek() {
				open.Set(true)
			}
		}, func() {
			if !state.alive {
				return
			}
			state.retire()
			if o.OnDismiss != nil && anchorAvail() {
				o.OnDismiss()
			}
			if open.Peek() && anchorAvail() {
				state.set(true)
			}
		})
	}

	return trigger
}

// BuildPopup builds grouped menu content in the native menu popup.
// The caller owns trigger behavior and dismissal. BuildPopup and
// BuildPopupNavigation ignore Options.Hover and Options.OnDismiss.
// When isButton is true, it places the popup relative to m.Trigger using the
// configured placement with a 4 DIP offset and 12 DIP edge margin.
func BuildPopup[V ui.ListValue[MenuGroup]](m *ui.MenuParts, groups V, o Options, isButton bool) {
	mountPopup(m, readers.SplitList[MenuGroup](groups), o, isButton, nil)
}

// BuildPopupNavigation builds the popup as BuildPopup does, invoking navigate
// once when the root panel mounts. Options.Hover and Options.OnDismiss are ignored.
// The callback receives the mounted root panel
// and a reserved boolean parameter (always false, kept for signature compatibility).
func BuildPopupNavigation[V ui.ListValue[MenuGroup]](m *ui.MenuParts, groups V, o Options, isButton bool, navigate func(ui.Element, bool)) {
	mountPopup(m, readers.SplitList[MenuGroup](groups), o, isButton, navigate)
}

type popupNavigation struct {
	escape         *mount.EscapePress
	drag           *overlay.MenuDrag
	isButton       bool
	focusFirst     bool
	navigate       func(ui.Element, bool)
	setBeforeClose func(func())
}

func mountPopup(m *ui.MenuParts, source readers.List[MenuGroup], o Options, isButton bool, navigate func(ui.Element, bool)) {
	if m == nil {
		return
	}
	c := ui.Current()
	dirReader := mount.WatchDirection(c, m.Trigger)
	trigSync := paintutil.DisabledProbe(m.Trigger)
	ui.OnCleanup(trigSync.Remove)
	winHidden := c.WindowHidden()
	anchorAvail := func() bool {
		if winHidden.Peek() || (isButton && !m.Trigger.Valid()) {
			return false
		}
		if m.Trigger.Valid() && trigSync.Valid() && paintutil.DisabledNow(m.Trigger, trigSync) {
			return false
		}
		return true
	}
	buildPopupInternal(c, m, source, o, popupNavigation{isButton: isButton, navigate: navigate}, nil, dirReader, nil, anchorAvail, func() { m.Close() })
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
		triggerFocused bool
		anyKeyDown     bool
		takeover       uint64
	}

	root := s.c.Root()
	outsideFocus := func() bool {
		return !trigger.FocusWithin() && (root.FocusWithin() || s.c.FocusInOverlay())
	}
	readers.WatchAny(func() any {
		enabled := !unavail.Get() && s.c != nil && s.c.Preferences().Hover()
		aOver := s.anchorOver.Get()
		pCnt := s.panelHovers.Get()
		isOpen := popupOpen.Get()
		waiting := enabled && aOver && !isOpen
		outFoc := waiting && outsideFocus()
		anyKey := waiting && len(s.c.KeysDown()) > 0
		tk := s.keyTakeover.Get()
		return hoverWatchSnap{
			enabled:        enabled,
			anchorOver:     aOver,
			panelHoverCnt:  pCnt,
			isOpen:         isOpen,
			outsideFocused: outFoc,
			triggerFocused: waiting && trigger.FocusWithin(),
			anyKeyDown:     anyKey,
			takeover:       tk,
		}
	}, func(nextRaw, prevRaw any) {
		if !s.alive {
			return
		}
		next := nextRaw.(hoverWatchSnap)
		prev, _ := prevRaw.(hoverWatchSnap)
		interrupted := next.anyKeyDown || next.triggerFocused != prev.triggerFocused
		over := s.core.ApplySuppression(next.enabled, next.anchorOver, next.anchorOver)
		switch s.core.Before(next.enabled, over, next.isOpen, next.outsideFocused, interrupted, s.dwell.Active()) {
		case menucore.HoverResetDwell:
			s.dwell.Reset()
		case menucore.HoverCheckDwell:
			delay := overlay.HoverDelay(overlay.HoverOpenDelay, overlay.HoverOpenFloor)
			s.dwell.StartOnWith(trigger, delay, overlay.HoverDwellOptions{Disabled: unavail}, func() {
				if !s.alive || popupOpen.Peek() || unavail.Peek() || !s.anchorOver.Peek() {
					return
				}
				// FocusInOverlay is a snapshot and can change without waking this watcher.
				if outsideFocus() != next.outsideFocused || len(s.c.KeysDown()) > 0 {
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
