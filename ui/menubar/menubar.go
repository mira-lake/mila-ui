package menubar

import (
	"slices"
	"strconv"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/badge"
	menupkg "github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// MenuBarMenu is a named top-level menu. IDs are nonempty, stable and unique in the bar;
// Groups use the same entries, icons, checks and submenus as DropdownMenu.
type MenuBarMenu struct {
	// ID uniquely identifies this top-level menu in the bar and matches the openID signal value.
	ID string
	// Label is the visible text and accessible name of the top-level menu trigger.
	Label string
	// Icon optionally renders a leading SVG glyph inside the top-level menu button.
	Icon *ui.SVG
	// IconBadge optionally overlays a compact corner indicator onto Icon.
	IconBadge *badge.Item
	// Badge optionally renders a trailing badge on the top-level menu button.
	Badge *badge.Item
	// Disabled renders the top-level menu unavailable and prevents opening its popup.
	Disabled bool
	// Groups supplies the dropdown menu groups opened by this top-level menu.
	Groups []menupkg.MenuGroup
}

// Options describes an in-window application menu bar. Width and MaxHeight
// bound its popups as in menu.Options. Commands and shortcut registration belong
// to the host; displaying a shortcut does not register it. Disable the menu bar
// by chaining native Element.Disabled on the returned element or an ancestor.
type Options struct {
	// Label sets the accessible name of the menu bar; nil or empty leaves the accessible name unset.
	Label prop.Text
	// Width sets an explicit popup width in DIP when positive; zero fits simple vertical menus to content while rich menus (with descriptions, commands, badges, or submenus) start at 280 DIP.
	Width float32
	// MaxHeight caps popup scroll height in DIP when positive; zero defaults to 360 DIP clamped to viewport.
	MaxHeight float32
	// OnAction receives the activated menu.Entry.ID after leaf confirmation in any popup.
	OnAction func(string)
}

type menuSnapshot struct {
	menus []MenuBarMenu
	keys  []string
	byKey map[string]int
	byID  map[string]int
}

func (sn menuSnapshot) enabledKey(id string) string {
	idx, ok := sn.byID[id]
	if !ok || sn.menus[idx].Disabled {
		return ""
	}
	return sn.keys[idx]
}

type triggerEntry struct {
	focusFirst bool
	parts      *ui.MenuParts
	openSig    *ui.Signal[bool]
}

func (entry *triggerEntry) valid() bool {
	return entry != nil && entry.parts != nil && entry.parts.Trigger.Valid()
}

func (entry *triggerEntry) focusAndReveal() {
	entry.parts.Trigger.Focus(ui.FocusOptions{PreventScroll: true})
	entry.parts.Trigger.ScrollIntoView(ui.ScrollIntoViewOptions{})
}

type triggerSlots map[string]*triggerEntry

// Row keys are nonempty, so an empty key closes every popup.
func (slots triggerSlots) closeExcept(key string) bool {
	changed := false
	for k, entry := range slots {
		if k != key && entry.openSig.Peek() {
			entry.openSig.Set(false)
			changed = true
		}
	}
	return changed
}

// MenuBar builds one native horizontal focus group of native menu triggers.
// Retain openID with the original window; empty means closed. Only one top-level
// popup opens at a time. The closed bar uses native roving focus; the open bar
// switches on actual pointer entry, or Left/Right at the root (into-direction
// opens a highlighted submenu). Native menus own item navigation, typeahead,
// checks, dismissal and focus return. Passing a nil openID renders nothing safely.
func MenuBar[V ui.ListValue[MenuBarMenu]](openID *ui.Signal[string], menus V, o Options) ui.Element {
	return bindMenuBar(openID, readers.ListOf[MenuBarMenu](menus), o)
}

func bindMenuBar(openID *ui.Signal[string], menus readers.List[MenuBarMenu], o Options) ui.Element {
	if openID == nil {
		return ui.Element{}
	}
	return mountMenuBar(ui.Current(), openID, menus.Getter(), o)
}

type menuBarState struct {
	c           weak.Pointer[ui.Context]
	openID      *ui.Signal[string]
	opts        Options
	bar         ui.Element
	disProbe    ui.Element
	tokens      ui.Reader[*theme.Tokens]
	barDisabled ui.Reader[bool]

	gate           *overlay.AvailabilityGate
	snapMemo       *ui.Memo[*menuSnapshot]
	activeOpenID   *ui.Memo[string]
	quietPointer   *ui.Signal[bool]
	keyboardReturn *ui.Signal[string]
	slots          triggerSlots
	reconcile      func()

	alive bool

	syncing        bool
	hasPtr         bool
	lastPtrX       float32
	lastPtrY       float32
	hoverSwitchGen uint64
}

func (b *menuBarState) blockedSync() bool {
	if !b.alive || !b.bar.Valid() {
		return true
	}
	ui.Flush()
	return !b.bar.Valid() || !b.disProbe.Valid() || paintutil.DisabledNow(b.bar, b.disProbe)
}

func (b *menuBarState) syncUnavailable() bool {
	return b.blockedSync() || !b.gate.Peek().CanAct()
}

func (b *menuBarState) recordPointerMove(wx, wy float32) bool {
	if b.hasPtr && !overlay.PointerMoved(wx, wy, b.lastPtrX, b.lastPtrY, 1e-3) {
		return false
	}
	b.lastPtrX, b.lastPtrY = wx, wy
	b.hasPtr = true
	if b.quietPointer.Peek() {
		b.quietPointer.Set(false)
	}
	return true
}

func (b *menuBarState) setHostOpen(id string) {
	if b.openID != nil && b.openID.Peek() != id {
		b.openID.Set(id)
	}
}

func (b *menuBarState) retireOpen() {
	if b.openID != nil && b.openID.Peek() != "" {
		b.openID.Set("")
	}
}

// Open targetID cleanly: close any other open menu, preserve external focus
// return when pointer-switching out of a KeepFocus bar, or focus & reveal the
// target trigger so Escape returns to it, then open its native popup.
func (b *menuBarState) switchToMenu(targetID string, keyboard bool) {
	if !b.alive || b.syncUnavailable() {
		return
	}
	targetKey := b.snapMemo.Peek().enabledKey(targetID)
	entry := b.slots[targetKey]
	if !entry.valid() {
		return
	}
	startID := b.openID.Peek()
	reconcileAfter := false
	b.syncing = true
	defer func() {
		b.syncing = false
		if reconcileAfter && b.alive && b.reconcile != nil {
			b.reconcile()
		}
	}()

	b.hoverSwitchGen++
	if keyboard {
		b.quietPointer.Set(true)
	}
	b.keyboardReturn.Set("")
	if b.slots.closeExcept(targetKey) {
		if b.syncUnavailable() || b.slots[targetKey] != entry || !entry.valid() {
			if b.openID.Peek() != startID {
				reconcileAfter = true
			} else {
				b.retireOpen()
			}
			return
		}
		if b.openID.Peek() != startID {
			reconcileAfter = true
			return
		}
	}
	c := b.c.Value()
	if !keyboard && c != nil && !ui.Untrack(b.bar.FocusWithin) &&
		((c.Root().Valid() && ui.Untrack(c.Root().FocusWithin)) || c.FocusInOverlay()) {
		entry.parts.Trigger.ScrollIntoView(ui.ScrollIntoViewOptions{})
		if b.blockedSync() || !entry.valid() {
			if b.openID.Peek() != startID {
				reconcileAfter = true
			} else {
				b.retireOpen()
			}
			return
		}
		if b.openID.Peek() != startID {
			reconcileAfter = true
			return
		}
	} else {
		entry.focusAndReveal()
		if b.openID.Peek() != startID {
			reconcileAfter = true
			return
		}
		if !ui.Untrack(entry.parts.Trigger.Focused) {
			b.retireOpen()
			return
		}
	}
	b.setHostOpen(targetID)
	if !entry.openSig.Peek() {
		entry.focusFirst = keyboard
		entry.openSig.Set(true)
	}
}

func mountMenuBar(c *ui.Context, openID *ui.Signal[string], readMenus func() []MenuBarMenu, o Options) ui.Element {
	bar := ui.Box().Style(
		s.Overflow(s.ScrollX),
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Padding(3),
		s.BorderWidth(1),
	).Role(ui.RoleMenuBar).FocusGroup(ui.Horizontal)
	mount.BindLabel(bar, o.Label)

	tokens := paintutil.ObserveTheme(bar)
	bar.Style(paintutil.ControlRadius(tokens), paintutil.BorderBase(tokens))

	disProbe, _ := paintutil.PassiveLeaf(bar, paintutil.WatchDisabledStyle)
	disSize := disProbe.Size()
	barDisabled := ui.NewMemo(func() bool {
		return disSize.Get().Width > 0
	})

	gate := overlay.TrackAvailability(bar, barDisabled, nil)

	b := &menuBarState{
		c:              weak.Make(c),
		openID:         openID,
		opts:           o,
		bar:            bar,
		disProbe:       disProbe,
		tokens:         tokens,
		barDisabled:    barDisabled,
		gate:           gate,
		quietPointer:   ui.NewSignal(false).OwnedWrite(),
		keyboardReturn: ui.NewSignal("").OwnedWrite(),
		slots:          triggerSlots{},
		alive:          true,
	}

	unavailable := ui.NewMemo(func() bool {
		// A controlled initial opening can mount before the first layout.
		a := gate.Get()
		return a.Hidden || a.Disabled || (!a.BeforeLayout && !a.InView)
	})

	b.snapMemo = ui.NewMemoFunc(func() *menuSnapshot {
		list := slices.Clone(readMenus())
		if len(list) == 0 {
			return &menuSnapshot{}
		}
		keys := make([]string, len(list))
		byKey := make(map[string]int, len(list))
		byID := make(map[string]int, len(list))
		for i, m := range list {
			k := ":" + m.ID
			if _, duplicate := byID[m.ID]; duplicate || m.ID == "" {
				// Invalid rows stay visible but cannot own the controlled popup.
				list[i].Disabled = true
				k = "!" + strconv.Itoa(i) + ":" + m.ID
			} else {
				byID[m.ID] = i
			}
			keys[i] = k
			byKey[k] = i
		}
		return &menuSnapshot{menus: list, keys: keys, byKey: byKey, byID: byID}
	}, nil)

	b.activeOpenID = ui.NewMemo(func() string {
		if unavailable.Get() {
			return ""
		}
		id := openID.Get()
		if id == "" || b.snapMemo.Get().enabledKey(id) == "" {
			return ""
		}
		return id
	})

	ui.OnCleanup(func() {
		b.alive = false
		b.c = weak.Pointer[ui.Context]{}
		b.hoverSwitchGen++
		b.retireOpen()
		b.bar = ui.Element{}
		b.disProbe = ui.Element{}
		b.reconcile = nil
		clear(b.slots)
	})

	// Reconcile host openID mutations, menu removals, disables, and unavailability.
	type reconcileKey struct {
		raw     string
		unavail bool
		active  string
	}
	b.reconcile = func() {
		if !b.alive || b.syncing {
			return
		}
		if unavailable.Peek() {
			b.hoverSwitchGen++
			b.keyboardReturn.Set("")
			b.syncing = true
			b.slots.closeExcept("")
			b.syncing = false
			b.retireOpen()
			return
		}
		sn := b.snapMemo.Peek()
		want, wantKey := "", ""
		if !b.blockedSync() {
			if id := openID.Peek(); id != "" {
				wantKey = sn.enabledKey(id)
				if wantKey != "" {
					want = id
				}
			}
		}
		if openID.Peek() != want {
			openID.Set(want)
		}
		b.syncing = true
		changed := b.slots.closeExcept(wantKey)
		if entry := b.slots[wantKey]; entry.valid() && !entry.openSig.Peek() {
			b.keyboardReturn.Set("")
			entry.focusAndReveal()
			if ui.Untrack(entry.parts.Trigger.Focused) {
				entry.openSig.Set(true)
				changed = true
			} else if openID.Peek() != "" {
				openID.Set("")
			}
		}
		if changed {
			b.hoverSwitchGen++
		}
		b.syncing = false
	}
	readers.WatchChange(func() any {
		return reconcileKey{
			raw:     openID.Get(),
			unavail: unavailable.Get(),
			active:  b.activeOpenID.Get(),
		}
	}, b.reconcile)

	bar.Children(func() {
		itemsRow := ui.Row().Style(s.Gap(2), s.MinWidth(s.Fill))
		mount.ObserveInput(itemsRow, func(ev ui.InputEvent) {
			if ev.Kind == ui.InputPointerDown {
				b.hoverSwitchGen++
				b.keyboardReturn.Set("")
				b.quietPointer.Set(false)
			}
		})
		itemsRow.OnHover(func(in bool) {
			if !in {
				b.hasPtr = false
			}
		})
		itemsRow.OnPointerMove(func(lx, ly float32) {
			wx, wy := itemsRow.LocalToWindow(lx, ly)
			b.recordPointerMove(wx, wy)
		})
		itemsRow.Children(func() {
			mount.ForStrings(func() []string { return b.snapMemo.Get().keys }, func(rowKey string) {
				b.mountTrigger(rowKey)
			})
		})
	})

	return bar
}
